package timewindows

import (
	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
	"time"
)

// SlidingWindow groups records into overlapping time intervals
type SlidingWindow struct {
	windowSize    time.Duration
	slideInterval time.Duration
	timeField     string
}

// NewSlidingWindow creates a new sliding window
func NewSlidingWindow(config map[string]interface{}) (*SlidingWindow, error) {
	windowSizeStr, ok := config["window_size"].(string)
	if !ok {
		return nil, &primitives.ConfigError{Field: "window_size", Message: "window_size is required (e.g., '5m', '1h')"}
	}

	windowSize, err := time.ParseDuration(windowSizeStr)
	if err != nil {
		return nil, &primitives.ConfigError{Field: "window_size", Message: "invalid duration format: " + err.Error()}
	}

	slideIntervalStr, ok := config["slide_interval"].(string)
	if !ok {
		slideIntervalStr = windowSizeStr // Default: same as window size
	}

	slideInterval, err := time.ParseDuration(slideIntervalStr)
	if err != nil {
		return nil, &primitives.ConfigError{Field: "slide_interval", Message: "invalid duration format: " + err.Error()}
	}

	timeField, ok := config["time_field"].(string)
	if !ok {
		timeField = "timestamp" // Default
	}

	return &SlidingWindow{
		windowSize:    windowSize,
		slideInterval: slideInterval,
		timeField:     timeField,
	}, nil
}

// Process implements Processor interface
func (sw *SlidingWindow) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)

		// Collect all records first (needed for sliding windows)
		var records []*types.Record
		for record := range input {
			records = append(records, record)
		}

		// Find time range
		var minTime, maxTime time.Time
		first := true
		for _, record := range records {
			timestamp, exists := sw.getTimestamp(record)
			if !exists {
				continue
			}

			if first {
				minTime = timestamp
				maxTime = timestamp
				first = false
			} else {
				if timestamp.Before(minTime) {
					minTime = timestamp
				}
				if timestamp.After(maxTime) {
					maxTime = timestamp
				}
			}
		}

		if first {
			// No valid timestamps
			return
		}

		// Generate sliding windows
		for windowStart := sw.getWindowStart(minTime); windowStart.Before(maxTime) || windowStart.Equal(maxTime); windowStart = windowStart.Add(sw.slideInterval) {
			windowEnd := windowStart.Add(sw.windowSize)

			// Find records in this window
			for _, record := range records {
				timestamp, exists := sw.getTimestamp(record)
				if !exists {
					continue
				}

				if (timestamp.Equal(windowStart) || timestamp.After(windowStart)) && timestamp.Before(windowEnd) {
					// Record is in this window
					newRecord := record.Clone()
					newRecord.AddField("window_start", types.FieldTypeTimestamp, windowStart)
					newRecord.AddField("window_end", types.FieldTypeTimestamp, windowEnd)
					output <- newRecord
				}
			}
		}
	}()

	return output
}

// getTimestamp extracts timestamp from record
func (sw *SlidingWindow) getTimestamp(record *types.Record) (time.Time, bool) {
	timestamp, exists := record.GetTimestamp(sw.timeField)
	if exists {
		return timestamp, true
	}

	// Try to parse from string
	timeStr, exists := record.GetString(sw.timeField)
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

// getWindowStart calculates the start of the window for a given timestamp
func (sw *SlidingWindow) getWindowStart(timestamp time.Time) time.Time {
	// Align to slide interval
	return timestamp.Truncate(sw.slideInterval)
}
