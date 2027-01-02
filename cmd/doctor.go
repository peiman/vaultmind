package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/peiman/vaultmind/.ckeletin/pkg/config"
	"github.com/peiman/vaultmind/internal/cmdutil"
	"github.com/peiman/vaultmind/internal/config/commands"
	"github.com/peiman/vaultmind/internal/embedding"
	"github.com/peiman/vaultmind/internal/envelope"
	"github.com/peiman/vaultmind/internal/experiment"
	"github.com/peiman/vaultmind/internal/hooks"
	"github.com/peiman/vaultmind/internal/index"
	"github.com/peiman/vaultmind/internal/query"
	"github.com/peiman/vaultmind/internal/xdg"
	"github.com/spf13/cobra"
)

// embeddingBackendsDocURL points operators at the backend adoption guide when
// doctor surfaces a degraded (MiniLM) index. One literal so the WARN and any
// future caller never drift on where the upgrade path is documented.
const embeddingBackendsDocURL = "https://github.com/peiman/vaultmind/blob/main/docs/embedding-backends.md"

// staleIndexRemedy is the SSOT re-index remedy line. doctor's stale-index
// drift warning (writeStaleIndex) and heal's "index now stale after apply"
// warning (runWikilinkFix) must name the same command so the operator sees one
// consistent instruction.
const staleIndexRemedy = "vaultmind index --vault <vault>"

// indexRefused is scan.SawNothing while the index still holds rows
// (DoctorIssues.IndexRootBlocked — Principle 7, one predicate). Every
// `vaultmind index` prescription in this report goes through it. The
// reconciliation section names the empty or unwalkable root, once; a
// refused command is not printed again.
func indexRefused(issues *query.DoctorIssues) bool {
	return issues != nil && issues.IndexRootBlocked
}

// indexCommand is a `vaultmind index` prescription, or empty when that
// command would refuse. Callers print their finding without a command
// when this is empty, so the root is named once, under reconciliation.
func indexCommand(issues *query.DoctorIssues, command string) string {
	if indexRefused(issues) {
		return ""
	}
	return command
}

// omitRefusedIndexCommand drops a remedy whose only action is `vaultmind
// index` (the ORT MiniLM line). A remedy that does not name that command,
// such as the pure-Go download path, stays.
func omitRefusedIndexCommand(issues *query.DoctorIssues, text string) string {
	if indexRefused(issues) && strings.Contains(text, "vaultmind index") {
		return ""
	}
	return text
}

// indexRemedy is the instruction under an index finding. When a re-index
// would refuse — the root looked empty or unwalkable — say that, and do not
// prescribe the command that fails. otherwise is the full line used when
// index would run, "run:" included, so that text stays unchanged.
func indexRemedy(issues *query.DoctorIssues, otherwise string) string {
	if indexRefused(issues) {
		return "the vault path looks empty or unwalkable (" + issues.ResolvedRoot + ")"
	}
	return otherwise
}

// brokenReferencesRemedy is the SSOT drill-down command for the broken-
// references count. doctor folds broken_reference findings into the surfaced
// warning rollup, so it must also name the command that lists the per-note
// details (close the loop — hand the next command). frontmatter validate is
// the subcommand that reports broken_reference per-note (FrontmatterValidateMetadata).
const brokenReferencesRemedy = "vaultmind frontmatter validate --vault <path>"

// minilmRemedy returns the upgrade path for a MiniLM-degraded index, branched on
// the binary's embedding backend. On an ORT-built binary the binary is ALREADY
// BGE-M3-capable, so the index↔binary mismatch is fixed by re-embedding — no
// download or build. On a pure-Go binary the binary itself cannot run BGE-M3
// indexing, so the remedy is to get an ORT binary (prebuilt archive or source).
// Naming the right path closes the loop: an adopter holding the good binary but
// a stale MiniLM index (e.g. after the symlink-dylib fix, Siavoush field report
// 2026-06-19) must not be told to re-download what they already have.
func minilmRemedy(backend string) string {
	if backend == embedding.BackendNameORT {
		return "this binary is ORT-capable (no download needed) — rebuild the index for the " +
			"full 4-way BGE-M3 hybrid (dense + sparse + ColBERT):\n" +
			"  vaultmind index --embed --model bge-m3 --full --vault <vault>"
	}
	return "For the full 4-way BGE-M3 hybrid (dense + sparse + ColBERT): on " +
		"darwin-arm64/linux-amd64 download the prebuilt ORT binary from the release " +
		"(no build), or build from source — see:\n  " + embeddingBackendsDocURL
}

var doctorCmd = MustNewCommand(commands.DoctorMetadata, runDoctor)

func init() {
	MustAddToRoot(doctorCmd)
}

