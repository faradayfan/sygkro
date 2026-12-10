package git

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// setupMergeDir creates a temp directory and writes the given files into it.
// Files is a map of relative path → content.
func setupMergeDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for relPath, content := range files {
		fullPath := filepath.Join(dir, relPath)
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			t.Fatalf("failed to create dir for %s: %v", relPath, err)
		}
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", relPath, err)
		}
	}
	return dir
}

// readFile reads a file and returns its content, failing the test on error.
func readFileContent(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read %s: %v", path, err)
	}
	return string(content)
}

// --- ThreeWayMerge Tests ---

func TestThreeWayMerge_CleanMerge_TemplateOnlyChange(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nline2\nline3\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nline2\nline3\n", // unchanged
	})
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nmodified\nline3\n", // template changed line2
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	if len(result.Files) != 1 {
		t.Fatalf("expected 1 file result, got %d", len(result.Files))
	}
	if result.Files[0].Status != MergeClean {
		t.Errorf("expected MergeClean, got %d", result.Files[0].Status)
	}
	if result.HasConflict {
		t.Error("expected no conflicts")
	}

	// Apply and verify
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	content := readFileContent(t, filepath.Join(ours, "file.txt"))
	expected := "line1\nmodified\nline3\n"
	if content != expected {
		t.Errorf("merged content = %q, want %q", content, expected)
	}
}

func TestThreeWayMerge_CleanMerge_UserOnlyChange(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nline2\nline3\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nuser_change\nline3\n", // user changed line2
	})
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nline2\nline3\n", // template unchanged
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	// Template didn't change, so this should be MergeUnchanged
	for _, f := range result.Files {
		if f.Status != MergeUnchanged {
			t.Errorf("expected MergeUnchanged for %s, got %d", f.RelPath, f.Status)
		}
	}

	// User's change should be preserved (file untouched)
	content := readFileContent(t, filepath.Join(ours, "file.txt"))
	expected := "line1\nuser_change\nline3\n"
	if content != expected {
		t.Errorf("file content = %q, want %q", content, expected)
	}
}

func TestThreeWayMerge_CleanMerge_BothChangeDifferentLines(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nline2\nline3\nline4\nline5\nline6\nline7\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nuser_change\nline3\nline4\nline5\nline6\nline7\n", // user changed line2
	})
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nline2\nline3\nline4\nline5\nline6\ntemplate_change\n", // template changed line7
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	if result.HasConflict {
		t.Error("expected no conflicts")
	}

	// Find the file result
	found := false
	for _, f := range result.Files {
		if f.RelPath == "file.txt" {
			found = true
			if f.Status != MergeClean {
				t.Errorf("expected MergeClean, got %d", f.Status)
			}
		}
	}
	if !found {
		t.Error("file.txt not found in results")
	}

	// Apply and verify both changes are present
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	content := readFileContent(t, filepath.Join(ours, "file.txt"))
	if !strings.Contains(content, "user_change") {
		t.Error("user change not preserved in merged content")
	}
	if !strings.Contains(content, "template_change") {
		t.Error("template change not applied in merged content")
	}
}

func TestThreeWayMerge_Conflict_BothChangeSameLines(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nline2\nline3\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nuser_change\nline3\n",
	})
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "line1\ntemplate_change\nline3\n",
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	if !result.HasConflict {
		t.Error("expected conflicts")
	}

	found := false
	for _, f := range result.Files {
		if f.RelPath == "file.txt" {
			found = true
			if f.Status != MergeConflict {
				t.Errorf("expected MergeConflict, got %d", f.Status)
			}
			if f.Binary {
				t.Error("a text conflict must not be reported as binary")
			}
		}
	}
	if !found {
		t.Error("file.txt not found in results")
	}

	// Apply and verify the conflict is marked in the file itself
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}

	if fileExists(filepath.Join(ours, "file.txt.sygkro-conflict")) {
		t.Error("no separate conflict file should be written")
	}

	conflictContent := readFileContent(t, filepath.Join(ours, "file.txt"))
	if !strings.HasPrefix(conflictContent, "line1\n") || !strings.HasSuffix(conflictContent, "line3\n") {
		t.Errorf("lines outside the conflict should be left alone: %q", conflictContent)
	}
	if !strings.Contains(conflictContent, "<<<<<<<") {
		t.Error("conflict file missing <<<<<<< markers")
	}
	if !strings.Contains(conflictContent, "=======") {
		t.Error("conflict file missing ======= markers")
	}
	if !strings.Contains(conflictContent, ">>>>>>>") {
		t.Error("conflict file missing >>>>>>> markers")
	}
	if !strings.Contains(conflictContent, "user_change") {
		t.Error("conflict file missing user's change")
	}
	if !strings.Contains(conflictContent, "template_change") {
		t.Error("conflict file missing template's change")
	}
}

