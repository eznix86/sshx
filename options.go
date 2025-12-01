package sshx

import (
	"os"
	"path/filepath"
	"time"

	"golang.org/x/crypto/ssh"
)

// Option is a functional option for configuring a Machine
type Option func(*Machine)

// Connection Options

// WithTimeout sets the SSH connection timeout
func WithTimeout(d time.Duration) Option {
	return func(m *Machine) {
		if d > 0 {
			m.Timeout = d
		}
	}
}

// WithKnownHosts sets the path to the known_hosts file
func WithKnownHosts(path string) Option {
	return func(m *Machine) {
		if path != "" {
			m.KnownHosts = path
		}
	}
}

// WithAutoKnownHosts automatically loads the user's known_hosts file
func WithAutoKnownHosts() Option {
	return func(m *Machine) {
		home, _ := os.UserHomeDir()
		p := filepath.Join(home, ".ssh", "known_hosts")
		if _, err := os.Stat(p); err == nil {
			m.KnownHosts = p
		}
	}
}

// Authentication Options

// WithAuth sets a custom SSH authentication method
func WithAuth(a ssh.AuthMethod) Option {
	return func(m *Machine) {
		m.AuthMethods = []ssh.AuthMethod{a}
	}
}

// WithKeyPath loads an SSH key from the specified path
func WithKeyPath(path string) Option {
	return func(m *Machine) {
		if a := loadKeyFromPath(path); a != nil {
			m.AuthMethods = []ssh.AuthMethod{a}
		}
	}
}

// WithDefaultKeys loads default SSH keys from ~/.ssh/
func WithDefaultKeys() Option {
	return func(m *Machine) {
		m.AuthMethods = LoadDefaultKeyMethods()
	}
}

// WithAgent uses the SSH agent for authentication
func WithAgent() Option {
	return func(m *Machine) {
		if a, err := LoadSSHAgent(); err == nil {
			m.AuthMethods = []ssh.AuthMethod{a}
		}
	}
}
