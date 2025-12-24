package pipeline

import (
	"io"

	"github.com/ckressibucher/loganalyser/internal/primitives/aggregators"
	"github.com/ckressibucher/loganalyser/internal/primitives/filters"
	"github.com/ckressibucher/loganalyser/internal/primitives/parsers"
	"github.com/ckressibucher/loganalyser/internal/primitives/reporters"
	"github.com/ckressibucher/loganalyser/internal/primitives/sorters"
	"github.com/ckressibucher/loganalyser/internal/primitives/splitters"
	"github.com/ckressibucher/loganalyser/internal/primitives/timewindows"
	"github.com/ckressibucher/loganalyser/internal/primitives/transformers"
	"github.com/ckressibucher/loganalyser/internal/types"
)

// RegisterAllSplitters registers all built-in splitters
func RegisterAllSplitters(registry *SplitterRegistry) {
	// Line splitter
	registry.Register("line_splitter", func(reader io.Reader, config map[string]interface{}) (types.Source, error) {
		return splitters.NewLineSplitter(reader, config)
	})

	// Blank line splitter
	registry.Register("blank_line_splitter", func(reader io.Reader, config map[string]interface{}) (types.Source, error) {
		return splitters.NewBlankLineSplitter(reader, config)
	})
}

// RegisterAllPrimitives registers all built-in processors (non-splitters)
func RegisterAllPrimitives(registry *Registry) {
	// Parsers
	registry.Register("json_parser", func(config map[string]interface{}) (types.Processor, error) {
		return parsers.NewJSONParser(config)
	})
	registry.Register("regex_parser", func(config map[string]interface{}) (types.Processor, error) {
		return parsers.NewRegexParser(config)
	})
	registry.Register("delimited_parser", func(config map[string]interface{}) (types.Processor, error) {
		return parsers.NewDelimitedParser(config)
	})
	registry.Register("keyvalue_parser", func(config map[string]interface{}) (types.Processor, error) {
		return parsers.NewKeyValueParser(config)
	})

	// Transformers
	registry.Register("field_extractor", func(config map[string]interface{}) (types.Processor, error) {
		return transformers.NewFieldExtractor(config)
	})
	registry.Register("field_converter", func(config map[string]interface{}) (types.Processor, error) {
		return transformers.NewFieldConverter(config)
	})
	registry.Register("field_renamer", func(config map[string]interface{}) (types.Processor, error) {
		return transformers.NewFieldRenamer(config)
	})
	registry.Register("field_replacer", func(config map[string]interface{}) (types.Processor, error) {
		return transformers.NewFieldReplacer(config)
	})

	// Filters
	registry.Register("field_match", func(config map[string]interface{}) (types.Processor, error) {
		return filters.NewFieldMatchFilter(config)
	})
	registry.Register("numeric_range", func(config map[string]interface{}) (types.Processor, error) {
		return filters.NewNumericRangeFilter(config)
	})
	registry.Register("field_exists", func(config map[string]interface{}) (types.Processor, error) {
		return filters.NewFieldExistsFilter(config)
	})

	// Aggregators
	registry.Register("count", func(config map[string]interface{}) (types.Processor, error) {
		return aggregators.NewCountAggregator(config)
	})
	registry.Register("sum", func(config map[string]interface{}) (types.Processor, error) {
		return aggregators.NewSumAggregator(config)
	})
	registry.Register("average", func(config map[string]interface{}) (types.Processor, error) {
		return aggregators.NewAverageAggregator(config)
	})
	registry.Register("percentile", func(config map[string]interface{}) (types.Processor, error) {
		return aggregators.NewPercentileAggregator(config)
	})
	registry.Register("group_by", func(config map[string]interface{}) (types.Processor, error) {
		return aggregators.NewGroupByAggregator(config)
	})
	registry.Register("stats", func(config map[string]interface{}) (types.Processor, error) {
		return aggregators.NewStatsAggregator(config)
	})
	registry.Register("boxplot", func(config map[string]interface{}) (types.Processor, error) {
		return aggregators.NewBoxplotAggregator(config)
	})

	// Time Windows
	registry.Register("tumbling_window", func(config map[string]interface{}) (types.Processor, error) {
		return timewindows.NewTumblingWindow(config)
	})
	registry.Register("sliding_window", func(config map[string]interface{}) (types.Processor, error) {
		return timewindows.NewSlidingWindow(config)
	})

	// Sorters
	registry.Register("field_sorter", func(config map[string]interface{}) (types.Processor, error) {
		return sorters.NewFieldSorter(config)
	})

	// Reporters
	registry.Register("table", func(config map[string]interface{}) (types.Processor, error) {
		return reporters.NewTableReporter(config)
	})
	registry.Register("csv", func(config map[string]interface{}) (types.Processor, error) {
		return reporters.NewCSVReporter(config)
	})
	registry.Register("json", func(config map[string]interface{}) (types.Processor, error) {
		return reporters.NewJSONReporter(config)
	})
	registry.Register("html_chart", func(config map[string]interface{}) (types.Processor, error) {
		return reporters.NewHTMLChartReporter(config)
	})
}
