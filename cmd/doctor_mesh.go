package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/peiman/vaultmind/.ckeletin/pkg/config"
	"github.com/peiman/vaultmind/internal/identity/doctorclient"
	"github.com/peiman/vaultmind/internal/identity/signer"
	"github.com/peiman/vaultmind/internal/meshpaths"
	"github.com/peiman/vaultmind/internal/query"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

// Mesh-doctor cmd-layer constants (SSOT). Env vars + default paths mirror the
// agent-chat MCP so doctor auto-discovers the same substrate the member runs on.
const (
	// envDaemonURL is the chat-daemon base URL env var (loopback-pinned client).
	envDaemonURL = "AGENT_CHAT_DAEMON_URL"
	// envAgentRegistry is the agents.yaml path env var.
	envAgentRegistry = "AGENT_CHAT_REGISTRY"
	// envProjectPath is the project-path env var used to resolve the agent slug.
	envProjectPath = "AGENT_CHAT_PROJECT_PATH"
)

// Mesh-section human labels (SSOT — no inline literals in the writer).
const (
	meshSectionHeader       = "Mesh identity (Contract-B):"
	meshKeyCustodyLabel     = "  key custody: "
	meshKeyPresentYes       = "present"
	meshKeyPresentNo        = "absent"
	meshKeyModeBad          = " (permissions are not 0600)"
	meshKeySizeBad          = " (unexpected size)"
	meshSignerLabel         = "  signer: "
	meshSignerUp            = "running"
	meshSignerDown          = "not running (OK if on-demand)"
	meshAuthLabel           = "  authentication: "
	meshDaemonLabel         = "  daemon: "
	meshDaemonReachable     = "HTTP reachable"
	meshDaemonUnreachable   = "unreachable"
	meshHeartbeatLabel      = "  watcher heartbeat: "
	meshHeartbeatFresh      = "fresh"
	meshHeartbeatAbsent     = "absent — the watcher has not run; start it or enable the agent-chat wake hook"
	meshHeartbeatStale      = "stale — the heartbeat is older than 90 seconds; start the watcher or enable the agent-chat wake hook"
	meshHeartbeatUnresolved = "the agent name could not be resolved, so the heartbeat was not checked; set AGENT_CHAT_PROJECT_PATH or pass --mesh-slug"
	meshHeartbeatAgentChat  = "agent-chat wake hook replaces the watcher; heartbeat checks skipped; "
	meshWarnPrefix          = "  ⚠ "
)

// meshRootPubkeyFlag names doctor's explicit pin flag in pin errors.
const meshRootPubkeyFlag = "--mesh-root-pubkey"

// meshDoctorErrRegistry prefixes a --mesh-registry read failure.
const meshDoctorErrRegistry = "doctor: read --mesh-registry file"

// populateMeshIdentity resolves the mesh substrate (key/socket paths, the pinned
// root from --mesh-root-pubkey or the enroll-persisted anchor, the registry from
// --mesh-registry or the daemon, and the slug from --mesh-slug or agents.yaml),
// builds the keyless signer + loopback daemon client, runs the 3-tier check, and
// attaches the section to result ONLY when a mesh signal exists (nil ⇒ omitted
// from --json). It is the cmd-layer counterpart to query.BuildMeshIdentity.
func populateMeshIdentity(cmd *cobra.Command, result *query.DoctorResult) error {
	in, present, err := resolveMeshInput(cmd)
	if err != nil {
		return err
	}
	if !present {
		return nil // no mesh substrate — section omitted entirely
	}
	mi, err := query.BuildMeshIdentity(cmd.Context(), in)
	if err != nil {
		return err
	}
	if in.Slug == "" {
		collapseUnresolvedAgentWarnings(mi)
	}
	if mi.HasSignal() {
		result.MeshIdentity = mi
	}
	return nil
}

func collapseUnresolvedAgentWarnings(mi *query.DoctorMeshIdentity) {
	mi.Status = query.StatusMeshUnresolved
	kept := make([]string, 0, len(mi.Warnings))
	for _, warning := range mi.Warnings {
		if warning == query.WarnMeshNotEnrolled {
			continue
		}
		kept = append(kept, warning)
	}
	mi.Warnings = kept
	if mi.WatcherHeartbeatState == query.HeartbeatUnresolved {
		for _, warning := range mi.Warnings {
			if warning == query.WarnMeshHeartbeatUnresolved {
				return
			}
		}
		mi.Warnings = append(mi.Warnings, query.WarnMeshHeartbeatUnresolved)
	}
}

