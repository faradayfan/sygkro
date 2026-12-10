package cmd

import (
	"github.com/faradayfan/sygkro/internal/actions"
	"github.com/spf13/cobra"
)

func newProjectCreateCmd() *cobra.Command {
	projectCreateCmd := &cobra.Command{
		Use:   "create --template [template-ref]",
		Short: "Generates a new project from a template directory or Git repo into a new project directory under the target directory",
		Long: `Generates a new project from a template directory or Git repo into a new project directory under the target directory.
	1. Clones or copies the template to a temporary location.
	2. Reads the template configuration from sygkro.template.yaml.
	3. Prompts the user for input values defined in the template.
	4. Renders the template files and directory names with the provided inputs.
	5. Creates a new project directory under the target directory with the rendered content.
	6. Writes a sygkro.sync.yaml file to track the template source and inputs used.
	`,
		Args: cobra.ExactArgs(0),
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

			return actions.Create(actions.CreateOptions{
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

	projectCreateCmd.Flags().StringP("template", "s", "", "Path or Git repo reference to the template (required)")
	projectCreateCmd.Flags().StringP("target", "t", ".", "Target directory for the new project")
	projectCreateCmd.Flags().StringP("git-ref", "r", "", "Git reference (branch, tag, or commit SHA) to use for the template")
	projectCreateCmd.Flags().StringP("directory", "d", "", "Directory of the template inside the repository, for a repository that holds several templates")
	projectCreateCmd.Flags().String("version-range", "", `Follow the template's version tags instead of a branch: use the highest version in this range (for example "^1.2"), now and on every sync`)
	projectCreateCmd.MarkFlagsMutuallyExclusive("git-ref", "version-range")
	projectCreateCmd.Flags().StringArrayP("input", "i", nil, "Value for a template input as name=value; repeat for more inputs. Inputs set this way are not prompted for")
	projectCreateCmd.Flags().BoolP("quiet", "q", false, "Accepts default values for all other inputs without prompting the user")
	_ = projectCreateCmd.MarkFlagRequired("template") // only fails if the flag does not exist

	return projectCreateCmd
}
