package command

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners/loader"
	"gitlab.famapp.in/infra/score-pulumi/internal/pulumi"
)

var update = flag.Bool("update", false, "update golden files")

func TestIntegration(t *testing.T) {
	// 1. Locate provisioners directory relative to this test file
	wd, _ := os.Getwd()
	provisionersPath := filepath.Join(wd, "provisioners/aws")

	// Verify path exists
	if _, err := os.Stat(provisionersPath); os.IsNotExist(err) {
		t.Fatalf("provisioners directory not found at %s", provisionersPath)
	}

	// 2. Load provisioners once
	provisioners, err := loader.LoadProvisionersFromDirectory(provisionersPath, ".provisioners.yaml")
	if err != nil {
		t.Fatalf("failed to load provisioners: %v", err)
	}

	// Test Cases
	testCases := []struct {
		name       string
		inputFile  string
		goldenFile string
	}{
		{
			name:       "FullStack",
			inputFile:  "../../testdata/input/score.yaml",
			goldenFile: "../../testdata/output/full-stack.yaml",
		},
		{
			name:       "RdsOnly",
			inputFile:  "../../testdata/input/rds.yaml",
			goldenFile: "../../testdata/output/rds.yaml",
		},
		{
			name:       "MskOnly",
			inputFile:  "../../testdata/input/msk.yaml",
			goldenFile: "../../testdata/output/msk.yaml",
		},
		{
			name:       "CacheOnly",
			inputFile:  "../../testdata/input/cache.yaml",
			goldenFile: "../../testdata/output/cache.yaml",
		},
		{
			name:       "S3Only",
			inputFile:  "../../testdata/input/s3.yaml",
			goldenFile: "../../testdata/output/s3.yaml",
		},
		{
			name:       "SentryOnly",
			inputFile:  "../../testdata/input/sentry.yaml",
			goldenFile: "../../testdata/output/sentry.yaml",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// 3. Load score file
			scoreSpec, err := loadScoreFile(tc.inputFile)
			if err != nil {
				t.Fatalf("failed to load score file %s: %v", tc.inputFile, err)
			}

			// 4. Extract metadata
			serviceName := ""
			if meta, ok := scoreSpec["metadata"].(map[string]interface{}); ok {
				serviceName, _ = meta["name"].(string)
			}
			if serviceName == "" {
				t.Fatalf("Score file is missing metadata.name")
			}

			// 5. Extract resources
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

			// 6. Convert to Pulumi
			ctx := &pulumi.ConvertContext{
				ServiceName:  serviceName,
				Environment:  "uat",
				Resources:    resources,
				Provisioners: provisioners,
			}

			proj, err := pulumi.Convert(ctx)
			if err != nil {
				t.Fatalf("failed to convert: %v", err)
			}

			// 7. Serialize actual output
			actualBytes, err := yaml.Marshal(proj)
			if err != nil {
				t.Fatalf("failed to marshal actual output: %v", err)
			}

			// 8. Compare with golden file
			if *update {
				if err := os.WriteFile(tc.goldenFile, actualBytes, 0644); err != nil {
					t.Fatalf("failed to update golden file: %v", err)
				}
				t.Logf("updated golden file %s", tc.goldenFile)
			}

			expectedBytes, err := os.ReadFile(tc.goldenFile)
			if err != nil {
				// If not found and not updating, fail
				t.Fatalf("failed to read golden file %s: %v", tc.goldenFile, err)
			}

			if string(actualBytes) != string(expectedBytes) {
				actualPath := tc.goldenFile + ".actual"
				os.WriteFile(actualPath, actualBytes, 0644)
				t.Errorf("output does not match golden file %s. Wrote actual output to %s", tc.goldenFile, actualPath)
			}
		})
	}
}
