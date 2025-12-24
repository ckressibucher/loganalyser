# Group By Aggregator

## Description

The `group_by` aggregator groups records by field values. This is typically used in combination with other aggregators.

## Configuration

```toml
[[steps]]
type = "group_by"
group_by = ["status", "method"]  # Required
```

### Configuration Options

- `group_by` (array of strings, required): Fields to group by.

## Example

Group by status and method:
```toml
[[steps]]
type = "group_by"
group_by = ["status", "method"]
```

Input: Multiple records with `status` and `method` fields.

Output: One record per unique combination of `status` and `method` values.

## Use Cases

- Preparing data for other aggregators
- Grouping records for analysis
- Creating summary groups

Note: This aggregator outputs the first record from each group. For more useful aggregations, combine with `count`, `sum`, `average`, or `percentile` aggregators.

