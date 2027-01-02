// Package query provides read-only vault diagnostics and search operations.
package query

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/peiman/vaultmind/internal/index"
	"github.com/peiman/vaultmind/internal/schema"
)

// DoctorResult is the JSON-serializable output of the doctor command.
//
// Types and ValidationSummary carry the per-type breakdown and raw validation
// aggregate that `vault status` used to produce. doctor is now the single
// health hub, so the cold-start view (`doctor --summary`) and the read-only
// diagnosis (`doctor`) both surface them. They are populated by the cmd layer
// (which holds the vault config + schema registry) via the shared status.go
// helpers — the same place HookDrift is populated — so query.Doctor's
// signature stays stable.
//
// ValidationSummary is a POINTER with omitempty so the unmeasured state (a
// raw query.Doctor call with no schema registry — e.g. the query-layer tests)
// omits the field entirely. The earlier non-pointer struct always serialized a
// false-zero {errors:0,warnings:0}, indistinguishable from a measured-healthy
// vault. nil now means "validation not run"; a non-nil &{0,0} means "ran, found
// nothing". Types likewise stays omitempty (empty map => omitted).
//
// ValidationSummary (JSON: "validation_summary") holds the RAW schema-validation
// aggregate — all ValidateResult.Issues bucketed by severity. It may be larger
// than the surfaced result.issues set because it includes unknown_type /
// invalid_status findings the text report never renders as per-item lines.
// These are distinct labeled axes: validation_summary is the raw aggregate;
// result.issues is the surfaced/actionable set.
type DoctorResult struct {
	VaultPath         string `json:"vault_path"`
	TotalFiles        int    `json:"total_files"`
	DomainNotes       int    `json:"domain_notes"`
	UnstructuredNotes int    `json:"unstructured_notes"`
	IndexStatus       string `json:"index_status"`
	// IndexStatusReason is set only when IndexStatus is "unknown": what stopped
	// the disk reconciliation from running. Absent otherwise.
	IndexStatusReason string                    `json:"index_status_reason,omitempty"`
	Embeddings        *DoctorEmbeddings         `json:"embeddings,omitempty"`
	Types             map[string]StatusTypeInfo `json:"types,omitempty"`
	ValidationSummary *StatusIssuesSummary      `json:"validation_summary,omitempty"`
	Issues            DoctorIssues              `json:"issues"`

	// MemoryUse is the "is this vault actually used" section: notes surfaced to
	// an agent, how many carried a body, how many were then read, and how many
	// notes were banked. A POINTER with omitempty, on the same principle as
	// ValidationSummary — nil means "not measured" (no usage log on this
	// machine), which must stay distinguishable from a measured zero.
	//
	// It lives on doctor rather than only in `experiment memory` because a
	// number behind a command nobody remembers to run is the same failure as a
	// pointer nobody follows. This is the health hub; this is health.
	MemoryUse *DoctorMemoryUse `json:"memory_use,omitempty"`

	// MeshIdentity is the Contract-B identity-health section. It is a POINTER
	// with omitempty so it is ABSENT from --json unless a mesh signal exists
	// (identity key file present, an anchor exists, a --mesh-* flag passed, or
	// the daemon is reachable). Populated by the cmd layer (paths come from xdg +
	// flags + env). nil ⇒ no mesh substrate, the section is omitted entirely.
	MeshIdentity *DoctorMeshIdentity `json:"mesh_identity,omitempty"`

	// Backup is the "does this vault exist anywhere but this disk" section.
	// Populated by the cmd layer, same arrangement as MeshIdentity. A vault is
	// the one artifact here that cannot be rebuilt, so this is health.
	Backup *DoctorBackup `json:"backup,omitempty"`

	// BadCitations are source_ids edges pointing at types the vault declares
	// non-authoritative — evidence that is not allowed to be evidence. Empty
	// unless the vault opted in by declaring a type non-authoritative.
	BadCitations []BadCitation `json:"bad_citations,omitempty"`

	// Overviews names big folders without an overview note and overviews
	// their folder has outgrown. Advice: not counted as an issue.
	Overviews *OverviewHealth `json:"overviews,omitempty"`

	// Drafts are notes waiting to be accepted: status is exactly "draft".
	// Accepting one is flipping that status. Listed here, not counted as an
	// issue. Omitted until the cmd layer measured them (a nil Notes slice).
	Drafts DoctorDrafts `json:"drafts,omitempty"`

	// ExampleNotes are the starter notes init wrote (tagged example). Advice:
	// delete them or keep them. Not counted as an issue. Omitted when there
	// are none, so a vault without them keeps its doctor JSON unchanged.
	ExampleNotes *DoctorExampleNotes `json:"example_notes,omitempty"`

	// UncommittedNotes are markdown files git reports as untracked or modified
	// whose working-tree mtime is older than the threshold. Skipped is set when
	// the vault is not a git repository, so an empty list is not "clean".
	// Omitted until measured.
	UncommittedNotes DoctorUncommitted `json:"uncommitted_notes,omitempty"`

	// Gaps is the knowledge-gap meter. Nil means the cmd layer did not measure
	// it, so existing doctor JSON stays unchanged. A measured report is present
	// even when every count is zero.
	Gaps *DoctorGaps `json:"gaps,omitempty"`

	// GapLoop is the two-week claim in one object: gaps opened, gaps closed,
	// median days to close, and how many gap-closing notes were cited.
	// Nil means unmeasured. A measured object keeps every key. A null median
	// means nothing has closed. A null cite count means the usage log was
	// absent or the cite query failed; a measured zero stays 0.
	GapLoop *DoctorGapLoop `json:"gap_loop,omitempty"`

	// Pinned is the set a session start loads. Nil means unmeasured, which is
	// a hand-built result in a test. Doctor always sets it. Tokens is the cost
	// of the whole bodies, and Budget is the session-start ceiling. OverBudget
	// is Tokens above that ceiling; landing on it is not over.
	Pinned *DoctorPinned `json:"pinned,omitempty"`
}

