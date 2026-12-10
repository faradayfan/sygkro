package cmd

import (
	"github.com/spf13/cobra"
)

func newTemplateCmd() *cobra.Command {
	templateCmd := &cobra.Command{
		Use:   "template",
		Short: "Manage project templates",
		Long:  `Manage project templates`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	templateCmd.AddCommand(newTemplateNewCmd())

	return templateCmd
}