func TestThreeWayMerge_NewFileInTemplate(t *testing.T) {
	base := setupMergeDir(t, map[string]string{})
	ours := setupMergeDir(t, map[string]string{})
	theirs := setupMergeDir(t, map[string]string{
		"newfile.txt": "new content\n",
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	if result.HasConflict {
		t.Error("expected no conflicts")
	}

	found := false
	for _, f := range result.Files {
		if f.RelPath == "newfile.txt" {
			found = true
			if f.Status != MergeNewFile {
				t.Errorf("expected MergeNewFile, got %d", f.Status)
			}
		}
	}
	if !found {
		t.Error("newfile.txt not found in results")
	}

	// Apply and verify file is created
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	content := readFileContent(t, filepath.Join(ours, "newfile.txt"))
	if content != "new content\n" {
		t.Errorf("new file content = %q, want %q", content, "new content\n")
	}
}

func TestThreeWayMerge_DeletedFileInTemplate(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"removed.txt": "old content\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"removed.txt": "old content\n",
	})
	theirs := setupMergeDir(t, map[string]string{})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	found := false
	for _, f := range result.Files {
		if f.RelPath == "removed.txt" {
			found = true
			if f.Status != MergeDeletedFile {
				t.Errorf("expected MergeDeletedFile, got %d", f.Status)
			}
		}
	}
	if !found {
		t.Error("removed.txt not found in results")
	}

	// Apply and verify file is NOT deleted
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	if !fileExists(filepath.Join(ours, "removed.txt")) {
		t.Error("file should NOT be deleted by ApplyMerge")
	}
}

func TestThreeWayMerge_UserDeletedFile_NoTemplateChange(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"file.txt": "content\n",
	})
	ours := setupMergeDir(t, map[string]string{}) // user deleted
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "content\n", // template unchanged
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	// Should respect user's deletion since template didn't change
	for _, f := range result.Files {
		if f.RelPath == "file.txt" && f.Status != MergeUnchanged {
			t.Errorf("expected MergeUnchanged for user-deleted file, got %d", f.Status)
		}
	}

	// File should NOT reappear
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	if fileExists(filepath.Join(ours, "file.txt")) {
		t.Error("user-deleted file should not be recreated")
	}
}

func TestThreeWayMerge_UserDeletedFile_TemplateChanged(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"file.txt": "old\n",
	})
	ours := setupMergeDir(t, map[string]string{}) // user deleted
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "new\n", // template changed
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	found := false
	for _, f := range result.Files {
		if f.RelPath == "file.txt" {
			found = true
			if f.Status != MergeNewFile {
				t.Errorf("expected MergeNewFile, got %d", f.Status)
			}
		}
	}
	if !found {
		t.Error("file.txt not found in results")
	}

	// Apply — file should be created with new content
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	content := readFileContent(t, filepath.Join(ours, "file.txt"))
	if content != "new\n" {
		t.Errorf("file content = %q, want %q", content, "new\n")
	}
}

func TestThreeWayMerge_AllIdentical(t *testing.T) {
	content := "same content\n"
	base := setupMergeDir(t, map[string]string{"file.txt": content})
	ours := setupMergeDir(t, map[string]string{"file.txt": content})
	theirs := setupMergeDir(t, map[string]string{"file.txt": content})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	if result.HasConflict {
		t.Error("expected no conflicts")
	}
	// All unchanged — Files list should be empty (unchanged files are not added)
	for _, f := range result.Files {
		if f.Status != MergeUnchanged {
			t.Errorf("expected MergeUnchanged, got %d for %s", f.Status, f.RelPath)
		}
	}
}

