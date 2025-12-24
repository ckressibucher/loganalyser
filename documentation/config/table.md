# Table Reporter

## Description

The `table` reporter outputs records as a formatted table to stdout or a file.

## Configuration

```toml
[[steps]]
type = "table"
output = "stdout"           # Optional, default is "stdout"
columns = ["status", "count"]  # Optional, all fields if not specified
header = true               # Optional, default is true
```

### Configuration Options

- `output` (string, optional): Output destination. `"stdout"` for console output, or a file path. Default is `"stdout"`.
- `columns` (array of strings, optional): Columns to display. If not provided, all fields are displayed.
- `header` (boolean, optional): Whether to print a header row. Default is `true`.

## Example

```toml
[[steps]]
type = "table"
output = "stdout"
columns = ["status", "count"]
header = true
```

Output:
```
status | count
-------+-+-----
200    | 150
404    | 5
500    | 2
```

## Use Cases

- Human-readable output
- Quick data inspection
- Console reporting

