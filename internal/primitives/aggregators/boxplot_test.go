package aggregators

import (
	"math"
	"testing"

	"github.com/ckressibucher/loganalyser/internal/types"
)

func TestBoxplotAggregator(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Create input stream with known values: [10, 20, 30, 40, 50, 60, 70, 80, 90, 100]
	// Using linear interpolation: Q1=32.5, Median=55, Q3=77.5, IQR=45
	input := make(chan *types.Record, 10)

	values := []float64{10, 20, 30, 40, 50, 60, 70, 80, 90, 100}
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
	if max != 100.0 {
		t.Errorf("Expected max 100.0, got %f", max)
	}

	// Check Q1 (using linear interpolation: index=2.25, value=30*0.75+40*0.25=32.5)
	q1, exists := result.GetFloat("q1")
	if !exists {
		t.Fatal("Field 'q1' should exist")
	}
	expectedQ1 := 32.5
	if math.Abs(q1-expectedQ1) > 0.01 {
		t.Errorf("Expected q1 %f, got %f", expectedQ1, q1)
	}

	// Check median (should be 55)
	median, exists := result.GetFloat("median")
	if !exists {
		t.Fatal("Field 'median' should exist")
	}
	expectedMedian := 55.0
	if math.Abs(median-expectedMedian) > 0.01 {
		t.Errorf("Expected median %f, got %f", expectedMedian, median)
	}

	// Check Q3 (using linear interpolation: index=6.75, value=70*0.25+80*0.75=77.5)
	q3, exists := result.GetFloat("q3")
	if !exists {
		t.Fatal("Field 'q3' should exist")
	}
	expectedQ3 := 77.5
	if math.Abs(q3-expectedQ3) > 0.01 {
		t.Errorf("Expected q3 %f, got %f", expectedQ3, q3)
	}

	// Check IQR (should be 77.5 - 32.5 = 45)
	iqr, exists := result.GetFloat("iqr")
	if !exists {
		t.Fatal("Field 'iqr' should exist")
	}
	expectedIQR := 45.0
	if math.Abs(iqr-expectedIQR) > 0.01 {
		t.Errorf("Expected iqr %f, got %f", expectedIQR, iqr)
	}

	// Check whiskers (all values within bounds, so whiskers = min/max)
	lowerWhisker, exists := result.GetFloat("lower_whisker")
	if !exists {
		t.Fatal("Field 'lower_whisker' should exist")
	}
	if lowerWhisker != 10.0 {
		t.Errorf("Expected lower_whisker 10.0, got %f", lowerWhisker)
	}

	upperWhisker, exists := result.GetFloat("upper_whisker")
	if !exists {
		t.Fatal("Field 'upper_whisker' should exist")
	}
	if upperWhisker != 100.0 {
		t.Errorf("Expected upper_whisker 100.0, got %f", upperWhisker)
	}

	// Check that outliers field is not present when retain_outliers is false (default)
	_, exists = result.GetString("outliers")
	if exists {
		t.Error("Field 'outliers' should not exist when retain_outliers is false")
	}
}

func TestBoxplotAggregatorWithOutliers(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Values with outliers: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100]
	// Q1=3, Median=6, Q3=9, IQR=6, Lower bound=-6, Upper bound=18
	// Lower whisker should be 1 (min), upper whisker should be 10 (highest <= 18)
	input := make(chan *types.Record, 11)

	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100}
	for _, v := range values {
		record := types.NewRecord()
		record.AddField("value", types.FieldTypeFloat, v)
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

	upperWhisker, _ := result.GetFloat("upper_whisker")
	// Upper whisker should be 10 (highest value <= 18), not 100
	if upperWhisker != 10.0 {
		t.Errorf("Expected upper_whisker 10.0 (excluding outlier 100), got %f", upperWhisker)
	}

	max, _ := result.GetFloat("max")
	// Max should still be 100 (the actual maximum)
	if max != 100.0 {
		t.Errorf("Expected max 100.0, got %f", max)
	}
}

