package templateprov

import (
	"testing"

	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners"
)
/**
 Test cases to validate parsing of a given provisioner.yaml contents
 Test cases can be added to the testCases array. 
 The Parse method is called on each test case struct (on the input field) 
 and output is matched against other expected fields
*/
func TestParse(t *testing.T) {
	testCases := []struct {
		name        string
		input       map[string]interface{}
		expectError bool
		expectUri   string
		expectType  string
	}{
		{
			name: "valid provisioner",
			input: map[string]interface{}{
				"uri":         "template://test/postgres",
				"type":        "postgres",
				"description": "Test provisioner",
			},
			expectUri:  "template://test/postgres",
			expectType: "postgres",
		},
		{
			name: "missing uri",
			input: map[string]interface{}{
				"type": "postgres",
			},
			expectError: true,
		},
		{
			name: "missing type",
			input: map[string]interface{}{
				"uri": "template://test/postgres",
			},
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			p, err := Parse(tc.input)

			if tc.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}

			if p.Uri() != tc.expectUri {
				t.Errorf("expected uri '%s', got '%s'", tc.expectUri, p.Uri())
			}

			if p.Type() != tc.expectType {
				t.Errorf("expected type '%s', got '%s'", tc.expectType, p.Type())
			}
		})
	}
}

func TestMatch(t *testing.T) {
	p, err := Parse(map[string]interface{}{
		"uri":   "template://test/postgres",
		"type":  "postgres",
		"class": "production",
	})
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	testCases := []struct {
		name          string
		resourceType  string
		resourceClass string
		expectMatch   bool
	}{
		{
			name:          "exact match",
			resourceType:  "postgres",
			resourceClass: "production",
			expectMatch:   true,
		},
		{
			name:         "wrong type",
			resourceType: "redisFoo",
			expectMatch:  false,
		},
		{
			name:          "wrong class",
			resourceType:  "postgres",
			resourceClass: "development",
			expectMatch:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if got := p.Match(tc.resourceType, tc.resourceClass); got != tc.expectMatch {
				t.Errorf("expected match=%v, got %v", tc.expectMatch, got)
			}
		})
	}
}
/**
TODO: (yogesh) Check this
*/
func TestProvision(t *testing.T) {
	p, err := Parse(map[string]interface{}{
		"uri":         "template://test/postgres",
		"type":        "postgres",
		"description": "Test provisioner",
		"resources": `
testDb:
  type: aws:rds:Instance
  properties:
    dbName: {{ .ServiceName }}
`,
		"outputs": `
host: test-host
port: 5432
`,
	})
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	ctx := &provisioners.ProvisionContext{
		ResourceId:   "db",
		ResourceType: "postgres",
		ServiceName:  "my-service",
		Environment:  "uat",
		Params:       make(map[string]interface{}),
		Metadata:     make(map[string]interface{}),
		Config:       make(map[string]string),
	}

	output, err := p.Provision(ctx)
	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	if output.Resources == nil {
		t.Fatal("expected resources but got nil")
	}

	if _, ok := output.Resources["testDb"]; !ok {
		t.Error("expected 'testDb' resource")
	}

	if output.Outputs == nil {
		t.Fatal("expected outputs but got nil")
	}

	if output.Outputs["host"] != "test-host" {
		t.Errorf("expected host 'test-host', got '%v'", output.Outputs["host"])
	}

	if output.Outputs["port"] != 5432 {
		t.Errorf("expected port 5432, got '%v'", output.Outputs["port"])
	}
}
