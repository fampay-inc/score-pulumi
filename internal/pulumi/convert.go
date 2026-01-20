// Package pulumi provides functionality to convert Score specifications to Pulumi YAML.
package pulumi

import (
	"fmt"

	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners"
)

// Project represents a Pulumi YAML project.
type Project struct {
	Name          string                       `yaml:"name"`
	Runtime       string                       `yaml:"runtime"`
	Description   string                       `yaml:"description,omitempty"`
	Variables     map[string]interface{}       `yaml:"variables,omitempty"`
	Configuration map[string]ConfigurationSpec `yaml:"config,omitempty"`
	Resources     map[string]interface{}       `yaml:"resources,omitempty"`
	Outputs       map[string]interface{}       `yaml:"outputs,omitempty"`
}

// ConfigurationSpec defines a Pulumi configuration variable.
type ConfigurationSpec struct {
	Type        string `yaml:"type"`
	Description string `yaml:"description,omitempty"`
	Default     string `yaml:"default,omitempty"`
}

// NewProject creates a new Pulumi project with the given name.
func NewProject(name, description string) *Project {
	return &Project{
		Name:          name,
		Runtime:       "yaml",
		Description:   description,
		Variables:     make(map[string]interface{}),
		Configuration: make(map[string]ConfigurationSpec),
		Resources:     make(map[string]interface{}),
		Outputs:       make(map[string]interface{}),
	}
}

// ConvertContext contains the context for converting a Score file to Pulumi.
type ConvertContext struct {
	// ServiceName is the name from the Score metadata.
	ServiceName string

	// Environment is the target environment.
	Environment string

	// Resources is the map of resource ID to resource definition from the Score file.
	Resources map[string]ResourceSpec

	// Provisioners is the list of available provisioners.
	Provisioners []provisioners.Provisioner
}

// ResourceSpec represents a resource from the Score file.
type ResourceSpec struct {
	Type   string                 `yaml:"type"`
	Class  string                 `yaml:"class,omitempty"`
	Params map[string]interface{} `yaml:"params,omitempty"`
}

// Convert converts a Score specification to a Pulumi project.
func Convert(ctx *ConvertContext) (*Project, error) {
	project := NewProject(ctx.ServiceName, fmt.Sprintf("%s resources", ctx.ServiceName))

	// Add standard variables
	project.Variables["serviceName"] = ctx.ServiceName
	project.Variables["accountId"] = map[string]interface{}{
		"fn::invoke": map[string]interface{}{
			"function": "aws:getCallerIdentity",
			"return":   "accountId",
		},
	}
	project.Variables["tags"] = map[string]interface{}{
		"Name":          "${serviceName}",
		"cost-center":   "${serviceName}",
		"business-unit": "Product",
	}

	// 1. Inject default resource if missing
	defaultResID := "default"
	if _, exists := ctx.Resources[defaultResID]; !exists {
		ctx.Resources[defaultResID] = ResourceSpec{Type: "default"}
	}

	// 2. Identify resources to process (default first)
	var orderedResources []string
	orderedResources = append(orderedResources, defaultResID)
	for resID := range ctx.Resources {
		if resID != defaultResID {
			orderedResources = append(orderedResources, resID)
		}
	}

	// Shared configuration from default provisioner outputs
	sharedConfig := make(map[string]string)

	// Process each resource
	for _, resourceId := range orderedResources {
		resourceSpec := ctx.Resources[resourceId]

		// Find a matching provisioner
		var matchedProvisioner provisioners.Provisioner
		for _, p := range ctx.Provisioners {
			if p.Match(resourceSpec.Type, resourceSpec.Class) {
				matchedProvisioner = p
				break
			}
		}

		if matchedProvisioner == nil {
			return nil, fmt.Errorf("no provisioner found for resource '%s' of type '%s'", resourceId, resourceSpec.Type)
		}

		// Create provision context
		provCtx := &provisioners.ProvisionContext{
			ResourceId:    resourceId,
			ResourceType:  resourceSpec.Type,
			ResourceClass: resourceSpec.Class,
			ServiceName:   ctx.ServiceName,
			Environment:   ctx.Environment,
			Params:        resourceSpec.Params,
			Metadata:      make(map[string]interface{}),
			Config:        make(map[string]string),
		}

		// Inject shared config
		for k, v := range sharedConfig {
			provCtx.Config[k] = v
		}

		// Provision the resource
		output, err := matchedProvisioner.Provision(provCtx)
		if err != nil {
			return nil, fmt.Errorf("failed to provision resource '%s': %w", resourceId, err)
		}

		// If this is the default provisioner, capture outputs for shared config
		if resourceId == defaultResID {
			for k, v := range output.Outputs {
				// Convert output value to string
				// In Pulumi YAML generation, values are typically strings or string-compatible
				sharedConfig[k] = fmt.Sprintf("%v", v)
			}
		}

		// Merge resources
		for name, resource := range output.Resources {
			if _, exists := project.Resources[name]; exists {
				return nil, fmt.Errorf("duplicate resource name '%s'", name)
			}
			project.Resources[name] = resource
		}

		// Merge configuration
		for name, spec := range output.Configuration {
			if _, exists := project.Configuration[name]; !exists {
				project.Configuration[name] = ConfigurationSpec{
					Type:        spec.Type,
					Description: spec.Description,
					Default:     spec.Default,
				}
			}
		}

		// Merge outputs
		for name, value := range output.Outputs {
			if _, exists := project.Outputs[name]; exists {
				return nil, fmt.Errorf("duplicate output name '%s'", name)
			}
			project.Outputs[name] = value
		}
	}

	return project, nil
}