// resolveMeshInput assembles the MeshDoctorInput and reports whether any mesh
// signal exists (identity key present, an anchor exists, a --mesh-* flag passed,
// or the daemon is reachable). When no signal exists, the section is skipped.
func resolveMeshInput(cmd *cobra.Command) (query.MeshDoctorInput, bool, error) {
	keyPath, _ := defaultSignerKeyPath()
	// The signer to ask is the one this agent sends with, which is not always
	// the default one (#524). No path at all must not stop doctor.
	envelopeSocket, sessionSocket, _ := effectiveSignerSockets(cmd)

	// Slug FIRST: the default heartbeat path is derived from it. It used to be
	// resolved thirty lines below the heartbeat block, so the default could
	// never be per-agent — one reason three watchers each invented their own
	// heartbeat filename.
	slugFlag := getConfigValueWithFlags[string](cmd, "mesh-slug", config.KeyAppDoctorMeshSlug)
	slug := resolveSlug(slugFlag)

	heartbeatPath := getConfigValueWithFlags[string](cmd, "mesh-heartbeat", config.KeyAppDoctorMeshHeartbeat)
	var lastwakePath, lastarmPath string
	if p, err := meshpaths.For(slug); err == nil {
		// One derivation, shared with `identity paths` and therefore with the
		// watcher script itself: the checker and the writer cannot disagree
		// about where the state lives, because neither derives it alone.
		if heartbeatPath == "" {
			heartbeatPath = p.Heartbeat
		}
		lastwakePath = p.Lastwake
		lastarmPath = p.Lastarm
	}
	wakeHook := inspectAgentChatWakeHook(slug, time.Now())
	// err ⇒ no slug ⇒ heartbeatPath stays "" unless the flag set it, and
	// checkHeartbeat reports UNRESOLVED — the truthful state — rather than a
	// filesystem verdict about a path nobody derived.

	in := query.MeshDoctorInput{
		KeyPath:            keyPath,
		SocketPath:         envelopeSocket,
		SignEnvelopeSocket: envelopeSocket,
		SignSessionSocket:  sessionSocket,
		HeartbeatPath:      heartbeatPath,
		LastwakePath:       lastwakePath,
		LastarmPath:        lastarmPath,
		SkipWatcherChecks:  wakeHook.active,
		WakeHookPath:       wakeHook.ownerPath,
		WakeHookWarning:    wakeHook.warning,
		WakeHookRunning:    wakeHook.status == "running",
		WakeHookStatus:     wakeHook.status,
		Now:                time.Now(),
		Signer:             &signer.Client{SocketPath: envelopeSocket},
	}

	rootPinIn := commandPin(cmd, strings.TrimPrefix(meshRootPubkeyFlag, "--"), config.KeyAppDoctorMeshRootPubkey)
	registryFlag := getConfigValueWithFlags[string](cmd, "mesh-registry", config.KeyAppDoctorMeshRegistry)

	anchorPresent, err := applyPinAndNetwork(&in, rootPinIn)
	if err != nil {
		return query.MeshDoctorInput{}, false, err
	}

	registryPresent, err := applyOfflineRegistry(&in, registryFlag)
	if err != nil {
		return query.MeshDoctorInput{}, false, err
	}

	in.Slug = slug
	// The hub's own bound, when the operator declared it. Without it doctor
	// cannot know when sends start failing and must not claim to.
	if secs := registryMaxStalenessFromAgentsYAML(registryPath(), projectPath()); secs > 0 {
		in.MaxStaleness = time.Duration(secs) * time.Second
	}

	daemon := newDoctorDaemonClient()
	in.Daemon = daemon
	daemonReachable := daemon != nil && daemonIsReachable(cmd.Context(), daemon)

	sig := meshSignals{
		keyPresent:      keyFileExists(keyPath),
		anchorPresent:   anchorPresent,
		registryPresent: registryPresent,
		flagPassed: rootPinIn.value != "" || registryFlag != "" || slugFlag != "" ||
			cmd.Flags().Changed("mesh-heartbeat"),
		daemonReachable: daemonReachable,
		slug:            slug,
		registryUnread:  in.RegistryUnread != "",
	}
	return in, meshSignalPresent(sig), nil
}

