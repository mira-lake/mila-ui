package chartexamples

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarChart08 demonstrates vertical segmented stacked bars paired with external series toggles.
//
//mila:example BarChart-08
func BarChart08(model *BarModel) {
	// Retain model.Chart on your window model and adopt snapshots outside View.
	trimZero := func(s string) string {
		if !strings.ContainsRune(s, '.') {
			return s
		}
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		if s == "-0" {
			return "0"
		}
		return s
	}
	formatTokens := func(v float64) string {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "—"
		}
		abs := math.Abs(v)
		switch {
		case abs >= 1_000_000:
			return trimZero(fmt.Sprintf("%.2f", v/1_000_000)) + "M"
		case abs >= 1_000:
			return trimZero(fmt.Sprintf("%.1f", v/1_000)) + "K"
		default:
			return fmt.Sprintf("%.0f", v)
		}
	}

	snapshot := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "day-07", Label: "Mon"},
			{ID: "day-08", Label: "Tue"},
			{ID: "day-09", Label: "Wed"},
			{ID: "day-10", Label: "Thu"},
			{ID: "day-11", Label: "Fri"},
			{ID: "day-12", Label: "Sat"},
			{ID: "day-13", Label: "Sun"},
		},
		Series: []chart.BarChartSeries{
			{ID: "antigravity", Label: "Antigravity", Values: []float64{92000, 108000, 116000, 148000, 124000, 78000, 68000}},
			{ID: "codex", Label: "Codex", Values: []float64{72000, 84000, 94000, 118000, 92000, 56000, 48000}},
			{ID: "claude-code", Label: "Claude Code", Values: []float64{46000, 58000, 64000, 76000, 62000, 38000, 28000}},
			{ID: "grok", Label: "Grok", Values: []float64{28000, 34000, 30000, 42000, 36000, 22000, 16000}},
			{ID: "other", Label: "Other", Values: []float64{6000, 10000, 12000, 4000, 8000, 6000, 4000}},
		},
	}
	if !model.Initialized {
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View (external series controls)
	plotSlot := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	hovered := ui.NewSignal("")
	visible := make(map[string]*ui.Signal[bool])
	var focus []func() string
	for _, series := range snapshot.Series {
		id := series.ID
		active := ui.NewSignal(model.Chart.SeriesVisible(id))
		visible[id] = active
		subtotal := 0.0
		for _, v := range series.Values {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				subtotal += v
			}
		}
		row := button.ToggleButton(active, series.Label, button.Options{
			Style: button.Style{Variant: button.Quiet},
			Content: func() {
				ink := func(on func(*theme.Tokens) style.Color) style.Attr {
					return theme.Style(func(tok *theme.Tokens) style.Attr {
						if active.Get() {
							return style.TextColor(on(tok))
						}
						return style.Of(style.TextColor(tok.Text.Muted), style.Strikethrough(true))
					})
				}
				ui.Text(series.Label).Style(style.SingleLine(true), ink(func(t *theme.Tokens) style.Color { return t.Text.Primary }))
				ui.Text(formatTokens(subtotal)).Style(style.FontFeatures("tnum"), style.SingleLine(true), style.FontWeight(500),
					ink(func(t *theme.Tokens) style.Color { return t.Text.Secondary }))
			},
		}).Key("series-"+id).Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center))
		row.OnChange(func() { model.Chart.SetSeriesVisible(id, active.Peek()) })
		row.OnHover(func(in bool) {
			if in {
				hovered.Set(id)
			} else if hovered.Peek() == id {
				hovered.Set("")
			}
		})
		focus = append(focus, func() string {
			if active.Get() && row.FocusVisible() {
				return id
			}
			return ""
		})
	}
	highlighted := func() string {
		if id := hovered.Get(); id != "" && visible[id].Get() {
			return id
		}
		for _, read := range focus {
			if id := read(); id != "" {
				return id
			}
		}
		return ""
	}
	plotSlot.Children(func() {
		chart.BarChart(&model.Chart, chart.BarChartOptions{
			Label:              prop.Str("Daily token spend segmented stacked bars"),
			Height:             224,
			Mode:               chart.BarStacked,
			Horizontal:         false,
			Segmented:          true,
			HideLabel:          true,
			HideValueAxis:      true,
			HideLegend:         true,
			HideHelp:           true,
			ShowShares:         true,
			SortReadoutByValue: true,
			HighlightSeriesID:  highlighted,
			FormatValue:        formatTokens,
		})
	})
}

