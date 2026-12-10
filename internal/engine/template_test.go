package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/faradayfan/sygkro/internal/config"
)

func TestRenderString_Basic(t *testing.T) {
	tmpl := "Hello, {{.name}}!"
	data := map[string]string{"name": "World"}
	out, err := RenderString(tmpl, data)
	if err != nil {
		t.Fatalf("RenderString failed: %v", err)
	}
	want := "Hello, World!"
	if out != want {
		t.Errorf("got %q, want %q", out, want)
	}
}

func TestRenderString_Error(t *testing.T) {
	tmpl := "Hello, {{.name" // malformed
	data := map[string]string{"name": "World"}
	_, err := RenderString(tmpl, data)
	if err == nil {
		t.Errorf("expected error for malformed template")
	}
}

func TestProcessTemplateDir_BasicFlow(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	// Create a template file
	fileName := "greet_{{.who}}.txt"
	filePath := filepath.Join(src, fileName)
	content := "Hello, {{.who}}!"
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write template file: %v", err)
	}
	inputs := map[string]string{"who": "Alice"}
	opts := &config.TemplateOptions{}
	err := ProcessTemplateDir(src, dst, inputs, opts)
	if err != nil {
		t.Fatalf("ProcessTemplateDir failed: %v", err)
	}
	// Check output file
	wantFile := filepath.Join(dst, "greet_Alice.txt")
	data, err := os.ReadFile(wantFile)
	if err != nil {
		t.Fatalf("output file not found: %v", err)
	}
	wantContent := "Hello, Alice!"
	if string(data) != wantContent {
		t.Errorf("output content mismatch: got %q, want %q", string(data), wantContent)
	}
}

func TestProcessTemplateDir_SkipRender(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	// Create a file to skip rendering
	fileName := "static.txt"
	filePath := filepath.Join(src, fileName)
	content := "{{.should_not_render}}"
	if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write static file: %v", err)
	}
	inputs := map[string]string{"should_not_render": "RENDERED"}
	opts := &config.TemplateOptions{SkipRender: []string{"static.txt"}}
	err := ProcessTemplateDir(src, dst, inputs, opts)
	if err != nil {
		t.Fatalf("ProcessTemplateDir failed: %v", err)
	}
	// Check output file
	wantFile := filepath.Join(dst, "static.txt")
	data, err := os.ReadFile(wantFile)
	if err != nil {
		t.Fatalf("output file not found: %v", err)
	}
	// Should be unchanged
	if string(data) != content {
		t.Errorf("skip render failed: got %q, want %q", string(data), content)
	}
}

func TestRenderString_MissingInputIsAnError(t *testing.T) {
	_, err := RenderString("owner={{ .owner }}", map[string]string{"name": "x"})
	if err == nil {
		t.Fatal("expected an error for an input with no value")
	}
	if !strings.Contains(err.Error(), "owner") {
		t.Errorf("error does not name the input: %v", err)
	}
}

func TestMatchPath(t *testing.T) {
	cases := []struct {
		pattern string
		path    string
		want    bool
	}{
		{"ci.yml", "ci.yml", true},
		{"ci.yml", "sub/ci.yml", false},
		{"*.yml", "ci.yml", true},
		{"*.yml", "sub/ci.yml", false},
		{"sub/*.yml", "sub/ci.yml", true},
		{"sub/*.yml", "sub/deep/ci.yml", false},
		{"**/*.yml", "ci.yml", true},
		{"**/*.yml", "sub/ci.yml", true},
		{"**/*.yml", "a/b/c/ci.yml", true},
		{"**/*.yml", "a/b/c/ci.txt", false},
		{".github/**", ".github/workflows/ci.yml", true},
		{".github/**", ".github", true},
		{".github/**", "docs/.github/x", false},
		{"**/workflows/**", ".github/workflows/ci.yml", true},
		{"a/**/z", "a/z", true},
		{"a/**/z", "a/b/c/z", true},
		{"a/**/z", "a/b/c", false},
		{"**", "anything/at/all", true},
		{"[", "[", false},
	}
	for _, tc := range cases {
		if got := matchPath(tc.pattern, tc.path); got != tc.want {
			t.Errorf("matchPath(%q, %q) = %v, want %v", tc.pattern, tc.path, got, tc.want)
		}
	}
}