// writeEmbeddingStatus prints the vault's semantic-retrieval readiness in a
// human-readable form. When no dense embeddings exist, the output names the
// remedy explicitly so users don't have to read ask's zero-hit hint to
// discover it. When BGE-M3 coverage is imbalanced (some notes missing sparse
// or colbert), a warning line surfaces the failure mode that silently
// compresses hybrid RRF ranking. issues carries the blocked-root gate; nil
// (section tests) means index would run.
func writeEmbeddingStatus(w io.Writer, emb *query.DoctorEmbeddings, issues *query.DoctorIssues, vaultPath string) error {
	if emb == nil {
		return nil
	}
	if !emb.SemanticReady {
		// Backend-agnostic remedy: `--embed` picks the binary's default model
		// (bge-m3 on ORT, minilm on pure-Go). Naming bge-m3 here would be
		// refused on the pure-Go binary `go install` yields. The bge-m3-specific
		// remedy below (modality imbalance) is reachable only on an ORT binary —
		// the minilm branch returns before it. A blocked root skips the command;
		// reconciliation names the root once.
		if _, err := fmt.Fprintf(w,
			"Embeddings: none (%d notes) — keyword-only retrieval\n",
			emb.TotalNotes); err != nil {
			return err
		}
		if err := writeFormatWarnings(w, emb, issues, vaultPath); err != nil {
			return err
		}
		return writeRunLine(w, indexCommand(issues, "vaultmind index --embed --vault <vault>"))
	}
	if _, err := fmt.Fprintf(w,
		"Embeddings: dense %d/%d (%s), sparse %d/%d, colbert %d/%d\n",
		emb.DenseCount, emb.TotalNotes, emb.Model,
		emb.SparseCount, emb.TotalNotes,
		emb.ColBERTCount, emb.TotalNotes); err != nil {
		return err
	}
	if err := writeFormatWarnings(w, emb, issues, vaultPath); err != nil {
		return err
	}
	if emb.RuntimeError != "" {
		// The counts above are true and misleading: the model cannot load, so
		// every ask is keyword-only. Said right under them, where it is read.
		if _, err := fmt.Fprintf(w, embeddingRuntimeDownFmt, emb.RuntimeError); err != nil {
			return err
		}
	}
	if emb.Model == embedding.ModelMiniLM {
		// First-class degraded-recall WARN. A MiniLM index runs 2-lane recall
		// (full-text + dense) and silently lacks BGE-M3's sparse + ColBERT
		// lanes. `go install` yields a pure-Go/MiniLM binary, so an adopter
		// can land here without ever being told their recall is degraded
		// (focalc field report, P1). Name the cliff at the moment it matters,
		// with a remedy tuned to the binary on PATH (minilmRemedy).
		return writeMiniLMWarning(w, issues)
	}
	if emb.Model == "mixed" && len(emb.MixedModel) > 0 {
		// Surface the per-model breakdown explicitly. Without this, the
		// summary line says "(mixed)" which tells the operator something is
		// off but not what fraction is which model. Knowing the split lets
		// the operator decide whether to wait for incremental embed to
		// converge or run a full --embed pass right away. See vaultmind#22.
		parts := make([]string, 0, len(emb.MixedModel))
		for _, m := range emb.MixedModel {
			parts = append(parts, fmt.Sprintf("%d %s", m.Count, m.Model))
		}
		if _, err := fmt.Fprintf(w, "  mixed-model state: %s\n", strings.Join(parts, ", ")); err != nil {
			return err
		}
	}
	if emb.HasModalityImbalance {
		// A pure bge-m3 vault with partial modality coverage converges
		// incrementally (the dimension already matches). A mixed-model vault
		// cannot — the index-time dimension guard refuses an incremental model
		// switch — so it needs a --full purge + re-embed. (A pure-minilm vault
		// never reaches here; it gets the degraded-recall WARN above instead.)
		return writeModalityImbalance(w, emb, issues)
	}
	return nil
}

func writeFormatWarnings(w io.Writer, emb *query.DoctorEmbeddings, issues *query.DoctorIssues, vaultPath string) error {
	if err := writeSparseFormatWarning(w, emb, issues, vaultPath); err != nil {
		return err
	}
	return writeEmbedTextWarning(w, emb, issues, vaultPath)
}

func writeSparseFormatWarning(w io.Writer, emb *query.DoctorEmbeddings, issues *query.DoctorIssues, vaultPath string) error {
	if emb == nil || !emb.SparseFormatStale {
		return nil
	}
	if _, err := fmt.Fprintf(w, "⚠ %s\n", index.SparseFormatStaleNotice); err != nil {
		return err
	}
	return writeRunLine(w, indexCommand(issues, sparseFormatRunCommand(vaultPath)))
}

// sparseFormatRunCommand is the shared stale-sparse remedy with this vault's
// path. An empty path keeps the remedy alone. The words come from
// index.SparseFormatStaleRemedy so doctor, ask, and index name one command.
func sparseFormatRunCommand(vaultPath string) string {
	if vaultPath == "" {
		return index.SparseFormatStaleRemedy
	}
	return index.SparseFormatStaleRemedy + " --vault " + shellWord(vaultPath)
}

func writeEmbedTextWarning(w io.Writer, emb *query.DoctorEmbeddings, issues *query.DoctorIssues, vaultPath string) error {
	if emb == nil || !emb.EmbedTextStale {
		return nil
	}
	if _, err := fmt.Fprintf(w, "⚠ %s\n", index.EmbedTextStaleNotice); err != nil {
		return err
	}
	return writeRunLine(w, indexCommand(issues, embedTextRunCommand(vaultPath)))
}

// embedTextRunCommand is the shared stale-embedding remedy with this vault's
// path. An empty path keeps the remedy alone. The words come from
// index.EmbedTextStaleRemedy so doctor, ask, and index name one command.
func embedTextRunCommand(vaultPath string) string {
	if vaultPath == "" {
		return index.EmbedTextStaleRemedy
	}
	return index.EmbedTextStaleRemedy + " --vault " + shellWord(vaultPath)
}

func writeMiniLMWarning(w io.Writer, issues *query.DoctorIssues) error {
	remedy := omitRefusedIndexCommand(issues, minilmRemedy(doctorBackend()))
	line := "⚠ degraded recall: this vault is indexed with MiniLM — dense-only (2 lanes: full-text + dense)."
	if remedy != "" {
		line += " " + remedy
	}
	_, err := fmt.Fprintln(w, line)
	return err
}

func writeModalityImbalance(w io.Writer, emb *query.DoctorEmbeddings, issues *query.DoctorIssues) error {
	embedCmd := "vaultmind index --embed --model bge-m3 --vault <vault>"
	if emb.Model != embedding.ModelBGEM3 {
		embedCmd = "vaultmind index --full --embed --model bge-m3 --vault <vault>"
	}
	if _, err := fmt.Fprintf(w,
		"⚠ Partial BGE-M3 coverage: %d note(s) missing sparse, %d missing colbert — "+
			"hybrid RRF ranking will be compressed for these notes.\n",
		emb.DenseCount-emb.SparseCount, emb.DenseCount-emb.ColBERTCount); err != nil {
		return err
	}
	return writeRunLine(w, indexCommand(issues, embedCmd))
}

// writeRunLine prints a "run:" prescription. An empty command means index
// would refuse, and the line is omitted so the root is named once elsewhere.
func writeRunLine(w io.Writer, command string) error {
	if command == "" {
		return nil
	}
	_, err := fmt.Fprintf(w, "  run: %s\n", command)
	return err
}

func runDoctor(cmd *cobra.Command, _ []string) error {
	jsonOut := getConfigValueWithFlags[bool](cmd, "json", config.KeyAppDoctorJson)
	summaryOnly := getConfigValueWithFlags[bool](cmd, "summary", config.KeyAppDoctorSummary)
	if getConfigValueWithFlags[bool](cmd, "all", config.KeyAppDoctorAll) {
		root := getConfigValueWithFlags[string](cmd, "root", config.KeyAppDoctorRoot)
		return runDoctorAll(cmd, root, jsonOut, summaryOnly)
	}
	vaultPath := getConfigValueWithFlags[string](cmd, "vault", config.KeyAppDoctorVault)
	return runDoctorCore(cmd, vaultPath, jsonOut, summaryOnly)
}