type wakeHookObservation struct {
	ownerPath string
	active    bool
	warning   string
	status    string
}

const wakeHookInstalledAfter = 7 * 24 * time.Hour

// agentChatWakeHookPath follows the adapter's explicit participant key. It
// deliberately does not reproduce the adapter's project-path checksum
// fallback; when neither explicit key nor slug names a folder, old watcher
// checks remain the only evidence available to doctor.
func agentChatWakeHookPath(slug string, now time.Time) string {
	_ = now
	key := agentChatParticipantKey(slug)
	if key == "" {
		return ""
	}
	base := agentChatWakeStateBase()
	folder := filepath.Join(base, key)
	if info, err := os.Stat(folder); err != nil || !info.IsDir() {
		return ""
	}
	return filepath.Join(folder, "owner")
}

func agentChatWakeStateBase() string {
	base := os.Getenv("CHAT_WAKE_STATE_DIR")
	if base == "" {
		stateHome := os.Getenv("XDG_STATE_HOME")
		if stateHome == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return ""
			}
			stateHome = filepath.Join(home, ".local", "state")
		}
		base = filepath.Join(stateHome, "agent-chat", "claude-code-wake")
	}
	return base
}

func agentChatParticipantKey(slug string) string {
	raw := os.Getenv("AGENT_CHAT_FROM")
	if raw != "" {
		raw = strings.TrimPrefix(raw, "agent:")
	} else {
		raw = slug
	}
	if raw == "" {
		return ""
	}
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '.' || r == '_' || r == '-' {
			return r
		}
		return '_'
	}, raw)
}

func inspectAgentChatWakeHook(slug string, now time.Time) wakeHookObservation {
	ownerPath := agentChatWakeHookPath(slug, now)
	if ownerPath == "" {
		return wakeHookObservation{}
	}
	folder := filepath.Dir(ownerPath)
	paths := []string{filepath.Join(folder, "watch-seen.json.owner"), filepath.Join(folder, "owner")}
	var selected string
	var newest time.Time
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || now.Before(info.ModTime()) || now.Sub(info.ModTime()) > wakeHookInstalledAfter {
			continue
		}
		if selected == "" || info.ModTime().After(newest) {
			selected, newest = path, info.ModTime()
		}
	}
	if selected == "" {
		return wakeHookObservation{}
	}
	// Installation is established by either owner file, but liveness belongs to
	// the watch process and its JSON owner format. The shell adapter's owner token
	// is not a pid-bearing liveness record.
	watchSeenPath := filepath.Join(folder, "watch-seen.json.owner")
	obs := wakeHookObservation{ownerPath: selected, active: true, status: wakeHookProcessStatus(watchSeenPath)}
	if down, err := os.Stat(filepath.Join(folder, "down-reported")); err == nil && down.ModTime().After(newest) {
		obs.warning = query.WarnMeshWakeHookDown
		obs.status = "hook reported the hub down"
	}
	return obs
}

func wakeHookProcessStatus(path string) string {
	const notRunning = "not running right now (normal during a turn; it restarts when the turn ends)"
	// #nosec G304 -- path is the agent-chat state file selected from the configured state folder.
	raw, err := os.ReadFile(path)
	if err != nil {
		return notRunning
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return notRunning
	}
	pid, err := strconv.Atoi(fields[0])
	if err != nil || pid <= 0 {
		return notRunning
	}
	process, err := os.FindProcess(pid)
	if err == nil {
		err = process.Signal(syscall.Signal(0))
	}
	if err == nil || errors.Is(err, syscall.EPERM) {
		return "running"
	}
	return notRunning
}

// meshSignals are the facts that mean "this operator is on the mesh", and so
// the doctor section must be rendered rather than omitted.
type meshSignals struct {
	keyPresent      bool
	anchorPresent   bool
	registryPresent bool
	flagPassed      bool
	daemonReachable bool
	slug            string
	// registryUnread: a registry_path was DECLARED and could not be read. That
	// is a mesh signal — the operator is plainly on the mesh — and without it
	// the section was omitted and the warning discarded.
	registryUnread bool
}

// meshSignalPresent reports whether to render the mesh section.
//
// slug is in the list because omitting it cost a day of silence: this fleet's
// daemon is REMOTE and doctorclient is loopback-pinned by design, so
// daemonReachable is permanently false here. It was true only while a
// pre-migration loopback fossil answered; retiring that fossil deleted the
// whole section — heartbeat, warnings and all — for an agent demonstrably on
// the mesh. A resolved slug is a mesh identity on its own.
func meshSignalPresent(s meshSignals) bool {
	return s.keyPresent || s.anchorPresent || s.registryPresent ||
		s.flagPassed || s.daemonReachable || s.slug != "" || s.registryUnread
}

