package gallery

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var barSegmentedIDs = []string{"bar-segmented", "bar-segmented-horizontal"}

func barSegmentedIndex(id string) int            { return slices.Index(barSegmentedIDs, id) }
func barSegmentedCopy(locale, key string) string { return galleryText(locale, "barSegmented"+key) }

type barSegmentedRange string

const (
	barSegmentedRange7D  barSegmentedRange = "7d"
	barSegmentedRange14D barSegmentedRange = "14d"
)

type barSegmentedDataKey struct {
	Language string
	Range    barSegmentedRange
	ZeroDay  bool
	Spike    bool
}

type barSegmentedCodeKey struct {
	Data       barSegmentedDataKey
	Horizontal bool
	Reduced    bool
	Disabled   bool
}

type barSegmentedDemo struct {
	Chart       chart.BarChartState
	Range       barSegmentedRange
	Horizontal  bool
	ZeroDay     bool
	Spike       bool
	Reduced     bool
	Disabled    bool
	initialized bool
	dataKey     barSegmentedDataKey
	snapshot    chart.BarChartSnapshot
	code        exampleCodeCache[barSegmentedCodeKey]
}

type barSegmentedFamily struct {
	Forms, Modules, Previews [2]barSegmentedDemo
}

func (d *barSegmentedDemo) init(index int) {
	if d.initialized {
		return
	}
	d.initialized = true
	d.Range = barSegmentedRange7D
	d.Horizontal = index == 1
}

type barSegmentedSeriesSeed struct {
	id        string
	label     string
	labelKey  string
	values14D []float64 // 14 days in thousands of tokens (kToken)
}

var barSegmentedSeeds = []barSegmentedSeriesSeed{
	{
		id:    "antigravity",
		label: "Antigravity",
		values14D: []float64{
			88, 102, 76, 114, 96, 62, 54,
			92, 108, 116, 148, 124, 78, 68,
		},
	},
	{
		id:    "codex",
		label: "Codex",
		values14D: []float64{
			64, 78, 92, 86, 74, 48, 38,
			72, 84, 94, 118, 92, 56, 48,
		},
	},
	{
		id:    "claude-code",
		label: "Claude Code",
		values14D: []float64{
			42, 54, 48, 68, 52, 34, 24,
			46, 58, 64, 76, 62, 38, 28,
		},
	},
	{
		id:    "grok",
		label: "Grok",
		values14D: []float64{
			26, 32, 22, 38, 30, 18, 14,
			28, 34, 30, 42, 36, 22, 16,
		},
	},
	{
		id:       "other",
		labelKey: "Other",
		values14D: []float64{
			8, 12, 6, 14, 10, 6, 4,
			6, 10, 12, 4, 8, 6, 4,
		},
	},
}

func barSegmentedFixture(rng barSegmentedRange, zeroDay, spike bool, language string) chart.BarChartSnapshot {
	days := 7
	offset := 7
	if rng == barSegmentedRange14D {
		days = 14
		offset = 0
	}
	cats := make([]chart.BarChartCategory, days)
	for i := range days {
		var label string
		if days == 7 {
			label = barCopy(language, fmt.Sprintf("Day%d", i))
		} else {
			label = fmt.Sprintf("11/%02d", 17+i)
		}
		cats[i] = chart.BarChartCategory{ID: fmt.Sprintf("day-%02d", offset+i), Label: label}
	}
	series := make([]chart.BarChartSeries, len(barSegmentedSeeds))
	for k, seed := range barSegmentedSeeds {
		lbl := seed.label
		if seed.labelKey != "" {
			lbl = barSegmentedCopy(language, seed.labelKey)
		}
		vals := make([]float64, days)
		for i := range days {
			v := seed.values14D[offset+i] * 1000
			if zeroDay && i == days-1 {
				v = 0
			}
			if spike && i == days/2 {
				if k == 0 {
					v *= 4.5
				} else if k == 1 {
					v *= 2.5
				}
			}
			vals[i] = v
		}
		series[k] = chart.BarChartSeries{ID: seed.id, Label: lbl, Values: vals}
	}
	return chart.BarChartSnapshot{Categories: cats, Series: series}
}

