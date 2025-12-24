package pipeline

import (
	"strings"
	"testing"
)

func TestExecutorWithLineSplitterAndJSONParser(t *testing.T) {
	// Create test input
	input := strings.NewReader(`{"timestamp":"2025-01-01T00:00:00Z","level":"INFO","message":"test1"}
{"timestamp":"2025-01-01T00:00:01Z","level":"ERROR","message":"test2"}`)

	// Create config
	config := &PipelineConfig{
		Splitter: StepConfig{
			Type:   "line_splitter",
			Config: map[string]interface{}{},
		},
		Steps: []StepConfig{
			{
				Type:   "json_parser",
				Config: map[string]interface{}{},
			},
		},
	}

	// Create registries
	splitterRegistry := NewSplitterRegistry()
	processorRegistry := NewRegistry()

	// Register primitives
	RegisterAllSplitters(splitterRegistry)
	RegisterAllPrimitives(processorRegistry)

	// Create executor
	executor := NewExecutor(splitterRegistry, processorRegistry)

	// Execute pipeline
	err := executor.Execute(config, input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
}

func TestExecutorWithBlankLineSplitterAndKeyValueParser(t *testing.T) {
	// Create test input (journalctl export format)
	input := strings.NewReader(`KEY1=value1
KEY2=value2

KEY3=value3
KEY4=value4`)

	// Create config
	config := &PipelineConfig{
		Splitter: StepConfig{
			Type:   "blank_line_splitter",
			Config: map[string]interface{}{},
		},
		Steps: []StepConfig{
			{
				Type:   "keyvalue_parser",
				Config: map[string]interface{}{},
			},
		},
	}

	// Create registries
	splitterRegistry := NewSplitterRegistry()
	processorRegistry := NewRegistry()

	// Register primitives
	RegisterAllSplitters(splitterRegistry)
	RegisterAllPrimitives(processorRegistry)

	// Create executor
	executor := NewExecutor(splitterRegistry, processorRegistry)

	// Execute pipeline
	err := executor.Execute(config, input)
	if err != nil {
		t.Fatalf("Execute failed: %v", err)
	}
}
