package sshx

import (
	"fmt"
	"net"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// LoadDefaultKeyMethods loads default SSH keys from ~/.ssh/
// Attempts to load id_ed25519, id_rsa, and id_ecdsa in that order
func LoadDefaultKeyMethods() []ssh.AuthMethod {
	home, _ := os.UserHomeDir()
	keys := []string{"id_ed25519", "id_rsa", "id_ecdsa"}
	methods := []ssh.AuthMethod{}

	for _, name := range keys {
		p := filepath.Join(home, ".ssh", name)
		if a := loadKeyFromPath(p); a != nil {
			methods = append(methods, a)
		}
	}

	return methods
}

// loadKeyFromPath loads a single SSH private key from a file path
func loadKeyFromPath(path string) ssh.AuthMethod {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	signer, err := ssh.ParsePrivateKey(data)
	if err != nil {
		return nil
	}
	return ssh.PublicKeys(signer)
}

// LoadSSHAgent connects to the SSH agent and returns an auth method
func LoadSSHAgent() (ssh.AuthMethod, error) {
	sock := os.Getenv("SSH_AUTH_SOCK")
	if sock == "" {
		return nil, fmt.Errorf("SSH_AUTH_SOCK not set")
	}

	conn, err := net.Dial("unix", sock)
	if err != nil {
		return nil, err
	}

	ag := agent.NewClient(conn)
	return ssh.PublicKeysCallback(ag.Signers), nil
}
