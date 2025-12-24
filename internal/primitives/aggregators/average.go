package aggregators

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// AverageAggregator calculates average of numeric field, optionally grouped by fields
type AverageAggregator struct {
	fieldName string
	groupBy   []string
}

// NewAverageAggregator creates a new average aggregator
func NewAverageAggregator(config map[string]interface{}) (*AverageAggregator, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	aa := &AverageAggregator{
		fieldName: fieldName,
		groupBy:   make([]string, 0),
	}

	if groupBy, ok := config["group_by"].([]interface{}); ok {
		for _, g := range groupBy {
			if name, ok := g.(string); ok {
				aa.groupBy = append(aa.groupBy, name)
			}
		}
	} else if groupBy, ok := config["group_by"].(string); ok {
		aa.groupBy = []string{groupBy}
	}

	return aa, nil
}

// Process implements Processor interface
func (aa *AverageAggregator) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		sums := make(map[string]float64)
		counts := make(map[string]int64)

		// Collect sums and counts
		for record := range input {
			key := aa.getGroupKey(record)

			// Get field value
			value, exists := record.GetFloat(aa.fieldName)
			if !exists {
				// Try as int
				intValue, exists := record.GetInt(aa.fieldName)
				if !exists {
					continue // Skip non-numeric values
				}
				value = float64(intValue)
			}

			sums[key] += value
			counts[key]++
		}

		// Output aggregated results
		for key, sum := range sums {
			count := counts[key]
			if count == 0 {
				continue
			}

			average := sum / float64(count)

			newRecord := types.NewRecord()

			// Add group fields if grouping
			if len(aa.groupBy) > 0 {
				parts := splitGroupKey(key)
				for _, part := range parts {
					if len(part) == 2 {
						newRecord.AddField(part[0], types.FieldTypeString, part[1])
					}
				}
			}

			// Add average
			newRecord.AddField("average", types.FieldTypeFloat, average)

			output <- newRecord
		}
	}()

	return output
}

// getGroupKey generates a key for grouping
func (aa *AverageAggregator) getGroupKey(record *types.Record) string {
	return getGroupKey(record, aa.groupBy)
}
