# Regex Parser

## Description

The `regex_parser` primitive parses log entries using regular expressions with named capture groups. It extracts matched groups into named fields.

## Configuration

```toml
[[steps]]
type = "regex_parser"
pattern = '^(\d+\.\d+\.\d+\.\d+) - - \[(.*?)\] "(.*?)" (\d+) (\d+)'
field_names = ["ip", "timestamp", "request", "status", "size"]  # Optional
```

### Configuration Options

- `pattern` (string, required): Regular expression pattern with capture groups.
- `field_names` (array of strings, optional): Names for the capture groups. If not provided, named groups from the regex are used, or default names like `field_0`, `field_1` are used.

## Example

For nginx access logs:
```toml
[[steps]]
type = "regex_parser"
pattern = '^(\S+) - - \[(.*?)\] "(.*?)" (\d+) (\d+)'
field_names = ["ip", "timestamp", "request", "status", "size"]
```

Input:
```
192.168.1.1 - - [21/Dec/2025:14:22:10 +0000] "GET /index.html HTTP/1.1" 200 5123
```

Output: Record with fields:
- `ip`: "192.168.1.1"
- `timestamp`: "21/Dec/2025:14:22:10 +0000"
- `request`: "GET /index.html HTTP/1.1"
- `status`: "200"
- `size`: "5123"

## Use Cases

- Parsing structured text logs (nginx, apache, etc.)
- Extracting fields from custom log formats
- Pattern-based log parsing

