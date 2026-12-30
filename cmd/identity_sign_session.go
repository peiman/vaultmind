package cmd

import (
	"fmt"
	"time"

	"github.com/peiman/vaultmind/.ckeletin/pkg/config"
	"github.com/peiman/vaultmind/internal/config/commands"
	"github.com/peiman/vaultmind/internal/identity/signer"
	"github.com/peiman/vaultmind/internal/identitycli"
	"github.com/spf13/cobra"
)

var identitySignSessionCmd = MustNewCommand(commands.IdentitySignSessionMetadata, runIdentitySignSession)

func init() {
	identityCmd.AddCommand(identitySignSessionCmd)
	setupCommandConfig(identitySignSessionCmd)
}

func runIdentitySignSession(cmd *cobra.Command, _ []string) error {
	challenge := getConfigValueWithFlags[string](cmd, "challenge", config.KeyAppIdentitysignsessionChallenge)
	networkID := getConfigValueWithFlags[string](cmd, "network-id", config.KeyAppIdentitysignsessionNetworkId)
	sockPath, isDefault, err := sessionSignerSocket(cmd)
	if err != nil {
		return err
	}
	now := time.Now()
	binding, err := resolveOwnSessionBinding(now)
	if err != nil {
		return err
	}
	client := &signer.Client{SocketPath: sockPath}
	err = identitycli.SignSession(cmd.OutOrStdout(), client, binding, challenge, networkID, now)
	return sessionMismatchError(err, binding, projectPath(), sockPath, isDefault)
}

// sessionSignerSocket returns the socket to sign with and whether it is the
// default one because none was given. sign-session's own setting wins over the
// one configured for sending.
func sessionSignerSocket(cmd *cobra.Command) (string, bool, error) {
	sockPath := getConfigValueWithFlags[string](cmd, "signer-socket", config.KeyAppIdentitysignsessionSignerSocket)
	if sockPath == "" {
		sockPath = sendingSignerSocket(cmd)
	}
	if sockPath != "" {
		return sockPath, false, nil
	}
	p, err := defaultSignerSocketPath()
	if err != nil {
		return "", false, fmt.Errorf("resolving signer socket path: %w", err)
	}
	return p, true, nil
}
