package parsers

import (
	"github.com/ckressibucher/loganalyser/internal/types"
	"testing"
)

func TestJSONParser(t *testing.T) {
	parser, err := NewJSONParser(map[string]interface{}{})
	if err != nil {
		t.Fatalf("Failed to create JSON parser: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("line", types.FieldTypeString, `{"timestamp":"2025-01-01T00:00:00Z","level":"INFO","message":"test"}`)
	input <- record
	close(input)

	// Process
	output := parser.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	result := results[0]
	timestamp, exists := result.GetString("timestamp")
	if !exists {
		t.Fatal("Field 'timestamp' should exist")
	}
	if timestamp != "2025-01-01T00:00:00Z" {
		t.Errorf("Expected '2025-01-01T00:00:00Z', got '%s'", timestamp)
	}

	level, _ := result.GetString("level")
	if level != "INFO" {
		t.Errorf("Expected 'INFO', got '%s'", level)
	}
}

func TestJSONParserInvalidJSON(t *testing.T) {
	parser, err := NewJSONParser(map[string]interface{}{})
	if err != nil {
		t.Fatalf("Failed to create JSON parser: %v", err)
	}

	// Create input stream with invalid JSON
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("line", types.FieldTypeString, `{invalid json}`)
	input <- record
	close(input)

	// Process
	output := parser.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	// Invalid JSON should be skipped
	if len(results) != 0 {
		t.Errorf("Expected 0 records for invalid JSON, got %d", len(results))
	}
}
