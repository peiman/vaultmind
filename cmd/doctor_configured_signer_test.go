package cmd

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/peiman/vaultmind/internal/query"
	"github.com/stretchr/testify/require"
)

// Doctor must ask the signer this agent sends with, not always the default one
// (#524). Both signers run here, and only one holds the registered key, so
// asking the wrong one gives the opposite verdict.
func TestDoctor_AsksTheConfiguredSigner(t *testing.T) {
	registeredPub, registered, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	_, other, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)

	tests := []struct {
		name                string
		configured, dflt    ed25519.PrivateKey
		wantStatus          string
		wantMismatchWarning bool
	}{
		{"configured signer holds the key", registered, other, query.StatusMeshAuthenticated, false},
		{"only the default signer holds the key", other, registered, query.StatusMeshKeyMismatch, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chdirToTemp(t)
			isolateMeshEnv(t)
			linkDefaultSigner(t, startCmdSignerWithKey(t, tt.dflt))
			configureSendingSigner(t, startCmdSignerWithKey(t, tt.configured))

			mi := doctorMeshFor(t, registeredPub)
			require.Equal(t, tt.wantStatus, mi.Status)
			require.Equal(t, tt.wantMismatchWarning, slices.Contains(mi.Warnings, query.WarnMeshKeyMismatch))
		})
	}
}

// The "signer: running" line must be about the configured signer too.
func TestDoctor_SignerLineIsAboutTheConfiguredSigner(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	chdirToTemp(t)
	isolateMeshEnv(t)
	linkDefaultSigner(t, startCmdSignerWithKey(t, priv))
	configureSendingSigner(t, filepath.Join(t.TempDir(), "nobody-listens.sock"))

	require.False(t, doctorMeshFor(t, pub).SignerReachable)
}

// linkDefaultSigner makes the default socket path reach sock. The state folder
// is a short one, because macOS refuses a socket path over 104 bytes and
// t.TempDir is longer than that.
func linkDefaultSigner(t *testing.T, sock string) {
	t.Helper()
	state, err := os.MkdirTemp("", "vmst")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(state) })
	t.Setenv("XDG_STATE_HOME", state)
	path, err := defaultSignerSocketPath()
	require.NoError(t, err)
	require.NoError(t, os.Symlink(sock, path))
	conn, err := net.Dial("unix", path)
	require.NoError(t, err, "the default signer must answer, or these tests prove nothing")
	require.NoError(t, conn.Close())
}

func configureSendingSigner(t *testing.T, sock string) {
	t.Helper()
	path := filepath.Join(ConfigPaths().XDGDir, "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o700))
	body := fmt.Sprintf("app:\n  identitysignenvelope:\n    signer_socket: %q\n", sock)
	require.NoError(t, os.WriteFile(path, []byte(body), 0o600))
}

// doctorMeshFor runs the real doctor command against a signed registry that
// binds agent:mira to member, and returns its mesh section.
func doctorMeshFor(t *testing.T, member ed25519.PublicKey) *query.DoctorMeshIdentity {
	t.Helper()
	rootPub, rootPriv, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	regBytes, _ := buildCmdSignedRegistry(t, rootPub, rootPriv, "mira", member, time.Now())
	regFile := filepath.Join(t.TempDir(), "registry.json")
	require.NoError(t, os.WriteFile(regFile, regBytes, 0o600))

	out, _, err := runRootCmd(t, "doctor", "--vault", buildCleanIndexedTestVault(t), "--json",
		"--mesh-registry", regFile, "--mesh-slug", "agent:mira",
		"--mesh-root-pubkey", base64.StdEncoding.EncodeToString(rootPub))
	require.NoError(t, err)
	var got struct {
		Result struct {
			MeshIdentity *query.DoctorMeshIdentity `json:"mesh_identity"`
		} `json:"result"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	require.NotNil(t, got.Result.MeshIdentity)
	return got.Result.MeshIdentity
}
