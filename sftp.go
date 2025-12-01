package sshx

import (
	"io"
	"os"

	"github.com/pkg/sftp"
)

// FileMeta contains metadata for uploaded files
type FileMeta struct {
	Perm  os.FileMode
	Owner string
	Group string
}

// Upload uploads a local file to a remote path with default permissions
func (m *Machine) Upload(local, remote string) error {
	return m.UploadWithMeta(local, remote, FileMeta{Perm: 0})
}

// UploadWithMeta uploads a local file to a remote path with specified metadata
func (m *Machine) UploadWithMeta(local, remote string, meta FileMeta) error {
	if err := m.openSFTP(); err != nil {
		return err
	}

	if err := m.uploadFile(local, remote); err != nil {
		return err
	}

	if err := m.applyFileMode(remote, meta.Perm); err != nil {
		return err
	}

	if err := m.applyOwnership(remote, meta.Owner, meta.Group); err != nil {
		return err
	}

	return nil
}

// openSFTP establishes an SFTP connection if not already open
func (m *Machine) openSFTP() error {
	if err := m.connect(); err != nil {
		return err
	}

	if m.sftpClient == nil {
		s, err := sftp.NewClient(m.client)
		if err != nil {
			return err
		}
		m.sftpClient = s
	}
	return nil
}

// uploadFile copies a local file to a remote path via SFTP
func (m *Machine) uploadFile(local, remote string) error {
	src, err := os.Open(local)
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := m.sftpClient.Create(remote)
	if err != nil {
		return err
	}
	defer dst.Close()

	_, err = io.Copy(dst, src)
	return err
}

// applyFileMode sets file permissions on a remote file
func (m *Machine) applyFileMode(remote string, perm os.FileMode) error {
	if perm == 0 {
		return nil // skip - no permissions to apply
	}
	return m.sftpClient.Chmod(remote, perm)
}

// applyOwnership sets the owner and group of a remote file
func (m *Machine) applyOwnership(remote, owner, group string) error {
	if owner == "" && group == "" {
		return nil // nothing to do
	}

	uid, gid, err := m.resolveUserGroup(owner, group)
	if err != nil {
		return err
	}
	return m.sftpClient.Chown(remote, uid, gid)
}
