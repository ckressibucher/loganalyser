# Line Splitter

## Description

The `line_splitter` primitive splits input text by newlines (or a configurable delimiter), creating one record per line. This is the most common splitter for line-based log formats. It reads directly from `io.Reader` and implements the `Source` interface, enabling true streaming processing.

## Configuration

The splitter is configured in the `splitter` section of the pipeline configuration (not in the `pipeline` array):

```toml
splitter = { type = "line_splitter", delimiter = "\n" }
```

Or with explicit table syntax:

```toml
[splitter]
type = "line_splitter"
delimiter = "\n"  # Optional, default is "\n"
```

### Configuration Options

- `delimiter` (string, optional): The delimiter to use for splitting. Default is `"\n"` (newline).

## Example

Input file:
```
line1
line2
line3
```

Configuration:
```toml
splitter = { type = "line_splitter" }

[[steps]]
type = "json_parser"
```

Output: Three records, each with a `line` field containing the line content.

## Use Cases

- Processing line-based log files (nginx, syslog, etc.)
- Splitting any text file into individual lines
- First step in most log analysis pipelines

## Notes

- The splitter reads directly from the input file using `bufio.Scanner`, enabling true streaming
- Memory usage is constant regardless of file size
- For newline delimiter, uses optimized streaming implementation
- For custom delimiters, may need to buffer content (less efficient for very large files)
