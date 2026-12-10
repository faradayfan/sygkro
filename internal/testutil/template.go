package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/faradayfan/sygkro/internal/config"
)

// filesDirName is the directory inside a template that holds the files to
// render.
const filesDirName = "{{ .slug }}"

// Template is a sygkro template in its own git repository.
type Template struct {
	t   testing.TB
	Dir string // Root of the template repository
}

// TemplateOption adjusts the configuration NewTemplate writes.
type TemplateOption func(*config.TemplateConfig)

// TemplateInputs replaces the template's inputs and their defaults. The
// inputs must include "slug".
func TemplateInputs(inputs map[string]string) TemplateOption {
	return func(c *config.TemplateConfig) {
		c.Templating.Inputs = inputs
	}
}

// SkipRender sets the patterns of files that are copied without rendering.
func SkipRender(patterns ...string) TemplateOption {
	return func(c *config.TemplateConfig) {
		c.Options = &config.TemplateOptions{SkipRender: patterns}
	}
}

// NewTemplate creates a template repository holding files and commits it as
// "v1" on branch main. Unless TemplateInputs says otherwise, the template has
// the inputs name ("My App") and slug ("my-app").
func NewTemplate(t testing.TB, files Files, opts ...TemplateOption) *Template {
	t.Helper()

	tpl := &Template{t: t, Dir: t.TempDir()}

	cfg := config.TemplateConfig{
		Name:        "test-template",
		Description: "A template for tests",
		Templating: config.TemplatingConfig{
			Inputs: map[string]string{
				"name": "My App",
				"slug": "my-app",
			},
		},
	}
	for _, opt := range opts {
		opt(&cfg)
	}
	if err := cfg.Write(tpl.configPath()); err != nil {
		t.Fatalf("failed to write template config: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(tpl.Dir, filesDirName), 0755); err != nil {
		t.Fatalf("failed to create template files directory: %v", err)
	}

	Git(t, tpl.Dir, "init", "--quiet", "--initial-branch", "main")
	tpl.Commit("v1", files)

	return tpl
}

func (tpl *Template) configPath() string {
	return filepath.Join(tpl.Dir, config.TemplateConfigFileName)
}

// Config returns the template configuration currently in the working tree.
func (tpl *Template) Config() *config.TemplateConfig {
	tpl.t.Helper()
	cfg, err := config.ReadTemplateConfig(tpl.configPath())
	if err != nil {
		tpl.t.Fatalf("failed to read template config: %v", err)
	}
	return cfg
}

// SetConfig changes the template configuration in the working tree. The change
// is not committed until Commit is called.
func (tpl *Template) SetConfig(mutate func(*config.TemplateConfig)) {
	tpl.t.Helper()
	cfg := tpl.Config()
	mutate(cfg)
	if err := cfg.Write(tpl.configPath()); err != nil {
		tpl.t.Fatalf("failed to write template config: %v", err)
	}
}

// Write writes a template file in the working tree, without committing it.
func (tpl *Template) Write(path, content string) {
	tpl.t.Helper()
	tpl.WriteFile(path, []byte(content), 0644)
}

// WriteFile is Write for arbitrary bytes and file modes.
func (tpl *Template) WriteFile(path string, data []byte, mode os.FileMode) {
	tpl.t.Helper()
	writeFile(tpl.t, filepath.Join(tpl.Dir, filesDirName), path, data, mode)
}

// Remove deletes a template file from the working tree, without committing.
func (tpl *Template) Remove(path string) {
	tpl.t.Helper()
	if err := os.Remove(filepath.Join(tpl.Dir, filesDirName, filepath.FromSlash(path))); err != nil {
		tpl.t.Fatalf("failed to remove template file %s: %v", path, err)
	}
}

// Commit writes changes, commits everything in the working tree and returns
// the new commit's SHA. changes may be nil to commit what Write, WriteFile,
// Remove or SetConfig already did.
func (tpl *Template) Commit(message string, changes Files) string {
	tpl.t.Helper()
	for path, content := range changes {
		tpl.Write(path, content)
	}
	Git(tpl.t, tpl.Dir, "add", "--all")
	Git(tpl.t, tpl.Dir, "commit", "--quiet", "--allow-empty", "--message", message)
	return tpl.Head()
}

// Head returns the SHA of the commit currently checked out.
func (tpl *Template) Head() string {
	tpl.t.Helper()
	return Git(tpl.t, tpl.Dir, "rev-parse", "HEAD")
}

// CurrentBranch returns the name of the branch currently checked out, or
// "HEAD" when the repository is on a detached commit.
func (tpl *Template) CurrentBranch() string {
	tpl.t.Helper()
	return Git(tpl.t, tpl.Dir, "rev-parse", "--abbrev-ref", "HEAD")
}

// Tag tags the current commit.
func (tpl *Template) Tag(name string) {
	tpl.t.Helper()
	Git(tpl.t, tpl.Dir, "tag", name)
}

// Branch creates a branch at the current commit and switches to it.
func (tpl *Template) Branch(name string) {
	tpl.t.Helper()
	Git(tpl.t, tpl.Dir, "checkout", "--quiet", "-b", name)
}

// Checkout switches the working tree to a branch, tag or commit.
func (tpl *Template) Checkout(ref string) {
	tpl.t.Helper()
	Git(tpl.t, tpl.Dir, "checkout", "--quiet", ref)
}
