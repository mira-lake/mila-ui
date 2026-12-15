package chartexamples

import (
	"fmt"

	mygochart "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// LineModel holds host-owned state for line chart examples.
type LineModel struct {
	Chart       chart.LineChartState
	Initialized bool
}

// LineChart01 demonstrates a basic linear line chart with visible sample point markers.
//
//mila:example LineChart-01
func LineChart01(model *LineModel) {
	// Initialize outside View; retain model.Chart on the owning window model.
	// Replace accepts detached snapshots; math.NaN() marks a missing observation.
	if !model.Initialized {
		snapshot := chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "0", Label: "08:00", X: 0},
				{ID: "1", Label: "09:00", X: 1},
				{ID: "2", Label: "10:00", X: 2},
				{ID: "3", Label: "11:00", X: 3},
				{ID: "4", Label: "12:00", X: 4},
				{ID: "5", Label: "13:00", X: 5},
				{ID: "6", Label: "14:00", X: 6},
				{ID: "7", Label: "15:00", X: 7},
				{ID: "8", Label: "16:00", X: 8},
				{ID: "9", Label: "17:00", X: 9},
				{ID: "10", Label: "18:00", X: 10},
				{ID: "11", Label: "19:00", X: 11},
			},
			Series: []chart.LineChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{49, 52.6, 51.1, 47.6, 45.4, 45.1, 44.5, 41.2, 34.8, 28.6, 27.2, 33}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	// Import mygochart "github.com/egoist/mygo/ui/chart" for the curve.
	chart.LineChart(&model.Chart, chart.LineChartOptions{
		Label:       prop.Str("Generation speed · Sample data"),
		Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
		Unit:        prop.Str("Token/s"),
		Height:      250,
		Curve:       mygochart.CurveLinear,
		ShowPoints:  true,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// LineChart02 demonstrates a smooth monotone line chart.
//
//mila:example LineChart-02
func LineChart02(model *LineModel) {
	// Initialize outside View; retain model.Chart on the owning window model.
	// Replace accepts detached snapshots; math.NaN() marks a missing observation.
	if !model.Initialized {
		snapshot := chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "0", Label: "08:00", X: 0},
				{ID: "1", Label: "09:00", X: 1},
				{ID: "2", Label: "10:00", X: 2},
				{ID: "3", Label: "11:00", X: 3},
				{ID: "4", Label: "12:00", X: 4},
				{ID: "5", Label: "13:00", X: 5},
				{ID: "6", Label: "14:00", X: 6},
				{ID: "7", Label: "15:00", X: 7},
				{ID: "8", Label: "16:00", X: 8},
				{ID: "9", Label: "17:00", X: 9},
				{ID: "10", Label: "18:00", X: 10},
				{ID: "11", Label: "19:00", X: 11},
			},
			Series: []chart.LineChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{49, 52.6, 51.1, 47.6, 45.4, 45.1, 44.5, 41.2, 34.8, 28.6, 27.2, 33}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	// Import mygochart "github.com/egoist/mygo/ui/chart" for the curve.
	chart.LineChart(&model.Chart, chart.LineChartOptions{
		Label:       prop.Str("Generation speed · Sample data"),
		Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
		Unit:        prop.Str("Token/s"),
		Height:      250,
		Curve:       mygochart.CurveMonotone,
		ShowPoints:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// LineChart03 demonstrates a multi-series line chart with shared point inspection.
//
//mila:example LineChart-03
func LineChart03(model *LineModel) {
	// Initialize outside View; retain model.Chart on the owning window model.
	// Replace accepts detached snapshots; math.NaN() marks a missing observation.
	if !model.Initialized {
		snapshot := chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "0", Label: "08:00", X: 0},
				{ID: "1", Label: "09:00", X: 1},
				{ID: "2", Label: "10:00", X: 2},
				{ID: "3", Label: "11:00", X: 3},
				{ID: "4", Label: "12:00", X: 4},
				{ID: "5", Label: "13:00", X: 5},
				{ID: "6", Label: "14:00", X: 6},
				{ID: "7", Label: "15:00", X: 7},
				{ID: "8", Label: "16:00", X: 8},
				{ID: "9", Label: "17:00", X: 9},
				{ID: "10", Label: "18:00", X: 10},
				{ID: "11", Label: "19:00", X: 11},
			},
			Series: []chart.LineChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{49, 52.6, 51.1, 47.6, 45.4, 45.1, 44.5, 41.2, 34.8, 28.6, 27.2, 33}},
				{ID: "series-1", Label: "Astra", Values: []float64{75.1, 74.3, 66.8, 57.3, 51, 49.7, 51.4, 53.1, 53, 52.4, 54.2, 60.1}},
				{ID: "series-2", Label: "Terra", Values: []float64{91.9, 85, 72.9, 61.8, 57.3, 60.5, 68.5, 76, 79.7, 79.7, 78.9, 79.5}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	// Import mygochart "github.com/egoist/mygo/ui/chart" for the curve.
	chart.LineChart(&model.Chart, chart.LineChartOptions{
		Label:       prop.Str("Generation speed · Sample data"),
		Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
		Unit:        prop.Str("Token/s"),
		Height:      250,
		Curve:       mygochart.CurveMonotone,
		ShowPoints:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// LineChart04 demonstrates a stepped line chart for discrete state transitions.
//
//mila:example LineChart-04
func LineChart04(model *LineModel) {
	// Initialize outside View; retain model.Chart on the owning window model.
	// Replace accepts detached snapshots; math.NaN() marks a missing observation.
	if !model.Initialized {
		snapshot := chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "0", Label: "08:00", X: 0},
				{ID: "1", Label: "09:00", X: 1},
				{ID: "2", Label: "10:00", X: 2},
				{ID: "3", Label: "11:00", X: 3},
				{ID: "4", Label: "12:00", X: 4},
				{ID: "5", Label: "13:00", X: 5},
				{ID: "6", Label: "14:00", X: 6},
				{ID: "7", Label: "15:00", X: 7},
				{ID: "8", Label: "16:00", X: 8},
				{ID: "9", Label: "17:00", X: 9},
				{ID: "10", Label: "18:00", X: 10},
				{ID: "11", Label: "19:00", X: 11},
			},
			Series: []chart.LineChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{24, 24, 36, 36, 36, 48, 48, 42, 42, 60, 60, 60}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	// Import mygochart "github.com/egoist/mygo/ui/chart" for the curve.
	chart.LineChart(&model.Chart, chart.LineChartOptions{
		Label:       prop.Str("Generation speed · Sample data"),
		Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
		Unit:        prop.Str("Token/s"),
		Height:      250,
		Curve:       mygochart.CurveStepAfter,
		ShowPoints:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
}

// LineChart05 demonstrates a line chart with a horizontal target threshold reference line.
//
//mila:example LineChart-05
func LineChart05(model *LineModel) {
	// Initialize outside View; retain model.Chart on the owning window model.
	// Replace accepts detached snapshots; math.NaN() marks a missing observation.
	if !model.Initialized {
		snapshot := chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "0", Label: "08:00", X: 0},
				{ID: "1", Label: "09:00", X: 1},
				{ID: "2", Label: "10:00", X: 2},
				{ID: "3", Label: "11:00", X: 3},
				{ID: "4", Label: "12:00", X: 4},
				{ID: "5", Label: "13:00", X: 5},
				{ID: "6", Label: "14:00", X: 6},
				{ID: "7", Label: "15:00", X: 7},
				{ID: "8", Label: "16:00", X: 8},
				{ID: "9", Label: "17:00", X: 9},
				{ID: "10", Label: "18:00", X: 10},
				{ID: "11", Label: "19:00", X: 11},
			},
			Series: []chart.LineChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{49, 52.6, 51.1, 47.6, 45.4, 45.1, 44.5, 41.2, 34.8, 28.6, 27.2, 33}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	// Import mygochart "github.com/egoist/mygo/ui/chart" for the curve.
	chart.LineChart(&model.Chart, chart.LineChartOptions{
		Label:       prop.Str("Generation speed · Sample data"),
		Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
		Unit:        prop.Str("Token/s"),
		Height:      250,
		Curve:       mygochart.CurveLinear,
		ShowPoints:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
		Thresholds: func() []chart.LineChartThreshold {
			return []chart.LineChartThreshold{{Label: "Target speed", Value: 55}}
		},
	})
}

// LineChart06 demonstrates a sliding-window live telemetry line chart driven by host snapshots.
//
//mila:example LineChart-06
func LineChart06(model *LineModel) {
	// Initialize outside View; retain model.Chart on the owning window model.
	// Replace accepts detached snapshots; math.NaN() marks a missing observation.
	if !model.Initialized {
		snapshot := chart.LineChartSnapshot{
			Points: []chart.LineChartPoint{
				{ID: "0", Label: "00:00", X: 0},
				{ID: "1", Label: "00:01", X: 1},
				{ID: "2", Label: "00:02", X: 2},
				{ID: "3", Label: "00:03", X: 3},
				{ID: "4", Label: "00:04", X: 4},
				{ID: "5", Label: "00:05", X: 5},
				{ID: "6", Label: "00:06", X: 6},
				{ID: "7", Label: "00:07", X: 7},
				{ID: "8", Label: "00:08", X: 8},
				{ID: "9", Label: "00:09", X: 9},
				{ID: "10", Label: "00:10", X: 10},
				{ID: "11", Label: "00:11", X: 11},
				{ID: "12", Label: "00:12", X: 12},
				{ID: "13", Label: "00:13", X: 13},
				{ID: "14", Label: "00:14", X: 14},
				{ID: "15", Label: "00:15", X: 15},
				{ID: "16", Label: "00:16", X: 16},
				{ID: "17", Label: "00:17", X: 17},
				{ID: "18", Label: "00:18", X: 18},
				{ID: "19", Label: "00:19", X: 19},
				{ID: "20", Label: "00:20", X: 20},
				{ID: "21", Label: "00:21", X: 21},
				{ID: "22", Label: "00:22", X: 22},
				{ID: "23", Label: "00:23", X: 23},
				{ID: "24", Label: "00:24", X: 24},
				{ID: "25", Label: "00:25", X: 25},
				{ID: "26", Label: "00:26", X: 26},
				{ID: "27", Label: "00:27", X: 27},
				{ID: "28", Label: "00:28", X: 28},
				{ID: "29", Label: "00:29", X: 29},
				{ID: "30", Label: "00:30", X: 30},
				{ID: "31", Label: "00:31", X: 31},
				{ID: "32", Label: "00:32", X: 32},
				{ID: "33", Label: "00:33", X: 33},
				{ID: "34", Label: "00:34", X: 34},
				{ID: "35", Label: "00:35", X: 35},
			},
			Series: []chart.LineChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{
					49, 52.6, 51.1, 47.6, 45.4, 45.1, 44.5, 41.2, 34.8, 28.6, 27.2, 33,
					44.4, 55.7, 60.9, 57.2, 47.2, 36.5, 30.3, 30.5, 34.6, 38.8, 40.7, 41.1,
					42.6, 47, 52.7, 55.8, 52.6, 43.1, 31.4, 23.8, 24.6, 33.3, 45, 53.7,
				}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	// Import mygochart "github.com/egoist/mygo/ui/chart" for the curve.
	chart.LineChart(&model.Chart, chart.LineChartOptions{
		Label:       prop.Str("Generation speed · Sample data"),
		Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
		Unit:        prop.Str("Token/s"),
		Height:      250,
		Curve:       mygochart.CurveMonotone,
		ShowPoints:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
	})
	// Your host supplies later observations with model.Chart.Replace inside Window.Update.
	// Preserve point IDs; cap retained samples at the host's intended window.
	// Stop the host's sampling job on disposal. The chart creates no timer.
}
