// Package actions implements the behaviour behind each sygkro command,
// independent of the command-line layer.
package actions

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/faradayfan/sygkro/internal/config"
	"github.com/faradayfan/sygkro/internal/engine"
)

// CreateOptions configures Create.
type CreateOptions struct {
	TemplateRef string    // Path or git reference of the template
	GitRef      string    // Branch, tag or commit SHA of the template to use
	TargetDir   string    // Directory the new project directory is created in
	Quiet       bool      // Accept every input's default without prompting
	In          io.Reader // Source of prompted answers; defaults to os.Stdin
	Out         io.Writer // Destination for messages; defaults to os.Stdout
}

// Create generates a new project from a template into a new directory under
// TargetDir and records the template source in the project's sync config.
func Create(opts CreateOptions) error {
	out := outOrStdout(opts.Out)

	tmpl, err := fetchTemplate(opts.TemplateRef, opts.GitRef)
	if err != nil {
		return err
	}
	defer tmpl.Cleanup()

	inputs, err := collectInputs(tmpl.Config.Templating.Inputs, opts.Quiet, inOrStdin(opts.In), out)
	if err != nil {
		return err
	}

	renderedProjectDir, err := engine.RenderString(templateSubDir, inputs)
	if err != nil {
		return fmt.Errorf("failed to render project directory name: %w", err)
	}

	destination := filepath.Join(opts.TargetDir, renderedProjectDir)
	if _, err := os.Stat(destination); err == nil {
		return fmt.Errorf("destination directory %s already exists", destination)
	}
	if err := os.MkdirAll(destination, 0755); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	if err := engine.ProcessTemplateDir(tmpl.SubDir, destination, inputs, tmpl.Config.Options); err != nil {
		return fmt.Errorf("failed to process template subdirectory: %w", err)
	}

	syncConfig := config.SyncConfig{
		Source: config.SourceConfig{
			TemplatePath:        opts.TemplateRef,
			TemplateName:        tmpl.Config.Name,
			TemplateVersion:     tmpl.CommitSHA,
			TemplateTrackingRef: trackingRefFromHead(tmpl.HeadRef),
		},
		Inputs: inputs,
	}
	if err := syncConfig.Write(filepath.Join(destination, config.SyncConfigFileName)); err != nil {
		return fmt.Errorf("failed to write sync config file: %w", err)
	}

	fmt.Fprintf(out, "Project created successfully in %s\n", destination)
	return nil
}
