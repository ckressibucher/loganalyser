---
description: "Loganalyser project architecture, patterns, and implementation guidelines for Go-based log analysis pipeline tool"
alwaysApply: true
---

# Loganalyser Project - Cursor Rules

## Project Overview
Loganalyser is a Go command-line tool for analyzing log files using a composable pipeline architecture. It processes logs through configurable primitives (splitters, parsers, transformers, filters, aggregators, time windows, sorters, joiners, reporters) defined in TOML configuration files.

## Core Architecture

### Data Model
- **Record**: Unified data structure representing a log entry
  - Fields accessible by name (string) or index (int)
  - Each field has explicit type: `FieldTypeString`, `FieldTypeInt`, `FieldTypeFloat`, `FieldTypeTimestamp`
  - Fields stored in `[]Field` slice with `map[string]int` for name-to-index lookup
  - Use `types.NewRecord()` to create, `AddField()` to add fields, `GetString()`, `GetInt()`, `GetFloat()`, `GetTimestamp()` to read
  - Always use `record.Clone()` when modifying records in processors to avoid side effects

### Stream Processing
- **Stream**: `types.Stream` is `<-chan *Record` (receive-only channel)
- **True streaming**: Data flows line-by-line through channels, never loading entire files into memory
- **Source interface**: Splitters implement `Source` with `Stream() Stream` method, reading directly from `io.Reader`
- **Processor interface**: All other primitives implement `Processor` with `Process(input Stream) Stream` method
- **Sink interface**: Reporters can implement `Sink` with `Consume(input Stream) error`, but currently all implement `Processor`
- **Channel buffering**: Use buffered channels (e.g., `make(chan *types.Record, 100)`) for performance
- **Goroutine pattern**: Each processor runs in its own goroutine, closing output channel with `defer close(output)`

### Pipeline Structure
- **Configuration**: TOML format with `splitter` (required) and `[[steps]]` array
- **Execution flow**: `Splitter` (Source) → `Processor` steps → final output
- **Registry pattern**: Two registries - `SplitterRegistry` for Sources, `Registry` for Processors
- **Registration**: All primitives registered in `internal/pipeline/register.go`

## Primitive Categories

### Splitters (Source)
- Read from `io.Reader` and produce initial records
- Implement `types.Source` interface
- Constructor signature: `func(reader io.Reader, config map[string]interface{}) (types.Source, error)`
- Examples: `line_splitter`, `blank_line_splitter`
- Initial record typically has `"line"` or `"block"` field with raw text

### Parsers (Processor)
- Extract structured fields from raw text (from `"line"` or `"block"` field)
- Create new records with parsed fields, preserving original fields
- Examples: `json_parser`, `regex_parser`, `delimited_parser`, `keyvalue_parser`

### Transformers (Processor)
- Modify existing records by transforming field values
- Always clone records before modifying: `newRecord := record.Clone()`
- Examples: `field_converter`, `field_extractor`, `field_renamer`, `field_replacer`

### Filters (Processor)
- Select records based on conditions
- Drop records that don't match (don't send to output channel)
- Examples: `field_match`, `field_exists`, `numeric_range`

### Aggregators (Processor)
- Collect data across multiple records
- Typically consume entire stream before emitting results
- Examples: `count`, `sum`, `average`, `percentile`, `group_by`
- Use `internal/primitives/aggregators/common.go` helpers: `splitGroupKey()`, `joinGroupKey()`, `getGroupKey()`

### Time Windows (Processor)
- Group records into time-based segments
- Examples: `tumbling_window`, `sliding_window`
- Require timestamp field for windowing

### Sorters (Processor)
- Sort records by field value
- Must buffer all records, then sort, then emit
- Example: `field_sorter`

### Reporters (Processor)
- Output records to files or stdout
- Examples: `csv`, `json`, `table`
- For CSV: use `encoding/csv` writer, flush after writing all records
- Output `"stdout"` means write to `os.Stdout`

## Implementation Guidelines

### Creating a New Primitive

1. **Choose location**: Place in appropriate subdirectory under `internal/primitives/`
   - `splitters/` for Source implementations
   - `parsers/`, `transformers/`, `filters/`, `aggregators/`, `timewindows/`, `sorters/`, `reporters/` for Processor implementations

2. **Define struct**:
   ```go
   type MyPrimitive struct {
       // Configuration fields
   }
   ```

3. **Constructor function**:
   - For splitters: `func NewMySplitter(reader io.Reader, config map[string]interface{}) (types.Source, error)`
   - For processors: `func NewMyProcessor(config map[string]interface{}) (types.Processor, error)`
   - Extract config values with type assertions: `value, ok := config["key"].(string)`
   - Return `&primitives.ConfigError{Field: "key", Message: "error message"}` for validation errors
   - Use `internal/primitives/common.go` for `ConfigError` type

4. **Implement interface**:
   - Source: `func (p *MyPrimitive) Stream() types.Stream`
   - Processor: `func (p *MyPrimitive) Process(input types.Stream) types.Stream`
   - Use goroutine pattern:
     ```go
     output := make(chan *types.Record, 100)
     go func() {
         defer close(output)
         // Process records
     }()
     return output
     ```

