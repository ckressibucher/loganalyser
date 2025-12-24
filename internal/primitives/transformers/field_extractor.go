package transformers

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
	"regexp"
)

// FieldExtractor extracts values from fields using regex and adds them as new fields
type FieldExtractor struct {
	sourceField      string
	pattern          *regexp.Regexp
	targetFieldNames []string
}

// NewFieldExtractor creates a new field extractor
func NewFieldExtractor(config map[string]interface{}) (*FieldExtractor, error) {
	sourceField, ok := config["source_field"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "source_field", Message: "source_field is required"}
	}

	patternStr, ok := config["pattern"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "pattern", Message: "pattern is required"}
	}

	pattern, err := regexp.Compile(patternStr)
	if err != nil {
		return nil, &primitives.ConfigError{Field: "pattern", Message: "invalid regex pattern: " + err.Error()}
	}

	fe := &FieldExtractor{
		sourceField:      sourceField,
		pattern:          pattern,
		targetFieldNames: make([]string, 0),
	}

	// Get target field names
	if targets, ok := config["target_field_names"].([]interface{}); ok {
		for _, t := range targets {
			if name, ok := t.(string); ok {
				fe.targetFieldNames = append(fe.targetFieldNames, name)
			}
		}
	} else if target, ok := config["target_field_name"].(string); ok {
		// Single target field name
		fe.targetFieldNames = []string{target}
	}

	return fe, nil
}

// Process implements Processor interface
func (fe *FieldExtractor) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Clone record to avoid modifying original
			newRecord := record.Clone()

			// Get source field value
			sourceValue, exists := newRecord.GetString(fe.sourceField)
			if !exists {
				output <- newRecord
				continue
			}

			// Match pattern
			matches := fe.pattern.FindStringSubmatch(sourceValue)
			if matches == nil {
				// No match, pass through unchanged
				output <- newRecord
				continue
			}

			// Extract captured groups (skip full match at index 0)
			for i, match := range matches[1:] {
				if i < len(fe.targetFieldNames) {
					fieldName := fe.targetFieldNames[i]
					newRecord.AddField(fieldName, types.FieldTypeString, match)
				} else {
					// Use default name if not specified
					fieldName := fe.sourceField + "_extracted_" + string(rune('0'+i+1))
					newRecord.AddField(fieldName, types.FieldTypeString, match)
				}
			}

			output <- newRecord
		}
	}()

	return output
}
