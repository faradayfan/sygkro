package cmd

import (
	"github.com/faradayfan/sygkro/internal/actions"
	"github.com/faradayfan/sygkro/internal/config"
	"github.com/spf13/cobra"
)

func newProjectSyncCmd() *cobra.Command {
	projectSyncCmd := &cobra.Command{
		Use:   "sync",
		Short: "Syncs a project to a template",
		Long: `Syncs a project to a template using 3-way merge.
		1. Reads the sygkro.sync.yaml file to get the template source and inputs.
		2. Clones the template repository with full history.
		3. Renders the template at both the old and new versions.
		4. Performs a 3-way merge for each file (base=old template, ours=project, theirs=new template).
		5. Clean merges update project files. Conflicts are marked in the file and sync exits with an error.
		6. Updates the sygkro.sync.yaml file with the new template version.

		To change the value of a template input, pass --input name=value. The
		project is re-rendered with the new value and the change is merged in
		like a template change.
	`,
		RunE: func(cmd *cobra.Command, args []string) error {
			inputs, err := cmd.Flags().GetStringArray("input")
			if err != nil {
				return err
			}
			return actions.Sync(actions.SyncOptions{
				ConfigPath:   cmd.Flag("config").Value.String(),
				GitRef:       cmd.Flag("git-ref").Value.String(),
				VersionRange: cmd.Flag("version-range").Value.String(),
				Inputs:       inputs,
				Out:          cmd.OutOrStdout(),
			})
		},
	}

	projectSyncCmd.Flags().StringP("config", "c", config.SyncConfigFileName, "Path to the sync config file")
	projectSyncCmd.Flags().StringP("git-ref", "r", "", "Git reference to use (branch, tag, or commit SHA)")

	projectSyncCmd.Flags().String("version-range", "", `Follow the template's version tags from now on: sync to the highest version in this range (for example "^1.2")`)
	projectSyncCmd.MarkFlagsMutuallyExclusive("git-ref", "version-range")
	projectSyncCmd.Flags().StringArrayP("input", "i", nil, "Change the value of a template input, as name=value; repeat for more inputs")

	return projectSyncCmd
}
