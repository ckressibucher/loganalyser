# Field Replacer

## Description

The `field_replacer` primitive replaces all occurrences of a substring in a field value. This is useful for normalizing data formats, such as converting comma decimal separators to dots, or replacing specific characters or strings.

## Configuration

```toml
[[steps]]
type = "field_replacer"
field_name = "pause_time_ms"
needle = ","
replacement_value = "."
```

### Configuration Options

- `field_name` (string, required): The field to modify.
- `needle` (string, required): The substring to search for and replace. All occurrences will be replaced.
- `replacement_value` (string, required): The replacement string.

## Examples

Replace comma with dot for decimal conversion:
```toml
[[steps]]
type = "field_replacer"
field_name = "pause_time_ms"
needle = ","
replacement_value = "."
```

Input: `pause_time_ms = "29,531"`  
Output: `pause_time_ms = "29.531"`

Remove spaces:
```toml
[[steps]]
type = "field_replacer"
field_name = "message"
needle = " "
replacement_value = ""
```

Input: `message = "hello world"`  
Output: `message = "helloworld"`

Replace multiple characters:
```toml
[[steps]]
type = "field_replacer"
field_name = "path"
needle = "\\"
replacement_value = "/"
```

Input: `path = "C:\\Users\\file.txt"`  
Output: `path = "C:/Users/file.txt"`

## Use Cases

- Converting decimal separators (comma to dot) for numeric conversion
- Normalizing path separators
- Removing or replacing specific characters
- Data format normalization

## Notes

- The replacement is performed on all occurrences of `needle` in the field value (substring replacement, not exact match).
- The original field type is preserved after replacement.
- If the field doesn't exist or is not a string, the record is passed through unchanged.

