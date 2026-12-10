package engine

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/faradayfan/sygkro/internal/config"
)

func RenderString(tmplStr string, data map[string]string) (string, error) {
	// An input the template uses but that has no value is an error, so a
	// typo or a missing input cannot silently render as "<no value>".
	tmpl, err := template.New("render").Option("missingkey=error").Parse(tmplStr)
	if err != nil {
		return "", fmt.Errorf("parsing template: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("executing template: %w", err)
	}
	return buf.String(), nil
}

func ProcessTemplateDir(sourceDir, targetDir string, inputs map[string]string, opts *config.TemplateOptions) error {
	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}

		renderedRelPath, err := RenderString(relPath, inputs)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(targetDir, renderedRelPath)

		if info.IsDir() {
			return os.MkdirAll(targetPath, info.Mode())
		}

		if opts != nil {
			for _, pattern := range opts.SkipRender {
				if matchPath(pattern, relPath) {
					// Copy the file without rendering.
					content, err := os.ReadFile(path)
					if err != nil {
						return err
					}
					return os.WriteFile(targetPath, content, info.Mode())
				}
			}
		}

		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}

		processed, rawMap, err := PreprocessRawBlocks(string(content))

		if err != nil {
			return err
		}

		rendered, err := RenderString(processed, inputs)
		if err != nil {
			return err
		}

		finalOutput := PostprocessRawBlocks(rendered, rawMap)

		return os.WriteFile(targetPath, []byte(finalOutput), info.Mode())
	})
}

// matchPath reports whether relPath matches pattern. Both use "/" between
// path segments once normalised. Within a segment the pattern follows
// path.Match ("*", "?", character classes). A segment that is exactly "**"
// matches any number of segments, including none, so "**/*.yml" matches
// "ci.yml" as well as ".github/workflows/ci.yml".
func matchPath(pattern, relPath string) bool {
	return matchSegments(
		strings.Split(filepath.ToSlash(pattern), "/"),
		strings.Split(filepath.ToSlash(relPath), "/"),
	)
}

func matchSegments(pattern, segments []string) bool {
	if len(pattern) == 0 {
		return len(segments) == 0
	}

	if pattern[0] == "**" {
		for skip := 0; skip <= len(segments); skip++ {
			if matchSegments(pattern[1:], segments[skip:]) {
				return true
			}
		}
		return false
	}

	if len(segments) == 0 {
		return false
	}
	if matched, err := path.Match(pattern[0], segments[0]); err != nil || !matched {
		return false
	}
	return matchSegments(pattern[1:], segments[1:])
}