// UsageScopeMachine marks counts read from the shared usage log. That log
// covers every vault on this machine, not the vault doctor was pointed at.
const UsageScopeMachine = "machine"

// DoctorGapLoop is the claim meter. MedianDaysToClose is null, not omitted,
// when nothing has closed. GapClosingCited is null, not omitted, when the
// cite was not measured, so a reader can tell "unmeasured" from "zero".
// Scope applies to the cite: opened, closed, and the median are this vault.
type DoctorGapLoop struct {
	Scope             string   `json:"scope,omitempty"`
	Opened            int      `json:"opened"`
	Closed            int      `json:"closed"`
	MedianDaysToClose *float64 `json:"median_days_to_close"`
	GapClosingCited   *int     `json:"gap_closing_cited"`
}

// DoctorGaps is the additive gap section. Notes lists open gaps. Opened
// counts open and closed. MedianDaysToClose is omitted when nothing is closed.
// Possible is a count of weak asks in local state, not a note.
type DoctorGaps struct {
	Notes             []DoctorGapNote `json:"notes"`
	Opened            int             `json:"opened"`
	Closed            int             `json:"closed"`
	MedianDaysToClose *float64        `json:"median_days_to_close,omitempty"`
	Possible          int             `json:"possible"`
	PossibleSince     string          `json:"possible_since,omitempty"`
}

// DoctorGapNote is one open gap.
type DoctorGapNote struct {
	ID       string `json:"id"`
	Question string `json:"question"`
	AgeDays  int    `json:"age_days"`
}

// DoctorMemoryUse is the memory-usage rollup doctor prints. Populated by the
// cmd layer (which owns the experiment-DB handle) so query.Doctor's signature
// stays stable — the same arrangement HookDrift and MeshIdentity use.
type DoctorMemoryUse struct {
	// Scope is "machine" when these counts come from the shared usage log.
	// NotesBanked and VaultNotes are this vault. Omitted until set.
	Scope           string `json:"scope,omitempty"`
	WindowDays      int    `json:"window_days"`
	Injections      int    `json:"injections"`
	BodiesDelivered int    `json:"bodies_delivered"`
	Consumed        int    `json:"consumed"` // Legacy read-window count; retained for compatibility.
	Opened          int    `json:"opened"`
	Cited           int    `json:"cited"`
	Unknown         int    `json:"unknown"`
	NotesBanked     int    `json:"notes_banked"`
	VaultNotes      int    `json:"vault_notes"`
	// Gap-closing counts share the memory-use window. Nil is unmeasured
	// (no log, or the cite query failed). A pointer to zero is a measurement,
	// so the keys stay present either way.
	GapClosingSurfaced *int `json:"gap_closing_surfaced"`
	GapClosingCited    *int `json:"gap_closing_cited"`
	// PerCaller is each hook's own evidence. The aggregate hides which of the
	// three injection points is earning its tokens, and they are different bets:
	// session-start, mid-task, and compaction.
	PerCaller []DoctorCallerUse `json:"per_caller,omitempty"`
}

// DoctorCallerUse is one hook's slice of the rollup.
type DoctorCallerUse struct {
	Caller     string `json:"caller"`
	Injections int    `json:"injections"`
	Consumed   int    `json:"consumed"`
	Opened     int    `json:"opened"`
	Cited      int    `json:"cited"`
	Unknown    int    `json:"unknown"`
}

