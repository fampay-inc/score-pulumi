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

func TestFullStackGeneration(t *testing.T) {
	// 1. Locate provisioners directory relative to this test file
	// integration_test.go is in internal/command
	// provisioners are in internal/command/provisioners/aws
	wd, _ := os.Getwd()
	provisionersPath := filepath.Join(wd, "provisioners/aws")
	
	// Verify path exists
	if _, err := os.Stat(provisionersPath); os.IsNotExist(err) {
		t.Fatalf("provisioners directory not found at %s", provisionersPath)
	}

	// 2. Load provisioners
	provisioners, err := loader.LoadProvisionersFromDirectory(provisionersPath, ".provisioners.yaml")
	if err != nil {
		t.Fatalf("failed to load provisioners: %v", err)
	}

	// 3. Load score file
	// score.yaml is in testdata/score.yaml (relative to root)
	// We are deep in internal/command
	scorePath := "../../testdata/score.yaml"
	scoreSpec, err := loadScoreFile(scorePath)
	if err != nil {
		t.Fatalf("failed to load score file: %v", err)
	}

	// 4. Extract metadata (logic copied from generate.go mostly)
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
	goldenPath := "../../testdata/golden/full-stack.yaml"

	if *update {
		if err := os.WriteFile(goldenPath, actualBytes, 0644); err != nil {
			t.Fatalf("failed to update golden file: %v", err)
		}
		t.Logf("updated golden file %s", goldenPath)
	}

	expectedBytes, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("failed to read golden file: %v", err)
	}

	if string(actualBytes) != string(expectedBytes) {
		// Write actual to file for easier diffing
		actualPath := goldenPath + ".actual"
		os.WriteFile(actualPath, actualBytes, 0644)
		t.Errorf("output does not match golden file %s. Wrote actual output to %s", goldenPath, actualPath)
	}
}
