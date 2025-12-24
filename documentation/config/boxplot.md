# Boxplot Aggregator

## Description

The `boxplot` aggregator calculates box plot statistics including the five-number summary (min, Q1, median, Q3, max) and whisker bounds using the `1.5*IQR` (Interquartile Range) rule. This is useful for visualizing data distributions and identifying outliers.

## Configuration

```toml
[[steps]]
type = "boxplot"
field_name = "response_time_ms"
group_by = ["window_start"]  # Optional
```

### Configuration Options

- `field_name` (string, required): The numeric field to calculate box plot statistics for.
- `group_by` (array of strings, optional): Fields to group by before calculating statistics.
- `retain_outliers` (boolean, optional, default: false): If `true`, collect all outlier values and store them as a comma-separated string in the `outliers` field.

## Output Fields

The aggregator outputs one record per group (or one record total if no grouping) with the following fields:

### Five-Number Summary
- `min` (float): The minimum value
- `q1` (float): First quartile (25th percentile)
- `median` (float): Median (50th percentile)
- `q3` (float): Third quartile (75th percentile)
- `max` (float): The maximum value

### Whisker Statistics
- `iqr` (float): Interquartile Range (Q3 - Q1)
- `lower_whisker` (float): Lowest value within `Q1 - 1.5*IQR` (or actual min if all values are within bounds)
- `upper_whisker` (float): Highest value within `Q3 + 1.5*IQR` (or actual max if all values are within bounds)

### Outlier Field (optional)
- `outliers` (string): Comma-separated list of outlier values. Only present when `retain_outliers = true`. Empty string if no outliers exist.

Plus any group fields if `group_by` is specified.

## Examples

Calculate box plot statistics for response times:
```toml
[[steps]]
type = "boxplot"
field_name = "response_time_ms"
```

Output: One record with `min`, `q1`, `median`, `q3`, `max`, `iqr`, `lower_whisker`, `upper_whisker` fields.

Calculate box plot statistics grouped by time window:
```toml
[[steps]]
type = "boxplot"
field_name = "response_time_ms"
group_by = ["window_start"]
```

Output: One record per window with:
- `window_start`: The window identifier
- `min`, `q1`, `median`, `q3`, `max`: Five-number summary
- `iqr`: Interquartile range
- `lower_whisker`, `upper_whisker`: Whisker bounds

Calculate box plot statistics with outlier retention:
```toml
[[steps]]
type = "boxplot"
field_name = "response_time_ms"
retain_outliers = true
```

Output: One record with all box plot statistics plus:
- `outliers`: Comma-separated list of outlier values (e.g., "100,200,300") or empty string if none

## Box Plot Interpretation

A box plot visualizes:
- **Box**: Extends from Q1 to Q3, with a line at the median
- **Whiskers**: Extend from the box to `lower_whisker` and `upper_whisker`
- **Outliers**: Values beyond the whiskers (between `upper_whisker` and `max`, or between `min` and `lower_whisker`)

The `1.5*IQR` rule is a common method for identifying outliers:
- Lower bound = `Q1 - 1.5*IQR`
- Upper bound = `Q3 + 1.5*IQR`
- Values outside these bounds are considered outliers

## Use Cases

- Visualizing data distributions
- Identifying outliers in performance metrics
- Comparing distributions across groups (e.g., time windows, endpoints)
- Statistical analysis and reporting
- Quality control and anomaly detection

## Notes

- Percentile calculation uses the same method as the `percentile` aggregator for consistency
- Whiskers represent the actual min/max values within the `1.5*IQR` bounds, not the bounds themselves
- If all values are within the `1.5*IQR` bounds, whiskers equal min/max
- Outliers are values that fall outside the whisker bounds (values < `lower_whisker` or > `upper_whisker`)
- When `retain_outliers = true`, outliers are stored as comma-separated values without spaces
- If no outliers exist and `retain_outliers = true`, the `outliers` field is set to an empty string
- Supports both int and float field types
- Records without the specified field are skipped