// ConsumedRate is consumed/injections, 0 when nothing was surfaced.
func (m DoctorMemoryUse) ConsumedRate() float64 {
	if m.Injections == 0 {
		return 0
	}
	return float64(m.Consumed) / float64(m.Injections)
}

// DoctorEmbeddings reports the vault's semantic-retrieval readiness. Surfaces
// which embedding lanes are populated so a user can diagnose a keyword-only
// fallback at a glance without running an ask query and hitting zero hits.
//
// HasModalityImbalance flags the failure mode where a BGE-M3 vault has dense
// embeddings but some notes are missing sparse or colbert. Under hybrid RRF
// this silently compresses ranking: a partially-covered note at rank 1 in 2
// lanes loses to a ubiquitous rank-3 note across 4 lanes. Dense-only vaults
// (MiniLM) are never flagged — sparse/colbert don't apply to that model.
// EmbeddingModelMixed is DoctorEmbeddings.Model for an index holding more than
// one embedding model.
const EmbeddingModelMixed = "mixed"

type DoctorEmbeddings struct {
	TotalNotes           int    `json:"total_notes"`
	DenseCount           int    `json:"dense_count"`
	SparseCount          int    `json:"sparse_count"`
	ColBERTCount         int    `json:"colbert_count"`
	Model                string `json:"model"` // "bge-m3", "minilm", "mixed", or "" when no dense embeddings
	SemanticReady        bool   `json:"semantic_ready"`
	HasModalityImbalance bool   `json:"has_modality_imbalance"`
	// MixedModel is non-nil when the vault has notes embedded with more than
	// one model (e.g. mid-upgrade from MiniLM to BGE-M3). Each entry pairs a
	// model name with its row count. When set, Model == "mixed". Surfacing
	// this explicitly prevents the silent-failure shape where doctor reports
	// "bge-m3" while half the rows are still MiniLM. See vaultmind#22.
	MixedModel []DoctorModelBreakdown `json:"mixed_model,omitempty"`
	// RuntimeError is set when the embeddings exist but the runtime that
	// would load their model fails to start — semantic search is down while
	// every count above looks healthy. Populated by the cmd layer.
	RuntimeError string `json:"runtime_error,omitempty"`
	// SparseFormatStale is true when stored sparse vectors predate the format
	// that drops CLS, SEP, PAD, and UNK. Absent when current or when the vault
	// has no sparse vectors. schema_version stays v1.
	SparseFormatStale bool `json:"sparse_format_stale,omitempty"`
	// EmbedTextStale is true when stored vectors predate the current embed format.
	// Absent when current or when the vault has no dense vectors.
	EmbedTextStale bool `json:"embed_text_stale,omitempty"`
}

// DoctorModelBreakdown is one entry in DoctorEmbeddings.MixedModel.
type DoctorModelBreakdown struct {
	Model string `json:"model"` // "bge-m3", "minilm", or "unknown"
	Count int    `json:"count"`
}

