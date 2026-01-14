// Package templateprov provides a template-based provisioner implementation.
package templateprov

import (
	"bytes"
	"fmt"
	"text/template"

	"github.com/Masterminds/sprig/v3"
	"gopkg.in/yaml.v3"

	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners"
)

// TemplateProvisioner implements provisioners.Provisioner using Go templates.
type TemplateProvisioner struct {
	uri               string
	resourceType      string
	resourceClass     string
	description       string
	resourcesTemplate *template.Template
	outputsTemplate   *template.Template
	expectedOutputs   []string
	configSchema      []ConfigSchemaItem
}

// ConfigSchemaItem defines a configuration variable requirement.
type ConfigSchemaItem struct {
	Name        string `yaml:"name"`
	Type        string `yaml:"type"`
	Description string `yaml:"description"`
	Optional    bool   `yaml:"optional"`
}

// Parse creates a TemplateProvisioner from a map parsed from YAML.
func Parse(m map[string]interface{}) (*TemplateProvisioner, error) {
	uri, _ := m["uri"].(string)
	if uri == "" {
		return nil, fmt.Errorf("missing 'uri' field")
	}

	resourceType, _ := m["type"].(string)
	if resourceType == "" {
		return nil, fmt.Errorf("missing 'type' field")
	}

	resourceClass, _ := m["class"].(string)
	description, _ := m["description"].(string)

	p := &TemplateProvisioner{
		uri:           uri,
		resourceType:  resourceType,
		resourceClass: resourceClass,
		description:   description,
	}

	// Parse resources template
	if resourcesTmpl, ok := m["resources"].(string); ok && resourcesTmpl != "" {
		tmpl, err := template.New("resources").Funcs(sprig.FuncMap()).Parse(resourcesTmpl)
		if err != nil {
			return nil, fmt.Errorf("failed to parse resources template: %w", err)
		}
		p.resourcesTemplate = tmpl
	}

	// Parse outputs template
	if outputsTmpl, ok := m["outputs"].(string); ok && outputsTmpl != "" {
		tmpl, err := template.New("outputs").Funcs(sprig.FuncMap()).Parse(outputsTmpl)
		if err != nil {
			return nil, fmt.Errorf("failed to parse outputs template: %w", err)
		}
		p.outputsTemplate = tmpl
	}

	// Parse expected outputs
	if eo, ok := m["expected_outputs"].([]interface{}); ok {
		for _, o := range eo {
			if s, ok := o.(string); ok {
				p.expectedOutputs = append(p.expectedOutputs, s)
			}
		}
	}

	// Parse config schema
	if cs, ok := m["config_schema"].([]interface{}); ok {
		for _, item := range cs {
			if itemMap, ok := item.(map[string]interface{}); ok {
				schemaItem := ConfigSchemaItem{
					Name:        getString(itemMap, "name"),
					Type:        getString(itemMap, "type"),
					Description: getString(itemMap, "description"),
					Optional:    getBool(itemMap, "optional"),
				}
				p.configSchema = append(p.configSchema, schemaItem)
			}
		}
	}

	return p, nil
}

func getString(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getBool(m map[string]interface{}, key string) bool {
	if v, ok := m[key].(bool); ok {
		return v
	}
	return false
}

// Uri implements provisioners.Provisioner.
func (p *TemplateProvisioner) Uri() string {
	return p.uri
}

// Type implements provisioners.Provisioner.
func (p *TemplateProvisioner) Type() string {
	return p.resourceType
}

// Class implements provisioners.Provisioner.
func (p *TemplateProvisioner) Class() string {
	return p.resourceClass
}

// Description implements provisioners.Provisioner.
func (p *TemplateProvisioner) Description() string {
	return p.description
}

// Match implements provisioners.Provisioner.
func (p *TemplateProvisioner) Match(resourceType, resourceClass string) bool {
	if p.resourceType != resourceType {
		return false
	}
	// If provisioner has a class filter, it must match
	if p.resourceClass != "" && p.resourceClass != resourceClass {
		return false
	}
	return true
}

// templateData is the data passed to templates during execution.
type templateData struct {
	ResourceId     string
	ResourcePrefix string
	ServiceName    string
	Environment    string
	Params         map[string]interface{}
	Metadata       map[string]interface{}
	Config         map[string]string
}

// Provision implements provisioners.Provisioner.
func (p *TemplateProvisioner) Provision(ctx *provisioners.ProvisionContext) (*provisioners.ProvisionOutput, error) {
	/**
	* Used to provide data to the template. 
	* The values within the template for these variables are subsituted with the values from the context.
	*/
	data := templateData{
		ResourceId:     ctx.ResourceId,
		ResourcePrefix: ctx.ResourceId, // TODO(yogesh) Check if this needs to be different than resourceId
		ServiceName:    ctx.ServiceName,
		Environment:    ctx.Environment,
		Params:         ctx.Params,
		Metadata:       ctx.Metadata,
		Config:         ctx.Config,
	}

	output := &provisioners.ProvisionOutput{
		Resources:     make(map[string]interface{}),
		Outputs:       make(map[string]interface{}),
		Configuration: make(map[string]provisioners.ConfigurationSpec),
	}

	// Add configuration requirements from schema
	for _, item := range p.configSchema {
		output.Configuration[item.Name] = provisioners.ConfigurationSpec{
			Type:        item.Type,
			Description: item.Description,
		}
	}

	// Execute resources template
	if p.resourcesTemplate != nil {
		var buf bytes.Buffer
		if err := p.resourcesTemplate.Execute(&buf, data); err != nil {
			return nil, fmt.Errorf("failed to execute resources template: %w", err)
		}

		var resources map[string]interface{}
		if err := yaml.Unmarshal(buf.Bytes(), &resources); err != nil {
			return nil, fmt.Errorf("failed to parse resources output: %w", err)
		}
		output.Resources = resources
	}

	// Execute outputs template
	if p.outputsTemplate != nil {
		var buf bytes.Buffer
		if err := p.outputsTemplate.Execute(&buf, data); err != nil {
			return nil, fmt.Errorf("failed to execute outputs template: %w", err)
		}

		var outputs map[string]interface{}
		if err := yaml.Unmarshal(buf.Bytes(), &outputs); err != nil {
			return nil, fmt.Errorf("failed to parse outputs: %w", err)
		}
		output.Outputs = outputs
	}

	return output, nil
}
