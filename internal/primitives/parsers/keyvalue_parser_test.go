package parsers

import (
	"github.com/ckressibucher/loganalyser/internal/types"
	"testing"
)

func TestKeyValueParser(t *testing.T) {
	parser, err := NewKeyValueParser(map[string]interface{}{})
	if err != nil {
		t.Fatalf("Failed to create key-value parser: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("block", types.FieldTypeString, "KEY1=value1\nKEY2=value2\nKEY3=value3")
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
	val1, exists := result.GetString("KEY1")
	if !exists {
		t.Fatal("Field 'KEY1' should exist")
	}
	if val1 != "value1" {
		t.Errorf("Expected 'value1', got '%s'", val1)
	}

	val2, _ := result.GetString("KEY2")
	if val2 != "value2" {
		t.Errorf("Expected 'value2', got '%s'", val2)
	}
}
