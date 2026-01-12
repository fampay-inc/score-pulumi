// Package provisioners defines the interface and types for resource provisioners.
package provisioners

// Provisioner is the interface that all resource provisioners must implement.
type Provisioner interface {
	// Uri returns the unique identifier for this provisioner.
	Uri() string

	// Type returns the resource type this provisioner handles (e.g., "postgres", "redis").
	Type() string

	// Class returns the optional class filter for this provisioner.
	// Returns empty string if it matches all classes.
	Class() string

	// Description returns a human-readable description of what this provisioner does.
	Description() string

	// Match returns true if this provisioner can handle the given resource type and class.
	Match(resourceType, resourceClass string) bool

	// Provision generates Pulumi resources for the given context.
	// Returns the generated resources as a map that can be merged into the Pulumi project.
	Provision(ctx *ProvisionContext) (*ProvisionOutput, error)
}

// ProvisionContext contains all the information needed to provision a resource.
type ProvisionContext struct {
	// ResourceId is the identifier of the resource being provisioned (e.g., "db").
	ResourceId string

	// ResourceType is the type of resource (e.g., "postgres").
	ResourceType string

	// ResourceClass is the optional class of the resource.
	ResourceClass string

	// ServiceName is the name of the workload/service from the Score metadata.
	ServiceName string

	// Environment is the target environment (e.g., "uat", "prod").
	Environment string

	// Params contains any parameters specified in the Score resource definition.
	Params map[string]interface{}

	// Metadata contains the resource metadata from the Score file.
	Metadata map[string]interface{}

	// Config contains configuration values that can be referenced.
	Config map[string]string
}

// ProvisionOutput contains the results of provisioning a resource.
type ProvisionOutput struct {
	// Resources is a map of resource name to resource definition for Pulumi.
	Resources map[string]interface{}

	// Outputs is a map of output name to output value/reference.
	Outputs map[string]interface{}

	// Configuration is a map of configuration keys that need to be defined.
	Configuration map[string]ConfigurationSpec
}

// ConfigurationSpec defines a configuration variable for Pulumi.
type ConfigurationSpec struct {
	Type        string `yaml:"type"`
	Description string `yaml:"description,omitempty"`
	Default     string `yaml:"default,omitempty"`
}
