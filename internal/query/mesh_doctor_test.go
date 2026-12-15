package query

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/peiman/vaultmind/internal/identity"
	"github.com/peiman/vaultmind/internal/identity/anchor"
	"github.com/peiman/vaultmind/internal/identity/doctorclient"
	"github.com/peiman/vaultmind/internal/identity/registry"
	"github.com/stretchr/testify/require"
)

// --- test doubles -----------------------------------------------------------

// stubDaemon implements MeshDaemonClient for the tier-2/tier-3 tests.
type stubDaemon struct {
	root        doctorclient.WellKnownRoot
	rootErr     error
	directory   []byte
	dirErr      error
	whoamiOK    bool
	whoamiAgent string
}

func (s *stubDaemon) FetchRoot(_ context.Context) (doctorclient.WellKnownRoot, error) {
	return s.root, s.rootErr
}
func (s *stubDaemon) FetchDirectory(_ context.Context) ([]byte, error) {
	return s.directory, s.dirErr
}
func (s *stubDaemon) Whoami(_ context.Context) (bool, string, error) {
	return s.whoamiOK, s.whoamiAgent, nil
}

// stubSigner implements MeshSigner. holds the private key so it can answer a
// proof-of-possession challenge — exactly the keyless route doctor must use
// (the CLI never reads the key file; the SIGNER holds it).
type stubSigner struct {
	priv    ed25519.PrivateKey
	signErr error
}

func (s *stubSigner) Sign(canonical []byte) ([]byte, error) {
	if s.signErr != nil {
		return nil, s.signErr
	}
	return ed25519.Sign(s.priv, canonical), nil
}

func requireMeshWarning(t *testing.T, mi *DoctorMeshIdentity, text string) {
	t.Helper()
	require.Contains(t, strings.Join(mi.Warnings, "\n"), text)
}

func requireNoMeshWarning(t *testing.T, mi *DoctorMeshIdentity, text string) {
	t.Helper()
	require.NotContains(t, strings.Join(mi.Warnings, "\n"), text)
}

// --- fixtures ---------------------------------------------------------------

// lowEntropyKey deterministically derives an ed25519 keypair from a seed string
// (gitleaks-friendly: NewKeyFromSeed of a known-low-entropy seed, never a real
// secret).
func lowEntropyKey(t *testing.T, seed string) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()
	s := make([]byte, ed25519.SeedSize)
	copy(s, seed)
	priv := ed25519.NewKeyFromSeed(s)
	return priv.Public().(ed25519.PublicKey), priv
}

// buildSignedRegistry roots a one-binding registry under rootPriv and returns the
// distribution bytes + the network id derived from the root.
func buildSignedRegistry(t *testing.T, rootPub ed25519.PublicKey, rootPriv ed25519.PrivateKey, slug string, memberPub ed25519.PublicKey, now time.Time) ([]byte, string) {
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

// buildSignedRegistryWindow is buildSignedRegistry with an explicit validity
// window. The default helper expires 24h after signing, so any test probing a
// LONGER staleness bound hits expiry first and never reaches the bound it
// claims to test — a fixture that cannot reach the line under test.
func buildSignedRegistryWindow(t *testing.T, rootPub ed25519.PublicKey, rootPriv ed25519.PrivateKey, slug string, memberPub ed25519.PublicKey, from, until time.Time) ([]byte, string) {
	return buildSignedRegistryWindowAtEpoch(t, rootPub, rootPriv, slug, memberPub, from, until, 1)
}

func buildSignedRegistryWindowAtEpoch(t *testing.T, rootPub ed25519.PublicKey, rootPriv ed25519.PrivateKey, slug string, memberPub ed25519.PublicKey, from, until time.Time, epoch int) ([]byte, string) {
	t.Helper()
	pk, err := registry.NewPublicKey(memberPub)
	require.NoError(t, err)
	reg := registry.Registry{
		Epoch:      epoch,
		ValidFrom:  from.Unix(),
		ValidUntil: until.Unix(),
		Agents: []registry.AgentBinding{{
			Slug: slug, DisplayName: "Member", PubKey: pk, KeyEpoch: 1,
			ValidFrom: from.Unix(), ValidUntil: until.Unix(),
			AuthorizedOriginDaemons: []string{"daemon:local"},
		}},
	}
	env, err := registry.SignRegistry(rootPriv, reg)
	require.NoError(t, err)
	raw, err := registry.MarshalDistribution(env)
	require.NoError(t, err)
	return raw, registry.NetworkID(rootPub)
}

func writeKeyFile(t *testing.T, path string, mode os.FileMode, size int) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, make([]byte, size), 0o600))
	require.NoError(t, os.Chmod(path, mode))
}

// --- TIER 1 -----------------------------------------------------------------