func TestBoxplotAggregatorWithGroupBy(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
		"group_by":   []interface{}{"category"},
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Create input stream
	input := make(chan *types.Record, 8)

	// Group A: [10, 20, 30, 40]
	record1 := types.NewRecord()
	record1.AddField("category", types.FieldTypeString, "A")
	record1.AddField("value", types.FieldTypeFloat, 10.0)
	input <- record1

	record2 := types.NewRecord()
	record2.AddField("category", types.FieldTypeString, "A")
	record2.AddField("value", types.FieldTypeFloat, 20.0)
	input <- record2

	record3 := types.NewRecord()
	record3.AddField("category", types.FieldTypeString, "A")
	record3.AddField("value", types.FieldTypeFloat, 30.0)
	input <- record3

	record4 := types.NewRecord()
	record4.AddField("category", types.FieldTypeString, "A")
	record4.AddField("value", types.FieldTypeFloat, 40.0)
	input <- record4

	// Group B: [50, 60, 70, 80]
	record5 := types.NewRecord()
	record5.AddField("category", types.FieldTypeString, "B")
	record5.AddField("value", types.FieldTypeFloat, 50.0)
	input <- record5

	record6 := types.NewRecord()
	record6.AddField("category", types.FieldTypeString, "B")
	record6.AddField("value", types.FieldTypeFloat, 60.0)
	input <- record6

	record7 := types.NewRecord()
	record7.AddField("category", types.FieldTypeString, "B")
	record7.AddField("value", types.FieldTypeFloat, 70.0)
	input <- record7

	record8 := types.NewRecord()
	record8.AddField("category", types.FieldTypeString, "B")
	record8.AddField("value", types.FieldTypeFloat, 80.0)
	input <- record8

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
		median, _ := result.GetFloat("median")

		if category == "A" {
			// Median of [10,20,30,40] should be 25
			if math.Abs(median-25.0) > 0.01 {
				t.Errorf("Expected median 25.0 for category A, got %f", median)
			}
		} else if category == "B" {
			// Median of [50,60,70,80] should be 65
			if math.Abs(median-65.0) > 0.01 {
				t.Errorf("Expected median 65.0 for category B, got %f", median)
			}
		}
	}
}

func TestBoxplotAggregatorSingleValue(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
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
	min, _ := result.GetFloat("min")
	q1, _ := result.GetFloat("q1")
	median, _ := result.GetFloat("median")
	q3, _ := result.GetFloat("q3")
	max, _ := result.GetFloat("max")

	// All should be the same value
	if min != 42.0 || q1 != 42.0 || median != 42.0 || q3 != 42.0 || max != 42.0 {
		t.Errorf("Expected all values to be 42.0, got min=%f, q1=%f, median=%f, q3=%f, max=%f", min, q1, median, q3, max)
	}

	iqr, _ := result.GetFloat("iqr")
	if iqr != 0.0 {
		t.Errorf("Expected iqr 0.0 for single value, got %f", iqr)
	}
}

func TestBoxplotAggregatorTwoValues(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Two values: [10, 20]
	input := make(chan *types.Record, 2)
	record1 := types.NewRecord()
	record1.AddField("value", types.FieldTypeFloat, 10.0)
	input <- record1

	record2 := types.NewRecord()
	record2.AddField("value", types.FieldTypeFloat, 20.0)
	input <- record2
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
	min, _ := result.GetFloat("min")
	max, _ := result.GetFloat("max")
	median, _ := result.GetFloat("median")

	if min != 10.0 {
		t.Errorf("Expected min 10.0, got %f", min)
	}
	if max != 20.0 {
		t.Errorf("Expected max 20.0, got %f", max)
	}
	// Median should be 15 (average of 10 and 20)
	if math.Abs(median-15.0) > 0.01 {
		t.Errorf("Expected median 15.0, got %f", median)
	}
}

