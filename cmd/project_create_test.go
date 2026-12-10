package cmd_test

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/internal/testutil"
)

func TestCreate_RendersFilesAndRecordsSource(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{
		"README.md":           "# {{ .name }}\n",
		"src/{{ .slug }}.txt": "slug={{ .slug }}\n",
	})

	p := testutil.Create(t, tpl)

	p.AssertFile("README.md", "# My App\n")
	p.AssertFile("src/my-app.txt", "slug=my-app\n")

	cfg := p.SyncConfig()
	if cfg.Source.TemplatePath != tpl.Dir {
		t.Errorf("template_path = %q, want %q", cfg.Source.TemplatePath, tpl.Dir)
	}
	if cfg.Source.TemplateName != "test-template" {
		t.Errorf("template_name = %q, want %q", cfg.Source.TemplateName, "test-template")
	}
	if cfg.Source.TemplateVersion != tpl.Head() {
		t.Errorf("template_version = %q, want the template's HEAD %q", cfg.Source.TemplateVersion, tpl.Head())
	}
	if cfg.Source.TemplateTrackingRef != "main" {
		t.Errorf("template_tracking_ref = %q, want %q", cfg.Source.TemplateTrackingRef, "main")
	}
	wantInputs := map[string]string{"name": "My App", "slug": "my-app"}
	if !reflect.DeepEqual(cfg.Inputs, wantInputs) {
		t.Errorf("inputs = %v, want %v", cfg.Inputs, wantInputs)
	}
}

func TestCreate_PromptsForInputsInAlphabeticalOrder(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{
		"README.md": "# {{ .name }} by {{ .author }}\n",
	}, testutil.TemplateInputs(map[string]string{
		"slug":   "my-app",
		"name":   "My App",
		"author": "Nobody",
	}))

	target := t.TempDir()
	// Answers are for author, name, slug. The empty line keeps a default.
	res := testutil.Run(t, target, "Ada\n\ncalc\n",
		"project", "create", "--template", tpl.Dir, "--target", target).RequireOK()

	author := strings.Index(res.Stdout, "author (default: Nobody): ")
	name := strings.Index(res.Stdout, "name (default: My App): ")
	slug := strings.Index(res.Stdout, "slug (default: my-app): ")
	if author < 0 || name < 0 || slug < 0 || !(author < name && name < slug) {
		t.Errorf("prompts are missing or out of order:\n%s", res.Stdout)
	}

	data, err := os.ReadFile(target + "/calc/README.md")
	if err != nil {
		t.Fatalf("expected the project in a directory named after the slug answer: %v", err)
	}
	if got, want := string(data), "# My App by Ada\n"; got != want {
		t.Errorf("README.md = %q, want %q", got, want)
	}
}

func TestCreate_AnswersHelperAppliesInputs(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"README.md": "# {{ .name }}\n"})

	p := testutil.Create(t, tpl, testutil.Answers(map[string]string{"name": "Other", "slug": "other"}))

	p.AssertFile("README.md", "# Other\n")
	if got := p.SyncConfig().Inputs["name"]; got != "Other" {
		t.Errorf("recorded input name = %q, want %q", got, "Other")
	}
}

func TestCreate_ExistingDestinationFails(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"README.md": "x\n"})
	target := t.TempDir()
	args := []string{"project", "create", "--quiet", "--template", tpl.Dir, "--target", target}

	testutil.Run(t, target, "", args...).RequireOK()
	testutil.Run(t, target, "", args...).RequireError()
}

func TestCreate_MissingTemplateFlagFails(t *testing.T) {
	testutil.Run(t, t.TempDir(), "", "project", "create", "--quiet").RequireError()
}

func TestCreate_UsesCommittedTemplateNotWorkingTree(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "committed\n"})
	tpl.Write("app.txt", "uncommitted\n")

	p := testutil.Create(t, tpl)

	p.AssertFile("app.txt", "committed\n")
}

