// Package loader provides functionality to load provisioners from YAML files.
package loader

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners"
	"gitlab.famapp.in/infra/score-pulumi/internal/provisioners/templateprov"
)

const DefaultSuffix = ".provisioners.yaml"

// LoadProvisioners loads a list of provisioners from raw YAML content.
func LoadProvisioners(raw []byte) ([]provisioners.Provisioner, error) {
	var intermediate []map[string]interface{}
	if err := yaml.NewDecoder(bytes.NewReader(raw)).Decode(&intermediate); err != nil {
		return nil, fmt.Errorf("failed to decode file: %w", err)
	}

	parsedProvisioners := make([]provisioners.Provisioner, 0, len(intermediate))
	for i, m := range intermediate {
		uri, _ := m["uri"].(string)
		parsedUri, err := url.Parse(uri)
		if err != nil {
			return nil, fmt.Errorf("%d: invalid uri '%s'", i, parsedUri)
		} else if parsedUri.Scheme == "" {
			return nil, fmt.Errorf("%d: missing uri scheme '%s'", i, parsedUri)
		}

		switch parsedUri.Scheme {
		case "template":
			if p, err := templateprov.Parse(m); err != nil {
				return nil, fmt.Errorf("%d: %s: failed to parse: %w", i, uri, err)
			} else {
				slog.Debug(fmt.Sprintf("Loaded provisioner %s", p.Uri()))
				parsedProvisioners = append(parsedProvisioners, p)
			}
		default:
			return nil, fmt.Errorf("%d: unsupported provisioner type '%s'", i, parsedUri.Scheme)
		}
	}
	return parsedProvisioners, nil
}

// LoadProvisionersFromDirectory loads all provisioners from files matching the suffix in the given directory.
func LoadProvisionersFromDirectory(path string, suffix string) ([]provisioners.Provisioner, error) {
	slog.Debug(fmt.Sprintf("Loading provisioners with suffix %s in directory '%s'", suffix, path))

	items, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	provisioners := make([]provisioners.Provisioner, 0)
	for _, item := range items {
		if !item.IsDir() && strings.HasSuffix(item.Name(), suffix) {
			raw, err := os.ReadFile(filepath.Join(path, item.Name()))
			if err != nil {
				return nil, fmt.Errorf("failed to read '%s': %w", item.Name(), err)
			}
			p, err := LoadProvisioners(raw)
			if err != nil {
				return nil, fmt.Errorf("failed to load '%s': %w", item.Name(), err)
			}
			provisioners = append(provisioners, p...)
		}
	}
	return provisioners, nil
}

// FindProvisioner finds the best matching provisioner for the given resource type and class.
// It prefers class-specific provisioners over generic ones.
func FindProvisioner(provisionerList []provisioners.Provisioner, resourceType, resourceClass string) provisioners.Provisioner {
	var genericMatch provisioners.Provisioner

	for _, p := range provisionerList {
		if p.Match(resourceType, resourceClass) {
			// If provisioner has a specific class and it matches, return immediately
			if p.Class() != "" && p.Class() == resourceClass {
				return p
			}
			// Otherwise, keep as fallback (generic match)
			if genericMatch == nil {
				genericMatch = p
			}
		}
	}
	return genericMatch
}
