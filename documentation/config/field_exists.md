# Field Exists Filter

## Description

The `field_exists` filter selects records where a specified field exists and optionally is not empty.

## Configuration

```toml
[[steps]]
type = "field_exists"
field_name = "error_message"
not_empty = true  # Optional, default is true
```

### Configuration Options

- `field_name` (string, required): The field to check for existence.
- `not_empty` (boolean, optional): Whether to also check that the field is not empty. Default is `true`.

## Examples

Filter records with error_message field (and not empty):
```toml
[[steps]]
type = "field_exists"
field_name = "error_message"
not_empty = true
```

Filter records with any value in a field (including empty):
```toml
[[steps]]
type = "field_exists"
field_name = "optional_field"
not_empty = false
```

## Use Cases

- Filtering records that have specific fields
- Selecting records with non-empty error fields
- Data quality filtering

