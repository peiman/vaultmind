package query

import (
	"context"
	"fmt"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBuildMeshIdentity_SignerSocketMismatchWarning(t *testing.T) {
	dir := t.TempDir()
	sessionSocket := filepath.Join(dir, "session.sock")
	envelopeSocket := filepath.Join(dir, "envelope.sock")

	tests := []struct {
		name, envelope, session string
		wantWarning             bool
	}{
		{"different", envelopeSocket, sessionSocket, true},
		{"same", envelopeSocket, envelopeSocket, false},
		{"neither", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mi, err := BuildMeshIdentity(context.Background(), MeshDoctorInput{
				SignEnvelopeSocket: tt.envelope,
				SignSessionSocket:  tt.session,
			})
			require.NoError(t, err)
			warning := fmt.Sprintf(WarnMeshSignerSocketMismatchFmt, tt.envelope, tt.session)
			if tt.wantWarning {
				require.Contains(t, mi.Warnings, warning)
			} else {
				require.NotContains(t, mi.Warnings, warning)
			}
		})
	}
}
