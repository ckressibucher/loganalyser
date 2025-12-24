package reporters

import (
	"encoding/csv"
	"fmt"
	"github.com/ckressibucher/loganalyser/internal/types"
	"os"
)

// CSVReporter outputs records as CSV
type CSVReporter struct {
	writer    *csv.Writer
	file      *os.File
	columns   []string
	header    bool
	delimiter rune
}

// NewCSVReporter creates a new CSV reporter
func NewCSVReporter(config map[string]interface{}) (*CSVReporter, error) {
	cr := &CSVReporter{
		columns:   make([]string, 0),
		header:    true,
		delimiter: ',',
	}

	output := "stdout"
	if out, ok := config["output"].(string); ok {
		output = out
	}

	if output == "stdout" {
		cr.file = os.Stdout
	} else {
		file, err := os.Create(output)
		if err != nil {
			return nil, fmt.Errorf("failed to create output file: %w", err)
		}
		cr.file = file
	}

	cr.writer = csv.NewWriter(cr.file)

	if delim, ok := config["delimiter"].(string); ok && len(delim) > 0 {
		cr.delimiter = rune(delim[0])
		cr.writer.Comma = cr.delimiter
	}

	if columns, ok := config["columns"].([]interface{}); ok {
		for _, c := range columns {
			if name, ok := c.(string); ok {
				cr.columns = append(cr.columns, name)
			}
		}
	}

	if header, ok := config["header"].(bool); ok {
		cr.header = header
	}

	return cr, nil
}

// Process implements Processor interface
func (cr *CSVReporter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)
		defer cr.writer.Flush()
		if cr.file != os.Stdout {
			defer cr.file.Close()
		}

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
		columns := cr.columns
		if len(columns) == 0 {
			columns = records[0].FieldNames()
		}

		// Write header
		if cr.header {
			if err := cr.writer.Write(columns); err != nil {
				return
			}
		}

		// Write rows
		for _, record := range records {
			row := make([]string, len(columns))
			for i, col := range columns {
				value, _ := record.GetString(col)
				row[i] = value
			}
			if err := cr.writer.Write(row); err != nil {
				return
			}
		}
		// Explicitly flush after writing all rows
		cr.writer.Flush()
	}()

	return output
}
