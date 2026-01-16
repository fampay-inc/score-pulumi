package command
import (
	"bytes"
	"fmt"
	"strings"
	"text/template"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"gitlab.famapp.in/infra/score-pulumi/internal/config"
	"gitlab.famapp.in/infra/score-pulumi/internal/project"
	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners/loader"
	"gitlab.famapp.in/infra/score-pulumi/internal/pulumi"
)

const (
	generateCmdOverridesFileFlag    = "overrides-file"
	generateCmdOverridePropertyFlag = "override-property"
	generateCmdImageFlag            = "image"
	generateCmdBuildFlag            = "build"
	generateCmdOutputFlag           = "output"
	generateCmdEnvFileFlag          = "env-file"
	generateCmdPublishFlag          = "publish"
	generateCmdEnvironmentFlag      = "environment"
)

var generateCmd = &cobra.Command{
	Use:   "generate",
	Args:  cobra.ArbitraryArgs,
	Short: "Convert one or more Score files into a Pulumi manifest",
	Long: `The generate command will convert Score files in the current Score pulumi project into a combined Pulumi
manifest. All resources and links between Workloads will be resolved and provisioned as required.

By default this command looks for score.yaml in the current directory, but can take explicit file names as positional
arguments.

"score-pulumi init" MUST be run first. An error will be thrown if the project directory is not present.
`,
	Example: `
  # Generate from the default score.yaml
  score-pulumi generate

  # Specify Score files
  score-pulumi generate score.yaml

  # Generate for a specific environment
  score-pulumi generate --environment uat

  # Specify output file
  score-pulumi generate -o Pulumi.uat.yaml`,

	SilenceErrors: true,

	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true

		// Get input files
		inputFiles := args
		if len(inputFiles) == 0 {
			inputFiles = []string{scoreFileDefault}
		}

		// Get environment
		environment, _ := cmd.Flags().GetString(generateCmdEnvironmentFlag)
		if environment == "" {
			environment = "uat"
		}

		// Load state directory
		sd, ok, err := project.LoadStateDirectory(".")
		if err != nil {
			return fmt.Errorf("failed to load existing state directory: %w", err)
		} else if !ok {
			return fmt.Errorf("state directory does not exist, please run \"score-pulumi init\" first")
		}
		slog.Info(fmt.Sprintf("Loaded state directory with project '%s'", sd.State.PulumiProjectName))

		// Load provisioners from state directory
		provisioners, err := loader.LoadProvisionersFromDirectory(sd.Path, loader.DefaultSuffix)
		if err != nil {
			return fmt.Errorf("failed to load provisioners: %w", err)
		}
		slog.Info(fmt.Sprintf("Loaded %d provisioners", len(provisioners)))

		// Process each Score file
		for _, inputFile := range inputFiles {
			slog.Info(fmt.Sprintf("Processing Score file: %s", inputFile))

			// Read and parse the Score file
			scoreSpec, err := loadScoreFile(inputFile)
			if err != nil {
				return fmt.Errorf("failed to load Score file '%s': %w", inputFile, err)
			}

			// Extract service name from metadata
			serviceName := ""
			if meta, ok := scoreSpec["metadata"].(map[string]interface{}); ok {
				serviceName, _ = meta["name"].(string)
			}
			if serviceName == "" {
				return fmt.Errorf("Score file '%s' is missing metadata.name", inputFile)
			}

			// Extract resources
			resources := make(map[string]pulumi.ResourceSpec)
			if res, ok := scoreSpec["resources"].(map[string]interface{}); ok {
				for resId, resSpec := range res {
					if resMap, ok := resSpec.(map[string]interface{}); ok {
						resources[resId] = pulumi.ResourceSpec{
							Type:   getString(resMap, "type"),
							Class:  getString(resMap, "class"),
							Params: getMap(resMap, "params"),
						}
					}
				}
			}

			// Convert to Pulumi
			ctx := &pulumi.ConvertContext{
				ServiceName:  serviceName,
				Environment:  environment,
				Resources:    resources,
				Provisioners: provisioners,
			}

			proj, err := pulumi.Convert(ctx)
			if err != nil {
				return fmt.Errorf("failed to convert Score to Pulumi: %w", err)
			}

			// Write output
			outputFile, _ := cmd.Flags().GetString(generateCmdOutputFlag)
			if outputFile == "" {
				outputFile = fmt.Sprintf("Pulumi.yaml")
			}

			if err := writePulumiProject(proj, outputFile); err != nil {
				return fmt.Errorf("failed to write output file: %w", err)
			}

			slog.Info(fmt.Sprintf("Generated Pulumi manifest: %s", outputFile))

			// Write stack configuration
			stackFile := fmt.Sprintf("Pulumi.%s-%s.yaml", serviceName, environment)
			if err := writeStackConfig(proj, stackFile, environment); err != nil {
				slog.Warn(fmt.Sprintf("Failed to write stack config: %v", err))
			} else {
				slog.Info(fmt.Sprintf("Generated Pulumi stack config: %s", stackFile))
			}
		}

		return nil
	},
}

