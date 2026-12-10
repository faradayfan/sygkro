package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/internal/testutil"
)

// runBinary runs the compiled sygkro binary in dir and returns its combined
// output and error.
func runBinary(t *testing.T, bin, dir string, args ...string) (string, error) {
	t.Helper()
	c := exec.Command(bin, args...)
	c.Dir = dir
	var out bytes.Buffer
	c.Stdout = &out
	c.Stderr = &out
	err := c.Run()
	return out.String(), err
}

// TestBinary_CreateAndSync builds the real binary and drives it through
// create and sync. The scenario tests in cmd run the same commands in-process;
// this is the one check that the compiled program is wired up and reports
// failure through its exit code.
func TestBinary_CreateAndSync(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the sygkro binary")
	}

	bin := filepath.Join(t.TempDir(), "sygkro")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, out)
	}

	out, err := runBinary(t, bin, t.TempDir(), "version")
	if err != nil || !strings.Contains(out, "Sygkro version: ") {
		t.Fatalf("version: err=%v output=%q", err, out)
	}

	if _, err := runBinary(t, bin, t.TempDir(), "no-such-command"); err == nil {
		t.Errorf("expected a non-zero exit for an unknown command")
	}

	tpl := testutil.NewTemplate(t, testutil.Files{"app.txt": "name={{ .name }}\nport=8080\n"})
	target := t.TempDir()
	if out, err := runBinary(t, bin, target, "project", "create", "--quiet", "--template", tpl.Dir, "--target", target); err != nil {
		t.Fatalf("project create failed: %v\n%s", err, out)
	}
	projectDir := filepath.Join(target, "my-app")

	tpl.Commit("v2", testutil.Files{"app.txt": "name={{ .name }}\nport=9090\n"})
	out, err = runBinary(t, bin, projectDir, "project", "sync")
	if err != nil {
		t.Fatalf("project sync failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "updated: app.txt") {
		t.Errorf("sync output does not report the update:\n%s", out)
	}

	got, err := os.ReadFile(filepath.Join(projectDir, "app.txt"))
	if err != nil {
		t.Fatalf("failed to read the synced file: %v", err)
	}
	if want := "name=My App\nport=9090\n"; string(got) != want {
		t.Errorf("app.txt after sync = %q, want %q", got, want)
	}
}
