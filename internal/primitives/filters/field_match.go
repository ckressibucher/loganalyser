package filters

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
	"regexp"
	"strings"
)

// FieldMatchFilter filters records where field matches value
type FieldMatchFilter struct {
	fieldName string
	operator  string
	value     string
	regex     *regexp.Regexp
}

// NewFieldMatchFilter creates a new field match filter
func NewFieldMatchFilter(config map[string]interface{}) (*FieldMatchFilter, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	operator, ok := config["operator"].(string)
	if !ok {
		operator = "equals" // Default
	}

	value, ok := config["value"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "value", Message: "value is required"}
	}

	fmf := &FieldMatchFilter{
		fieldName: fieldName,
		operator:  operator,
		value:     value,
	}

	// Compile regex if operator is regex
	if operator == "regex" {
		regex, err := regexp.Compile(value)
		if err != nil {
			return nil, &primitives.ConfigError{Field: "value", Message: "invalid regex pattern: " + err.Error()}
		}
		fmf.regex = regex
	}

	return fmf, nil
}

// Process implements Processor interface
func (fmf *FieldMatchFilter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Get field value as string
			fieldValue, exists := record.GetString(fmf.fieldName)
			if !exists {
				// Field doesn't exist, skip
				continue
			}

			// Check match based on operator
			matches := false
			switch fmf.operator {
			case "equals", "eq":
				matches = fieldValue == fmf.value
			case "not_equals", "ne":
				matches = fieldValue != fmf.value
			case "contains":
				matches = strings.Contains(fieldValue, fmf.value)
			case "not_contains":
				matches = !strings.Contains(fieldValue, fmf.value)
			case "starts_with":
				matches = strings.HasPrefix(fieldValue, fmf.value)
			case "ends_with":
				matches = strings.HasSuffix(fieldValue, fmf.value)
			case "regex":
				if fmf.regex != nil {
					matches = fmf.regex.MatchString(fieldValue)
				}
			default:
				// Unknown operator, skip
				continue
			}

			if matches {
				output <- record
			}
		}
	}()

	return output
}
