package parsers

import (
	"fmt"
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
	"regexp"
)

// RegexParser parses log entries using regex patterns with named groups
type RegexParser struct {
	pattern    *regexp.Regexp
	fieldNames []string
}

// NewRegexParser creates a new regex parser
func NewRegexParser(config map[string]interface{}) (*RegexParser, error) {
	patternStr, ok := config["pattern"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "pattern", Message: "pattern is required"}
	}

	pattern, err := regexp.Compile(patternStr)
	if err != nil {
		return nil, &primitives.ConfigError{Field: "pattern", Message: "invalid regex pattern: " + err.Error()}
	}

	rp := &RegexParser{
		pattern:    pattern,
		fieldNames: make([]string, 0),
	}

	// Get field names from config or extract from regex named groups
	if fields, ok := config["field_names"].([]interface{}); ok {
		for _, f := range fields {
			if name, ok := f.(string); ok {
				rp.fieldNames = append(rp.fieldNames, name)
			}
		}
	} else {
		// Extract named groups from regex
		rp.fieldNames = pattern.SubexpNames()[1:] // Skip first element (full match)
	}

	return rp, nil
}

// Process implements Processor interface
func (rp *RegexParser) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		for record := range input {
			// Get the line/block to parse
			var text string
			if line, exists := record.GetValue("line"); exists {
				text, _ = line.(string)
			} else if block, exists := record.GetValue("block"); exists {
				text, _ = block.(string)
			} else {
				continue
			}

			// Match regex
			matches := rp.pattern.FindStringSubmatch(text)
			if matches == nil {
				// No match, skip
				continue
			}

			// Create new record with parsed fields
			newRecord := types.NewRecord()

			// Add all matched groups
			for i, match := range matches[1:] { // Skip full match
				if i < len(rp.fieldNames) {
					fieldName := rp.fieldNames[i]
					if fieldName == "" {
						fieldName = fmt.Sprintf("field_%d", i)
					}
					newRecord.AddField(fieldName, types.FieldTypeString, match)
				}
			}

			output <- newRecord
		}
	}()

	return output
}
