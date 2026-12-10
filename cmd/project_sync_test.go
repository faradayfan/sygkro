package cmd_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/internal/config"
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

func TestSync_ConflictWritesMarkersIntoTheFileAndFails(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", "mine\n")
	v2 := tpl.Commit("v2", testutil.Files{"app.txt": "theirs\n"})

	res := p.Sync().RequireError()

	res.AssertStdoutContains("conflict: app.txt")
	if !strings.Contains(res.Err.Error(), "app.txt") {
		t.Errorf("error does not name the conflicted file: %v", res.Err)
	}
	conflict := p.AssertConflict("app.txt")
	for _, want := range []string{"mine\n", "theirs\n", "one\n"} {
		if !strings.Contains(conflict, want) {
			t.Errorf("conflicted file is missing %q:\n%s", want, conflict)
		}
	}
	p.AssertNoFile("app.txt.sygkro-conflict")
	// The template version is recorded: resolving the markers finishes the sync.
	if got := p.SyncConfig().Source.TemplateVersion; got != v2 {
		t.Errorf("template_version = %q, want the new template HEAD %q", got, v2)
	}
}

func TestSync_ConflictDoesNotBlockOtherFiles(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"clash.txt": "one\n", "clean.txt": "one\n"})
	p := testutil.Create(t, tpl)
	p.Write("clash.txt", "mine\n")
	tpl.Commit("v2", testutil.Files{"clash.txt": "theirs\n", "clean.txt": "two\n", "new.txt": "new\n"})

	p.Sync().RequireError()

	p.AssertConflict("clash.txt")
	p.AssertFile("clean.txt", "two\n")
	p.AssertFile("new.txt", "new\n")
}

func TestSync_RefusesToRunWhileConflictsAreUnresolved(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n", "other.txt": "one\n"})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", "mine\n")
	tpl.Commit("v2", testutil.Files{"app.txt": "theirs\n"})
	p.Sync().RequireError()
	conflicted := p.Read("app.txt")
	tpl.Commit("v3", testutil.Files{"other.txt": "two\n"})

	res := p.Sync().RequireError()

	if !strings.Contains(res.Err.Error(), "app.txt") {
		t.Errorf("error does not name the unresolved file: %v", res.Err)
	}
	p.AssertFile("app.txt", conflicted)
	p.AssertFile("other.txt", "one\n")

	// Once the markers are resolved, sync carries on.
	p.Write("app.txt", "resolved\n")
	p.Sync().RequireOK()
	p.AssertFile("app.txt", "resolved\n")
	p.AssertFile("other.txt", "two\n")
}

func TestSync_RecordsNewVersionWhenNoFileChanged(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	v2 := tpl.Commit("v2: nothing a project would see", nil)

	p.Sync().RequireOK().AssertStdoutContains("No differences found.")

	if got := p.SyncConfig().Source.TemplateVersion; got != v2 {
		t.Errorf("template_version = %q, want the new template HEAD %q", got, v2)
	}
}

// binary returns bytes that are not valid text, tagged so versions differ.
func binary(tag string) []byte {
	return append([]byte{0x89, 'P', 'N', 'G', 0x00, 0x01, 0x02, 0xff}, tag...)
}

func TestSync_UnmodifiedBinaryFileTakesTemplateChange(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	tpl.WriteFile("logo.png", binary("v1"), 0644)
	tpl.Commit("add logo", nil)
	p := testutil.Create(t, tpl)
	tpl.WriteFile("logo.png", binary("v2"), 0644)
	tpl.Commit("new logo", nil)

	p.Sync().RequireOK().AssertStdoutContains("updated: logo.png")

	if got := p.ReadFile("logo.png"); string(got) != string(binary("v2")) {
		t.Errorf("logo.png = %q, want the template's new bytes %q", got, binary("v2"))
	}
}

func TestSync_BinaryFileChangedOnBothSidesIsAConflictThatKeepsTheProjectFile(t *testing.T) {
	tpl := testutil.NewTemplate(t, nil)
	tpl.WriteFile("logo.png", binary("v1"), 0644)
	tpl.Commit("add logo", nil)
	p := testutil.Create(t, tpl)
	p.WriteFile("logo.png", binary("mine"), 0644)
	tpl.WriteFile("logo.png", binary("v2"), 0644)
	tpl.Commit("new logo", nil)

	res := p.Sync().RequireError()

	res.AssertStdoutContains("conflict (binary file, kept the project's version; the template's version is in logo.png.sygkro-template): logo.png")
	if got := p.ReadFile("logo.png"); string(got) != string(binary("mine")) {
		t.Errorf("logo.png = %q, want the project's bytes %q", got, binary("mine"))
	}
	if got := p.ReadFile("logo.png.sygkro-template"); string(got) != string(binary("v2")) {
		t.Errorf("logo.png.sygkro-template = %q, want the template's bytes %q", got, binary("v2"))
	}
}

