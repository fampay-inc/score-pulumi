package aws

import (
	"embed"
	"testing"

	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners"
	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners/loader"
)

//go:embed *.provisioners.yaml
var provisionerFiles embed.FS

func loadProvisioner(t *testing.T, filename, provType string) provisioners.Provisioner {
	content, err := provisionerFiles.ReadFile(filename)
	if err != nil {
		t.Fatalf("failed to read %s: %v", filename, err)
	}

	provs, err := loader.LoadProvisioners(content)
	if err != nil {
		t.Fatalf("failed to parse %s: %v", filename, err)
	}

	prov := loader.FindProvisioner(provs, provType, "")
	if prov == nil {
		t.Fatalf("provisioner type '%s' not found in %s", provType, filename)
	}

	return prov
}

func TestMskProvisionerProvision(t *testing.T) {
	mskProv := loadProvisioner(t, "msk.provisioners.yaml", "msk")

	ctx := &provisioners.ProvisionContext{
		ResourceId:     "msk",
		ResourceType:   "msk",
		ServiceName:    "test-service",
		Environment:    "uat",
		Params:         map[string]interface{}{},
		Config: map[string]string{
			"irsaRoleName": "test-irsa-role",
			"appSgId":      "sg-app",
			"mskClusterArn": "arn:aws:kafka:us-east-1:123:cluster/test/xyz",
			"mskSgId":       "sg-msk",
			"bastionSg": 	"sg-bastion",
		},
	}

	output, err := mskProv.Provision(ctx)
	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	// Verify expected resources exist
	expectedResources := []string{
		"mskKmsKey",
		"mskKmsAlias",
		"mskPassword",
		"mskCredsSecret",
		"mskCredsSecretVersion",
		"mskCredsAccessPolicy",
		"mskCredsIrsaAttachment",
		"mskScramAssociation",
		"mskSgIngressRule",
	}

	for _, name := range expectedResources {
		if _, ok := output.Resources[name]; !ok {
			t.Errorf("expected resource '%s' not found", name)
		}
	}

	// Verify outputs
	if output.Outputs["mskSecretArn"] == nil {
		t.Error("expected 'mskSecretArn' output")
	}
	if output.Outputs["mskUsername"] == nil {
		t.Error("expected 'mskUsername' output")
	}
}

func TestMskProvisionerCustomUsername(t *testing.T) {
	mskProv := loadProvisioner(t, "msk.provisioners.yaml", "msk")

	ctx := &provisioners.ProvisionContext{
		ResourceId:     "msk",
		ResourceType:   "msk",
		ServiceName:    "test-service",
		Environment:    "uat",
		Params: map[string]interface{}{
			"username": "customUser",
		},
		Config: map[string]string{
			"irsaRoleName": "test-irsa-role",
			"appSgId":      "sg-app",
			"mskClusterArn": "arn:aws:kafka:123",
			"mskSgId":       "sg-msk",
			"bastionSg": 	"sg-bastion",
		},
	}

	output, err := mskProv.Provision(ctx)
	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	if output.Outputs["mskUsername"] != "customUser" {
		t.Errorf("expected username 'customUser', got '%v'", output.Outputs["mskUsername"])
	}
}

func TestCacheProvisionerProvision(t *testing.T) {
	cacheProv := loadProvisioner(t, "cache.provisioners.yaml", "cache")

	ctx := &provisioners.ProvisionContext{
		ResourceId:     "cache",
		ResourceType:   "cache",
		ServiceName:    "test-service",
		Environment:    "uat",
		Params:         map[string]interface{}{},
		Config: map[string]string{
			"irsaRoleName": "test-irsa-role",
			"appSgId":      "sg-app",
			"vpcId":        "vpc-123",
			"privateSubnetIds": "subnet-1,subnet-2",
		},
	}

	output, err := cacheProv.Provision(ctx)
	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	// Verify specific resources
	expectedResources := []string{
		"cacheKmsKey",
		"cacheCredsSecret",
		"cacheSG",
		"cacheSubnetGroup",
	}

	for _, name := range expectedResources {
		if _, ok := output.Resources[name]; !ok {
			t.Errorf("expected resource '%s' not found", name)
		}
	}
}

func TestRdsProvisionerProvision(t *testing.T) {
	rdsProv := loadProvisioner(t, "rds.provisioners.yaml", "postgres")

	ctx := &provisioners.ProvisionContext{
		ResourceId:     "db",
		ResourceType:   "postgres",
		ServiceName:    "test-service",
		Environment:    "uat",
		Params:         map[string]interface{}{},
		Config: map[string]string{
			"irsaRoleName": "test-irsa-role",
			"appSgId":      "sg-app",
			"vpcId":        "vpc-123",
			"bastionSg": 	"sg-bastion",
			"privateSubnetIds": "subnet-1,subnet-2",
		},
	}

	output, err := rdsProv.Provision(ctx)
	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	// Verify KMS decrypt permissions exist in policies (checking implementation details roughly)
	// Ideally we'd parse the policy JSON but keeping it simple for now
	resources := []string{
		"dbRootCredsAccessPolicy", 
		"dbAppCredsAccessPolicy",
		"dbKmsKey",
	}

	for _, name := range resources {
		if _, ok := output.Resources[name]; !ok {
			t.Errorf("expected resource '%s' not found", name)
		}
	}
}

