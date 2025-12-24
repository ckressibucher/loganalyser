# Sliding Window

## Description

The `sliding_window` primitive groups records into overlapping time intervals. Records can belong to multiple windows.

## Configuration

```toml
[[steps]]
type = "sliding_window"
window_size = "5m"        # Required, e.g., "5m", "1h"
slide_interval = "1m"     # Optional, default is window_size
time_field = "timestamp"  # Optional, default is "timestamp"
```

### Configuration Options

- `window_size` (string, required): Size of each window in Go duration format.
- `slide_interval` (string, optional): How much to slide the window. Default is `window_size`.
- `time_field` (string, optional): Field name containing the timestamp. Default is `"timestamp"`.

## Example

5-minute windows sliding every minute:
```toml
[[steps]]
type = "sliding_window"
window_size = "5m"
slide_interval = "1m"
time_field = "timestamp"
```

Input: Records with `timestamp` field.

Output: Records with additional fields:
- `window_start`: Start time of the window
- `window_end`: End time of the window

Note: A record may appear in multiple output windows if it falls within multiple window ranges.

## Use Cases

- Rolling averages
- Moving window analysis
- Overlapping time-based aggregations

