package testutil

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/internal/config"
)

// Project is a project directory that is, or is about to be, linked to a
// template.
type Project struct {
	t   testing.TB
	Dir string // Root of the project
}

type createConfig struct {
	answers      map[string]string
	inputs       map[string]string
	gitRef       string
	versionRange string
}

// CreateOption adjusts how Create and Link run their command.
type CreateOption func(*createConfig)

// Answers makes the command prompt for inputs and answers the prompts with the
// given values. Inputs that are not listed keep their default. Without this
// option the command runs with --quiet.
func Answers(answers map[string]string) CreateOption {
	return func(c *createConfig) {
		c.answers = answers
	}
}

// Inputs passes each value to the command as an --input name=value flag.
func Inputs(inputs map[string]string) CreateOption {
	return func(c *createConfig) {
		c.inputs = inputs
	}
}

// GitRef passes --git-ref to the command.
func GitRef(ref string) CreateOption {
	return func(c *createConfig) {
		c.gitRef = ref
	}
}

// VersionRange passes --version-range to the command.
func VersionRange(versionRange string) CreateOption {
	return func(c *createConfig) {
		c.versionRange = versionRange
	}
}

// templateArgs builds the arguments and standard input shared by the create
// and link commands.
func templateArgs(tpl *Template, opts []CreateOption) (args []string, stdin string, cfg createConfig) {
	for _, opt := range opts {
		opt(&cfg)
	}

	args = []string{"--template", tpl.Dir}
	if tpl.Directory != "" {
		args = append(args, "--directory", tpl.Directory)
	}
	if cfg.gitRef != "" {
		args = append(args, "--git-ref", cfg.gitRef)
	}
	if cfg.versionRange != "" {
		args = append(args, "--version-range", cfg.versionRange)
	}
	inputNames := make([]string, 0, len(cfg.inputs))
	for name := range cfg.inputs {
		inputNames = append(inputNames, name)
	}
	sort.Strings(inputNames)
	for _, name := range inputNames {
		args = append(args, "--input", name+"="+cfg.inputs[name])
	}

	if cfg.answers == nil {
		return append(args, "--quiet"), "", cfg
	}

	// Prompts come in alphabetical order of the input name, skipping inputs
	// given with --input. An empty line keeps the default.
	inputs := tpl.Config().Templating.Inputs
	keys := make([]string, 0, len(inputs))
	for key := range inputs {
		if _, given := cfg.inputs[key]; given {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, key := range keys {
		b.WriteString(cfg.answers[key])
		b.WriteString("\n")
	}
	return args, b.String(), cfg
}

// Create runs "project create" against tpl and returns the new project. The
// test fails if the command fails.
func Create(t testing.TB, tpl *Template, opts ...CreateOption) *Project {
	t.Helper()

	target := t.TempDir()
	args, stdin, cfg := templateArgs(tpl, opts)
	args = append([]string{"project", "create", "--target", target}, args...)
	Run(t, target, stdin, args...).RequireOK()

	slug := cfg.inputs["slug"]
	if slug == "" {
		slug = cfg.answers["slug"]
	}
	if slug == "" {
		slug = tpl.Config().Templating.Inputs["slug"]
	}

	return &Project{t: t, Dir: filepath.Join(target, slug)}
}

// NewProject returns an empty project directory that is not linked to any
// template, as a starting point for Link.
func NewProject(t testing.TB, files Files) *Project {
	t.Helper()
	p := &Project{t: t, Dir: t.TempDir()}
	for path, content := range files {
		p.Write(path, content)
	}
	return p
}

// NewProjectAt wraps an existing project directory.
func NewProjectAt(t testing.TB, dir string) *Project {
	t.Helper()
	return &Project{t: t, Dir: dir}
}

// Link runs "project link" in the project against tpl.
func (p *Project) Link(tpl *Template, opts ...CreateOption) Result {
	p.t.Helper()
	args, stdin, _ := templateArgs(tpl, opts)
	args = append([]string{"project", "link"}, args...)
	return Run(p.t, p.Dir, stdin, args...)
}

// Run executes a sygkro command with the project root as working directory.
func (p *Project) Run(args ...string) Result {
	p.t.Helper()
	return Run(p.t, p.Dir, "", args...)
}

// Sync runs "project sync" in the project, with any extra arguments.
func (p *Project) Sync(args ...string) Result {
	p.t.Helper()
	return p.Run(append([]string{"project", "sync"}, args...)...)
}

// Diff runs "project diff" in the project, with any extra arguments.
func (p *Project) Diff(args ...string) Result {
	p.t.Helper()
	return p.Run(append([]string{"project", "diff"}, args...)...)
}

func (p *Project) path(relPath string) string {
	return filepath.Join(p.Dir, filepath.FromSlash(relPath))
}

// Write writes a project file.
func (p *Project) Write(path, content string) {
	p.t.Helper()
	p.WriteFile(path, []byte(content), 0644)
}

// WriteFile is Write for arbitrary bytes and file modes.
func (p *Project) WriteFile(path string, data []byte, mode os.FileMode) {
	p.t.Helper()
	writeFile(p.t, p.Dir, path, data, mode)
}

// Remove deletes a project file.
func (p *Project) Remove(path string) {
	p.t.Helper()
	if err := os.Remove(p.path(path)); err != nil {
		p.t.Fatalf("failed to remove project file %s: %v", path, err)
	}
}

// Exists reports whether a project file exists.
func (p *Project) Exists(path string) bool {
	_, err := os.Stat(p.path(path))
	return err == nil
}

// Read returns the content of a project file. The test fails if it cannot be
// read.
func (p *Project) Read(path string) string {
	p.t.Helper()
	return string(p.ReadFile(path))
}

// ReadFile is Read for arbitrary bytes.
func (p *Project) ReadFile(path string) []byte {
	p.t.Helper()
	data, err := os.ReadFile(p.path(path))
	if err != nil {
		p.t.Fatalf("failed to read project file %s: %v", path, err)
	}
	return data
}

// Mode returns the permission bits of a project file.
func (p *Project) Mode(path string) os.FileMode {
	p.t.Helper()
	info, err := os.Stat(p.path(path))
	if err != nil {
		p.t.Fatalf("failed to stat project file %s: %v", path, err)
	}
	return info.Mode().Perm()
}

// Files returns the paths of every file in the project, sorted, relative to
// the project root and using forward slashes.
func (p *Project) Files() []string {
	p.t.Helper()
	var files []string
	err := filepath.Walk(p.Dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(p.Dir, path)
		if err != nil {
			return err
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		p.t.Fatalf("failed to list project files: %v", err)
	}
	sort.Strings(files)
	return files
}

// SyncConfig returns the project's sync configuration.
func (p *Project) SyncConfig() *config.SyncConfig {
	p.t.Helper()
	cfg, err := config.ReadSyncConfig(p.path(config.SyncConfigFileName))
	if err != nil {
		p.t.Fatalf("failed to read sync config: %v", err)
	}
	return cfg
}

// AssertFile reports a test failure if a project file does not have exactly
// the content want.
func (p *Project) AssertFile(path, want string) {
	p.t.Helper()
	data, err := os.ReadFile(p.path(path))
	if err != nil {
		p.t.Errorf("project file %s: %v", path, err)
		return
	}
	if got := string(data); got != want {
		p.t.Errorf("project file %s:\n--- got ---\n%s\n--- want ---\n%s", path, got, want)
	}
}

// AssertNoFile reports a test failure if a project file exists.
func (p *Project) AssertNoFile(path string) {
	p.t.Helper()
	if p.Exists(path) {
		p.t.Errorf("project file %s exists, want it absent", path)
	}
}

// conflictMarkers are the lines sygkro writes around a conflicting region.
var conflictMarkers = []string{"<<<<<<< project", "=======", ">>>>>>> template"}

// AssertConflict reports a test failure unless the project file holds
// conflict markers. It returns the file's content.
func (p *Project) AssertConflict(path string) string {
	p.t.Helper()
	data, err := os.ReadFile(p.path(path))
	if err != nil {
		p.t.Errorf("project file %s: %v", path, err)
		return ""
	}
	content := string(data)
	for _, marker := range conflictMarkers {
		if !strings.Contains(content, marker) {
			p.t.Errorf("project file %s has no %q marker:\n%s", path, marker, content)
		}
	}
	return content
}

// AssertNoConflictMarkers reports a test failure if the project file holds any
// conflict marker.
func (p *Project) AssertNoConflictMarkers(path string) {
	p.t.Helper()
	content := p.Read(path)
	for _, marker := range conflictMarkers {
		if strings.Contains(content, marker) {
			p.t.Errorf("project file %s has a %q marker:\n%s", path, marker, content)
		}
	}
}
