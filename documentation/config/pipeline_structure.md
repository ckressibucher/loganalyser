# Pipeline Configuration Structure

## Overview

A pipeline configuration consists of a required splitter and optional processors. The splitter reads directly from the input file and produces a stream of records. Processors then transform, filter, aggregate, or report on these records.

## Configuration Format

```toml
# Required: Splitter configuration
splitter = { type = "line_splitter" }

# Optional: Processor steps
[[steps]]
type = "json_parser"

[[steps]]
type = "field_match"
field_name = "level"
operator = "equals"
value = "ERROR"

[[steps]]
type = "count"
group_by = ["level"]

[[steps]]
type = "table"
```

## Structure

### Splitter (Required)

The `splitter` field specifies how to split the input file into records. Splitters implement the `Source` interface and read directly from `io.Reader`.

Available splitters:
- `line_splitter`: Splits by newlines (one line per record)
- `blank_line_splitter`: Splits by blank lines (multi-line blocks per record)

### Steps (Optional)

The `steps` array contains zero or more processors that transform the stream of records. Processors are applied in order.

Available processor types:
- **Parsers**: `json_parser`, `regex_parser`, `delimited_parser`, `keyvalue_parser`
- **Transformers**: `field_extractor`, `field_converter`, `field_renamer`
- **Filters**: `field_match`, `numeric_range`, `field_exists`
- **Aggregators**: `count`, `sum`, `average`, `percentile`, `group_by`
- **Time Windows**: `tumbling_window`, `sliding_window`
- **Sorters**: `field_sorter`
- **Reporters**: `table`, `csv`, `json`

## Data Flow

```
Input File (io.Reader)
    ↓
Splitter (Source) → Stream of Records
    ↓
Processor 1 → Stream of Records
    ↓
Processor 2 → Stream of Records
    ↓
...
    ↓
Final Stream → Consumed by last processor (usually a reporter)
```

## Example Configurations

### Simple JSON Log Analysis

```toml
splitter = { type = "line_splitter" }

[[steps]]
type = "json_parser"

[[steps]]
type = "field_match"
field_name = "level"
operator = "equals"
value = "ERROR"

[[steps]]
type = "count"
```

### Journalctl Export Analysis

```toml
splitter = { type = "blank_line_splitter" }

[[steps]]
type = "keyvalue_parser"

[[steps]]
type = "field_match"
field_name = "PRIORITY"
operator = "equals"
value = "3"

[[steps]]
type = "count"
group_by = ["SYSLOG_IDENTIFIER"]
```

### HTTP Access Log with Aggregation

```toml
splitter = { type = "line_splitter" }

[[steps]]
type = "regex_parser"
pattern = '^(\S+) - - \[(.*?)\] "(.*?)" (\d+) (\d+)'
field_names = ["ip", "timestamp", "request", "status", "size"]

[[steps]]
type = "field_match"
field_name = "status"
operator = "equals"
value = "200"

[[steps]]
type = "field_extractor"
source_field = "request"
pattern = '^(GET|POST) (.*?) '
target_field_names = ["method", "path"]

[[steps]]
type = "count"
group_by = ["path"]
```

## Notes

- The splitter must always be the first element (configured in `splitter` field)
- Processors are applied in the order they appear in the `steps` array
- The last processor is typically a reporter (table, csv, or json) to output results
- All processing is done via streaming, so memory usage remains constant regardless of file size

