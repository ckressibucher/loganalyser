# JSON Parser

## Description

The `json_parser` primitive parses JSON log entries into structured records with named fields. It handles nested JSON objects and arrays.

## Configuration

```toml
[[steps]]
type = "json_parser"
field_mapping = { "timestamp" = "time", "level" = "log_level" }  # Optional
```

### Configuration Options

- `field_mapping` (map, optional): Maps JSON field names to different record field names. Useful for renaming fields during parsing.

## Example

Input (from `line` field):
```json
{"timestamp":"2025-01-01T00:00:00Z","level":"INFO","message":"test","count":42}
```

Output: Record with fields:
- `timestamp`: "2025-01-01T00:00:00Z"
- `level`: "INFO"
- `message`: "test"
- `count`: 42 (as integer)

## Nested Objects

Nested objects are flattened using dot notation:
```json
{"user":{"name":"John","id":123}}
```

Creates fields:
- `user.name`: "John"
- `user.id`: 123

## Use Cases

- Parsing JSON log files
- Processing structured application logs
- Working with JSON-formatted log outputs

