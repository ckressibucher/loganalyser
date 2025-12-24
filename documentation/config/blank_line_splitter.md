# Blank Line Splitter

## Description

The `blank_line_splitter` primitive splits input text by blank lines (one or more consecutive empty lines), creating one record per multi-line block. This is essential for formats like journalctl export where records span multiple lines. It reads directly from `io.Reader` and implements the `Source` interface, enabling true streaming processing.

## Configuration

The splitter is configured in the `splitter` section of the pipeline configuration (not in the `pipeline` array):

```toml
splitter = { type = "blank_line_splitter", min_blank_lines = 1, preserve_empty_lines = false }
```

Or with explicit table syntax:

```toml
[splitter]
type = "blank_line_splitter"
min_blank_lines = 1          # Optional, default is 1
preserve_empty_lines = false # Optional, default is false
```

### Configuration Options

- `min_blank_lines` (integer, optional): Minimum number of consecutive blank lines required to split. Default is `1`.
- `preserve_empty_lines` (boolean, optional): Whether to preserve empty lines in the output blocks. Default is `false`.

## Example

Input file:
```
KEY1=value1
KEY2=value2

KEY3=value3
KEY4=value4
```

Configuration:
```toml
splitter = { type = "blank_line_splitter" }

[[steps]]
type = "keyvalue_parser"
```

Output: Two records, each with a `block` field containing the multi-line block.

## Use Cases

- Processing journalctl export format (`journalctl -o export`)
- Multi-line log formats where records are separated by blank lines
- Structured data formats with blank line separators

## Notes

- The splitter reads directly from the input file using `bufio.Scanner`, enabling true streaming
- Memory usage is constant regardless of file size
- Each record spans multiple lines until a blank line separator is encountered
