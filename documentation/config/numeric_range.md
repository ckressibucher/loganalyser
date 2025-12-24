# Numeric Range Filter

## Description

The `numeric_range` filter selects records where a numeric field falls within a specified range.

## Configuration

```toml
[[steps]]
type = "numeric_range"
field_name = "response_time_ms"
min = 100    # Optional
max = 1000   # Optional
```

### Configuration Options

- `field_name` (string, required): The numeric field to check.
- `min` (number, optional): Minimum value (inclusive). At least one of `min` or `max` must be specified.
- `max` (number, optional): Maximum value (inclusive). At least one of `min` or `max` must be specified.

## Examples

Filter slow requests (response time > 1000ms):
```toml
[[steps]]
type = "numeric_range"
field_name = "response_time_ms"
min = 1000
```

Filter requests in normal range:
```toml
[[steps]]
type = "numeric_range"
field_name = "response_time_ms"
min = 0
max = 1000
```

Filter very slow requests:
```toml
[[steps]]
type = "numeric_range"
field_name = "response_time_ms"
min = 5000
```

## Use Cases

- Filtering slow requests
- Selecting records within a value range
- Performance analysis

