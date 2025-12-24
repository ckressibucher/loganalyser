package splitters

import (
	"github.com/ckressibucher/loganalyser/internal/types"
	"strings"
	"testing"
)

func TestLineSplitter(t *testing.T) {
	// Create input from string
	input := strings.NewReader("line1\nline2\nline3")

	// Create splitter
	splitter, err := NewLineSplitter(input, map[string]interface{}{})
	if err != nil {
		t.Fatalf("Failed to create line splitter: %v", err)
	}

	// Get stream
	stream := splitter.Stream()

	// Collect results
	var results []*types.Record
	for r := range stream {
		results = append(results, r)
	}

	if len(results) != 3 {
		t.Fatalf("Expected 3 records, got %d", len(results))
	}

	line1, _ := results[0].GetString("line")
	if line1 != "line1" {
		t.Errorf("Expected 'line1', got '%s'", line1)
	}

	line2, _ := results[1].GetString("line")
	if line2 != "line2" {
		t.Errorf("Expected 'line2', got '%s'", line2)
	}

	line3, _ := results[2].GetString("line")
	if line3 != "line3" {
		t.Errorf("Expected 'line3', got '%s'", line3)
	}
}

func TestLineSplitterWithCustomDelimiter(t *testing.T) {
	// Create input with custom delimiter
	input := strings.NewReader("part1|part2|part3")

	// Create splitter with custom delimiter
	splitter, err := NewLineSplitter(input, map[string]interface{}{
		"delimiter": "|",
	})
	if err != nil {
		t.Fatalf("Failed to create line splitter: %v", err)
	}

	// Get stream
	stream := splitter.Stream()

	// Collect results
	var results []*types.Record
	for r := range stream {
		results = append(results, r)
	}

	if len(results) != 3 {
		t.Fatalf("Expected 3 records, got %d", len(results))
	}

	part1, _ := results[0].GetString("line")
	if part1 != "part1" {
		t.Errorf("Expected 'part1', got '%s'", part1)
	}
}

func TestBlankLineSplitter(t *testing.T) {
	// Create input with blank line separated blocks
	input := strings.NewReader("key1=value1\nkey2=value2\n\nkey3=value3\nkey4=value4")

	// Create splitter
	splitter, err := NewBlankLineSplitter(input, map[string]interface{}{})
	if err != nil {
		t.Fatalf("Failed to create blank line splitter: %v", err)
	}

	// Get stream
	stream := splitter.Stream()

	// Collect results
	var results []*types.Record
	for r := range stream {
		results = append(results, r)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 records, got %d", len(results))
	}

	block1, _ := results[0].GetString("block")
	if !strings.Contains(block1, "key1=value1") {
		t.Errorf("Block 1 should contain key1=value1, got: %s", block1)
	}

	block2, _ := results[1].GetString("block")
	if !strings.Contains(block2, "key3=value3") {
		t.Errorf("Block 2 should contain key3=value3, got: %s", block2)
	}
}

func TestBlankLineSplitterWithMinBlankLines(t *testing.T) {
	// Create input requiring 2 blank lines
	input := strings.NewReader("line1\nline2\n\n\nline3\nline4")

	// Create splitter requiring 2 blank lines
	splitter, err := NewBlankLineSplitter(input, map[string]interface{}{
		"min_blank_lines": int64(2),
	})
	if err != nil {
		t.Fatalf("Failed to create blank line splitter: %v", err)
	}

	// Get stream
	stream := splitter.Stream()

	// Collect results
	var results []*types.Record
	for r := range stream {
		results = append(results, r)
	}

	if len(results) != 2 {
		t.Fatalf("Expected 2 records, got %d", len(results))
	}
}