func init() {
	generateCmd.Flags().StringP(generateCmdOutputFlag, "o", "", "The output file to write the Pulumi manifest to (default: Pulumi.<environment>.yaml)")
	generateCmd.Flags().String(generateCmdOverridesFileFlag, "", "An optional file of Score overrides to merge in")
	generateCmd.Flags().StringArray(generateCmdOverridePropertyFlag, []string{}, "An optional set of path=key overrides to set or remove")
	generateCmd.Flags().StringP(generateCmdImageFlag, "i", "", "An optional container image to use for any container with image == '.'")
	generateCmd.Flags().StringArray(generateCmdBuildFlag, []string{}, "An optional build context to use for the given container")
	generateCmd.Flags().String(generateCmdEnvFileFlag, "", "Location to store a skeleton .env file")
	generateCmd.Flags().StringArray(generateCmdPublishFlag, []string{}, "An optional set of HOST_PORT:<ref>:CONTAINER_PORT to publish")
	generateCmd.Flags().StringP(generateCmdEnvironmentFlag, "e", "uat", "The target environment (e.g., uat, prod)")
}

func loadScoreFile(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var spec map[string]interface{}
	if err := yaml.Unmarshal(data, &spec); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	return spec, nil
}

func writePulumiProject(proj *pulumi.Project, path string) error {
	data, err := yaml.Marshal(proj)
	if err != nil {
		return fmt.Errorf("failed to marshal project: %w", err)
	}

	// Write to temp file first, then rename
	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("failed to rename temp file: %w", err)
	}

	return nil
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getMap(m map[string]interface{}, key string) map[string]interface{} {
	if v, ok := m[key].(map[string]interface{}); ok {
		return v
	}
	return nil
}

func writeStackConfig(proj *pulumi.Project, path string, env string) error {
	defaults, err := config.GetDefaults(env)
	if err != nil {
		return fmt.Errorf("failed to load defaults: %w", err)
	}

	configData := make(map[string]interface{})

	// Add config section
	configMap := make(map[string]interface{})

	tmplData := struct {
		Env         string
		ServiceName string
	}{
		Env:         env,
		ServiceName: proj.Name,
	}

	for key, spec := range proj.Configuration {
		// Use project name as namespace
		fullKey := fmt.Sprintf("%s:%s", proj.Name, key)

		val := spec.Default

		// Check explicit environment defaults
		if v, ok := defaults[key]; ok {
			if strings.Contains(v, "{{") {
				tmpl, err := template.New("val").Parse(v)
				if err == nil {
					var buf bytes.Buffer
					if err := tmpl.Execute(&buf, tmplData); err == nil {
						v = buf.String()
					}
				}
			}
			val = v
		} else if val == "" {
			val = fmt.Sprintf("<%s>", spec.Type) // Placeholder
		}
		configMap[fullKey] = val
	}
	
	// Also add any other defaults not in schema directly but useful?
	// E.g. aws:region if not in schema. 
	// (Schema is derived from provisioners. If provisioner requests it, it is in schema.)
	
	configData["config"] = configMap

	data, err := yaml.Marshal(configData)
	if err != nil {
		return fmt.Errorf("failed to marshal stack config: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}
