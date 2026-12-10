package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var (
	version = "0.5.0" // x-release-please-version
)

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Pringt the version number of Sygkro",
		Long:  `Print the version number of Sygkro`,
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Fprintf(cmd.OutOrStdout(), "Sygkro version: %s\n", version)
		},
	}
}
