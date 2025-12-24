package transformers

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
	"strconv"
	"time"
)

// FieldConverter converts field types (string to int/float/timestamp)
type FieldConverter struct {
	fieldName  string
	targetType types.FieldType
	format     string // For timestamp parsing
}

// NewFieldConverter creates a new field converter
func NewFieldConverter(config map[string]interface{}) (*FieldConverter, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	typeStr, ok := config["target_type"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "target_type", Message: "target_type is required"}
	}

	var targetType types.FieldType
	switch typeStr {
	case "int", "integer":
		targetType = types.FieldTypeInt
	case "float", "float64":
		targetType = types.FieldTypeFloat
	case "timestamp", "time":
		targetType = types.FieldTypeTimestamp
	case "string":
		targetType = types.FieldTypeString
	default:
		return nil, &primitives.ConfigError{Field: "target_type", Message: "invalid target_type: " + typeStr}
	}

	fc := &FieldConverter{
		fieldName:  fieldName,
		targetType: targetType,
		format:     time.RFC3339, // Default timestamp format
	}

	if format, ok := config["format"].(string); ok {
		fc.format = format
	}

	return fc, nil
}

// Process implements Processor interface
func (fc *FieldConverter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Clone record to avoid modifying original
			newRecord := record.Clone()

			// Get field value as string
			strValue, exists := newRecord.GetString(fc.fieldName)
			if !exists {
				output <- newRecord
				continue
			}

			// Convert based on target type
			var convertedValue interface{}
			var err error

			switch fc.targetType {
			case types.FieldTypeInt:
				var intVal int64
				intVal, err = strconv.ParseInt(strValue, 10, 64)
				convertedValue = intVal
			case types.FieldTypeFloat:
				var floatVal float64
				floatVal, err = strconv.ParseFloat(strValue, 64)
				convertedValue = floatVal
			case types.FieldTypeTimestamp:
				var timeVal time.Time
				timeVal, err = time.Parse(fc.format, strValue)
				convertedValue = timeVal
			case types.FieldTypeString:
				convertedValue = strValue
			default:
				convertedValue = strValue
			}

			if err != nil {
				// Conversion failed, keep original value
				output <- newRecord
				continue
			}

			// Update field with converted value
			newRecord.AddField(fc.fieldName, fc.targetType, convertedValue)

			output <- newRecord
		}
	}()

	return output
}

// ConfigError represents a configuration error
type ConfigError = primitives.ConfigError
