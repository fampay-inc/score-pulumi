package loader

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadProvisioners(t *testing.T) {
	testCases := []struct {
		name        string
		content     string
		expectCount int
		expectError bool
	}{
		{
			name: "valid postgres provisioner",
			content: `
- uri: template://test/postgres
  type: postgres
  description: Test postgres provisioner
  resources: |
    testDb:
      type: aws:rds:Instance
  outputs: |
    host: test-host
    port: 5432
  expected_outputs:
    - host
    - port
`,
			expectCount: 1,
			expectError: false,
		},
		{
			name: "multiple provisioners",
			content: `
- uri: template://test/postgres
  type: postgres
  description: Postgres provisioner
- uri: template://test/redis
  type: redis
  description: Redis provisioner
`,
			expectCount: 2,
			expectError: false,
		},
		{
			name:        "missing uri",
			content:     `- type: postgres`,
			expectCount: 0,
			expectError: true,
		},
		{
			name:        "unsupported scheme",
			content:     `- uri: unknown://test`,
			expectCount: 0,
			expectError: true,
		},
		{
			name:        "invalid yaml",
			content:     `not: valid: yaml: content`,
			expectCount: 0,
			expectError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			provisioners, err := LoadProvisioners([]byte(tc.content))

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

			if len(provisioners) != tc.expectCount {
				t.Errorf("expected %d provisioners, got %d", tc.expectCount, len(provisioners))
			}
		})
	}
}

func TestLoadProvisionersFromDirectory(t *testing.T) {
	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "provisioners-test-*")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Write test provisioner file
	content := `
- uri: template://test/postgres
  type: postgres
  description: Test postgres provisioner
`
	if err := os.WriteFile(filepath.Join(tmpDir, "test.provisioners.yaml"), []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	// Write a non-provisioner file (should be ignored)
	if err := os.WriteFile(filepath.Join(tmpDir, "other.yaml"), []byte("some: content"), 0644); err != nil {
		t.Fatalf("failed to write other file: %v", err)
	}

	// Load provisioners
	provisioners, err := LoadProvisionersFromDirectory(tmpDir, DefaultSuffix)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(provisioners) != 1 {
		t.Errorf("expected 1 provisioner, got %d", len(provisioners))
	}

	if provisioners[0].Type() != "postgres" {
		t.Errorf("expected type 'postgres', got '%s'", provisioners[0].Type())
	}
}

func TestLoadProvisionersFromNonExistentDirectory(t *testing.T) {
	provisioners, err := LoadProvisionersFromDirectory("/non/existent/path", DefaultSuffix)
	if err != nil {
		t.Errorf("expected no error for non-existent directory, got: %v", err)
	}
	if provisioners != nil && len(provisioners) != 0 {
		t.Errorf("expected empty result for non-existent directory")
	}
}

func TestFindProvisioner(t *testing.T) {
	content := `
- uri: template://test/postgres
  type: postgres
  description: Test postgres provisioner
- uri: template://test/redis
  type: redis
  description: Test redis provisioner
- uri: template://test/postgres-prod
  type: postgres
  class: production
  description: Production postgres provisioner
`
	provisioners, err := LoadProvisioners([]byte(content))
	if err != nil {
		t.Fatalf("failed to load provisioners: %v", err)
	}

	testCases := []struct {
		name          string
		resourceType  string
		resourceClass string
		expectUri     string
		expectNil     bool
	}{
		{
			name:         "find postgres",
			resourceType: "postgres",
			expectUri:    "template://test/postgres",
		},
		{
			name:         "find redis",
			resourceType: "redis",
			expectUri:    "template://test/redis",
		},
		{
			name:          "find production postgres",
			resourceType:  "postgres",
			resourceClass: "production",
			expectUri:     "template://test/postgres-prod",
		},
		{
			name:         "not found",
			resourceType: "mysql",
			expectNil:    true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			p := FindProvisioner(provisioners, tc.resourceType, tc.resourceClass)

			if tc.expectNil {
				if p != nil {
					t.Errorf("expected nil but got provisioner with uri '%s'", p.Uri())
				}
				return
			}

			if p == nil {
				t.Errorf("expected provisioner but got nil")
				return
			}

			if p.Uri() != tc.expectUri {
				t.Errorf("expected uri '%s', got '%s'", tc.expectUri, p.Uri())
			}
		})
	}
}
