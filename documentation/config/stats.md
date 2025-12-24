# Stats Aggregator

## Description

The `stats` aggregator calculates multiple statistics (average, standard deviation, min, max) for a numeric field, optionally grouped by other fields. This is useful for comprehensive statistical analysis in a single pass.

## Configuration

```toml
[[steps]]
type = "stats"
field_name = "response_time_ms"
group_by = ["window_start"]  # Optional
```

### Configuration Options

- `field_name` (string, required): The numeric field to calculate statistics for.
- `group_by` (array of strings, optional): Fields to group by before calculating statistics.

## Output Fields

The aggregator outputs one record per group (or one record total if no grouping) with the following fields:

- `average` (float): The arithmetic mean of the values
- `stddev` (float): The sample standard deviation (using n-1 denominator)
- `min` (float): The minimum value
- `max` (float): The maximum value
- Plus any group fields if `group_by` is specified

## Examples

Calculate statistics for response times:
```toml
[[steps]]
type = "stats"
field_name = "response_time_ms"
```

Output: One record with `average`, `stddev`, `min`, `max` fields.

Calculate statistics grouped by time window:
```toml
[[steps]]
type = "stats"
field_name = "response_time_ms"
group_by = ["window_start"]
```

Output: One record per window with:
- `window_start`: The window identifier
- `average`: Average response time for that window
- `stddev`: Standard deviation of response times
- `min`: Minimum response time
- `max`: Maximum response time

## Use Cases

- Performance analysis with multiple metrics
- Time-windowed statistics
- Quality of service monitoring
- Statistical process control
- Response time analysis with variance

## Notes

- Standard deviation uses the sample formula (n-1 denominator) for consistency with typical statistical tools
- For a single value, standard deviation is 0
- Records without the specified field are skipped
- Supports both int and float field types

