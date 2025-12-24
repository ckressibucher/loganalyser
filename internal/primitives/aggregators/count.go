package aggregators

import (
	"github.com/ckressibucher/loganalyser/internal/types"
)

// CountAggregator counts records, optionally grouped by fields
type CountAggregator struct {
	groupBy []string
}

// NewCountAggregator creates a new count aggregator
func NewCountAggregator(config map[string]interface{}) (*CountAggregator, error) {
	ca := &CountAggregator{
		groupBy: make([]string, 0),
	}

	if groupBy, ok := config["group_by"].([]interface{}); ok {
		for _, g := range groupBy {
			if name, ok := g.(string); ok {
				ca.groupBy = append(ca.groupBy, name)
			}
		}
	} else if groupBy, ok := config["group_by"].(string); ok {
		// Single field
		ca.groupBy = []string{groupBy}
	}

	return ca, nil
}

// Process implements Processor interface
func (ca *CountAggregator) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		counts := make(map[string]int64)

		// Collect counts
		for record := range input {
			key := ca.getGroupKey(record)
			counts[key]++
		}

		// Output aggregated results
		for key, count := range counts {
			newRecord := types.NewRecord()

			// Add group fields if grouping
			if len(ca.groupBy) > 0 {
				// Parse key to extract group values
				// Key format: "field1=value1|field2=value2"
				parts := splitGroupKey(key)
				for _, part := range parts {
					if len(part) == 2 {
						newRecord.AddField(part[0], types.FieldTypeString, part[1])
					}
				}
			}

			// Add count
			newRecord.AddField("count", types.FieldTypeInt, count)

			output <- newRecord
		}
	}()

	return output
}

// getGroupKey generates a key for grouping
func (ca *CountAggregator) getGroupKey(record *types.Record) string {
	return getGroupKey(record, ca.groupBy)
}