func TestMeshDoctor_Tier1_KeyPresentGoodModeAndSize(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "identity-signer.key")
	writeKeyFile(t, keyPath, 0o600, ed25519.PrivateKeySize)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    keyPath,
		SocketPath: filepath.Join(dir, "missing.sock"),
		Now:        time.Now(),
	})
	require.NoError(t, err)
	require.NotNil(t, mi)
	require.True(t, mi.KeyPresent)
	require.True(t, mi.KeyModeOK)
	require.True(t, mi.KeySizeOK)
	// signer not running is INFO, not a hard error.
	require.False(t, mi.SignerReachable)
}

// The section names the pinned root and where it came from: a stale pin (an
// old ./config.yaml, an old enroll anchor) is otherwise invisible.
func TestMeshDoctor_CarriesThePinnedRootAndItsSource(t *testing.T) {
	dir := t.TempDir()
	root, _, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:          filepath.Join(dir, "nope.key"),
		SocketPath:       filepath.Join(dir, "missing.sock"),
		PinnedRootPub:    root,
		PinnedRootSource: "config",
		PinnedRootOrigin: "/p/config.yaml",
		Now:              time.Now(),
	})
	require.NoError(t, err)
	require.Equal(t, base64.StdEncoding.EncodeToString(root), mi.PinnedRoot)
	require.Equal(t, "config", mi.PinnedRootSource)
	require.Equal(t, "/p/config.yaml", mi.PinnedRootOrigin)

	mi, err = BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath: filepath.Join(dir, "nope.key"), SocketPath: filepath.Join(dir, "missing.sock"), Now: time.Now(),
	})
	require.NoError(t, err)
	require.Empty(t, mi.PinnedRoot, "unpinned: no root to name")
}

func TestMeshDoctor_Tier1_KeyAbsent(t *testing.T) {
	dir := t.TempDir()
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    filepath.Join(dir, "nope.key"),
		SocketPath: filepath.Join(dir, "missing.sock"),
		Now:        time.Now(),
	})
	require.NoError(t, err)
	require.NotNil(t, mi)
	require.False(t, mi.KeyPresent)
	require.False(t, mi.KeyModeOK)
	require.False(t, mi.KeySizeOK)
}

func TestMeshDoctor_Tier1_KeyBadMode(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "identity-signer.key")
	writeKeyFile(t, keyPath, 0o644, ed25519.PrivateKeySize)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    keyPath,
		SocketPath: filepath.Join(dir, "missing.sock"),
		Now:        time.Now(),
	})
	require.NoError(t, err)
	require.True(t, mi.KeyPresent)
	require.False(t, mi.KeyModeOK)
	require.True(t, mi.KeySizeOK)
	require.NotEmpty(t, mi.Warnings)
}

func TestMeshDoctor_Tier1_KeyBadSize(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "identity-signer.key")
	writeKeyFile(t, keyPath, 0o600, 10)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    keyPath,
		SocketPath: filepath.Join(dir, "missing.sock"),
		Now:        time.Now(),
	})
	require.NoError(t, err)
	require.True(t, mi.KeyPresent)
	require.False(t, mi.KeySizeOK)
}

func TestMeshDoctor_Tier1_SymlinkRejected(t *testing.T) {
	dir := t.TempDir()
	realKey := filepath.Join(dir, "real.key")
	writeKeyFile(t, realKey, 0o600, ed25519.PrivateKeySize)
	linkPath := filepath.Join(dir, "identity-signer.key")
	require.NoError(t, os.Symlink(realKey, linkPath))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    linkPath,
		SocketPath: filepath.Join(dir, "missing.sock"),
		Now:        time.Now(),
	})
	require.NoError(t, err)
	// Lstat sees the symlink, NOT a regular 0600 file → mode check fails.
	require.True(t, mi.KeyPresent)
	require.False(t, mi.KeyModeOK)
}

// keylessGuardKey is a path the test asserts is NEVER opened for read. The
// readGuard install replaces os file-open hooks; here we assert via a sentinel:
// BuildMeshIdentity must only Lstat the key, never read it. We prove it by
// putting unreadable (0000) content that would error on read but stat fine.
func TestMeshDoctor_Tier1_KeylessNeverReadsKey(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "identity-signer.key")
	// Write a 64-byte file then strip ALL read perms. A 0600 file is required for
	// KeyModeOK; here we use 0200 (write-only) so any os.ReadFile would FAIL —
	// if doctor tried to read it, the result would differ. Custody stat still
	// works (size+mode via Lstat).
	writeKeyFile(t, keyPath, 0o200, ed25519.PrivateKeySize)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    keyPath,
		SocketPath: filepath.Join(dir, "missing.sock"),
		Now:        time.Now(),
	})
	require.NoError(t, err)
	require.True(t, mi.KeyPresent)
	require.True(t, mi.KeySizeOK)
	// 0200 != 0600 → mode not OK, but NO read attempted (no error surfaced).
	require.False(t, mi.KeyModeOK)
}

// --- TIER 2 -----------------------------------------------------------------

