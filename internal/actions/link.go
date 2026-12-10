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
	TemplateRef  string    // Path or git reference of the template
	GitRef       string    // Branch, tag or commit SHA of the template to use
	Directory    string    // Directory of the template inside its repository; empty for the root
	VersionRange string    // Version range to follow instead of GitRef, for example "^1.2"
	TargetDir    string    // Existing project directory to link
	Inputs       []string  // Input values as "name=value"; these are not prompted for
	Quiet        bool      // Accept the default of every other input without prompting
	In           io.Reader // Source of prompted answers; defaults to os.Stdin
	Out          io.Writer // Destination for messages; defaults to os.Stdout
}

// Link records a template source in an existing project so that it can be
// synced with that template later. It does not change any project file other
// than the sync config.
func Link(opts LinkOptions) error {
	out := outOrStdout(opts.Out)

	if _, err := os.Stat(opts.TargetDir); os.IsNotExist(err) {
		return fmt.Errorf("target directory %s does not exist", opts.TargetDir)
	}

	provided, err := parseInputFlags(opts.Inputs)
	if err != nil {
		return err
	}

	templateRef, err := absoluteTemplateRef(opts.TemplateRef)
	if err != nil {
		return err
	}

	tmpl, err := fetchTemplate(templateRef, opts.GitRef, opts.Directory, opts.VersionRange)
	if err != nil {
		return err
	}
	defer tmpl.Cleanup()

	inputs, err := collectInputs(tmpl.Config.Templating.Inputs, provided, opts.Quiet, inOrStdin(opts.In), out)
	if err != nil {
		return err
	}

	syncConfig := config.SyncConfig{
		Source: config.SourceConfig{
			TemplatePath:         templateRef,
			TemplateDirectory:    tmpl.Directory,
			TemplateName:         tmpl.Config.Name,
			TemplateVersion:      tmpl.CommitSHA,
			TemplateTrackingRef:  trackingRef(tmpl.HeadRef, tmpl.CommitSHA),
			TemplateVersionRange: tmpl.VersionRange,
		},
		Inputs: inputs,
	}
	if err := syncConfig.Write(filepath.Join(opts.TargetDir, config.SyncConfigFileName)); err != nil {
		return fmt.Errorf("failed to write sync config file: %w", err)
	}

	fmt.Fprintf(out, "Project linked to template %s successfully!\nRun 'sygkro project sync' to synchronize the project with the template.", opts.TemplateRef)
	return nil
}
