// Package heatmapexamples contains canonical, compilable Mila UI activity heatmap usage examples.
package heatmapexamples

import (
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Model holds host-owned state for activity heatmap examples.
type Model struct {
	Chart       heatmap.ActivityHeatmapState
	Initialized bool
	// Days receives new snapshots on the UI thread while this view is mounted.
	Days    *ui.Signal[[]heatmap.HeatmapDay]
	Loading prop.Bool
	Error   prop.Text
}

// ActivityHeatmap01 demonstrates an annual daily activity heatmap with a level legend.
//
//mila:example ActivityHeatmap-01
func ActivityHeatmap01(
	model *Model,
	days []heatmap.HeatmapDay,
	formatQuantity func(float64) string,
	openDay func(string),
) {
	// Seed this view with the latest snapshot. Publish updates with model.Days.Set.
	model.Days = ui.NewSignalFunc(days, nil)
	ui.WatchFunc(model.Days.Get, func(days, _ []heatmap.HeatmapDay) {
		if !model.Initialized {
			model.Chart.SetCellSize(9)
		}
		if err := model.Chart.Replace("2025-01-01", "2025-12-31", days); err == nil {
			model.Initialized = true
		}
	}, nil)

	// In the view; missing dates in days mean zero activity.
	heatmap.ActivityHeatmap(&model.Chart, heatmap.ActivityHeatmapOptions{
		Label:       prop.Str("Daily activity heatmap"),
		ShowLegend:  true,
		Unit:        prop.Str("activities · 2025"),
		FormatValue: formatQuantity,
		OnSelect:    func(day heatmap.HeatmapDay) { openDay(day.Date) },
	})
}

// ActivityHeatmap02 demonstrates an annual token volume heatmap with custom value formatting.
//
//mila:example ActivityHeatmap-02
func ActivityHeatmap02(
	model *Model,
	days []heatmap.HeatmapDay,
	formatTokens func(float64) string,
	openDay func(string),
) {
	// Seed this view with the latest snapshot. Publish updates with model.Days.Set.
	model.Days = ui.NewSignalFunc(days, nil)
	ui.WatchFunc(model.Days.Get, func(days, _ []heatmap.HeatmapDay) {
		if !model.Initialized {
			model.Chart.SetCellSize(9)
		}
		if err := model.Chart.Replace("2025-01-01", "2025-12-31", days); err == nil {
			model.Initialized = true
		}
	}, nil)

	// In the view; missing dates in days mean zero activity.
	heatmap.ActivityHeatmap(&model.Chart, heatmap.ActivityHeatmapOptions{
		Label:       prop.Str("Daily activity heatmap"),
		ShowLegend:  true,
		Unit:        prop.Str("tokens · 2025"),
		FormatValue: formatTokens,
		OnSelect:    func(day heatmap.HeatmapDay) { openDay(day.Date) },
	})
}

// ActivityHeatmap03 demonstrates custom intensity thresholds and a Monday week start.
//
//mila:example ActivityHeatmap-03
func ActivityHeatmap03(
	model *Model,
	days []heatmap.HeatmapDay,
	formatQuantity func(float64) string,
	openDay func(string),
) {
	// Seed this view with the latest snapshot. Publish updates with model.Days.Set.
	model.Days = ui.NewSignalFunc(days, nil)
	ui.WatchFunc(model.Days.Get, func(days, _ []heatmap.HeatmapDay) {
		if !model.Initialized {
			model.Chart.SetCellSize(9)
		}
		if err := model.Chart.Replace("2025-01-01", "2025-12-31", days); err == nil {
			model.Initialized = true
		}
	}, nil)

	// In the view; missing dates in days mean zero activity.
	heatmap.ActivityHeatmap(&model.Chart, heatmap.ActivityHeatmapOptions{
		Label:        prop.Str("Daily activity heatmap"),
		ShowLegend:   true,
		Unit:         prop.Str("activities · 2025"),
		FormatValue:  formatQuantity,
		Thresholds:   func() [3]float64 { return [3]float64{3, 6, 10} },
		WeekStartsOn: time.Monday,
		OnSelect:     func(day heatmap.HeatmapDay) { openDay(day.Date) },
	})
}

// ActivityHeatmap04 demonstrates theme-derived chart color ramps on an activity heatmap.
//
//mila:example ActivityHeatmap-04
func ActivityHeatmap04(
	model *Model,
	days []heatmap.HeatmapDay,
	formatQuantity func(float64) string,
	openDay func(string),
) {
	// Seed this view with the latest snapshot. Publish updates with model.Days.Set.
	model.Days = ui.NewSignalFunc(days, nil)
	ui.WatchFunc(model.Days.Get, func(days, _ []heatmap.HeatmapDay) {
		if !model.Initialized {
			model.Chart.SetCellSize(9)
		}
		if err := model.Chart.Replace("2025-01-01", "2025-12-31", days); err == nil {
			model.Initialized = true
		}
	}, nil)

	// In the view; missing dates in days mean zero activity.
	heatmap.ActivityHeatmap(&model.Chart, heatmap.ActivityHeatmapOptions{
		Label:       prop.Str("Daily activity heatmap"),
		ShowLegend:  true,
		Unit:        prop.Str("activities · 2025"),
		FormatValue: formatQuantity,
		Color:       theme.Color(func(t *theme.Tokens) style.Color { return t.Chart.Series[0] }),
		OnSelect:    func(day heatmap.HeatmapDay) { openDay(day.Date) },
	})
}

// ActivityHeatmap05 demonstrates a three-month date range heatmap.
//
//mila:example ActivityHeatmap-05
func ActivityHeatmap05(
	model *Model,
	days []heatmap.HeatmapDay,
	formatQuantity func(float64) string,
	openDay func(string),
) {
	// Seed this view with the latest snapshot. Publish updates with model.Days.Set.
	model.Days = ui.NewSignalFunc(days, nil)
	ui.WatchFunc(model.Days.Get, func(days, _ []heatmap.HeatmapDay) {
		if !model.Initialized {
			model.Chart.SetCellSize(9)
		}
		if err := model.Chart.Replace("2025-09-01", "2025-11-30", days); err == nil {
			model.Initialized = true
		}
	}, nil)

	// In the view; missing dates in days mean zero activity.
	heatmap.ActivityHeatmap(&model.Chart, heatmap.ActivityHeatmapOptions{
		Label:       prop.Str("Daily activity heatmap"),
		ShowLegend:  true,
		Unit:        prop.Str("activities · Sep 1 – Nov 30, 2025"),
		FormatValue: formatQuantity,
		OnSelect:    func(day heatmap.HeatmapDay) { openDay(day.Date) },
	})
}

// ActivityHeatmap06 demonstrates wiring loading and error status properties on an activity heatmap.
//
//mila:example ActivityHeatmap-06
func ActivityHeatmap06(
	model *Model,
	days []heatmap.HeatmapDay,
	formatQuantity func(float64) string,
	openDay func(string),
) {
	// Seed this view with the latest snapshot. Publish updates with model.Days.Set.
	model.Days = ui.NewSignalFunc(days, nil)
	ui.WatchFunc(model.Days.Get, func(days, _ []heatmap.HeatmapDay) {
		if !model.Initialized {
			model.Chart.SetCellSize(9)
		}
		if err := model.Chart.Replace("2025-01-01", "2025-12-31", days); err == nil {
			model.Initialized = true
		}
	}, nil)

	// In the view; missing dates in days mean zero activity.
	heatmap.ActivityHeatmap(&model.Chart, heatmap.ActivityHeatmapOptions{
		Label:       prop.Str("Daily activity heatmap"),
		ShowLegend:  true,
		Unit:        prop.Str("activities · 2025"),
		FormatValue: formatQuantity,
		Loading:     model.Loading,
		Error:       model.Error,
		OnSelect:    func(day heatmap.HeatmapDay) { openDay(day.Date) },
	})
}
