package visual_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	mygochart "github.com/egoist/mygo/ui/chart"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/gauge"
	"github.com/mira-lake/mila-ui/ui/heatmap"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func contentScenes() []visualScene {
	return []visualScene{
		markdownRichScene(),
		diffViewerSplitScene(),
		codeBlockSyntaxScene(),
		chartBarLineScene(),
		heatmapActivityScene(),
		gaugeThresholdScene(),
	}
}

func markdownRichScene() visualScene {
	const doc = `# Visual Regression Notes

Render **strong emphasis**, *italic prose*, ` + "`inline.Token`" + `, and <mark>highlighted spans</mark> with <kbd>Cmd+K</kbd>.

> Design tokens keep contrast legible across light, dark, and pure black surfaces.

- [x] Deterministic software raster baseline
- [ ] Review diff highlights before release

` + "```go\nfunc Clamp(v, lo, hi float64) float64 {\n\treturn max(lo, min(hi, v))\n}\n```"

	return visualScene{
		name:   "markdown-rich",
		width:  560,
		height: 384,
		build: func(t *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			var state markdown.State
			t.Cleanup(state.Reset)
			return func() {
				markdown.Reader(&state, doc, markdown.MarkdownReaderOptions{
					Title:      prop.Str("NOTES.md"),
					Height:     352,
					Controls:   true,
					CopySource: true,
					CopyCode:   true,
					BodySize:   14,
					Style:      codeblock.CodeStyleMila,
					ColorMode:  codeblock.CodeColorAuto,
					Streaming:  prop.False,
				})
			}, nil
		},
	}
}

func diffViewerSplitScene() visualScene {
	const oldSource = `package config

type Limits struct {
	Timeout int
	Retries int
	Mode    string
}

func Default() Limits {
	return Limits{Timeout: 15, Retries: 2}
}
`

	const newSource = `package config

type Limits struct {
	Timeout int
	Retries int
	Mode    string
	Strict  bool
}

func Default() Limits {
	return Limits{Timeout: 30, Retries: 3}
}
`

	return visualScene{
		name:   "diffviewer-split",
		width:  620,
		height: 320,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			oldBuf := editor.NewBuffer(oldSource)
			newBuf := editor.NewBuffer(newSource)
			lang := editor.LanguageNamed("go")
			oldBuf.SetLanguage(lang)
			newBuf.SetLanguage(lang)
			state := &editor.DiffState{
				Old:            oldBuf,
				New:            newBuf,
				Layout:         editor.DiffSplit,
				Inline:         editor.DiffInlineWordAlt,
				Indicators:     editor.DiffBars,
				KeepScrollbars: true,
			}
			return func() {
				diffviewer.DiffViewer(state, diffviewer.Options{
					Title:     prop.Str("config.go"),
					OldTitle:  prop.Str("base"),
					NewTitle:  prop.Str("working"),
					Controls:  true,
					CopyNew:   true,
					Height:    288,
					Style:     codeblock.CodeStyleMila,
					ColorMode: codeblock.CodeColorAuto,
				})
			}, nil
		},
	}
}

func codeBlockSyntaxScene() visualScene {
	const snippet = `package render

import "math"

// Blend mixes foreground alpha over background luminance.
func Blend(fg, bg, alpha float64) float64 {
	a := math.Max(0, math.Min(1, alpha))
	return fg*a + bg*(1-a)
}
const defaultEpsilon = 0.0015`

	return visualScene{
		name:   "codeblock-syntax",
		width:  540,
		height: 280,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			var state codeblock.State
			state.SetLineNumbers(true)
			return func() {
				codeblock.CodeBlock(&state, snippet, codeblock.Options{
					Title:    prop.Str("blend.go"),
					Language: prop.Str("go"),
					Copy:     true,
					Controls: true,
					Height:   248,
				})
			}, nil
		},
	}
}

