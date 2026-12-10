package cmd

import (
	"github.com/faradayfan/sygkro/internal/actions"
	"github.com/faradayfan/sygkro/internal/config"
	"github.com/spf13/cobra"
)

func newProjectDiffCmd() *cobra.Command {
	projectDiffCmd := &cobra.Command{
		Use:   "diff",
		Short: "Shows what the template changed between the synced version and the latest",
		Long: `Shows a unified diff of template changes between the previously synced version
and the latest version. This previews what 'project sync' will bring in, showing
only template-side changes (not project customizations).
	1. Reads the sygkro.sync.yaml file to get the template source and inputs.
	2. Clones the template repository with full history.
	3. Renders the template at both the old (synced) and new (latest) versions.
	4. Outputs the diff between the two rendered versions.
	`,
		RunE: func(cmd *cobra.Command, args []string) error {
			return actions.Diff(actions.DiffOptions{
				ConfigPath:   cmd.Flag("config").Value.String(),
				GitRef:       cmd.Flag("git-ref").Value.String(),
				VersionRange: cmd.Flag("version-range").Value.String(),
				Out:          cmd.OutOrStdout(),
			})
		},
	}

	projectDiffCmd.Flags().StringP("config", "c", config.SyncConfigFileName, "Path to the sync config file")
	projectDiffCmd.Flags().StringP("git-ref", "r", "", "Git reference to use (branch, tag, or commit SHA)")
	projectDiffCmd.Flags().String("version-range", "", `Compare against the highest version in this range (for example "^2") instead of what the project tracks`)
	projectDiffCmd.MarkFlagsMutuallyExclusive("git-ref", "version-range")

	return projectDiffCmd
}
