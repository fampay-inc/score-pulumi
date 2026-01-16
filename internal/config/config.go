package config

import (
	_ "embed"
	"fmt"
	
	"gopkg.in/yaml.v3"
)

//go:embed defaults.yaml
var defaultsYaml []byte

// GetDefaults returns the default configuration for the given environment.
func GetDefaults(env string) (map[string]string, error) {
	var allDefaults map[string]map[string]string
	if err := yaml.Unmarshal(defaultsYaml, &allDefaults); err != nil {
		return nil, fmt.Errorf("failed to parse defaults.yaml: %w", err)
	}

	if defaults, ok := allDefaults[env]; ok {
		return defaults, nil
	}
	
	return make(map[string]string), nil
}