// runDoctorCore is the doctor health-hub engine, shared by `doctor`,
// `doctor --summary`, and the deprecated `vault status` alias (which forces
// summaryOnly=true). It opens the vault, runs the read-only diagnosis, folds
// in the per-type breakdown + errors/warnings rollup (the merged-in
// `vault status` view, computed via the shared status.go helpers for SSOT),
// then renders JSON or the human report.
func runDoctorCore(cmd *cobra.Command, vaultPath string, jsonOut, summaryOnly bool) error {
	result, indexHash, err := diagnoseVault(cmd, vaultPath)
	if err != nil {
		return err
	}

	if jsonOut {
		env := envelope.OK("doctor", result)
		env.Meta.VaultPath = vaultPath
		env.Meta.IndexHash = indexHash()
		// M4: surface every mesh warning as a structured envelope warning so
		// scripted `jq '.status=="warning"'` / `.warnings[]` catches an
		// unauthenticated (or misconfigured) mesh state. Status flips ok→warning;
		// the exit code stays 0 (doctor's deliberate exit-0-on-warning contract).
		addMeshWarningsToEnvelope(env, result.MeshIdentity)
		return json.NewEncoder(cmd.OutOrStdout()).Encode(env)
	}
	return writeDoctorHuman(cmd.OutOrStdout(), result, summaryOnly)
}

// diagnoseVault opens vaultPath via OpenVaultDBOrWriteErr (which, under --json,
// writes a JSON error envelope and returns ErrAlreadyWritten on failure), runs
// the read-only diagnosis, and returns the populated result plus the vault's
// index hash. The single-vault path (runDoctorCore) uses this; the multi-vault
// path opens vaults itself (so one bad vault can't emit a stray error envelope)
// and shares populateDoctorResult below.
func diagnoseVault(cmd *cobra.Command, vaultPath string) (*query.DoctorResult, func() string, error) {
	vdb, err := cmdutil.OpenVaultDBOrWriteErr(cmd, vaultPath, "doctor")
	if err != nil {
		return nil, noIndexHash, err
	}
	defer vdb.Close()

	result, err := populateDoctorResult(cmd.Context(), vdb, vaultPath, doctorUncommittedDays(cmd))
	if err != nil {
		return nil, noIndexHash, err
	}
	// Contract-B mesh-identity section (single-vault path only — it is about the
	// local agent's identity custody/binding/reachability, independent of the
	// vault). Attached only when a mesh signal exists (nil ⇒ absent from --json).
	if err := populateMeshIdentity(cmd, result); err != nil {
		return nil, noIndexHash, err
	}
	// Backup health. Best-effort: a vault outside git, or a git error, must not
	// fail the whole diagnosis — but "could not tell" is reported by the check
	// itself rather than swallowed here.
	if backup, err := query.CheckBackup(vaultPath, time.Now()); err != nil {
		log.Debug().Err(err).Str("vault", vaultPath).Msg("backup check failed")
	} else {
		result.Backup = backup
	}
	// Citation trust: source_ids pointing at types the vault declares
	// non-authoritative. Silent unless the vault opted in. Best-effort — a
	// query failure must not fail the whole diagnosis.
	if bad, err := query.FindNonAuthoritativeCitations(vdb.DB, vdb.Config); err != nil {
		log.Debug().Err(err).Msg("citation check failed")
	} else {
		result.BadCitations = bad
	}
	return result, vdb.GetIndexHash, nil
}

// populateDoctorResult runs the read-only diagnosis against an already-open
// vault and folds in the per-type breakdown, errors/warnings rollup, and
// hook-drift detection — the full DoctorResult the cmd layer is responsible for
// populating. Shared by the single-vault path (diagnoseVault) and the
// multi-vault path (runDoctorAll) so the diagnosis is computed identically
// (SSOT).
func doctorUncommittedDays(cmd *cobra.Command) int {
	return getConfigValueWithFlags[int](cmd, "uncommitted-days", config.KeyAppDoctorUncommittedDays)
}

func populateDoctorResult(ctx context.Context, vdb *cmdutil.VaultDB, vaultPath string, uncommittedDays int) (*query.DoctorResult, error) {
	result, err := query.Doctor(vdb.DB, vaultPath, vdb.Reg)
	if err != nil {
		return nil, fmt.Errorf("running doctor: %w", err)
	}
	annotateEmbeddingRuntime(ctx, result.Embeddings, doctorBackend())

	// Folder overviews: advice, best-effort — here, so `doctor --all` reports
	// them for every vault as well.
	if ov, err := query.CheckOverviews(vdb.DB); err != nil {
		log.Debug().Err(err).Msg("overview check failed")
	} else {
		result.Overviews = ov
	}

	// Fold in the per-type breakdown + errors/warnings rollup that `vault
	// status` used to produce. Populated here in cmd/ because the vault config
	// and schema registry live on vdb — the same reason HookDrift is populated
	// in this layer. Both come from internal/query/status.go (SSOT).
	if result.Types, err = query.CollectTypeBreakdown(vdb.DB, vdb.Config); err != nil {
		return nil, fmt.Errorf("collecting type breakdown: %w", err)
	}
	// Set ValidationSummary to a non-nil pointer in the cmd path so the JSON
	// envelope distinguishes "validation ran" (&{...}) from "validation not
	// run" (nil, the raw query.Doctor shape). DoctorResult.ValidationSummary is
	// a pointer with omitempty precisely so a raw Doctor result omits the field
	// instead of emitting a false-zero {errors:0,warnings:0}.
	// ValidationSummary is the RAW validation aggregate; the surfaced/actionable
	// count lives in result.issues (SurfacedIssueCounts). These are distinct
	// labeled axes so --json consumers never see two unlabeled "warnings" totals.
	summary, err := query.SummarizeValidationIssues(vdb.DB, vdb.Reg)
	if err != nil {
		return nil, fmt.Errorf("summarizing validation issues: %w", err)
	}
	result.ValidationSummary = &summary

	// Hook-drift detection — embedded canonical vs installed copies in
	// the project's .claude/scripts/. Resolve the project root by
	// walking up from CWD until a .claude/ dir is found (same heuristic
	// Claude Code uses for CLAUDE_PROJECT_DIR). Without walk-up, the
	// check would silently miss drift whenever the user runs `doctor`
	// from a subdirectory. Skipped silently if no project root resolves
	// or filesystem reads fail; doctor is a health summary, not a
	// filesystem-error reporter. Populated here in cmd/ because
	// internal/query and internal/hooks are both business-layer per
	// ADR-009 and cannot depend on each other.
	if projectDir, ok := findProjectRoot(); ok {
		drifted, driftErr := hooks.CompareInstalled(projectDir)
		if driftErr == nil && len(drifted) > 0 {
			result.Issues.HookDrift = len(drifted)
			result.Issues.HookDriftDetails = drifted
		}
		// Legacy `.claude/hooks.json` detection — silent-breakage
		// shape on Claude Code 2.1.129+. Populated alongside drift
		// because they share the same project-root resolution.
		result.Issues.LegacyHooksJSON = hooks.DetectLegacyHooksJSON(projectDir)
	}

	result.MemoryUse = collectMemoryUse(vdb)
	attachDraftReview(result, vdb, vaultPath, uncommittedDays)
	attachGapReview(result, vdb, vaultPath)

	return result, nil
}

