// Package sshx provides a high-level SSH client library for executing commands
// and managing files on remote machines.
//
// # Basic Usage
//
// Create a machine and run commands:
//
//	m := sshx.NewMachine("user@host:22")
//	output, err := m.Run("ls -la")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Println(output)
//
// # Configuration
//
// Configure the machine with functional options:
//
//	m := sshx.NewMachine("host",
//	    sshx.WithTimeout(30*time.Second),
//	    sshx.WithKeyPath("/path/to/key"),
//	    sshx.WithAutoKnownHosts(),
//	)
//
// # File Operations
//
// Upload files with metadata:
//
//	err := m.UploadWithMeta("local.txt", "/remote/path.txt", sshx.FileMeta{
//	    Perm:  0644,
//	    Owner: "www-data",
//	    Group: "www-data",
//	})
//
// # Template Upload
//
// Render and upload templates:
//
//	err := m.UploadTemplate("/etc/config.conf",
//	    sshx.WithTemplateString("Server={{.Host}}", data),
//	    sshx.WithPermission(0644),
//	    sshx.WithOwner("root", "root"),
//	)
//
// # Cleanup
//
// Always close connections when done:
//
//	defer m.Close()
package sshx
