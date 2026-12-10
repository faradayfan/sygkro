package cmd_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/internal/testutil"
)

func TestDirectory_CreateUsesTheTemplateInThatDirectory(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": "bootstrap for {{ .name }}\n"})
	tpl.AddTemplate("web-app", testutil.Files{"web.txt": "web\n"})

	p := testutil.Create(t, tpl)

	p.AssertFile("app.txt", "bootstrap for My App\n")
	p.AssertNoFile("web.txt")
	cfg := p.SyncConfig()
	if cfg.Source.TemplateDirectory != "aws-bootstrap" {
		t.Errorf("template_directory = %q, want %q", cfg.Source.TemplateDirectory, "aws-bootstrap")
	}
	if cfg.Source.TemplatePath != tpl.Dir {
		t.Errorf("template_path = %q, want the repository %q", cfg.Source.TemplatePath, tpl.Dir)
	}
	if cfg.Source.TemplateVersion != tpl.Head() {
		t.Errorf("template_version = %q, want the repository's HEAD %q", cfg.Source.TemplateVersion, tpl.Head())
	}
}

func TestDirectory_CreateAcceptsANestedDirectory(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "infra/aws-bootstrap", testutil.Files{"app.txt": "nested\n"})

	p := testutil.Create(t, tpl)

	p.AssertFile("app.txt", "nested\n")
	if got := p.SyncConfig().Source.TemplateDirectory; got != "infra/aws-bootstrap" {
		t.Errorf("template_directory = %q, want %q", got, "infra/aws-bootstrap")
	}
}

func TestDirectory_TemplateAtTheRootRecordsNoDirectory(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)

	raw := p.Read(".sygkro.sync.yaml")
	if strings.Contains(raw, "template_directory") {
		t.Errorf("sync file mentions template_directory for a template at the repository root:\n%s", raw)
	}
}

func TestDirectory_SyncMergesChangesFromThatDirectory(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": tenLines})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", strings.Replace(tenLines, "l2\n", "l2-mine\n", 1))
	tpl.Commit("v2", testutil.Files{"app.txt": strings.Replace(tenLines, "l9\n", "l9-theirs\n", 1)})

	p.Sync().RequireOK()

	want := strings.Replace(strings.Replace(tenLines, "l2\n", "l2-mine\n", 1), "l9\n", "l9-theirs\n", 1)
	p.AssertFile("app.txt", want)
	if got := p.SyncConfig().Source.TemplateVersion; got != tpl.Head() {
		t.Errorf("template_version = %q, want %q", got, tpl.Head())
	}
}

func TestDirectory_SyncIgnoresChangesToOtherTemplatesInTheRepository(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": "one\n"})
	other := tpl.AddTemplate("web-app", testutil.Files{"web.txt": "web\n"})
	p := testutil.Create(t, tpl)
	other.Commit("change the other template", testutil.Files{"web.txt": "web v2\n", "app.txt": "not yours\n"})

	p.Sync().RequireOK().AssertStdoutContains("No differences found.")

	p.AssertFile("app.txt", "one\n")
	p.AssertNoFile("web.txt")
	if got := p.SyncConfig().Source.TemplateVersion; got != tpl.Head() {
		t.Errorf("template_version = %q, want the repository's new HEAD %q", got, tpl.Head())
	}
}

func TestDirectory_DiffShowsOnlyThatTemplatesChanges(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": "one\n"})
	other := tpl.AddTemplate("web-app", testutil.Files{"web.txt": "web\n"})
	p := testutil.Create(t, tpl)
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})
	other.Commit("change the other template", testutil.Files{"web.txt": "web v2\n"})

	res := p.Diff().RequireOK()

	res.AssertStdoutContains("+two")
	res.AssertStdoutNotContains("web")
}

func TestDirectory_LinkThenSyncUsesThatDirectory(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": "one\n"})
	p := testutil.NewProject(t, testutil.Files{"app.txt": "one\n"})

	p.Link(tpl).RequireOK()
	if got := p.SyncConfig().Source.TemplateDirectory; got != "aws-bootstrap" {
		t.Errorf("template_directory = %q, want %q", got, "aws-bootstrap")
	}
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})
	p.Sync().RequireOK()

	p.AssertFile("app.txt", "two\n")
}

