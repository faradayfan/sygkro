package cmd_test

import (
	"reflect"
	"testing"

	"github.com/faradayfan/sygkro/internal/config"
	"github.com/faradayfan/sygkro/internal/testutil"
)

func TestLink_RecordsSourceWithoutChangingProjectFiles(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "from the template\n"})
	p := testutil.NewProject(t, testutil.Files{"README.md": "# Existing project\n"})

	p.Link(tpl).RequireOK()

	if got, want := p.Files(), []string{config.SyncConfigFileName, "README.md"}; !reflect.DeepEqual(got, want) {
		t.Errorf("project files after link = %v, want %v", got, want)
	}
	p.AssertFile("README.md", "# Existing project\n")

	cfg := p.SyncConfig()
	if cfg.Source.TemplatePath != tpl.Dir {
		t.Errorf("template_path = %q, want %q", cfg.Source.TemplatePath, tpl.Dir)
	}
	if cfg.Source.TemplateVersion != tpl.Head() {
		t.Errorf("template_version = %q, want the template's HEAD %q", cfg.Source.TemplateVersion, tpl.Head())
	}
	if cfg.Source.TemplateTrackingRef != "main" {
		t.Errorf("template_tracking_ref = %q, want %q", cfg.Source.TemplateTrackingRef, "main")
	}
}

func TestLink_ThenSyncBringsInLaterTemplateChanges(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.NewProject(t, testutil.Files{"app.txt": "one\n"})
	p.Link(tpl).RequireOK()

	// Linking records the current template version as already applied.
	p.Sync().RequireOK().AssertStdoutContains("No differences found.")

	tpl.Commit("v2", testutil.Files{"app.txt": "two\n", "new.txt": "new\n"})
	p.Sync().RequireOK()

	p.AssertFile("app.txt", "two\n")
	p.AssertFile("new.txt", "new\n")
}

func TestLink_MissingTargetDirectoryFails(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})

	testutil.Run(t, t.TempDir(), "", "project", "link", "--quiet", "--template", tpl.Dir, "--target", "does-not-exist").RequireError()
}

func TestLink_InputFlagSetsValues(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "{{ .name }}\n"})
	p := testutil.NewProject(t, nil)

	p.Link(tpl, testutil.Inputs(map[string]string{"name": "Linked"})).RequireOK()

	if got := p.SyncConfig().Inputs["name"]; got != "Linked" {
		t.Errorf("recorded input name = %q, want %q", got, "Linked")
	}
}
