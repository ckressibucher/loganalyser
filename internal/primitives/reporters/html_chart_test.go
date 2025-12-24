package reporters

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

func TestHTMLChartReporterBoxplot(t *testing.T) {
	// Create temporary file
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_boxplot.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":     outputFile,
		"chart_type": "boxplot",
		"title":      "Test Boxplot",
		"x_axis":     "window_start",
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	// Create input stream with boxplot data
	input := make(chan *types.Record, 2)

	// Record 1: Window 1
	record1 := types.NewRecord()
	record1.AddField("window_start", types.FieldTypeString, "2025-01-15T10:00:00Z")
	record1.AddField("min", types.FieldTypeFloat, 10.0)
	record1.AddField("q1", types.FieldTypeFloat, 20.0)
	record1.AddField("median", types.FieldTypeFloat, 30.0)
	record1.AddField("q3", types.FieldTypeFloat, 40.0)
	record1.AddField("max", types.FieldTypeFloat, 50.0)
	record1.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record1.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	input <- record1

	// Record 2: Window 2
	record2 := types.NewRecord()
	record2.AddField("window_start", types.FieldTypeString, "2025-01-15T10:15:00Z")
	record2.AddField("min", types.FieldTypeFloat, 15.0)
	record2.AddField("q1", types.FieldTypeFloat, 25.0)
	record2.AddField("median", types.FieldTypeFloat, 35.0)
	record2.AddField("q3", types.FieldTypeFloat, 45.0)
	record2.AddField("max", types.FieldTypeFloat, 55.0)
	record2.AddField("lower_whisker", types.FieldTypeFloat, 17.0)
	record2.AddField("upper_whisker", types.FieldTypeFloat, 53.0)
	input <- record2

	close(input)

	// Process
	output := reporter.Process(input)

	// Drain output
	for range output {
	}

	// Verify file was created
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Fatal("Output file was not created")
	}

	// Verify file is not empty
	fileInfo, err := os.Stat(outputFile)
	if err != nil {
		t.Fatalf("Failed to stat output file: %v", err)
	}
	if fileInfo.Size() == 0 {
		t.Error("Output file is empty")
	}

	// Verify file contains HTML
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	contentStr := string(content)
	if !contains(contentStr, "<html") {
		t.Error("Output file does not contain HTML")
	}
	if !contains(contentStr, "boxplot") {
		t.Error("Output file does not contain boxplot chart")
	}
}

func TestHTMLChartReporterBoxplotWithTimestamp(t *testing.T) {
	// Create temporary file
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_boxplot_timestamp.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":     outputFile,
		"chart_type": "boxplot",
		"title":      "Test Boxplot with Timestamp",
		"x_axis":     "window_start",
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	// Create input stream with boxplot data and timestamp field
	input := make(chan *types.Record, 1)

	record := types.NewRecord()
	timestamp, _ := time.Parse(time.RFC3339, "2025-01-15T10:00:00Z")
	record.AddField("window_start", types.FieldTypeTimestamp, timestamp)
	record.AddField("min", types.FieldTypeFloat, 10.0)
	record.AddField("q1", types.FieldTypeFloat, 20.0)
	record.AddField("median", types.FieldTypeFloat, 30.0)
	record.AddField("q3", types.FieldTypeFloat, 40.0)
	record.AddField("max", types.FieldTypeFloat, 50.0)
	record.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	input <- record

	close(input)

	// Process
	output := reporter.Process(input)

	// Drain output
	for range output {
	}

	// Verify file was created and contains content
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if len(content) == 0 {
		t.Error("Output file is empty")
	}
}

func TestHTMLChartReporterMissingOutput(t *testing.T) {
	_, err := NewHTMLChartReporter(map[string]interface{}{
		"chart_type": "boxplot",
	})
	if err == nil {
		t.Error("Expected error when output is missing")
	}
}

func TestHTMLChartReporterStdoutNotAllowed(t *testing.T) {
	_, err := NewHTMLChartReporter(map[string]interface{}{
		"output":     "stdout",
		"chart_type": "boxplot",
	})
	if err == nil {
		t.Error("Expected error when output is stdout")
	}
}

