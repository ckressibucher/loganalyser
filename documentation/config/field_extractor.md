# Field Extractor

## Description

The `field_extractor` primitive extracts values from a field using a regular expression and adds them as new fields. This is useful for parsing structured data within message fields.

## Configuration

```toml
[[steps]]
type = "field_extractor"
source_field = "message"
pattern = '200 OK: (GET|POST) - (.*?) in (\d+)ms'
target_field_names = ["method", "path", "duration_ms"]
```

### Configuration Options

- `source_field` (string, required): The field to extract from.
- `pattern` (string, required): Regular expression pattern with capture groups.
- `target_field_names` (array of strings, optional): Names for the extracted values. If not provided, default names are used.

## Example

Input record:
- `message`: "200 OK: POST - /api/users in 14ms"

Configuration:
```toml
[[steps]]
type = "field_extractor"
source_field = "message"
pattern = '200 OK: (GET|POST) - (.*?) in (\d+)ms'
target_field_names = ["method", "path", "duration_ms"]
```

Output record:
- `message`: "200 OK: POST - /api/users in 14ms" (original preserved)
- `method`: "POST"
- `path`: "/api/users"
- `duration_ms`: "14"

## Use Cases

- Extracting structured data from message fields
- Parsing embedded timestamps, durations, or identifiers
- Breaking down complex log messages into components