// attachDraftReview fills the draft list and the uncommitted-notes check.
// A failure is reported on the result, not by failing doctor: an empty list
// must not be read as "nothing waiting".
func attachDraftReview(result *query.DoctorResult, vdb *cmdutil.VaultDB, vaultPath string, uncommittedDays int) {
	now := time.Now()
	if drafts, err := query.ListDraftNotes(vdb.DB, vaultPath, now); err != nil {
		log.Debug().Err(err).Msg("draft list failed")
		result.Drafts = query.DoctorDrafts{Notes: []query.DoctorDraftNote{}}
	} else {
		result.Drafts = drafts
	}
	if examples, err := query.ListExampleNotes(vdb.DB); err != nil {
		log.Debug().Err(err).Msg("example-notes check failed")
	} else if examples.Count > 0 {
		result.ExampleNotes = &examples
	}
	pending, err := query.CheckUncommittedNotes(vaultPath, uncommittedDays, now)
	if err != nil {
		log.Debug().Err(err).Msg("uncommitted-notes check failed")
		result.UncommittedNotes = query.DoctorUncommitted{
			ThresholdDays: uncommittedDays,
			Notes:         []query.DoctorUncommittedNote{},
			Skipped:       true,
			Reason:        err.Error(),
		}
		return
	}
	result.UncommittedNotes = pending
}

// memoryUseWindowDays is the reporting window for the memory-use section. A
// week smooths a quiet day without averaging away a change worth seeing.
const memoryUseWindowDays = 7

// collectMemoryUse builds the "is this vault actually used" section: how much
// memory was surfaced to an agent, how much of it carried a body, how much was
// then read, and how many notes were written back.
//
// Returns nil when there is no usage log — "not measured" must stay
// distinguishable from a measured zero, or a machine that has never run a hook
// reads identically to one where memory is being ignored.
//
// Populated here because internal/query and internal/experiment are both
// business-layer per ADR-009; the same reason HookDrift is filled in above.
func collectMemoryUse(vdb *cmdutil.VaultDB) *query.DoctorMemoryUse {
	dbPath, err := xdg.DataFile("experiments.db")
	if err != nil {
		return nil
	}
	expDB, err := experiment.OpenExisting(dbPath)
	if err != nil {
		return nil // no log yet, and asking must not create one (#117)
	}
	defer func() { _ = expDB.Close() }()

	use, err := expDB.MemoryUseSince(memoryUseWindowDays)
	if err != nil {
		return nil
	}
	// Nil counts mean the cite query failed. A pointer to zero was measured.
	surfaced, cited := gapClosingCounts(vdb.DB, expDB)
	out := &query.DoctorMemoryUse{
		Scope:           query.UsageScopeMachine,
		WindowDays:      use.WindowDays,
		Injections:      use.Injections,
		BodiesDelivered: use.BodiesDelivered,
		Consumed:        use.Consumed,
		Opened:          use.Opened, Cited: use.Cited, Unknown: use.Unknown,
		GapClosingSurfaced: surfaced,
		GapClosingCited:    cited,
	}
	for _, c := range use.PerCaller {
		out.PerCaller = append(out.PerCaller, query.DoctorCallerUse{
			Caller: c.Caller, Injections: c.Injections, Consumed: c.Consumed,
			Opened: c.Opened, Cited: c.Cited, Unknown: c.Unknown,
		})
	}
	// The write side, from this vault's own index rather than the shared log:
	// banking is per-vault, and the usage log spans every vault on the machine.
	if rate, rateErr := query.BankRateSince(vdb.DB, memoryUseWindowDays); rateErr == nil {
		out.NotesBanked = rate.Added
		out.VaultNotes = rate.Total
	}
	return out
}