func (d *barSegmentedDemo) prepare(index int, language string) {
	d.init(index)
	key := barSegmentedDataKey{Language: language, Range: d.Range, ZeroDay: d.ZeroDay, Spike: d.Spike}
	if key != d.dataKey || len(d.snapshot.Categories) == 0 {
		snap := barSegmentedFixture(d.Range, d.ZeroDay, d.Spike, language)
		if err := d.Chart.Replace(snap); err != nil {
			panic(err)
		}
		d.snapshot = snap
		d.dataKey = key
	}
}

func formatCompactTokens(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "—"
	}
	abs := math.Abs(v)
	switch {
	case abs >= 1_000_000:
		return trimTokenDecimal(fmt.Sprintf("%.2f", v/1_000_000)) + "M"
	case abs >= 1_000:
		return trimTokenDecimal(fmt.Sprintf("%.1f", v/1_000)) + "K"
	default:
		return fmt.Sprintf("%.0f", v)
	}
}

func trimTokenDecimal(s string) string {
	if !strings.ContainsRune(s, '.') {
		return s
	}
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" {
		return "0"
	}
	return s
}

type barSegmentedRow struct {
	id, label, value string
	color            ui.Color
	active           bool
}

func (d *barSegmentedDemo) computeTotals(c *ui.Context) (total float64, rows []barSegmentedRow) {
	rows = make([]barSegmentedRow, len(d.snapshot.Series))
	for k, s := range d.snapshot.Series {
		visible := d.Chart.SeriesVisible(s.ID)
		var sub float64
		for _, v := range s.Values {
			if !math.IsNaN(v) {
				sub += v
			}
		}
		if visible {
			total += sub
		}
		rows[k] = barSegmentedRow{
			id:     s.ID,
			label:  s.Label,
			value:  formatCompactTokens(sub),
			color:  d.Chart.SeriesColor(c.Theme(), s.ID),
			active: visible,
		}
	}
	return total, rows
}

func barSegmentedPlotHeight(rng barSegmentedRange, horizontal bool) float32 {
	if !horizontal {
		return 224
	}
	if rng == barSegmentedRange14D {
		return 360
	}
	return 248
}

