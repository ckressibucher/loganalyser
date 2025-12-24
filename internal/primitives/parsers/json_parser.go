package parsers

import (
	"encoding/json"
	"fmt"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// JSONParser parses JSON log entries into records
type JSONParser struct {
	fieldMapping map[string]string
}

// NewJSONParser creates a new JSON parser
func NewJSONParser(config map[string]interface{}) (*JSONParser, error) {
	jp := &JSONParser{
		fieldMapping: make(map[string]string),
	}

	if mapping, ok := config["field_mapping"].(map[string]interface{}); ok {
		for k, v := range mapping {
			if str, ok := v.(string); ok {
				jp.fieldMapping[k] = str
			}
		}
	}

	return jp, nil
}

// Process implements Processor interface
func (jp *JSONParser) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Get the line/block to parse
			var jsonStr string
			if line, exists := record.GetValue("line"); exists {
				jsonStr, _ = line.(string)
			} else if block, exists := record.GetValue("block"); exists {
				jsonStr, _ = block.(string)
			} else {
				continue
			}

			// Parse JSON
			var data map[string]interface{}
			if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
				// Skip invalid JSON
				continue
			}

			// Create new record with parsed fields
			newRecord := types.NewRecord()
			jp.addFieldsFromMap(newRecord, data, "")

			output <- newRecord
		}
	}()

	return output
}

// addFieldsFromMap recursively adds fields from a map to a record
func (jp *JSONParser) addFieldsFromMap(record *types.Record, data map[string]interface{}, prefix string) {
	for key, value := range data {
		fieldName := key
		if prefix != "" {
			fieldName = prefix + "." + key
		}

		// Apply field mapping if exists
		if mapped, exists := jp.fieldMapping[fieldName]; exists {
			fieldName = mapped
		}

		switch v := value.(type) {
		case string:
			record.AddField(fieldName, types.FieldTypeString, v)
		case float64:
			// JSON numbers are always float64
			if v == float64(int64(v)) {
				record.AddField(fieldName, types.FieldTypeInt, int64(v))
			} else {
				record.AddField(fieldName, types.FieldTypeFloat, v)
			}
		case bool:
			record.AddField(fieldName, types.FieldTypeString, fmt.Sprintf("%v", v))
		case nil:
			record.AddField(fieldName, types.FieldTypeString, "")
		case map[string]interface{}:
			// Recursively process nested objects
			jp.addFieldsFromMap(record, v, fieldName)
		case []interface{}:
			// For arrays, we'll store as JSON string for now
			jsonBytes, _ := json.Marshal(v)
			record.AddField(fieldName, types.FieldTypeString, string(jsonBytes))
		default:
			record.AddField(fieldName, types.FieldTypeString, fmt.Sprintf("%v", v))
		}
	}
}