func TestThreeWayMerge_SubdirectoryFiles(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"sub/dir/file.txt": "original\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"sub/dir/file.txt": "original\n",
	})
	theirs := setupMergeDir(t, map[string]string{
		"sub/dir/file.txt": "updated\n",
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	found := false
	for _, f := range result.Files {
		if f.RelPath == filepath.Join("sub", "dir", "file.txt") {
			found = true
			if f.Status != MergeClean {
				t.Errorf("expected MergeClean, got %d", f.Status)
			}
		}
	}
	if !found {
		t.Error("sub/dir/file.txt not found in results")
	}

	// Apply and verify
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	content := readFileContent(t, filepath.Join(ours, "sub", "dir", "file.txt"))
	if content != "updated\n" {
		t.Errorf("content = %q, want %q", content, "updated\n")
	}
}

func TestThreeWayMerge_NewFileInSubdirectory(t *testing.T) {
	base := setupMergeDir(t, map[string]string{})
	ours := setupMergeDir(t, map[string]string{})
	theirs := setupMergeDir(t, map[string]string{
		"new/sub/dir/file.txt": "new content\n",
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	// Apply and verify directory is created
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	content := readFileContent(t, filepath.Join(ours, "new", "sub", "dir", "file.txt"))
	if content != "new content\n" {
		t.Errorf("content = %q, want %q", content, "new content\n")
	}
}

func TestThreeWayMerge_EmptyBase_FirstSync(t *testing.T) {
	base := setupMergeDir(t, map[string]string{}) // empty base (first sync)
	ours := setupMergeDir(t, map[string]string{
		"existing.txt": "user content\n",
	})
	theirs := setupMergeDir(t, map[string]string{
		"existing.txt": "template content\n", // different from user's
		"newfile.txt":  "brand new\n",
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	// existing.txt: no base, different ours vs theirs → conflict
	// newfile.txt: no base, no ours → new file
	for _, f := range result.Files {
		switch f.RelPath {
		case "existing.txt":
			if f.Status != MergeConflict {
				t.Errorf("expected MergeConflict for existing.txt, got %d", f.Status)
			}
		case "newfile.txt":
			if f.Status != MergeNewFile {
				t.Errorf("expected MergeNewFile for newfile.txt, got %d", f.Status)
			}
		}
	}
}

func TestThreeWayMerge_EmptyBase_IdenticalFiles(t *testing.T) {
	base := setupMergeDir(t, map[string]string{}) // empty base
	ours := setupMergeDir(t, map[string]string{
		"file.txt": "same content\n",
	})
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "same content\n", // identical to ours
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	// Same content, should be unchanged
	if result.HasConflict {
		t.Error("expected no conflicts for identical files")
	}
}

func TestThreeWayMerge_MultipleFiles_MixedOutcomes(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"clean.txt":     "line1\nline2\nline3\nline4\nline5\nline6\nline7\n",
		"conflict.txt":  "line1\nline2\nline3\n",
		"deleted.txt":   "will be deleted\n",
		"unchanged.txt": "stays the same\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"clean.txt":     "line1\nuser_line2\nline3\nline4\nline5\nline6\nline7\n", // user changed line2
		"conflict.txt":  "line1\nuser_change\nline3\n",                            // user changed line2
		"deleted.txt":   "will be deleted\n",
		"unchanged.txt": "stays the same\n",
	})
	theirs := setupMergeDir(t, map[string]string{
		"clean.txt":     "line1\nline2\nline3\nline4\nline5\nline6\ntemplate_line7\n", // template changed line7
		"conflict.txt":  "line1\ntemplate_change\nline3\n",                            // template also changed line2
		"unchanged.txt": "stays the same\n",
		"newfile.txt":   "brand new\n",
		// deleted.txt removed from template
	})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}

	if !result.HasConflict {
		t.Error("expected HasConflict to be true")
	}

	statuses := make(map[string]MergeStatus)
	for _, f := range result.Files {
		statuses[f.RelPath] = f.Status
	}

	if s, ok := statuses["clean.txt"]; !ok || s != MergeClean {
		t.Errorf("clean.txt: expected MergeClean, got %v", s)
	}
	if s, ok := statuses["conflict.txt"]; !ok || s != MergeConflict {
		t.Errorf("conflict.txt: expected MergeConflict, got %v", s)
	}
	if s, ok := statuses["deleted.txt"]; !ok || s != MergeDeletedFile {
		t.Errorf("deleted.txt: expected MergeDeletedFile, got %v", s)
	}
	if s, ok := statuses["newfile.txt"]; !ok || s != MergeNewFile {
		t.Errorf("newfile.txt: expected MergeNewFile, got %v", s)
	}
	// unchanged.txt should not appear in results (it's filtered as MergeUnchanged)
	if s, ok := statuses["unchanged.txt"]; ok && s != MergeUnchanged {
		t.Errorf("unchanged.txt: expected not in results or MergeUnchanged, got %v", s)
	}

	// Apply and verify
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}

	// clean.txt should have both changes
	cleanContent := readFileContent(t, filepath.Join(ours, "clean.txt"))
	if !strings.Contains(cleanContent, "user_line2") {
		t.Error("clean.txt missing user change")
	}
	if !strings.Contains(cleanContent, "template_line7") {
		t.Error("clean.txt missing template change")
	}

	// conflict.txt should hold both sides between conflict markers
	conflictMarked := readFileContent(t, filepath.Join(ours, "conflict.txt"))
	for _, want := range []string{"<<<<<<< project", "user_change", "=======", ">>>>>>> template"} {
		if !strings.Contains(conflictMarked, want) {
			t.Errorf("conflict.txt is missing %q: %q", want, conflictMarked)
		}
	}

	// newfile.txt should be created
	newContent := readFileContent(t, filepath.Join(ours, "newfile.txt"))
	if newContent != "brand new\n" {
		t.Errorf("newfile.txt content = %q", newContent)
	}

	// deleted.txt should still exist
	if !fileExists(filepath.Join(ours, "deleted.txt")) {
		t.Error("deleted.txt should not be auto-deleted")
	}
}

// --- mergeFile unit tests ---

func TestMergeFile_CleanMerge(t *testing.T) {
	baseDir := setupMergeDir(t, map[string]string{
		"file": "line1\nline2\nline3\nline4\nline5\nline6\nline7\n",
	})
	oursDir := setupMergeDir(t, map[string]string{
		"file": "line1\nuser\nline3\nline4\nline5\nline6\nline7\n",
	})
	theirsDir := setupMergeDir(t, map[string]string{
		"file": "line1\nline2\nline3\nline4\nline5\nline6\ntemplate\n",
	})

	merged, hasConflict, err := mergeFile(
		filepath.Join(baseDir, "file"),
		filepath.Join(oursDir, "file"),
		filepath.Join(theirsDir, "file"),
	)
	if err != nil {
		t.Fatalf("mergeFile failed: %v", err)
	}
	if hasConflict {
		t.Error("expected no conflict")
	}
	if !strings.Contains(string(merged), "user") {
		t.Error("merged missing user change")
	}
	if !strings.Contains(string(merged), "template") {
		t.Error("merged missing template change")
	}
}

func TestMergeFile_ConflictMerge(t *testing.T) {
	baseDir := setupMergeDir(t, map[string]string{
		"file": "line1\nline2\nline3\n",
	})
	oursDir := setupMergeDir(t, map[string]string{
		"file": "line1\nuser\nline3\n",
	})
	theirsDir := setupMergeDir(t, map[string]string{
		"file": "line1\ntemplate\nline3\n",
	})

	merged, hasConflict, err := mergeFile(
		filepath.Join(baseDir, "file"),
		filepath.Join(oursDir, "file"),
		filepath.Join(theirsDir, "file"),
	)
	if err != nil {
		t.Fatalf("mergeFile failed: %v", err)
	}
	if !hasConflict {
		t.Error("expected conflict")
	}
	if !strings.Contains(string(merged), "<<<<<<<") {
		t.Error("merged missing conflict markers")
	}
}

func TestMergeFile_EmptyBase(t *testing.T) {
	oursDir := setupMergeDir(t, map[string]string{
		"file": "user content\n",
	})
	theirsDir := setupMergeDir(t, map[string]string{
		"file": "template content\n",
	})

	merged, hasConflict, err := mergeFileWithEmptyBase(
		filepath.Join(oursDir, "file"),
		filepath.Join(theirsDir, "file"),
	)
	if err != nil {
		t.Fatalf("mergeFileWithEmptyBase failed: %v", err)
	}
	// With empty base and different content, expect conflict
	if !hasConflict {
		t.Error("expected conflict with empty base and different content")
	}
	if !strings.Contains(string(merged), "user content") {
		t.Error("merged missing user content")
	}
	if !strings.Contains(string(merged), "template content") {
		t.Error("merged missing template content")
	}
}

// --- ApplyMerge Tests ---

func TestApplyMerge_CleanFile(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"file.txt": "original\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"file.txt": "original\n",
	})
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "updated\n",
	})

	result := &MergeResult{
		Files: []MergeFileResult{
			{RelPath: "file.txt", Status: MergeClean},
		},
	}

	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}

	content := readFileContent(t, filepath.Join(ours, "file.txt"))
	if content != "updated\n" {
		t.Errorf("content = %q, want %q", content, "updated\n")
	}
}

