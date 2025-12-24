package aggregators

import (
	"github.com/ckressibucher/loganalyser/internal/types"
	"math"
	"testing"
)

func TestStatsAggregator(t *testing.T) {
	agg, err := NewStatsAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create stats aggregator: %v", err)
	}

	// Create input stream with known values: [10, 20, 30, 40, 50]
	// Mean = 30, Stddev ≈ 15.81 (sample), Min = 10, Max = 50
	input := make(chan *types.Record, 5)

	values := []float64{10, 20, 30, 40, 50}
	for _, v := range values {
		record := types.NewRecord()
		record.AddField("value", types.FieldTypeFloat, v)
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

	result := results[0]

	// Check average
	avg, exists := result.GetFloat("average")
	if !exists {
		t.Fatal("Field 'average' should exist")
	}
	expectedAvg := 30.0
	if math.Abs(avg-expectedAvg) > 0.001 {
		t.Errorf("Expected average %f, got %f", expectedAvg, avg)
	}

	// Check stddev (sample stddev)
	stddev, exists := result.GetFloat("stddev")
	if !exists {
		t.Fatal("Field 'stddev' should exist")
	}
	// Sample stddev for [10,20,30,40,50] = sqrt(sum((x-30)^2)/4) = sqrt(1000/4) = sqrt(250) ≈ 15.811
	expectedStddev := math.Sqrt(250.0)
	if math.Abs(stddev-expectedStddev) > 0.01 {
		t.Errorf("Expected stddev %f, got %f", expectedStddev, stddev)
	}

	// Check min
	min, exists := result.GetFloat("min")
	if !exists {
		t.Fatal("Field 'min' should exist")
	}
	if min != 10.0 {
		t.Errorf("Expected min 10.0, got %f", min)
	}

	// Check max
	max, exists := result.GetFloat("max")
	if !exists {
		t.Fatal("Field 'max' should exist")
	}
	if max != 50.0 {
		t.Errorf("Expected max 50.0, got %f", max)
	}
}

func TestStatsAggregatorWithGroupBy(t *testing.T) {
	agg, err := NewStatsAggregator(map[string]interface{}{
		"field_name": "value",
		"group_by":   []interface{}{"category"},
	})
	if err != nil {
		t.Fatalf("Failed to create stats aggregator: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 4)

	// Group A: [10, 20] - mean=15, stddev≈7.07, min=10, max=20
	record1 := types.NewRecord()
	record1.AddField("category", types.FieldTypeString, "A")
	record1.AddField("value", types.FieldTypeFloat, 10.0)
	input <- record1

	record2 := types.NewRecord()
	record2.AddField("category", types.FieldTypeString, "A")
	record2.AddField("value", types.FieldTypeFloat, 20.0)
	input <- record2

	// Group B: [30, 40] - mean=35, stddev≈7.07, min=30, max=40
	record3 := types.NewRecord()
	record3.AddField("category", types.FieldTypeString, "B")
	record3.AddField("value", types.FieldTypeFloat, 30.0)
	input <- record3

	record4 := types.NewRecord()
	record4.AddField("category", types.FieldTypeString, "B")
	record4.AddField("value", types.FieldTypeFloat, 40.0)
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

	// Check results
	for _, result := range results {
		category, _ := result.GetString("category")
		avg, _ := result.GetFloat("average")
		min, _ := result.GetFloat("min")
		max, _ := result.GetFloat("max")

		if category == "A" {
			if math.Abs(avg-15.0) > 0.001 {
				t.Errorf("Expected average 15.0 for category A, got %f", avg)
			}
			if min != 10.0 {
				t.Errorf("Expected min 10.0 for category A, got %f", min)
			}
			if max != 20.0 {
				t.Errorf("Expected max 20.0 for category A, got %f", max)
			}
		} else if category == "B" {
			if math.Abs(avg-35.0) > 0.001 {
				t.Errorf("Expected average 35.0 for category B, got %f", avg)
			}
			if min != 30.0 {
				t.Errorf("Expected min 30.0 for category B, got %f", min)
			}
			if max != 40.0 {
				t.Errorf("Expected max 40.0 for category B, got %f", max)
			}
		}
	}
}

func TestStatsAggregatorSingleValue(t *testing.T) {
	agg, err := NewStatsAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create stats aggregator: %v", err)
	}

	// Single value
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("value", types.FieldTypeFloat, 42.0)
	input <- record
	close(input)

	output := agg.Process(input)

	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	result := results[0]
	avg, _ := result.GetFloat("average")
	stddev, _ := result.GetFloat("stddev")
	min, _ := result.GetFloat("min")
	max, _ := result.GetFloat("max")

	if avg != 42.0 {
		t.Errorf("Expected average 42.0, got %f", avg)
	}
	if stddev != 0.0 {
		t.Errorf("Expected stddev 0.0 for single value, got %f", stddev)
	}
	if min != 42.0 {
		t.Errorf("Expected min 42.0, got %f", min)
	}
	if max != 42.0 {
		t.Errorf("Expected max 42.0, got %f", max)
	}
}

func TestStatsAggregatorWithIntValues(t *testing.T) {
	agg, err := NewStatsAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create stats aggregator: %v", err)
	}

	// Test with int values
	input := make(chan *types.Record, 3)
	for i := 1; i <= 3; i++ {
		record := types.NewRecord()
		record.AddField("value", types.FieldTypeInt, int64(i))
		input <- record
	}
	close(input)

	output := agg.Process(input)

	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}

	result := results[0]
	avg, _ := result.GetFloat("average")
	if math.Abs(avg-2.0) > 0.001 {
		t.Errorf("Expected average 2.0, got %f", avg)
	}
}

func TestStatsAggregatorMissingField(t *testing.T) {
	agg, err := NewStatsAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create stats aggregator: %v", err)
	}

	// Records without the field should be skipped
	input := make(chan *types.Record, 2)
	record1 := types.NewRecord()
	record1.AddField("other", types.FieldTypeString, "test")
	input <- record1

	record2 := types.NewRecord()
	record2.AddField("value", types.FieldTypeFloat, 10.0)
	input <- record2
	close(input)

	output := agg.Process(input)

	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	// Should have one result from the record with the field
	if len(results) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(results))
	}
}

func TestStatsAggregatorEmptyInput(t *testing.T) {
	agg, err := NewStatsAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create stats aggregator: %v", err)
	}

	input := make(chan *types.Record)
	close(input)

	output := agg.Process(input)

	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 0 {
		t.Fatalf("Expected 0 records, got %d", len(results))
	}
}