// writeDoctorHuman renders a single DoctorResult as the human-readable doctor
// report. Extracted from runDoctorCore so the multi-vault path (runDoctorAll)
// renders each vault with the exact same body (SSOT). summaryOnly suppresses
// the verbose per-link / per-note detail lines.
func writeDoctorHuman(w io.Writer, result *query.DoctorResult, summaryOnly bool) error {
	if _, err := fmt.Fprintf(w,
		"Vault: %s\nNotes: %d (%d domain, %d unstructured)\nUnresolved links: %d\n",
		result.VaultPath, result.TotalFiles, result.DomainNotes,
		result.UnstructuredNotes, result.Issues.UnresolvedLinks); err != nil {
		return err
	}
	if err := writeTypeBreakdown(w, result.Types); err != nil {
		return err
	}
	if err := writeEmbeddingStatus(w, result.Embeddings, &result.Issues, result.VaultPath); err != nil {
		return err
	}
	if err := writeLinkIssues(w, &result.Issues, summaryOnly); err != nil {
		return err
	}
	if err := writeHookDrift(w, &result.Issues, summaryOnly); err != nil {
		return err
	}
	// Two staleness questions, adjacent on purpose: are this project's hook
	// scripts behind the binary, and is the binary itself behind the world.
	if err := writeUpdateNotice(w, resolvedVersion()); err != nil {
		return err
	}
	if err := writeLegacyHooksJSON(w, &result.Issues); err != nil {
		return err
	}
	if err := writeMemoryUse(w, result.MemoryUse); err != nil {
		return err
	}
	if err := writeIndexStatusUnknown(w, result); err != nil {
		return err
	}
	if err := writeIndexReconciliation(w, &result.Issues, summaryOnly); err != nil {
		return err
	}
	if err := writeMissingRawBodies(w, &result.Issues); err != nil {
		return err
	}
	if err := writeStaleIndex(w, &result.Issues, summaryOnly); err != nil {
		return err
	}
	if err := writeBrokenReferences(w, &result.Issues); err != nil {
		return err
	}
	// Contract-B mesh-identity section (conditionally present, like
	// writeEmbeddingStatus — nil ⇒ nothing printed).
	if err := writeMeshIdentity(w, result.MeshIdentity, summaryOnly); err != nil {
		return err
	}
	if err := writeBackupStatus(w, result.Backup); err != nil {
		return err
	}
	if err := writeBadCitations(w, result.BadCitations); err != nil {
		return err
	}
	if err := writeClosingReview(w, result); err != nil {
		return err
	}
	// Errors/warnings rollup — the cold-start bottom line. Counts come from
	// query.ResultSurfacedIssueCounts (SSOT) over the SURFACED result.Issues set
	// PLUS the mesh-identity section's warnings, so the text rollup always agrees
	// with --json. It deliberately does NOT read result.ValidationSummary: that
	// schema-validation AGGREGATE counts findings doctor never renders as text
	// lines (unknown_type, invalid_status) which previously overstated warnings
	// (e.g. "0 errors, 96 warnings") against a --json that surfaced none.
	// result.validation_summary carries the raw aggregate in --json under its
	// own explicitly-named key so the two axes are never confused.
	errCount, warnCount := query.ResultSurfacedIssueCounts(result)
	if _, err := fmt.Fprintf(w, "Issues: %d errors, %d warnings\n", errCount, warnCount); err != nil {
		return err
	}

	// When the raw validation aggregate has findings the text report doesn't
	// surface as lines, note the gap so the operator knows more detail exists in
	// --json (result.validation_summary). This prevents the hidden-state shape
	// where the terminal shows "0 warnings" while --json carries a non-zero
	// aggregate under a different key.
	if result.ValidationSummary != nil {
		// The gap is the raw validation findings doctor does NOT surface as
		// per-item lines (unknown_type / invalid_status). The validation
		// findings that ARE surfaced are exactly MissingRequiredFields +
		// BrokenReferences — so subtract those, NOT the full surfaced rollup
		// (errCount+warnCount). The rollup folds in NON-validation surfaced
		// items (ObsidianIncompatibleLinks, UnresolvedLinks, StaleIndex,
		// HookDrift, mesh) that are absent from the validation-only aggregate;
		// subtracting them under-reported the gap and wrongly suppressed this
		// line when those items were numerous.
		rawTotal := result.ValidationSummary.Errors + result.ValidationSummary.Warnings
		validationSurfaced := result.Issues.MissingRequiredFields + result.Issues.BrokenReferences
		gap := rawTotal - validationSurfaced
		if gap > 0 {
			if _, err := fmt.Fprintf(w,
				"+%d raw validation finding(s) (unknown_type/invalid_status) — see --json result.validation_summary\n",
				gap); err != nil {
				return err
			}
		}
	}
	return nil
}

// meshWarningCode is the structured-warning code for every mesh-identity warning
// emitted into the --json envelope (M4). One code keeps the jq surface stable.
const meshWarningCode = "mesh_identity"

// addMeshWarningsToEnvelope folds each mesh-identity section warning into the
// --json envelope as a structured warning (M4). It flips status ok→warning so
// `jq '.status=="warning"'` catches an unauthenticated/misconfigured mesh state;
// the exit code is unaffected (doctor stays exit-0-on-warning). The top-level
// `result.mesh_identity.authenticated` boolean carries the machine-readable
// authenticity verdict alongside.
func addMeshWarningsToEnvelope(env *envelope.Envelope, mi *query.DoctorMeshIdentity) {
	if mi == nil {
		return
	}
	for _, warn := range mi.Warnings {
		env.AddWarningWithFix(meshWarningCode, warn, "mesh_identity", meshWarningFix(warn))
	}
}

func meshWarningFix(warn string) string {
	switch warn {
	case query.WarnMeshHeartbeatUnresolved:
		return "set AGENT_CHAT_PROJECT_PATH or pass --mesh-slug, then rerun vaultmind doctor"
	case query.WarnMeshKeyMode:
		return "run chmod 600 on the identity key file"
	case query.WarnMeshKeySize:
		return "replace the identity key file with a valid ed25519 private key"
	case query.WarnMeshNotEnrolled:
		return "a network admin runs `vaultmind identity enroll-add` for this agent"
	case query.WarnMeshNoRegistry:
		return "pass --mesh-registry <path> or make the daemon reachable"
	case query.WarnMeshRegistryUnreadable:
		return "correct registry_path in agents.yaml"
	case query.WarnMeshFreshnessUnchecked:
		return "declare registry_path in agents.yaml or pass --mesh-registry <path>"
	case query.WarnMeshUnpinned:
		return "run vaultmind identity enroll or pass --mesh-root-pubkey"
	case query.WarnMeshEnforcementOff:
		return "no action needed"
	}
	switch {
	case strings.HasPrefix(warn, "identity sign-envelope uses signer socket ") &&
		strings.Contains(warn, ", but identity sign-session uses signer socket "):
		return "set app.identitysignsession.signer_socket and app.identitysignenvelope.signer_socket to the same socket, or remove the sign-session one"
	case warn == query.WarnMeshKeyMismatch:
		return "start the signer that holds the registered key"
	case warn == query.WarnMeshRegistryNotSigned:
		return "point --mesh-registry at the signed registry named by registry_path, or fetch /.well-known/vaultmind-directory"
	case warn == query.WarnMeshHeartbeatStale:
		return "start the watcher or rerun claude-code-wake.sh"
	case warn == query.WarnMeshWatcherNotRearmed:
		return "restart the watcher"
	case warn == query.WarnMeshWakeHookDown:
		return "fix the agent-chat connection and rerun claude-code-wake.sh"
	case warn == query.WarnMeshRegistryAging:
		return "set registry_max_staleness_secs in agents.yaml"
	case warn == query.WarnMeshSelfConsistencyFailed, warn == query.WarnMeshUnverifiable:
		return "provide a current signed registry or fix the signature"
	case strings.HasPrefix(warn, "the registry copy at ") && strings.Contains(warn, "has ") && strings.Contains(warn, "left before the hub refuses it"):
		return "update the registry from the hub or re-sign and deploy it"
	case strings.HasPrefix(warn, "the registry copy at ") && strings.Contains(warn, "past the hub's freshness limit"):
		return "if the hub already runs a newer epoch, update this copy, otherwise re-sign and deploy it"
	case strings.HasPrefix(warn, "the registry copy at ") && strings.Contains(warn, "outside its signed validity window"):
		return "use a registry whose signed validity window includes now, then re-sign and deploy it"
	default:
		return ""
	}
}

