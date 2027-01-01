package cmd

import (
	"path/filepath"

	"github.com/peiman/vaultmind/.ckeletin/pkg/config"
	"github.com/spf13/cobra"
)

// sendingSignerSocket returns the signer socket configured for sign-envelope,
// or "". An agent has one key, so the signer it sends with is also the one it
// signs in with (#520). The read lives in this file, not in
// identity_sign_session.go, because a command may only read its own keys; see
// globalOwners in config_namespace_test.go.
func sendingSignerSocket(cmd *cobra.Command) string {
	return cleanSignerSocketPath(getConfigValueWithFlags[string](cmd, "signer-socket", config.KeyAppIdentitysignenvelopeSignerSocket))
}

func envelopeSignerSocket(cmd *cobra.Command) (string, error) {
	sockPath := sendingSignerSocket(cmd)
	if sockPath != "" {
		return sockPath, nil
	}
	p, err := defaultSignerSocketPath()
	if err != nil {
		return "", err
	}
	return cleanSignerSocketPath(p), nil
}

// sessionSignerSocket returns sign-session's effective socket and whether it
// came from the default. Its fallback order is sign-session, sign-envelope,
// then the XDG default.
func sessionSignerSocket(cmd *cobra.Command) (string, bool, error) {
	sockPath := cleanSignerSocketPath(getConfigValueWithFlags[string](cmd, "signer-socket", config.KeyAppIdentitysignsessionSignerSocket))
	if sockPath != "" {
		return sockPath, false, nil
	}
	if sockPath = sendingSignerSocket(cmd); sockPath != "" {
		return sockPath, false, nil
	}
	p, err := defaultSignerSocketPath()
	if err != nil {
		return "", false, err
	}
	return cleanSignerSocketPath(p), true, nil
}

// effectiveSignerSockets returns the sockets that sign-envelope and
// sign-session would use here, in that order, so doctor can compare them.
func effectiveSignerSockets(cmd *cobra.Command) (string, string, error) {
	envelope, err := envelopeSignerSocket(cmd)
	if err != nil {
		return "", "", err
	}
	session, _, err := sessionSignerSocket(cmd)
	if err != nil {
		return "", "", err
	}
	return envelope, session, nil
}

func cleanSignerSocketPath(path string) string {
	if path == "" {
		return ""
	}
	return filepath.Clean(path)
}