func TestMeshDoctor_Tier2_PinnedResolvesSelfVerifyGreen(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-green")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-seed-green")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	dir := t.TempDir()
	keyPath := filepath.Join(dir, "identity-signer.key")
	writeKeyFile(t, keyPath, 0o600, ed25519.PrivateKeySize)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       keyPath,
		SocketPath:    filepath.Join(dir, "missing.sock"),
		PinnedRootPub: rootPub,
		NetworkID:     nid,
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: memberPriv},
	})
	require.NoError(t, err)
	require.True(t, mi.Pinned)
	require.True(t, mi.Authenticated)
	require.True(t, mi.BindingResolves)
	require.True(t, mi.HoldsBindingKey)
	require.Equal(t, StatusMeshAuthenticated, mi.Status)
	require.Equal(t, nid, mi.NetworkID)
}

func TestMeshDoctor_Tier2_PinnedResolvesSelfVerifyFailKeyMismatch(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-mismatch")
	memberPub, _ := lowEntropyKey(t, "doctor-member-seed-mismatch")
	_, wrongPriv := lowEntropyKey(t, "doctor-WRONG-signer-seed")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	dir := t.TempDir()
	keyPath := filepath.Join(dir, "identity-signer.key")
	writeKeyFile(t, keyPath, 0o600, ed25519.PrivateKeySize)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       keyPath,
		SocketPath:    filepath.Join(dir, "missing.sock"),
		PinnedRootPub: rootPub,
		NetworkID:     nid,
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: wrongPriv}, // signer holds the WRONG key
	})
	require.NoError(t, err)
	require.True(t, mi.Pinned)
	require.True(t, mi.BindingResolves)
	require.False(t, mi.HoldsBindingKey)
	require.False(t, mi.Authenticated)
	require.Equal(t, StatusMeshKeyMismatch, mi.Status)
}

func TestMeshDoctor_Tier2_PinnedSlugAbsentNotEnrolled(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-absent")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-seed-absent")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "someoneelse", memberPub, now)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		PinnedRootPub: rootPub,
		NetworkID:     nid,
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: memberPriv},
	})
	require.NoError(t, err)
	require.True(t, mi.Pinned)
	require.False(t, mi.BindingResolves)
	require.False(t, mi.Authenticated)
	require.Equal(t, StatusMeshNotEnrolled, mi.Status)
	require.NotEmpty(t, mi.Warnings)
}

func TestMeshDoctor_Tier2_PinnedBadSigRed(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-badsig")
	otherPub, _ := lowEntropyKey(t, "doctor-OTHER-root")
	memberPub, _ := lowEntropyKey(t, "doctor-member-seed-badsig")
	raw, _ := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	// Pin a DIFFERENT root than the one that signed → VerifyAndLoad fails.
	otherNID := registry.NetworkID(otherPub)
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		PinnedRootPub: otherPub,
		NetworkID:     otherNID,
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
	})
	require.NoError(t, err)
	require.True(t, mi.Pinned)
	require.False(t, mi.Authenticated)
	require.Equal(t, StatusMeshUnverifiable, mi.Status)
	require.NotEmpty(t, mi.Warnings)
}

func TestMeshDoctor_Tier2_PinnedStaleRed(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-stale")
	memberPub, _ := lowEntropyKey(t, "doctor-member-seed-stale")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	// Verify FAR in the future → registry valid_until passed → ErrStale.
	future := now.Add(72 * time.Hour)
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		PinnedRootPub: rootPub,
		NetworkID:     nid,
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           future,
	})
	require.NoError(t, err)
	require.False(t, mi.Authenticated)
	require.Equal(t, StatusMeshUnverifiable, mi.Status)
}

func TestMeshDoctor_Tier2_UnpinnedSelfConsistentWarn(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-unpinned")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-seed-unpinned")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	// NO pin. The daemon advertises its own root; doctor verifies for
	// self-consistency ONLY → authenticated=false, never green.
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: memberPriv},
		Daemon: &stubDaemon{
			root:      doctorclient.WellKnownRoot{RootPubKey: b64(rootPub), NetworkID: nid},
			directory: raw,
			whoamiOK:  true,
		},
	})
	require.NoError(t, err)
	require.False(t, mi.Pinned)
	require.False(t, mi.Authenticated)
	require.Equal(t, StatusMeshSelfConsistentUnpinned, mi.Status)
	require.NotEmpty(t, mi.Warnings)
}

func TestMeshDoctor_Tier2_FetchesDirectoryFromDaemonWhenNoOfflineRegistry(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-fetch")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-seed-fetch")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	dir := t.TempDir()
	keyPath := filepath.Join(dir, "identity-signer.key")
	writeKeyFile(t, keyPath, 0o600, ed25519.PrivateKeySize)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       keyPath,
		SocketPath:    filepath.Join(dir, "missing.sock"),
		PinnedRootPub: rootPub,
		NetworkID:     nid,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: memberPriv},
		Daemon:        &stubDaemon{directory: raw, whoamiOK: true, root: doctorclient.WellKnownRoot{RootPubKey: b64(rootPub), NetworkID: nid}},
	})
	require.NoError(t, err)
	require.True(t, mi.Authenticated)
	require.Equal(t, StatusMeshAuthenticated, mi.Status)
	require.True(t, mi.DaemonReachable)
}