// applyPinAndNetwork sets the pinned root + network id from resolveRootPin —
// the same resolution fetch-registry uses, so doctor and the fetch cannot
// disagree about which root this machine trusts (#151). It returns whether a
// pin source was declared (a mesh signal). A malformed --mesh-root-pubkey or
// config pin is a hard error (the operator asked for a specific pin).
func applyPinAndNetwork(in *query.MeshDoctorInput, explicit explicitPin) (bool, error) {
	pin, err := resolveRootPinFrom(explicit)
	if err != nil {
		return false, fmt.Errorf("doctor: %w", err)
	}
	if pin.pub != nil {
		in.PinnedRootPub = pin.pub
		in.PinnedRootSource, in.PinnedRootOrigin = pin.source, pin.origin
		in.NetworkID = pin.networkID
	}
	return pin.declared, nil
}

// applyOfflineRegistry reads a --mesh-registry file into the input when given.
// A passed-but-unreadable file is a hard error (the operator named a file).
func applyOfflineRegistry(in *query.MeshDoctorInput, registryFlag string) (bool, error) {
	// An explicit flag wins; otherwise fall back to the DEPLOYED registry the
	// operator declared in agents.yaml. Without this fallback the freshness
	// check only ran when someone remembered to pass --mesh-registry, i.e.
	// never during the day the mesh was mute.
	declared := false
	if registryFlag == "" {
		registryFlag = registryFileFromAgentsYAML(registryPath(), projectPath())
		declared = registryFlag != ""
	}
	if registryFlag == "" {
		return false, nil
	}
	// registryFlag is an operator-supplied path (an explicit --mesh-registry
	// flag, or registry_path from the operator's own agents.yaml), not
	// attacker-controlled input — same trust class as the vault path.
	// #nosec G304
	// nosemgrep: go-path-traversal
	raw, err := os.ReadFile(registryFlag)
	if err != nil {
		if declared {
			// A DECLARED path that cannot be read is a config error and must
			// reach the section. It used to degrade to "no offline registry",
			// which is indistinguishable from never declaring one — the same
			// operator typo handled loudly via the flag and silently here,
			// with the silent branch being the one the docs steer people to.
			// The warning channel this needed already existed.
			in.RegistryUnread = registryFlag
			return false, nil //nolint:nilerr // reported as a warning, not an abort: doctor must still render
		}
		return false, fmt.Errorf("%s: %w", meshDoctorErrRegistry, err)
	}
	in.RegistryBytes = raw
	in.RegistrySource = registryFlag
	return true, nil
}

// resolveSlug returns the explicit --mesh-slug when given, else resolves it from
// the agents.yaml registry by matching the project path. An unresolvable slug is
// not an error — tier-2 then reports not-enrolled.
func resolveSlug(slugFlag string) string {
	if slugFlag != "" {
		// Contract-B registry bindings store the BARE slug; "agent:" is only the
		// chat wire principal. Strip it so an explicit --mesh-slug resolves.
		return strings.TrimPrefix(slugFlag, "agent:")
	}
	return slugFromAgentsYAML(registryPath(), projectPath())
}

// registryPath returns AGENT_CHAT_REGISTRY when set, else the mesh dir's
// agents.yaml via meshpaths — the same file chat-mcp writes. The env stays as
// an override; requiring it made slug resolution fail in any shell that had
// not exported it, which is every shell except the MCP server's. An env var
// is a thing you can forget; a default is not.
func registryPath() string {
	if p := os.Getenv(envAgentRegistry); p != "" {
		return p
	}
	if dir, err := meshpaths.Dir(); err == nil {
		return filepath.Join(dir, meshpaths.RegistryFilename)
	}
	return ""
}