func TestDirectory_CreateFailsWhenTheDirectoryDoesNotExist(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": "one\n"})
	target := t.TempDir()

	res := testutil.Run(t, target, "", "project", "create", "--template", tpl.Dir, "--directory", "nope", "--target", target, "--quiet").RequireError()

	if !strings.Contains(res.Err.Error(), "nope") {
		t.Errorf("error does not name the missing directory: %v", res.Err)
	}
}

func TestDirectory_CreateRejectsADirectoryOutsideTheRepository(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": "one\n"})
	// A real template next to the repository, which --directory must not reach.
	outside := testutil.NewTemplate(t, testutil.Files{"stolen.txt": "outside\n"})
	rel, err := filepath.Rel(tpl.Dir, outside.Dir)
	if err != nil {
		t.Fatal(err)
	}

	for _, directory := range []string{rel, "../" + filepath.Base(outside.Dir), outside.Dir, "aws-bootstrap/../.."} {
		target := t.TempDir()
		res := testutil.Run(t, target, "", "project", "create", "--template", tpl.Dir, "--directory", directory, "--target", target, "--quiet")
		if res.Err == nil {
			t.Errorf("--directory %q was accepted, want an error", directory)
		}
		if entries, _ := os.ReadDir(target); len(entries) != 0 {
			t.Errorf("--directory %q created files in the target", directory)
		}
	}
}

func TestDirectory_SyncRejectsADirectoryOutsideTheRepositoryInTheSyncFile(t *testing.T) {
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	raw := p.Read(".sygkro.sync.yaml")
	p.Write(".sygkro.sync.yaml", strings.Replace(raw, "template_directory: aws-bootstrap", "template_directory: ../../etc", 1))

	p.Sync().RequireError()
}

func TestDirectory_SyncFailsClearlyWhenTheDirectoryIsMissingAtTheSyncedVersion(t *testing.T) {
	// The template was at the repository root when the project was created
	// and has since moved into a directory.
	tpl := testutil.NewTemplateIn(t, "aws-bootstrap", testutil.Files{"app.txt": "one\n"})
	first := tpl.Head()
	moved := tpl.AddTemplate("moved", testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	raw := p.Read(".sygkro.sync.yaml")
	raw = strings.Replace(raw, "template_directory: aws-bootstrap", "template_directory: moved", 1)
	raw = strings.Replace(raw, tpl.Head(), first, 1)
	p.Write(".sygkro.sync.yaml", raw)
	_ = moved

	res := p.Sync().RequireError()

	if !strings.Contains(res.Err.Error(), "moved") || !strings.Contains(res.Err.Error(), first[:7]) {
		t.Errorf("error does not name the directory and the version: %v", res.Err)
	}
}

func TestDirectory_CreateRejectsADirectoryOutsideALocalTemplateThatIsNotARepository(t *testing.T) {
	// A local template that is not a git repository is read in place, so a
	// directory that leads out of it would reach real neighbouring files.
	parent := t.TempDir()
	library := filepath.Join(parent, "library")
	outside := filepath.Join(parent, "outside")
	for _, dir := range []string{library, outside} {
		if err := os.MkdirAll(filepath.Join(dir, "{{ .slug }}"), 0755); err != nil {
			t.Fatal(err)
		}
		config := "name: t\ntemplating:\n  inputs:\n    slug: my-app\n"
		if err := os.WriteFile(filepath.Join(dir, "sygkro.template.yaml"), []byte(config), 0644); err != nil {
			t.Fatal(err)
		}
	}
	target := t.TempDir()

	res := testutil.Run(t, target, "", "project", "create", "--template", library, "--directory", "../outside", "--target", target, "--quiet").RequireError()

	if !strings.Contains(res.Err.Error(), "outside the template repository") {
		t.Errorf("unexpected error: %v", res.Err)
	}
	if entries, _ := os.ReadDir(target); len(entries) != 0 {
		t.Errorf("a project was created from a directory outside the template")
	}
}
