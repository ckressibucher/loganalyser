# Log analyser

This is command line tool I want to build and use to analyse log
files of different kinds, to find patterns and
extract relevant information.

Examples:

* count the number of HTTP requests to a certain route per hour
* extract the response time, and calculate percentiles
* analyse a java GC log file and extract time (when the GC occurred) and pause time for each GC

## Data Model

The tool uses a unified record model where each log entry is represented as a record
with named fields. Fields can be accessed both by name and by index (position).
This provides flexibility for different use cases:
- Named access is convenient for structured data (e.g., `record["status"]`)
- Index-based access is useful for positional formats (e.g., `record[0]` for the first field)

Each field has a type (string, integer, float, timestamp, etc.) which is important
for correct aggregations, sorting, and filtering operations.

## Idea how the tool should work

The tool should be configurable to apply

* splitters (split files, or parts of files, into lists of log entries)
* parsers (parse raw log entry strings into structured records with named fields)
* transformers (modify records by parsing fields, extracting values, adding computed fields, or transforming field values)
* filters (select records based on field values or conditions)
* aggregators (collect data over multiple log entries, e.g., count, sum, average, percentiles)
* time windows (group records into time-based segments for aggregations, e.g., tumbling windows for fixed intervals, sliding windows for overlapping intervals)
* sorters (sort log entries by a specific field)
* joiners (combine data from multiple sources, e.g., enrich log records with reference data)
* reporters (write data to a file or stdout)

These primitives are combined into a pipeline via a config file.
The tool is invoked with a pipeline-config file and an input log file.
It then applies the configured data operations to produce the result.

## Configuration Format

The pipeline configuration will use TOML format. TOML is a simple, minimal configuration
format designed for readability and ease of use, without the advanced features that
make YAML complex.

## Implementation

I want to implement a "library" of composable primitives (parsers, filters, etc.).
The pipeline config can reference them by name, configure them, and combine them
into a pipeline.

The main program's responsibility is to read the configuration, and
execute the pipeline.

## Performance

The tool will use stream processing to handle log files efficiently. Records will be
processed line-by-line as they are read, avoiding the need to load entire files into
memory. This enables analysis of large log files with minimal memory footprint.

## Testing

Each primitive must have comprehensive unit tests to ensure correctness and reliability.

## Documentation

For each primitive, a markdown documentation file should be created in `./documentation/config/` that explains:
- How the primitive works
- How to configure it in the pipeline configuration
- Configuration options and parameters
- Example usage and configuration snippets