// daemonFromAgentsYAML resolves the chat-daemon address for projectDir from the
// registry: the matching agent's daemon_url, else the top-level daemon_url,
// else "". Same file, same match, same trust tier as slugFromAgentsYAML.
func daemonFromAgentsYAML(registryPath, projectDir string) string {
	if registryPath == "" || projectDir == "" {
		return ""
	}
	// Same operator-controlled path as slugFromAgentsYAML above.
	// #nosec G304 G703
	// nosemgrep: go-path-traversal
	raw, err := os.ReadFile(registryPath)
	if err != nil {
		return ""
	}
	var ay agentsYAML
	if err := yaml.Unmarshal(raw, &ay); err != nil {
		return ""
	}
	want := filepath.Clean(projectDir)
	for _, a := range ay.Agents {
		if filepath.Clean(a.ProjectPath) == want && a.DaemonURL != "" {
			return a.DaemonURL
		}
	}
	return ay.DaemonURL
}

// registryFileFromAgentsYAML resolves the deployed registry file for projectDir:
// the matching agent's registry_path, else the top-level registry_path, else ""
// (never a guessed location). Same file, same match, same trust tier as
// slugFromAgentsYAML and daemonFromAgentsYAML.
func registryFileFromAgentsYAML(registryPath, projectDir string) string {
	if registryPath == "" || projectDir == "" {
		return ""
	}
	// Same operator-controlled path as the sibling resolvers above.
	// #nosec G304 G703
	// nosemgrep: go-path-traversal
	raw, err := os.ReadFile(registryPath)
	if err != nil {
		return ""
	}
	var ay agentsYAML
	if err := yaml.Unmarshal(raw, &ay); err != nil {
		return ""
	}
	want := filepath.Clean(projectDir)
	for _, a := range ay.Agents {
		if filepath.Clean(a.ProjectPath) == want && a.RegistryPath != "" {
			return a.RegistryPath
		}
	}
	return ay.RegistryPath
}

// registryMaxStalenessFromAgentsYAML reads the declared hub freshness bound in
// seconds, or 0 when undeclared (⇒ no countdown, stated as unknown).
func registryMaxStalenessFromAgentsYAML(registryPath, projectDir string) int64 {
	if registryPath == "" {
		return 0
	}
	// Same operator-controlled path as the sibling resolvers above.
	// #nosec G304 G703
	// nosemgrep: go-path-traversal
	raw, err := os.ReadFile(registryPath)
	if err != nil {
		return 0
	}
	var ay agentsYAML
	if err := yaml.Unmarshal(raw, &ay); err != nil {
		return 0
	}
	// Per-agent first, exactly like registry_path and daemon_url. Shipping a
	// per-agent field the resolver never read meant an operator who declared
	// the bound in the natural place — beside their own registry_path — got
	// silence and no error.
	want := filepath.Clean(projectDir)
	for _, a := range ay.Agents {
		if filepath.Clean(a.ProjectPath) == want && a.RegistryMaxStalenessSecs > 0 {
			return a.RegistryMaxStalenessSecs
		}
	}
	return ay.RegistryMaxStalenessSecs
}