func renderBarSegmented(c *ui.Context, index int, d *barSegmentedDemo, compact bool) {
	locale := c.Locale()
	d.prepare(index, locale)

	if compact {
		c.Key("bar-segmented-preview")
		chart.BarChart(c, &d.Chart, chart.BarChartOptions{
			Height:        96,
			Mode:          chart.BarStacked,
			Horizontal:    d.Horizontal,
			Segmented:     true,
			HideLabel:     true,
			HideValueAxis: true,
			HideLegend:    true,
			HideHelp:      true,
			ReduceMotion:  true,
			FormatValue:   formatCompactTokens,
		})
		return
	}

	total, rows := d.computeTotals(c)
	subtitleKey := "Range7DSubtitle"
	if d.Range == barSegmentedRange14D {
		subtitleKey = "Range14DSubtitle"
	}
	plotHeight := barSegmentedPlotHeight(d.Range, d.Horizontal)
	tok := theme.TokensFor(c.Theme())
	reduced := motion.Reduced(c, d.Reduced)

	c.Key("bar-segmented-root")
	root := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(600).AlignSelf(ui.Center).
		Gap(theme.SpaceGroup).Disabled(d.Disabled)
	root.Children(func() {
		disabled := d.Disabled || root.IsDisabled()
		interactive := !c.WindowHidden() && !disabled && root.InView()

		c.Key("header")
		ui.Row(c).FillWidth().MinWidth(0).Wrap().
			Justify(ui.SpaceBetween).AlignItems(ui.Start).
			GapX(theme.SpaceControl).GapY(theme.SpaceTight).
			Children(func() {
				ui.Column(c).MinWidth(0).Shrink(1).Gap(theme.SpaceMicro).Children(func() {
					theme.TokensOf(c).Typography.Apply(ui.Text(c, barSegmentedCopy(locale, "Heading")), theme.TextSubheading).
						TextColor(tok.Text.Primary).MinWidth(0)
					theme.TokensOf(c).Typography.Apply(ui.Text(c, barSegmentedCopy(locale, subtitleKey)), theme.TextCaption).
						TextColor(tok.Text.Muted).MinWidth(0)
				})
				c.Key("range-wrap")
				ui.Box(c).Width(92).Shrink(0).Children(func() {
					c.Key("range")
					segmented.Segmented(c, &d.Range, []segmented.SegmentOption{
						{ID: string(barSegmentedRange7D), Label: "7D"},
						{ID: string(barSegmentedRange14D), Label: "14D"},
					}, segmented.Options{
						Label:        barSegmentedCopy(locale, "RangeLabel"),
						Size:         button.Small,
						Block:        true,
						Disabled:     disabled,
						ReduceMotion: reduced,
					})
				})
			})

		c.Key("metric")
		ui.Row(c).FillWidth().MinWidth(0).Wrap().
			AlignItems(ui.Baseline).GapX(theme.SpaceTight).GapY(theme.SpaceMicro).
			Children(func() {
				c.Key("metric-value")
				metricEl := motion.NumericText(c, formatCompactTokens(total), total, motion.NumericOptions{
					Tempo:        motion.NumericMetric,
					ReduceMotion: reduced,
				})
				theme.TokensOf(c).Typography.Apply(metricEl, theme.TextTitle).TextColor(tok.Text.Primary)
				theme.TokensOf(c).Typography.Apply(ui.Text(c, "Tokens"), theme.TextLabel).TextColor(tok.Text.Tertiary)
			})

		// Reserve plot slot above the series list, then build the series list
		// first so pointer/focus highlight flows into BarChart on the same frame.
		c.Key("plot-slot")
		plotSlot := ui.Column(c).FillWidth().MinWidth(0)

		var hoveredID, focusedID string
		c.Key("series-list")
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			for _, item := range rows {
				c.Key(item.id)
				bound := item.active
				row := ui.ToggleBase(c, &bound).
					Label(item.label).
					Disabled(disabled).
					FillWidth().MinWidth(0).
					Padding(theme.SpaceMicro, theme.SpaceTight).
					Radius(theme.TokensOf(c).Radius.Control).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.SpaceInline)
				tok.ConfigureFocusRing(row, false)
				if !disabled {
					row.Cursor(ui.CursorPointer)
					if row.Pressed() {
						row.Background(tok.Action.GhostPressed)
					} else if row.Hovered() || row.FocusVisible() {
						row.Background(tok.Action.GhostHover)
					}
					if tok.Mode == theme.AppearanceBlack && (row.Hovered() || row.Pressed()) {
						borderColor := tok.Action.GhostBorderHover
						if row.Pressed() {
							borderColor = tok.Action.GhostBorderPressed
						}
						row.Border(theme.BorderWidthBase, borderColor)
					}
				}
				if reduced {
					row.Transition(ui.ElementTransition{Colors: true, Duration: -1})
				} else {
					row.Transition(ui.ElementTransition{Colors: true, Animation: &ui.Animation{Duration: theme.DurationFast}})
				}
				seriesID := item.id
				row.OnClick(func() {
					d.Chart.SetSeriesVisible(seriesID, bound)
				})
				if interactive && item.active {
					if row.Hovered() && hoveredID == "" {
						hoveredID = item.id
					} else if row.FocusVisible() && focusedID == "" {
						focusedID = item.id
					}
				}
				row.Children(func() {
					ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
						dot := ui.Box(c).Size(8, 8).Shrink(0).Radius(4)
						if item.active {
							dot.Background(item.color)
						} else {
							dot.Border(1.5, tok.Border.Control)
						}
						lbl := theme.TokensOf(c).Typography.Apply(ui.Text(c, item.label), theme.TextLabel).SingleLine().MinWidth(0)
						if item.active {
							lbl.TextColor(tok.Text.Primary)
						} else {
							lbl.TextColor(tok.Text.Muted).Strikethrough()
						}
					})
					val := theme.TokensOf(c).Typography.Apply(ui.Text(c, item.value), theme.TextLabel).FontFeatures("tnum").SingleLine().Shrink(0)
					if item.active {
						val.FontWeight(500).TextColor(tok.Text.Secondary)
					} else {
						val.TextColor(tok.Text.Muted).Strikethrough()
					}
				})
			}
		})

		highlighted := hoveredID
		if highlighted == "" {
			highlighted = focusedID
		}
		plotSlot.Children(func() {
			c.Key("bar")
			chart.BarChart(c, &d.Chart, chart.BarChartOptions{
				Label:              barSegmentedCopy(locale, "PlotLabel"),
				Height:             plotHeight,
				Mode:               chart.BarStacked,
				Horizontal:         d.Horizontal,
				Segmented:          true,
				HideLabel:          true,
				HideValueAxis:      true,
				HideLegend:         true,
				HideHelp:           true,
				ShowShares:         true,
				SortReadoutByValue: true,
				HighlightSeriesID:  highlighted,
				Disabled:           disabled,
				ReduceMotion:       reduced,
				FormatValue:        formatCompactTokens,
			})
		})
	})
}

