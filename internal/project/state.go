// Package project manages the score-pulumi project state.
package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	// DefaultRelativeStateDirectory is the default directory name for score-pulumi state.
	DefaultRelativeStateDirectory = ".score-pulumi"
	// StateFileName is the name of the state file.
	StateFileName = "state.json"
)

// State represents the persistent state of a score-pulumi project.
type State struct {
	// PulumiProjectName is the name of the Pulumi project.
	PulumiProjectName string `json:"pulumiProjectName"`

	// Environment is the target environment (e.g., "uat", "prod").
	Environment string `json:"environment"`

	// Workloads contains the state for each workload.
	Workloads map[string]WorkloadState `json:"workloads"`

	// Resources contains the state for each provisioned resource.
	Resources map[string]ResourceState `json:"resources"`
}

// WorkloadState contains the state for a single workload.
type WorkloadState struct {
	// SourceFile is the path to the Score file.
	SourceFile string `json:"sourceFile"`
}

// ResourceState contains the state for a provisioned resource.
type ResourceState struct {
	// Type is the resource type.
	Type string `json:"type"`

	// Class is the optional resource class.
	Class string `json:"class,omitempty"`

	// ProvisionerUri is the URI of the provisioner used.
	ProvisionerUri string `json:"provisionerUri"`

	// Outputs contains the provisioner outputs.
	Outputs map[string]interface{} `json:"outputs,omitempty"`
}

// StateDirectory represents a score-pulumi state directory.
type StateDirectory struct {
	// Path is the path to the state directory.
	Path string

	// State is the current state.
	State State
}

// LoadStateDirectory loads the state directory from the given base path.
// Returns (nil, false, nil) if the directory does not exist.
func LoadStateDirectory(basePath string) (*StateDirectory, bool, error) {
	stateDirPath := filepath.Join(basePath, DefaultRelativeStateDirectory)
	stateFilePath := filepath.Join(stateDirPath, StateFileName)

	if _, err := os.Stat(stateDirPath); os.IsNotExist(err) {
		return nil, false, nil
	}

	data, err := os.ReadFile(stateFilePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Directory exists but no state file - return empty state
			return &StateDirectory{
				Path: stateDirPath,
				State: State{
					Workloads: make(map[string]WorkloadState),
					Resources: make(map[string]ResourceState),
				},
			}, true, nil
		}
		return nil, false, fmt.Errorf("failed to read state file: %w", err)
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, false, fmt.Errorf("failed to parse state file: %w", err)
	}

	if state.Workloads == nil {
		state.Workloads = make(map[string]WorkloadState)
	}
	if state.Resources == nil {
		state.Resources = make(map[string]ResourceState)
	}

	return &StateDirectory{
		Path:  stateDirPath,
		State: state,
	}, true, nil
}

// Persist saves the state to disk.
func (sd *StateDirectory) Persist() error {
	if err := os.MkdirAll(sd.Path, 0755); err != nil {
		return fmt.Errorf("failed to create state directory: %w", err)
	}

	data, err := json.MarshalIndent(sd.State, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal state: %w", err)
	}

	stateFilePath := filepath.Join(sd.Path, StateFileName)
	if err := os.WriteFile(stateFilePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write state file: %w", err)
	}

	return nil
}
