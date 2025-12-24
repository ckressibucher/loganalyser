package aggregators

import (
	"math"

	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// StatsAggregator calculates statistics (average, standard deviation, min, max) of numeric field, optionally grouped by fields
type StatsAggregator struct {
	fieldName string
	groupBy   []string
}

// NewStatsAggregator creates a new stats aggregator
func NewStatsAggregator(config map[string]interface{}) (*StatsAggregator, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	sa := &StatsAggregator{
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
func (sa *StatsAggregator) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		// Collect all values per group for stddev calculation
		valuesByGroup := make(map[string][]float64)
		// Store a sample record per group to preserve other fields (e.g., window_end)
		sampleRecords := make(map[string]*types.Record)

		// First pass: collect all values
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

			valuesByGroup[key] = append(valuesByGroup[key], value)
			// Store first record as sample for preserving other fields
			if _, exists := sampleRecords[key]; !exists {
				sampleRecords[key] = record
			}
		}

		// Second pass: calculate statistics for each group
		for key, values := range valuesByGroup {
			if len(values) == 0 {
				continue
			}

			// Calculate statistics
			sum := 0.0
			min := values[0]
			max := values[0]

			for _, v := range values {
				sum += v
				if v < min {
					min = v
				}
				if v > max {
					max = v
				}
			}

			count := float64(len(values))
			average := sum / count

			// Calculate standard deviation (sample stddev with n-1)
			var stddev float64
			if len(values) > 1 {
				sumSquaredDiffs := 0.0
				for _, v := range values {
					diff := v - average
					sumSquaredDiffs += diff * diff
				}
				variance := sumSquaredDiffs / (count - 1.0)
				stddev = math.Sqrt(variance)
			} else {
				// Single value: stddev is 0
				stddev = 0.0
			}

			// Create output record
			newRecord := types.NewRecord()

			// Preserve fields from sample record (including group fields with original types)
			if sampleRecord, exists := sampleRecords[key]; exists {
				for _, field := range sampleRecord.Fields() {
					// Skip the aggregated field
					if field.Name == sa.fieldName {
						continue
					}
					// Preserve all fields including group fields with their original types
					newRecord.AddField(field.Name, field.Type, field.Value)
				}
			} else {
				// Fallback: add group fields as strings if no sample record
				if len(sa.groupBy) > 0 {
					parts := splitGroupKey(key)
					for _, part := range parts {
						if len(part) == 2 {
							newRecord.AddField(part[0], types.FieldTypeString, part[1])
						}
					}
				}
			}

			// Add statistics
			newRecord.AddField("average", types.FieldTypeFloat, average)
			newRecord.AddField("stddev", types.FieldTypeFloat, stddev)
			newRecord.AddField("min", types.FieldTypeFloat, min)
			newRecord.AddField("max", types.FieldTypeFloat, max)

			output <- newRecord
		}
	}()

	return output
}

// getGroupKey generates a key for grouping
func (sa *StatsAggregator) getGroupKey(record *types.Record) string {
	return getGroupKey(record, sa.groupBy)
}
