package chartexamples

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// BarModel holds host-owned state for bar chart examples.
type BarModel struct {
	Chart       chart.BarChartState
	Snapshot    *ui.Signal[chart.BarChartSnapshot]
	Hidden      *ui.Set[string]
	Initialized bool
}

// Replace atomically adopts a bar chart snapshot and publishes it to external controls.
func (m *BarModel) Replace(snapshot chart.BarChartSnapshot) error {
	if err := m.Chart.Replace(snapshot); err != nil {
		return err
	}
	if m.Snapshot == nil {
		m.Snapshot = ui.NewSignalFunc(snapshot, nil)
	} else {
		m.Snapshot.Set(snapshot)
	}
	m.Initialized = true
	return nil
}

// SetSeriesVisible updates both chart series visibility and external toggle state.
func (m *BarModel) SetSeriesVisible(id string, visible bool) bool {
	if !m.Chart.SetSeriesVisible(id, visible) {
		return false
	}
	if m.Hidden == nil {
		m.Hidden = ui.NewSet[string]()
	}
	m.Hidden.Set(id, !visible)
	return true
}

// BarChart01 demonstrates a vertical single-series bar chart.
//
//mila:example BarChart-01
func BarChart01(model *BarModel) {
	// Retain one chart.BarChartState per chart/window.
	// Adopt snapshots on the UI thread outside View; category order belongs to the host.
	if !model.Initialized {
		snapshot := chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: "category-0", Label: "Mon"},
				{ID: "category-1", Label: "Tue"},
				{ID: "category-2", Label: "Wed"},
				{ID: "category-3", Label: "Thu"},
				{ID: "category-4", Label: "Fri"},
				{ID: "category-5", Label: "Sat"},
				{ID: "category-6", Label: "Sun"},
			},
			Series: []chart.BarChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{35, 41.8, 45, 42.8, 36.4, 29.3, 25.2}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.BarChart(&model.Chart, chart.BarChartOptions{
		Label:       prop.Str("Usage by category · Sample data"),
		Description: prop.Str("Use Left and Right on vertical charts, or Up and Down on horizontal charts. Home and End jump to the first and last categories. Esc clears the selection."),
		Unit:        prop.Str("kToken"),
		Height:      250,
		Mode:        chart.BarGrouped,
		Horizontal:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string {
			v = math.Round(v*10) / 10
			if v == 0 {
				v = 0
			}
			return fmt.Sprintf("%g", v)
		},
	})
}

// BarChart02 demonstrates a horizontal ranking bar chart.
//
//mila:example BarChart-02
func BarChart02(model *BarModel) {
	// Retain one chart.BarChartState per chart/window.
	// Adopt snapshots on the UI thread outside View; category order belongs to the host.
	if !model.Initialized {
		snapshot := chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: "category-0", Label: "Sol"},
				{ID: "category-1", Label: "Astra"},
				{ID: "category-2", Label: "Terra"},
				{ID: "category-3", Label: "Luna"},
				{ID: "category-4", Label: "Ember"},
				{ID: "category-5", Label: "Nova"},
			},
			Series: []chart.BarChartSeries{
				{ID: "series-0", Label: "Usage", Values: []float64{92, 84, 76, 65, 54, 39}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.BarChart(&model.Chart, chart.BarChartOptions{
		Label:       prop.Str("Usage by category · Sample data"),
		Description: prop.Str("Use Left and Right on vertical charts, or Up and Down on horizontal charts. Home and End jump to the first and last categories. Esc clears the selection."),
		Unit:        prop.Str("kToken"),
		Height:      250,
		Mode:        chart.BarGrouped,
		Horizontal:  true,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string {
			v = math.Round(v*10) / 10
			if v == 0 {
				v = 0
			}
			return fmt.Sprintf("%g", v)
		},
	})
}

// BarChart03 demonstrates a grouped multi-series bar chart.
//
//mila:example BarChart-03
func BarChart03(model *BarModel) {
	// Retain one chart.BarChartState per chart/window.
	// Adopt snapshots on the UI thread outside View; category order belongs to the host.
	if !model.Initialized {
		snapshot := chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: "category-0", Label: "Mon"},
				{ID: "category-1", Label: "Tue"},
				{ID: "category-2", Label: "Wed"},
				{ID: "category-3", Label: "Thu"},
				{ID: "category-4", Label: "Fri"},
				{ID: "category-5", Label: "Sat"},
				{ID: "category-6", Label: "Sun"},
			},
			Series: []chart.BarChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{35, 41.8, 45, 42.8, 36.4, 29.3, 25.2}},
				{ID: "series-1", Label: "Astra", Values: []float64{52.4, 53.8, 50, 42.9, 36.4, 34, 36.9}},
				{ID: "series-2", Label: "Terra", Values: []float64{62.1, 56.8, 49.5, 44.1, 43.4, 47.9, 55.2}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.BarChart(&model.Chart, chart.BarChartOptions{
		Label:       prop.Str("Usage by category · Sample data"),
		Description: prop.Str("Use Left and Right on vertical charts, or Up and Down on horizontal charts. Home and End jump to the first and last categories. Esc clears the selection."),
		Unit:        prop.Str("kToken"),
		Height:      250,
		Mode:        chart.BarGrouped,
		Horizontal:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string {
			v = math.Round(v*10) / 10
			if v == 0 {
				v = 0
			}
			return fmt.Sprintf("%g", v)
		},
	})
}

