# CSV Reporter

## Description

The `csv` reporter outputs records as CSV (Comma-Separated Values) format to stdout or a file.

## Configuration

```toml
[[steps]]
type = "csv"
output = "stdout"              # Optional, default is "stdout"
delimiter = ","                # Optional, default is ","
columns = ["status", "count"]  # Optional, all fields if not specified
header = true                  # Optional, default is true
```

### Configuration Options

- `output` (string, optional): Output destination. `"stdout"` for console output, or a file path. Default is `"stdout"`.
- `delimiter` (string, optional): Field delimiter. Default is `","`.
- `columns` (array of strings, optional): Columns to include. If not provided, all fields are included.
- `header` (boolean, optional): Whether to include a header row. Default is `true`.

## Example

Output to file:
```toml
[[steps]]
type = "csv"
output = "results.csv"
columns = ["status", "count"]
header = true
```

Output:
```csv
status,count
200,150
404,5
500,2
```

Tab-separated output:
```toml
[[steps]]
type = "csv"
output = "results.tsv"
delimiter = "\t"
```

## Use Cases

- Exporting data for spreadsheet analysis
- Machine-readable output
- Data exchange formats

