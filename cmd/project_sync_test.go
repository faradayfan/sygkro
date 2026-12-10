package cmd_test

import (
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/internal/testutil"
)

// tenLines is a file long enough that an edit near the top and an edit near
// the bottom are far enough apart to merge cleanly.
const tenLines = "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8\nl9\nl10\n"

func TestSync_NoTemplateChanges(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": tenLines})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", strings.Replace(tenLines, "l2\n", "l2-mine\n", 1))

	p.Sync().RequireOK().AssertStdoutContains("No differences found.")

	p.AssertFile("app.txt", strings.Replace(tenLines, "l2\n", "l2-mine\n", 1))
	p.AssertNoFile("app.txt.sygkro-conflict")
}

func TestSync_UnmodifiedFileTakesTemplateChange(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	v2 := tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})

	p.Sync().RequireOK().AssertStdoutContains("updated: app.txt")

	p.AssertFile("app.txt", "two\n")
	if got := p.SyncConfig().Source.TemplateVersion; got != v2 {
		t.Errorf("template_version = %q, want the new template HEAD %q", got, v2)
	}
}

func TestSync_MergesNonOverlappingEdits(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": tenLines})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", strings.Replace(tenLines, "l2\n", "l2-mine\n", 1))
	tpl.Commit("v2", testutil.Files{"app.txt": strings.Replace(tenLines, "l9\n", "l9-theirs\n", 1)})

	p.Sync().RequireOK().AssertStdoutContains("updated: app.txt")

	want := strings.Replace(tenLines, "l2\n", "l2-mine\n", 1)
	want = strings.Replace(want, "l9\n", "l9-theirs\n", 1)
	p.AssertFile("app.txt", want)
	p.AssertNoFile("app.txt.sygkro-conflict")
}

func TestSync_KeepsProjectEditsToFilesTheTemplateDidNotChange(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{
		"mine.txt":   "original\n",
		"theirs.txt": "original\n",
	})
	p := testutil.Create(t, tpl)
	p.Write("mine.txt", "edited by the project\n")
	tpl.Commit("v2", testutil.Files{"theirs.txt": "edited by the template\n"})

	p.Sync().RequireOK()

	p.AssertFile("mine.txt", "edited by the project\n")
	p.AssertFile("theirs.txt", "edited by the template\n")
}

func TestSync_IsIdempotent(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": tenLines})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", strings.Replace(tenLines, "l2\n", "l2-mine\n", 1))
	tpl.Commit("v2", testutil.Files{"app.txt": strings.Replace(tenLines, "l9\n", "l9-theirs\n", 1)})
	p.Sync().RequireOK()
	merged := p.Read("app.txt")

	p.Sync().RequireOK().AssertStdoutContains("No differences found.")

	p.AssertFile("app.txt", merged)
}

func TestSync_ConflictLeavesProjectFileAndWritesConflictFile(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", "mine\n")
	tpl.Commit("v2", testutil.Files{"app.txt": "theirs\n"})

	res := p.Sync()

	res.AssertStdoutContains("conflict: app.txt (see app.txt.sygkro-conflict)")
	p.AssertFile("app.txt", "mine\n")
	conflict := p.AssertConflict("app.txt")
	for _, want := range []string{"mine\n", "theirs\n", "one\n"} {
		if !strings.Contains(conflict, want) {
			t.Errorf("conflict file is missing %q:\n%s", want, conflict)
		}
	}
}

func TestSync_AddsNewTemplateFile(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	tpl.Commit("v2", testutil.Files{"docs/{{ .slug }}.md": "# {{ .name }}\n"})

	p.Sync().RequireOK().AssertStdoutContains("added: docs/my-app.md")

	p.AssertFile("docs/my-app.md", "# My App\n")
}

func TestSync_KeepsFileTheTemplateDeleted(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n", "old.txt": "old\n"})
	p := testutil.Create(t, tpl)
	tpl.Remove("old.txt")
	tpl.Commit("v2", nil)

	p.Sync().RequireOK().AssertStdoutContains("deleted in template (kept): old.txt")

	p.AssertFile("old.txt", "old\n")
}

func TestSync_RespectsFileTheProjectDeleted(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n", "unwanted.txt": "x\n"})
	p := testutil.Create(t, tpl)
	p.Remove("unwanted.txt")
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})

	p.Sync().RequireOK()

	p.AssertNoFile("unwanted.txt")
	p.AssertFile("app.txt", "two\n")
}

func TestSync_LeavesProjectOnlyFilesAlone(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	p.Write("notes/local.txt", "only in the project\n")
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})

	p.Sync().RequireOK().AssertStdoutNotContains("local.txt")

	p.AssertFile("notes/local.txt", "only in the project\n")
}

func TestSync_GitRefSwitchesToAnotherBranch(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "main\n"})
	p := testutil.Create(t, tpl)
	tpl.Branch("next")
	onBranch := tpl.Commit("next work", testutil.Files{"app.txt": "next\n"})
	tpl.Checkout("main")

	p.Sync("--git-ref", "next").RequireOK()

	p.AssertFile("app.txt", "next\n")
	if got := p.SyncConfig().Source.TemplateVersion; got != onBranch {
		t.Errorf("template_version = %q, want the branch head %q", got, onBranch)
	}
}

func TestSync_DoesNotTouchALocalTemplateRepository(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	v2 := tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})

	p.Diff().RequireOK()
	p.Sync().RequireOK()

	if got := tpl.CurrentBranch(); got != "main" {
		t.Errorf("template repository is on %q after diff and sync, want it still on main", got)
	}
	if got := tpl.Head(); got != v2 {
		t.Errorf("template repository HEAD = %q after diff and sync, want %q", got, v2)
	}
	// Running diff first must not stop sync from seeing the update.
	p.AssertFile("app.txt", "two\n")
}

func TestSync_WithoutSyncConfigFails(t *testing.T) {
	testutil.Run(t, t.TempDir(), "", "project", "sync").RequireError()
}