// BarChart04 demonstrates a stacked multi-series bar chart.
//
//mila:example BarChart-04
func BarChart04(model *BarModel) {
	// Retain one chart.BarChartState per chart/window.
	// Adopt snapshots on the UI thread outside View; category order belongs to the host.
	if !model.Initialized {
		snapshot := chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: "category-0", Label: "Mon"},
				{ID: "category-1", Label: "Tue"},
				{ID: "category-2", Label: "Wed"},
				{ID: "category-3", Label: "Thu"},
				{ID: "category-4", Label: "Fri"},
				{ID: "category-5", Label: "Sat"},
				{ID: "category-6", Label: "Sun"},
			},
			Series: []chart.BarChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{35, 41.8, 45, 42.8, 36.4, 29.3, 25.2}},
				{ID: "series-1", Label: "Astra", Values: []float64{52.4, 53.8, 50, 42.9, 36.4, 34, 36.9}},
				{ID: "series-2", Label: "Terra", Values: []float64{62.1, 56.8, 49.5, 44.1, 43.4, 47.9, 55.2}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.BarChart(&model.Chart, chart.BarChartOptions{
		Label:       prop.Str("Usage by category · Sample data"),
		Description: prop.Str("Use Left and Right on vertical charts, or Up and Down on horizontal charts. Home and End jump to the first and last categories. Esc clears the selection."),
		Unit:        prop.Str("kToken"),
		Height:      250,
		Mode:        chart.BarStacked,
		Horizontal:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string {
			v = math.Round(v*10) / 10
			if v == 0 {
				v = 0
			}
			return fmt.Sprintf("%g", v)
		},
	})
}

// BarChart05 demonstrates a 100% normalized stacked bar chart.
//
//mila:example BarChart-05
func BarChart05(model *BarModel) {
	// Retain one chart.BarChartState per chart/window.
	// Adopt snapshots on the UI thread outside View; category order belongs to the host.
	if !model.Initialized {
		snapshot := chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: "category-0", Label: "Mon"},
				{ID: "category-1", Label: "Tue"},
				{ID: "category-2", Label: "Wed"},
				{ID: "category-3", Label: "Thu"},
				{ID: "category-4", Label: "Fri"},
				{ID: "category-5", Label: "Sat"},
				{ID: "category-6", Label: "Sun"},
			},
			Series: []chart.BarChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{35, 41.8, 45, 42.8, 36.4, 29.3, 25.2}},
				{ID: "series-1", Label: "Astra", Values: []float64{52.4, 53.8, 50, 42.9, 36.4, 34, 36.9}},
				{ID: "series-2", Label: "Terra", Values: []float64{62.1, 56.8, 49.5, 44.1, 43.4, 47.9, 55.2}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.BarChart(&model.Chart, chart.BarChartOptions{
		Label:       prop.Str("Usage by category · Sample data"),
		Description: prop.Str("Use Left and Right on vertical charts, or Up and Down on horizontal charts. Home and End jump to the first and last categories. Esc clears the selection."),
		Unit:        prop.Str("kToken"),
		Height:      250,
		Mode:        chart.BarNormalized,
		Horizontal:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string {
			v = math.Round(v*10) / 10
			if v == 0 {
				v = 0
			}
			return fmt.Sprintf("%g", v)
		},
	})
}

