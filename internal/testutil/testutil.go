// Package testutil provides helpers for writing scenario tests: tests that
// build a real template repository, create a real project from it and run the
// real sygkro commands against both.
//
// A typical scenario:
//
//	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "a\nb\nc\n"})
//	p := testutil.Create(t, tpl)
//	p.Write("app.txt", "a-mine\nb\nc\n")
//	tpl.Commit("v2", testutil.Files{"app.txt": "a\nb\nc-theirs\n"})
//	p.Sync().RequireOK()
//	p.AssertFile("app.txt", "a-mine\nb\nc-theirs\n")
//
// Everything lives in per-test temporary directories and no test needs the
// network. Commands run in-process and change the working directory, so
// scenario tests must not call t.Parallel.
package testutil

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/cmd"
)

// Files maps a file path to its content. Paths use forward slashes and are
// relative to the template's files directory or to the project root.
type Files map[string]string

// IsolateGit makes git ignore the developer's global and system configuration
// for the rest of the test, and gives it a fixed identity. Without this a
// setting such as commit signing or a global hook can change or break a test.
func IsolateGit(t testing.TB) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	t.Setenv("GIT_AUTHOR_NAME", "sygkro-test")
	t.Setenv("GIT_AUTHOR_EMAIL", "sygkro-test@example.invalid")
	t.Setenv("GIT_COMMITTER_NAME", "sygkro-test")
	t.Setenv("GIT_COMMITTER_EMAIL", "sygkro-test@example.invalid")
}

// Git runs a git command in dir and returns its trimmed standard output. The
// test fails if the command fails.
func Git(t testing.TB, dir string, args ...string) string {
	t.Helper()
	IsolateGit(t)
	c := exec.Command("git", args...)
	c.Dir = dir
	var stdout, stderr bytes.Buffer
	c.Stdout = &stdout
	c.Stderr = &stderr
	if err := c.Run(); err != nil {
		t.Fatalf("git %s in %s failed: %v\n%s", strings.Join(args, " "), dir, err, stderr.String())
	}
	return strings.TrimSpace(stdout.String())
}

// Result is the outcome of running a sygkro command.
type Result struct {
	t      testing.TB
	Args   []string
	Stdout string
	Stderr string
	Err    error
}

// Run executes the sygkro command tree in-process with dir as the working
// directory and stdin as its standard input.
func Run(t testing.TB, dir string, stdin string, args ...string) Result {
	t.Helper()
	IsolateGit(t)
	t.Chdir(dir)

	var stdout, stderr bytes.Buffer
	root := cmd.NewRootCmd()
	root.SetArgs(args)
	root.SetIn(strings.NewReader(stdin))
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	err := root.Execute()

	return Result{t: t, Args: args, Stdout: stdout.String(), Stderr: stderr.String(), Err: err}
}

// RequireOK fails the test immediately if the command returned an error.
func (r Result) RequireOK() Result {
	r.t.Helper()
	if r.Err != nil {
		r.t.Fatalf("sygkro %s failed: %v\nstdout:\n%s\nstderr:\n%s", strings.Join(r.Args, " "), r.Err, r.Stdout, r.Stderr)
	}
	return r
}

// RequireError fails the test immediately if the command succeeded.
func (r Result) RequireError() Result {
	r.t.Helper()
	if r.Err == nil {
		r.t.Fatalf("sygkro %s succeeded, want an error\nstdout:\n%s", strings.Join(r.Args, " "), r.Stdout)
	}
	return r
}

// AssertStdoutContains reports a test failure if standard output does not
// contain want.
func (r Result) AssertStdoutContains(want string) Result {
	r.t.Helper()
	if !strings.Contains(r.Stdout, want) {
		r.t.Errorf("sygkro %s: stdout does not contain %q\nstdout:\n%s", strings.Join(r.Args, " "), want, r.Stdout)
	}
	return r
}

// AssertStdoutNotContains reports a test failure if standard output contains
// unwanted.
func (r Result) AssertStdoutNotContains(unwanted string) Result {
	r.t.Helper()
	if strings.Contains(r.Stdout, unwanted) {
		r.t.Errorf("sygkro %s: stdout contains %q\nstdout:\n%s", strings.Join(r.Args, " "), unwanted, r.Stdout)
	}
	return r
}

// writeFile writes data to root/relPath, creating parent directories.
func writeFile(t testing.TB, root, relPath string, data []byte, mode os.FileMode) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("failed to create directory for %s: %v", relPath, err)
	}
	if err := os.WriteFile(path, data, mode); err != nil {
		t.Fatalf("failed to write %s: %v", relPath, err)
	}
	// WriteFile only applies mode when it creates the file.
	if err := os.Chmod(path, mode); err != nil {
		t.Fatalf("failed to set mode of %s: %v", relPath, err)
	}
}
