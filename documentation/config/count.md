# Count Aggregator

## Description

The `count` aggregator counts records, optionally grouped by field values.

## Configuration

```toml
[[steps]]
type = "count"
group_by = ["status"]  # Optional, for grouping
```

### Configuration Options

- `group_by` (array of strings, optional): Fields to group by. If not provided, counts all records as a single group.

## Examples

Count all records:
```toml
[[steps]]
type = "count"
```

Output: One record with `count` field.

Count by status code:
```toml
[[steps]]
type = "count"
group_by = ["status"]
```

Input: Multiple records with `status` field.

Output: One record per unique status value with:
- `status`: The status value
- `count`: The count for that status

Count by multiple fields:
```toml
[[steps]]
type = "count"
group_by = ["status", "method"]
```

## Use Cases

- Counting requests per endpoint
- Counting errors by type
- General record counting with grouping

