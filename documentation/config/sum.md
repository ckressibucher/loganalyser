# Sum Aggregator

## Description

The `sum` aggregator sums numeric field values, optionally grouped by other fields.

## Configuration

```toml
[[steps]]
type = "sum"
field_name = "bytes_sent"
group_by = ["endpoint"]  # Optional
```

### Configuration Options

- `field_name` (string, required): The numeric field to sum.
- `group_by` (array of strings, optional): Fields to group by before summing.

## Examples

Sum all bytes sent:
```toml
[[steps]]
type = "sum"
field_name = "bytes_sent"
```

Output: One record with `sum` field.

Sum bytes by endpoint:
```toml
[[steps]]
type = "sum"
field_name = "bytes_sent"
group_by = ["endpoint"]
```

Output: One record per endpoint with:
- `endpoint`: The endpoint value
- `sum`: Total bytes for that endpoint

## Use Cases

- Calculating total bandwidth usage
- Summing transaction amounts
- Aggregating numeric metrics

