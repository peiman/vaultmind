package cmd

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/peiman/vaultmind/internal/envelope"
	"github.com/peiman/vaultmind/internal/identity/anchor"
	"github.com/peiman/vaultmind/internal/identity/registry"
	"github.com/peiman/vaultmind/internal/query"
	"github.com/stretchr/testify/require"
)

// --- slug resolution from agents.yaml ---------------------------------------

func TestSlugFromAgentsYAML_Matches(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte(`
agents:
  - slug: "mira"
    project_path: "`+dir+`"
  - slug: "other"
    project_path: "/somewhere/else"
`), 0o644))

	got := slugFromAgentsYAML(reg, dir)
	require.Equal(t, "mira", got, "registry bindings key on the BARE slug, not the agent: wire principal")
}

func TestSlugFromAgentsYAML_AlreadyPrefixed(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte(`
agents:
  - slug: "agent:mira"
    project_path: "`+dir+`"
`), 0o644))

	require.Equal(t, "mira", slugFromAgentsYAML(reg, dir), "an agent:-prefixed agents.yaml slug is stripped to the bare registry slug")
}

func TestSlugFromAgentsYAML_NoMatch(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte(`
agents:
  - slug: "other"
    project_path: "/not/this"
`), 0o644))

	require.Equal(t, "", slugFromAgentsYAML(reg, dir))
}

func TestSlugFromAgentsYAML_EmptyInputs(t *testing.T) {
	require.Equal(t, "", slugFromAgentsYAML("", "/x"))
	require.Equal(t, "", slugFromAgentsYAML("/nope.yaml", ""))
	require.Equal(t, "", slugFromAgentsYAML("/does/not/exist.yaml", "/x"))
}

// --- M4: --json carries authenticated:false + warning status, exit stays 0 ---

func TestAddMeshWarningsToEnvelope_FlipsStatusToWarning(t *testing.T) {
	env := envelope.OK("doctor", nil)
	mi := &query.DoctorMeshIdentity{
		Authenticated: false,
		Status:        query.StatusMeshSelfConsistentUnpinned,
		Warnings:      []string{query.WarnMeshUnpinned},
	}
	addMeshWarningsToEnvelope(env, mi)
	require.Equal(t, "warning", env.Status)
	require.Len(t, env.Warnings, 1)
	require.Equal(t, meshWarningCode, env.Warnings[0].Code)
	require.Equal(t, query.WarnMeshUnpinned, env.Warnings[0].Message)
}

func TestAddMeshWarningsToEnvelope_NilSectionNoChange(t *testing.T) {
	env := envelope.OK("doctor", nil)
	addMeshWarningsToEnvelope(env, nil)
	require.Equal(t, "ok", env.Status)
	require.Empty(t, env.Warnings)
}

func TestAddMeshWarningsToEnvelope_AuthenticatedNoWarnings(t *testing.T) {
	env := envelope.OK("doctor", nil)
	mi := &query.DoctorMeshIdentity{
		Authenticated: true,
		Status:        query.StatusMeshAuthenticated,
	}
	addMeshWarningsToEnvelope(env, mi)
	require.Equal(t, "ok", env.Status)
	require.Empty(t, env.Warnings)
}

func TestCollapseUnresolvedAgentWarningsKeepsOneCause(t *testing.T) {
	mi := &query.DoctorMeshIdentity{WatcherHeartbeatState: query.HeartbeatUnresolved, Warnings: []string{
		query.WarnMeshHeartbeatUnresolved,
		query.WarnMeshNotEnrolled,
		query.WarnMeshNoRegistry,
		query.WarnMeshKeyMode,
	}}

	collapseUnresolvedAgentWarnings(mi)

	require.Equal(t, []string{query.WarnMeshHeartbeatUnresolved, query.WarnMeshNoRegistry, query.WarnMeshKeyMode}, mi.Warnings)
	require.NotContains(t, mi.Warnings, query.WarnMeshNotEnrolled)
}

func TestCollapseUnresolvedAgentWarningsKeepsNoRegistryWhenAgentNameIsEmpty(t *testing.T) {
	mi := &query.DoctorMeshIdentity{WatcherHeartbeatState: query.HeartbeatUnresolved, Warnings: []string{
		query.WarnMeshNoRegistry,
		query.WarnMeshNotEnrolled,
	}}

	collapseUnresolvedAgentWarnings(mi)

	require.Equal(t, []string{query.WarnMeshNoRegistry, query.WarnMeshHeartbeatUnresolved}, mi.Warnings)
}

func TestCollapseUnresolvedAgentWarningsDoesNotAddWarningAfterHeartbeatWasChecked(t *testing.T) {
	mi := &query.DoctorMeshIdentity{
		WatcherHeartbeatState: query.HeartbeatFresh,
		Warnings:              []string{query.WarnMeshNoRegistry},
	}
	collapseUnresolvedAgentWarnings(mi)
	require.NotContains(t, mi.Warnings, query.WarnMeshHeartbeatUnresolved)
}

