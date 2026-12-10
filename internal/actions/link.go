package actions

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/faradayfan/sygkro/internal/config"
)

// LinkOptions configures Link.
type LinkOptions struct {
	TemplateRef string    // Path or git reference of the template
	GitRef      string    // Branch, tag or commit SHA of the template to use
	TargetDir   string    // Existing project directory to link
	Quiet       bool      // Accept every input's default without prompting
	In          io.Reader // Source of prompted answers; defaults to os.Stdin
	Out         io.Writer // Destination for messages; defaults to os.Stdout
}

// Link records a template source in an existing project so that it can be
// synced with that template later. It does not change any project file other
// than the sync config.
func Link(opts LinkOptions) error {
	out := outOrStdout(opts.Out)

	if _, err := os.Stat(opts.TargetDir); os.IsNotExist(err) {
		return fmt.Errorf("target directory %s does not exist", opts.TargetDir)
	}

	tmpl, err := fetchTemplate(opts.TemplateRef, opts.GitRef)
	if err != nil {
		return err
	}
	defer tmpl.Cleanup()

	inputs, err := collectInputs(tmpl.Config.Templating.Inputs, opts.Quiet, inOrStdin(opts.In), out)
	if err != nil {
		return err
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
	if err := syncConfig.Write(filepath.Join(opts.TargetDir, config.SyncConfigFileName)); err != nil {
		return fmt.Errorf("failed to write sync config file: %w", err)
	}

	fmt.Fprintf(out, "Project linked to template %s successfully!\nRun 'sygkro project sync' to synchronize the project with the template.", opts.TemplateRef)
	return nil
}
