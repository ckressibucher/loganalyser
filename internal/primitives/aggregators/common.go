package aggregators

import (
	"github.com/ckressibucher/loganalyser/internal/types"
)

// splitGroupKey splits a group key into field name-value pairs
func splitGroupKey(key string) [][]string {
	if key == "" {
		return nil
	}

	parts := make([][]string, 0)
	pairs := splitString(key, "|")
	for _, pair := range pairs {
		kv := splitString(pair, "=")
		if len(kv) == 2 {
			parts = append(parts, kv)
		}
	}
	return parts
}

// joinGroupKey joins field name-value pairs into a key
func joinGroupKey(parts []string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for i := 1; i < len(parts); i++ {
		result += "|" + parts[i]
	}
	return result
}

// splitString splits a string by delimiter
func splitString(s, delim string) []string {
	if delim == "" {
		return []string{s}
	}
	parts := make([]string, 0)
	start := 0
	for i := 0; i <= len(s)-len(delim); i++ {
		if s[i:i+len(delim)] == delim {
			parts = append(parts, s[start:i])
			start = i + len(delim)
			i += len(delim) - 1
		}
	}
	if start < len(s) {
		parts = append(parts, s[start:])
	}
	return parts
}

// getGroupKey generates a key for grouping
func getGroupKey(record *types.Record, groupBy []string) string {
	if len(groupBy) == 0 {
		return ""
	}

	keyParts := make([]string, len(groupBy))
	for i, fieldName := range groupBy {
		value, _ := record.GetString(fieldName)
		keyParts[i] = fieldName + "=" + value
	}

	return joinGroupKey(keyParts)
}
