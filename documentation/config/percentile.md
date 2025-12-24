# Percentile Aggregator

## Description

The `percentile` aggregator calculates percentiles (p50, p95, p99, etc.) for a numeric field, optionally grouped by other fields.

## Configuration

```toml
[[steps]]
type = "percentile"
field_name = "response_time_ms"
percentiles = [50.0, 95.0, 99.0]  # Optional, default is [50.0, 95.0, 99.0]
group_by = ["endpoint"]            # Optional
```

### Configuration Options

- `field_name` (string, required): The numeric field to calculate percentiles for.
- `percentiles` (array of floats, optional): Percentile values to calculate. Default is `[50.0, 95.0, 99.0]`.
- `group_by` (array of strings, optional): Fields to group by before calculating percentiles.

## Example

Calculate response time percentiles:
```toml
[[steps]]
type = "percentile"
field_name = "response_time_ms"
percentiles = [50.0, 95.0, 99.0]
```

Output: Record with fields:
- `p50`: 50th percentile value
- `p95`: 95th percentile value
- `p99`: 99th percentile value

With grouping:
```toml
[[steps]]
type = "percentile"
field_name = "response_time_ms"
percentiles = [50.0, 95.0, 99.0]
group_by = ["endpoint"]
```

Output: One record per endpoint with percentile fields.

## Use Cases

- Analyzing response time distributions
- Performance monitoring
- SLA compliance checking

