package cmd

import (
	"github.com/faradayfan/sygkro/internal/actions"
	"github.com/spf13/cobra"
)

func newProjectLinkCmd() *cobra.Command {
	projectLinkCmd := &cobra.Command{
		Use:   "link",
		Short: "Links an existing project to a template",
		Long: `Links an existing project to a template
		1. Confirms there is no existing sygkro.sync.yaml file in the project.
		2. Clones the template repository provided as an input to a temporary location.
		3. Confirms the revision exists in the template repository.
		3. Prompts the user for input values defined in the template.
		4. Writes a sygkro.sync.yaml file to track the template source and inputs used.
	`,
		RunE: func(cmd *cobra.Command, args []string) error {
			targetDir, err := cmd.Flags().GetString("target")
			if err != nil {
				return err
			}

			templateRef, err := cmd.Flags().GetString("template")
			if err != nil {
				return err
			}

			gitRef, err := cmd.Flags().GetString("git-ref")
			if err != nil {
				return err
			}

			versionRange, err := cmd.Flags().GetString("version-range")
			if err != nil {
				return err
			}

			directory, err := cmd.Flags().GetString("directory")
			if err != nil {
				return err
			}

			quietMode, err := cmd.Flags().GetBool("quiet")
			if err != nil {
				return err
			}

			inputs, err := cmd.Flags().GetStringArray("input")
			if err != nil {
				return err
			}

			return actions.Link(actions.LinkOptions{
				TemplateRef:  templateRef,
				GitRef:       gitRef,
				Directory:    directory,
				VersionRange: versionRange,
				TargetDir:    targetDir,
				Inputs:       inputs,
				Quiet:        quietMode,
				In:           cmd.InOrStdin(),
				Out:          cmd.OutOrStdout(),
			})
		},
	}

	projectLinkCmd.Flags().StringP("template", "s", "", "Path or Git repo reference to the template (required)")
	projectLinkCmd.Flags().StringP("target", "t", ".", "Target directory for the project to be linked to the template")
	projectLinkCmd.Flags().StringP("git-ref", "r", "", "Git reference (branch, tag, or commit SHA) to use for the template")
	projectLinkCmd.Flags().StringP("directory", "d", "", "Directory of the template inside the repository, for a repository that holds several templates")
	projectLinkCmd.Flags().String("version-range", "", `Follow the template's version tags instead of a branch: use the highest version in this range (for example "^1.2"), now and on every sync`)
	projectLinkCmd.MarkFlagsMutuallyExclusive("git-ref", "version-range")
	projectLinkCmd.Flags().StringArrayP("input", "i", nil, "Value for a template input as name=value; repeat for more inputs. Inputs set this way are not prompted for")
	projectLinkCmd.Flags().BoolP("quiet", "q", false, "Accepts default values for all other inputs without prompting the user")
	_ = projectLinkCmd.MarkFlagRequired("template") // only fails if the flag does not exist

	return projectLinkCmd
}