// --- TIER 3 -----------------------------------------------------------------

func TestMeshDoctor_Tier3_DaemonReachablePlaintext(t *testing.T) {
	now := time.Now()
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    filepath.Join(t.TempDir(), "k.key"),
		SocketPath: filepath.Join(t.TempDir(), "missing.sock"),
		Now:        now,
		Daemon: &stubDaemon{
			whoamiOK: true,
			rootErr:  doctorclient.ErrNotConfigured, // 404 → plaintext
		},
	})
	require.NoError(t, err)
	require.True(t, mi.DaemonReachable)
	require.Equal(t, DaemonModePlaintext, mi.DaemonMode)
	require.False(t, mi.EnforcementActive)
}

func TestMeshDoctor_Tier3_DaemonReachableAdvisoryConfigured(t *testing.T) {
	now := time.Now()
	rootPub, _ := lowEntropyKey(t, "doctor-tier3-root")
	nid := registry.NetworkID(rootPub)
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    filepath.Join(t.TempDir(), "k.key"),
		SocketPath: filepath.Join(t.TempDir(), "missing.sock"),
		Now:        now,
		Daemon: &stubDaemon{
			whoamiOK: true,
			root:     doctorclient.WellKnownRoot{RootPubKey: b64(rootPub), NetworkID: nid},
		},
	})
	require.NoError(t, err)
	require.True(t, mi.DaemonReachable)
	require.Equal(t, DaemonModeAdvisoryConfigured, mi.DaemonMode)
	require.False(t, mi.EnforcementActive, "enforcement is a no-op today; must never claim active")
}

func TestMeshDoctor_Tier3_DaemonUnreachable(t *testing.T) {
	now := time.Now()
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    filepath.Join(t.TempDir(), "k.key"),
		SocketPath: filepath.Join(t.TempDir(), "missing.sock"),
		Now:        now,
		Daemon:     &stubDaemon{whoamiOK: false},
	})
	require.NoError(t, err)
	require.False(t, mi.DaemonReachable)
}

func TestMeshDoctor_Tier3_HeartbeatFresh(t *testing.T) {
	now := time.Now()
	dir := t.TempDir()
	hb := filepath.Join(dir, "mesh-watch.heartbeat")
	require.NoError(t, os.WriteFile(hb, []byte("x"), 0o600))
	require.NoError(t, os.Chtimes(hb, now.Add(-10*time.Second), now.Add(-10*time.Second)))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(dir, "k.key"),
		SocketPath:    filepath.Join(dir, "missing.sock"),
		HeartbeatPath: hb,
		Now:           now,
	})
	require.NoError(t, err)
	require.True(t, mi.WatcherHeartbeatFresh)
	require.LessOrEqual(t, mi.WatcherHeartbeatAge, 11)
}

func TestMeshDoctor_Tier3_HeartbeatStale(t *testing.T) {
	now := time.Now()
	dir := t.TempDir()
	hb := filepath.Join(dir, "mesh-watch.heartbeat")
	require.NoError(t, os.WriteFile(hb, []byte("x"), 0o600))
	require.NoError(t, os.Chtimes(hb, now.Add(-300*time.Second), now.Add(-300*time.Second)))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(dir, "k.key"),
		SocketPath:    filepath.Join(dir, "missing.sock"),
		HeartbeatPath: hb,
		Now:           now,
	})
	require.NoError(t, err)
	require.False(t, mi.WatcherHeartbeatFresh)
	require.NotEmpty(t, mi.Warnings)
}

// Rewritten 2026-08-23: the previous version encoded the absent/unresolved
// conflation AS THE SPEC — it asserted Age==0 and no heartbeat warning, which
// passes identically whether the path was checked and empty or never checked at
// all. The state field is what distinguishes them now.
func TestMeshDoctor_Tier3_HeartbeatAbsent(t *testing.T) {
	now := time.Now()
	dir := t.TempDir()
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(dir, "k.key"),
		SocketPath:    filepath.Join(dir, "missing.sock"),
		HeartbeatPath: filepath.Join(dir, "nope.heartbeat"),
		Now:           now,
	})
	require.NoError(t, err)
	require.False(t, mi.WatcherHeartbeatFresh)
	require.Zero(t, mi.WatcherHeartbeatAge, "an absent heartbeat has no age")
	require.Equal(t, HeartbeatAbsent, mi.WatcherHeartbeatState,
		"absent — checked and missing — must be distinguishable from unresolved (never checked)")
	// ABSENT is INFO, not a warning — it must not inflate the warning count for
	// the many members who have never run the watcher. Only STALE warns.
	for _, w := range mi.Warnings {
		require.NotContains(t, w, "heartbeat", "absent heartbeat must not add a warning")
	}
}

// --- presence gating + anchor auto-discovery --------------------------------

