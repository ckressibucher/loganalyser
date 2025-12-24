package types

import (
	"fmt"
	"time"
)

// FieldType represents the type of a field value
type FieldType int

const (
	FieldTypeString FieldType = iota
	FieldTypeInt
	FieldTypeFloat
	FieldTypeTimestamp
)

// Field represents a single field in a record
type Field struct {
	Name  string
	Type  FieldType
	Value interface{}
}

// Record represents a log entry with named fields accessible by name and index
type Record struct {
	fields     []Field
	fieldIndex map[string]int // maps field name to index in fields slice
}

// NewRecord creates a new empty record
func NewRecord() *Record {
	return &Record{
		fields:     make([]Field, 0),
		fieldIndex: make(map[string]int),
	}
}

// AddField adds a field to the record
func (r *Record) AddField(name string, fieldType FieldType, value interface{}) {
	// Check if field already exists
	if idx, exists := r.fieldIndex[name]; exists {
		r.fields[idx] = Field{Name: name, Type: fieldType, Value: value}
		return
	}

	// Add new field
	r.fieldIndex[name] = len(r.fields)
	r.fields = append(r.fields, Field{Name: name, Type: fieldType, Value: value})
}

// GetField returns a field by name
func (r *Record) GetField(name string) (*Field, bool) {
	idx, exists := r.fieldIndex[name]
	if !exists {
		return nil, false
	}
	return &r.fields[idx], true
}

// GetFieldByIndex returns a field by index
func (r *Record) GetFieldByIndex(idx int) (*Field, bool) {
	if idx < 0 || idx >= len(r.fields) {
		return nil, false
	}
	return &r.fields[idx], true
}

// GetValue returns the value of a field by name
func (r *Record) GetValue(name string) (interface{}, bool) {
	field, exists := r.GetField(name)
	if !exists {
		return nil, false
	}
	return field.Value, true
}

// GetValueByIndex returns the value of a field by index
func (r *Record) GetValueByIndex(idx int) (interface{}, bool) {
	field, exists := r.GetFieldByIndex(idx)
	if !exists {
		return nil, false
	}
	return field.Value, true
}

// GetString returns the string value of a field by name
func (r *Record) GetString(name string) (string, bool) {
	value, exists := r.GetValue(name)
	if !exists {
		return "", false
	}
	if str, ok := value.(string); ok {
		return str, true
	}
	return fmt.Sprintf("%v", value), true
}

// GetInt returns the int value of a field by name
func (r *Record) GetInt(name string) (int64, bool) {
	value, exists := r.GetValue(name)
	if !exists {
		return 0, false
	}
	switch v := value.(type) {
	case int:
		return int64(v), true
	case int8:
		return int64(v), true
	case int16:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case uint:
		return int64(v), true
	case uint8:
		return int64(v), true
	case uint16:
		return int64(v), true
	case uint32:
		return int64(v), true
	case uint64:
		return int64(v), true
	default:
		return 0, false
	}
}

// GetFloat returns the float value of a field by name
func (r *Record) GetFloat(name string) (float64, bool) {
	value, exists := r.GetValue(name)
	if !exists {
		return 0, false
	}
	switch v := value.(type) {
	case float32:
		return float64(v), true
	case float64:
		return v, true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	default:
		return 0, false
	}
}

// GetTimestamp returns the timestamp value of a field by name
func (r *Record) GetTimestamp(name string) (time.Time, bool) {
	value, exists := r.GetValue(name)
	if !exists {
		return time.Time{}, false
	}
	if ts, ok := value.(time.Time); ok {
		return ts, true
	}
	return time.Time{}, false
}

// FieldCount returns the number of fields in the record
func (r *Record) FieldCount() int {
	return len(r.fields)
}

// FieldNames returns all field names in the record
func (r *Record) FieldNames() []string {
	names := make([]string, len(r.fields))
	for i, field := range r.fields {
		names[i] = field.Name
	}
	return names
}

// Fields returns all fields in the record
func (r *Record) Fields() []Field {
	return r.fields
}

// Clone creates a deep copy of the record
func (r *Record) Clone() *Record {
	newRecord := NewRecord()
	for _, field := range r.fields {
		newRecord.AddField(field.Name, field.Type, field.Value)
	}
	return newRecord
}
