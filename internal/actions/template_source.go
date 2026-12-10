package actions

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/faradayfan/sygkro/internal/config"
	"github.com/faradayfan/sygkro/internal/git"
)

// templateSubDir is the directory inside a template that holds the files to
// render. Its name is itself a template expression.
const templateSubDir = "{{ .slug }}"

// templateSource is a template fetched to a local directory, with its parsed
// configuration.
type templateSource struct {
	*git.TemplateDirResult
	Config    *config.TemplateConfig
	Directory string // Directory of the template inside its repository, as recorded in a project; "" is the root
	SubDir    string // Directory that holds the files to render
}

// absoluteTemplateRef returns templateRef as it should be recorded in a
// project. A local path is made absolute so the project can find its template
// from any working directory; other references are returned unchanged.
func absoluteTemplateRef(templateRef string) (string, error) {
	if git.GetTemplateReferenceType(templateRef) != git.TemplateReferenceTypeLocalPath {
		return templateRef, nil
	}
	absPath, err := filepath.Abs(templateRef)
	if err != nil {
		return "", fmt.Errorf("failed to resolve template path %s: %w", templateRef, err)
	}
	return absPath, nil
}

// fetchTemplate resolves templateRef at gitRef, finds the template in
// directory of that repository (or at its root when directory is empty),
// checks that it has the expected layout and reads its configuration. The
// caller must call Cleanup.
func fetchTemplate(templateRef, gitRef, directory string) (*templateSource, error) {
	directory, err := git.CleanTemplateDirectory(directory)
	if err != nil {
		return nil, err
	}

	result, err := git.GetTemplateDir(templateRef, gitRef)
	if err != nil {
		return nil, err
	}

	ok := false
	defer func() {
		if !ok {
			result.Cleanup()
		}
	}()

	if _, err := os.Stat(result.Path); err != nil {
		return nil, fmt.Errorf("template directory %s does not exist: %w", result.Path, err)
	}

	root, err := git.TemplateRoot(result.Path, directory)
	if err != nil {
		return nil, err
	}

	subDir := filepath.Join(root, templateSubDir)
	if stat, err := os.Stat(subDir); err != nil || !stat.IsDir() {
		return nil, fmt.Errorf("template directory %s must contain a subdirectory named '%s'", root, templateSubDir)
	}

	tmplConfig, err := config.ReadTemplateConfig(filepath.Join(root, config.TemplateConfigFileName))
	if err != nil {
		return nil, fmt.Errorf("failed to read template config file: %w", err)
	}

	ok = true
	return &templateSource{TemplateDirResult: result, Config: tmplConfig, Directory: directory, SubDir: subDir}, nil
}
