package actions

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/faradayfan/sygkro/internal/config"
	"github.com/faradayfan/sygkro/internal/templates"
)

// NewTemplateOptions configures NewTemplate.
type NewTemplateOptions struct {
	Name string    // Name of the template and of the directory to create
	Out  io.Writer // Destination for messages; defaults to os.Stdout
}

// NewTemplate creates a template directory with a default configuration file
// and a sample README in its template files directory.
func NewTemplate(opts NewTemplateOptions) error {
	out := outOrStdout(opts.Out)

	templateInputs := map[string]string{
		"name":        "my-project",
		"slug":        "my-project",
		"description": "A new project created by sygkro",
		"author":      "Your Name",
	}

	templateDir := filepath.Join(opts.Name)
	templateFilesDir := filepath.Join(templateDir, templateSubDir)

	if _, err := os.Stat(templateDir); err == nil {
		return fmt.Errorf("directory %s already exists", templateDir)
	}

	if err := os.Mkdir(templateDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	if err := os.Mkdir(templateFilesDir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	templateConfig := config.TemplateConfig{
		Name:        opts.Name,
		Description: "A new template created by sygkro",
		Templating: config.TemplatingConfig{
			Inputs: templateInputs,
		},
	}

	if err := templateConfig.Write(filepath.Join(templateDir, config.TemplateConfigFileName)); err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	readmeFileContent, err := templates.GetTemplate("README.md.tpl")
	if err != nil {
		return fmt.Errorf("failed to get template: %w", err)
	}

	if err := os.WriteFile(filepath.Join(templateFilesDir, "README.md"), readmeFileContent, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	fmt.Fprintf(out, "Template %s created successfully.\n", opts.Name)
	return nil
}
