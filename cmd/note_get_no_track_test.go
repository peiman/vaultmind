package cmd

import (
	"regexp"
	"testing"

	"github.com/peiman/vaultmind/internal/cmdutil"
	"github.com/peiman/vaultmind/internal/experiment"
	"github.com/peiman/vaultmind/internal/index"
	"github.com/peiman/vaultmind/internal/xdg"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNoteGetNoTrackDoesNotWriteEitherAccessLedger(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "json", args: []string{"--json"}},
		{name: "frontmatter-only", args: []string{"--frontmatter-only"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			vault := buildIndexedTestVault(t)
			t.Setenv("XDG_DATA_HOME", t.TempDir())
			t.Setenv("XDG_STATE_HOME", t.TempDir())
			args := append([]string{"note", "get", "concept-alpha", "--vault", vault, "--no-track"}, tc.args...)

			vdb, err := cmdutil.OpenVaultDB(vault)
			require.NoError(t, err)
			before, err := index.LookupNoteAccess(vdb.DB, "concept-alpha")
			require.NoError(t, err)
			vdb.Close()

			_, _, err = runRootCmd(t, args...)
			require.NoError(t, err)

			vdb, err = cmdutil.OpenVaultDB(vault)
			require.NoError(t, err)
			after, err := index.LookupNoteAccess(vdb.DB, "concept-alpha")
			require.NoError(t, err)
			vdb.Close()
			assert.Equal(t, before.AccessCount, after.AccessCount)
			assert.Equal(t, before.LastAccessedAt, after.LastAccessedAt)

			dbPath, err := xdg.DataFile("experiments.db")
			require.NoError(t, err)
			exp, err := experiment.Open(dbPath)
			require.NoError(t, err)
			defer exp.Close()
			var events int
			require.NoError(t, exp.QueryRow(`SELECT COUNT(*) FROM events WHERE event_type = ?`, experiment.EventNoteAccess).Scan(&events))
			assert.Equal(t, 0, events)
		})
	}
}

func TestNoteGetDefaultWritesExperimentAccessEvent(t *testing.T) {
	vault := buildIndexedTestVault(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	_, _, err := runRootCmd(t, "note", "get", "concept-alpha", "--vault", vault, "--json")
	require.NoError(t, err)

	dbPath, err := xdg.DataFile("experiments.db")
	require.NoError(t, err)
	exp, err := experiment.Open(dbPath)
	require.NoError(t, err)
	defer exp.Close()
	var events int
	require.NoError(t, exp.QueryRow(`SELECT COUNT(*) FROM events WHERE event_type = ? AND json_extract(event_data, '$.note_id') = ?`, experiment.EventNoteAccess, "concept-alpha").Scan(&events))
	assert.Equal(t, 1, events)
}

func TestNoteGetNoTrackDoesNotCreateExperimentSession(t *testing.T) {
	vault := buildIndexedTestVault(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	dbPath, err := xdg.DataFile("experiments.db")
	require.NoError(t, err)
	exp, err := experiment.Open(dbPath)
	require.NoError(t, err)
	var before int
	require.NoError(t, exp.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&before))
	require.NoError(t, exp.Close())

	_, _, err = runRootCmd(t, "note", "get", "concept-alpha", "--vault", vault, "--no-track")
	require.NoError(t, err)

	exp, err = experiment.Open(dbPath)
	require.NoError(t, err)
	defer exp.Close()
	var after int
	require.NoError(t, exp.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&after))
	assert.Equal(t, before, after)
}

func TestNoteGetDefaultCreatesExperimentSession(t *testing.T) {
	vault := buildIndexedTestVault(t)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())

	_, _, err := runRootCmd(t, "note", "get", "concept-alpha", "--vault", vault, "--json")
	require.NoError(t, err)

	dbPath, err := xdg.DataFile("experiments.db")
	require.NoError(t, err)
	exp, err := experiment.Open(dbPath)
	require.NoError(t, err)
	defer exp.Close()
	var sessions int
	require.NoError(t, exp.QueryRow(`SELECT COUNT(*) FROM sessions`).Scan(&sessions))
	assert.Equal(t, 1, sessions)
}

func TestNoteGetNoTrackJSONOutputMatchesTrackedOutput(t *testing.T) {
	vault := buildIndexedTestVault(t)

	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	tracked, _, err := runRootCmd(t, "note", "get", "concept-alpha", "--vault", vault, "--json")
	require.NoError(t, err)

	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	observer, _, err := runRootCmd(t, "note", "get", "concept-alpha", "--vault", vault, "--json", "--no-track")
	require.NoError(t, err)

	// The two runs can straddle a second boundary, so the envelope timestamp
	// may differ; every other byte must match.
	assert.Equal(t,
		envelopeTimestamp.ReplaceAllString(tracked.String(), `"timestamp":""`),
		envelopeTimestamp.ReplaceAllString(observer.String(), `"timestamp":""`))
}

var envelopeTimestamp = regexp.MustCompile(`"timestamp":"[^"]*"`)
