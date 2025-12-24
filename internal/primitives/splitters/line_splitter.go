package splitters

import (
	"bufio"
	"io"

	"github.com/ckressibucher/loganalyser/internal/types"
)

// LineSplitter splits input by newlines, one line per record
type LineSplitter struct {
	reader    io.Reader
	delimiter string
}

// NewLineSplitter creates a new line splitter that reads from io.Reader
func NewLineSplitter(reader io.Reader, config map[string]interface{}) (*LineSplitter, error) {
	ls := &LineSplitter{
		reader:    reader,
		delimiter: "\n",
	}

	if delim, ok := config["delimiter"].(string); ok {
		ls.delimiter = delim
	}

	return ls, nil
}

// Stream implements Source interface
func (ls *LineSplitter) Stream() types.Stream {
	ch := make(chan *types.Record, 100)

	go func() {
		defer close(ch)

		if ls.delimiter == "\n" {
			// Optimize for newline: use bufio.Scanner
			scanner := bufio.NewScanner(ls.reader)
			for scanner.Scan() {
				line := scanner.Text()
				record := types.NewRecord()
				record.AddField("line", types.FieldTypeString, line)
				ch <- record
			}
		} else {
			// For other delimiters, read all and split
			// Note: This is less efficient but handles custom delimiters
			data, err := io.ReadAll(ls.reader)
			if err != nil {
				return
			}

			lines := splitString(string(data), ls.delimiter)
			for _, line := range lines {
				if line == "" {
					continue
				}
				record := types.NewRecord()
				record.AddField("line", types.FieldTypeString, line)
				ch <- record
			}
		}
	}()

	return ch
}

// splitString splits a string by delimiter
func splitString(s, delim string) []string {
	if delim == "\n" {
		// Optimize for newline
		var lines []string
		start := 0
		for i := 0; i < len(s); i++ {
			if s[i] == '\n' {
				lines = append(lines, s[start:i])
				start = i + 1
			}
		}
		if start < len(s) {
			lines = append(lines, s[start:])
		}
		return lines
	}

	// General case
	var parts []string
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