// writeLinkIssues prints the Obsidian-incompatible and dead-link sections.
// Extracted from runDoctorCore to keep its cyclomatic complexity under the 30
// ceiling (gocyclo) — same shape as writeHookDrift. Under --summary the
// per-link detail lines are suppressed and replaced with a one-line pointer.
func writeLinkIssues(w io.Writer, issues *query.DoctorIssues, summaryOnly bool) error {
	if issues.ObsidianIncompatibleLinks > 0 {
		if _, err := fmt.Fprintf(w, "Obsidian-incompatible links: %d\n", issues.ObsidianIncompatibleLinks); err != nil {
			return err
		}
		if summaryOnly {
			if _, err := fmt.Fprintln(w, "  (run without --summary to see per-link details; fix with: vaultmind doctor heal wikilinks)"); err != nil {
				return err
			}
		} else {
			for _, il := range issues.IncompatibleLinkDetails {
				if _, err := fmt.Fprintf(w, "  %s: [[%s]] → [[%s|%s]]\n",
					il.SourcePath, il.TargetRaw, il.SuggestedFix, il.TargetRaw); err != nil {
					return err
				}
			}
		}
	}
	if issues.PathPseudoIDLinks == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(w, "Dead link references: %d\n", issues.PathPseudoIDLinks); err != nil {
		return err
	}
	if summaryOnly {
		_, err := fmt.Fprintln(w, "  (run without --summary to see per-link details)")
		return err
	}
	for _, pl := range issues.PathPseudoIDDetails {
		if _, err := fmt.Fprintf(w, "  %s: [[%s]] → target file does not exist\n",
			pl.SourcePath, pl.TargetRaw); err != nil {
			return err
		}
	}
	return nil
}

// writeStaleIndex prints the stale-index drift section. Extracted from
// runDoctorCore for the same gocyclo reason. Per-note hash details are
// suppressed under --summary.
func writeStaleIndex(w io.Writer, issues *query.DoctorIssues, summaryOnly bool) error {
	if issues.StaleIndex == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(w,
		"⚠ Stale index: %d note(s) changed since last index pass\n"+
			"  %s\n",
		issues.StaleIndex, indexRemedy(issues, "run: "+staleIndexRemedy)); err != nil {
		return err
	}
	if summaryOnly {
		return nil
	}
	for _, sv := range issues.StaleIndexDetails {
		if _, err := fmt.Fprintf(w, "  %s: current_hash=%s stored_hash=%s\n",
			sv.Path, short(sv.CurrentHash), short(sv.StoredHash)); err != nil {
			return err
		}
	}
	return nil
}

