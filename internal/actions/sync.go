package actions

import (
	"fmt"
	"io"
	"os"

	"github.com/faradayfan/sygkro/internal/config"
	"github.com/faradayfan/sygkro/internal/git"
)

// SyncOptions configures Sync.
type SyncOptions struct {
	ConfigPath string    // Path to the project's sync config file
	GitRef     string    // Template ref to sync to; overrides the tracked ref
	Out        io.Writer // Destination for messages; defaults to os.Stdout
}

// Sync brings template changes into the project in the current directory with
// a 3-way merge per file: base is the template as last synced, ours is the
// project, theirs is the template at the latest version of the tracked ref.
func Sync(opts SyncOptions) error {
	out := outOrStdout(opts.Out)

	syncConfig, err := config.ReadSyncConfig(opts.ConfigPath)
	if err != nil {
		return err
	}

	if opts.GitRef != "" {
		syncConfig.Source.TemplateTrackingRef = opts.GitRef
	}

	oldVersion := syncConfig.Source.TemplateVersion

	// Clone with full history so we can access both old and new commits
	templateDir, err := git.GetTemplateDirForSync(syncConfig.Source.TemplatePath, syncConfig.Source.TemplateTrackingRef)
	if err != nil {
		return fmt.Errorf("failed to clone template repository: %w", err)
	}
	defer templateDir.Cleanup()

	// Render the NEW template (at HEAD)
	theirsTmpDir, err := os.MkdirTemp("", "sygkro-theirs-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(theirsTmpDir)

	if err := git.RenderTemplateAtPath(templateDir.Path, theirsTmpDir, syncConfig.Inputs); err != nil {
		return fmt.Errorf("failed to render new template: %w", err)
	}

	// Render the OLD template (at previously synced version)
	baseTmpDir, err := os.MkdirTemp("", "sygkro-base-*")
	if err != nil {
		return fmt.Errorf("failed to create temp dir: %w", err)
	}
	defer os.RemoveAll(baseTmpDir)

	if oldVersion != "" {
		if err := git.GitCheckout(templateDir.Path, oldVersion); err != nil {
			return fmt.Errorf("failed to checkout old template version %s: %w", oldVersion, err)
		}
		if err := git.RenderTemplateAtPath(templateDir.Path, baseTmpDir, syncConfig.Inputs); err != nil {
			return fmt.Errorf("failed to render old template: %w", err)
		}
	}

	// 3-way merge: base (old template) vs ours (project) vs theirs (new template)
	mergeResult, err := git.ThreeWayMerge(baseTmpDir, ".", theirsTmpDir)
	if err != nil {
		return fmt.Errorf("failed to merge: %w", err)
	}

	if len(mergeResult.Files) == 0 {
		fmt.Fprintln(out, "No differences found.")
		return nil
	}

	if err := git.ApplyMerge(".", baseTmpDir, theirsTmpDir, mergeResult); err != nil {
		return fmt.Errorf("failed to apply merge: %w", err)
	}

	for _, f := range mergeResult.Files {
		switch f.Status {
		case git.MergeClean:
			fmt.Fprintf(out, "  updated: %s\n", f.RelPath)
		case git.MergeConflict:
			fmt.Fprintf(out, "  conflict: %s (see %s)\n", f.RelPath, f.ConflictPath)
		case git.MergeNewFile:
			fmt.Fprintf(out, "  added: %s\n", f.RelPath)
		case git.MergeDeletedFile:
			fmt.Fprintf(out, "  deleted in template (kept): %s\n", f.RelPath)
		}
	}

	syncConfig.Source.TemplateVersion = templateDir.CommitSHA
	if err := syncConfig.Write(opts.ConfigPath); err != nil {
		return fmt.Errorf("failed to write sync config: %w", err)
	}

	if mergeResult.HasConflict {
		fmt.Fprintln(out, "Sync completed with conflicts. Review .sygkro-conflict files.")
	} else {
		fmt.Fprintln(out, "Sync completed successfully.")
	}

	return nil
}