func TestApplyMerge_ConflictFile(t *testing.T) {
	base := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nline2\nline3\n",
	})
	ours := setupMergeDir(t, map[string]string{
		"file.txt": "line1\nuser\nline3\n",
	})
	theirs := setupMergeDir(t, map[string]string{
		"file.txt": "line1\ntemplate\nline3\n",
	})

	result := &MergeResult{
		Files: []MergeFileResult{
			{RelPath: "file.txt", Status: MergeConflict},
		},
		HasConflict: true,
	}

	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}

	// Both sides are in the file, between markers
	conflictContent := readFileContent(t, filepath.Join(ours, "file.txt"))
	for _, want := range []string{"<<<<<<< project", "user", "=======", "template", ">>>>>>> template"} {
		if !strings.Contains(conflictContent, want) {
			t.Errorf("conflicted file is missing %q: %q", want, conflictContent)
		}
	}
}

func TestApplyMerge_BinaryConflictKeepsProjectFile(t *testing.T) {
	base := setupMergeDir(t, map[string]string{"logo.png": "\x89PNG\x00base"})
	ours := setupMergeDir(t, map[string]string{"logo.png": "\x89PNG\x00ours"})
	theirs := setupMergeDir(t, map[string]string{"logo.png": "\x89PNG\x00theirs"})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}
	if !result.HasConflict || len(result.Files) != 1 || !result.Files[0].Binary {
		t.Fatalf("expected one binary conflict, got %+v", result)
	}

	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	if got := readFileContent(t, filepath.Join(ours, "logo.png")); got != "\x89PNG\x00ours" {
		t.Errorf("project file changed to %q", got)
	}
}