func TestCreate_AtTag(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	tagged := tpl.Head()
	tpl.Tag("v1.0.0")
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})

	p := testutil.Create(t, tpl, testutil.GitRef("v1.0.0"))

	p.AssertFile("app.txt", "one\n")
	cfg := p.SyncConfig()
	if cfg.Source.TemplateVersion != tagged {
		t.Errorf("template_version = %q, want the tagged commit %q", cfg.Source.TemplateVersion, tagged)
	}
	if cfg.Source.TemplateTrackingRef != "v1.0.0" {
		t.Errorf("template_tracking_ref = %q, want %q", cfg.Source.TemplateTrackingRef, "v1.0.0")
	}
}

func TestCreate_AtBranch(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "main\n"})
	tpl.Branch("next")
	onBranch := tpl.Commit("next work", testutil.Files{"app.txt": "next\n"})
	tpl.Checkout("main")

	p := testutil.Create(t, tpl, testutil.GitRef("next"))

	p.AssertFile("app.txt", "next\n")
	cfg := p.SyncConfig()
	if cfg.Source.TemplateVersion != onBranch {
		t.Errorf("template_version = %q, want the branch head %q", cfg.Source.TemplateVersion, onBranch)
	}
	if cfg.Source.TemplateTrackingRef != "next" {
		t.Errorf("template_tracking_ref = %q, want %q", cfg.Source.TemplateTrackingRef, "next")
	}
}

func TestCreate_AtCommitPinsTheProjectToThatCommit(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	first := tpl.Head()
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})

	p := testutil.Create(t, tpl, testutil.GitRef(first))

	p.AssertFile("app.txt", "one\n")
	cfg := p.SyncConfig()
	if cfg.Source.TemplateVersion != first {
		t.Errorf("template_version = %q, want %q", cfg.Source.TemplateVersion, first)
	}
	if cfg.Source.TemplateTrackingRef != first {
		t.Errorf("template_tracking_ref = %q, want the commit %q", cfg.Source.TemplateTrackingRef, first)
	}

	// Like a tag, a commit does not move, so there is nothing to sync.
	p.Sync().RequireOK().AssertStdoutContains("No differences found.")
	p.AssertFile("app.txt", "one\n")
}

func TestCreate_BranchNameWithSlashIsTrackedWhole(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "main\n"})
	tpl.Branch("feature/next")
	tpl.Commit("next work", testutil.Files{"app.txt": "next\n"})
	tpl.Checkout("main")

	p := testutil.Create(t, tpl, testutil.GitRef("feature/next"))

	if got := p.SyncConfig().Source.TemplateTrackingRef; got != "feature/next" {
		t.Errorf("template_tracking_ref = %q, want %q", got, "feature/next")
	}

	tpl.Checkout("feature/next")
	tpl.Commit("more", testutil.Files{"app.txt": "next again\n"})
	tpl.Checkout("main")
	p.Sync().RequireOK()
	p.AssertFile("app.txt", "next again\n")
}

func TestCreate_RelativeTemplatePathIsRecordedAbsolute(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	target := t.TempDir()

	// Run from the template's parent directory, naming the template by a
	// relative path.
	testutil.Run(t, filepath.Dir(tpl.Dir), "", "project", "create", "--quiet",
		"--template", filepath.Base(tpl.Dir), "--target", target).RequireOK()

	p := testutil.NewProjectAt(t, filepath.Join(target, "my-app"))
	if got := p.SyncConfig().Source.TemplatePath; !filepath.IsAbs(got) {
		t.Errorf("template_path = %q, want an absolute path", got)
	}

	// Sync runs from the project directory, where the relative path would
	// not resolve.
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})
	p.Sync().RequireOK()
	p.AssertFile("app.txt", "two\n")
}

func TestCreate_KeepsExecutableBit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not meaningful on Windows")
	}
	tpl := testutil.NewTemplate(t, nil)
	tpl.WriteFile("run.sh", []byte("#!/bin/sh\necho hi\n"), 0755)
	tpl.Commit("add script", nil)

	p := testutil.Create(t, tpl)

	if got := p.Mode("run.sh"); got&0111 == 0 {
		t.Errorf("run.sh mode = %v, want it executable", got)
	}
}

