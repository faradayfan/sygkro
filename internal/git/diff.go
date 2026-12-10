package git

import (
	"fmt"
	"os"

	"github.com/faradayfan/sygkro/internal/config"
)

// ComputeTemplateDiff renders the template at both the old and new versions
// and returns a unified diff showing only what changed in the template.
// This is useful for previewing what a sync will bring in.
//
// repoDir should be a cloned repo with full history (use GetTemplateDirForSync).
// oldVersion is the commit SHA of the previously synced template version.
// The template is read from the directory of the repository that syncConfig
// names, or from its root.
func ComputeTemplateDiff(repoDir string, oldVersion string, syncConfig *config.SyncConfig) (string, error) {
	directory := syncConfig.Source.TemplateDirectory
	templateDir, err := TemplateRoot(repoDir, directory)
	if err != nil {
		return "", err
	}

	// Render NEW template (current HEAD)
	newTmpDir, err := os.MkdirTemp("", "sygkro-diff-new-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(newTmpDir)

	if err := RenderTemplateAtPath(templateDir, newTmpDir, syncConfig.Inputs); err != nil {
		return "", fmt.Errorf("failed to render new template: %w", err)
	}

	// Render OLD template
	oldTmpDir, err := os.MkdirTemp("", "sygkro-diff-old-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(oldTmpDir)

	if oldVersion != "" {
		if err := GitCheckout(repoDir, oldVersion); err != nil {
			return "", fmt.Errorf("failed to checkout old version %s: %w", oldVersion, err)
		}
		oldTemplateDir, err := TemplateRoot(repoDir, directory)
		if err != nil {
			return "", fmt.Errorf("at the synced version %s: %w", oldVersion, err)
		}
		if err := RenderTemplateAtPath(oldTemplateDir, oldTmpDir, syncConfig.Inputs); err != nil {
			return "", fmt.Errorf("failed to render old template: %w", err)
		}
	}
	// If oldVersion is empty (first sync), oldTmpDir stays empty — everything shows as added

	diff, err := gitDiff(oldTmpDir, newTmpDir)
	if err != nil {
		return "", fmt.Errorf("failed to compute diff: %w", err)
	}

	return diff, nil
}
