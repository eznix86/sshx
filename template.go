package sshx

import (
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// TemplatePayload contains all the data needed to render and upload a template
type TemplatePayload struct {
	Content  string
	FromFile string
	Data     any

	ReadFS fs.FS
	FSPath string

	Perm  os.FileMode
	Owner string
	Group string
}

// TemplateOption is a functional option for configuring template rendering
type TemplateOption func(*TemplatePayload)

func WithTemplateBytes(b []byte, data any) TemplateOption {
	return func(p *TemplatePayload) {
		p.Content = string(b)
		p.Data = data
	}
}

func WithTemplateFS(fsys fs.FS, path string, data any) TemplateOption {
	return func(p *TemplatePayload) {
		p.ReadFS = fsys
		p.FSPath = path
		p.Data = data
	}
}

func WithTemplateString(s string, data any) TemplateOption {
	return func(p *TemplatePayload) {
		p.Content = s
		p.Data = data
	}
}

func WithPermission(perm os.FileMode) TemplateOption {
	return func(p *TemplatePayload) {
		p.Perm = perm
	}
}

func WithOwner(user, group string) TemplateOption {
	return func(p *TemplatePayload) {
		p.Owner = user
		p.Group = group
	}
}

// UploadTemplate renders a template and uploads it to a remote path
// The template can be provided via WithTemplateString, WithTemplateBytes, or WithTemplateFS
func (m *Machine) UploadTemplate(remote string, opts ...TemplateOption) error {
	payload := &TemplatePayload{
		Perm: DefaultFileMode,
	}

	for _, opt := range opts {
		opt(payload)
	}

	rendered, err := m.renderTemplate(payload)
	if err != nil {
		return err
	}

	// Write to temporary file
	tmp := filepath.Join(os.TempDir(), fmt.Sprintf("tpl_%d", time.Now().UnixNano()))
	if err := os.WriteFile(tmp, []byte(rendered), payload.Perm); err != nil {
		return err
	}
	defer os.Remove(tmp)

	// Upload with metadata
	return m.UploadWithMeta(tmp, remote, FileMeta{
		Perm:  payload.Perm,
		Owner: payload.Owner,
		Group: payload.Group,
	})
}

// renderTemplate reads the template source and renders it with the provided data
func (m *Machine) renderTemplate(payload *TemplatePayload) (string, error) {
	text, err := m.readTemplateSource(payload)
	if err != nil {
		return "", err
	}

	t, err := template.New("tpl").Parse(text)
	if err != nil {
		return "", err
	}

	var out strings.Builder
	if err := t.Execute(&out, payload.Data); err != nil {
		return "", err
	}

	return out.String(), nil
}

// readTemplateSource reads the template text from the appropriate source
func (m *Machine) readTemplateSource(payload *TemplatePayload) (string, error) {
	switch {
	case payload.FromFile != "":
		b, err := os.ReadFile(payload.FromFile)
		if err != nil {
			return "", err
		}
		return string(b), nil

	case payload.ReadFS != nil:
		b, err := fs.ReadFile(payload.ReadFS, payload.FSPath)
		if err != nil {
			return "", err
		}
		return string(b), nil

	default:
		return payload.Content, nil
	}
}