// DoctorIssues holds counts of vault health issues.
type DoctorIssues struct {
	// MissingRawBodies counts pre-migration notes awaiting a plain index backfill.
	MissingRawBodies          int                `json:"missing_raw_bodies"`
	DuplicateIDs              int                `json:"duplicate_ids"`
	BrokenReferences          int                `json:"broken_references"`
	MissingRequiredFields     int                `json:"missing_required_fields"`
	MalformedMarkers          int                `json:"malformed_markers"`
	UnresolvedLinks           int                `json:"unresolved_links"`
	NotesMissingIDOrType      int                `json:"notes_missing_id_or_type"`
	UnresolvedLinkDetails     []UnresolvedLink   `json:"unresolved_link_details,omitempty"`
	ObsidianIncompatibleLinks int                `json:"obsidian_incompatible_links"`
	IncompatibleLinkDetails   []IncompatibleLink `json:"incompatible_link_details,omitempty"`
	PathPseudoIDLinks         int                `json:"path_pseudo_id_links"`
	PathPseudoIDDetails       []UnresolvedLink   `json:"path_pseudo_id_details,omitempty"`

	// StaleIndex counts domain notes whose current file content hash
	// differs from the indexer's stored hash — i.e. notes edited AFTER
	// the last `vaultmind index` pass. The operator-visible signal that
	// downstream artifacts (index, embeddings, marker sections) are out
	// of sync with the source. See DetectContentDrift for the detection
	// contract.
	//
	// Replaced an earlier mtime-based detector that produced ~95% false
	// positives on real vaults — git checkouts/branch switches/pulls
	// bump mtime without touching content, and the prior signal could
	// not distinguish "edited" from "VCS-touched". Hash comparison is
	// precise: only actual content edits trigger drift.
	StaleIndex        int            `json:"stale_index"`
	StaleIndexDetails []ContentDrift `json:"stale_index_details,omitempty"`

	// OrphanedEntries counts index rows whose file is gone from disk. Until the
	// next incremental pass sweeps them they answer queries and cannot be
	// opened. Previously invisible: the drift detector `continue`d on the read
	// error, and its own test was named DeletedFileSilent.
	OrphanedEntries      int             `json:"orphaned_entries"`
	OrphanedEntryDetails []OrphanedEntry `json:"orphaned_entry_details,omitempty"`

	// UnindexedFiles counts *.md files on disk with no index row — notes that
	// are in no query result. total_files cannot reveal them: that count comes
	// from the database, so a never-indexed note is not even a mismatch.
	// Symlinks the scanner refused are NOT counted here; see IndexTruth.Skipped.
	UnindexedFiles       int      `json:"unindexed_files"`
	UnindexedFileDetails []string `json:"unindexed_file_details,omitempty"`

	// DuplicateIDDetails names each contested id and every file claiming it.
	// The counter above it used to come from a SQL query against a UNIQUE
	// column, which is structurally zero; this comes from the disk, which is
	// the only place the collision is visible.
	DuplicateIDDetails []DuplicateOnDisk `json:"duplicate_id_details,omitempty"`

	// HookDrift counts Claude Code hook scripts in the project's
	// `.claude/scripts/` whose bytes differ from the embedded canonical
	// in `internal/hookscripts/`. Surfaces "the foundation has rotted"
	// — copies were edited, or the binary was upgraded but old copies
	// linger. Resolution: `vaultmind hooks install --force <project>`.
	// Populated by cmd/doctor.go (project dir comes from there); query
	// layer keeps the type but doesn't import internal/hooks (business
	// layer isolation per ADR-009).
	HookDrift        int      `json:"hook_drift"`
	HookDriftDetails []string `json:"hook_drift_details,omitempty"`

	// LegacyHooksJSON is true when `.claude/hooks.json` exists at the
	// project root. That standalone file is no longer recognized by
	// Claude Code 2.1.129+ — projects with it have silently broken
	// hooks. The fix is to migrate the contents into
	// `.claude/settings.json` under a top-level `hooks` key.
	// Live evidence from companion project dogfood 2026-05-06/07.
	// Populated by cmd/doctor.go (project dir comes from there); query
	// layer keeps the type but doesn't import internal/hooks per
	// ADR-009 business-business isolation.
	LegacyHooksJSON bool `json:"legacy_hooks_json"`

	// IndexRootBlocked is true when a re-index would refuse to delete the
	// notes this report is looking at: the resolved root is not a walkable
	// directory, or the walk visited nothing under it, and the index still
	// holds rows. Prescribing `vaultmind index` then hands over a command
	// that fails. ResolvedRoot is the path the walk used, set only then.
	IndexRootBlocked bool   `json:"index_root_blocked,omitempty"`
	ResolvedRoot     string `json:"resolved_root,omitempty"`
}

// SurfacedIssueCounts returns the error and warning counts for the issues a
// doctor run actually SURFACES — the items in DoctorIssues that the human
// report renders as detail lines and that the --json envelope represents. It
// is the single source of truth for the "Issues: E errors, W warnings" text
// rollup so that count can never again disagree with --json.
//
// It deliberately does NOT fold in DoctorResult.ValidationSummary (the schema
// VALIDATION aggregate from SummarizeValidationIssues). That aggregate counts
// findings — unknown_type, invalid_status — that doctor surfaces only in the
// nested result.validation_summary JSON field, never as a per-item line in the
// text report. (missing_required_field and broken_reference ARE surfaced — via
// result.issues and, for broken_reference, a dedicated text line.) Counting it
// in the text rollup overstated
// warnings (e.g. "0 errors, 96 warnings") against a --json envelope that
// surfaced none. result.validation_summary stays in --json unchanged; this
// helper only governs the surfaced-set rollup.
//
// Severity follows the doctor renderer's own framing: integrity violations
// that mean data is wrong are errors; advisories that mean the vault is
// degraded-but-usable are warnings.
func SurfacedIssueCounts(issues DoctorIssues) (errors, warnings int) {
	// Errors — hard integrity violations.
	errors = issues.DuplicateIDs +
		issues.MissingRequiredFields +
		issues.MalformedMarkers +
		issues.NotesMissingIDOrType +
		issues.PathPseudoIDLinks // dead links: target file does not exist

	// Warnings — surfaced advisories the vault still functions despite.
	//
	// Orphaned and unindexed belong here for the same reason StaleIndex does:
	// the report prints a ⚠ line for each, and a rollup that then says "0
	// warnings" is the H1 shape inverted — a finding on the page and a summary
	// that denies it. Anything printed as an issue must be counted as one.
	warnings = issues.MissingRawBodies +
		issues.UnresolvedLinks +
		issues.BrokenReferences +
		issues.ObsidianIncompatibleLinks +
		issues.StaleIndex +
		issues.OrphanedEntries +
		issues.UnindexedFiles +
		issues.HookDrift
	if issues.LegacyHooksJSON {
		warnings++
	}
	return errors, warnings
}