func TestThreeWayMerge_BinaryTemplateOnlyChangeIsTakenWhole(t *testing.T) {
	base := setupMergeDir(t, map[string]string{"logo.png": "\x89PNG\x00base"})
	ours := setupMergeDir(t, map[string]string{"logo.png": "\x89PNG\x00base"})
	theirs := setupMergeDir(t, map[string]string{"logo.png": "\x89PNG\x00theirs"})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}
	if result.HasConflict {
		t.Fatal("expected no conflict")
	}
	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}
	if got := readFileContent(t, filepath.Join(ours, "logo.png")); got != "\x89PNG\x00theirs" {
		t.Errorf("project file = %q, want the template's bytes", got)
	}
}

func TestThreeWayMerge_BothMadeTheSameChange(t *testing.T) {
	base := setupMergeDir(t, map[string]string{"file.txt": "old\n"})
	ours := setupMergeDir(t, map[string]string{"file.txt": "new\n"})
	theirs := setupMergeDir(t, map[string]string{"file.txt": "new\n"})

	result, err := ThreeWayMerge(base, ours, theirs)
	if err != nil {
		t.Fatalf("ThreeWayMerge failed: %v", err)
	}
	if result.HasConflict || len(result.Files) != 0 {
		t.Errorf("expected nothing to do, got %+v", result)
	}
}