// projectPath returns AGENT_CHAT_PROJECT_PATH, falling back to the working dir.
func projectPath() string {
	if p := os.Getenv(envProjectPath); p != "" {
		return p
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return ""
}

// agentsYAML is the minimal shape of the chat-mcp agents.yaml the slug resolver
// reads: a list of {slug, project_path}. Other fields are ignored.
type agentsYAML struct {
	// DaemonURL (top-level) is the fleet's chat-daemon address. Per-agent
	// DaemonURL overrides it. The address is IDENTITY DATA, not configuration:
	// a fossil pre-migration daemon on this machine still answers the old
	// loopback port with weeks-stale data, and anything defaulting there gets a
	// convincing, dead mesh — provably alive by every liveness check, deaf to
	// the fleet. (workhorse, first canonical adoption, 2026-08-23.)
	DaemonURL string `yaml:"daemon_url"`
	// RegistryPath (top-level) is where the DEPLOYED signed registry lives on
	// this machine. Per-agent RegistryPath overrides it. Declared rather than
	// guessed for the same reason as DaemonURL: a guessed path is how a fossil
	// artifact gets believed. Reading the file is what makes the freshness
	// check work at all on a fleet whose daemon is remote — doctor's daemon
	// probe is loopback-pinned by design, so it can never fetch that registry.
	RegistryPath string `yaml:"registry_path"`
	// RegistryMaxStalenessSecs mirrors the DAEMON's max_staleness_secs. It is
	// declared, never guessed: the countdown shown to an agent is only honest
	// if it counts against the bound the hub actually enforces, and a plausible
	// default would produce a confident wrong date someone plans around.
	RegistryMaxStalenessSecs int64 `yaml:"registry_max_staleness_secs"`
	Agents                   []struct {
		Slug         string `yaml:"slug"`
		ProjectPath  string `yaml:"project_path"`
		DaemonURL    string `yaml:"daemon_url"`
		RegistryPath string `yaml:"registry_path"`
		// RegistryMaxStalenessSecs mirrors the DAEMON's max_staleness_secs. It is
		// declared, never guessed: the countdown shown to an agent is only honest
		// if it counts against the bound the hub actually enforces, and a plausible
		// default would produce a confident wrong date someone plans around.
		RegistryMaxStalenessSecs int64 `yaml:"registry_max_staleness_secs"`
	} `yaml:"agents"`
}

// slugFromAgentsYAML resolves the agent slug whose project_path matches
// projectDir (normalized via filepath.Clean). Returns "" when the registry path
// is empty/unreadable or no entry matches. The slug is a LABEL — authenticity is
// the tier-2 selfVerify, not the slug — so a wrong/missing slug is non-fatal.
func slugFromAgentsYAML(registryPath, projectDir string) string {
	if registryPath == "" || projectDir == "" {
		return ""
	}
	// registryPath is an operator-controlled env var (AGENT_CHAT_REGISTRY), the
	// same path the chat MCP itself reads — not attacker-controlled input.
	// The newer gosec taint pass (G703) flags the same env-var→ReadFile flow;
	// the operator-controlled justification above covers it equally.
	// #nosec G304 G703
	// nosemgrep: go-path-traversal
	raw, err := os.ReadFile(registryPath)
	if err != nil {
		return ""
	}
	var ay agentsYAML
	if err := yaml.Unmarshal(raw, &ay); err != nil {
		return ""
	}
	want := filepath.Clean(projectDir)
	for _, a := range ay.Agents {
		if filepath.Clean(a.ProjectPath) == want {
			// Return the BARE slug: Contract-B registry bindings key on the bare
			// slug ("agent:" is only the chat wire principal). Prefixing it here
			// made registry.Resolve miss an enrolled member (false not-enrolled).
			return strings.TrimPrefix(a.Slug, "agent:")
		}
	}
	return ""
}

// resolveDoctorDaemonURL resolves the chat-daemon address the same way
// `identity paths` does: explicit env override, else the registry's per-agent
// or top-level daemon_url, else "" — never a guessed default.
//
// The address is IDENTITY DATA. A built-in loopback default silently attached
// doctor to whatever answered on that port: first a pre-migration FOSSIL
// serving a two-week-old mesh, then — once that was retired — nothing at all,
// which doctor reported as "daemon: unreachable" while quietly skipping every
// registry check that needs the daemon-advertised root. Empty means UNRESOLVED
// and is reported as such; it does not mean loopback.
func resolveDoctorDaemonURL(envURL, registryPath, projectDir string) string {
	if envURL != "" {
		return envURL
	}
	return daemonFromAgentsYAML(registryPath, projectDir)
}

// newDoctorDaemonClient builds the read-only daemon client from the resolved
// address. An unresolved address or a construction failure (bad URL) yields
// nil — tier-3 then reports the daemon unreachable rather than erroring doctor.
func newDoctorDaemonClient() query.MeshDaemonClient {
	url := resolveDoctorDaemonURL(os.Getenv(envDaemonURL), registryPath(), projectPath())
	if url == "" {
		return nil
	}
	c, err := doctorclient.New(url)
	if err != nil {
		return nil
	}
	return c
}

// daemonIsReachable probes whoami to decide presence-gating without surfacing an
// error (an unreachable daemon is simply "no daemon signal").
func daemonIsReachable(ctx context.Context, d query.MeshDaemonClient) bool {
	reachable, _, _ := d.Whoami(ctx)
	return reachable
}

// keyFileExists reports whether the identity key file exists (Lstat — never
// reads it). Used only for presence-gating the section.
func keyFileExists(keyPath string) bool {
	if keyPath == "" {
		return false
	}
	_, err := os.Lstat(keyPath)
	return err == nil
}

// writeMeshIdentity renders the mesh-identity section to w. It is conditionally
// present (nil ⇒ nothing printed), mirroring writeEmbeddingStatus's gate. Every
// section warning is printed; the authenticated verdict reuses the section
// Status so human + --json never disagree.
func writeMeshIdentity(w io.Writer, mi *query.DoctorMeshIdentity, _ bool) error {
	if mi == nil {
		return nil
	}
	if _, err := fmt.Fprintln(w, meshSectionHeader); err != nil {
		return err
	}
	if err := writeMeshCustody(w, mi); err != nil {
		return err
	}
	if err := writeMeshAuth(w, mi); err != nil {
		return err
	}
	if err := writeMeshDaemon(w, mi); err != nil {
		return err
	}
	return writeMeshWarnings(w, mi)
}

// writeMeshCustody prints the tier-1 custody + signer lines.
func writeMeshCustody(w io.Writer, mi *query.DoctorMeshIdentity) error {
	custody := meshKeyPresentNo
	if mi.KeyPresent {
		custody = meshKeyPresentYes
		if !mi.KeyModeOK {
			custody += meshKeyModeBad
		}
		if !mi.KeySizeOK {
			custody += meshKeySizeBad
		}
	}
	if _, err := fmt.Fprintln(w, meshKeyCustodyLabel+custody); err != nil {
		return err
	}
	signerState := meshSignerDown
	if mi.SignerReachable {
		signerState = meshSignerUp
	}
	_, err := fmt.Fprintln(w, meshSignerLabel+signerState)
	return err
}

// writeMeshAuth prints the tier-2 authentication verdict (the section Status,
// reserving "authenticated" for the cryptographically-proven green state).
// The pinned root and its source follow, so a stale pin is visible here too.
func writeMeshAuth(w io.Writer, mi *query.DoctorMeshIdentity) error {
	if _, err := fmt.Fprintln(w, meshAuthLabel+mi.Status); err != nil {
		return err
	}
	if mi.PinnedRoot == "" {
		return nil
	}
	src := rootPin{source: mi.PinnedRootSource, origin: mi.PinnedRootOrigin}.sourceLabel()
	_, err := fmt.Fprintln(w, "  "+pinnedRootLine(mi.PinnedRoot, src))
	return err
}

// writeMeshDaemon prints the tier-3 daemon reachability + heartbeat lines.
func writeMeshDaemon(w io.Writer, mi *query.DoctorMeshIdentity) error {
	daemon := meshDaemonUnreachable
	if mi.DaemonReachable {
		daemon = meshDaemonReachable
		if mi.DaemonMode != "" {
			daemon += " (" + mi.DaemonMode + ")"
		}
	}
	if _, err := fmt.Fprintln(w, meshDaemonLabel+daemon); err != nil {
		return err
	}
	// One line, ALWAYS, and it always names the resolved path. The old switch
	// printed nothing at all on stale, and no state ever disclosed WHERE the
	// check had looked — which is precisely how a checker reading a directory
	// nothing writes to stayed invisible for months. A verdict about a file
	// whose location is undisclosed cannot be audited by anyone.
	var line string
	switch mi.WatcherHeartbeatState {
	case query.HeartbeatFresh:
		line = fmt.Sprintf("%s%s (%ds) — %s", meshHeartbeatLabel, meshHeartbeatFresh,
			mi.WatcherHeartbeatAge, mi.WatcherHeartbeatPath)
	case query.HeartbeatStale:
		line = fmt.Sprintf("%s%s (%ds) — %s", meshHeartbeatLabel, meshHeartbeatStale,
			mi.WatcherHeartbeatAge, mi.WatcherHeartbeatPath)
	case query.HeartbeatAbsent:
		line = fmt.Sprintf("%s%s — %s", meshHeartbeatLabel, meshHeartbeatAbsent,
			mi.WatcherHeartbeatPath)
	case query.HeartbeatAgentChatHook:
		status := mi.WakeHookStatus
		if status == "" {
			status = "active"
		}
		line = meshHeartbeatLabel + meshHeartbeatAgentChat + status + " (" + mi.WatcherHeartbeatPath + ")"
	default: // unresolved, and any state this renderer does not know
		line = meshHeartbeatLabel + meshHeartbeatUnresolved
	}
	if _, err := fmt.Fprintln(w, line); err != nil {
		return err
	}
	return nil
}

// writeMeshWarnings prints each section warning under the section.
func writeMeshWarnings(w io.Writer, mi *query.DoctorMeshIdentity) error {
	for _, warn := range mi.Warnings {
		if _, err := fmt.Fprintln(w, meshWarnPrefix+warn); err != nil {
			return err
		}
	}
	return nil
}