func TestSync_RefusesToRunWhileABinaryConflictIsUnresolved(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"other.txt": "one\n"})
	tpl.WriteFile("logo.png", binary("v1"), 0644)
	tpl.Commit("add logo", nil)
	p := testutil.Create(t, tpl)
	p.WriteFile("logo.png", binary("mine"), 0644)
	tpl.WriteFile("logo.png", binary("v2"), 0644)
	tpl.Commit("new logo", nil)
	p.Sync().RequireError()
	tpl.Commit("v3", testutil.Files{"other.txt": "two\n"})

	res := p.Sync().RequireError()

	if !strings.Contains(res.Err.Error(), "logo.png.sygkro-template") {
		t.Errorf("error does not name the file left by the binary conflict: %v", res.Err)
	}
	p.AssertFile("other.txt", "one\n")
}

func TestSync_RunsAgainOnceABinaryConflictIsResolved(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"other.txt": "one\n"})
	tpl.WriteFile("logo.png", binary("v1"), 0644)
	tpl.Commit("add logo", nil)
	p := testutil.Create(t, tpl)
	p.WriteFile("logo.png", binary("mine"), 0644)
	tpl.WriteFile("logo.png", binary("v2"), 0644)
	tpl.Commit("new logo", nil)
	p.Sync().RequireError()
	tpl.Commit("v3", testutil.Files{"other.txt": "two\n"})

	p.Remove("logo.png.sygkro-template")
	p.Sync().RequireOK()

	p.AssertFile("other.txt", "two\n")
	if got := p.ReadFile("logo.png"); string(got) != string(binary("mine")) {
		t.Errorf("logo.png = %q, want the project's bytes %q", got, binary("mine"))
	}
}

func TestSync_InputFlagRerendersWithTheNewValue(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "top\nname: {{ .name }}\nl3\nl4\nl5\nl6\nl7\nbottom\n"})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", "top\nname: My App\nl3\nl4\nl5\nl6\nl7\nbottom-mine\n")

	res := p.Sync("--input", "name=Renamed").RequireOK()

	res.AssertStdoutContains(`input name changed from "My App" to "Renamed"`)
	p.AssertFile("app.txt", "top\nname: Renamed\nl3\nl4\nl5\nl6\nl7\nbottom-mine\n")
	if got := p.SyncConfig().Inputs["name"]; got != "Renamed" {
		t.Errorf("recorded input name = %q, want %q", got, "Renamed")
	}
}

func TestSync_InputFlagAppliesTogetherWithTemplateChanges(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "name: {{ .name }}\n", "other.txt": "one\n"})
	p := testutil.Create(t, tpl)
	tpl.Commit("v2", testutil.Files{"other.txt": "two\n"})

	p.Sync("--input", "name=Renamed").RequireOK()

	p.AssertFile("app.txt", "name: Renamed\n")
	p.AssertFile("other.txt", "two\n")
	if got := p.SyncConfig().Source.TemplateVersion; got != tpl.Head() {
		t.Errorf("template_version = %q, want the template's HEAD %q", got, tpl.Head())
	}
}

func TestSync_InputFlagConflictsWithAnEditOfTheSameLine(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "name: {{ .name }}\n"})
	p := testutil.Create(t, tpl)
	p.Write("app.txt", "name: Mine\n")

	p.Sync("--input", "name=Renamed").RequireError()

	p.AssertConflict("app.txt")
	if got := p.SyncConfig().Inputs["name"]; got != "Renamed" {
		t.Errorf("recorded input name = %q, want %q", got, "Renamed")
	}
}

func TestSync_InputFlagRejectsAnInputTheTemplateDoesNotDefine(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "name: {{ .name }}\n"})
	p := testutil.Create(t, tpl)

	res := p.Sync("--input", "nope=x").RequireError()

	if !strings.Contains(res.Err.Error(), "nope") {
		t.Errorf("error does not name the unknown input: %v", res.Err)
	}
	p.AssertFile("app.txt", "name: My App\n")
	if _, ok := p.SyncConfig().Inputs["nope"]; ok {
		t.Errorf("unknown input was recorded in the sync file")
	}
}

