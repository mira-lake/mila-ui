// Package chartexamples contains canonical, compilable Mila UI chart usage examples
// covering area, bar, line, and pie/donut charts.
package chartexamples

import (
	"fmt"
	"math"

	mygochart "github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// AreaModel holds host-owned state for area chart examples.
type AreaModel struct {
	Chart       chart.AreaChartState
	Initialized bool
}

// AreaChart01 demonstrates a basic linear single-series area chart.
//
//mila:example AreaChart-01
func AreaChart01(model *AreaModel) {
	// Import github.com/egoist/mygo/ui/chart as mygochart.
	// Retain one chart.AreaChartState per chart on the owning window model.
	// Adopt host snapshots outside View on the UI thread.
	if !model.Initialized {
		snapshot := chart.AreaChartSnapshot{
			Points: []chart.AreaChartPoint{
				{ID: "0", Label: "11/01", X: 0},
				{ID: "1", Label: "11/02", X: 1},
				{ID: "2", Label: "11/03", X: 2},
				{ID: "3", Label: "11/04", X: 3},
				{ID: "4", Label: "11/05", X: 4},
				{ID: "5", Label: "11/06", X: 5},
				{ID: "6", Label: "11/07", X: 6},
				{ID: "7", Label: "11/08", X: 7},
				{ID: "8", Label: "11/09", X: 8},
				{ID: "9", Label: "11/10", X: 9},
				{ID: "10", Label: "11/11", X: 10},
				{ID: "11", Label: "11/12", X: 11},
			},
			Series: []chart.AreaChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{32, 37.8, 42.1, 44, 42.9, 39.2, 33.7, 27.8, 22.9, 20.3, 20.5, 23.5}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.AreaChart(&model.Chart, chart.AreaChartOptions{
		LineChartOptions: chart.LineChartOptions{
			Label:       prop.Str("Daily usage · Sample data"),
			Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
			Unit:        prop.Str("kToken"),
			Height:      250,
			Curve:       mygochart.CurveLinear,
			ShowPoints:  false,
			Loading:     prop.False,
			Error:       prop.Str(""),
			FormatValue: func(v float64) string {
				if r := math.Round(v*10) / 10; r == math.Trunc(r) {
					return fmt.Sprintf("%.0f", r+0)
				}
				return fmt.Sprintf("%.1f", v)
			},
		},
		Mode:     chart.AreaOverlay,
		Gradient: false,
	})
}

// AreaChart02 demonstrates a smooth monotone area chart with a vertical gradient fill.
//
//mila:example AreaChart-02
func AreaChart02(model *AreaModel) {
	// Import github.com/egoist/mygo/ui/chart as mygochart.
	// Retain one chart.AreaChartState per chart on the owning window model.
	// Adopt host snapshots outside View on the UI thread.
	if !model.Initialized {
		snapshot := chart.AreaChartSnapshot{
			Points: []chart.AreaChartPoint{
				{ID: "0", Label: "11/01", X: 0},
				{ID: "1", Label: "11/02", X: 1},
				{ID: "2", Label: "11/03", X: 2},
				{ID: "3", Label: "11/04", X: 3},
				{ID: "4", Label: "11/05", X: 4},
				{ID: "5", Label: "11/06", X: 5},
				{ID: "6", Label: "11/07", X: 6},
				{ID: "7", Label: "11/08", X: 7},
				{ID: "8", Label: "11/09", X: 8},
				{ID: "9", Label: "11/10", X: 9},
				{ID: "10", Label: "11/11", X: 10},
				{ID: "11", Label: "11/12", X: 11},
			},
			Series: []chart.AreaChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{32, 37.8, 42.1, 44, 42.9, 39.2, 33.7, 27.8, 22.9, 20.3, 20.5, 23.5}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.AreaChart(&model.Chart, chart.AreaChartOptions{
		LineChartOptions: chart.LineChartOptions{
			Label:       prop.Str("Daily usage · Sample data"),
			Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
			Unit:        prop.Str("kToken"),
			Height:      250,
			Curve:       mygochart.CurveMonotone,
			ShowPoints:  false,
			Loading:     prop.False,
			Error:       prop.Str(""),
			FormatValue: func(v float64) string {
				if r := math.Round(v*10) / 10; r == math.Trunc(r) {
					return fmt.Sprintf("%.0f", r+0)
				}
				return fmt.Sprintf("%.1f", v)
			},
		},
		Mode:     chart.AreaOverlay,
		Gradient: true,
	})
}

// AreaChart03 demonstrates a multi-series overlaid area chart.
//
//mila:example AreaChart-03
func AreaChart03(model *AreaModel) {
	// Import github.com/egoist/mygo/ui/chart as mygochart.
	// Retain one chart.AreaChartState per chart on the owning window model.
	// Adopt host snapshots outside View on the UI thread.
	if !model.Initialized {
		snapshot := chart.AreaChartSnapshot{
			Points: []chart.AreaChartPoint{
				{ID: "0", Label: "11/01", X: 0},
				{ID: "1", Label: "11/02", X: 1},
				{ID: "2", Label: "11/03", X: 2},
				{ID: "3", Label: "11/04", X: 3},
				{ID: "4", Label: "11/05", X: 4},
				{ID: "5", Label: "11/06", X: 5},
				{ID: "6", Label: "11/07", X: 6},
				{ID: "7", Label: "11/08", X: 7},
				{ID: "8", Label: "11/09", X: 8},
				{ID: "9", Label: "11/10", X: 9},
				{ID: "10", Label: "11/11", X: 10},
				{ID: "11", Label: "11/12", X: 11},
			},
			Series: []chart.AreaChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{32, 37.8, 42.1, 44, 42.9, 39.2, 33.7, 27.8, 22.9, 20.3, 20.5, 23.5}},
				{ID: "series-1", Label: "Astra", Values: []float64{47.6, 50.6, 50.7, 47.9, 43, 37.1, 31.7, 28, 27, 29, 33.4, 39.2}},
				{ID: "series-2", Label: "Terra", Values: []float64{58, 56.4, 52.2, 46.5, 40.7, 36.2, 34.1, 34.9, 38.4, 43.8, 49.7, 54.7}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.AreaChart(&model.Chart, chart.AreaChartOptions{
		LineChartOptions: chart.LineChartOptions{
			Label:       prop.Str("Daily usage · Sample data"),
			Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
			Unit:        prop.Str("kToken"),
			Height:      250,
			Curve:       mygochart.CurveMonotone,
			ShowPoints:  false,
			Loading:     prop.False,
			Error:       prop.Str(""),
			FormatValue: func(v float64) string {
				if r := math.Round(v*10) / 10; r == math.Trunc(r) {
					return fmt.Sprintf("%.0f", r+0)
				}
				return fmt.Sprintf("%.1f", v)
			},
		},
		Mode:     chart.AreaOverlay,
		Gradient: false,
	})
}

// AreaChart04 demonstrates a stacked multi-series area chart.
//
//mila:example AreaChart-04
func AreaChart04(model *AreaModel) {
	// Import github.com/egoist/mygo/ui/chart as mygochart.
	// Retain one chart.AreaChartState per chart on the owning window model.
	// Adopt host snapshots outside View on the UI thread.
	if !model.Initialized {
		snapshot := chart.AreaChartSnapshot{
			Points: []chart.AreaChartPoint{
				{ID: "0", Label: "11/01", X: 0},
				{ID: "1", Label: "11/02", X: 1},
				{ID: "2", Label: "11/03", X: 2},
				{ID: "3", Label: "11/04", X: 3},
				{ID: "4", Label: "11/05", X: 4},
				{ID: "5", Label: "11/06", X: 5},
				{ID: "6", Label: "11/07", X: 6},
				{ID: "7", Label: "11/08", X: 7},
				{ID: "8", Label: "11/09", X: 8},
				{ID: "9", Label: "11/10", X: 9},
				{ID: "10", Label: "11/11", X: 10},
				{ID: "11", Label: "11/12", X: 11},
			},
			Series: []chart.AreaChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{32, 37.8, 42.1, 44, 42.9, 39.2, 33.7, 27.8, 22.9, 20.3, 20.5, 23.5}},
				{ID: "series-1", Label: "Astra", Values: []float64{47.6, 50.6, 50.7, 47.9, 43, 37.1, 31.7, 28, 27, 29, 33.4, 39.2}},
				{ID: "series-2", Label: "Terra", Values: []float64{58, 56.4, 52.2, 46.5, 40.7, 36.2, 34.1, 34.9, 38.4, 43.8, 49.7, 54.7}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.AreaChart(&model.Chart, chart.AreaChartOptions{
		LineChartOptions: chart.LineChartOptions{
			Label:       prop.Str("Daily usage · Sample data"),
			Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
			Unit:        prop.Str("kToken"),
			Height:      250,
			Curve:       mygochart.CurveMonotone,
			ShowPoints:  false,
			Loading:     prop.False,
			Error:       prop.Str(""),
			FormatValue: func(v float64) string {
				if r := math.Round(v*10) / 10; r == math.Trunc(r) {
					return fmt.Sprintf("%.0f", r+0)
				}
				return fmt.Sprintf("%.1f", v)
			},
		},
		Mode:     chart.AreaStacked,
		Gradient: false,
	})
}

// AreaChart05 demonstrates a 100% normalized multi-series area chart.
//
//mila:example AreaChart-05
func AreaChart05(model *AreaModel) {
	// Import github.com/egoist/mygo/ui/chart as mygochart.
	// Retain one chart.AreaChartState per chart on the owning window model.
	// Adopt host snapshots outside View on the UI thread.
	if !model.Initialized {
		snapshot := chart.AreaChartSnapshot{
			Points: []chart.AreaChartPoint{
				{ID: "0", Label: "11/01", X: 0},
				{ID: "1", Label: "11/02", X: 1},
				{ID: "2", Label: "11/03", X: 2},
				{ID: "3", Label: "11/04", X: 3},
				{ID: "4", Label: "11/05", X: 4},
				{ID: "5", Label: "11/06", X: 5},
				{ID: "6", Label: "11/07", X: 6},
				{ID: "7", Label: "11/08", X: 7},
				{ID: "8", Label: "11/09", X: 8},
				{ID: "9", Label: "11/10", X: 9},
				{ID: "10", Label: "11/11", X: 10},
				{ID: "11", Label: "11/12", X: 11},
			},
			Series: []chart.AreaChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{32, 37.8, 42.1, 44, 42.9, 39.2, 33.7, 27.8, 22.9, 20.3, 20.5, 23.5}},
				{ID: "series-1", Label: "Astra", Values: []float64{47.6, 50.6, 50.7, 47.9, 43, 37.1, 31.7, 28, 27, 29, 33.4, 39.2}},
				{ID: "series-2", Label: "Terra", Values: []float64{58, 56.4, 52.2, 46.5, 40.7, 36.2, 34.1, 34.9, 38.4, 43.8, 49.7, 54.7}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.AreaChart(&model.Chart, chart.AreaChartOptions{
		LineChartOptions: chart.LineChartOptions{
			Label:       prop.Str("Daily usage · Sample data"),
			Description: prop.Str("Hover or use Left and Right to inspect a reading. Home and End jump to the first and last readings. Esc clears the highlight."),
			Unit:        prop.Str("kToken"),
			Height:      250,
			Curve:       mygochart.CurveMonotone,
			ShowPoints:  false,
			Loading:     prop.False,
			Error:       prop.Str(""),
			FormatValue: func(v float64) string { return fmt.Sprintf("%.1f", v) },
		},
		Mode:     chart.AreaNormalized,
		Gradient: false,
	})
}
