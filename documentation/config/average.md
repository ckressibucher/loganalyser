# Average Aggregator

## Description

The `average` aggregator calculates the average of a numeric field, optionally grouped by other fields.

## Configuration

```toml
[[steps]]
type = "average"
field_name = "response_time_ms"
group_by = ["endpoint"]  # Optional
```

### Configuration Options

- `field_name` (string, required): The numeric field to average.
- `group_by` (array of strings, optional): Fields to group by before calculating average.

## Examples

Calculate average response time:
```toml
[[steps]]
type = "average"
field_name = "response_time_ms"
```

Output: One record with `average` field.

Calculate average by endpoint:
```toml
[[steps]]
type = "average"
field_name = "response_time_ms"
group_by = ["endpoint"]
```

Output: One record per endpoint with:
- `endpoint`: The endpoint value
- `average`: Average response time for that endpoint

## Use Cases

- Calculating average response times
- Performance metrics
- Statistical analysis

