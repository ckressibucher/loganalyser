package timewindows

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
	"time"
)

// TumblingWindow groups records into fixed-size, non-overlapping time intervals
type TumblingWindow struct {
	duration  time.Duration
	timeField string
}

// NewTumblingWindow creates a new tumbling window
func NewTumblingWindow(config map[string]interface{}) (*TumblingWindow, error) {
	durationStr, ok := config["duration"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "duration", Message: "duration is required (e.g., '1h', '5m', '30s')"}
	}

	duration, err := time.ParseDuration(durationStr)
	if err != nil {
		return nil, &primitives.ConfigError{Field: "duration", Message: "invalid duration format: " + err.Error()}
	}

	timeField, ok := config["time_field"].(string)
	if !ok {
		timeField = "timestamp" // Default
	}

	return &TumblingWindow{
		duration:  duration,
		timeField: timeField,
	}, nil
}

// Process implements Processor interface
func (tw *TumblingWindow) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		// Collect records by window
		windows := make(map[int64][]*types.Record)

		for record := range input {
			// Get timestamp
			timestamp, exists := record.GetTimestamp(tw.timeField)
			if !exists {
				// Try to parse from string
				timeStr, exists := record.GetString(tw.timeField)
				if !exists {
					continue // Skip records without timestamp
				}

				// Try common formats
				var err error
				timestamp, err = time.Parse(time.RFC3339, timeStr)
				if err != nil {
					timestamp, err = time.Parse("2006-01-02T15:04:05Z07:00", timeStr)
					if err != nil {
						continue // Skip if can't parse
					}
				}
			}

			// Calculate window start
			windowStart := tw.getWindowStart(timestamp)

			// Add to window
			windows[windowStart] = append(windows[windowStart], record)
		}

		// Output records grouped by window
		for windowStart, records := range windows {
			windowTime := time.Unix(0, windowStart)
			for _, record := range records {
				// Add window information to record
				newRecord := record.Clone()
				newRecord.AddField("window_start", types.FieldTypeTimestamp, windowTime)
				newRecord.AddField("window_end", types.FieldTypeTimestamp, windowTime.Add(tw.duration))
				output <- newRecord
			}
		}
	}()

	return output
}

// getWindowStart calculates the start of the window for a given timestamp
func (tw *TumblingWindow) getWindowStart(timestamp time.Time) int64 {
	// Truncate to window duration
	windowStart := timestamp.Truncate(tw.duration)
	return windowStart.UnixNano()
}
