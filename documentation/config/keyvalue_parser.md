# Key-Value Parser

## Description

The `keyvalue_parser` primitive parses `KEY=VALUE` format lines, where each line contains a key-value pair. Multiple lines form a single record. This is used for formats like journalctl export.

## Configuration

```toml
[[steps]]
type = "keyvalue_parser"
separator = "="           # Optional, default is "="
trim_whitespace = true    # Optional, default is true
handle_quotes = true      # Optional, default is true
```

### Configuration Options

- `separator` (string, optional): The separator between key and value. Default is `"="`.
- `trim_whitespace` (boolean, optional): Whether to trim whitespace from keys and values. Default is `true`.
- `handle_quotes` (boolean, optional): Whether to remove surrounding quotes from values. Default is `true`.

## Example

Input (from `block` field):
```
__CURSOR=s=3c8fdf6ac40543fdb7944117e6bd5105
__REALTIME_TIMESTAMP=1766317322944400
PRIORITY=5
MESSAGE=Linux version 6.14.0
```

Output: Record with fields:
- `__CURSOR`: "s=3c8fdf6ac40543fdb7944117e6bd5105"
- `__REALTIME_TIMESTAMP`: "1766317322944400"
- `PRIORITY`: "5"
- `MESSAGE`: "Linux version 6.14.0"

## Use Cases

- Parsing journalctl export format
- Processing systemd journal logs
- Any key-value pair format

