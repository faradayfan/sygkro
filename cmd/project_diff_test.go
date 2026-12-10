package cmd_test

import (
	"testing"

	"github.com/faradayfan/sygkro/internal/testutil"
)

func TestDiff_NoTemplateChanges(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", "edited by the project\n")

	// Only template-side changes are shown, so a project edit alone is not a
	// difference.
	p.Diff().RequireOK().AssertStdoutContains("No differences found.")
}

func TestDiff_ShowsTemplateChangesWithoutApplyingThem(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"config.yaml": "app: {{ .name }}\nport: 8080\n"})
	p := testutil.Create(t, tpl)
	created := p.SyncConfig().Source.TemplateVersion
	tpl.Commit("v2", testutil.Files{"config.yaml": "app: {{ .name }}\nport: 9090\n"})

	res := p.Diff().RequireOK()

	res.AssertStdoutContains("--- upstream-template-old/config.yaml")
	res.AssertStdoutContains("+++ upstream-template-new/config.yaml")
	res.AssertStdoutContains("-port: 8080")
	res.AssertStdoutContains("+port: 9090")
	// Unchanged lines appear rendered, as context.
	res.AssertStdoutContains(" app: My App")

	p.AssertFile("config.yaml", "app: My App\nport: 8080\n")
	if got := p.SyncConfig().Source.TemplateVersion; got != created {
		t.Errorf("diff changed template_version to %q, want it left at %q", got, created)
	}
}

func TestDiff_GitRefComparesAgainstAnotherBranch(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "main\n"})
	p := testutil.Create(t, tpl)
	tpl.Branch("next")
	tpl.Commit("next work", testutil.Files{"app.txt": "next\n"})
	tpl.Checkout("main")

	p.Diff().RequireOK().AssertStdoutContains("No differences found.")
	p.Diff("--git-ref", "next").RequireOK().AssertStdoutContains("+next")
}

func TestDiff_AddedAndDeletedFilesHaveCleanHeaders(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"old.txt": "old\n", "keep.txt": "keep\n"})
	p := testutil.Create(t, tpl)
	tpl.Remove("old.txt")
	tpl.Commit("v2", testutil.Files{"new.txt": "new\n"})

	res := p.Diff().RequireOK()

	res.AssertStdoutContains("diff --git upstream-template-old/new.txt upstream-template-new/new.txt")
	res.AssertStdoutContains("diff --git upstream-template-old/old.txt upstream-template-new/old.txt")
	res.AssertStdoutNotContains("sygkro-diff-")
}
