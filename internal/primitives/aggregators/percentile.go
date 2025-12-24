package aggregators

import (
	"fmt"
	"sort"

	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// PercentileAggregator calculates percentiles (p50, p95, p99, etc.)
type PercentileAggregator struct {
	fieldName   string
	percentiles []float64
	groupBy     []string
}

// NewPercentileAggregator creates a new percentile aggregator
func NewPercentileAggregator(config map[string]interface{}) (*PercentileAggregator, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	pa := &PercentileAggregator{
		fieldName:   fieldName,
		percentiles: []float64{50.0, 95.0, 99.0}, // Default percentiles
		groupBy:     make([]string, 0),
	}

	if percs, ok := config["percentiles"].([]interface{}); ok {
		pa.percentiles = make([]float64, 0, len(percs))
		for _, p := range percs {
			if f, ok := p.(float64); ok {
				pa.percentiles = append(pa.percentiles, f)
			} else if i, ok := p.(int64); ok {
				pa.percentiles = append(pa.percentiles, float64(i))
			}
		}
	}

	if groupBy, ok := config["group_by"].([]interface{}); ok {
		for _, g := range groupBy {
			if name, ok := g.(string); ok {
				pa.groupBy = append(pa.groupBy, name)
			}
		}
	} else if groupBy, ok := config["group_by"].(string); ok {
		pa.groupBy = []string{groupBy}
	}

	return pa, nil
}

// Process implements Processor interface
func (pa *PercentileAggregator) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		// Collect values by group
		valuesByGroup := make(map[string][]float64)

		for record := range input {
			key := pa.getGroupKey(record)

			// Get field value
			value, exists := record.GetFloat(pa.fieldName)
			if !exists {
				// Try as int
				intValue, exists := record.GetInt(pa.fieldName)
				if !exists {
					continue // Skip non-numeric values
				}
				value = float64(intValue)
			}

			valuesByGroup[key] = append(valuesByGroup[key], value)
		}

		// Calculate percentiles for each group
		for key, values := range valuesByGroup {
			if len(values) == 0 {
				continue
			}

			// Sort values
			sorted := make([]float64, len(values))
			copy(sorted, values)
			sort.Float64s(sorted)

			// Create record for this group
			newRecord := types.NewRecord()

			// Add group fields if grouping
			if len(pa.groupBy) > 0 {
				parts := splitGroupKey(key)
				for _, part := range parts {
					if len(part) == 2 {
						newRecord.AddField(part[0], types.FieldTypeString, part[1])
					}
				}
			}

			// Calculate and add percentiles
			for _, percentile := range pa.percentiles {
				value := CalculatePercentile(sorted, percentile)
				fieldName := fmt.Sprintf("p%.0f", percentile)
				newRecord.AddField(fieldName, types.FieldTypeFloat, value)
			}

			output <- newRecord
		}
	}()

	return output
}

// CalculatePercentile calculates the percentile value from a sorted slice
// Exported for reuse in other aggregators (e.g., boxplot)
func CalculatePercentile(sorted []float64, percentile float64) float64 {
	if len(sorted) == 0 {
		return 0
	}

	if len(sorted) == 1 {
		return sorted[0]
	}

	// Linear interpolation method
	index := (percentile / 100.0) * float64(len(sorted)-1)
	lower := int(index)
	upper := lower + 1

	if upper >= len(sorted) {
		return sorted[len(sorted)-1]
	}

	weight := index - float64(lower)
	return sorted[lower]*(1-weight) + sorted[upper]*weight
}

// getGroupKey generates a key for grouping
func (pa *PercentileAggregator) getGroupKey(record *types.Record) string {
	return getGroupKey(record, pa.groupBy)
}
