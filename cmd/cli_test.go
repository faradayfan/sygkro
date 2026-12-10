package cmd_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/faradayfan/sygkro/internal/testutil"
)

func TestVersion_PrintsVersion(t *testing.T) {
	res := testutil.Run(t, t.TempDir(), "", "version").RequireOK()
	res.AssertStdoutContains("Sygkro version: ")
}

func TestUnknownCommand_Fails(t *testing.T) {
	testutil.Run(t, t.TempDir(), "", "no-such-command").RequireError()
}

func TestTemplateNew_CreatesAUsableTemplate(t *testing.T) {
	dir := t.TempDir()

	testutil.Run(t, dir, "", "template", "new", "my-template").RequireOK()

	for _, path := range []string{
		"my-template/sygkro.template.yaml",
		"my-template/{{ .slug }}/README.md",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path))); err != nil {
			t.Errorf("expected %s to exist: %v", path, err)
		}
	}

	// The new template works as a create source straight away, before it is
	// put under version control.
	testutil.Run(t, dir, "", "project", "create", "--quiet", "--template", "my-template", "--target", "out").RequireOK()
	if _, err := os.Stat(filepath.Join(dir, "out", "my-project", "README.md")); err != nil {
		t.Errorf("expected the project README to be rendered: %v", err)
	}
}

func TestTemplateNew_ExistingDirectoryFails(t *testing.T) {
	dir := t.TempDir()
	testutil.Run(t, dir, "", "template", "new", "my-template").RequireOK()
	testutil.Run(t, dir, "", "template", "new", "my-template").RequireError()
}

func TestProject_HasNoBackfillCommand(t *testing.T) {
	res := testutil.Run(t, t.TempDir(), "", "project", "--help").RequireOK()
	res.AssertStdoutNotContains("backfill")
}