func TestMeshDoctor_AnchorAutoDiscoverPin(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-anchor-root")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-anchor-member")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	// Persist an anchor and resolve the pin from it (no --mesh-root-pubkey).
	dir := t.TempDir()
	anchorPath := filepath.Join(dir, "network-roots.json")
	require.NoError(t, anchor.Upsert(anchorPath, anchor.NetworkAnchor{
		NetworkID:   nid,
		RootPubKey:  b64(rootPub),
		ConfirmedAt: now.Unix(),
	}))
	anchors, err := anchor.Load(anchorPath)
	require.NoError(t, err)
	a, ok := anchor.Find(anchors, nid)
	require.True(t, ok)
	pinnedPub, err := decodeAnchorPub(a)
	require.NoError(t, err)

	keyPath := filepath.Join(dir, "identity-signer.key")
	writeKeyFile(t, keyPath, 0o600, ed25519.PrivateKeySize)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       keyPath,
		SocketPath:    filepath.Join(dir, "missing.sock"),
		PinnedRootPub: pinnedPub,
		NetworkID:     nid,
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: memberPriv},
	})
	require.NoError(t, err)
	require.True(t, mi.Authenticated)
}

// helper: base64-std of a pubkey.
func b64(pub ed25519.PublicKey) string {
	return base64.StdEncoding.EncodeToString(pub)
}

// decodeAnchorPub mirrors what cmd does to turn a stored anchor into a pinned
// ed25519 pubkey, exercised here to prove the round-trip.
func decodeAnchorPub(a anchor.NetworkAnchor) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(a.RootPubKey)
	if err != nil {
		return nil, err
	}
	pk, err := registry.NewPublicKey(raw)
	if err != nil {
		return nil, err
	}
	return pk.Bytes(), nil
}

// keyless invariant: verify selfVerify uses a domain-tagged challenge that
// VerifyCanonical accepts — sanity that the challenge path is wired through the
// identity primitive, not a bespoke verify.
func TestMeshDoctor_SelfVerifyUsesIdentityPrimitive(t *testing.T) {
	pub, priv := lowEntropyKey(t, "doctor-selfverify-prim")
	challenge := buildSelfVerifyChallenge([]byte("nonce-1234"))
	sig := ed25519.Sign(priv, challenge.Bytes())
	ok, err := identity.VerifyCanonical(pub, challenge, sig)
	require.NoError(t, err)
	require.True(t, ok)

	_, wrongPriv := lowEntropyKey(t, "doctor-selfverify-wrong")
	badSig := ed25519.Sign(wrongPriv, challenge.Bytes())
	ok, err = identity.VerifyCanonical(pub, challenge, badSig)
	require.NoError(t, err)
	require.False(t, ok)
}

// 2026-09-06 incident: the hub's Contract-B registry aged past its 30-day
// max_staleness and every signed SEND on the mesh was refused for ~21 hours
// while reads, long-poll, and the wake-watcher kept working. Doctor ran green
// throughout. Cause: evaluateUnpinned computed VerifyAndLoad — with a bound
// STRICTER than the hub's — and then discarded the error, so on the unpinned
// path (the common one; a pin needs enroll) staleness produced no signal at
// all. The check existed, ran, and threw its answer away.
//
// Doctor's bound is 24h against the hub's 30 days, so a working version of
// this check warns roughly four weeks before the mute, not a day after it.

func TestMeshDoctor_UnpinnedStaleRegistryIsLoud(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-stale")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-seed-stale")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, signed)

	// Read 23h30m later. buildSignedRegistry backdates valid_from by an hour,
	// so age is 24h30m — past doctor's 24h bound — while valid_until (signed
	// +24h) has NOT yet passed. That isolates STALENESS from expiry, which is
	// the live shape: the registry that muted the mesh claimed validity into
	// 2027 and was refused purely on age.
	now := signed.Add(23*time.Hour + 30*time.Minute)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: memberPriv},
		Daemon: &stubDaemon{
			root:      doctorclient.WellKnownRoot{RootPubKey: b64(rootPub), NetworkID: nid},
			directory: raw,
			whoamiOK:  true,
		},
	})
	require.NoError(t, err)
	// No hub bound is declared here, so doctor cannot know sends are refused and
	// must not say so (9c54e12) — but it must still NAME the age. This test
	// used to demand the refusal wording, and passed only because the signature
	// check misused the 24h default: the same misuse that, on 2026-09-22,
	// reported a valid 17-day-old registry as a bad signature.
	require.Contains(t, mi.Warnings, WarnMeshRegistryAging,
		"a stale registry must be named; silence here is what let the mesh go mute for a day")
	require.NotContains(t, mi.Warnings, WarnMeshSelfConsistencyFailed,
		"age is not a signature failure")
}