// BarChart09 demonstrates horizontal segmented stacked bars paired with external series toggles.
//
//mila:example BarChart-09
func BarChart09(model *BarModel) {
	// Retain model.Chart on your window model and adopt snapshots outside View.
	trimZero := func(s string) string {
		if !strings.ContainsRune(s, '.') {
			return s
		}
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
		if s == "-0" {
			return "0"
		}
		return s
	}
	formatTokens := func(v float64) string {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "—"
		}
		abs := math.Abs(v)
		switch {
		case abs >= 1_000_000:
			return trimZero(fmt.Sprintf("%.2f", v/1_000_000)) + "M"
		case abs >= 1_000:
			return trimZero(fmt.Sprintf("%.1f", v/1_000)) + "K"
		default:
			return fmt.Sprintf("%.0f", v)
		}
	}

	snapshot := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "day-07", Label: "Mon"},
			{ID: "day-08", Label: "Tue"},
			{ID: "day-09", Label: "Wed"},
			{ID: "day-10", Label: "Thu"},
			{ID: "day-11", Label: "Fri"},
			{ID: "day-12", Label: "Sat"},
			{ID: "day-13", Label: "Sun"},
		},
		Series: []chart.BarChartSeries{
			{ID: "antigravity", Label: "Antigravity", Values: []float64{92000, 108000, 116000, 148000, 124000, 78000, 68000}},
			{ID: "codex", Label: "Codex", Values: []float64{72000, 84000, 94000, 118000, 92000, 56000, 48000}},
			{ID: "claude-code", Label: "Claude Code", Values: []float64{46000, 58000, 64000, 76000, 62000, 38000, 28000}},
			{ID: "grok", Label: "Grok", Values: []float64{28000, 34000, 30000, 42000, 36000, 22000, 16000}},
			{ID: "other", Label: "Other", Values: []float64{6000, 10000, 12000, 4000, 8000, 6000, 4000}},
		},
	}
	if !model.Initialized {
		if err := model.Chart.Replace(snapshot); err == nil {
			model.Initialized = true
		}
	}

	// View (external series controls)
	plotSlot := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	hovered := ui.NewSignal("")
	visible := make(map[string]*ui.Signal[bool])
	var focus []func() string
	for _, series := range snapshot.Series {
		id := series.ID
		active := ui.NewSignal(model.Chart.SeriesVisible(id))
		visible[id] = active
		subtotal := 0.0
		for _, v := range series.Values {
			if !math.IsNaN(v) && !math.IsInf(v, 0) {
				subtotal += v
			}
		}
		row := button.ToggleButton(active, series.Label, button.Options{
			Style: button.Style{Variant: button.Quiet},
			Content: func() {
				ink := func(on func(*theme.Tokens) style.Color) style.Attr {
					return theme.Style(func(tok *theme.Tokens) style.Attr {
						if active.Get() {
							return style.TextColor(on(tok))
						}
						return style.Of(style.TextColor(tok.Text.Muted), style.Strikethrough(true))
					})
				}
				ui.Text(series.Label).Style(style.SingleLine(true), ink(func(t *theme.Tokens) style.Color { return t.Text.Primary }))
				ui.Text(formatTokens(subtotal)).Style(style.FontFeatures("tnum"), style.SingleLine(true), style.FontWeight(500),
					ink(func(t *theme.Tokens) style.Color { return t.Text.Secondary }))
			},
		}).Key("series-"+id).Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center))
		row.OnChange(func() { model.Chart.SetSeriesVisible(id, active.Peek()) })
		row.OnHover(func(in bool) {
			if in {
				hovered.Set(id)
			} else if hovered.Peek() == id {
				hovered.Set("")
			}
		})
		focus = append(focus, func() string {
			if active.Get() && row.FocusVisible() {
				return id
			}
			return ""
		})
	}
	highlighted := func() string {
		if id := hovered.Get(); id != "" && visible[id].Get() {
			return id
		}
		for _, read := range focus {
			if id := read(); id != "" {
				return id
			}
		}
		return ""
	}
	plotSlot.Children(func() {
		chart.BarChart(&model.Chart, chart.BarChartOptions{
			Label:              prop.Str("Daily token spend segmented stacked bars"),
			Height:             248,
			Mode:               chart.BarStacked,
			Horizontal:         true,
			Segmented:          true,
			HideLabel:          true,
			HideValueAxis:      true,
			HideLegend:         true,
			HideHelp:           true,
			ShowShares:         true,
			SortReadoutByValue: true,
			HighlightSeriesID:  highlighted,
			FormatValue:        formatTokens,
		})
	})
}