func (d *barSegmentedDemo) source(index int, language string) string {
	d.prepare(index, language)
	key := barSegmentedCodeKey{Data: d.dataKey, Horizontal: d.Horizontal, Reduced: d.Reduced, Disabled: d.Disabled}
	return d.code.get(key, func() string {
		plotHeight := barSegmentedPlotHeight(d.Range, d.Horizontal)
		var b strings.Builder
		b.WriteString("// Retain chart.BarChartState on your window model and adopt snapshots outside View.\n")
		b.WriteString("trimZero := func(s string) string {\n    if !strings.ContainsRune(s, '.') { return s }\n    s = strings.TrimRight(strings.TrimRight(s, \"0\"), \".\")\n    if s == \"-0\" { return \"0\" }\n    return s\n}\n")
		b.WriteString("formatTokens := func(v float64) string {\n    if math.IsNaN(v) || math.IsInf(v, 0) { return \"—\" }\n    abs := math.Abs(v)\n    switch {\n    case abs >= 1_000_000:\n        return trimZero(fmt.Sprintf(\"%.2f\", v/1_000_000)) + \"M\"\n    case abs >= 1_000:\n        return trimZero(fmt.Sprintf(\"%.1f\", v/1_000)) + \"K\"\n    default:\n        return fmt.Sprintf(\"%.0f\", v)\n    }\n}\n\n")
		b.WriteString("snapshot := chart.BarChartSnapshot{\n    Categories: []chart.BarChartCategory{\n")
		for _, cat := range d.snapshot.Categories {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q},\n", cat.ID, cat.Label)
		}
		b.WriteString("    },\n    Series: []chart.BarChartSeries{\n")
		for _, s := range d.snapshot.Series {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, Values: []float64{", s.ID, s.Label)
			for j, v := range s.Values {
				if j > 0 {
					b.WriteString(", ")
				}
				fmt.Fprintf(&b, "%g", v)
			}
			b.WriteString("}},\n")
		}
		b.WriteString("    },\n}\n")
		b.WriteString("if err := model.Chart.Replace(snapshot); err != nil { return err }\n\n")
		b.WriteString("// View (frameless directly on the host surface; wire external series rows via HighlightSeriesID)\n")
		b.WriteString("tok := theme.TokensOf(c)\nplotSlot := ui.Column(c).FillWidth().MinWidth(0)\nhighlighted := \"\"\nfor _, s := range snapshot.Series {\n    active := model.Chart.SeriesVisible(s.ID)\n    subtotal := 0.0\n    for _, v := range s.Values {\n        if !math.IsNaN(v) && !math.IsInf(v, 0) {\n            subtotal += v\n        }\n    }\n    c.Key(s.ID)\n    row := ui.ToggleBase(c, &active).Label(s.Label).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center)\n    id := s.ID\n    row.OnClick(func() { model.Chart.SetSeriesVisible(id, active) })\n    if active && (row.Hovered() || row.FocusVisible()) && highlighted == \"\" {\n        highlighted = s.ID\n    }\n    row.Children(func() {\n        lbl := ui.Text(c, s.Label).SingleLine()\n        val := ui.Text(c, formatTokens(subtotal)).FontFeatures(\"tnum\").SingleLine()\n        if active {\n            lbl.TextColor(tok.Text.Primary)\n            val.FontWeight(500).TextColor(tok.Text.Secondary)\n        } else {\n            lbl.TextColor(tok.Text.Muted).Strikethrough()\n            val.TextColor(tok.Text.Muted).Strikethrough()\n        }\n    })\n}\n")
		fmt.Fprintf(&b, "plotSlot.Children(func() {\n    c.Key(\"bar-segmented\")\n    chart.BarChart(c, &model.Chart, chart.BarChartOptions{\n        Label: %q, Height: %g,\n        Mode: chart.BarStacked, Horizontal: %t,\n        Segmented: true, HideLabel: true, HideValueAxis: true, HideLegend: true, HideHelp: true,\n        ShowShares: true, SortReadoutByValue: true,\n        HighlightSeriesID: highlighted,\n        Disabled: %t, ReduceMotion: %t,\n        FormatValue: formatTokens,\n    })\n})",
			barSegmentedCopy(language, "PlotLabel"), plotHeight,
			d.Horizontal, d.Disabled, d.Reduced,
		)
		return b.String()
	})
}

