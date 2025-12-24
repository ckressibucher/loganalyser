# Field Converter

## Description

The `field_converter` primitive converts field types from string to int, float, or timestamp.

## Configuration

```toml
[[steps]]
type = "field_converter"
field_name = "response_time"
target_type = "float"     # int, float, timestamp, or string
format = "RFC3339"        # Required for timestamp, optional format string
```

### Configuration Options

- `field_name` (string, required): The field to convert.
- `target_type` (string, required): Target type: `"int"`, `"float"`, `"timestamp"`, or `"string"`.
- `format` (string, optional): Format string for timestamp parsing. Default is `"RFC3339"`. Can be any Go time format like `"2006-01-02T15:04:05Z07:00"`.

## Examples

Convert string to integer:
```toml
[[steps]]
type = "field_converter"
field_name = "status_code"
target_type = "int"
```

Convert string to float:
```toml
[[steps]]
type = "field_converter"
field_name = "response_time_ms"
target_type = "float"
```

Convert string to timestamp:
```toml
[[steps]]
type = "field_converter"
field_name = "timestamp"
target_type = "timestamp"
format = "2006-01-02T15:04:05Z07:00"
```

## Use Cases

- Converting string numbers to numeric types for calculations
- Parsing timestamp strings for time-based operations
- Type conversion before aggregations or filtering