// writeMemoryUse prints whether memory is being used. The surfaced, delivered,
// opened, and cited counts are the shared usage log: every vault on this
// machine. Notes banked are this vault.
//
// It prints on every run with data, not only when something is wrong. The other
// sections are exception reports — silence means healthy — but "nobody is
// reading this vault" produces no exception anywhere: retrieval succeeds,
// doctor is green, and the memory goes unused for months. That is the state
// this line exists to make impossible to miss.
func writeMemoryUse(w io.Writer, m *query.DoctorMemoryUse) error {
	if m == nil || m.Injections == 0 {
		// No usage log, or nothing surfaced yet. A fresh install must not be
		// told its memory is being ignored.
		return nil
	}
	if _, err := fmt.Fprintf(w,
		"Memory use (%dd, all vaults on this machine): %d surfaced → %d delivered → %d opened, %d cited (%d unknown — not measurable from text)\n",
		m.WindowDays, m.Injections, m.BodiesDelivered, m.Opened, m.Cited, m.Unknown); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(w, "gap-closing notes (all vaults on this machine): %s surfaced, %s cited\n",
		gapCountText(m.GapClosingSurfaced), gapCountText(m.GapClosingCited)); err != nil {
		return err
	}
	if m.BodiesDelivered == 0 {
		// The distinction that decides what to fix: text that was never handed
		// over cannot have been ignored.
		if _, err := fmt.Fprintln(w,
			"  ⚠ no bodies recorded as delivered — historical delivery may be unknown; "+
				"new pointers-only events record withholding"); err != nil {
			return err
		}
	}
	for _, c := range m.PerCaller {
		if _, err := fmt.Fprintf(w, "  %-28s %d surfaced, %d opened, %d cited (%d unknown)\n",
			c.Caller, c.Injections, c.Opened, c.Cited, c.Unknown); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(w, "  banked (%dd): %d note(s) of %d in this vault\n",
		m.WindowDays, m.NotesBanked, m.VaultNotes); err != nil {
		return err
	}
	return nil
}

// writeIndexStatusUnknown prints the one state the rest of the report cannot
// express: the disk reconciliation did not run at all.
//
// Silence is not available here. Every other index finding prints a ⚠ line and
// says nothing when the vault is healthy — so a silent "unknown" is
// indistinguishable from a clean bill of health, which is exactly the collapse
// (could-not-check read as checked-and-current) that this whole section exists
// to undo. The status line appears ONLY in that state; a current or stale
// vault is already described by the lines around it.
func writeIndexStatusUnknown(w io.Writer, result *query.DoctorResult) error {
	if result.IndexStatus != query.IndexStatusUnknown {
		return nil
	}
	_, err := fmt.Fprintf(w,
		"⚠ Index status could not be checked because the vault could not be reconciled against disk\n"+
			"  %s\n"+
			"  run `vaultmind index --vault <vault>` after fixing the reported problem; findings below are not reliable\n",
		result.IndexStatusReason)
	return err
}

// writeIndexReconciliation prints the other three ways the index can stop
// describing the vault: rows whose file is gone, files with no row, and one id
// claimed by two files on disk. Every one of these was previously invisible —
// two were checks that could not fail and the third was never checked at all —
// so each prints the PATHS, not just a count. A count with no path is what H1
// was about.
func writeIndexReconciliation(w io.Writer, issues *query.DoctorIssues, summaryOnly bool) error {
	if issues.OrphanedEntries > 0 {
		if _, err := fmt.Fprintf(w,
			"⚠ Orphaned index entries: %d note(s) indexed but gone from disk\n"+
				"  %s\n",
			issues.OrphanedEntries, indexRemedy(issues, "they still answer queries and cannot be opened; run: "+staleIndexRemedy)); err != nil {
			return err
		}
		if !summaryOnly {
			for _, o := range issues.OrphanedEntryDetails {
				if _, err := fmt.Fprintf(w, "  %s (id: %s)\n", o.Path, o.NoteID); err != nil {
					return err
				}
			}
		}
	}
	if issues.UnindexedFiles > 0 {
		if _, err := fmt.Fprintf(w,
			"⚠ Unindexed files: %d note(s) on disk with no index entry\n"+
				"  %s\n",
			issues.UnindexedFiles, indexRemedy(issues, "they are in no query result; run: "+staleIndexRemedy)); err != nil {
			return err
		}
		if !summaryOnly {
			for _, path := range issues.UnindexedFileDetails {
				if _, err := fmt.Fprintf(w, "  %s\n", path); err != nil {
					return err
				}
			}
		}
	}
	if len(issues.DuplicateIDDetails) > 0 {
		if _, err := fmt.Fprintf(w,
			"⚠ Duplicate ids on disk: %d id(s) claimed by more than one file\n"+
				"  only one file per id is indexed; the others are absent from memory\n",
			len(issues.DuplicateIDDetails)); err != nil {
			return err
		}
		if !summaryOnly {
			for _, d := range issues.DuplicateIDDetails {
				if _, err := fmt.Fprintf(w, "  %q: %s\n", d.ID, strings.Join(d.Paths, ", ")); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// writeBrokenReferences prints the broken-references section. doctor folds
// broken_reference findings (explicit_relation edges pointing to non-existent
// notes) into the surfaced WARNING rollup, but carries only the aggregate
// count — not the per-note list. Without this line the rollup would show "N
// warnings" with nothing to back N. The line hands the operator the command
// that lists the per-note details (frontmatter validate). One line always —
// there are no per-note details here to suppress under --summary, so it takes
// no summaryOnly flag (same shape as writeLegacyHooksJSON).
func writeBrokenReferences(w io.Writer, issues *query.DoctorIssues) error {
	if issues.BrokenReferences == 0 {
		return nil
	}
	_, err := fmt.Fprintf(w,
		"Broken references: %d (run `%s` for the per-note details)\n",
		issues.BrokenReferences, brokenReferencesRemedy)
	return err
}

// writeTypeBreakdown prints the per-type note counts (with each type's valid
// statuses when defined) that `vault status` used to produce — now folded
// into the doctor health hub. Types are printed in sorted order so the output
// is deterministic. Nothing is printed when the vault has no registered types.
func writeTypeBreakdown(w io.Writer, types map[string]query.StatusTypeInfo) error {
	if len(types) == 0 {
		return nil
	}
	names := make([]string, 0, len(types))
	for name := range types {
		names = append(names, name)
	}
	sort.Strings(names)
	if _, err := fmt.Fprintf(w, "Types: %d\n", len(types)); err != nil {
		return err
	}
	for _, name := range names {
		ti := types[name]
		if len(ti.Statuses) > 0 {
			if _, err := fmt.Fprintf(w, "  %s: %d note(s) [statuses: %s]\n",
				name, ti.Count, strings.Join(ti.Statuses, ", ")); err != nil {
				return err
			}
			continue
		}
		if _, err := fmt.Fprintf(w, "  %s: %d note(s)\n", name, ti.Count); err != nil {
			return err
		}
	}
	return nil
}

// findProjectRoot walks up from CWD looking for a directory that
// contains a `.claude/` subdir — that's the project root from
// Claude Code's perspective (matches CLAUDE_PROJECT_DIR resolution).
// Returns ok=false if CWD is unavailable or no .claude/ ancestor
// exists; doctor surfaces drift only when there's something to check.
func findProjectRoot() (string, bool) {
	dir, err := os.Getwd()
	if err != nil {
		return "", false
	}
	for {
		if info, statErr := os.Stat(filepath.Join(dir, ".claude")); statErr == nil && info.IsDir() {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// writeHookDrift prints the hook-drift section to w. Extracted from
// runDoctor to keep its cyclomatic complexity under the 30 ceiling
// (gocyclo) — same shape as writeEmbeddingStatus.
func writeHookDrift(w io.Writer, issues *query.DoctorIssues, summaryOnly bool) error {
	if issues.HookDrift == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(w,
		"⚠ Hook drift: %d hook script(s) differ from the embedded canonical\n"+
			"  run: vaultmind hooks install --force .\n",
		issues.HookDrift); err != nil {
		return err
	}
	if summaryOnly {
		return nil
	}
	for _, name := range issues.HookDriftDetails {
		if _, err := fmt.Fprintf(w, "  drifted: .claude/scripts/%s\n", name); err != nil {
			return err
		}
	}
	return nil
}

// writeLegacyHooksJSON warns when `.claude/hooks.json` exists at the
// project root. That standalone file is silently broken on Claude
// Code 2.1.129+; the resolution is migration into settings.json.
// No --summary suppression — the warning is one line, always relevant.
func writeLegacyHooksJSON(w io.Writer, issues *query.DoctorIssues) error {
	if !issues.LegacyHooksJSON {
		return nil
	}
	_, err := fmt.Fprintf(w,
		"⚠ Legacy hooks.json: .claude/hooks.json exists but is silently ignored on Claude Code 2.1.129+\n"+
			"  fix: merge its contents into .claude/settings.json under a top-level `hooks` key, then delete hooks.json\n",
	)
	return err
}

// short truncates a sha256 hex string to its first 8 chars for
// human-readable display. Full hashes are still in the JSON envelope
// for consumers that need exact comparison.
func short(hash string) string {
	if len(hash) > 8 {
		return hash[:8]
	}
	return hash
}

// writeBackupStatus prints the one line that says whether this vault exists
// anywhere but this disk.
//
// It prints on EVERY state, including the healthy one. The failure it guards
// against is a remote that quietly stops receiving, and a check that is silent
// when things are fine is indistinguishable from one that has stopped running
// — which is precisely how 42 commits sat on a single laptop for 28 days.
func writeBackupStatus(w io.Writer, b *query.DoctorBackup) error {
	if b == nil {
		return nil
	}
	var line string
	switch b.State {
	case query.BackupStateNoRepo:
		line = "Backup:      this vault is not in a git repository; run `git init` and push it to a remote"
	case query.BackupStateNoUpstream:
		line = "Backup:      " + query.WarnBackupNoUpstream
	case query.BackupStateBehind:
		line = fmt.Sprintf("Backup:      "+query.WarnBackupBehindFmt+" (%s)",
			b.Unpushed, b.OldestUnpushedDays, b.Upstream)
	default:
		line = fmt.Sprintf("Backup:      current — %s", b.Upstream)
	}
	_, err := fmt.Fprintf(w, "%s\n", line)
	return err
}

// writeOverviews names the big folders without an overview, with the command
// that writes one for the first, and the overviews their folder has outgrown.
// Advice, not an issue: it does not count toward errors or warnings.
func writeOverviews(w io.Writer, h *query.OverviewHealth, vaultPath string) error {
	if h == nil || (len(h.Missing) == 0 && len(h.Stale) == 0) {
		return nil
	}
	if len(h.Missing) > 0 {
		names := make([]string, len(h.Missing))
		for i, f := range h.Missing {
			names[i] = fmt.Sprintf("%s/ (%d)", f.Folder, f.Notes)
		}
		first := h.Missing[0].Folder
		title := path.Base(first)
		title = strings.ToUpper(title[:1]) + title[1:]
		// The file is named after the folder's path: note create takes the id
		// from the file name, so every folder's "overview.md" would share one.
		file := strings.ToLower(strings.ReplaceAll(first, "/", "-")) + "-overview.md"
		if _, err := fmt.Fprintf(w, "Overviews:   %d folders without one: %s\n"+
			"  The map shows a folder's overview beside it. Write one, first sentence = what the folder covers:\n"+
			"  vaultmind note create %q --type overview --field title=%q --body \"<what the folder covers, in one sentence first>\" --vault %q\n",
			len(h.Missing), strings.Join(names, ", "), first+"/"+file, title, vaultPath); err != nil {
			return err
		}
	}
	for _, s := range h.Stale {
		if _, err := fmt.Fprintf(w, "  ⚠ %s is stale: %d of its folder's %d notes changed since — update it\n",
			s.Overview, s.Changed, s.Notes); err != nil {
			return err
		}
	}
	return nil
}

// writeBadCitations names every citation that is not allowed to be evidence.
//
// Both notes, every time. "3 bad citations" tells you a number; it does not
// tell you which claim in your vault is resting on something nobody reviewed.
func writeBadCitations(w io.Writer, bad []query.BadCitation) error {
	if len(bad) == 0 {
		return nil
	}
	if _, err := fmt.Fprintf(w, "Citations:   %d citing non-authoritative types\n", len(bad)); err != nil {
		return err
	}
	for _, c := range bad {
		if _, err := fmt.Fprintf(w, "  ⚠ %s cites %s (type %q — raw material, not a source)\n",
			c.NoteID, c.SourceID, c.SourceType); err != nil {
			return err
		}
	}
	return nil
}

// embeddingRuntimeDownFmt is the doctor line for a runtime that will not start.
// The session-start health hook matches "semantic search is unavailable".
const embeddingRuntimeDownFmt = "⚠ semantic search is unavailable because the embedding runtime failed to start (%s); ask falls back to keyword-only. Usually an ONNX Runtime older than 1.29 next to the binary or on the library path; replace it with the one from the release archive.\n"

// doctorBackend is embedding.BackendName, swappable in tests: they run on the
// pure-Go build, where the runtime check is (correctly) skipped. The MiniLM
// remedy reads it too, so a test can stand in for an ORT binary.
var doctorBackend = embedding.BackendName

// checkEmbeddingRuntime is embedding.CheckRuntime, swappable in tests.
var checkEmbeddingRuntime = embedding.CheckRuntime

// runtimeCheck memoises the check: the runtime is per process, and doctor
// --all diagnoses many vaults in one. Starting and stopping ORT once per vault
// would also press against hugot's one-session-per-process rule.
var runtimeCheck struct {
	sync.Once
	err error
}

// annotateEmbeddingRuntime records on emb whether the embedding runtime starts.
// Only for a BGE-M3 index on the ORT build: a MiniLM index or a pure-Go binary
// has no native runtime to be the wrong version.
func annotateEmbeddingRuntime(ctx context.Context, emb *query.DoctorEmbeddings, backend string) {
	// "mixed" loads BGE-M3 too (detectEmbedderForDB prefers it), so it needs
	// the runtime as much as a pure BGE-M3 index does.
	loadsBGEM3 := emb != nil && (emb.Model == embedding.ModelBGEM3 || emb.Model == query.EmbeddingModelMixed)
	if !loadsBGEM3 || !emb.SemanticReady || backend != embedding.BackendNameORT {
		return
	}
	runtimeCheck.Do(func() { runtimeCheck.err = checkEmbeddingRuntime(ctx) })
	if runtimeCheck.err != nil {
		emb.RuntimeError = runtimeCheck.err.Error()
	}
}

// writeMissingRawBodies points upgraded vaults at the existing incremental backfill.
// A blocked root keeps the count and does not prescribe the command index refuses.
func writeMissingRawBodies(w io.Writer, issues *query.DoctorIssues) error {
	if issues == nil || issues.MissingRawBodies == 0 {
		return nil
	}
	line := fmt.Sprintf("  ⚠ %d notes have no stored body as written", issues.MissingRawBodies)
	if cmd := indexCommand(issues, "vaultmind index"); cmd != "" {
		line += " — run " + cmd
	}
	_, err := fmt.Fprintln(w, line)
	return err
}
