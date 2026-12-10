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
		// Errors are printed once, by Execute.
		SilenceErrors: true,
		// By the time a command runs, its arguments and flags have parsed, so
		// a failure from here on is not a usage mistake and the usage text
		// would only bury the error.
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			cmd.SilenceUsage = true
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newTemplateCmd())
	rootCmd.AddCommand(newProjectCmd())

	return rootCmd
}

func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
