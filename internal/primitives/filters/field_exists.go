package filters

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// FieldExistsFilter filters records where field exists/is not empty
type FieldExistsFilter struct {
	fieldName string
	notEmpty  bool
}

// NewFieldExistsFilter creates a new field exists filter
func NewFieldExistsFilter(config map[string]interface{}) (*FieldExistsFilter, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	fef := &FieldExistsFilter{
		fieldName: fieldName,
		notEmpty:  true, // Default: check that field exists and is not empty
	}

	if notEmpty, ok := config["not_empty"].(bool); ok {
		fef.notEmpty = notEmpty
	}

	return fef, nil
}

// Process implements Processor interface
func (fef *FieldExistsFilter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			_, exists := record.GetField(fef.fieldName)

			if !exists {
				// Field doesn't exist, skip
				continue
			}

			if fef.notEmpty {
				// Check if field is not empty
				strValue, _ := record.GetString(fef.fieldName)
				if strValue == "" {
					// Field is empty, skip
					continue
				}
			}

			// Field exists (and is not empty if required)
			output <- record
		}
	}()

	return output
}