func TestCreate_InputFlagSetsValuesWithoutPrompting(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"README.md": "# {{ .name }}\n"})

	p := testutil.Create(t, tpl, testutil.Inputs(map[string]string{"name": "From A Flag"}))

	p.AssertFile("README.md", "# From A Flag\n")
	want := map[string]string{"name": "From A Flag", "slug": "my-app"}
	if got := p.SyncConfig().Inputs; !reflect.DeepEqual(got, want) {
		t.Errorf("inputs = %v, want %v", got, want)
	}
}

func TestCreate_InputFlagValueMayContainEqualsSign(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"README.md": "{{ .name }}\n"})

	p := testutil.Create(t, tpl, testutil.Inputs(map[string]string{"name": "a=b"}))

	p.AssertFile("README.md", "a=b\n")
}

func TestCreate_PromptsOnlyForInputsNotGivenAsFlags(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"README.md": "# {{ .name }}\n"})

	target := t.TempDir()
	// The one answer is for slug; name comes from the flag.
	res := testutil.Run(t, target, "calc\n", "project", "create", "--template", tpl.Dir, "--target", target,
		"--input", "name=Flagged").RequireOK()

	res.AssertStdoutContains("slug (default: my-app): ")
	res.AssertStdoutNotContains("name (default:")
	testutil.NewProjectAt(t, filepath.Join(target, "calc")).AssertFile("README.md", "# Flagged\n")
}

func TestCreate_InputFlagForUnknownInputFails(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"README.md": "x\n"})
	target := t.TempDir()

	res := testutil.Run(t, target, "", "project", "create", "--quiet", "--template", tpl.Dir, "--target", target,
		"--input", "nmae=typo").RequireError()

	if !strings.Contains(res.Err.Error(), "nmae") {
		t.Errorf("error does not name the unknown input: %v", res.Err)
	}
}

func TestCreate_MalformedInputFlagFails(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"README.md": "x\n"})
	target := t.TempDir()

	testutil.Run(t, target, "", "project", "create", "--quiet", "--template", tpl.Dir, "--target", target,
		"--input", "no-equals-sign").RequireError()
}

func TestCreate_TemplateUsingAnUndefinedInputFails(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"README.md": "owner={{ .owner }}\n"})
	target := t.TempDir()

	res := testutil.Run(t, target, "", "project", "create", "--quiet", "--template", tpl.Dir, "--target", target).RequireError()

	if !strings.Contains(res.Err.Error(), "owner") {
		t.Errorf("error does not name the undefined input: %v", res.Err)
	}
}

func TestCreate_SkipRenderDoubleStarMatchesAnyDepth(t *testing.T) {
	workflow := "run: echo ${{ github.ref }}\n"
	tpl := testutil.NewTemplate(t, testutil.Files{
		"top.yml":                  workflow,
		".github/workflows/ci.yml": workflow,
		"README.md":                "# {{ .name }}\n",
	}, testutil.SkipRender("**/*.yml"))

	p := testutil.Create(t, tpl)

	p.AssertFile("top.yml", workflow)
	p.AssertFile(".github/workflows/ci.yml", workflow)
	p.AssertFile("README.md", "# My App\n")
}

func TestCreate_SkipRenderCopiesFilesVerbatim(t *testing.T) {
	workflow := "steps:\n  - run: echo ${{ github.ref }}\n"
	tpl := testutil.NewTemplate(t, testutil.Files{
		"ci.yml":    workflow,
		"README.md": "# {{ .name }}\n",
	}, testutil.SkipRender("ci.yml"))

	p := testutil.Create(t, tpl)

	p.AssertFile("ci.yml", workflow)
	p.AssertFile("README.md", "# My App\n")
}

func TestCreate_NoRenderBlockIsKeptVerbatim(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{
		"ci.yml": "name: {{ .name }}\n{{/* no_render:start */}}ref: ${{ github.ref }}\n{{/* no_render:end */}}",
	})

	p := testutil.Create(t, tpl)

	p.AssertFile("ci.yml", "name: My App\nref: ${{ github.ref }}\n")
}

func TestCreate_UnrenderableTemplateFails(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"ci.yml": "ref: ${{ github.ref }}\n"})
	target := t.TempDir()

	testutil.Run(t, target, "", "project", "create", "--quiet", "--template", tpl.Dir, "--target", target).RequireError()
}