func TestMergeFile_FailureIsAnErrorNotAConflict(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "base")
	ours := filepath.Join(dir, "ours")
	theirs := filepath.Join(dir, "theirs")
	// git merge-file refuses binary input and exits with a failure status.
	for path, content := range map[string]string{base: "\x00a", ours: "\x00b", theirs: "\x00c"} {
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	_, hasConflict, err := mergeFile(base, ours, theirs)
	if err == nil {
		t.Fatalf("expected an error, got hasConflict=%v", hasConflict)
	}
}

func TestApplyMerge_NewFileKeepsTemplateMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not meaningful on Windows")
	}
	ours := t.TempDir()
	theirs := setupMergeDir(t, map[string]string{"run.sh": "#!/bin/sh\n"})
	if err := os.Chmod(filepath.Join(theirs, "run.sh"), 0755); err != nil {
		t.Fatal(err)
	}

	result := &MergeResult{Files: []MergeFileResult{{RelPath: "run.sh", Status: MergeNewFile}}}
	if err := ApplyMerge(ours, t.TempDir(), theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}

	info, err := os.Stat(filepath.Join(ours, "run.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0755 {
		t.Errorf("mode = %v, want 0755", info.Mode().Perm())
	}
}

func TestUnresolvedConflicts(t *testing.T) {
	marked := "a\n<<<<<<< project\nmine\n||||||| base\nold\n=======\ntheirs\n>>>>>>> template\nb\n"
	base := setupMergeDir(t, map[string]string{"marked.txt": "x\n", "clean.txt": "x\n", "gone.txt": "x\n"})
	theirs := setupMergeDir(t, map[string]string{"marked.txt": "x\n", "clean.txt": "x\n", "sub/also.txt": "x\n"})
	ours := setupMergeDir(t, map[string]string{
		"marked.txt":   marked,
		"sub/also.txt": marked,
		// Mentions a marker inside a line; not a marker line.
		"clean.txt": "see <<<<<<< project for details\n",
		// Not managed by the template, so not sygkro's to judge.
		"unmanaged.txt": marked,
	})

	got, err := UnresolvedConflicts(base, ours, theirs)
	if err != nil {
		t.Fatalf("UnresolvedConflicts failed: %v", err)
	}
	want := []string{"marked.txt", filepath.Join("sub", "also.txt")}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unresolved = %v, want %v", got, want)
	}
}

func TestApplyMerge_NewFile(t *testing.T) {
	base := setupMergeDir(t, map[string]string{})
	ours := setupMergeDir(t, map[string]string{})
	theirs := setupMergeDir(t, map[string]string{
		"new.txt": "new content\n",
	})

	result := &MergeResult{
		Files: []MergeFileResult{
			{RelPath: "new.txt", Status: MergeNewFile},
		},
	}

	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}

	content := readFileContent(t, filepath.Join(ours, "new.txt"))
	if content != "new content\n" {
		t.Errorf("content = %q, want %q", content, "new content\n")
	}
}

func TestApplyMerge_DeletedFile(t *testing.T) {
	base := setupMergeDir(t, map[string]string{})
	ours := setupMergeDir(t, map[string]string{
		"file.txt": "content\n",
	})
	theirs := setupMergeDir(t, map[string]string{})

	result := &MergeResult{
		Files: []MergeFileResult{
			{RelPath: "file.txt", Status: MergeDeletedFile},
		},
	}

	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}

	// File should NOT be deleted
	if !fileExists(filepath.Join(ours, "file.txt")) {
		t.Error("file should not be deleted")
	}
}

func TestApplyMerge_NewFileInSubdirectory(t *testing.T) {
	base := setupMergeDir(t, map[string]string{})
	ours := setupMergeDir(t, map[string]string{})
	theirs := setupMergeDir(t, map[string]string{
		"deep/nested/dir/file.txt": "content\n",
	})

	result := &MergeResult{
		Files: []MergeFileResult{
			{RelPath: filepath.Join("deep", "nested", "dir", "file.txt"), Status: MergeNewFile},
		},
	}

	if err := ApplyMerge(ours, base, theirs, result); err != nil {
		t.Fatalf("ApplyMerge failed: %v", err)
	}

	content := readFileContent(t, filepath.Join(ours, "deep", "nested", "dir", "file.txt"))
	if content != "content\n" {
		t.Errorf("content = %q, want %q", content, "content\n")
	}
}
