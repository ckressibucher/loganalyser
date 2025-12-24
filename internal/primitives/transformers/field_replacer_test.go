package transformers

import (
	"github.com/ckressibucher/loganalyser/internal/types"
	"testing"
)

func TestFieldReplacerBasic(t *testing.T) {
	replacer, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "pause_time_ms",
		"needle":            ",",
		"replacement_value": ".",
	})
	if err != nil {
		t.Fatalf("Failed to create field replacer: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("pause_time_ms", types.FieldTypeString, "29,531")
	input <- record
	close(input)

	// Process
	output := replacer.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	value, exists := results[0].GetString("pause_time_ms")
	if !exists {
		t.Fatal("Field 'pause_time_ms' should exist")
	}
	if value != "29.531" {
		t.Errorf("Expected '29.531', got '%s'", value)
	}
}

func TestFieldReplacerMultipleOccurrences(t *testing.T) {
	replacer, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "message",
		"needle":            " ",
		"replacement_value": "_",
	})
	if err != nil {
		t.Fatalf("Failed to create field replacer: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("message", types.FieldTypeString, "hello world test")
	input <- record
	close(input)

	// Process
	output := replacer.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	value, _ := results[0].GetString("message")
	if value != "hello_world_test" {
		t.Errorf("Expected 'hello_world_test', got '%s'", value)
	}
}

func TestFieldReplacerFieldDoesNotExist(t *testing.T) {
	replacer, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "nonexistent",
		"needle":            ",",
		"replacement_value": ".",
	})
	if err != nil {
		t.Fatalf("Failed to create field replacer: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("other_field", types.FieldTypeString, "value")
	input <- record
	close(input)

	// Process
	output := replacer.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	// Record should pass through unchanged
	otherValue, exists := results[0].GetString("other_field")
	if !exists {
		t.Fatal("Field 'other_field' should still exist")
	}
	if otherValue != "value" {
		t.Errorf("Expected 'value', got '%s'", otherValue)
	}
}

func TestFieldReplacerEmptyReplacement(t *testing.T) {
	replacer, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "message",
		"needle":            " ",
		"replacement_value": "",
	})
	if err != nil {
		t.Fatalf("Failed to create field replacer: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("message", types.FieldTypeString, "hello world")
	input <- record
	close(input)

	// Process
	output := replacer.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	value, _ := results[0].GetString("message")
	if value != "helloworld" {
		t.Errorf("Expected 'helloworld', got '%s'", value)
	}
}

func TestFieldReplacerPreservesOtherFields(t *testing.T) {
	replacer, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "pause_time_ms",
		"needle":            ",",
		"replacement_value": ".",
	})
	if err != nil {
		t.Fatalf("Failed to create field replacer: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("timestamp", types.FieldTypeString, "2025-01-01")
	record.AddField("pause_time_ms", types.FieldTypeString, "29,531")
	record.AddField("gc_sequence", types.FieldTypeInt, 0)
	input <- record
	close(input)

	// Process
	output := replacer.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	result := results[0]

	// Check modified field
	pauseTime, _ := result.GetString("pause_time_ms")
	if pauseTime != "29.531" {
		t.Errorf("Expected '29.531', got '%s'", pauseTime)
	}

	// Check other fields are preserved
	timestamp, _ := result.GetString("timestamp")
	if timestamp != "2025-01-01" {
		t.Errorf("Expected '2025-01-01', got '%s'", timestamp)
	}

	gcSeq, _ := result.GetInt("gc_sequence")
	if gcSeq != 0 {
		t.Errorf("Expected 0, got %d", gcSeq)
	}
}

func TestFieldReplacerMultipleRecords(t *testing.T) {
	replacer, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "value",
		"needle":            "x",
		"replacement_value": "y",
	})
	if err != nil {
		t.Fatalf("Failed to create field replacer: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 3)

	record1 := types.NewRecord()
	record1.AddField("value", types.FieldTypeString, "axb")
	input <- record1

	record2 := types.NewRecord()
	record2.AddField("value", types.FieldTypeString, "cxd")
	input <- record2

	record3 := types.NewRecord()
	record3.AddField("value", types.FieldTypeString, "exf")
	input <- record3

	close(input)

	// Process
	output := replacer.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 3 {
		t.Fatalf("Expected 3 records, got %d", len(results))
	}

	value1, _ := results[0].GetString("value")
	if value1 != "ayb" {
		t.Errorf("Expected 'ayb', got '%s'", value1)
	}

	value2, _ := results[1].GetString("value")
	if value2 != "cyd" {
		t.Errorf("Expected 'cyd', got '%s'", value2)
	}

	value3, _ := results[2].GetString("value")
	if value3 != "eyf" {
		t.Errorf("Expected 'eyf', got '%s'", value3)
	}
}

func TestFieldReplacerNoMatch(t *testing.T) {
	replacer, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "message",
		"needle":            "z",
		"replacement_value": "y",
	})
	if err != nil {
		t.Fatalf("Failed to create field replacer: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("message", types.FieldTypeString, "hello world")
	input <- record
	close(input)

	// Process
	output := replacer.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	// Value should remain unchanged if needle not found
	value, _ := results[0].GetString("message")
	if value != "hello world" {
		t.Errorf("Expected 'hello world', got '%s'", value)
	}
}

func TestFieldReplacerPreservesFieldType(t *testing.T) {
	replacer, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "value",
		"needle":            ",",
		"replacement_value": ".",
	})
	if err != nil {
		t.Fatalf("Failed to create field replacer: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("value", types.FieldTypeString, "29,531")
	input <- record
	close(input)

	// Process
	output := replacer.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	// Check that field type is preserved
	field, exists := results[0].GetField("value")
	if !exists {
		t.Fatal("Field 'value' should exist")
	}
	if field.Type != types.FieldTypeString {
		t.Errorf("Expected FieldTypeString, got %v", field.Type)
	}
}

// Configuration error tests

func TestFieldReplacerMissingFieldName(t *testing.T) {
	_, err := NewFieldReplacer(map[string]interface{}{
		"needle":            ",",
		"replacement_value": ".",
	})
	if err == nil {
		t.Fatal("Expected error for missing field_name")
	}
}

func TestFieldReplacerMissingNeedle(t *testing.T) {
	_, err := NewFieldReplacer(map[string]interface{}{
		"field_name":        "value",
		"replacement_value": ".",
	})
	if err == nil {
		t.Fatal("Expected error for missing needle")
	}
}

func TestFieldReplacerMissingReplacementValue(t *testing.T) {
	_, err := NewFieldReplacer(map[string]interface{}{
		"field_name": "value",
		"needle":     ",",
	})
	if err == nil {
		t.Fatal("Expected error for missing replacement_value")
	}
}
