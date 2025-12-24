package reporters

import (
	"fmt"
	"github.com/ckressibucher/loganalyser/internal/types"
	"os"
	"strings"
)

// TableReporter outputs records as formatted table
type TableReporter struct {
	output  *os.File
	columns []string
	header  bool
}

// NewTableReporter creates a new table reporter
func NewTableReporter(config map[string]interface{}) (*TableReporter, error) {
	tr := &TableReporter{
		output:  os.Stdout,
		columns: make([]string, 0),
		header:  true,
	}

	if output, ok := config["output"].(string); ok && output != "stdout" {
		file, err := os.Create(output)
		if err != nil {
			return nil, fmt.Errorf("failed to create output file: %w", err)
		}
		tr.output = file
	}

	if columns, ok := config["columns"].([]interface{}); ok {
		for _, c := range columns {
			if name, ok := c.(string); ok {
				tr.columns = append(tr.columns, name)
			}
		}
	}

	if header, ok := config["header"].(bool); ok {
		tr.header = header
	}

	return tr, nil
}

// Process implements Processor interface
func (tr *TableReporter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)
		defer tr.output.Close()

		// Collect all records
		var records []*types.Record
		for record := range input {
			records = append(records, record)
			output <- record // Pass through
		}

		if len(records) == 0 {
			return
		}

		// Determine columns if not specified
		columns := tr.columns
		if len(columns) == 0 {
			// Use all fields from first record
			columns = records[0].FieldNames()
		}

		// Calculate column widths
		widths := make(map[string]int)
		for _, col := range columns {
			widths[col] = len(col) // Start with header width
		}

		for _, record := range records {
			for _, col := range columns {
				value, _ := record.GetString(col)
				if len(value) > widths[col] {
					widths[col] = len(value)
				}
			}
		}

		// Print header
		if tr.header {
			headerParts := make([]string, len(columns))
			for i, col := range columns {
				headerParts[i] = padString(col, widths[col])
			}
			fmt.Fprintln(tr.output, strings.Join(headerParts, " | "))

			// Print separator
			separatorParts := make([]string, len(columns))
			for i, col := range columns {
				separatorParts[i] = strings.Repeat("-", widths[col])
			}
			fmt.Fprintln(tr.output, strings.Join(separatorParts, "-+-"))
		}

		// Print rows
		for _, record := range records {
			rowParts := make([]string, len(columns))
			for i, col := range columns {
				value, _ := record.GetString(col)
				rowParts[i] = padString(value, widths[col])
			}
			fmt.Fprintln(tr.output, strings.Join(rowParts, " | "))
		}
	}()

	return output
}

// padString pads a string to the specified width
func padString(s string, width int) string {
	if len(s) > width {
		return s[:width]
	}
	return s + strings.Repeat(" ", width-len(s))
}
