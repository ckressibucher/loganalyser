package sorters

import (
	"sort"
	"time"

	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// FieldSorter sorts records by field value
type FieldSorter struct {
	fieldName string
	order     string // "asc" or "desc"
	fieldType string // "string", "numeric", "timestamp"
}

// NewFieldSorter creates a new field sorter
func NewFieldSorter(config map[string]interface{}) (*FieldSorter, error) {
	fieldName, ok := config["field_name"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "field_name", Message: "field_name is required"}
	}

	fs := &FieldSorter{
		fieldName: fieldName,
		order:     "asc",    // Default
		fieldType: "string", // Default
	}

	if order, ok := config["order"].(string); ok {
		if order != "asc" && order != "desc" {
			return nil, &primitives.ConfigError{Field: "order", Message: "order must be 'asc' or 'desc'"}
		}
		fs.order = order
	}

	if fieldType, ok := config["field_type"].(string); ok {
		if fieldType != "string" && fieldType != "numeric" && fieldType != "timestamp" {
			return nil, &primitives.ConfigError{Field: "field_type", Message: "field_type must be 'string', 'numeric', or 'timestamp'"}
		}
		fs.fieldType = fieldType
	}

	return fs, nil
}

// Process implements Processor interface
func (fs *FieldSorter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		// Collect all records
		var records []*types.Record
		for record := range input {
			records = append(records, record)
		}

		// Sort records
		switch fs.fieldType {
		case "numeric":
			sort.Slice(records, func(i, j int) bool {
				valI, _ := fs.getNumericValue(records[i])
				valJ, _ := fs.getNumericValue(records[j])
				if fs.order == "asc" {
					return valI < valJ
				}
				return valI > valJ
			})
		case "timestamp":
			sort.Slice(records, func(i, j int) bool {
				valI, _ := fs.getTimestampValue(records[i])
				valJ, _ := fs.getTimestampValue(records[j])
				if fs.order == "asc" {
					return valI.Before(valJ)
				}
				return valI.After(valJ)
			})
		default: // string
			sort.Slice(records, func(i, j int) bool {
				valI, _ := records[i].GetString(fs.fieldName)
				valJ, _ := records[j].GetString(fs.fieldName)
				if fs.order == "asc" {
					return valI < valJ
				}
				return valI > valJ
			})
		}

		// Output sorted records
		for _, record := range records {
			output <- record
		}
	}()

	return output
}

// getNumericValue gets numeric value from record
func (fs *FieldSorter) getNumericValue(record *types.Record) (float64, bool) {
	value, exists := record.GetFloat(fs.fieldName)
	if exists {
		return value, true
	}

	intValue, exists := record.GetInt(fs.fieldName)
	if exists {
		return float64(intValue), true
	}

	return 0, false
}

// getTimestampValue gets timestamp value from record
func (fs *FieldSorter) getTimestampValue(record *types.Record) (time.Time, bool) {
	timestamp, exists := record.GetTimestamp(fs.fieldName)
	if exists {
		return timestamp, true
	}

	// Try to parse from string
	timeStr, exists := record.GetString(fs.fieldName)
	if !exists {
		return time.Time{}, false
	}

	// Try common formats
	var err error
	timestamp, err = time.Parse(time.RFC3339, timeStr)
	if err == nil {
		return timestamp, true
	}

	timestamp, err = time.Parse("2006-01-02T15:04:05Z07:00", timeStr)
	if err == nil {
		return timestamp, true
	}

	return time.Time{}, false
}