func TestCollapseUnresolvedAgentWarningsWithFreshHeartbeatAndEmptySlug(t *testing.T) {
	heartbeat := filepath.Join(t.TempDir(), "heartbeat")
	require.NoError(t, os.WriteFile(heartbeat, []byte("fresh"), 0o600))
	mi, err := query.BuildMeshIdentity(nil, query.MeshDoctorInput{
		HeartbeatPath: heartbeat, Now: time.Now(),
	})
	require.NoError(t, err)
	collapseUnresolvedAgentWarnings(mi)
	require.NotContains(t, mi.Warnings, query.WarnMeshHeartbeatUnresolved)
}

func TestMeshWarningFixDoesNotInventEnforcementSetting(t *testing.T) {
	require.Equal(t, "no action needed", meshWarningFix(query.WarnMeshEnforcementOff))
}

func TestMeshWarningFixFreshnessMatchesConditionalHumanWarning(t *testing.T) {
	warning := fmt.Sprintf(query.WarnMeshRegistryStaleFmt, "registry.json", 7)
	fix := meshWarningFix(warning)
	require.Contains(t, fix, "if the hub already runs a newer epoch, update this copy")
	require.Contains(t, fix, "otherwise re-sign and deploy it")
	require.NotContains(t, fix, "signed sends are refused until then")
}

func TestMeshUnpinnedWarningDescribesRegistryAuthentication(t *testing.T) {
	require.Contains(t, query.WarnMeshUnpinned, "the registry checks out against the root the daemon reports")
	require.Contains(t, query.WarnMeshUnpinned, "that root is not pinned")
	require.Contains(t, query.WarnMeshUnpinned, "vaultmind identity enroll")
	require.Contains(t, query.WarnMeshUnpinned, "--mesh-root-pubkey")
}

func TestAgentChatWakeHookPresentUsesAdapterStateFolder(t *testing.T) {
	state := t.TempDir()
	t.Setenv("CHAT_WAKE_STATE_DIR", state)
	hook := filepath.Join(state, "mira")
	require.NoError(t, os.Mkdir(hook, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(hook, "owner"), []byte("run"), 0o600))

	require.True(t, inspectAgentChatWakeHook("mira", time.Now()).active)
	require.False(t, inspectAgentChatWakeHook("other", time.Now()).active)
}

func TestAgentChatWakeHookUsesAdapterParticipantKeyAndLiveness(t *testing.T) {
	state := t.TempDir()
	t.Setenv("CHAT_WAKE_STATE_DIR", state)
	t.Setenv("AGENT_CHAT_FROM", "agent:mira/team")
	hook := filepath.Join(state, "mira_team")
	require.NoError(t, os.Mkdir(hook, 0o700))
	owner := filepath.Join(hook, "owner")
	require.NoError(t, os.WriteFile(owner, []byte("run"), 0o600))
	now := time.Now()
	require.NoError(t, os.Chtimes(owner, now, now))
	require.True(t, inspectAgentChatWakeHook("different", now).active)
	require.Equal(t, owner, agentChatWakeHookPath("different", now))

	// Set the down file's time explicitly: Linux stamps files from a coarse
	// clock, so a fresh write can read as older than time.Now() above.
	down := filepath.Join(hook, "down-reported")
	require.NoError(t, os.WriteFile(down, []byte("session 1"), 0o600))
	require.NoError(t, os.Chtimes(down, now.Add(time.Second), now.Add(time.Second)))
	require.True(t, inspectAgentChatWakeHook("different", now).active)
	require.Equal(t, query.WarnMeshWakeHookDown, inspectAgentChatWakeHook("different", now).warning)
}

func TestAgentChatWakeHookUsesWatchSeenOwnerAndReportsLiveness(t *testing.T) {
	state := t.TempDir()
	t.Setenv("CHAT_WAKE_STATE_DIR", state)
	hook := filepath.Join(state, "mira")
	require.NoError(t, os.Mkdir(hook, 0o700))
	owner := filepath.Join(hook, "watch-seen.json.owner")
	require.NoError(t, os.WriteFile(owner, []byte(fmt.Sprintf("%d run-1", os.Getpid())), 0o600))
	now := time.Now()
	require.NoError(t, os.Chtimes(owner, now.Add(-time.Minute), now.Add(-time.Minute)))
	shellOwner := filepath.Join(hook, "owner")
	require.NoError(t, os.WriteFile(shellOwner, []byte("999999-random-epoch"), 0o600))
	require.NoError(t, os.Chtimes(shellOwner, now, now))
	require.True(t, inspectAgentChatWakeHook("mira", now).active)
	require.Equal(t, "running", inspectAgentChatWakeHook("mira", now).status)

	require.NoError(t, os.WriteFile(owner, []byte("999999 run-2"), 0o600))
	obs := inspectAgentChatWakeHook("mira", time.Now())
	require.True(t, obs.active, "installation is not liveness")
	require.Equal(t, "not running right now (normal during a turn; it restarts when the turn ends)", obs.status)
	require.Empty(t, obs.warning)
}

