package parsers

import (
	"github.com/ckressibucher/loganalyser/internal/types"
	"strings"
)

// KeyValueParser parses KEY=VALUE format (one per line, multiple lines per record)
type KeyValueParser struct {
	separator      string
	trimWhitespace bool
	handleQuotes   bool
}

// NewKeyValueParser creates a new key-value parser
func NewKeyValueParser(config map[string]interface{}) (*KeyValueParser, error) {
	kvp := &KeyValueParser{
		separator:      "=",
		trimWhitespace: true,
		handleQuotes:   true,
	}

	if sep, ok := config["separator"].(string); ok {
		kvp.separator = sep
	}

	if trim, ok := config["trim_whitespace"].(bool); ok {
		kvp.trimWhitespace = trim
	}

	if handle, ok := config["handle_quotes"].(bool); ok {
		kvp.handleQuotes = handle
	}

	return kvp, nil
}

// Process implements Processor interface
func (kvp *KeyValueParser) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Get the block to parse (should be multi-line)
			var text string
			if block, exists := record.GetValue("block"); exists {
				text, _ = block.(string)
			} else if line, exists := record.GetValue("line"); exists {
				text, _ = line.(string)
			} else {
				continue
			}

			// Split into lines
			lines := strings.Split(text, "\n")

			// Create new record with parsed key-value pairs
			newRecord := types.NewRecord()

			for _, line := range lines {
				line = strings.TrimRight(line, "\r")
				if kvp.trimWhitespace {
					line = strings.TrimSpace(line)
				}

				if line == "" {
					continue
				}

				// Find separator
				idx := strings.Index(line, kvp.separator)
				if idx == -1 {
					// No separator found, skip or add as field with empty value
					continue
				}

				key := line[:idx]
				value := line[idx+len(kvp.separator):]

				if kvp.trimWhitespace {
					key = strings.TrimSpace(key)
					value = strings.TrimSpace(value)
				}

				// Handle quotes if enabled
				if kvp.handleQuotes {
					value = kvp.unquote(value)
				}

				// Add field to record
				newRecord.AddField(key, types.FieldTypeString, value)
			}

			// Only output if we parsed at least one field
			if newRecord.FieldCount() > 0 {
				output <- newRecord
			}
		}
	}()

	return output
}

// unquote removes surrounding quotes from a string
func (kvp *KeyValueParser) unquote(s string) string {
	if len(s) < 2 {
		return s
	}

	// Check for double quotes
	if s[0] == '"' && s[len(s)-1] == '"' {
		return s[1 : len(s)-1]
	}

	// Check for single quotes
	if s[0] == '\'' && s[len(s)-1] == '\'' {
		return s[1 : len(s)-1]
	}

	return s
}
