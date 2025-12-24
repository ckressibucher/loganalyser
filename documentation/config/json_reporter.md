# JSON Reporter

## Description

The `json` reporter outputs records as JSON format to stdout or a file.

## Configuration

```toml
[[steps]]
type = "json"
output = "stdout"        # Optional, default is "stdout"
pretty_print = false    # Optional, default is false
```

### Configuration Options

- `output` (string, optional): Output destination. `"stdout"` for console output, or a file path. Default is `"stdout"`.
- `pretty_print` (boolean, optional): Whether to format JSON with indentation. Default is `false`.

## Example

Pretty-printed JSON output:
```toml
[[steps]]
type = "json"
output = "results.json"
pretty_print = true
```

Output:
```json
[
  {
    "status": "200",
    "count": 150
  },
  {
    "status": "404",
    "count": 5
  }
]
```

Compact JSON:
```toml
[[steps]]
type = "json"
output = "results.json"
pretty_print = false
```

## Use Cases

- API responses
- Machine-readable structured output
- Integration with other tools
- JSON-based data pipelines