func TestAgentChatWakeHookDownReportedFlowsThroughBuildAndEnvelope(t *testing.T) {
	now := time.Now()
	state := t.TempDir()
	t.Setenv("CHAT_WAKE_STATE_DIR", state)
	hook := filepath.Join(state, "mira")
	require.NoError(t, os.Mkdir(hook, 0o700))
	seen := filepath.Join(hook, "watch-seen.json.owner")
	down := filepath.Join(hook, "down-reported")
	require.NoError(t, os.WriteFile(seen, []byte("999999 run-1"), 0o600))
	require.NoError(t, os.WriteFile(down, []byte("down"), 0o600))
	require.NoError(t, os.Chtimes(seen, now.Add(-time.Hour), now.Add(-time.Hour)))
	require.NoError(t, os.Chtimes(down, now, now))
	obs := inspectAgentChatWakeHook("mira", now)

	mi, err := query.BuildMeshIdentity(nil, query.MeshDoctorInput{
		Slug: "mira", SkipWatcherChecks: obs.active, WakeHookPath: obs.ownerPath,
		WakeHookWarning: obs.warning, WakeHookStatus: obs.status,
		WakeHookRunning: false, Now: now,
	})
	require.NoError(t, err)
	require.Contains(t, mi.Warnings, query.WarnMeshWakeHookDown)
	require.Contains(t, mi.WakeHookStatus, "hook reported the hub down")

	env := envelope.OK("doctor", nil)
	addMeshWarningsToEnvelope(env, mi)
	require.Equal(t, "warning", env.Status)
	require.Contains(t, env.Warnings[0].Message, "wake hook reported down")
}

func TestAgentChatWakeHookSkipsRetiredChecksWhenInstalled(t *testing.T) {
	now := time.Now()
	state := t.TempDir()
	t.Setenv("CHAT_WAKE_STATE_DIR", state)
	hook := filepath.Join(state, "mira")
	require.NoError(t, os.Mkdir(hook, 0o700))
	owner := filepath.Join(hook, "owner")
	require.NoError(t, os.WriteFile(owner, []byte(fmt.Sprintf("%d run-1", os.Getpid())), 0o600))
	require.NoError(t, os.Chtimes(owner, now.Add(-8*24*time.Hour), now.Add(-8*24*time.Hour)))

	mi, err := query.BuildMeshIdentity(nil, query.MeshDoctorInput{
		Slug: "mira", SkipWatcherChecks: true, WakeHookPath: owner,
		WakeHookRunning: true, WakeHookStatus: "running",
		HeartbeatPath: filepath.Join(state, "stale-heartbeat"),
		LastwakePath:  filepath.Join(state, "lastwake"), LastarmPath: filepath.Join(state, "lastarm"), Now: now,
	})
	require.NoError(t, err)
	require.NotContains(t, mi.Warnings, query.WarnMeshHeartbeatStale)
	require.NotContains(t, mi.Warnings, query.WarnMeshWatcherNotRearmed)
}

func TestAgentChatWakeHookDownReportedOnlyWhenNewerThanOwners(t *testing.T) {
	state := t.TempDir()
	t.Setenv("CHAT_WAKE_STATE_DIR", state)
	hook := filepath.Join(state, "mira")
	require.NoError(t, os.Mkdir(hook, 0o700))
	now := time.Now()
	owner := filepath.Join(hook, "owner")
	down := filepath.Join(hook, "down-reported")
	require.NoError(t, os.WriteFile(owner, []byte(fmt.Sprintf("%d run-1", os.Getpid())), 0o600))
	require.NoError(t, os.WriteFile(down, []byte("down"), 0o600))
	require.NoError(t, os.Chtimes(owner, now.Add(-time.Hour), now.Add(-time.Hour)))
	require.NoError(t, os.Chtimes(down, now.Add(-2*time.Hour), now.Add(-2*time.Hour)))
	require.Empty(t, inspectAgentChatWakeHook("mira", now).warning)
	require.NoError(t, os.Chtimes(down, now, now))
	require.Equal(t, query.WarnMeshWakeHookDown, inspectAgentChatWakeHook("mira", now).warning)
}

func TestCollapseUnresolvedAgentWarningsSetsUnknownStatusAndKeepsWarning(t *testing.T) {
	mi := &query.DoctorMeshIdentity{
		Status: query.StatusMeshNotEnrolled, WatcherHeartbeatState: query.HeartbeatUnresolved,
		Warnings: []string{query.WarnMeshNotEnrolled},
	}
	collapseUnresolvedAgentWarnings(mi)
	require.Equal(t, query.StatusMeshUnresolved, mi.Status)
	require.Contains(t, mi.Warnings, query.WarnMeshHeartbeatUnresolved)
}

