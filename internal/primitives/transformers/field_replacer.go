package transformers

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
	"strings"
)

// FieldReplacer replaces all occurrences of a substring in a field value
type FieldReplacer struct {
	fieldName        string
	needle           string
	replacementValue string
}

// NewFieldReplacer creates a new field replacer
func NewFieldReplacer(config map[string]interface{}) (*FieldReplacer, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	needle, ok := config["needle"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "needle", Message: "needle is required"}
	}

	replacementValue, ok := config["replacement_value"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "replacement_value", Message: "replacement_value is required"}
	}

	return &FieldReplacer{
		fieldName:        fieldName,
		needle:           needle,
		replacementValue: replacementValue,
	}, nil
}

// Process implements Processor interface
func (fr *FieldReplacer) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Clone record to avoid modifying original
			newRecord := record.Clone()

			// Get field value as string
			strValue, exists := newRecord.GetString(fr.fieldName)
			if !exists {
				output <- newRecord
				continue
			}

			// Replace all occurrences of needle with replacement_value
			replacedValue := strings.ReplaceAll(strValue, fr.needle, fr.replacementValue)

			// Update the field with replaced value
			// Get the original field type to preserve it
			field, exists := newRecord.GetField(fr.fieldName)
			if exists {
				newRecord.AddField(fr.fieldName, field.Type, replacedValue)
			} else {
				// If field doesn't exist (shouldn't happen), add as string
				newRecord.AddField(fr.fieldName, types.FieldTypeString, replacedValue)
			}

			output <- newRecord
		}
	}()

	return output
}
