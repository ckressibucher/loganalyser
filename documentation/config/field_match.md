# Field Match Filter

## Description

The `field_match` filter selects records where a field matches a specified value using various operators.

## Configuration

```toml
[[steps]]
type = "field_match"
field_name = "status"
operator = "equals"  # equals, not_equals, contains, not_contains, starts_with, ends_with, regex
value = "200"
```

### Configuration Options

- `field_name` (string, required): The field to match against.
- `operator` (string, optional): The matching operator. Default is `"equals"`.
  - `equals` or `eq`: Exact match
  - `not_equals` or `ne`: Not equal
  - `contains`: Field contains the value
  - `not_contains`: Field does not contain the value
  - `starts_with`: Field starts with the value
  - `ends_with`: Field ends with the value
  - `regex`: Field matches the regex pattern
- `value` (string, required): The value to match against.

## Examples

Filter for status code 200:
```toml
[[steps]]
type = "field_match"
field_name = "status"
operator = "equals"
value = "200"
```

Filter for error messages:
```toml
[[steps]]
type = "field_match"
field_name = "message"
operator = "contains"
value = "error"
```

Filter using regex:
```toml
[[steps]]
type = "field_match"
field_name = "path"
operator = "regex"
value = "^/api/.*"
```

## Use Cases

- Filtering by status codes
- Selecting error logs
- Pattern-based filtering

