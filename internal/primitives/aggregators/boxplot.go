package aggregators

import (
	"sort"
	"strconv"
	"strings"

	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// BoxplotAggregator calculates box plot statistics (five-number summary + whiskers) of numeric field, optionally grouped by fields
type BoxplotAggregator struct {
	fieldName      string
	groupBy        []string
	retainOutliers bool
}

// NewBoxplotAggregator creates a new boxplot aggregator
func NewBoxplotAggregator(config map[string]interface{}) (*BoxplotAggregator, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	ba := &BoxplotAggregator{
		fieldName:      fieldName,
		groupBy:        make([]string, 0),
		retainOutliers: false, // Default
	}

	if groupBy, ok := config["group_by"].([]interface{}); ok {
		for _, g := range groupBy {
			if name, ok := g.(string); ok {
				ba.groupBy = append(ba.groupBy, name)
			}
		}
	} else if groupBy, ok := config["group_by"].(string); ok {
		ba.groupBy = []string{groupBy}
	}

	if retainOutliers, ok := config["retain_outliers"].(bool); ok {
		ba.retainOutliers = retainOutliers
	}

	return ba, nil
}

// Process implements Processor interface
func (ba *BoxplotAggregator) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		// Collect all values per group
		valuesByGroup := make(map[string][]float64)
		// Store a sample record per group to preserve other fields (e.g., window_end)
		sampleRecords := make(map[string]*types.Record)

		// First pass: collect all values
		for record := range input {
			key := ba.getGroupKey(record)

			// Get field value
			value, exists := record.GetFloat(ba.fieldName)
			if !exists {
				// Try as int
				intValue, exists := record.GetInt(ba.fieldName)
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

		// Second pass: calculate box plot statistics for each group
		for key, values := range valuesByGroup {
			if len(values) == 0 {
				continue
			}

			// Sort values for percentile calculation
			sorted := make([]float64, len(values))
			copy(sorted, values)
			sort.Float64s(sorted)

			// Calculate five-number summary
			min := sorted[0]
			max := sorted[len(sorted)-1]
			q1 := CalculatePercentile(sorted, 25.0)
			median := CalculatePercentile(sorted, 50.0)
			q3 := CalculatePercentile(sorted, 75.0)

			// Calculate IQR
			iqr := q3 - q1

			// Calculate whisker bounds using 1.5*IQR rule
			lowerBound := q1 - 1.5*iqr
			upperBound := q3 + 1.5*iqr

			// Find lower whisker (lowest value >= lowerBound, but not below actual min)
			lowerWhisker := min
			for _, v := range sorted {
				if v >= lowerBound {
					lowerWhisker = v
					break
				}
			}

			// Find upper whisker (highest value <= upperBound, but not above actual max)
			upperWhisker := max
			for i := len(sorted) - 1; i >= 0; i-- {
				if sorted[i] <= upperBound {
					upperWhisker = sorted[i]
					break
				}
			}

			// Collect outliers if requested
			var outliersStr string
			if ba.retainOutliers {
				var outliers []string
				for _, v := range sorted {
					if v < lowerWhisker || v > upperWhisker {
						outliers = append(outliers, strconv.FormatFloat(v, 'f', -1, 64))
					}
				}
				outliersStr = strings.Join(outliers, ",")
			}

			// Create output record
			newRecord := types.NewRecord()

			// Preserve fields from sample record (including group fields with original types)
			if sampleRecord, exists := sampleRecords[key]; exists {
				for _, field := range sampleRecord.Fields() {
					// Skip the aggregated field
					if field.Name == ba.fieldName {
						continue
					}
					// Preserve all fields including group fields with their original types
					newRecord.AddField(field.Name, field.Type, field.Value)
				}
			} else {
				// Fallback: add group fields as strings if no sample record
				if len(ba.groupBy) > 0 {
					parts := splitGroupKey(key)
					for _, part := range parts {
						if len(part) == 2 {
							newRecord.AddField(part[0], types.FieldTypeString, part[1])
						}
					}
				}
			}

			// Add box plot statistics
			newRecord.AddField("min", types.FieldTypeFloat, min)
			newRecord.AddField("q1", types.FieldTypeFloat, q1)
			newRecord.AddField("median", types.FieldTypeFloat, median)
			newRecord.AddField("q3", types.FieldTypeFloat, q3)
			newRecord.AddField("max", types.FieldTypeFloat, max)
			newRecord.AddField("iqr", types.FieldTypeFloat, iqr)
			newRecord.AddField("lower_whisker", types.FieldTypeFloat, lowerWhisker)
			newRecord.AddField("upper_whisker", types.FieldTypeFloat, upperWhisker)

			// Add outliers field if requested
			if ba.retainOutliers {
				newRecord.AddField("outliers", types.FieldTypeString, outliersStr)
			}

			output <- newRecord
		}
	}()

	return output
}

// getGroupKey generates a key for grouping
func (ba *BoxplotAggregator) getGroupKey(record *types.Record) string {
	return getGroupKey(record, ba.groupBy)
}