func TestMeshWarningFixCoversAllWarningShapes(t *testing.T) {
	warnings := []string{
		query.WarnMeshHeartbeatUnresolved, query.WarnMeshKeyMode, query.WarnMeshKeySize,
		query.WarnMeshNotEnrolled, query.WarnMeshNoRegistry, query.WarnMeshRegistryUnreadable,
		query.WarnMeshFreshnessUnchecked, query.WarnMeshUnpinned, query.WarnMeshEnforcementOff,
		query.WarnMeshKeyMismatch, query.WarnMeshRegistryNotSigned, query.WarnMeshHeartbeatStale,
		query.WarnMeshRegistryAging, query.WarnMeshSelfConsistencyFailed, query.WarnMeshUnverifiable,
		query.WarnMeshWatcherNotRearmed, query.WarnMeshWakeHookDown,
		fmt.Sprintf(query.WarnMeshSignerSocketMismatchFmt, "/send.sock", "/session.sock"),
		fmt.Sprintf(query.WarnMeshRegistryDueSoonFmt, "r", 1, 2),
		fmt.Sprintf(query.WarnMeshRegistryStaleFmt, "r", 1),
		fmt.Sprintf(query.WarnMeshRegistryWindowFmt, "r", 1),
	}
	for _, warning := range warnings {
		require.NotEmpty(t, meshWarningFix(warning), warning)
	}
}

