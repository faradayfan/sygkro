package cmd

import (
	"github.com/spf13/cobra"
)

func newTemplateCmd() *cobra.Command {
	templateCmd := &cobra.Command{
		Use:   "template",
		Short: "Manage project templates",
		Long:  `Manage project templates`,
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	templateCmd.AddCommand(newTemplateNewCmd())

	return templateCmd
}