func TestSync_EditingAnInputInTheSyncFileDoesNotRerender(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "name: {{ .name }}\n"})
	p := testutil.Create(t, tpl)
	cfg := p.SyncConfig()
	cfg.Inputs["name"] = "Edited By Hand"
	if err := cfg.Write(filepath.Join(p.Dir, config.SyncConfigFileName)); err != nil {
		t.Fatal(err)
	}

	p.Sync().RequireOK().AssertStdoutContains("No differences found.")

	p.AssertFile("app.txt", "name: My App\n")
}

func TestSync_BinaryFileChangedOnlyInTheProjectIsKept(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	tpl.WriteFile("logo.png", binary("v1"), 0644)
	tpl.Commit("add logo", nil)
	p := testutil.Create(t, tpl)
	p.WriteFile("logo.png", binary("mine"), 0644)
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n"})

	p.Sync().RequireOK()

	if got := p.ReadFile("logo.png"); string(got) != string(binary("mine")) {
		t.Errorf("logo.png = %q, want the project's bytes %q", got, binary("mine"))
	}
}

func TestSync_NewTemplateInputTakesItsDefaultAndIsRecorded(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "name={{ .name }}\n"})
	p := testutil.Create(t, tpl)
	tpl.SetConfig(func(c *config.TemplateConfig) {
		c.Templating.Inputs["owner"] = "nobody"
	})
	tpl.Commit("v2", testutil.Files{"app.txt": "name={{ .name }}\nowner={{ .owner }}\n"})

	p.Sync().RequireOK().AssertStdoutContains("owner")

	p.AssertFile("app.txt", "name=My App\nowner=nobody\n")
	if got := p.SyncConfig().Inputs["owner"]; got != "nobody" {
		t.Errorf("recorded input owner = %q, want the default %q", got, "nobody")
	}
}

func TestSync_ConfigFlagSyncsTheProjectThatHoldsTheConfig(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	tpl.Commit("v2", testutil.Files{"app.txt": "two\n", "new.txt": "new\n"})
	elsewhere := t.TempDir()

	testutil.Run(t, elsewhere, "", "project", "sync", "--config", filepath.Join(p.Dir, config.SyncConfigFileName)).RequireOK()

	p.AssertFile("app.txt", "two\n")
	p.AssertFile("new.txt", "new\n")
	entries, err := os.ReadDir(elsewhere)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Errorf("sync wrote %d entries into the working directory, want none", len(entries))
	}
}

func TestSync_NewFileKeepsItsExecutableBit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not meaningful on Windows")
	}
	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "one\n"})
	p := testutil.Create(t, tpl)
	tpl.WriteFile("run.sh", []byte("#!/bin/sh\necho hi\n"), 0755)
	tpl.Commit("v2", nil)

	p.Sync().RequireOK()

	if got := p.Mode("run.sh"); got&0111 == 0 {
		t.Errorf("run.sh mode = %v, want it executable", got)
	}
}

func TestSync_TemplateThatIsNotAGitRepositoryFails(t *testing.T) {
	dir := t.TempDir()
	testutil.Run(t, dir, "", "template", "new", "my-template").RequireOK()
	testutil.Run(t, dir, "", "project", "create", "--quiet", "--template", "my-template", "--target", "out").RequireOK()
	projectDir := filepath.Join(dir, "out", "my-project")
	before, err := os.ReadFile(filepath.Join(projectDir, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectDir, "README.md"), append(before, "mine\n"...), 0644); err != nil {
		t.Fatal(err)
	}

	res := testutil.Run(t, projectDir, "", "project", "sync").RequireError()

	if !strings.Contains(res.Err.Error(), "git") {
		t.Errorf("error does not explain that the template must be a git repository: %v", res.Err)
	}
	after, _ := os.ReadFile(filepath.Join(projectDir, "README.md"))
	if string(after) != string(before)+"mine\n" {
		t.Errorf("sync changed README.md even though it failed")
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

func TestSync_InputFlagThatRenamesAFileAddsTheNewNameAndKeepsTheOld(t *testing.T) {
	tpl := testutil.NewTemplate(t, testutil.Files{"{{ .name }}.txt": "hello\n"})
	p := testutil.Create(t, tpl)

	res := p.Sync("--input", "name=Renamed").RequireOK()

	res.AssertStdoutContains("added: Renamed.txt")
	res.AssertStdoutContains("deleted in template (kept): My App.txt")
	p.AssertFile("Renamed.txt", "hello\n")
	p.AssertFile("My App.txt", "hello\n")
}
