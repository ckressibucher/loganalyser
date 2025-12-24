# Tumbling Window

## Description

The `tumbling_window` primitive groups records into fixed-size, non-overlapping time intervals. Each record belongs to exactly one window.

## Configuration

```toml
[[steps]]
type = "tumbling_window"
duration = "1h"        # Required, e.g., "1h", "5m", "30s"
time_field = "timestamp"  # Optional, default is "timestamp"
```

### Configuration Options

- `duration` (string, required): Window duration in Go duration format (e.g., `"1h"`, `"5m"`, `"30s"`).
- `time_field` (string, optional): Field name containing the timestamp. Default is `"timestamp"`.

## Example

Group records into 1-hour windows:
```toml
[[steps]]
type = "tumbling_window"
duration = "1h"
time_field = "timestamp"
```

Input: Records with `timestamp` field.

Output: Records with additional fields:
- `window_start`: Start time of the window
- `window_end`: End time of the window

## Use Cases

- Hourly aggregations
- Daily summaries
- Fixed-interval time series analysis

