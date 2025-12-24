package aggregators

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// GroupByAggregator groups records by field values
// This is typically used in combination with other aggregators
type GroupByAggregator struct {
	groupBy []string
}

// NewGroupByAggregator creates a new group by aggregator
func NewGroupByAggregator(config map[string]interface{}) (*GroupByAggregator, error) {
	gba := &GroupByAggregator{
		groupBy: make([]string, 0),
	}

	if groupBy, ok := config["group_by"].([]interface{}); ok {
		for _, g := range groupBy {
			if name, ok := g.(string); ok {
				gba.groupBy = append(gba.groupBy, name)
			}
		}
	} else if groupBy, ok := config["group_by"].(string); ok {
		gba.groupBy = []string{groupBy}
	}

	if len(gba.groupBy) == 0 {
		return nil, &primitives.ConfigError{Field: "group_by", Message: "group_by is required"}
	}

	return gba, nil
}

// Process implements Processor interface
func (gba *GroupByAggregator) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		// Group records by key
		groups := make(map[string][]*types.Record)

		for record := range input {
			key := gba.getGroupKey(record)
			groups[key] = append(groups[key], record)
		}

		// Output one record per group (first record in each group)
		// In practice, this would be used with other aggregators
		for _, records := range groups {
			if len(records) > 0 {
				// Output the first record as representative
				// In a real implementation, you might want to combine fields
				output <- records[0]
			}
		}
	}()

	return output
}

// getGroupKey generates a key for grouping
func (gba *GroupByAggregator) getGroupKey(record *types.Record) string {
	return getGroupKey(record, gba.groupBy)
}
