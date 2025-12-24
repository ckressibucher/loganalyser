# Delimited Parser

## Description

The `delimited_parser` primitive parses space, tab, comma, or other delimited log entries into fields.

## Configuration

```toml
[[steps]]
type = "delimited_parser"
delimiter = " "                    # Optional, default is " " (space)
field_names = ["ip", "user", "timestamp", "request", "status", "size"]  # Optional
skip_empty = false                  # Optional, default is false
```

### Configuration Options

- `delimiter` (string, optional): The delimiter character(s). Default is `" "` (space). For space delimiter, uses `strings.Fields()` behavior.
- `field_names` (array of strings, optional): Names for the parsed fields. If not provided, fields are named `field_0`, `field_1`, etc.
- `skip_empty` (boolean, optional): Whether to skip empty fields. Default is `false`.

## Example

For space-delimited logs:
```toml
[[steps]]
type = "delimited_parser"
delimiter = " "
field_names = ["ip", "user", "timestamp", "request", "status", "size"]
```

Input:
```
192.168.1.1 - - [21/Dec/2025:14:22:10 +0000] "GET /index.html HTTP/1.1" 200 5123
```

Output: Record with named fields.

For tab-delimited:
```toml
[[steps]]
type = "delimited_parser"
delimiter = "\t"
field_names = ["col1", "col2", "col3"]
```

## Use Cases

- Parsing space-delimited logs
- Processing CSV-like formats
- Tab-separated value files

