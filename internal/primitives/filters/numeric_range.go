package filters

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// NumericRangeFilter filters records by numeric field range
type NumericRangeFilter struct {
	fieldName string
	min       *float64
	max       *float64
}

// NewNumericRangeFilter creates a new numeric range filter
func NewNumericRangeFilter(config map[string]interface{}) (*NumericRangeFilter, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	nrf := &NumericRangeFilter{
		fieldName: fieldName,
	}

	if min, ok := config["min"].(float64); ok {
		nrf.min = &min
	} else if min, ok := config["min"].(int64); ok {
		minFloat := float64(min)
		nrf.min = &minFloat
	}

	if max, ok := config["max"].(float64); ok {
		nrf.max = &max
	} else if max, ok := config["max"].(int64); ok {
		maxFloat := float64(max)
		nrf.max = &maxFloat
	}

	if nrf.min == nil && nrf.max == nil {
		return nil, &primitives.ConfigError{Field: "min/max", Message: "at least one of min or max is required"}
	}

	return nrf, nil
}

// Process implements Processor interface
func (nrf *NumericRangeFilter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Try to get as float first
			value, exists := record.GetFloat(nrf.fieldName)
			if !exists {
				// Try as int
				intValue, exists := record.GetInt(nrf.fieldName)
				if !exists {
					// Field doesn't exist or not numeric, skip
					continue
				}
				value = float64(intValue)
			}

			// Check range
			inRange := true

			if nrf.min != nil && value < *nrf.min {
				inRange = false
			}

			if nrf.max != nil && value > *nrf.max {
				inRange = false
			}

			if inRange {
				output <- record
			}
		}
	}()

	return output
}
