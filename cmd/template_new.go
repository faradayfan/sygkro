package cmd

import (
	"github.com/faradayfan/sygkro/internal/actions"
	"github.com/spf13/cobra"
)

func newTemplateNewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "new [template-name]",
		Short: "Creates a new template directory with necessary files",
		Long: `Creates a new template directory with necessary files.
	1. Creates a new directory with the specified template name.
	2. Creates a sygkro.template.yaml file with default configuration.
	3. Creates a subdirectory named '{{ .slug }}' for template files.
	4. Adds a sample README.md file in the template files directory.
	`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return actions.NewTemplate(actions.NewTemplateOptions{
				Name: args[0],
				Out:  cmd.OutOrStdout(),
			})
		},
	}
}