// ResultSurfacedIssueCounts is the result-level SSOT rollup: it folds the
// vault-issue counts (SurfacedIssueCounts over result.Issues) together with the
// mesh-identity section's contribution (MeshSurfacedCounts). Mesh issues are
// WARNINGS only (doctor keeps exit-0-on-warning; no new exit code), so a
// not-authenticated mesh state bumps the warning rollup without ever turning it
// into an error. The cmd-layer rollup line uses this so the text "Issues: E
// errors, W warnings" reflects the mesh section too.
func ResultSurfacedIssueCounts(result *DoctorResult) (errs, warns int) {
	errs, warns = SurfacedIssueCounts(result.Issues)
	mErrs, mWarns := MeshSurfacedCounts(result.MeshIdentity)
	// An unreconcilable vault prints its own ⚠ line, so it is counted like any
	// other printed finding — the rollup must not close a report that carries a
	// warning by saying there are none. It lives here rather than in
	// SurfacedIssueCounts because the state is on the result, not on Issues:
	// same reason the mesh section folds in at this level.
	if result.IndexStatus == IndexStatusUnknown {
		warns++
	}
	// The stale-format lines are printed from Embeddings, not from Issues, so
	// they are counted here for the same reason as the unknown banner.
	warns += formatStaleWarnings(result.Embeddings)
	// The pinned warning is printed from Pinned, not from Issues. A nil section
	// was not measured and must not warn.
	if result.Pinned != nil && result.Pinned.OverBudget {
		warns++
	}
	return errs + mErrs, warns + mWarns
}

func formatStaleWarnings(emb *DoctorEmbeddings) int {
	if emb == nil {
		return 0
	}
	n := 0
	if emb.SparseFormatStale {
		n++
	}
	if emb.EmbedTextStale {
		n++
	}
	return n
}

// ContentDrift describes one note whose current file content hash
// differs from the indexer's stored hash.
type ContentDrift struct {
	NoteID      string `json:"note_id"`
	Path        string `json:"path"`
	CurrentHash string `json:"current_hash"` // sha256(file content)
	StoredHash  string `json:"stored_hash"`  // notes.hash from index DB
}

// UnresolvedLink describes a single unresolved link with source and target info.
type UnresolvedLink struct {
	SourceID   string `json:"source_id"`
	SourcePath string `json:"source_path"`
	TargetRaw  string `json:"target_raw"`
}

// IncompatibleLink describes a wikilink that resolves in VaultMind but not in Obsidian.
// Obsidian resolves [[target]] by matching target against filenames (without extension).
// If dst_raw uses a note's title instead of its filename stem, Obsidian won't find it.
type IncompatibleLink struct {
	SourceID     string `json:"source_id"`
	SourcePath   string `json:"source_path"`
	TargetRaw    string `json:"target_raw"`
	SuggestedFix string `json:"suggested_fix"`
}

