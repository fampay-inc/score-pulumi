package command

import (
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"gitlab.famapp.in/infra/score-pulumi/internal/project"
)

const (
	initCmdFileFlag                  = "file"
	initCmdFileProjectFlag           = "project"
	initCmdFileNoSampleFlag          = "no-sample"
	initCmdProvisionerFlag           = "provisioners"
	initCmdPatchTemplateFlag         = "patch-templates"
	initCmdNoDefaultProvisionersFlag = "no-default-provisioners"

	scoreFileDefault = "score.yaml"

	DefaultScoreFileContent = `# Score provides a developer-centric and platform-agnostic 
# Workload specification to improve developer productivity and experience. 
# Score eliminates configuration management between local and remote environments.
#
---

# Score specification version
apiVersion: score.dev/v1b1

metadata:
  name: example

containers:
  app:
    image: nginx:latest
    variables:
      DB_HOST: "${resources.db.host}"
      DB_PORT: "${resources.db.port}"
      DB_NAME: "${resources.db.name}"

resources:
  db:
    type: postgres
`
)

//go:embed provisioners/default/default.aws.provisioners.yaml
var defaultAWSProvisionersContent string

var initCmd = &cobra.Command{
	Use:   "init",
	Args:  cobra.NoArgs,
	Short: "Initialise a new score-pulumi project",
	Long: `The init subcommand will prepare the current directory for working with score-pulumi and prepare any local
files or configuration needed to be successful.

A directory named .score-pulumi will be created if it doesn't exist. This file stores local state and generally should
not be checked into source control. Add it to your .gitignore file if you use Git as version control.

The project name will be used as the Pulumi project name when the final manifests are written.
`,
	Example: `
  # Initialize with defaults
  score-pulumi init

  # Define a score file to generate
  score-pulumi init --file score2.yaml

  # Override the project name
  score-pulumi init --project my-service

  # Disable the default score file generation
  score-pulumi init --no-sample`,

	SilenceErrors: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		initCmdScoreFile, _ := cmd.Flags().GetString(initCmdFileFlag)
		initCmdProjectName, _ := cmd.Flags().GetString(initCmdFileProjectFlag)

		sd, ok, err := project.LoadStateDirectory(".")
		if err != nil {
			return fmt.Errorf("failed to load existing state directory: %w", err)
		} else if ok {
			slog.Info(fmt.Sprintf("Found existing state directory '%s'", sd.Path))

			if initCmdProjectName != "" && sd.State.PulumiProjectName != initCmdProjectName {
				sd.State.PulumiProjectName = initCmdProjectName
				if err := sd.Persist(); err != nil {
					return fmt.Errorf("failed to persist updated state: %w", err)
				}
			}
		} else {
			// Create new state directory
			wd, _ := os.Getwd()
			projectName := initCmdProjectName
			if projectName == "" {
				projectName = filepath.Base(wd)
			}

			sd = &project.StateDirectory{
				Path: project.DefaultRelativeStateDirectory,
				State: project.State{
					PulumiProjectName: projectName,
					Environment:       "uat",
					Workloads:         make(map[string]project.WorkloadState),
					Resources:         make(map[string]project.ResourceState),
				},
			}

			slog.Info(fmt.Sprintf("Creating state directory '%s' with project name '%s'", sd.Path, sd.State.PulumiProjectName))
			if err := sd.Persist(); err != nil {
				return fmt.Errorf("failed to persist new state: %w", err)
			}

			// Write default provisioners
			disableDefaultProvisioners, _ := cmd.Flags().GetBool(initCmdNoDefaultProvisionersFlag)
			if !disableDefaultProvisioners {
				// TODO(yogesh): Fix this - the default provisioners should come from a git path not local fs
				defaultProvisionersPath := filepath.Join(sd.Path, "default.aws.provisioners.yaml")

				if _, err := os.Stat(defaultProvisionersPath); err != nil {
					if !errors.Is(err, os.ErrNotExist) {
						return fmt.Errorf("failed to check for existing default provisioners: %w", err)
					}

					slog.Info("Writing default AWS provisioners file", "path", defaultProvisionersPath)
					if err := os.WriteFile(defaultProvisionersPath, []byte(defaultAWSProvisionersContent), 0644); err != nil {
						return fmt.Errorf("failed to write default provisioners: %w", err)
					}
				} else {
					slog.Info("Default provisioners file already exists, skipping", "path", defaultProvisionersPath)
				}
			}
		}

		// Create sample score file if it doesn't exist
		if _, err := os.ReadFile(initCmdScoreFile); err != nil {
			if v, _ := cmd.Flags().GetBool(initCmdFileNoSampleFlag); v {
				slog.Info(fmt.Sprintf("Score file '%s' does not exist - sample generation disabled", initCmdScoreFile))
			} else {
				if !errors.Is(err, os.ErrNotExist) {
					return fmt.Errorf("failed to check existing Score file: %w", err)
				}
				slog.Info(fmt.Sprintf("Creating sample Score file '%s'", initCmdScoreFile))
				if err := os.WriteFile(initCmdScoreFile, []byte(DefaultScoreFileContent), 0644); err != nil {
					return fmt.Errorf("failed to write sample Score file: %w", err)
				}
			}
		} else {
			slog.Info(fmt.Sprintf("Found existing Score file '%s'", initCmdScoreFile))
		}

		slog.Info("Read more about the Score specification at https://docs.score.dev/docs/")
		return nil
	},
}

func init() {
	initCmd.Flags().StringP(initCmdFileFlag, "f", scoreFileDefault, "The score file to initialize")
	initCmd.Flags().StringP(initCmdFileProjectFlag, "p", "", "Set the name of the pulumi project (defaults to the current directory name)")
	initCmd.Flags().Bool(initCmdFileNoSampleFlag, false, "Disable generation of the sample score file")
	initCmd.Flags().StringArray(initCmdProvisionerFlag, nil, "Provisioner files to install. May be specified multiple times.")
	initCmd.Flags().StringArray(initCmdPatchTemplateFlag, nil, "Patching template files to include. May be specified multiple times.")
	initCmd.Flags().Bool(initCmdNoDefaultProvisionersFlag, false, "Disable generation of the default provisioners file")
}
