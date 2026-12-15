package query

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The 30-day window is kept on purpose (Peiman, 2026-09-22: a longer one is
// only a longer time to forget), so the warning has to arrive BEFORE the lapse,
// in every agent's doctor — not the day sends start being dropped.

func dueSoonInput(t *testing.T, age time.Duration) MeshDoctorInput {
	t.Helper()
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "due-soon-root")
	memberPub, memberPriv := lowEntropyKey(t, "due-soon-member")
	raw, _ := buildSignedRegistryWindowAtEpoch(t, rootPub, rootPriv, "mira", memberPub,
		signed, signed.Add(365*24*time.Hour), 13)
	return MeshDoctorInput{
		KeyPath:        filepath.Join(t.TempDir(), "k.key"),
		SocketPath:     filepath.Join(t.TempDir(), "missing.sock"),
		Slug:           "mira",
		Now:            signed.Add(age),
		Signer:         &stubSigner{priv: memberPriv},
		RegistryBytes:  raw,
		RegistrySource: "/x/registry.json",
		MaxStaleness:   30 * 24 * time.Hour,
	}
}

func TestMeshDoctor_WarnsInsideTheLastWeek(t *testing.T) {
	mi, err := BuildMeshIdentity(context.Background(), dueSoonInput(t, 25*24*time.Hour))
	require.NoError(t, err)
	warning := strings.Join(mi.Warnings, "\n")
	assert.Contains(t, warning, "/x/registry.json")
	assert.Contains(t, warning, "epoch 13")
	assert.Contains(t, warning, "5 day(s) left before the hub refuses it")
	assert.Equal(t, "/x/registry.json", mi.RegistrySource)
	assert.Equal(t, 13, mi.RegistryEpoch)
	assert.Equal(t, time.Unix(1_700_000_000, 0).UTC().Format(time.RFC3339), mi.RegistryValidFrom)
	assert.NotContains(t, warning, "the registry has 5 day(s) left")
	assert.NotContains(t, warning, "past the hub freshness limit", "not lapsed yet")
}

func TestMeshDoctor_QuietOutsideTheLastWeek(t *testing.T) {
	mi, err := BuildMeshIdentity(context.Background(), dueSoonInput(t, 17*24*time.Hour))
	require.NoError(t, err)
	// Joined, not looped: an empty Warnings slice must still run the assertion.
	assert.NotContains(t, strings.Join(mi.Warnings, "\n"), "re-sign",
		"13 days left is not news; a daily warning is one nobody reads")
}

func TestMeshDoctor_LapsedIsStaleNotDueSoon(t *testing.T) {
	mi, err := BuildMeshIdentity(context.Background(), dueSoonInput(t, 31*24*time.Hour))
	require.NoError(t, err)
	warning := strings.Join(mi.Warnings, "\n")
	assert.Contains(t, warning, "/x/registry.json")
	assert.Contains(t, warning, "epoch 13")
	assert.Contains(t, warning, "past the hub's freshness limit")
	assert.Contains(t, warning, "if the hub already runs a newer epoch")
	assert.Contains(t, warning, "reads still work")
	assert.NotContains(t, warning, "day(s) left")
}

func TestMeshDoctor_DaemonServedRegistryNamesDaemonSource(t *testing.T) {
	in := dueSoonInput(t, 25*24*time.Hour)
	in.RegistryBytes = nil
	in.RegistrySource = ""
	in.Daemon = &stubDaemon{directory: dueSoonInput(t, 0).RegistryBytes, whoamiOK: true}

	mi, err := BuildMeshIdentity(context.Background(), in)
	require.NoError(t, err)
	assert.Equal(t, "daemon", mi.RegistrySource)
	assert.Equal(t, 13, mi.RegistryEpoch)
	assert.Contains(t, strings.Join(mi.Warnings, "\n"), "the registry copy at daemon")
}