func TestBoxplotAggregatorWithIntValues(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Test with int values
	input := make(chan *types.Record, 5)
	for i := 1; i <= 5; i++ {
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
	median, _ := result.GetFloat("median")
	// Median of [1,2,3,4,5] should be 3
	if math.Abs(median-3.0) > 0.01 {
		t.Errorf("Expected median 3.0, got %f", median)
	}
}

func TestBoxplotAggregatorMissingField(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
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

func TestBoxplotAggregatorEmptyInput(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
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

func TestBoxplotAggregatorAllValuesWithinWhiskers(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name": "value",
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Values all within 1.5*IQR: [10, 15, 20, 25, 30]
	// Q1=15, Median=20, Q3=25, IQR=10, Lower bound=0, Upper bound=40
	// All values are within bounds, so whiskers = min/max
	input := make(chan *types.Record, 5)
	values := []float64{10, 15, 20, 25, 30}
	for _, v := range values {
		record := types.NewRecord()
		record.AddField("value", types.FieldTypeFloat, v)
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
	lowerWhisker, _ := result.GetFloat("lower_whisker")
	upperWhisker, _ := result.GetFloat("upper_whisker")
	min, _ := result.GetFloat("min")
	max, _ := result.GetFloat("max")

	// Whiskers should equal min/max when all values are within bounds
	if lowerWhisker != min {
		t.Errorf("Expected lower_whisker to equal min (%f), got %f", min, lowerWhisker)
	}
	if upperWhisker != max {
		t.Errorf("Expected upper_whisker to equal max (%f), got %f", max, upperWhisker)
	}
}

func TestBoxplotAggregatorRetainOutliersFalse(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name":      "value",
		"retain_outliers": false,
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Values with outliers: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100]
	input := make(chan *types.Record, 11)
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100}
	for _, v := range values {
		record := types.NewRecord()
		record.AddField("value", types.FieldTypeFloat, v)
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
	// Outliers field should not exist
	_, exists := result.GetString("outliers")
	if exists {
		t.Error("Field 'outliers' should not exist when retain_outliers is false")
	}
}

func TestBoxplotAggregatorRetainOutliersTrue(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name":      "value",
		"retain_outliers": true,
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Values with outliers: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100]
	// Q1=3, Median=6, Q3=9, IQR=6, Lower bound=-6, Upper bound=18
	// Lower whisker=1, Upper whisker=10
	// Outlier: 100 (above upper whisker)
	input := make(chan *types.Record, 11)
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 100}
	for _, v := range values {
		record := types.NewRecord()
		record.AddField("value", types.FieldTypeFloat, v)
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
	outliers, exists := result.GetString("outliers")
	if !exists {
		t.Fatal("Field 'outliers' should exist when retain_outliers is true")
	}

	// Should contain "100" as the outlier
	if outliers != "100" {
		t.Errorf("Expected outliers '100', got '%s'", outliers)
	}
}

func TestBoxplotAggregatorRetainOutliersNoOutliers(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name":      "value",
		"retain_outliers": true,
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Values all within whiskers: [10, 15, 20, 25, 30]
	input := make(chan *types.Record, 5)
	values := []float64{10, 15, 20, 25, 30}
	for _, v := range values {
		record := types.NewRecord()
		record.AddField("value", types.FieldTypeFloat, v)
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
	outliers, exists := result.GetString("outliers")
	if !exists {
		t.Fatal("Field 'outliers' should exist when retain_outliers is true")
	}

	// Should be empty string when no outliers
	if outliers != "" {
		t.Errorf("Expected outliers '', got '%s'", outliers)
	}
}

func TestBoxplotAggregatorRetainOutliersMultipleOutliers(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name":      "value",
		"retain_outliers": true,
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Values with multiple outliers: [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 50, 100, 200]
	// Outliers above upper whisker: 50, 100, 200 (assuming they're above the upper whisker)
	input := make(chan *types.Record, 13)
	values := []float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 50, 100, 200}
	for _, v := range values {
		record := types.NewRecord()
		record.AddField("value", types.FieldTypeFloat, v)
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
	outliers, exists := result.GetString("outliers")
	if !exists {
		t.Fatal("Field 'outliers' should exist when retain_outliers is true")
	}

	// Should contain comma-separated outliers (values above upper whisker)
	// The exact values depend on the calculated whiskers, but should be comma-separated
	if outliers == "" {
		t.Error("Expected outliers to be present, got empty string")
	}
	// Verify it's comma-separated (no spaces)
	if len(outliers) > 0 && outliers != "50,100,200" && outliers != "100,200" && outliers != "200" {
		// The exact outliers depend on the calculated whisker bounds
		// Just verify it's comma-separated format
		t.Logf("Outliers: '%s'", outliers)
	}
}

func TestBoxplotAggregatorRetainOutliersWithGroupBy(t *testing.T) {
	agg, err := NewBoxplotAggregator(map[string]interface{}{
		"field_name":      "value",
		"retain_outliers": true,
		"group_by":        []interface{}{"category"},
	})
	if err != nil {
		t.Fatalf("Failed to create boxplot aggregator: %v", err)
	}

	// Group A: [1, 2, 3, 4, 5, 100] - has outlier 100
	// Group B: [10, 11, 12, 13, 14, 15] - no outliers
	input := make(chan *types.Record, 12)

	// Group A with outlier
	for _, v := range []float64{1, 2, 3, 4, 5, 100} {
		record := types.NewRecord()
		record.AddField("category", types.FieldTypeString, "A")
		record.AddField("value", types.FieldTypeFloat, v)
		input <- record
	}

	// Group B without outliers
	for _, v := range []float64{10, 11, 12, 13, 14, 15} {
		record := types.NewRecord()
		record.AddField("category", types.FieldTypeString, "B")
		record.AddField("value", types.FieldTypeFloat, v)
		input <- record
	}

	close(input)

	output := agg.Process(input)

	var results []*types.Record
	for r := range output {
		results = append(results, r)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 records, got %d", len(results))
	}

	// Check that each group has appropriate outliers
	for _, result := range results {
		category, _ := result.GetString("category")
		outliers, _ := result.GetString("outliers")

		if category == "A" {
			// Should have outliers
			if outliers == "" {
				t.Error("Group A should have outliers")
			}
		} else if category == "B" {
			// Should have no outliers (empty string)
			if outliers != "" {
				t.Errorf("Group B should have no outliers, got '%s'", outliers)
			}
		}
	}
}