// Doctor runs vault health diagnostics against the indexed database.
//
// When reg is non-nil, the missing_required_fields counter is populated
// by running the schema validator and summing missing-field issues. When
// reg is nil, the counter stays 0 (caller hasn't loaded a registry —
// usually a misconfiguration). The signature was extended 2026-05-04 to
// close the silent-failure shape where MissingRequiredFields was a
// declared output that never got populated.
func Doctor(db *index.DB, vaultPath string, reg *schema.Registry) (*DoctorResult, error) {
	// IndexStatus is deliberately NOT set here. It used to be the string
	// "current", assigned once and never revisited — a constant success signal
	// that automation branched on. It is derived from the reconciliation below.
	result := &DoctorResult{VaultPath: vaultPath}

	// Count total, domain, unstructured
	if err := db.QueryRow("SELECT COUNT(*) FROM notes").Scan(&result.TotalFiles); err != nil {
		return nil, fmt.Errorf("counting notes: %w", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM notes WHERE is_domain = TRUE").Scan(&result.DomainNotes); err != nil {
		return nil, fmt.Errorf("counting domain notes: %w", err)
	}
	result.UnstructuredNotes = result.TotalFiles - result.DomainNotes
	if err := db.QueryRow("SELECT COUNT(*) FROM notes WHERE body_raw IS NULL").Scan(&result.Issues.MissingRawBodies); err != nil {
		return nil, fmt.Errorf("counting notes without raw bodies: %w", err)
	}

	// missing_required_fields and broken_references — call Validate and count.
	// Single source of truth for what counts as "missing required field" or
	// "broken reference"; doctor surfaces the aggregate, validate surfaces
	// per-note details. Both branches use the SSOT rule constants from
	// validate.go to avoid stringly-typed divergence.
	if reg != nil {
		validateRes, err := Validate(db, reg)
		if err != nil {
			return nil, fmt.Errorf("validating for missing-required-fields: %w", err)
		}
		for _, issue := range validateRes.Issues {
			switch issue.Rule {
			case RuleMissingRequired:
				result.Issues.MissingRequiredFields++
			case RuleBrokenReference:
				// Sum the REFERENCES, not the notes carrying them. This was a
				// bare ++, so a vault with 3 broken refs across 2 notes printed
				// "Broken references: 2" — a true number under the wrong label,
				// and nothing in the output let a reader notice the gap.
				result.Issues.BrokenReferences += len(issue.BrokenRefs)
			}
		}
	}

	// Unresolved links
	if err := db.QueryRow("SELECT COUNT(*) FROM links WHERE resolved = FALSE AND dst_note_id IS NULL").Scan(&result.Issues.UnresolvedLinks); err != nil {
		return nil, fmt.Errorf("counting unresolved links: %w", err)
	}

	// Unresolved link details
	if result.Issues.UnresolvedLinks > 0 {
		detailRows, err := db.Query(
			`SELECT l.src_note_id, COALESCE(n.path, ''), l.dst_raw
			 FROM links l
			 LEFT JOIN notes n ON n.id = l.src_note_id
			 WHERE l.resolved = FALSE AND l.dst_note_id IS NULL`)
		if err != nil {
			return nil, fmt.Errorf("querying unresolved link details: %w", err)
		}
		defer func() { _ = detailRows.Close() }()

		result.Issues.UnresolvedLinkDetails = []UnresolvedLink{}
		for detailRows.Next() {
			var ul UnresolvedLink
			if scanErr := detailRows.Scan(&ul.SourceID, &ul.SourcePath, &ul.TargetRaw); scanErr != nil {
				return nil, fmt.Errorf("scanning unresolved link detail: %w", scanErr)
			}
			result.Issues.UnresolvedLinkDetails = append(result.Issues.UnresolvedLinkDetails, ul)
		}
		if err := detailRows.Err(); err != nil {
			return nil, fmt.Errorf("iterating unresolved link details: %w", err)
		}
	}

	// duplicate_ids is answered by the reconciliation below, from the DISK.
	// The query that used to live here — GROUP BY id HAVING COUNT(*) > 1 — ran
	// against a column declared UNIQUE and could only ever return 0. Deleting it
	// rather than keeping it "as a belt and braces check": a line that looks
	// like a check and reports 0 forever would mask the real one if it ever
	// broke, which is the whole failure this section exists to end.

	// Links resolved to _path: pseudo-IDs (files that don't exist in the vault)
	pseudoRows, err := db.Query(`
		SELECT l.src_note_id, COALESCE(sn.path, ''), l.dst_raw
		FROM links l
		LEFT JOIN notes sn ON sn.id = l.src_note_id
		WHERE l.resolved = TRUE AND SUBSTR(l.dst_note_id, 1, 6) = '_path:'`)
	if err != nil {
		return nil, fmt.Errorf("querying pseudo-ID links: %w", err)
	}
	defer func() { _ = pseudoRows.Close() }()

	result.Issues.PathPseudoIDDetails = []UnresolvedLink{}
	for pseudoRows.Next() {
		var pl UnresolvedLink
		if scanErr := pseudoRows.Scan(&pl.SourceID, &pl.SourcePath, &pl.TargetRaw); scanErr != nil {
			return nil, fmt.Errorf("scanning pseudo-ID link: %w", scanErr)
		}
		result.Issues.PathPseudoIDDetails = append(result.Issues.PathPseudoIDDetails, pl)
	}
	if err := pseudoRows.Err(); err != nil {
		return nil, fmt.Errorf("iterating pseudo-ID links: %w", err)
	}
	result.Issues.PathPseudoIDLinks = len(result.Issues.PathPseudoIDDetails)

	// Obsidian-incompatible links: resolved wikilinks where dst_raw doesn't
	// match the target note's filename stem. Obsidian resolves [[X]] by matching
	// X against filenames (without extension and directory), not note titles.
	incompatRows, err := db.Query(`
		SELECT l.src_note_id, COALESCE(sn.path, ''), l.dst_raw, n.path
		FROM links l
		JOIN notes n ON n.id = l.dst_note_id
		LEFT JOIN notes sn ON sn.id = l.src_note_id
		WHERE l.resolved = TRUE
		AND l.edge_type IN ('explicit_link', 'explicit_embed')`)
	if err != nil {
		return nil, fmt.Errorf("querying incompatible links: %w", err)
	}
	defer func() { _ = incompatRows.Close() }()

	result.Issues.IncompatibleLinkDetails = []IncompatibleLink{}
	seen := make(map[string]bool)
	for incompatRows.Next() {
		var srcID, srcPath, dstRaw, dstPath string
		if scanErr := incompatRows.Scan(&srcID, &srcPath, &dstRaw, &dstPath); scanErr != nil {
			return nil, fmt.Errorf("scanning incompatible link: %w", scanErr)
		}
		filenameStem := strings.TrimSuffix(filepath.Base(dstPath), ".md")
		// Obsidian also resolves a vault-relative path, or the end of one (as
		// ResolveLinks does): the form import writes where filenames repeat
		// (each split doc has an 01-introduction).
		notePath := strings.TrimSuffix(filepath.ToSlash(dstPath), ".md")
		if dstRaw == filenameStem || dstRaw == notePath || strings.HasSuffix(notePath, "/"+dstRaw) {
			continue // already compatible
		}
		// Also skip if dst_raw contains "|" (already uses [[file|display]] format)
		if strings.Contains(dstRaw, "|") {
			continue
		}
		key := srcID + "\x00" + dstRaw
		if seen[key] {
			continue
		}
		seen[key] = true
		result.Issues.IncompatibleLinkDetails = append(result.Issues.IncompatibleLinkDetails, IncompatibleLink{
			SourceID:     srcID,
			SourcePath:   srcPath,
			TargetRaw:    dstRaw,
			SuggestedFix: filenameStem,
		})
	}
	if err := incompatRows.Err(); err != nil {
		return nil, fmt.Errorf("iterating incompatible links: %w", err)
	}
	result.Issues.ObsidianIncompatibleLinks = len(result.Issues.IncompatibleLinkDetails)

	emb, err := collectEmbeddingStatus(db, result.TotalFiles)
	if err != nil {
		return nil, err
	}
	result.Embeddings = emb

	// Drift detector: current file content hash vs stored DB hash.
	// Surfaces "content edited since last index" so operators know when
	// to re-run `vaultmind index`. Hash comparison is precise — git
	// operations that bump mtime without changing content do NOT trigger
	// drift (the false-positive shape that retired the prior mtime-based
	// detector).
	return finishDoctor(db, result, vaultPath)
}

// finishDoctor attaches the pinned set, then the index reconciliation.
//
// Pinned is attached first so the early return — reconciliation could not
// run — still reports it. A reconciliation that cannot run does NOT fail the
// whole command. doctor is a health hub: embeddings, validation, links and
// mesh identity are all still worth reporting when the vault root has gone
// unreadable, and a single unavailable section wedging the rest is the same
// shape as a broken hook wedging a session. It reports "unknown" with the
// reason instead — never "current", which would be the bug this section removed.
func finishDoctor(db *index.DB, result *DoctorResult, vaultPath string) (*DoctorResult, error) {
	if err := attachPinned(db, result); err != nil {
		return nil, err
	}
	truth, err := ReconcileIndex(db, vaultPath)
	if err != nil {
		result.IndexStatus = IndexStatusUnknown
		result.IndexStatusReason = err.Error()
		return result, nil //nolint:nilerr // degraded section, reported via IndexStatus
	}
	applyIndexTruth(result, truth)
	return result, nil
}

// applyIndexTruth copies the reconciliation onto the report. Extracted so
// Doctor stays under the gocyclo bar, and so there is one place where a new
// category of "the index is lying" gets surfaced.
func applyIndexTruth(result *DoctorResult, truth *IndexTruth) {
	result.IndexStatus = truth.Status()

	result.Issues.StaleIndex = len(truth.Drifted)
	result.Issues.StaleIndexDetails = truth.Drifted
	result.Issues.OrphanedEntries = len(truth.Orphaned)
	result.Issues.OrphanedEntryDetails = truth.Orphaned
	result.Issues.UnindexedFiles = len(truth.Unindexed)
	result.Issues.UnindexedFileDetails = truth.Unindexed
	result.Issues.DuplicateIDs = len(truth.Duplicate)
	result.Issues.DuplicateIDDetails = truth.Duplicate
	if truth.rootBlocked {
		result.Issues.IndexRootBlocked = true
		result.Issues.ResolvedRoot = truth.resolvedRoot
	}
}

// collectEmbeddingStatus inspects the index DB for per-lane embedding counts
// and infers the model from dense-embedding dimensionality (384=minilm,
// 1024=bge-m3). SemanticReady is driven by dense presence since it's the
// required lane for ask's auto-retriever to engage hybrid mode.
func collectEmbeddingStatus(db *index.DB, total int) (*DoctorEmbeddings, error) {
	emb := &DoctorEmbeddings{TotalNotes: total}
	if err := db.QueryRow("SELECT COUNT(*) FROM notes WHERE embedding IS NOT NULL").Scan(&emb.DenseCount); err != nil {
		return nil, fmt.Errorf("counting dense embeddings: %w", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM notes WHERE sparse_embedding IS NOT NULL").Scan(&emb.SparseCount); err != nil {
		return nil, fmt.Errorf("counting sparse embeddings: %w", err)
	}
	if err := db.QueryRow("SELECT COUNT(*) FROM notes WHERE colbert_embedding IS NOT NULL").Scan(&emb.ColBERTCount); err != nil {
		return nil, fmt.Errorf("counting colbert embeddings: %w", err)
	}
	emb.SemanticReady = emb.DenseCount > 0
	if emb.DenseCount > 0 {
		// Use the per-dims breakdown so mixed-state vaults (e.g. partial
		// upgrade from MiniLM to BGE-M3) are surfaced explicitly rather than
		// classified by whichever row SQLite scans first. vaultmind#22.
		counts, err := index.DetectEmbeddingDimsCounts(db)
		if err != nil {
			return nil, fmt.Errorf("counting embedding dims: %w", err)
		}
		switch len(counts) {
		case 0:
			// No dense rows — leave Model empty.
		case 1:
			emb.Model = modelNameForDims(counts[0].Dims)
		default:
			emb.Model = EmbeddingModelMixed
			emb.MixedModel = make([]DoctorModelBreakdown, 0, len(counts))
			for _, c := range counts {
				emb.MixedModel = append(emb.MixedModel, DoctorModelBreakdown{
					Model: modelNameForDims(c.Dims),
					Count: c.Count,
				})
			}
		}
	}
	// Modality imbalance only makes sense when BGE-M3 is involved — sparse
	// and colbert lanes are populated in lockstep with BGE-M3 dense. Mixed
	// vaults flag imbalance because the BGE-M3 fraction must be in lockstep
	// for hybrid RRF to work; the MiniLM fraction has no sparse/colbert by
	// design but is also not delivering hybrid retrieval anyway, which is
	// the operator-visible problem.
	if (emb.Model == "bge-m3" || emb.Model == "mixed") &&
		(emb.SparseCount < emb.DenseCount || emb.ColBERTCount < emb.DenseCount) {
		emb.HasModalityImbalance = true
	}
	if err := setFormatStale(db, emb); err != nil {
		return nil, err
	}
	return emb, nil
}

func setFormatStale(db *index.DB, emb *DoctorEmbeddings) error {
	stale, err := index.SparseFormatStale(db)
	if err != nil {
		return fmt.Errorf("checking sparse format: %w", err)
	}
	emb.SparseFormatStale = stale
	text, err := index.EmbedTextStale(db)
	if err != nil {
		return fmt.Errorf("checking embed text format: %w", err)
	}
	emb.EmbedTextStale = text
	return nil
}

// DetectContentDrift compares each domain note's current file
// content hash against the indexer's stored hash and returns the
// notes whose content has changed since the last `vaultmind index`
// pass.
//
// Hash-based, NOT mtime-based: git checkouts, branch switches, and
// other VCS operations bump file mtime without touching content. The
// prior mtime-based detector produced ~95% false positives on real
// vaults (385 of 407 notes after a routine `git checkout main`).
// sha256 over the full file gives precise content identity — only
// real content edits trigger drift.
//
// Deleted files are NOT drift — they are orphaned index entries, and
// ReconcileIndex reports them as such. Unreadable files are still skipped: a
// per-file IO problem must not abort a health run. ORDER BY path gives
// deterministic output (the experiment framework consumes this JSON; stable
// order avoids spurious diffs).
//
// Kept as a named function delegating to ReconcileIndex so the drift contract
// and its tests stay addressable, with one implementation underneath.
func DetectContentDrift(db *index.DB, vaultPath string) ([]ContentDrift, error) {
	truth, err := ReconcileIndex(db, vaultPath)
	if err != nil {
		return nil, err
	}
	if truth.Drifted == nil {
		return []ContentDrift{}, nil
	}
	return truth.Drifted, nil
}

// modelNameForDims maps a dense embedding length (in float32 elements) to
// the canonical model name. Centralised so doctor and any future caller
// agree.
func modelNameForDims(dims int) string {
	switch dims {
	case 384:
		return "minilm"
	case 1024:
		return "bge-m3"
	default:
		return "unknown"
	}
}
