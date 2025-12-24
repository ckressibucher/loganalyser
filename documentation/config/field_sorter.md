# Field Sorter

## Description

The `field_sorter` primitive sorts records by a field value in ascending or descending order.

## Configuration

```toml
[[steps]]
type = "field_sorter"
field_name = "timestamp"
order = "asc"         # Optional, "asc" or "desc", default is "asc"
field_type = "timestamp" # Optional, "string", "numeric", or "timestamp", default is "string"
```

### Configuration Options

- `field_name` (string, required): The field to sort by.
- `order` (string, optional): Sort order: `"asc"` (ascending) or `"desc"` (descending). Default is `"asc"`.
- `field_type` (string, optional): Field type for proper sorting: `"string"`, `"numeric"`, or `"timestamp"`. Default is `"string"`.

## Examples

Sort by timestamp (ascending):
```toml
[[steps]]
type = "field_sorter"
field_name = "timestamp"
order = "asc"
field_type = "timestamp"
```

Sort by response time (descending):
```toml
[[steps]]
type = "field_sorter"
field_name = "response_time_ms"
order = "desc"
field_type = "numeric"
```

## Use Cases

- Chronological ordering
- Sorting by performance metrics
- Top-N analysis (with desc order)

