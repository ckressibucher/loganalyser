package parsers

import (
	"fmt"
	"github.com/ckressibucher/loganalyser/internal/types"
	"strings"
)

// DelimitedParser parses space/tab/comma delimited logs
type DelimitedParser struct {
	delimiter  string
	fieldNames []string
	skipEmpty  bool
}

// NewDelimitedParser creates a new delimited parser
func NewDelimitedParser(config map[string]interface{}) (*DelimitedParser, error) {
	dp := &DelimitedParser{
		delimiter:  " ",
		fieldNames: make([]string, 0),
		skipEmpty:  false,
	}

	if delim, ok := config["delimiter"].(string); ok {
		dp.delimiter = delim
	}

	if fields, ok := config["field_names"].([]interface{}); ok {
		for _, f := range fields {
			if name, ok := f.(string); ok {
				dp.fieldNames = append(dp.fieldNames, name)
			}
		}
	}

	if skip, ok := config["skip_empty"].(bool); ok {
		dp.skipEmpty = skip
	}

	return dp, nil
}

// Process implements Processor interface
func (dp *DelimitedParser) Process(input types.Stream) types.Stream {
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

			// Split by delimiter
			var parts []string
			if dp.delimiter == " " {
				// Special handling for space: split on whitespace
				parts = strings.Fields(text)
			} else {
				parts = strings.Split(text, dp.delimiter)
			}

			// Filter empty parts if needed
			if dp.skipEmpty {
				filtered := make([]string, 0, len(parts))
				for _, part := range parts {
					if strings.TrimSpace(part) != "" {
						filtered = append(filtered, part)
					}
				}
				parts = filtered
			}

			// Create new record with parsed fields
			newRecord := types.NewRecord()

			for i, part := range parts {
				fieldName := fmt.Sprintf("field_%d", i)
				if i < len(dp.fieldNames) {
					fieldName = dp.fieldNames[i]
				}
				newRecord.AddField(fieldName, types.FieldTypeString, part)
			}

			output <- newRecord
		}
	}()

	return output
}
