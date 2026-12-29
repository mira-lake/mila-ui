package chartexamples

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SegmentedBarModel exposes the single publish and visibility callbacks bound by BarChart08.
type SegmentedBarModel struct {
	Publish          func(chart.BarChartSnapshot) error
	SetSeriesVisible func(id string, visible bool) bool
}

// BarChart08 demonstrates vertical segmented stacked bars paired with synced external series toggles.
//
//mila:example BarChart-08
func BarChart08(model *SegmentedBarModel) {
	// Update snapshots and visibility only through model.Publish and model.SetSeriesVisible
	// so the chart and external toggles share one state.
	formatTokens := func(v float64) string {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "—"
		}
		trim := func(s string) string {
			if !strings.ContainsRune(s, '.') {
				return s
			}
			if s = strings.TrimRight(strings.TrimRight(s, "0"), "."); s == "-0" {
				return "0"
			}
			return s
		}
		switch abs := math.Abs(v); {
		case abs >= 1_000_000:
			return trim(fmt.Sprintf("%.2f", v/1_000_000)) + "M"
		case abs >= 1_000:
			return trim(fmt.Sprintf("%.1f", v/1_000)) + "K"
		default:
			return fmt.Sprintf("%.0f", v)
		}
	}
	type seriesRow struct {
		id, label string
		subtotal  float64
	}
	var bar chart.BarChartState
	byID, visible := map[string]seriesRow{}, map[string]*ui.Signal[bool]{}
	summarize := func(snap chart.BarChartSnapshot) []seriesRow {
		next, alive := make([]seriesRow, len(snap.Series)), make(map[string]bool, len(snap.Series))
		for i, s := range snap.Series {
			alive[s.ID] = true
			sum := 0.0
			for _, v := range s.Values {
				if !math.IsNaN(v) && !math.IsInf(v, 0) {
					sum += v
				}
			}
			next[i] = seriesRow{id: s.ID, label: s.Label, subtotal: sum}
			byID[s.ID] = next[i]
		}
		for id := range byID {
			if !alive[id] {
				delete(byID, id)
				delete(visible, id)
			}
		}
		return next
	}
	snapshot := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "day-07", Label: "Mon"}, {ID: "day-08", Label: "Tue"}, {ID: "day-09", Label: "Wed"},
			{ID: "day-10", Label: "Thu"}, {ID: "day-11", Label: "Fri"}, {ID: "day-12", Label: "Sat"},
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
	_ = bar.Replace(snapshot)
	initRows := summarize(snapshot)
	for _, r := range initRows {
		visible[r.id] = ui.NewSignal(bar.SeriesVisible(r.id))
	}
	rows := ui.NewSignalFunc(initRows, nil)
	model.Publish = func(snap chart.BarChartSnapshot) error {
		if err := bar.Replace(snap); err != nil {
			return err
		}
		next := summarize(snap)
		for _, r := range next {
			if sig, ok := visible[r.id]; ok {
				sig.Set(bar.SeriesVisible(r.id))
			} else {
				visible[r.id] = ui.NewSignal(bar.SeriesVisible(r.id))
			}
		}
		rows.Set(next)
		return nil
	}
	model.SetSeriesVisible = func(id string, on bool) bool {
		ok := bar.SetSeriesVisible(id, on)
		if sig := visible[id]; sig != nil {
			sig.Set(bar.SeriesVisible(id))
		}
		return ok
	}

	plotSlot := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	hovered, focused := ui.NewSignal(""), ui.NewSignal("")
	ids := ui.NewMemoFunc(func() []string {
		cur := rows.Get()
		out := make([]string, len(cur))
		for i, r := range cur {
			out[i] = r.id
		}
		return out
	}, slices.Equal)
	ui.For(ids.Get, func(id string) string { return id }, func(id string) {
		active := visible[id]
		label := func() string { rows.Get(); return byID[id].label }
		row := button.ToggleButton(active, label, button.Options{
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
				ui.Text(label).Style(style.SingleLine(true), ink(func(t *theme.Tokens) style.Color { return t.Text.Primary }))
				ui.Text(func() string {
					rows.Get()
					subtotal := byID[id].subtotal
					return formatTokens(subtotal)
				}).Style(style.FontFeatures("tnum"), style.SingleLine(true), style.FontWeight(500),
					ink(func(t *theme.Tokens) style.Color { return t.Text.Secondary }))
			},
		}).Key("series-"+id).Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center))
		row.OnChange(func() { model.SetSeriesVisible(id, active.Peek()) })
		row.OnHover(func(in bool) {
			if in {
				hovered.Set(id)
			} else if hovered.Peek() == id {
				hovered.Set("")
			}
		})
		ui.Watch(func() bool { return active.Get() && row.FocusVisible() }, func(on, _ bool) {
			if on {
				focused.Set(id)
			} else if focused.Peek() == id {
				focused.Set("")
			}
		})
		ui.OnCleanup(func() {
			if hovered.Peek() == id {
				hovered.Set("")
			}
			if focused.Peek() == id {
				focused.Set("")
			}
		})
	})
	highlighted := func() string {
		rows.Get()
		for _, sig := range []*ui.Signal[string]{hovered, focused} {
			if id := sig.Get(); id != "" {
				if v := visible[id]; v != nil && v.Get() {
					return id
				}
			}
		}
		return ""
	}
	plotSlot.Children(func() {
		chart.BarChart(&bar, chart.BarChartOptions{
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

// BarChart09 demonstrates horizontal segmented stacked bars over a static snapshot.
//
//mila:example BarChart-09
func BarChart09(model *BarModel) {
	// Static snapshot example; see BarChart-08 for reactive snapshot updates with ui.For.
	formatTokens := func(v float64) string {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "—"
		}
		trim := func(s string) string {
			if !strings.ContainsRune(s, '.') {
				return s
			}
			if s = strings.TrimRight(strings.TrimRight(s, "0"), "."); s == "-0" {
				return "0"
			}
			return s
		}
		switch abs := math.Abs(v); {
		case abs >= 1_000_000:
			return trim(fmt.Sprintf("%.2f", v/1_000_000)) + "M"
		case abs >= 1_000:
			return trim(fmt.Sprintf("%.1f", v/1_000)) + "K"
		default:
			return fmt.Sprintf("%.0f", v)
		}
	}
	snapshot := chart.BarChartSnapshot{
		Categories: []chart.BarChartCategory{
			{ID: "day-07", Label: "Mon"}, {ID: "day-08", Label: "Tue"}, {ID: "day-09", Label: "Wed"},
			{ID: "day-10", Label: "Thu"}, {ID: "day-11", Label: "Fri"}, {ID: "day-12", Label: "Sat"},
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

	plotSlot := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	hovered := ui.NewSignal("")
	visible := make(map[string]*ui.Signal[bool], len(snapshot.Series))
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