// The same incident with the hub's bound DECLARED, which is the live config:
// then the refusal claim is true and must be made.
func TestMeshDoctor_UnpinnedPastDeclaredBoundIsLoud(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-declared-loud")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-seed-declared-loud")
	raw, nid := buildSignedRegistryWindow(t, rootPub, rootPriv, "mira", memberPub,
		signed, signed.Add(365*24*time.Hour))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           signed.Add(31 * 24 * time.Hour),
		Signer:        &stubSigner{priv: memberPriv},
		MaxStaleness:  30 * 24 * time.Hour,
		Daemon: &stubDaemon{
			root:      doctorclient.WellKnownRoot{RootPubKey: b64(rootPub), NetworkID: nid},
			directory: raw,
			whoamiOK:  true,
		},
	})
	require.NoError(t, err)
	requireMeshWarning(t, mi, "past the hub's freshness limit")
}

func TestMeshDoctor_UnpinnedFreshRegistryIsNotFlaggedStale(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-seed-fresh")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-seed-fresh")
	raw, nid := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: memberPriv},
		Daemon: &stubDaemon{
			root:      doctorclient.WellKnownRoot{RootPubKey: b64(rootPub), NetworkID: nid},
			directory: raw,
			whoamiOK:  true,
		},
	})
	require.NoError(t, err)
	requireNoMeshWarning(t, mi, "past the hub freshness limit")
}

// Offline freshness: the check must answer from the FILE, with no daemon and
// no pin. That is the whole point — doctor's daemon probe is loopback-pinned
// by design and this fleet's daemon is remote, so a check that needs the
// daemon is a check that never runs here.

func TestMeshDoctor_StaleRegistryWarnsWithNoDaemonAndNoPin(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-offline-stale")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-offline-stale")
	raw, _ := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, signed)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           signed.Add(23*time.Hour + 30*time.Minute),
		// Declares the hub bound, so the REFUSAL verdict is the one under test.
		MaxStaleness: 24 * time.Hour,
		Signer:       &stubSigner{priv: memberPriv},
		Daemon:       nil, // no daemon at all — the live shape for a remote hub
	})
	require.NoError(t, err)
	requireMeshWarning(t, mi, "past the hub's freshness limit")
}

func TestMeshDoctor_FreshRegistryOfflineIsQuiet(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-offline-fresh")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-offline-fresh")
	raw, _ := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, now)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		RegistryBytes: raw,
		Slug:          "mira",
		Now:           now,
		Signer:        &stubSigner{priv: memberPriv},
		Daemon:        nil,
	})
	require.NoError(t, err)
	requireNoMeshWarning(t, mi, "past the hub freshness limit")
}

// REVIEW FINDING (both reviewers, independently, 2026-09-06): the freshness
// check was dead on the exact configuration it was written for. evaluateTier3
// returns nil on its SUCCESS path when an offline registry was supplied — and
// since the declared agents.yaml registry_path made that the normal case, a
// reachable daemon silently disabled the check. The existing "IsLoud" test
// passed because its daemon served a matching root, so the warning came from
// evaluateUnpinned's switch, never from checkRegistryFreshness.
//
// A fossil loopback daemon answers whoami and serves no root — so the path
// that let the fossil hide the mute was also the path that disabled its alarm.

func TestMeshDoctor_StaleRegistryWarnsEvenWhenTheDaemonIsReachable(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-reachable-stale")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-reachable-stale")
	raw, _ := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, signed)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		RegistryBytes: raw, // declared via agents.yaml — the normal case now
		Slug:          "mira",
		Now:           signed.Add(23*time.Hour + 30*time.Minute),
		// Declares the hub bound, so the REFUSAL verdict is the one under test.
		MaxStaleness: 24 * time.Hour,
		Signer:       &stubSigner{priv: memberPriv},
		// Reachable, serves NO root: exactly a fossil daemon's shape.
		Daemon: &stubDaemon{whoamiOK: true, rootErr: errors.New("no well-known root")},
	})
	require.NoError(t, err)
	requireMeshWarning(t, mi, "past the hub's freshness limit")
}

func TestMeshDoctor_UnpinnedRegistryOutsideSignedWindowHasAccurateWarning(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-window")
	memberPub, _ := lowEntropyKey(t, "doctor-member-window")
	raw, _ := buildSignedRegistryWindow(t, rootPub, rootPriv, "mira", memberPub,
		signed.Add(time.Hour), signed.Add(24*time.Hour))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		Slug: "mira", RegistryBytes: raw, Now: signed,
		Daemon: &stubDaemon{whoamiOK: true, root: doctorclient.WellKnownRoot{RootPubKey: base64.StdEncoding.EncodeToString(rootPub)}},
	})
	require.NoError(t, err)
	requireMeshWarning(t, mi, "outside its signed validity window")
	requireNoMeshWarning(t, mi, "past the hub's freshness limit")
}

