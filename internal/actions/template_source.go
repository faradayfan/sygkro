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
	Config       *config.TemplateConfig
	VersionRange string // Version range the template was chosen with; "" when a git ref was used
	Directory    string // Directory of the template inside its repository, as recorded in a project; "" is the root
	SubDir       string // Directory that holds the files to render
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
//
// With a versionRange the template is taken at its highest version tag that
// satisfies the range, and gitRef must be empty.
func fetchTemplate(templateRef, gitRef, directory, versionRange string) (*templateSource, error) {
	directory, err := git.CleanTemplateDirectory(directory)
	if err != nil {
		return nil, err
	}
	if err := checkRefOrRange(gitRef, versionRange); err != nil {
		return nil, err
	}

	var result *git.TemplateDirResult
	if versionRange == "" {
		result, err = git.GetTemplateDir(templateRef, gitRef)
	} else {
		// Every tag has to be available to choose from.
		result, err = git.GetTemplateDirForSync(templateRef, "")
	}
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

	if versionRange != "" {
		if _, err := git.CheckoutVersionRange(result, directory, versionRange); err != nil {
			return nil, err
		}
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
	return &templateSource{TemplateDirResult: result, Config: tmplConfig, Directory: directory, VersionRange: versionRange, SubDir: subDir}, nil
}

// checkRefOrRange rejects asking for a git ref and a version range at once,
// and a version range that cannot be parsed.
func checkRefOrRange(gitRef, versionRange string) error {
	if versionRange == "" {
		return nil
	}
	if gitRef != "" {
		return fmt.Errorf("use either a git ref or a version range, not both")
	}
	return git.ValidateVersionRange(versionRange)
}

// fetchTrackedTemplate fetches, with full history, the template a project
// tracks: the highest version matching its version range when it has one,
// otherwise the latest commit of its tracking ref. With a version range it
// records the chosen tag as the tracking ref and returns what was resolved.
func fetchTrackedTemplate(source *config.SourceConfig) (*git.TemplateDirResult, *git.ResolvedVersion, error) {
	if source.TemplateVersionRange == "" {
		result, err := git.GetTemplateDirForSync(source.TemplatePath, source.TemplateTrackingRef)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to clone template repository: %w", err)
		}
		return result, nil, nil
	}

	result, err := git.GetTemplateDirForSync(source.TemplatePath, "")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to clone template repository: %w", err)
	}
	resolved, err := git.CheckoutVersionRange(result, source.TemplateDirectory, source.TemplateVersionRange)
	if err != nil {
		result.Cleanup()
		return nil, nil, err
	}
	source.TemplateTrackingRef = resolved.Tag
	return result, resolved, nil
}

// trackRefOrRange applies a --git-ref or --version-range override to what a
// project tracks. A git ref stops the project following a version range.
func trackRefOrRange(source *config.SourceConfig, gitRef, versionRange string) error {
	if err := checkRefOrRange(gitRef, versionRange); err != nil {
		return err
	}
	if gitRef != "" {
		source.TemplateTrackingRef = gitRef
		source.TemplateVersionRange = ""
	}
	if versionRange != "" {
		source.TemplateVersionRange = versionRange
	}
	return nil
}
