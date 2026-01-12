
package pulumi
// TODO(yogesh) : Check this file
import (
	"testing"

	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners"
	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners/loader"
)

func TestConvert(t *testing.T) {
	// Load test provisioner
	provContent := `
- uri: template://test/postgres
  type: postgres
  description: Test postgres provisioner
  resources: |
    {{ .ResourcePrefix }}:
      type: aws:rds:Instance
      properties:
        dbName: {{ .ServiceName }}
        identifier: {{ .ServiceName }}-{{ .Environment }}
  outputs: |
    host: test-host
    port: 5432
`
	provs, err := loader.LoadProvisioners([]byte(provContent))
	if err != nil {
		t.Fatalf("failed to load provisioners: %v", err)
	}

	ctx := &ConvertContext{
		ServiceName:  "my-service",
		Environment:  "uat",
		Provisioners: provs,
		Resources: map[string]ResourceSpec{
			"db": {
				Type: "postgres",
			},
		},
	}

	proj, err := Convert(ctx)
	if err != nil {
		t.Fatalf("convert failed: %v", err)
	}

	if proj.Name != "my-service" {
		t.Errorf("expected name 'my-service', got '%s'", proj.Name)
	}

	if proj.Runtime != "yaml" {
		t.Errorf("expected runtime 'yaml', got '%s'", proj.Runtime)
	}

	if len(proj.Resources) == 0 {
		t.Error("expected resources but got none")
	}
}

func TestConvertNoMatchingProvisioner(t *testing.T) {
	ctx := &ConvertContext{
		ServiceName:  "my-service",
		Environment:  "uat",
		Provisioners: []provisioners.Provisioner{}, // Empty
		Resources: map[string]ResourceSpec{
			"db": {
				Type: "postgres",
			},
		},
	}

	_, err := Convert(ctx)
	if err == nil {
		t.Error("expected error for missing provisioner")
	}
}

func TestNewProject(t *testing.T) {
	proj := NewProject("test-service", "Test description")

	if proj.Name != "test-service" {
		t.Errorf("expected name 'test-service', got '%s'", proj.Name)
	}

	if proj.Description != "Test description" {
		t.Errorf("expected description 'Test description', got '%s'", proj.Description)
	}

	if proj.Runtime != "yaml" {
		t.Errorf("expected runtime 'yaml', got '%s'", proj.Runtime)
	}

	if proj.Resources == nil {
		t.Error("expected resources map to be initialized")
	}

	if proj.Configuration == nil {
		t.Error("expected configuration map to be initialized")
	}
}
