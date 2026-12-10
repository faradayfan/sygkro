package cmd

import (
	"github.com/spf13/cobra"
)

func newProjectCmd() *cobra.Command {
	projectCmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
		Long:  `Manage projects`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	projectCmd.AddCommand(newProjectCreateCmd())
	projectCmd.AddCommand(newProjectSyncCmd())
	projectCmd.AddCommand(newProjectLinkCmd())
	projectCmd.AddCommand(newProjectDiffCmd())
	projectCmd.AddCommand(newProjectBackfillCmd())

	return projectCmd
}
