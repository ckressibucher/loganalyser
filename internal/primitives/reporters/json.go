package reporters

import (
	"encoding/json"
	"fmt"
	"github.com/ckressibucher/loganalyser/internal/types"
	"os"
	"time"
)

// JSONReporter outputs records as JSON
type JSONReporter struct {
	file        *os.File
	prettyPrint bool
}

// NewJSONReporter creates a new JSON reporter
func NewJSONReporter(config map[string]interface{}) (*JSONReporter, error) {
	jr := &JSONReporter{
		prettyPrint: false,
	}

	output := "stdout"
	if out, ok := config["output"].(string); ok {
		output = out
	}

	if output == "stdout" {
		jr.file = os.Stdout
	} else {
		file, err := os.Create(output)
		if err != nil {
			return nil, fmt.Errorf("failed to create output file: %w", err)
		}
		jr.file = file
	}

	if pretty, ok := config["pretty_print"].(bool); ok {
		jr.prettyPrint = pretty
	}

	return jr, nil
}

// Process implements Processor interface
func (jr *JSONReporter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)
		if jr.file != os.Stdout {
			defer jr.file.Close()
		}

		// Collect all records
		var records []*types.Record
		for record := range input {
			records = append(records, record)
			output <- record // Pass through
		}

		// Convert records to JSON-serializable format
		jsonRecords := make([]map[string]interface{}, len(records))
		for i, record := range records {
			jsonRecord := make(map[string]interface{})
			for _, field := range record.Fields() {
				jsonRecord[field.Name] = jr.convertValue(field.Value, field.Type)
			}
			jsonRecords[i] = jsonRecord
		}

		// Write JSON
		var jsonData []byte
		var err error

		if jr.prettyPrint {
			jsonData, err = json.MarshalIndent(jsonRecords, "", "  ")
		} else {
			jsonData, err = json.Marshal(jsonRecords)
		}

		if err != nil {
			return
		}

		fmt.Fprintln(jr.file, string(jsonData))
	}()

	return output
}

// convertValue converts a field value to JSON-serializable format
func (jr *JSONReporter) convertValue(value interface{}, fieldType types.FieldType) interface{} {
	switch fieldType {
	case types.FieldTypeTimestamp:
		if t, ok := value.(time.Time); ok {
			return t.Format(time.RFC3339)
		}
		return value
	default:
		return value
	}
}
