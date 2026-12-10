package git

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetTemplateReferenceType(t *testing.T) {
	tempDir := t.TempDir()
	cases := []struct {
		ref      string
		wantType TemplateReferenceType
	}{
		{"git@github.com:owner/repo.git", TemplateReferenceTypeSSH},
		{"https://github.com/owner/repo.git", TemplateReferenceTypeHTTPS},
		{"gh:owner/repo", TemplateReferenceTypeSimpleGH},
		{tempDir, TemplateReferenceTypeLocalPath},
		{"not_a_repo", TemplateReferenceTypeUnknown},
	}
	for _, tc := range cases {
		got := GetTemplateReferenceType(tc.ref)
		if got != tc.wantType {
			t.Errorf("ref %q: got %v, want %v", tc.ref, got, tc.wantType)
		}
	}
}

// newLocalRepo creates a git repository with two commits on main, a tag on the
// first commit and a branch "next" with a third commit.
func newLocalRepo(t *testing.T) (dir, first, second, onBranch string) {
	t.Helper()
	dir = t.TempDir()
	initGitRepo(t, dir)

	writeFile(t, filepath.Join(dir, "file.txt"), "one\n")
	first = commitAll(t, dir, "first")
	run(t, dir, "git", "tag", "v1.0.0")

	writeFile(t, filepath.Join(dir, "file.txt"), "two\n")
	second = commitAll(t, dir, "second")

	run(t, dir, "git", "checkout", "-b", "next")
	writeFile(t, filepath.Join(dir, "file.txt"), "next\n")
	onBranch = commitAll(t, dir, "on branch")
	run(t, dir, "git", "checkout", "main")

	return dir, first, second, onBranch
}

func TestGetTemplateDir_LocalDirectoryThatIsNotARepoIsUsedInPlace(t *testing.T) {
	tempDir := t.TempDir()
	res, err := GetTemplateDir(tempDir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.Path != tempDir {
		t.Errorf("expected Path to be %q, got %q", tempDir, res.Path)
	}
	if res.CommitSHA != "" || res.HeadRef != "" {
		t.Errorf("expected no commit or ref, got %q and %q", res.CommitSHA, res.HeadRef)
	}
	if res.Cleanup == nil {
		t.Fatalf("Cleanup should not be nil")
	}
	res.Cleanup()
	if _, err := os.Stat(tempDir); err != nil {
		t.Errorf("Cleanup must not remove a directory used in place: %v", err)
	}
}

func TestGetTemplateDir_LocalRepoWithoutCommitsIsUsedInPlace(t *testing.T) {
	dir := t.TempDir()
	initGitRepo(t, dir)

	res, err := GetTemplateDir(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer res.Cleanup()
	if res.Path != dir {
		t.Errorf("expected Path to be %q, got %q", dir, res.Path)
	}
}

func TestGetTemplateDir_LocalRepoIsCloned(t *testing.T) {
	dir, _, second, _ := newLocalRepo(t)

	for name, get := range map[string]func(string, string) (*TemplateDirResult, error){
		"GetTemplateDir":        GetTemplateDir,
		"GetTemplateDirForSync": GetTemplateDirForSync,
	} {
		t.Run(name, func(t *testing.T) {
			res, err := get(dir, "")
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Path == dir {
				t.Errorf("expected a clone, got the source directory itself")
			}
			if res.CommitSHA != second {
				t.Errorf("CommitSHA = %q, want %q", res.CommitSHA, second)
			}
			if res.HeadRef != "refs/heads/main" {
				t.Errorf("HeadRef = %q, want %q", res.HeadRef, "refs/heads/main")
			}
			assertFileContent(t, filepath.Join(res.Path, "file.txt"), "two\n")

			res.Cleanup()
			if _, err := os.Stat(res.Path); !os.IsNotExist(err) {
				t.Errorf("expected the clone to be removed by Cleanup")
			}
			if _, err := os.Stat(dir); err != nil {
				t.Errorf("Cleanup must not remove the source repository: %v", err)
			}
		})
	}
}

func TestGetTemplateDir_LocalRepoIgnoresUncommittedChanges(t *testing.T) {
	dir, _, _, _ := newLocalRepo(t)
	writeFile(t, filepath.Join(dir, "file.txt"), "uncommitted\n")

	res, err := GetTemplateDir(dir, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer res.Cleanup()

	assertFileContent(t, filepath.Join(res.Path, "file.txt"), "two\n")
}

func TestGetTemplateDir_Refs(t *testing.T) {
	dir, first, second, onBranch := newLocalRepo(t)

	cases := []struct {
		name        string
		ref         string
		wantSHA     string
		wantHeadRef string
		wantContent string
	}{
		{"default branch", "", second, "refs/heads/main", "two\n"},
		{"branch", "next", onBranch, "refs/heads/next", "next\n"},
		{"tag", "v1.0.0", first, "refs/tags/v1.0.0", "one\n"},
		{"commit", first, first, "HEAD", "one\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := GetTemplateDir(dir, tc.ref)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			defer res.Cleanup()

			if res.CommitSHA != tc.wantSHA {
				t.Errorf("CommitSHA = %q, want %q", res.CommitSHA, tc.wantSHA)
			}
			if res.HeadRef != tc.wantHeadRef {
				t.Errorf("HeadRef = %q, want %q", res.HeadRef, tc.wantHeadRef)
			}
			assertFileContent(t, filepath.Join(res.Path, "file.txt"), tc.wantContent)
		})
	}
}

func TestGetTemplateDir_UnknownRefFails(t *testing.T) {
	dir, _, _, _ := newLocalRepo(t)

	if _, err := GetTemplateDir(dir, "no-such-ref"); err == nil {
		t.Errorf("expected an error for a ref that does not exist")
	}
}

func TestGetTemplateDir_UnsupportedReferenceFails(t *testing.T) {
	if _, err := GetTemplateDir("not_a_repo", ""); err == nil {
		t.Errorf("expected an error for an unsupported template reference")
	}
}

func TestGetTemplateDirForSync_HasFullHistory(t *testing.T) {
	dir, first, _, _ := newLocalRepo(t)

	res, err := GetTemplateDirForSync(dir, "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	defer res.Cleanup()

	// The older commit must be reachable so sync can render the base version.
	if err := GitCheckout(res.Path, first); err != nil {
		t.Fatalf("expected the first commit to be available in the clone: %v", err)
	}
	assertFileContent(t, filepath.Join(res.Path, "file.txt"), "one\n")
}
