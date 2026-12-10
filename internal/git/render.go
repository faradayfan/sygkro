package git

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/faradayfan/sygkro/internal/config"
	"github.com/faradayfan/sygkro/internal/engine"
)

// CleanTemplateDirectory returns directory, the location of a template inside
// its repository, in the form it is recorded in: cleaned, with "/"
// separators, and empty for the root of the repository. It is an error for
// directory to be absolute or to lead outside the repository.
func CleanTemplateDirectory(directory string) (string, error) {
	if directory == "" {
		return "", nil
	}
	// Reject a rooted path in either separator style, whatever the platform.
	if filepath.IsAbs(directory) || strings.HasPrefix(directory, "/") || strings.HasPrefix(directory, `\`) {
		return "", fmt.Errorf("template directory %q must be a path inside the template repository, not an absolute path", directory)
	}
	clean := filepath.ToSlash(filepath.Clean(filepath.FromSlash(directory)))
	if clean == ".." || strings.HasPrefix(clean, "../") {
		return "", fmt.Errorf("template directory %q is outside the template repository", directory)
	}
	if clean == "." {
		return "", nil
	}
	return clean, nil
}

// TemplateRoot returns the directory that holds a template's configuration
// file: repoDir itself, or directory inside it when the repository holds the
// template in a directory.
func TemplateRoot(repoDir, directory string) (string, error) {
	clean, err := CleanTemplateDirectory(directory)
	if err != nil {
		return "", err
	}
	if clean == "" {
		return repoDir, nil
	}
	root := filepath.Join(repoDir, filepath.FromSlash(clean))
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return "", fmt.Errorf("the template has no directory %q", clean)
	}
	return root, nil
}

// RenderTemplateAtPath renders a template directory into a target directory
// using the given inputs. It reads the template config from templateDir,
// finds the "{{ .slug }}" subdirectory, and processes it into targetDir.
func RenderTemplateAtPath(templateDir string, targetDir string, inputs map[string]string) error {
	templateConfig, err := config.ReadTemplateConfig(filepath.Join(templateDir, config.TemplateConfigFileName))
	if err != nil {
		return fmt.Errorf("failed to read template config: %w", err)
	}

	slugDir := filepath.Join(templateDir, "{{ .slug }}")

	if err := engine.ProcessTemplateDir(slugDir, targetDir, inputs, templateConfig.Options); err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	return nil
}