// BarChart06 demonstrates a diverging signed bar chart with a distinct negative color.
//
//mila:example BarChart-06
func BarChart06(model *BarModel) {
	// Retain one chart.BarChartState per chart/window.
	// Adopt snapshots on the UI thread outside View; category order belongs to the host.
	if !model.Initialized {
		snapshot := chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: "category-0", Label: "Mon"},
				{ID: "category-1", Label: "Tue"},
				{ID: "category-2", Label: "Wed"},
				{ID: "category-3", Label: "Thu"},
				{ID: "category-4", Label: "Fri"},
				{ID: "category-5", Label: "Sat"},
				{ID: "category-6", Label: "Sun"},
			},
			Series: []chart.BarChartSeries{
				{ID: "series-0", Label: "Change from previous day", Values: []float64{-18, 12, 26, -9, 16, -5, 22}},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.BarChart(&model.Chart, chart.BarChartOptions{
		Label:       prop.Str("Change from previous day · Sample data"),
		Description: prop.Str("Use Left and Right on vertical charts, or Up and Down on horizontal charts. Home and End jump to the first and last categories. Esc clears the selection."),
		Unit:        prop.Str("kToken"),
		Height:      250,
		Mode:        chart.BarGrouped,
		Horizontal:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string {
			v = math.Round(v*10) / 10
			if v == 0 {
				v = 0
			}
			return fmt.Sprintf("%g", v)
		},
		NegativeColor: style.Palette.Danger,
	})
}

// BarChart07 demonstrates a bar chart with per-category target markers.
//
//mila:example BarChart-07
func BarChart07(model *BarModel) {
	// Retain one chart.BarChartState per chart/window.
	// Adopt snapshots on the UI thread outside View; category order belongs to the host.
	if !model.Initialized {
		snapshot := chart.BarChartSnapshot{
			Categories: []chart.BarChartCategory{
				{ID: "category-0", Label: "Mon"},
				{ID: "category-1", Label: "Tue"},
				{ID: "category-2", Label: "Wed"},
				{ID: "category-3", Label: "Thu"},
				{ID: "category-4", Label: "Fri"},
				{ID: "category-5", Label: "Sat"},
				{ID: "category-6", Label: "Sun"},
			},
			Series: []chart.BarChartSeries{
				{ID: "series-0", Label: "Sol", Values: []float64{35, 41.8, 45, 42.8, 36.4, 29.3, 25.2}},
			},
			Targets: []chart.BarChartTarget{
				{CategoryID: "category-0", Label: "Target", Value: 45},
				{CategoryID: "category-1", Label: "Target", Value: 50},
				{CategoryID: "category-2", Label: "Target", Value: 55},
				{CategoryID: "category-3", Label: "Target", Value: 45},
				{CategoryID: "category-4", Label: "Target", Value: 50},
				{CategoryID: "category-5", Label: "Target", Value: 55},
				{CategoryID: "category-6", Label: "Target", Value: 45},
			},
		}
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View
	chart.BarChart(&model.Chart, chart.BarChartOptions{
		Label:       prop.Str("Usage by category · Sample data"),
		Description: prop.Str("Use Left and Right on vertical charts, or Up and Down on horizontal charts. Home and End jump to the first and last categories. Esc clears the selection."),
		Unit:        prop.Str("kToken"),
		Height:      250,
		Mode:        chart.BarGrouped,
		Horizontal:  false,
		Loading:     prop.False,
		Error:       prop.Str(""),
		FormatValue: func(v float64) string {
			v = math.Round(v*10) / 10
			if v == 0 {
				v = 0
			}
			return fmt.Sprintf("%g", v)
		},
	})
}