func TestSentryProvisionerProvision(t *testing.T) {
	sentryProv := loadProvisioner(t, "sentry.provisioners.yaml", "sentry")

	ctx := &provisioners.ProvisionContext{
		ResourceId:     "sentry",
		ResourceType:   "sentry",
		ServiceName:    "test-service",
		Environment:    "uat",
		Params:         map[string]interface{}{},
		Config: map[string]string{
			"sentryBaseUrl": "https://sentry.io",
			"sentryOrg":     "my-org",
			"sentryTeam":    "my-team",
			"sentryToken":   "token123",
		},
	}

	output, err := sentryProv.Provision(ctx)
	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	// Verify specific resources
	expectedResources := []string{
		"sentrySentryProvider",
		"sentryProject",
		"sentryKey",
	}

	for _, name := range expectedResources {
		if _, ok := output.Resources[name]; !ok {
			t.Errorf("expected resource '%s' not found", name)
		}
	}

	// Verify outputs
	if output.Outputs["sentryProjectSlug"] == nil {
		t.Error("expected 'sentryProjectSlug' output")
	}
	if output.Outputs["sentryDsn"] == nil {
		t.Error("expected 'sentryDsn' output")
	}
}

func TestS3ProvisionerProvision(t *testing.T) {
	s3Prov := loadProvisioner(t, "s3.provisioners.yaml", "s3")

	ctx := &provisioners.ProvisionContext{
		ResourceId:     "assets",
		ResourceType:   "s3",
		ServiceName:    "test-service",
		Environment:    "uat",
		Params:         map[string]interface{}{},
		Config: map[string]string{
			"irsaRoleName": "test-irsa-role",
		},
	}

	output, err := s3Prov.Provision(ctx)
	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	// Verify specific resources
	expectedResources := []string{
		"assetsKmsKey",
		"assetsKmsAlias",
		"assetsBucket",
		"assetsPublicAccessBlock",
		"assetsAccessPolicy",
		"assetsIrsaAttachment",
	}

	for _, name := range expectedResources {
		if _, ok := output.Resources[name]; !ok {
			t.Errorf("expected resource '%s' not found", name)
		}
	}

	// Verify outputs
	if output.Outputs["bucketName"] == nil {
		t.Error("expected 'bucketName' output")
	}
	if output.Outputs["bucketArn"] == nil {
		t.Error("expected 'bucketArn' output")
	}
}

func TestRdsProvisionerWithAddons(t *testing.T) {
	rdsProv := loadProvisioner(t, "rds.provisioners.yaml", "postgres")

	ctx := &provisioners.ProvisionContext{
		ResourceId:   "db",
		ResourceType: "postgres",
		ServiceName:  "test-service",
		Environment:  "uat",
		Params: map[string]interface{}{
			"additionalUsers": []map[string]interface{}{
				{
					"name":   "readonly_user",
					"access": "readonly",
				},
				{
					"name":   "owlpost",
					"access": "readwrite",
				},
			},
			"replicationSlots": []map[string]interface{}{
				{
					"name": "slot1",
				},
			},
			"publications": []map[string]interface{}{
				{
					"name":      "pub1",
					"allTables": true,
				},
			},
			"readReplicas": map[string]interface{}{
				"count": 2,
			},
		},
		Config: map[string]string{
			"irsaRoleName":     "test-irsa-role",
			"appSgId":          "sg-app",
			"vpcId":            "vpc-123",
			"bastionSg":        "sg-bastion",
			"privateSubnetIds": "subnet-1,subnet-2",
		},
	}

	output, err := rdsProv.Provision(ctx)
	if err != nil {
		t.Fatalf("provision failed: %v", err)
	}

	expectedResources := []string{
		// Base resources
		"dbProvider",
		"dbAppRole",
		"dbAppGrantSchema",
		"dbAppGrantTables",

		// Additional User: readonly_user
		"dbUser0Secret",
		"dbUser0Role",
		"dbUser0GrantSchema",
		"dbUser0GrantTables",

		// Additional User: owlpost
		"dbUser1Secret",
		"dbUser1Role",
		"dbUser1GrantSchema",
		"dbUser1GrantTables",

		// Replication
		"dbSlot0",
		"dbPublication0",

		// Replicas
		"dbReplica0",
		"dbReplica1",
	}

	for _, name := range expectedResources {
		if _, ok := output.Resources[name]; !ok {
			t.Errorf("expected resource '%s' not found", name)
		}
	}
}