// jsonMeshEnvelope decodes the M4-relevant slice of the doctor --json envelope.
type jsonMeshEnvelope struct {
	Status   string `json:"status"`
	Warnings []struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"warnings"`
	Result struct {
		MeshIdentity *struct {
			Authenticated    bool   `json:"authenticated"`
			Status           string `json:"status"`
			KeyPresent       bool   `json:"key_present"`
			PinnedRoot       string `json:"pinned_root"`
			PinnedRootSource string `json:"pinned_root_source"`
			PinnedRootOrigin string `json:"pinned_root_origin"`
		} `json:"mesh_identity"`
	} `json:"result"`
}

// TestDoctorJSON_MeshUnpinnedCarriesAuthenticatedFalseAndWarning is the M4
// end-to-end assertion: with a key present (mesh signal) but NO pin, the --json
// envelope carries status=warning, a structured warning, and
// result.mesh_identity.authenticated=false — and the command exits 0.
func TestDoctorJSON_MeshUnpinnedCarriesAuthenticatedFalseAndWarning(t *testing.T) {
	chdirToTemp(t)
	xdgData := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdgData)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	// Point the daemon URL at a closed loopback port so tier-3 is unreachable and
	// the unpinned path stays deterministic (no live daemon in CI).
	t.Setenv("AGENT_CHAT_DAEMON_URL", "http://127.0.0.1:1")

	// Create a 0600, 64-byte identity key file so a mesh signal exists but there
	// is no anchor → UNPINNED path.
	keyPath := filepath.Join(xdgData, "vaultmind", "identity-signer.key")
	require.NoError(t, os.MkdirAll(filepath.Dir(keyPath), 0o700))
	require.NoError(t, os.WriteFile(keyPath, make([]byte, ed25519.PrivateKeySize), 0o600))

	vault := buildCleanIndexedTestVault(t)
	out, _, err := runRootCmd(t, "doctor", "--vault", vault, "--json")
	require.NoError(t, err, "doctor exits 0 even with a mesh warning")

	var je jsonMeshEnvelope
	require.NoError(t, json.Unmarshal(out.Bytes(), &je))
	require.NotNil(t, je.Result.MeshIdentity, "mesh section present (key signal)")
	require.True(t, je.Result.MeshIdentity.KeyPresent)
	require.False(t, je.Result.MeshIdentity.Authenticated, "M4: authenticated false")
	require.Equal(t, query.StatusMeshUnresolved, je.Result.MeshIdentity.Status)
	require.Equal(t, "warning", je.Status, "M4: status flips to warning")
	require.NotEmpty(t, je.Warnings, "M4: structured warning surfaced for jq")
}

// TestDoctorJSON_NoMeshSignalOmitsSection asserts the section is ABSENT from
// --json when no mesh substrate exists (no key, no anchor, no flag, no daemon).
func TestDoctorJSON_NoMeshSignalOmitsSection(t *testing.T) {
	chdirToTemp(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("AGENT_CHAT_DAEMON_URL", "http://127.0.0.1:1")

	vault := buildCleanIndexedTestVault(t)
	out, _, err := runRootCmd(t, "doctor", "--vault", vault, "--json")
	require.NoError(t, err)

	var je jsonMeshEnvelope
	require.NoError(t, json.Unmarshal(out.Bytes(), &je))
	require.Nil(t, je.Result.MeshIdentity, "section omitted when no mesh signal")
	require.Equal(t, "ok", je.Status)
}

// TestDoctor_MeshFlagPassedForcesSection asserts that passing --mesh-root-pubkey
// alone is a mesh signal that surfaces the section even with no key file.
func TestDoctor_MeshFlagPassedForcesSection(t *testing.T) {
	chdirToTemp(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("AGENT_CHAT_DAEMON_URL", "http://127.0.0.1:1")

	_, rootPriv, err := ed25519.GenerateKey(seedReader("doctor-cmd-flag-root-seed-padding!!"))
	require.NoError(t, err)
	rootPub := rootPriv.Public().(ed25519.PublicKey)

	vault := buildCleanIndexedTestVault(t)
	out, _, err := runRootCmd(t, "doctor", "--vault", vault, "--json",
		"--mesh-root-pubkey", base64.StdEncoding.EncodeToString(rootPub))
	require.NoError(t, err)

	var je jsonMeshEnvelope
	require.NoError(t, json.Unmarshal(out.Bytes(), &je))
	require.NotNil(t, je.Result.MeshIdentity, "section present when --mesh-root-pubkey passed")
	require.False(t, je.Result.MeshIdentity.Authenticated)
}

// --- writeMeshIdentity human rendering --------------------------------------

func TestWriteMeshIdentity_Nil(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, writeMeshIdentity(&buf, nil, false))
	require.Empty(t, buf.String())
}

func TestWriteMeshIdentity_AuthenticatedGreen(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		KeyPresent: true, KeyModeOK: true, KeySizeOK: true,
		SignerReachable: true,
		Authenticated:   true,
		Status:          query.StatusMeshAuthenticated,
		DaemonReachable: true,
		DaemonMode:      query.DaemonModeAdvisoryConfigured,
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	s := buf.String()
	require.Contains(t, s, meshSectionHeader)
	require.Contains(t, s, query.StatusMeshAuthenticated)
	require.Contains(t, s, meshKeyPresentYes)
	require.NotContains(t, s, meshKeyModeBad)
}

func TestWriteMeshIdentity_NamesThePinnedRootAndItsSource(t *testing.T) {
	root := pinKey(t, "root-pin-anchor-seed-padding-xxxx")
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		Status:           query.StatusMeshKeyMismatch,
		PinnedRoot:       b64(root),
		PinnedRootSource: rootPinSourceAnchor,
		PinnedRootOrigin: "/d/network-roots.json",
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	require.Contains(t, buf.String(), "  pinned root: "+shortRoot(b64(root))+" (from enrollment anchor /d/network-roots.json)\n")

	buf.Reset()
	require.NoError(t, writeMeshIdentity(&buf, &query.DoctorMeshIdentity{Status: query.StatusMeshKeyMismatch}, false))
	require.NotContains(t, buf.String(), "pinned root:", "unpinned: no line")
}

func TestWriteMeshIdentity_DaemonReachableAndHeartbeatFresh(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		KeyPresent: true, KeyModeOK: true, KeySizeOK: true,
		Status:                query.StatusMeshNotEnrolled,
		DaemonReachable:       true,
		DaemonMode:            query.DaemonModePlaintext,
		WatcherHeartbeatFresh: true,
		WatcherHeartbeatState: query.HeartbeatFresh,
		WatcherHeartbeatPath:  "/tmp/hb/mesh-watch-mira.heartbeat",
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	s := buf.String()
	require.Contains(t, s, meshDaemonReachable)
	require.Contains(t, s, query.DaemonModePlaintext)
	require.Contains(t, s, meshHeartbeatFresh)
	require.Contains(t, s, "/tmp/hb/mesh-watch-mira.heartbeat",
		"every heartbeat verdict must disclose WHERE it looked — an undisclosed path is how a wrong directory stayed wrong for months")
}

// Renamed from ...DaemonUnreachableNoHeartbeatLine: the old name claimed no
// heartbeat line was printed while the code printed one, and the only assertion
// was that the word "fresh" was absent. Every state now renders exactly one
// line; unreachability of the daemon does not silence the watcher check.
func TestWriteMeshIdentity_DaemonUnreachableStillReportsHeartbeatState(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		Status:                query.StatusMeshSelfConsistentUnpinned,
		DaemonReachable:       false,
		WatcherHeartbeatState: query.HeartbeatAbsent,
		WatcherHeartbeatPath:  "/tmp/hb/mesh-watch-mira.heartbeat",
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	s := buf.String()
	require.Contains(t, s, meshDaemonUnreachable)
	require.NotContains(t, s, meshHeartbeatFresh)
	require.Contains(t, s, meshHeartbeatAbsent, "absent is a named state, not silence")
	require.Contains(t, s, "/tmp/hb/mesh-watch-mira.heartbeat")
}

func TestWriteMeshIdentity_AgentChatStatusPlacesPathAfterStatus(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		Status:                query.StatusMeshSelfConsistentUnpinned,
		WatcherHeartbeatState: query.HeartbeatAgentChatHook,
		WakeHookStatus:        "running", WatcherHeartbeatPath: "/tmp/hook/owner",
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	require.Contains(t, buf.String(), "agent-chat wake hook replaces the watcher; heartbeat checks skipped; running (/tmp/hook/owner)")
	require.NotContains(t, buf.String(), "; checked")
}

// TestWriteMeshIdentity_StalePrintsALine — the old switch printed NOTHING on
// stale, leaving the warning section as the only trace. The line must exist,
// carry the age, and carry the path.
func TestWriteMeshIdentity_StalePrintsALine(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		Status:                query.StatusMeshSelfConsistentUnpinned,
		WatcherHeartbeatState: query.HeartbeatStale,
		WatcherHeartbeatAge:   604800,
		WatcherHeartbeatPath:  "/tmp/hb/mesh-watch-mira.heartbeat",
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	s := buf.String()
	require.Contains(t, s, meshHeartbeatStale)
	require.Contains(t, s, "604800")
	require.Contains(t, s, "/tmp/hb/mesh-watch-mira.heartbeat")
}

// TestWriteMeshIdentity_UnresolvedIsNotAFilesystemVerdict — the deleted string
// "not found" asserted a filesystem fact for a lookup that never ran. The
// unresolved render must say UNKNOWN, and must not claim absence.
func TestWriteMeshIdentity_UnresolvedIsNotAFilesystemVerdict(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		Status:                query.StatusMeshSelfConsistentUnpinned,
		WatcherHeartbeatState: query.HeartbeatUnresolved,
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	s := buf.String()
	require.Contains(t, s, meshHeartbeatUnresolved)
	require.NotContains(t, s, "not found")
	require.NotContains(t, s, meshHeartbeatAbsent)
}

func TestWriteMeshIdentity_KeyAbsentAndSignerUp(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		KeyPresent:      false,
		KeySizeOK:       false,
		SignerReachable: true,
		Status:          query.StatusMeshSelfConsistentUnpinned,
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	s := buf.String()
	require.Contains(t, s, meshKeyPresentNo)
	require.Contains(t, s, meshSignerUp)
}

func TestWriteMeshIdentity_KeySizeBadShown(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		KeyPresent: true, KeyModeOK: true, KeySizeOK: false,
		Status: query.StatusMeshSelfConsistentUnpinned,
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	require.Contains(t, buf.String(), meshKeySizeBad)
}

func TestWriteMeshIdentity_WarningsRendered(t *testing.T) {
	var buf bytes.Buffer
	mi := &query.DoctorMeshIdentity{
		KeyPresent: true, KeyModeOK: false, KeySizeOK: true,
		Status:   query.StatusMeshSelfConsistentUnpinned,
		Warnings: []string{query.WarnMeshKeyMode, query.WarnMeshUnpinned},
	}
	require.NoError(t, writeMeshIdentity(&buf, mi, false))
	s := buf.String()
	require.Contains(t, s, meshKeyModeBad)
	require.Contains(t, s, query.WarnMeshUnpinned)
	require.Contains(t, s, query.WarnMeshKeyMode)
}

// seedReader returns an io.Reader yielding a deterministic 32-byte ed25519 seed
// from a low-entropy string (gitleaks-friendly: no real key material).
func seedReader(seed string) *bytes.Reader {
	b := make([]byte, ed25519.SeedSize)
	copy(b, seed)
	return bytes.NewReader(b)
}

// --- offline registry + anchor auto-discovery end-to-end --------------------

// TestDoctor_MeshOfflineRegistryWithAnchorPin drives the AUTHENTICATED pinned
// path through the cmd layer: an enroll-persisted anchor supplies the pin, and
// --mesh-registry supplies the signed registry offline. With no running signer
// the keyless selfVerify cannot pass, so the honest verdict is key-mismatch (NOT
// green) — proving the cmd layer wires the pin + registry + slug correctly while
// reserving green for a cryptographically proven binding.
func TestDoctor_MeshOfflineRegistryWithAnchorPin(t *testing.T) {
	chdirToTemp(t)
	xdgData := t.TempDir()
	t.Setenv("XDG_DATA_HOME", xdgData)
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("AGENT_CHAT_DAEMON_URL", "http://127.0.0.1:1")

	now := time.Now()
	rootPub, rootPriv, err := ed25519.GenerateKey(seedReader("doctor-cmd-offline-root-seed-pad!!"))
	require.NoError(t, err)
	memberPub, _, err := ed25519.GenerateKey(seedReader("doctor-cmd-offline-member-seed-pad"))
	require.NoError(t, err)

	// Registry binding keys on the BARE slug; the --mesh-slug "agent:mira" below
	// is stripped to "mira" so the prefixed flag still resolves end-to-end.
	regBytes, nid := buildCmdSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	// Persist the OOB anchor where doctor auto-discovers it.
	anchorPath := filepath.Join(xdgData, "vaultmind", "network-roots.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(anchorPath), 0o700))
	require.NoError(t, anchor.Upsert(anchorPath, anchor.NetworkAnchor{
		NetworkID:   nid,
		RootPubKey:  base64.StdEncoding.EncodeToString(rootPub),
		ConfirmedAt: now.Unix(),
	}))

	regFile := filepath.Join(t.TempDir(), "registry.json")
	require.NoError(t, os.WriteFile(regFile, regBytes, 0o644))

	vault := buildCleanIndexedTestVault(t)
	out, _, err := runRootCmd(t, "doctor", "--vault", vault, "--json",
		"--mesh-registry", regFile, "--mesh-slug", "agent:mira")
	require.NoError(t, err)

	var je jsonMeshEnvelope
	require.NoError(t, json.Unmarshal(out.Bytes(), &je))
	require.NotNil(t, je.Result.MeshIdentity)
	require.False(t, je.Result.MeshIdentity.Authenticated,
		"no running signer ⇒ keyless selfVerify cannot prove possession ⇒ never green")
	require.Equal(t, query.StatusMeshKeyMismatch, je.Result.MeshIdentity.Status)
}

// TestDoctor_MeshOfflineRegistryUnreadable asserts a named --mesh-registry file
// that cannot be read is a HARD error (the operator named a specific file).
func TestDoctor_MeshOfflineRegistryUnreadable(t *testing.T) {
	chdirToTemp(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("AGENT_CHAT_DAEMON_URL", "http://127.0.0.1:1")

	vault := buildCleanIndexedTestVault(t)
	_, _, err := runRootCmd(t, "doctor", "--vault", vault,
		"--mesh-registry", filepath.Join(t.TempDir(), "does-not-exist.json"))
	require.Error(t, err)
	require.Contains(t, err.Error(), meshDoctorErrRegistry)
}

// TestDoctor_MeshBadRootPubkeyFlag asserts a malformed --mesh-root-pubkey is a
// hard error (the operator asked for a specific pin).
func TestDoctor_MeshBadRootPubkeyFlag(t *testing.T) {
	chdirToTemp(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("AGENT_CHAT_DAEMON_URL", "http://127.0.0.1:1")

	vault := buildCleanIndexedTestVault(t)
	_, _, err := runRootCmd(t, "doctor", "--vault", vault,
		"--mesh-root-pubkey", "not-valid-base64!!!")
	require.Error(t, err)
	require.Contains(t, err.Error(), meshRootPubkeyFlag+rootPinInvalidSuffix)
}

// buildCmdSignedRegistry roots a one-binding registry for the cmd-layer tests.
func buildCmdSignedRegistry(t *testing.T, rootPub ed25519.PublicKey, rootPriv ed25519.PrivateKey, slug string, memberPub ed25519.PublicKey, now time.Time) ([]byte, string) {
	t.Helper()
	pk, err := registry.NewPublicKey(memberPub)
	require.NoError(t, err)
	reg := registry.Registry{
		Epoch:      1,
		ValidFrom:  now.Add(-time.Hour).Unix(),
		ValidUntil: now.Add(24 * time.Hour).Unix(),
		Agents: []registry.AgentBinding{{
			Slug:                    slug,
			DisplayName:             "Member",
			PubKey:                  pk,
			KeyEpoch:                1,
			ValidFrom:               now.Add(-time.Hour).Unix(),
			ValidUntil:              now.Add(24 * time.Hour).Unix(),
			AuthorizedOriginDaemons: []string{"daemon:local"},
		}},
	}
	env, err := registry.SignRegistry(rootPriv, reg)
	require.NoError(t, err)
	raw, err := registry.MarshalDistribution(env)
	require.NoError(t, err)
	return raw, registry.NetworkID(rootPub)
}

// 2026-09-06: doctor probed a HARDCODED loopback default while the fleet's
// daemon address already lived in agents.yaml — the same ladder this file
// resolves for `identity paths`. After the pre-migration loopback daemon was
// retired, doctor's probe hit a dead port, reported "daemon: unreachable", and
// silently skipped every registry check that depends on the daemon-advertised
// root. That is why doctor stayed green for a day while the whole mesh's
// signed sends were refused for a stale registry.
//
// A guessed address is worse than none: before the retirement the same default
// would have verified a FOSSIL daemon's stale registry and called it healthy.

func TestDoctorDaemonURL_PrefersRegistryOverLoopbackDefault(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte("daemon_url: \"http://100.64.22.69:8080\"\nagents:\n  - slug: agent:mira\n    project_path: "+dir+"\n"), 0o600))

	got := resolveDoctorDaemonURL("", reg, dir)
	require.Equal(t, "http://100.64.22.69:8080", got,
		"the registry's daemon_url must win over any built-in default")
}

func TestDoctorDaemonURL_EnvOverridesRegistry(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte("daemon_url: \"http://registry:8080\"\n"), 0o600))

	require.Equal(t, "http://explicit:9999", resolveDoctorDaemonURL("http://explicit:9999", reg, dir))
}

func TestDoctorDaemonURL_UnresolvedIsEmptyNotAGuess(t *testing.T) {
	dir := t.TempDir()
	require.Empty(t, resolveDoctorDaemonURL("", filepath.Join(dir, "absent.yaml"), dir),
		"with no address anywhere, doctor must report an unresolved agent name")
}

// The whole mesh section was suppressed unless a mesh "signal" existed, and
// daemon-reachability was the signal that carried this deployment. When the
// pre-migration loopback daemon was retired, the section — heartbeat line,
// warnings, everything — silently disappeared for an agent that IS on the
// mesh, because the fleet's real daemon is remote and doctorclient is
// loopback-pinned by design. The mesh then went mute for a day with doctor
// printing nothing about it. A resolved slug means the operator is on the
// mesh; that alone must keep the section visible.

func TestResolveMeshInput_SlugAloneKeepsTheSectionVisible(t *testing.T) {
	require.True(t, meshSignalPresent(meshSignals{slug: "agent:mira"}),
		"a resolved slug is a mesh identity; suppressing the section hides the heartbeat too")
}

func TestResolveMeshInput_NoSignalsStillOmitsTheSection(t *testing.T) {
	require.False(t, meshSignalPresent(meshSignals{}),
		"a machine with no mesh identity at all should not grow a mesh section")
}

func TestResolveMeshInput_DaemonRemainsASignal(t *testing.T) {
	require.True(t, meshSignalPresent(meshSignals{daemonReachable: true}))
}

// Reading the registry file is only useful if doctor knows where it is without
// being told each time. Same ladder as slug and daemon_url: per-agent entry,
// then top-level, then nothing (never a guessed path).

func TestRegistryFileFromAgentsYAML_PerAgentBeatsTopLevel(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	body := "registry_path: /top/registry.json\nagents:\n  - slug: agent:mira\n    project_path: " + dir + "\n    registry_path: /mine/registry.json\n"
	require.NoError(t, os.WriteFile(reg, []byte(body), 0o600))

	require.Equal(t, "/mine/registry.json", registryFileFromAgentsYAML(reg, dir))
}

func TestRegistryFileFromAgentsYAML_FallsBackToTopLevel(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte("registry_path: /top/registry.json\n"), 0o600))

	require.Equal(t, "/top/registry.json", registryFileFromAgentsYAML(reg, dir))
}

func TestRegistryFileFromAgentsYAML_UnsetIsEmpty(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte("daemon_url: http://x:1\n"), 0o600))

	require.Empty(t, registryFileFromAgentsYAML(reg, dir),
		"no declared path means none — doctor must not guess where a trust root lives")
}

// A countdown is only honest if it counts against the bound the HUB actually
// enforces. That number lives in the daemon's config, so the operator declares
// it here; guessing 30 days would produce a confident, wrong countdown — worse
// than none, because someone would plan around it.

func TestRegistryMaxStaleness_DeclaredIsRead(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte("registry_max_staleness_secs: 2592000\n"), 0o600))

	require.Equal(t, int64(2592000), registryMaxStalenessFromAgentsYAML(reg, dir))
}

func TestRegistryMaxStaleness_UndeclaredIsZeroNotAGuess(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	require.NoError(t, os.WriteFile(reg, []byte("daemon_url: http://x:1\n"), 0o600))

	require.Zero(t, registryMaxStalenessFromAgentsYAML(reg, dir),
		"no declared bound means no countdown; a guessed bound is a confident wrong number")
}

// The per-agent bound was declared and documented but never read — an operator
// setting it beside their own registry_path got silence and no error.
func TestRegistryMaxStaleness_PerAgentBeatsTopLevel(t *testing.T) {
	dir := t.TempDir()
	reg := filepath.Join(dir, "agents.yaml")
	body := "registry_max_staleness_secs: 2592000\nagents:\n  - slug: agent:mira\n    project_path: " + dir +
		"\n    registry_max_staleness_secs: 86400\n"
	require.NoError(t, os.WriteFile(reg, []byte(body), 0o600))

	require.Equal(t, int64(86400), registryMaxStalenessFromAgentsYAML(reg, dir),
		"the agent's own declared bound must win, exactly like registry_path and daemon_url")
}

func TestApplyOfflineRegistryRecordsRegistrySource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "registry.json")
	require.NoError(t, os.WriteFile(path, []byte("registry"), 0o600))

	in := &query.MeshDoctorInput{}
	present, err := applyOfflineRegistry(in, path)
	require.NoError(t, err)
	require.True(t, present)
	require.Equal(t, path, in.RegistrySource)
}

// VERIFICATION-REVIEW FINDING: applyOfflineRegistry set RegistryUnread and
// returned registryPresent=false, so with no key, no anchor, no flag and an
// unreachable daemon the whole section was omitted — the new warning computed
// and thrown away. Declaring a registry_path IS a mesh signal.
func TestMeshSignals_UnreadableDeclaredRegistryKeepsTheSectionVisible(t *testing.T) {
	require.True(t, meshSignalPresent(meshSignals{registryUnread: true}),
		"a declared-but-unreadable registry must render, or its warning goes nowhere")
}
