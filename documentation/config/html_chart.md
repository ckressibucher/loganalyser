# HTML Chart Reporter

## Description

The `html_chart` reporter generates interactive HTML charts using the go-echarts library. It supports various chart types, with boxplot being the primary use case for visualizing statistical distributions from the `boxplot` aggregator.

## Configuration

```toml
[[steps]]
type = "html_chart"
output = "chart.html"
chart_type = "boxplot"
title = "Response Time Distribution"
x_axis = "window_start"
```

### Configuration Options

- `output` (string, required): Output HTML file path. Cannot be `"stdout"` (HTML charts must be written to files).
- `chart_type` (string, optional, default: `"boxplot"`): Type of chart to generate. Currently supported: `"boxplot"`.
- `title` (string, optional, default: `"Chart"`): Chart title displayed at the top of the chart.
- `x_axis` (string, optional): Field name to use for X-axis labels. For boxplots with grouped data, this typically corresponds to the group field (e.g., `"window_start"`).
- `y_axis` (string, optional): Field name for Y-axis (reserved for future chart types).
- `outer_bounds` (string, optional, default: `"whiskers"`): Determines what values to use for the outer bounds of the boxplot:
  - `"whiskers"`: Use `lower_whisker` and `upper_whisker` (values within 1.5*IQR bounds). This is the standard boxplot convention that highlights outliers.
  - `"minmax"`: Use `min` and `max` (absolute minimum and maximum values). This shows the full data range without distinguishing outliers.
- `show_outliers` (boolean, optional, default: `true`): Whether to display outliers as scatter points on the chart. When `true` and the `outliers` field exists in the boxplot aggregator output, outliers are displayed as red scatter points overlaid on the boxplot.

## Chart Types

### Boxplot

The boxplot chart type visualizes the five-number summary from the `boxplot` aggregator:
- Box extends from Q1 to Q3
- Line in box represents the median
- Whiskers extend to outer bounds (configurable via `outer_bounds` option)
- Outliers (if `retain_outliers = true` and `show_outliers = true`) are displayed as red scatter points overlaid on the boxplot

**Required Fields** (from boxplot aggregator output):
- `min`, `q1`, `median`, `q3`, `max`: Five-number summary
- `lower_whisker`, `upper_whisker`: Whisker bounds (used when `outer_bounds = "whiskers"`)

**Optional Fields**:
- `x_axis` field: Used for X-axis labels (e.g., `window_start` for time-based grouping)
- `outliers`: Comma-separated string of outlier values (e.g., `"100.5,150.2,200.0"`). Only used when `show_outliers = true` and `retain_outliers = true` in boxplot aggregator.

**Outer Bounds Behavior**:
- When `outer_bounds = "whiskers"` (default): Whiskers extend to `lower_whisker` and `upper_whisker` (values within 1.5*IQR bounds). This is the standard boxplot convention that highlights outliers.
- When `outer_bounds = "minmax"`: Whiskers extend to `min` and `max` (absolute minimum and maximum values). This shows the full data range without distinguishing outliers.

## Examples

### Basic Boxplot

```toml
[[steps]]
type = "boxplot"
field_name = "response_time_ms"

[[steps]]
type = "html_chart"
output = "boxplot.html"
chart_type = "boxplot"
title = "Response Time Distribution"
```

### Boxplot with Time Windows and Outliers

```toml
[[steps]]
type = "boxplot"
field_name = "response_time_ms"
group_by = ["window_start"]
retain_outliers = true

[[steps]]
type = "html_chart"
output = "boxplot_by_window.html"
chart_type = "boxplot"
title = "Response Time Distribution by Time Window"
x_axis = "window_start"
outer_bounds = "whiskers"  # Use whisker bounds (default, highlights outliers)
show_outliers = true       # Display outliers as scatter points (default)
```

This generates an interactive HTML file with:
- Multiple boxplots, one per time window
- Outliers displayed as red scatter points overlaid on the boxplots
- X-axis labeled with window start times
- Interactive tooltips showing exact values
- Zoom and pan capabilities (provided by ECharts)

### Boxplot with Full Range (Min/Max)

To show the complete data range without distinguishing outliers:

```toml
[[steps]]
type = "boxplot"
field_name = "response_time_ms"
group_by = ["window_start"]

[[steps]]
type = "html_chart"
output = "boxplot_full_range.html"
chart_type = "boxplot"
title = "Response Time Distribution (Full Range)"
x_axis = "window_start"
outer_bounds = "minmax"  # Use absolute min/max (shows full range)
show_outliers = false    # Don't show outliers (they're already included in min/max)
```

### Boxplot Without Outlier Visualization

To display only the boxplot without outlier scatter points:

```toml
[[steps]]
type = "boxplot"
field_name = "response_time_ms"
group_by = ["window_start"]
retain_outliers = true

[[steps]]
type = "html_chart"
output = "boxplot_no_outliers.html"
chart_type = "boxplot"
show_outliers = false  # Hide outlier scatter points
```

## Output Format

The reporter generates a standalone HTML file that:
- Contains all necessary JavaScript (ECharts library is embedded)
- Can be opened directly in a web browser
- Does not require an internet connection
- Provides interactive features (zoom, pan, tooltips)

## Use Cases

- Visualizing statistical distributions
- Comparing distributions across groups (time windows, endpoints, etc.)
- Identifying outliers and patterns in data
- Creating shareable visualizations for reports
- Interactive exploration of aggregated log data

## Notes

- HTML charts cannot be written to stdout (must be a file)
- The chart file is self-contained and can be shared independently
- For boxplots, ensure upstream aggregator is `boxplot` type
- X-axis labels are automatically formatted for timestamp fields
- Multiple boxplots are displayed side-by-side when using `group_by`
- The generated HTML uses ECharts library for rendering

## Integration with Boxplot Aggregator

The `html_chart` reporter is designed to work seamlessly with the `boxplot` aggregator:

```toml
# Calculate boxplot statistics
[[steps]]
type = "boxplot"
field_name = "response_time_ms"
group_by = ["window_start"]
retain_outliers = true

# Visualize the results
[[steps]]
type = "html_chart"
output = "visualization.html"
chart_type = "boxplot"
title = "Response Time Analysis"
x_axis = "window_start"
```

The reporter automatically extracts the boxplot statistics and creates an interactive visualization.

