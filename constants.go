package sshx

import (
	"os"
	"time"
)

const (
	// Default file permissions
	DefaultFileMode os.FileMode = 0644
	DefaultDirMode  os.FileMode = 0755

	// Default SSH connection settings
	DefaultTimeout = 10 * time.Second
	DefaultSSHPort = 22
	DefaultUser    = "root"
)
