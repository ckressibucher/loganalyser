package reporters

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/ckressibucher/loganalyser/internal/primitives"
	"github.com/ckressibucher/loganalyser/internal/types"
	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
	echartsTypes "github.com/go-echarts/go-echarts/v2/types"
)

// HTMLChartReporter outputs records as interactive HTML charts using go-echarts
type HTMLChartReporter struct {
	output       *os.File
	chartType    string
	title        string
	xAxis        string
	yAxis        string
	outerBounds  string // "whiskers" or "minmax"
	showOutliers bool   // Whether to display outliers as scatter points
}

// NewHTMLChartReporter creates a new HTML chart reporter
func NewHTMLChartReporter(config map[string]interface{}) (*HTMLChartReporter, error) {
	hr := &HTMLChartReporter{
		chartType:    "boxplot",
		title:        "Chart",
		outerBounds:  "whiskers", // Default: use whisker bounds
		showOutliers: true,       // Default: show outliers if available
	}

	output, ok := config["output"].(string)
	if !ok || output == "" {
		return nil, &primitives.ConfigError{Field: "output", Message: "output is required and cannot be stdout"}
	}
	if output == "stdout" {
		return nil, &primitives.ConfigError{Field: "output", Message: "output cannot be stdout for HTML charts"}
	}

	file, err := os.Create(output)
	if err != nil {
		return nil, fmt.Errorf("failed to create output file: %w", err)
	}
	hr.output = file

	if chartType, ok := config["chart_type"].(string); ok {
		hr.chartType = chartType
	}

	if title, ok := config["title"].(string); ok {
		hr.title = title
	}

	if xAxis, ok := config["x_axis"].(string); ok {
		hr.xAxis = xAxis
	}

	if yAxis, ok := config["y_axis"].(string); ok {
		hr.yAxis = yAxis
	}

	if outerBounds, ok := config["outer_bounds"].(string); ok {
		if outerBounds != "whiskers" && outerBounds != "minmax" {
			return nil, &primitives.ConfigError{Field: "outer_bounds", Message: "outer_bounds must be 'whiskers' or 'minmax'"}
		}
		hr.outerBounds = outerBounds
	}

	if showOutliers, ok := config["show_outliers"].(bool); ok {
		hr.showOutliers = showOutliers
	}

	return hr, nil
}

// Process implements Processor interface
func (hr *HTMLChartReporter) Process(input types.Stream) types.Stream {
	output := make(chan *types.Record, 100)

	go func() {
		defer close(output)
		if hr.output != nil {
			defer hr.output.Close()
		}

		// Collect all records
		var records []*types.Record
		for record := range input {
			records = append(records, record)
			output <- record // Pass through
		}

		if len(records) == 0 {
			return
		}

		// Generate chart based on type
		switch hr.chartType {
		case "boxplot":
			hr.renderBoxplot(records)
		default:
			// Unknown chart type, write error message
			fmt.Fprintf(hr.output, "<html><body><h1>Error: Unknown chart type '%s'</h1></body></html>", hr.chartType)
		}
	}()

	return output
}

// renderBoxplot renders a boxplot chart from boxplot aggregator output
func (hr *HTMLChartReporter) renderBoxplot(records []*types.Record) {
	// Create boxplot chart
	boxplot := charts.NewBoxPlot()
	boxplot.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{
			Title: hr.title,
		}),
		charts.WithTooltipOpts(opts.Tooltip{
			Show: opts.Bool(true),
		}),
	)

	// Prepare data
	var boxplotData []opts.BoxPlotData
	var xAxisLabels []string
	var scatterData []opts.ScatterData

	// Process records to extract boxplot data and outliers
	for i, record := range records {
		// Extract boxplot statistics
		q1, _ := record.GetFloat("q1")
		median, _ := record.GetFloat("median")
		q3, _ := record.GetFloat("q3")

		// Determine outer bounds based on configuration
		var lowerBound, upperBound float64
		if hr.outerBounds == "minmax" {
			lowerBound, _ = record.GetFloat("min")
			upperBound, _ = record.GetFloat("max")
		} else {
			// Default: use whiskers
			lowerBound, _ = record.GetFloat("lower_whisker")
			upperBound, _ = record.GetFloat("upper_whisker")
		}

		// ECharts boxplot expects data in format: [lower_bound, q1, median, q3, upper_bound]
		boxplotData = append(boxplotData, opts.BoxPlotData{
			Value: []float64{lowerBound, q1, median, q3, upperBound},
		})

		// Get X-axis label
		label := ""
		if hr.xAxis != "" {
			// Try to get as string first (for timestamps converted to string)
			if str, exists := record.GetString(hr.xAxis); exists {
				label = str
			} else if ts, exists := record.GetTimestamp(hr.xAxis); exists {
				// Format timestamp
				label = ts.Format(time.RFC3339)
			}
		} else {
			// Use index if no x_axis specified
			label = fmt.Sprintf("Series %d", len(xAxisLabels)+1)
		}
		xAxisLabels = append(xAxisLabels, label)

		// Process outliers if enabled
		if hr.showOutliers {
			if outliersStr, exists := record.GetString("outliers"); exists && outliersStr != "" {
				outliers := parseOutliers(outliersStr)
				xIndex := float64(i) // X-axis index (0-based)
				for _, outlierValue := range outliers {
					// Scatter data format: [x_index, y_value]
					scatterData = append(scatterData, opts.ScatterData{
						Value: []float64{xIndex, outlierValue},
					})
				}
			}
		}
	}

	// Set X-axis and add boxplot series
	boxplot.SetXAxis(xAxisLabels).AddSeries("boxplot", boxplotData)

	// Add scatter series for outliers if any exist
	// We manually add it to the boxplot chart's MultiSeries so they overlay on the same chart
	if len(scatterData) > 0 {
		// Create scatter series manually and add it to boxplot's MultiSeries
		scatterSeries := charts.SingleSeries{
			Name: "outliers",
			Type: echartsTypes.ChartScatter,
			Data: scatterData,
		}

		// Configure scatter series options using SeriesOpts
		scatterSeries.ConfigureSeriesOpts(
			charts.WithItemStyleOpts(opts.ItemStyle{
				Color: "#ff0000", // Red color for outliers
			}),
			charts.WithScatterChartOpts(opts.ScatterChart{
				SymbolSize: 8, // Small symbol size
			}),
		)

		// Add scatter series to boxplot's MultiSeries
		boxplot.MultiSeries = append(boxplot.MultiSeries, scatterSeries)
	}

	// Create page and add chart (with or without outliers)
	page := components.NewPage()
	page.AddCharts(boxplot)
	page.Render(hr.output)
}

// parseOutliers parses comma-separated outlier string into float slice
func parseOutliers(outliersStr string) []float64 {
	if outliersStr == "" {
		return nil
	}

	parts := strings.Split(outliersStr, ",")
	outliers := make([]float64, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if val, err := strconv.ParseFloat(part, 64); err == nil {
			outliers = append(outliers, val)
		}
	}
	return outliers
}