func chartBarLineScene() visualScene {
	return visualScene{
		name:   "chart-bar-line",
		width:  620,
		height: 300,
		build: func(t *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			var barState chart.BarChartState
			if err := barState.Replace(chart.BarChartSnapshot{
				Categories: []chart.BarChartCategory{
					{ID: "mon", Label: "Mon"},
					{ID: "tue", Label: "Tue"},
					{ID: "wed", Label: "Wed"},
					{ID: "thu", Label: "Thu"},
					{ID: "fri", Label: "Fri"},
				},
				Series: []chart.BarChartSeries{
					{ID: "sol", Label: "Sol", Values: []float64{34, 48, 52, 41, 38}},
					{ID: "vega", Label: "Vega", Values: []float64{24, 31, 39, 35, 29}},
				},
			}); err != nil {
				t.Fatalf("barState.Replace: %v", err)
			}

			var lineState chart.LineChartState
			if err := lineState.Replace(chart.LineChartSnapshot{
				Points: []chart.LineChartPoint{
					{ID: "0", Label: "08:00", X: 0},
					{ID: "1", Label: "10:00", X: 1},
					{ID: "2", Label: "12:00", X: 2},
					{ID: "3", Label: "14:00", X: 3},
					{ID: "4", Label: "16:00", X: 4},
					{ID: "5", Label: "18:00", X: 5},
				},
				Series: []chart.LineChartSeries{
					{ID: "p50", Label: "p50", Values: []float64{42, 49, 54, 47, 58, 51}},
					{ID: "p95", Label: "p95", Values: []float64{61, 68, 74, 65, 79, 70}},
				},
			}); err != nil {
				t.Fatalf("lineState.Replace: %v", err)
			}

			formatNum := func(v float64) string {
				v = math.Round(v*10) / 10
				if v == 0 {
					v = 0
				}
				return fmt.Sprintf("%g", v)
			}

			return func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceGroup), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						chart.BarChart(&barState, chart.BarChartOptions{
							Label:       prop.Str("Requests by day"),
							Unit:        prop.Str("k"),
							Height:      250,
							Mode:        chart.BarGrouped,
							FormatValue: formatNum,
						})
					})
					ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						chart.LineChart(&lineState, chart.LineChartOptions{
							Label:       prop.Str("Throughput"),
							Unit:        prop.Str("tok/s"),
							Height:      250,
							Curve:       mygochart.CurveMonotone,
							ShowPoints:  true,
							FormatValue: formatNum,
						})
					})
				})
			}, nil
		},
	}
}

func heatmapActivityScene() visualScene {
	return visualScene{
		name:   "heatmap-activity",
		width:  640,
		height: 248,
		build: func(t *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			start := time.Date(2025, time.January, 1, 0, 0, 0, 0, time.UTC)
			days := make([]heatmap.HeatmapDay, 0, 365)
			for i := range 365 {
				d := start.AddDate(0, 0, i)
				score := (i*7 + int(d.Month())*11 + int(d.Weekday())*5) % 17
				if score > 3 {
					days = append(days, heatmap.HeatmapDay{
						Date:  d.Format("2006-01-02"),
						Value: float64(score - 3),
					})
				}
			}

			var state heatmap.ActivityHeatmapState
			state.SetCellSize(8)
			if err := state.Replace("2025-01-01", "2025-12-31", days); err != nil {
				t.Fatalf("heatmap state.Replace: %v", err)
			}

			return func() {
				heatmap.ActivityHeatmap(&state, heatmap.ActivityHeatmapOptions{
					Label:        prop.Str("Daily commit activity"),
					ShowLegend:   true,
					Unit:         prop.Str("commits · 2025"),
					Thresholds:   func() [3]float64 { return [3]float64{3, 7, 11} },
					WeekStartsOn: time.Monday,
					FormatValue:  func(v float64) string { return fmt.Sprintf("%.0f", v) },
				})
			}, nil
		},
	}
}

func gaugeThresholdScene() visualScene {
	thresholds := func() []gauge.GaugeThreshold {
		return []gauge.GaugeThreshold{
			{From: 0, Tone: gauge.Success, Label: "Healthy"},
			{From: 70, Tone: gauge.Warning, Label: "Elevated"},
			{From: 90, Tone: gauge.Danger, Label: "Critical"},
		}
	}

	return visualScene{
		name:   "gauge-threshold",
		width:  560,
		height: 240,
		build: func(_ *testing.T) (func(), func(*testing.T, *testkit.Harness)) {
			return func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(theme.SpaceGroup), s.Justify(s.SpaceAround), s.Align(s.Center)).Children(func() {
					gauge.Gauge(38, gauge.Options{
						Label:      prop.Str("CPU load"),
						Detail:     prop.Str("4 cores active"),
						Thresholds: thresholds,
					})
					gauge.Gauge(76, gauge.Options{
						Label:      prop.Str("Disk usage"),
						Detail:     prop.Str("152 / 200 GB"),
						Thresholds: thresholds,
					})
					gauge.Gauge(94, gauge.Options{
						Label:      prop.Str("Memory"),
						Detail:     prop.Str("Near ceiling"),
						Thresholds: thresholds,
					})
				})
			}, nil
		},
	}
}
