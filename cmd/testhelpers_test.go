package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/peiman/vaultmind/.ckeletin/pkg/logger"
	"github.com/peiman/vaultmind/internal/index"
	"github.com/peiman/vaultmind/internal/vault"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

// cleanupCLIState gives tests that mutate the process CLI a common ownership
// boundary. In particular, standalone commands register flags in global Viper
// AND flagBindings; resetting Viper alone would replay those temporary flags
// on the next served request. Keep only the bindings that predate this test.
// Register before mutation so cleanup also runs after a fatal assertion.
func cleanupCLIState(t *testing.T) {
	t.Helper()
	bindings := append([]flagBinding(nil), flagBindings...)
	savedLogger, savedLevel := logger.SaveLoggerState()
	t.Cleanup(func() {
		closeExperimentSession()
		logger.Cleanup()
		flagBindings = bindings
		resetCLIState()
		resetCommandIO(RootCmd)
		logger.RestoreLoggerState(savedLogger, savedLevel)
	})
}

func resetCommandIO(cmd *cobra.Command) {
	cmd.SetArgs(nil)
	cmd.SetIn(nil)
	cmd.SetOut(nil)
	cmd.SetErr(nil)
	for _, child := range cmd.Commands() {
		resetCommandIO(child)
	}
}

// isolateMeshEnv makes the Contract-B mesh-doctor section dormant for a test by
// pointing every XDG base dir at fresh empty temp dirs (no identity key, no
// network anchor) and the chat-daemon URL at a closed loopback port. With no key
// file, no anchor, no --mesh-* flag and no reachable daemon, doctor surfaces NO
// mesh section — so a test asserting purely on VAULT-issue rollups is not
// perturbed by the developer's ambient identity. CI already runs `task check`
// under a fresh XDG_DATA_HOME; this makes the same hermeticity hold locally too.
func isolateMeshEnv(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	// A closed loopback port → the daemon probe reports unreachable.
	t.Setenv("AGENT_CHAT_DAEMON_URL", "http://127.0.0.1:1")
	// No agents.yaml → no slug; belt-and-suspenders so an ambient env var can't
	// resurface a slug-driven signal.
	t.Setenv("AGENT_CHAT_REGISTRY", "")
	t.Setenv("AGENT_CHAT_PROJECT_PATH", t.TempDir())
	// These win over a config file a test writes, so a value left in the shell
	// would make the test dial a real signer or read the real config.
	t.Setenv("VAULTMIND_APP_IDENTITYSIGNENVELOPE_SIGNER_SOCKET", "")
	t.Setenv("VAULTMIND_APP_IDENTITYSIGNSESSION_SIGNER_SOCKET", "")
	t.Setenv("VAULTMIND_CONFIG_PATH_MODE", "")
}

// buildIndexedTestVault creates a tempdir vault with a minimal config and
// a handful of linked notes, then runs the indexer once. Returns the vault
// root path. Tests that need query/search/links/status use this helper so
// each test targets behavior, not scaffolding.
//
// Vault shape:
//
//	concepts/alpha.md     type=concept, links to project beta
//	concepts/gamma.md     type=concept, no links
//	projects/beta.md      type=project status=active, links to concept alpha
//	unstructured.md       no id/type (should be ignored by domain queries)
func buildIndexedTestVault(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".vaultmind"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".vaultmind", "config.yaml"), []byte(`
types:
  project:
    required: [status, title]
    optional: [owner_id, related_ids]
    statuses: [active, paused, completed]
  concept:
    required: [title]
    optional: [tags, related_ids]
`), 0o644))

	writeTestNote(t, dir, "concepts/alpha.md", `---
id: concept-alpha
type: concept
title: Alpha Concept
tags: [foundational]
related_ids: [proj-beta]
---
Alpha body. See [[proj-beta|Beta]] for context.
`)
	writeTestNote(t, dir, "concepts/gamma.md", `---
id: concept-gamma
type: concept
title: Gamma Concept
---
Gamma body, no links.
`)
	writeTestNote(t, dir, "projects/beta.md", `---
id: proj-beta
type: project
title: Beta Project
status: active
related_ids: [concept-alpha]
---
Beta body. References [[concept-alpha]].
`)
	writeTestNote(t, dir, "unstructured.md", `---
title: Not a domain note
---
Just a scratch note.
`)

	cfg, err := vault.LoadConfig(dir)
	require.NoError(t, err)
	dbPath := filepath.Join(dir, cfg.Index.DBPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(dbPath), 0o755))

	idxr := index.NewIndexer(dir, dbPath, cfg)
	_, err = idxr.Rebuild()
	require.NoError(t, err, "indexer rebuild failed")

	return dir
}

