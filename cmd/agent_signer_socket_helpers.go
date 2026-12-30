package cmd

import (
	"github.com/peiman/vaultmind/.ckeletin/pkg/config"
	"github.com/spf13/cobra"
)

// sendingSignerSocket returns the signer socket configured for sign-envelope,
// or "". An agent has one key, so the signer it sends with is also the one it
// signs in with (#520). The read lives in this file, not in
// identity_sign_session.go, because a command may only read its own keys; see
// globalOwners in config_namespace_test.go.
func sendingSignerSocket(cmd *cobra.Command) string {
	return getConfigValueWithFlags[string](cmd, "signer-socket", config.KeyAppIdentitysignenvelopeSignerSocket)
}
