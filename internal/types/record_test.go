package types

import (
	"testing"
	"time"
)

func TestNewRecord(t *testing.T) {
	record := NewRecord()
	if record == nil {
		t.Fatal("NewRecord returned nil")
	}
	if record.FieldCount() != 0 {
		t.Errorf("Expected 0 fields, got %d", record.FieldCount())
	}
}

func TestAddField(t *testing.T) {
	record := NewRecord()
	record.AddField("name", FieldTypeString, "test")

	if record.FieldCount() != 1 {
		t.Errorf("Expected 1 field, got %d", record.FieldCount())
	}

	value, exists := record.GetValue("name")
	if !exists {
		t.Fatal("Field 'name' should exist")
	}
	if value != "test" {
		t.Errorf("Expected 'test', got %v", value)
	}
}

func TestGetFieldByIndex(t *testing.T) {
	record := NewRecord()
	record.AddField("first", FieldTypeString, "value1")
	record.AddField("second", FieldTypeInt, int64(42))

	field, exists := record.GetFieldByIndex(0)
	if !exists {
		t.Fatal("Field at index 0 should exist")
	}
	if field.Name != "first" {
		t.Errorf("Expected 'first', got %s", field.Name)
	}

	field, exists = record.GetFieldByIndex(1)
	if !exists {
		t.Fatal("Field at index 1 should exist")
	}
	if field.Name != "second" {
		t.Errorf("Expected 'second', got %s", field.Name)
	}
}

func TestGetInt(t *testing.T) {
	record := NewRecord()
	record.AddField("count", FieldTypeInt, int64(100))

	value, exists := record.GetInt("count")
	if !exists {
		t.Fatal("Field 'count' should exist")
	}
	if value != 100 {
		t.Errorf("Expected 100, got %d", value)
	}
}

func TestGetFloat(t *testing.T) {
	record := NewRecord()
	record.AddField("rate", FieldTypeFloat, 3.14)

	value, exists := record.GetFloat("rate")
	if !exists {
		t.Fatal("Field 'rate' should exist")
	}
	if value != 3.14 {
		t.Errorf("Expected 3.14, got %f", value)
	}
}

func TestGetTimestamp(t *testing.T) {
	record := NewRecord()
	now := time.Now()
	record.AddField("time", FieldTypeTimestamp, now)

	value, exists := record.GetTimestamp("time")
	if !exists {
		t.Fatal("Field 'time' should exist")
	}
	if !value.Equal(now) {
		t.Errorf("Expected %v, got %v", now, value)
	}
}

func TestClone(t *testing.T) {
	record := NewRecord()
	record.AddField("test", FieldTypeString, "value")

	cloned := record.Clone()
	if cloned.FieldCount() != 1 {
		t.Errorf("Expected 1 field, got %d", cloned.FieldCount())
	}

	value, _ := cloned.GetString("test")
	if value != "value" {
		t.Errorf("Expected 'value', got %s", value)
	}

	// Modify original, cloned should be unaffected
	record.AddField("new", FieldTypeString, "newvalue")
	if cloned.FieldCount() != 1 {
		t.Error("Cloned record should not be affected by original changes")
	}
}
