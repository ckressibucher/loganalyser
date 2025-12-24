package aggregators

import (
	"github.com/ckressibucher/loganalyser/internal/types"
	"testing"
)

func TestCountAggregator(t *testing.T) {
	agg, err := NewCountAggregator(map[string]interface{}{})
	if err != nil {
		t.Fatalf("Failed to create count aggregator: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 3)

	for i := 0; i < 3; i++ {
		record := types.NewRecord()
		input <- record
	}
	close(input)

	// Process
	output := agg.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	count, exists := results[0].GetInt("count")
	if !exists {
		t.Fatal("Field 'count' should exist")
	}
	if count != 3 {
		t.Errorf("Expected count 3, got %d", count)
	}
}

func TestCountAggregatorWithGroupBy(t *testing.T) {
	agg, err := NewCountAggregator(map[string]interface{}{
		"group_by": []interface{}{"status"},
	})
	if err != nil {
		t.Fatalf("Failed to create count aggregator: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 4)

	record1 := types.NewRecord()
	record1.AddField("status", types.FieldTypeString, "200")
	input <- record1

	record2 := types.NewRecord()
	record2.AddField("status", types.FieldTypeString, "200")
	input <- record2

	record3 := types.NewRecord()
	record3.AddField("status", types.FieldTypeString, "404")
	input <- record3

	record4 := types.NewRecord()
	record4.AddField("status", types.FieldTypeString, "404")
	input <- record4

	close(input)

	// Process
	output := agg.Process(input)

	// Collect results
	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 records, got %d", len(results))
	}

	// Check counts
	for _, result := range results {
		status, _ := result.GetString("status")
		count, _ := result.GetInt("count")
		if status == "200" && count != 2 {
			t.Errorf("Expected count 2 for status 200, got %d", count)
		}
		if status == "404" && count != 2 {
			t.Errorf("Expected count 2 for status 404, got %d", count)
		}
	}
}
