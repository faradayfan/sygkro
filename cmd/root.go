package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// NewRootCmd builds a new, independent sygkro command tree. Each call returns
// fresh commands and flags, so a tree can be executed more than once in the
// same process (for example in tests) without state leaking between runs.
func NewRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "sygkro",
		Short: "Sygkro is a project templating and synchronization tool",
		Long: `Sygkro is a project templating and synchronization tool that helps you manage your projects with ease.
	It allows you to create, update any git project.`,
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Help()
		},
	}

	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newTemplateCmd())
	rootCmd.AddCommand(newProjectCmd())

	return rootCmd
}

func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
