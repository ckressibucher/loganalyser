package pipeline

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

// PipelineConfig represents the TOML configuration structure
type PipelineConfig struct {
	Splitter StepConfig   `toml:"splitter"` // Required: the splitter configuration
	Steps    []StepConfig `toml:"steps"`    // Optional: processor steps that follow the splitter
}

// StepConfig represents a single step in the pipeline
type StepConfig struct {
	Type   string                 `toml:"type"`
	Name   string                 `toml:"name,omitempty"`
	Config map[string]interface{} `toml:"-"` // Will be populated manually
}

// LoadConfig loads a pipeline configuration from a TOML file
func LoadConfig(filePath string) (*PipelineConfig, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// First, unmarshal into a temporary structure to get the raw TOML data
	var rawConfig map[string]interface{}
	if err := toml.Unmarshal(data, &rawConfig); err != nil {
		return nil, fmt.Errorf("failed to parse TOML config: %w", err)
	}

	// Now unmarshal into the proper structure
	var config PipelineConfig
	if err := toml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse TOML config: %w", err)
	}

	// Extract remaining fields for splitter
	if splitterRaw, ok := rawConfig["splitter"].(map[string]interface{}); ok {
		config.Splitter.Config = make(map[string]interface{})
		for k, v := range splitterRaw {
			if k != "type" && k != "name" {
				config.Splitter.Config[k] = v
			}
		}
	}

	// Extract remaining fields for each step
	if stepsRaw, ok := rawConfig["steps"].([]interface{}); ok {
		for i, stepRaw := range stepsRaw {
			if stepMap, ok := stepRaw.(map[string]interface{}); ok && i < len(config.Steps) {
				config.Steps[i].Config = make(map[string]interface{})
				for k, v := range stepMap {
					if k != "type" && k != "name" {
						config.Steps[i].Config[k] = v
					}
				}
			}
		}
	}

	// Validate that splitter is present
	if config.Splitter.Type == "" {
		return nil, fmt.Errorf("splitter is required in pipeline configuration")
	}

	return &config, nil
}
