# Field Renamer

## Description

The `field_renamer` primitive renames a field to a new name for consistency across the pipeline.

## Configuration

```toml
[[steps]]
type = "field_renamer"
old_name = "timestamp"
new_name = "time"
```

### Configuration Options

- `old_name` (string, required): The current field name.
- `new_name` (string, required): The new field name.

## Example

Rename a field:
```toml
[[steps]]
type = "field_renamer"
old_name = "__REALTIME_TIMESTAMP"
new_name = "timestamp"
```

Input record:
- `__REALTIME_TIMESTAMP`: "1766317322944400"
- `PRIORITY`: "5"

Output record:
- `timestamp`: "1766317322944400"
- `PRIORITY`: "5"

## Use Cases

- Standardizing field names across different log sources
- Renaming fields for clarity
- Preparing fields for downstream processing