func TestMeshDoctor_ExpiredSignedWindowWinsOverDeclaredFreshnessBound(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-expired-bound")
	memberPub, _ := lowEntropyKey(t, "doctor-member-expired-bound")
	now := signed.Add(2 * time.Hour)
	raw, _ := buildSignedRegistryWindow(t, rootPub, rootPriv, "mira", memberPub, signed.Add(-24*time.Hour), signed.Add(time.Hour))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		Slug: "mira", RegistryBytes: raw, MaxStaleness: 30 * 24 * time.Hour, Now: now,
	})
	require.NoError(t, err)
	requireMeshWarning(t, mi, "outside its signed validity window")
	requireNoMeshWarning(t, mi, "past the hub's freshness limit")
}

func TestMeshDoctor_ExpiredSignedWindowWinsWithoutDeclaredFreshnessBound(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-expired-default")
	memberPub, _ := lowEntropyKey(t, "doctor-member-expired-default")
	now := signed.Add(2 * time.Hour)
	raw, _ := buildSignedRegistryWindow(t, rootPub, rootPriv, "mira", memberPub, signed.Add(-24*time.Hour), signed.Add(time.Hour))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{Slug: "mira", RegistryBytes: raw, Now: now})
	require.NoError(t, err)
	requireMeshWarning(t, mi, "outside its signed validity window")
	requireNoMeshWarning(t, mi, "older than 24 hours")
}

func TestMeshDoctor_PinnedExpiredSignedWindowIsNotReportedAsUnverifiable(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-pinned-expired")
	memberPub, _ := lowEntropyKey(t, "doctor-member-pinned-expired")
	raw, _ := buildSignedRegistryWindow(t, rootPub, rootPriv, "mira", memberPub, signed.Add(-24*time.Hour), signed.Add(time.Hour))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		Slug: "mira", PinnedRootPub: rootPub, RegistryBytes: raw, Now: signed.Add(2 * time.Hour),
	})
	require.NoError(t, err)
	requireMeshWarning(t, mi, "outside its signed validity window")
	requireNoMeshWarning(t, mi, "does not verify against the pinned root")
}

// REVIEW FINDING (silent-failure-hunter, 2026-09-06): "the fix is disabled by
// default and undetectable when disabled." Freshness only runs when the
// operator declares registry_path in agents.yaml; undeclared cascaded to
// silence at six layers and produced output byte-identical to the day before
// the mute. A declared-but-MISSING path was equally silent — same operator
// typo, opposite handling from --mesh-registry, and the silent branch is the
// one every new instruction steers people to.
//
// The precedent is two functions away: WarnMeshHeartbeatUnresolved exists
// because a check that cannot run is not a pass.

func TestMeshDoctor_UndeclaredRegistryReportsFreshnessUnchecked(t *testing.T) {
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    filepath.Join(t.TempDir(), "k.key"),
		SocketPath: filepath.Join(t.TempDir(), "missing.sock"),
		Slug:       "mira",
		Now:        time.Unix(1_700_000_000, 0),
	})
	require.NoError(t, err)
	require.Contains(t, mi.Warnings, WarnMeshFreshnessUnchecked,
		"no registry to read means freshness is UNKNOWN — silence here reads as healthy")
}

func TestMeshDoctor_DeclaredButUnreadableRegistryIsLoud(t *testing.T) {
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:        filepath.Join(t.TempDir(), "k.key"),
		SocketPath:     filepath.Join(t.TempDir(), "missing.sock"),
		Slug:           "mira",
		Now:            time.Unix(1_700_000_000, 0),
		RegistryUnread: "/declared/but/absent/registry.json",
	})
	require.NoError(t, err)
	require.Contains(t, mi.Warnings, WarnMeshRegistryUnreadable,
		"a declared path that cannot be read is a config error, not an absence of opinion")
}

func TestMeshDoctor_CorruptRegistryIsNotSwallowed(t *testing.T) {
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		Slug:          "mira",
		Now:           time.Unix(1_700_000_000, 0),
		RegistryBytes: []byte(`{"registry":"not-base64!!","root_sig":"x"}`),
	})
	require.NoError(t, err)
	// Unparseable bytes are named as unparseable — not as a signature failure,
	// which is a claim about bytes that were never a signature to check.
	require.Contains(t, mi.Warnings, WarnMeshRegistryNotSigned,
		"a truncated scp or interrupted re-sign must not read as a healthy mesh")
	require.NotContains(t, mi.Warnings, WarnMeshUnverifiable,
		"with no pin, the warning must not blame one")
}

