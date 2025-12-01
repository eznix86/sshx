package sshx

import (
	"fmt"
	"sync"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Machine represents a remote SSH machine with connection capabilities
type Machine struct {
	Host string
	User string
	Port int

	AuthMethods []ssh.AuthMethod
	KnownHosts  string
	Timeout     time.Duration

	client     *ssh.Client
	sftpClient *sftp.Client
	mu         sync.Mutex
}

// NewMachine creates a new Machine instance with the given target and options
// Target format: [user@]host[:port]
func NewMachine(target string, opts ...Option) *Machine {
	user, host, port := ParseTarget(target)

	m := &Machine{
		Host: host,
		User: user,
		Port: port,
	}

	for _, opt := range opts {
		opt(m)
	}

	// Set default authentication methods if none provided
	if len(m.AuthMethods) == 0 {
		if auth, err := LoadSSHAgent(); err == nil {
			m.AuthMethods = append(m.AuthMethods, auth)
		} else if keys := LoadDefaultKeyMethods(); len(keys) > 0 {
			m.AuthMethods = append(m.AuthMethods, keys...)
		}
	}

	if m.Timeout == 0 {
		m.Timeout = DefaultTimeout
	}

	return m
}

// connect establishes the SSH connection if not already connected
func (m *Machine) connect() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.client != nil {
		return nil
	}

	hostKeyCallback := ssh.InsecureIgnoreHostKey()
	if m.KnownHosts != "" {
		if cb, err := knownhosts.New(m.KnownHosts); err == nil {
			hostKeyCallback = cb
		}
	}

	cfg := &ssh.ClientConfig{
		User:            m.User,
		Auth:            m.AuthMethods,
		HostKeyCallback: hostKeyCallback,
		Timeout:         m.Timeout,
	}

	addr := fmt.Sprintf("%s:%d", m.Host, m.Port)

	client, err := ssh.Dial("tcp", addr, cfg)
	if err != nil {
		return fmt.Errorf("ssh dial: %w", err)
	}

	m.client = client
	return nil
}

// Run executes a command on the remote machine and returns the combined output
func (m *Machine) Run(cmd string) (string, error) {
	if err := m.connect(); err != nil {
		return "", err
	}

	session, err := m.client.NewSession()
	if err != nil {
		return "", err
	}
	defer session.Close()

	out, err := session.CombinedOutput(cmd)
	return string(out), err
}

// Close closes the SFTP and SSH connections
func (m *Machine) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var errs []error

	if m.sftpClient != nil {
		if err := m.sftpClient.Close(); err != nil {
			errs = append(errs, fmt.Errorf("sftp close: %w", err))
		}
		m.sftpClient = nil
	}

	if m.client != nil {
		if err := m.client.Close(); err != nil {
			errs = append(errs, fmt.Errorf("ssh close: %w", err))
		}
		m.client = nil
	}

	if len(errs) > 0 {
		return fmt.Errorf("close errors: %v", errs)
	}

	return nil
}