5. **Register in `internal/pipeline/register.go`**:
   - Splitters: Add to `RegisterAllSplitters()`
   - Processors: Add to `RegisterAllPrimitives()`

6. **Write unit tests**: Create `*_test.go` file with comprehensive test cases
   - Test configuration validation
   - Test processing logic with various inputs
   - Test edge cases (empty input, missing fields, etc.)

7. **Create documentation**: Add `./documentation/config/my_primitive.md`
   - Explain what the primitive does
   - Show configuration options
   - Provide example TOML snippets
   - Include use cases

### Configuration Handling
- Config values come as `map[string]interface{}`
- For arrays: `values, ok := config["key"].([]interface{})`
- For nested maps: `nested, ok := config["key"].(map[string]interface{})`
- Always validate required fields and return `ConfigError` on failure
- Use descriptive field names in config (e.g., `field_name`, `needle`, `replacement_value`)

### Error Handling
- Use `&primitives.ConfigError{Field: "field_name", Message: "error message"}` for configuration errors
- Return errors from constructors, not from Process/Stream methods
- Process methods should handle missing fields gracefully (skip record or pass through)

### Field Type Handling
- Always preserve field types when modifying records
- Use `GetString()`, `GetInt()`, `GetFloat()`, `GetTimestamp()` for type-safe access
- When converting types, use `field_converter` transformer
- For string manipulation before conversion, use `field_replacer` transformer

### Performance Considerations
- Use buffered channels (size 100 is typical)
- For splitters, prefer `bufio.Scanner` for line-by-line reading
- Avoid `io.ReadAll()` except for small, necessary cases
- Aggregators and sorters must buffer all records - this is acceptable for their use case
- Reporters should flush buffers after writing all records

## Code Style

### Package Organization
- `internal/types/`: Core data structures (Record, Stream, interfaces)
- `internal/pipeline/`: Pipeline execution, configuration, registries
- `internal/primitives/`: All primitive implementations
- `cmd/loganalyser/`: Main application entry point

### Naming Conventions
- Primitive names in config: `snake_case` (e.g., `field_replacer`)
- Config field names: `snake_case` (e.g., `field_name`, `replacement_value`)

### Testing
- Every primitive must have unit tests
- Test configuration validation, processing logic, edge cases

### Documentation
- Each primitive must have markdown doc in `./documentation/config/`
- Include: description, configuration options, examples, use cases
- Reference example pipeline configs in `my_pipelines/`

## Example Pipeline Flow

```toml
# 1. Splitter reads from file, creates records with "line" field
splitter = { type = "line_splitter" }

# 2. Filter to keep only relevant lines
[[steps]]
type = "field_match"
field_name = "line"
operator = "contains"
value = "Pause"

# 3. Parser extracts structured fields
[[steps]]
type = "regex_parser"
pattern = '^\[([^\]]+)\].*?GC\((\d+)\).*?(\d+,\d+)ms$'
field_names = ["timestamp", "gc_sequence", "pause_time_ms"]

# 4. Transformers modify fields
[[steps]]
type = "field_replacer"
field_name = "pause_time_ms"
needle = ","
replacement_value = "."

[[steps]]
type = "field_converter"
field_name = "pause_time_ms"
target_type = "float"

# 5. Reporter outputs results
[[steps]]
type = "csv"
output = "/tmp/output.csv"
columns = ["timestamp", "gc_sequence", "pause_time_ms"]
header = true
```

## Common Patterns

### Cloning Records
Always clone before modifying:
```go
newRecord := record.Clone()
newRecord.AddField("new_field", types.FieldTypeString, "value")
```

### Type-Safe Field Access
```go
if strValue, exists := record.GetString("field_name"); exists {
    // Use strValue
}
```

### Channel Processing
```go
output := make(chan *types.Record, 100)
go func() {
    defer close(output)
    for record := range input {
        // Process record
        output <- processedRecord
    }
}()
return output
```

### Configuration Validation
```go
value, ok := config["required_field"].(string)
if !ok {
    return nil, &primitives.ConfigError{
        Field: "required_field",
        Message: "required_field is required and must be a string",
    }
}
```

Note: Use standard Go type assertions and error handling patterns.

## Build and Test

- Use `make build` to build the binary
- Use `make test` to run all tests
- Use `make test-cover-profile` for coverage
- Use `make clean` to remove build artifacts
- Binary output: `loganalyser` (ignored in .gitignore)

## Important Notes

- **Follow Go best practices**: Adhere to standard Go conventions, idioms, and best practices for code style, testing, error handling, and documentation
- **Streaming is critical**: Never use `io.ReadAll()` for large files in splitters
- **Immutable records**: Always clone records before modifying in transformers
- **Type preservation**: Preserve field types when updating field values
- **Error handling**: Return configuration errors from constructors, handle missing fields gracefully in Process methods
- **Documentation**: Every primitive needs both unit tests and markdown documentation
- **Registration**: Don't forget to register new primitives in `register.go`