// VERIFICATION-REVIEW FINDING (2026-09-06): the repair for the previous review
// reintroduced the disease it fixed. checkRegistryFreshness warned about an
// unreadable DECLARED path and then RETURNED — so when the daemon was reachable
// and serving a registry, the bytes actually in play were never checked. An
// early return that disables a check on a path where a registry exists is
// exactly the shape of the original bug, one function over.
func TestMeshDoctor_UnreadableDeclaredPathStillChecksTheRegistryInPlay(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-unread-plus-daemon")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-unread-plus-daemon")
	raw, _ := buildSignedRegistry(t, rootPub, rootPriv, "mira", memberPub, signed)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:    filepath.Join(t.TempDir(), "k.key"),
		SocketPath: filepath.Join(t.TempDir(), "missing.sock"),
		Slug:       "mira",
		Now:        signed.Add(23*time.Hour + 30*time.Minute),
		// Declares the hub bound, so the REFUSAL verdict is the one under test.
		MaxStaleness:   24 * time.Hour,
		Signer:         &stubSigner{priv: memberPriv},
		RegistryUnread: "/declared/but/absent.json",
		// Serves a registry but NO root: evaluateUnpinned therefore cannot
		// produce a stale verdict, so the only possible source of the warning
		// is checkRegistryFreshness — without that, the test would pass for
		// the wrong reason (verified: it did).
		Daemon: &stubDaemon{
			whoamiOK:  true,
			rootErr:   errors.New("no well-known root"),
			directory: raw,
		},
	})
	require.NoError(t, err)
	require.Contains(t, mi.Warnings, WarnMeshRegistryUnreadable)
	requireMeshWarning(t, mi, "past the hub's freshness limit")
}

// The Freshness error branch was left silent by the previous repair, which
// fixed only the ParseDistribution branch beside it. ParseDistribution is
// structural — it base64-decodes and never checks the body is JSON — so a
// valid envelope wrapping garbage reached this branch and vanished.
func TestMeshDoctor_EnvelopeWrappingGarbageIsNotSilent(t *testing.T) {
	body := base64.StdEncoding.EncodeToString([]byte("this is not json at all"))
	sig := base64.StdEncoding.EncodeToString(make([]byte, 64))
	env := []byte(`{"registry":"` + body + `","root_sig":"` + sig + `","root_key_epoch":0}`)

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		Slug:          "mira",
		Now:           time.Unix(1_700_000_000, 0),
		RegistryBytes: env,
	})
	require.NoError(t, err)
	require.Contains(t, mi.Warnings, WarnMeshSelfConsistencyFailed,
		"a well-formed envelope around a corrupt body must still be reported")
}

// LIVE-OBSERVED (2026-09-06, and predicted by review): doctor asserted "signed
// SENDS will be refused" from a HARDCODED 24h bound while the hub's declared
// bound is 30 days — sends worked fine and the wake line said "28 more days".
// A present-tense claim that is false on 29 days of 30 is filtered within a
// week, and then the one day it is true reads identically to the 29 it wasn't.
// That is worse than the silence it replaced, because silence doesn't train
// you to ignore it.

func TestMeshDoctor_DeclaredBoundDecidesTheRefusalVerdict(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-declared-bound")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-declared-bound")
	raw, _ := buildSignedRegistryWindow(t, rootPub, rootPriv, "mira", memberPub,
		signed, signed.Add(365*24*time.Hour))

	// Two days old against a declared 30-day hub bound: sends work.
	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		Slug:          "mira",
		Now:           signed.Add(48 * time.Hour),
		Signer:        &stubSigner{priv: memberPriv},
		RegistryBytes: raw,
		MaxStaleness:  30 * 24 * time.Hour,
	})
	require.NoError(t, err)
	requireNoMeshWarning(t, mi, "past the hub freshness limit")
}

func TestMeshDoctor_DeclaredBoundStillCatchesGenuinelyPastDue(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-past-declared")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-past-declared")
	raw, _ := buildSignedRegistryWindow(t, rootPub, rootPriv, "mira", memberPub,
		signed, signed.Add(365*24*time.Hour))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		Slug:          "mira",
		Now:           signed.Add(31 * 24 * time.Hour),
		Signer:        &stubSigner{priv: memberPriv},
		RegistryBytes: raw,
		MaxStaleness:  30 * 24 * time.Hour,
	})
	require.NoError(t, err)
	requireMeshWarning(t, mi, "past the hub's freshness limit")
}

// With no declared bound doctor cannot know when the hub refuses, so it must
// not claim to. The conservative default becomes an ADVISORY, worded as one.
func TestMeshDoctor_UndeclaredBoundWarnsAdvisoryNotRefusal(t *testing.T) {
	signed := time.Unix(1_700_000_000, 0)
	rootPub, rootPriv := lowEntropyKey(t, "doctor-root-advisory")
	memberPub, memberPriv := lowEntropyKey(t, "doctor-member-advisory")
	raw, _ := buildSignedRegistryWindow(t, rootPub, rootPriv, "mira", memberPub, signed, signed.Add(365*24*time.Hour))

	mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
		KeyPath:       filepath.Join(t.TempDir(), "k.key"),
		SocketPath:    filepath.Join(t.TempDir(), "missing.sock"),
		Slug:          "mira",
		Now:           signed.Add(48 * time.Hour),
		Signer:        &stubSigner{priv: memberPriv},
		RegistryBytes: raw,
	})
	require.NoError(t, err)
	require.Contains(t, mi.Warnings, WarnMeshRegistryAging,
		"no declared bound means the refusal date is unknown; say that instead of asserting it")
	requireNoMeshWarning(t, mi, "past the hub freshness limit")
}
