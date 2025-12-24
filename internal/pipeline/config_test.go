package pipeline

import (
	"fmt"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestLoadConfigWithFieldMatch(t *testing.T) {
	configContent := `splitter = { type = "line_splitter" }

[[steps]]
type = "field_match"
field_name = "line"
operator = "equals"
value = "test"
`

	config, err := LoadConfigFromBytes([]byte(configContent))
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(config.Steps) != 1 {
		t.Fatalf("Expected 1 step, got %d", len(config.Steps))
	}

	step := config.Steps[0]
	if step.Type != "field_match" {
		t.Errorf("Expected type 'field_match', got '%s'", step.Type)
	}

	// Check if Config map has the expected fields
	if step.Config == nil {
		t.Fatal("Config map is nil")
	}

	if len(step.Config) == 0 {
		t.Error("Config map is empty - ,remain tag is not working")
		t.Logf("Step: %+v", step)
	}

	// Check for field_name
	fieldName, exists := step.Config["field_name"]
	if !exists {
		t.Error("field_name not found in Config map")
		t.Logf("Config keys: %v", getConfigKeys(step.Config))
	} else {
		if fieldName != "line" {
			t.Errorf("Expected field_name='line', got '%v'", fieldName)
		}
	}

	// Check for operator
	operator, exists := step.Config["operator"]
	if !exists {
		t.Error("operator not found in Config map")
	} else {
		if operator != "equals" {
			t.Errorf("Expected operator='equals', got '%v'", operator)
		}
	}

	// Check for value
	value, exists := step.Config["value"]
	if !exists {
		t.Error("value not found in Config map")
	} else {
		if value != "test" {
			t.Errorf("Expected value='test', got '%v'", value)
		}
	}
}

func TestLoadConfigWithRegexParser(t *testing.T) {
	configContent := `splitter = { type = "line_splitter" }

[[steps]]
type = "regex_parser"
pattern = '^(\d+\.\d+\.\d+\.\d+)'
field_names = ["ip"]
`

	config, err := LoadConfigFromBytes([]byte(configContent))
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(config.Steps) != 1 {
		t.Fatalf("Expected 1 step, got %d", len(config.Steps))
	}

	step := config.Steps[0]
	if step.Type != "regex_parser" {
		t.Errorf("Expected type 'regex_parser', got '%s'", step.Type)
	}

	if step.Config == nil {
		t.Fatal("Config map is nil")
	}

	// Check for pattern
	pattern, exists := step.Config["pattern"]
	if !exists {
		t.Error("pattern not found in Config map")
		t.Logf("Config keys: %v", getConfigKeys(step.Config))
	} else {
		expectedPattern := `^(\d+\.\d+\.\d+\.\d+)`
		if pattern != expectedPattern {
			t.Errorf("Expected pattern='%s', got '%v'", expectedPattern, pattern)
		}
	}

	// Check for field_names (should be an array)
	fieldNames, exists := step.Config["field_names"]
	if !exists {
		t.Error("field_names not found in Config map")
		t.Logf("Config: %+v", step.Config)
	} else {
		t.Logf("field_names type: %T, value: %v", fieldNames, fieldNames)
	}
}

func TestLoadConfigWithMultipleSteps(t *testing.T) {
	configContent := `splitter = { type = "line_splitter" }

[[steps]]
type = "json_parser"

[[steps]]
type = "field_match"
field_name = "level"
operator = "equals"
value = "ERROR"

[[steps]]
type = "count"
`

	config, err := LoadConfigFromBytes([]byte(configContent))
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(config.Steps) != 3 {
		t.Fatalf("Expected 3 steps, got %d", len(config.Steps))
	}

	// Check first step (json_parser - should have empty config)
	if config.Steps[0].Type != "json_parser" {
		t.Errorf("Step 0: Expected type 'json_parser', got '%s'", config.Steps[0].Type)
	}

	// Check second step (field_match)
	if config.Steps[1].Type != "field_match" {
		t.Errorf("Step 1: Expected type 'field_match', got '%s'", config.Steps[1].Type)
	}
	if config.Steps[1].Config == nil {
		t.Fatal("Step 1: Config map is nil")
	}
	if len(config.Steps[1].Config) == 0 {
		t.Error("Step 1: Config map is empty")
		t.Logf("Step 1: %+v", config.Steps[1])
	}

	// Check third step (count)
	if config.Steps[2].Type != "count" {
		t.Errorf("Step 2: Expected type 'count', got '%s'", config.Steps[2].Type)
	}
}

// Helper function to get keys from config map for debugging
func getConfigKeys(m map[string]interface{}) []string {
	if m == nil {
		return []string{"<nil>"}
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// LoadConfigFromBytes is a helper for testing
func LoadConfigFromBytes(data []byte) (*PipelineConfig, error) {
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
