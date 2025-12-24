package splitters

import (
	"bufio"
	"github.com/ckressibucher/loganalyser/internal/types"
	"io"
	"strings"
)

// BlankLineSplitter splits input by blank lines (one or more consecutive empty lines)
type BlankLineSplitter struct {
	reader             io.Reader
	minBlankLines      int
	preserveEmptyLines bool
}

// NewBlankLineSplitter creates a new blank line splitter that reads from io.Reader
func NewBlankLineSplitter(reader io.Reader, config map[string]interface{}) (*BlankLineSplitter, error) {
	bls := &BlankLineSplitter{
		reader:             reader,
		minBlankLines:      1,
		preserveEmptyLines: false,
	}

	if min, ok := config["min_blank_lines"].(int64); ok {
		bls.minBlankLines = int(min)
	}

	if preserve, ok := config["preserve_empty_lines"].(bool); ok {
		bls.preserveEmptyLines = preserve
	}

	return bls, nil
}

// Stream implements Source interface
func (bls *BlankLineSplitter) Stream() types.Stream {
	ch := make(chan *types.Record, 100)

	go func() {
		defer close(ch)
		scanner := bufio.NewScanner(bls.reader)
		var currentBlock strings.Builder
		blankLineCount := 0

		for scanner.Scan() {
			line := scanner.Text()
			trimmed := strings.TrimSpace(line)

			if trimmed == "" {
				blankLineCount++
				if blankLineCount >= bls.minBlankLines {
					// End of block
					if currentBlock.Len() > 0 {
						block := strings.TrimRight(currentBlock.String(), "\n")
						if bls.preserveEmptyLines || strings.TrimSpace(block) != "" {
							record := types.NewRecord()
							record.AddField("block", types.FieldTypeString, block)
							ch <- record
						}
						currentBlock.Reset()
					}
					blankLineCount = 0
				} else {
					currentBlock.WriteString(line)
					currentBlock.WriteString("\n")
				}
			} else {
				blankLineCount = 0
				currentBlock.WriteString(line)
				currentBlock.WriteString("\n")
			}
		}

		// Add final block if any
		if currentBlock.Len() > 0 {
			block := strings.TrimRight(currentBlock.String(), "\n")
			if bls.preserveEmptyLines || strings.TrimSpace(block) != "" {
				record := types.NewRecord()
				record.AddField("block", types.FieldTypeString, block)
				ch <- record
			}
		}
	}()

	return ch
}