func (s *State) barSegmentedSections(index int) documentDetail {
	d := &s.BarSegmented.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.BarSegmented.Modules[index]
	}
	d.init(index)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: barCopy(s.locale, "Usage"),
			Preview: func(c *ui.Context, _ float32) {
				ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Children(func() {
					renderBarSegmented(c, index, d, false)
				})
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(12).Children(func() {
					checkbox.Checkbox(c, &d.Horizontal, checkbox.Options{Label: barSegmentedCopy(c.Locale(), "Horizontal")})
					checkbox.Checkbox(c, &d.ZeroDay, checkbox.Options{Label: barSegmentedCopy(c.Locale(), "ZeroDay")})
					checkbox.Checkbox(c, &d.Spike, checkbox.Options{Label: barSegmentedCopy(c.Locale(), "Spike")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: lineCopy(c.Locale(), "Reduced")})
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: lineCopy(c.Locale(), "Disabled")})
				})
			},
		}},
		Code: d.source(index, s.locale),
	}
}

func barSegmentedCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{
		Index:            815 + index,
		ID:               barSegmentedIDs[index],
		Name:             barSegmentedCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		ShortName:        barSegmentedCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		Purpose:          barSegmentedCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		PurposeKey:       fmt.Sprintf("barSegmentedPurpose%d", index),
		NavigationGroup:  "专业组件",
		NavigationModule: "柱状图",
		Category:         "数据展示",
		Topic:            "bar-chart", Guide: "bar-chart",
		sourceFile:  "bar_segmented.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.barSegmentedSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.barSegmentedSections(index), size.ContentWidth)
		},
	}
}
