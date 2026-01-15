package pulumi

import (
	"testing"

	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners/loader"
)

func TestConvert(t *testing.T) {
	// Load test provisioner
	provContent := `
- uri: template://test/default
  type: default
  description: Test default provisioner
  outputs: |
    irsaRoleName: test-irsa-role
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
    host: {{ .ServiceName }}-host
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

	// Verify outputs are merged
	if len(proj.Outputs) == 0 {
		t.Error("expected outputs but got none")
	}

	if host, ok := proj.Outputs["host"]; !ok {
		t.Error("expected 'host' output")
	} else if host != "my-service-host" {
		t.Errorf("expected host 'my-service-host', got '%v'", host)
	}

	if port, ok := proj.Outputs["port"]; !ok {
		t.Error("expected 'port' output")
	} else if port != 5432 {
		t.Errorf("expected port 5432, got '%v'", port)
	}
}

func TestConvertNoMatchingProvisioner(t *testing.T) {
	// Provide default provisioner so we fail on the postgres one
	provContent := `
- uri: template://test/default
  type: default
  description: Test default provisioner
  outputs: |
    irsaRoleName: test-irsa-role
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

	_, err = Convert(ctx)
	if err == nil {
		t.Error("expected error for missing provisioner")
	}
	// Verify it fails on the postgres resource, not default
	if err != nil && err.Error() != "no provisioner found for resource 'db' of type 'postgres'" {
		t.Errorf("expected postgres provisioner error, got: %v", err)
	}
}

func TestConvertDuplicateOutputs(t *testing.T) {
	// Test that duplicate outputs from multiple resources cause an error
	provContent := `
- uri: template://test/default
  type: default
  description: Test default provisioner
  outputs: |
    irsaRoleName: test-irsa-role
- uri: template://test/postgres
  type: postgres
  description: Test postgres provisioner
  outputs: |
    host: postgres-host
- uri: template://test/redis
  type: redis
  description: Test redis provisioner
  outputs: |
    host: redis-host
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
			"cache": {
				Type: "redis",
			},
		},
	}

	_, err = Convert(ctx)
	if err == nil {
		t.Error("expected error for duplicate output name")
	}
	if err != nil && err.Error() != "duplicate output name 'host'" {
		t.Errorf("expected duplicate output error, got: %v", err)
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

	if proj.Outputs == nil {
		t.Error("expected outputs map to be initialized")
	}
}
