package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/peiman/vaultmind/internal/query"
	"github.com/stretchr/testify/require"
)

func TestEffectiveSignerSockets_UsesCommandPrecedenceAndCleansPaths(t *testing.T) {
	cleanupCLIState(t)
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	defaultSocket, err := defaultSignerSocketPath()
	require.NoError(t, err)
	dir := t.TempDir()
	send := filepath.Join(dir, "send.sock")
	session := filepath.Join(dir, "session.sock")

	tests := []struct {
		name, sessionConfig, envelopeConfig, wantEnvelope, wantSession string
		wantWarning                                                    bool
	}{
		{"different sockets", session, send, send, session, true},
		{"same socket", send, send, send, send, false},
		{"only sign-envelope", "", send, send, send, false},
		{"only sign-session", session, "", defaultSocket, session, true},
		{"same path spelled differently", send + string(os.PathSeparator), send, send, send, false},
		{"neither configured", "", "", defaultSocket, defaultSocket, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setSignerSockets(t, tt.sessionConfig, tt.envelopeConfig)
			gotEnvelope, gotSession, err := effectiveSignerSockets(identitySignSessionCmd)
			require.NoError(t, err)
			require.Equal(t, filepath.Clean(tt.wantEnvelope), gotEnvelope)
			require.Equal(t, filepath.Clean(tt.wantSession), gotSession)
			mi, err := query.BuildMeshIdentity(t.Context(), query.MeshDoctorInput{
				SignEnvelopeSocket: gotEnvelope,
				SignSessionSocket:  gotSession,
			})
			require.NoError(t, err)
			warning := fmt.Sprintf(query.WarnMeshSignerSocketMismatchFmt, gotEnvelope, gotSession)
			if tt.wantWarning {
				require.Contains(t, mi.Warnings, warning)
			} else {
				require.NotContains(t, mi.Warnings, warning)
			}
		})
	}
}

func TestDoctor_SignerSocketMismatchHumanAndJSON(t *testing.T) {
	vault, sessionSocket, envelopeSocket := setupDoctorSignerSocketConfig(t, true)
	wantWarning := fmt.Sprintf(query.WarnMeshSignerSocketMismatchFmt,
		envelopeSocket, sessionSocket)

	human, _, err := runRootCmd(t, "doctor", "--vault", vault)
	require.NoError(t, err)
	require.Contains(t, human.String(), wantWarning)

	jsonOut, _, err := runRootCmd(t, "doctor", "--vault", vault, "--json")
	require.NoError(t, err)
	var got struct {
		Status   string `json:"status"`
		Warnings []struct {
			Message string `json:"message"`
			Fix     string `json:"fix"`
		} `json:"warnings"`
		Result struct {
			MeshIdentity *struct {
				Warnings []string `json:"warnings"`
			} `json:"mesh_identity"`
		} `json:"result"`
	}
	require.NoError(t, json.Unmarshal(jsonOut.Bytes(), &got))
	require.Equal(t, "warning", got.Status)
	require.NotNil(t, got.Result.MeshIdentity)
	require.Contains(t, got.Result.MeshIdentity.Warnings, wantWarning)
	require.Contains(t, got.Warnings, struct {
		Message string `json:"message"`
		Fix     string `json:"fix"`
	}{
		Message: wantWarning,
		Fix:     "set app.identitysignsession.signer_socket and app.identitysignenvelope.signer_socket to the same socket, or remove the sign-session one",
	})
}

func TestDoctor_SignerSocketMismatchDoesNotCreateMeshSection(t *testing.T) {
	vault, _, _ := setupDoctorSignerSocketConfig(t, false)
	out, _, err := runRootCmd(t, "doctor", "--vault", vault, "--json")
	require.NoError(t, err)
	var got struct {
		Result struct {
			MeshIdentity json.RawMessage `json:"mesh_identity"`
		} `json:"result"`
	}
	require.NoError(t, json.Unmarshal(out.Bytes(), &got))
	require.Nil(t, got.Result.MeshIdentity)
}

func setupDoctorSignerSocketConfig(t *testing.T, withIdentity bool) (string, string, string) {
	t.Helper()
	chdirToTemp(t)
	isolateMeshEnv(t)
	vault := buildCleanIndexedTestVault(t)
	if withIdentity {
		keyPath := filepath.Join(os.Getenv("XDG_DATA_HOME"), "vaultmind", signerKeyFilename)
		require.NoError(t, os.MkdirAll(filepath.Dir(keyPath), 0o700))
		require.NoError(t, os.WriteFile(keyPath, make([]byte, 64), 0o600))
	}
	socketDir := t.TempDir()
	sessionSocket := filepath.Join(socketDir, "session.sock")
	envelopeSocket := filepath.Join(socketDir, "envelope.sock")
	configPath := filepath.Join(ConfigPaths().XDGDir, "config.yaml")
	require.NoError(t, os.MkdirAll(filepath.Dir(configPath), 0o700))
	config := fmt.Sprintf("app:\n  identitysignsession:\n    signer_socket: %q\n  identitysignenvelope:\n    signer_socket: %q\n", sessionSocket, envelopeSocket)
	require.NoError(t, os.WriteFile(configPath, []byte(config), 0o600))
	return vault, sessionSocket, envelopeSocket
}