func writeTestNote(t *testing.T, vaultRoot, relPath, content string) {
	t.Helper()
	full := filepath.Join(vaultRoot, relPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
	require.NoError(t, os.WriteFile(full, []byte(content), 0o644))
}

// buildCleanIndexedTestVault creates an indexed vault whose only wikilink is
// already Obsidian-compatible (the link target equals the target note's
// filename stem), so the wikilink healer makes zero changes. Tests that pin
// the "zero changes" heal branch need this — the shared buildIndexedTestVault
// deliberately carries id-form links that doctor flags and heal now fixes.
func buildCleanIndexedTestVault(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	require.NoError(t, os.MkdirAll(filepath.Join(dir, ".vaultmind"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(dir, ".vaultmind", "config.yaml"), []byte(`
types:
  concept:
    required: [title]
    optional: [tags, related_ids]
`), 0o644))

	// Target note: filename stem "beta" equals the link target below.
	writeTestNote(t, dir, "concepts/beta.md", `---
id: concept-beta
type: concept
title: Beta Concept
---
Beta body, no links.
`)
	// Source note links by filename stem [[beta]] — already compatible.
	writeTestNote(t, dir, "concepts/alpha.md", `---
id: concept-alpha
type: concept
title: Alpha Concept
---
Alpha body. See [[beta]] for context.
`)

	cfg, err := vault.LoadConfig(dir)
	require.NoError(t, err)
	dbPath := filepath.Join(dir, cfg.Index.DBPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(dbPath), 0o755))

	idxr := index.NewIndexer(dir, dbPath, cfg)
	_, err = idxr.Rebuild()
	require.NoError(t, err, "indexer rebuild failed")

	return dir
}

// copyBaselineVaultToTemp copies the committed baseline fixture vault into
// a tempdir so tests can index it without mutating the source tree. The
// committed fixture has no index.db (SQLite files aren't committed); tests
// that drive CLI commands must build one, and the tempdir copy is the
// isolation boundary so concurrent tests don't race on the same DB and
// the committed fixture stays immutable.
func copyBaselineVaultToTemp(t *testing.T) string {
	t.Helper()
	src := "../test/fixtures/baseline/vault"
	dst := t.TempDir()

	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		// Skip any stray index.db from previous dirty runs — the tempdir
		// copy must start with no index so the test-controlled rebuild is
		// the only index present.
		if filepath.Base(path) == "index.db" {
			return nil
		}
		content, err := os.ReadFile(path) //nolint:gosec // fixture path under testdata
		if err != nil {
			return err
		}
		return os.WriteFile(target, content, 0o644)
	})
	require.NoError(t, err)
	return dst
}

// indexedBaselineVault returns a tempdir path containing the baseline
// fixture vault with a freshly built index.db. Use this in contract tests
// or any CLI-level test that needs the full baseline content indexed.
func indexedBaselineVault(t *testing.T) string {
	t.Helper()
	dir := copyBaselineVaultToTemp(t)
	cfg, err := vault.LoadConfig(dir)
	require.NoError(t, err)
	dbPath := filepath.Join(dir, cfg.Index.DBPath)
	require.NoError(t, os.MkdirAll(filepath.Dir(dbPath), 0o755))
	_, err = index.NewIndexer(dir, dbPath, cfg).Rebuild()
	require.NoError(t, err)
	return dir
}

// runRootCmd executes RootCmd with the given args and returns stdout + stderr
// as separate buffers, plus the execute error.
//
// Cobra persists flag values across Execute() calls — a flag set in one test
// leaks into the next. Tests that rely on flag defaults would pick up the
// previous test's value. resetFlagsRecursive walks the command tree once
// before each run so every test sees defaults.
func runRootCmd(t *testing.T, args ...string) (*bytes.Buffer, *bytes.Buffer, error) {
	t.Helper()
	resetFlagsRecursive(RootCmd)
	cleanupCLIState(t)
	out := &bytes.Buffer{}
	errOut := &bytes.Buffer{}
	RootCmd.SetOut(out)
	RootCmd.SetErr(errOut)
	RootCmd.SetArgs(args)
	defer RootCmd.SetArgs(nil)
	err := RootCmd.Execute()
	return out, errOut, err
}
