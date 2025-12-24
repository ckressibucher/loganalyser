package filters

import (
	"github.com/ckressibucher/loganalyser/internal/types"
	"testing"
)

func TestFieldMatchFilterEquals(t *testing.T) {
	filter, err := NewFieldMatchFilter(map[string]interface{}{
		"field_name": "status",
		"operator":   "equals",
		"value":      "200",
	})
	if err != nil {
		t.Fatalf("Failed to create filter: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 2)

	record1 := types.NewRecord()
	record1.AddField("status", types.FieldTypeString, "200")
	input <- record1

	record2 := types.NewRecord()
	record2.AddField("status", types.FieldTypeString, "404")
	input <- record2

	close(input)

	// Process
	output := filter.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	status, _ := results[0].GetString("status")
	if status != "200" {
		t.Errorf("Expected '200', got '%s'", status)
	}
}

func TestFieldMatchFilterContains(t *testing.T) {
	filter, err := NewFieldMatchFilter(map[string]interface{}{
		"field_name": "message",
		"operator":   "contains",
		"value":      "error",
	})
	if err != nil {
		t.Fatalf("Failed to create filter: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 2)

	record1 := types.NewRecord()
	record1.AddField("message", types.FieldTypeString, "An error occurred")
	input <- record1

	record2 := types.NewRecord()
	record2.AddField("message", types.FieldTypeString, "Success")
	input <- record2

	close(input)

	// Process
	output := filter.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}
}
