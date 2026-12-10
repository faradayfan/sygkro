package actions

import (
	"fmt"
	"io"

	"github.com/faradayfan/sygkro/internal/config"
	"github.com/faradayfan/sygkro/internal/git"
)

// DiffOptions configures Diff.
type DiffOptions struct {
	ConfigPath   string    // Path to the project's sync config file
	GitRef       string    // Template ref to compare against; overrides the tracked ref
	VersionRange string    // Version range to compare against; overrides the tracked range
	Out          io.Writer // Destination for the diff; defaults to os.Stdout
}

// Diff prints what the template changed between the version the project was
// last synced with and the latest version of the tracked ref.
func Diff(opts DiffOptions) error {
	out := outOrStdout(opts.Out)

	syncConfig, err := config.ReadSyncConfig(opts.ConfigPath)
	if err != nil {
		return err
	}

	if err := trackRefOrRange(&syncConfig.Source, opts.GitRef, opts.VersionRange); err != nil {
		return err
	}

	templateDir, _, err := fetchTrackedTemplate(&syncConfig.Source)
	if err != nil {
		return err
	}
	defer templateDir.Cleanup()

	diff, err := git.ComputeTemplateDiff(templateDir.Path, syncConfig.Source.TemplateVersion, syncConfig)
	if err != nil {
		return fmt.Errorf("failed to compute diff: %w", err)
	}
	if diff == "" {
		fmt.Fprintln(out, "No differences found.")
		return nil
	}
	fmt.Fprintln(out, diff)

	return nil
}
