package aggregators

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// SumAggregator sums numeric field values, optionally grouped by fields
type SumAggregator struct {
	fieldName string
	groupBy   []string
}

// NewSumAggregator creates a new sum aggregator
func NewSumAggregator(config map[string]interface{}) (*SumAggregator, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	sa := &SumAggregator{
		fieldName: fieldName,
		groupBy:   make([]string, 0),
	}

	if groupBy, ok := config["group_by"].([]interface{}); ok {
		for _, g := range groupBy {
			if name, ok := g.(string); ok {
				sa.groupBy = append(sa.groupBy, name)
			}
		}
	} else if groupBy, ok := config["group_by"].(string); ok {
		sa.groupBy = []string{groupBy}
	}

	return sa, nil
}

// Process implements Processor interface
func (sa *SumAggregator) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		sums := make(map[string]float64)

		// Collect sums
		for record := range input {
			key := sa.getGroupKey(record)

			// Get field value
			value, exists := record.GetFloat(sa.fieldName)
			if !exists {
				// Try as int
				intValue, exists := record.GetInt(sa.fieldName)
				if !exists {
					continue // Skip non-numeric values
				}
				value = float64(intValue)
			}

			sums[key] += value
		}

		// Output aggregated results
		for key, sum := range sums {
			newRecord := types.NewRecord()

			// Add group fields if grouping
			if len(sa.groupBy) > 0 {
				parts := splitGroupKey(key)
				for _, part := range parts {
					if len(part) == 2 {
						newRecord.AddField(part[0], types.FieldTypeString, part[1])
					}
				}
			}

			// Add sum
			newRecord.AddField("sum", types.FieldTypeFloat, sum)

			output <- newRecord
		}
	}()

	return output
}

// getGroupKey generates a key for grouping
func (sa *SumAggregator) getGroupKey(record *types.Record) string {
	return getGroupKey(record, sa.groupBy)
}