func TestHTMLChartReporterUnknownChartType(t *testing.T) {
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_unknown.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":     outputFile,
		"chart_type": "unknown_type",
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	// Create input with at least one record so the chart generation is attempted
	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("test", types.FieldTypeString, "value")
	input <- record
	close(input)

	output := reporter.Process(input)

	// Drain output
	for range output {
	}

	// Verify error message was written
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	contentStr := string(content)
	if !contains(contentStr, "Unknown chart type") {
		t.Errorf("Expected error message for unknown chart type, got: %s", contentStr[:min(200, len(contentStr))])
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func TestHTMLChartReporterEmptyInput(t *testing.T) {
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_empty.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":     outputFile,
		"chart_type": "boxplot",
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	input := make(chan *types.Record)
	close(input)

	output := reporter.Process(input)

	// Drain output
	for range output {
	}

	// File should exist but may be empty or minimal
	_, err = os.Stat(outputFile)
	if err != nil {
		t.Fatalf("Output file should exist: %v", err)
	}
}

func TestHTMLChartReporterOuterBoundsWhiskers(t *testing.T) {
	// Test default behavior (whiskers)
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_whiskers.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":       outputFile,
		"chart_type":   "boxplot",
		"outer_bounds": "whiskers",
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("min", types.FieldTypeFloat, 10.0)
	record.AddField("q1", types.FieldTypeFloat, 20.0)
	record.AddField("median", types.FieldTypeFloat, 30.0)
	record.AddField("q3", types.FieldTypeFloat, 40.0)
	record.AddField("max", types.FieldTypeFloat, 50.0)
	record.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	input <- record
	close(input)

	output := reporter.Process(input)
	for range output {
	}

	// Verify file was created
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if len(content) == 0 {
		t.Error("Output file is empty")
	}
}

func TestHTMLChartReporterOuterBoundsMinMax(t *testing.T) {
	// Test minmax option
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_minmax.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":       outputFile,
		"chart_type":   "boxplot",
		"outer_bounds": "minmax",
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("min", types.FieldTypeFloat, 10.0)
	record.AddField("q1", types.FieldTypeFloat, 20.0)
	record.AddField("median", types.FieldTypeFloat, 30.0)
	record.AddField("q3", types.FieldTypeFloat, 40.0)
	record.AddField("max", types.FieldTypeFloat, 50.0)
	record.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	input <- record
	close(input)

	output := reporter.Process(input)
	for range output {
	}

	// Verify file was created
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if len(content) == 0 {
		t.Error("Output file is empty")
	}
}

func TestHTMLChartReporterOuterBoundsDefault(t *testing.T) {
	// Test default (should be "whiskers")
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_default.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":     outputFile,
		"chart_type": "boxplot",
		// outer_bounds not specified, should default to "whiskers"
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("min", types.FieldTypeFloat, 10.0)
	record.AddField("q1", types.FieldTypeFloat, 20.0)
	record.AddField("median", types.FieldTypeFloat, 30.0)
	record.AddField("q3", types.FieldTypeFloat, 40.0)
	record.AddField("max", types.FieldTypeFloat, 50.0)
	record.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	input <- record
	close(input)

	output := reporter.Process(input)
	for range output {
	}

	// Should work with whisker fields (default behavior)
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if len(content) == 0 {
		t.Error("Output file is empty")
	}
}

func TestHTMLChartReporterOuterBoundsInvalid(t *testing.T) {
	// Test invalid outer_bounds value
	_, err := NewHTMLChartReporter(map[string]interface{}{
		"output":       "/tmp/test.html",
		"chart_type":   "boxplot",
		"outer_bounds": "invalid",
	})
	if err == nil {
		t.Error("Expected error for invalid outer_bounds value")
	}

	// Verify it's a ConfigError
	if configErr, ok := err.(*primitives.ConfigError); ok {
		if configErr.Field != "outer_bounds" {
			t.Errorf("Expected ConfigError for field 'outer_bounds', got field '%s'", configErr.Field)
		}
	} else {
		t.Errorf("Expected ConfigError, got %T: %v", err, err)
	}
}

func TestHTMLChartReporterBoxplotWithOutliers(t *testing.T) {
	// Test boxplot with outliers
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_boxplot_outliers.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":        outputFile,
		"chart_type":    "boxplot",
		"title":         "Test Boxplot with Outliers",
		"x_axis":        "window_start",
		"show_outliers": true,
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	input := make(chan *types.Record, 2)

	// Record 1: Window 1 with outliers
	record1 := types.NewRecord()
	record1.AddField("window_start", types.FieldTypeString, "2025-01-15T10:00:00Z")
	record1.AddField("min", types.FieldTypeFloat, 10.0)
	record1.AddField("q1", types.FieldTypeFloat, 20.0)
	record1.AddField("median", types.FieldTypeFloat, 30.0)
	record1.AddField("q3", types.FieldTypeFloat, 40.0)
	record1.AddField("max", types.FieldTypeFloat, 50.0)
	record1.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record1.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	record1.AddField("outliers", types.FieldTypeString, "100.5,150.2")
	input <- record1

	// Record 2: Window 2 without outliers
	record2 := types.NewRecord()
	record2.AddField("window_start", types.FieldTypeString, "2025-01-15T10:15:00Z")
	record2.AddField("min", types.FieldTypeFloat, 15.0)
	record2.AddField("q1", types.FieldTypeFloat, 25.0)
	record2.AddField("median", types.FieldTypeFloat, 35.0)
	record2.AddField("q3", types.FieldTypeFloat, 45.0)
	record2.AddField("max", types.FieldTypeFloat, 55.0)
	record2.AddField("lower_whisker", types.FieldTypeFloat, 17.0)
	record2.AddField("upper_whisker", types.FieldTypeFloat, 53.0)
	input <- record2

	close(input)

	output := reporter.Process(input)
	for range output {
	}

	// Verify file was created and contains content
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if len(content) == 0 {
		t.Error("Output file is empty")
	}
	contentStr := string(content)
	if !contains(contentStr, "boxplot") {
		t.Error("Output file does not contain boxplot chart")
	}
}

func TestHTMLChartReporterBoxplotWithOutliersDisabled(t *testing.T) {
	// Test boxplot with outliers but show_outliers = false
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_boxplot_no_outliers.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":        outputFile,
		"chart_type":    "boxplot",
		"show_outliers": false,
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("min", types.FieldTypeFloat, 10.0)
	record.AddField("q1", types.FieldTypeFloat, 20.0)
	record.AddField("median", types.FieldTypeFloat, 30.0)
	record.AddField("q3", types.FieldTypeFloat, 40.0)
	record.AddField("max", types.FieldTypeFloat, 50.0)
	record.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	record.AddField("outliers", types.FieldTypeString, "100.5,150.2")
	input <- record
	close(input)

	output := reporter.Process(input)
	for range output {
	}

	// Should still create file but without scatter series
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if len(content) == 0 {
		t.Error("Output file is empty")
	}
}

func TestHTMLChartReporterBoxplotNoOutliersField(t *testing.T) {
	// Test boxplot without outliers field
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_boxplot_no_outliers_field.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":        outputFile,
		"chart_type":    "boxplot",
		"show_outliers": true,
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("min", types.FieldTypeFloat, 10.0)
	record.AddField("q1", types.FieldTypeFloat, 20.0)
	record.AddField("median", types.FieldTypeFloat, 30.0)
	record.AddField("q3", types.FieldTypeFloat, 40.0)
	record.AddField("max", types.FieldTypeFloat, 50.0)
	record.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	// No outliers field
	input <- record
	close(input)

	output := reporter.Process(input)
	for range output {
	}

	// Should work fine without outliers
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if len(content) == 0 {
		t.Error("Output file is empty")
	}
}

func TestHTMLChartReporterBoxplotEmptyOutliers(t *testing.T) {
	// Test boxplot with empty outliers string
	tmpDir := t.TempDir()
	outputFile := filepath.Join(tmpDir, "test_boxplot_empty_outliers.html")

	reporter, err := NewHTMLChartReporter(map[string]interface{}{
		"output":        outputFile,
		"chart_type":    "boxplot",
		"show_outliers": true,
	})
	if err != nil {
		t.Fatalf("Failed to create HTML chart reporter: %v", err)
	}

	input := make(chan *types.Record, 1)
	record := types.NewRecord()
	record.AddField("min", types.FieldTypeFloat, 10.0)
	record.AddField("q1", types.FieldTypeFloat, 20.0)
	record.AddField("median", types.FieldTypeFloat, 30.0)
	record.AddField("q3", types.FieldTypeFloat, 40.0)
	record.AddField("max", types.FieldTypeFloat, 50.0)
	record.AddField("lower_whisker", types.FieldTypeFloat, 12.0)
	record.AddField("upper_whisker", types.FieldTypeFloat, 48.0)
	record.AddField("outliers", types.FieldTypeString, "") // Empty string
	input <- record
	close(input)

	output := reporter.Process(input)
	for range output {
	}

	// Should work fine with empty outliers
	content, err := os.ReadFile(outputFile)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}
	if len(content) == 0 {
		t.Error("Output file is empty")
	}
}

// Helper function
func contains(s, substr string) bool {
	return strings.Contains(s, substr)
}
