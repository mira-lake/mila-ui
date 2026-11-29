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
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var chartCardIDs = []string{"chart-card-daily", "chart-card-horizontal"}

func chartCardIndex(id string) int            { return slices.Index(chartCardIDs, id) }
func chartCardCopy(locale, key string) string { return galleryText(locale, "chartCard"+key) }

type chartCardRange string

const (
	chartCardRange7D  chartCardRange = "7d"
	chartCardRange14D chartCardRange = "14d"
)

type chartCardDataKey struct {
	Language string
	Range    chartCardRange
	ZeroDay  bool
	Spike    bool
}

type chartCardCodeKey struct {
	Data       chartCardDataKey
	Horizontal bool
	Reduced    bool
	Disabled   bool
}

type chartCardDemo struct {
	Chart       chart.BarChartState
	Range       chartCardRange
	Horizontal  bool
	ZeroDay     bool
	Spike       bool
	DetailsOpen bool
	Reduced     bool
	Disabled    bool
	initialized bool
	dataKey     chartCardDataKey
	snapshot    chart.BarChartSnapshot
	code        exampleCodeCache[chartCardCodeKey]
}

type chartCardFamily struct {
	Forms, Modules, Previews [2]chartCardDemo
}

func (d *chartCardDemo) init(index int) {
	if d.initialized {
		return
	}
	d.initialized = true
	d.Range = chartCardRange7D
	d.Horizontal = index == 1
}

type chartCardSeriesSeed struct {
	id        string
	label     string
	labelKey  string
	values14D []float64 // 14 days in thousands of tokens (kToken)
}

var chartCardSeeds = []chartCardSeriesSeed{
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

func chartCardFixture(rng chartCardRange, zeroDay, spike bool, language string) chart.BarChartSnapshot {
	days := 7
	offset := 7
	if rng == chartCardRange14D {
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
	series := make([]chart.BarChartSeries, len(chartCardSeeds))
	for k, seed := range chartCardSeeds {
		lbl := seed.label
		if seed.labelKey != "" {
			lbl = chartCardCopy(language, seed.labelKey)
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

func (d *chartCardDemo) prepare(index int, language string) {
	d.init(index)
	key := chartCardDataKey{Language: language, Range: d.Range, ZeroDay: d.ZeroDay, Spike: d.Spike}
	if key != d.dataKey || len(d.snapshot.Categories) == 0 {
		snap := chartCardFixture(d.Range, d.ZeroDay, d.Spike, language)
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

func (d *chartCardDemo) computeTotals(c *ui.Context) (total float64, activeCount int, peakLabel string, peakVal float64, items []chart.ChartCardSeries) {
	nDays := len(d.snapshot.Categories)
	dayTotals := make([]float64, nDays)
	items = make([]chart.ChartCardSeries, len(d.snapshot.Series))
	for k, s := range d.snapshot.Series {
		visible := d.Chart.SeriesVisible(s.ID)
		var sub float64
		for i, v := range s.Values {
			if !math.IsNaN(v) {
				sub += v
				if visible {
					dayTotals[i] += v
				}
			}
		}
		if visible {
			total += sub
			activeCount++
		}
		items[k] = chart.ChartCardSeries{
			ID:       s.ID,
			Label:    s.Label,
			Value:    formatCompactTokens(sub),
			Color:    d.Chart.SeriesColor(c.Theme(), s.ID),
			Inactive: !visible,
		}
	}
	for i, dt := range dayTotals {
		if dt > peakVal {
			peakVal = dt
			peakLabel = d.snapshot.Categories[i].Label
		}
	}
	return total, activeCount, peakLabel, peakVal, items
}

func chartCardMetrics(rng chartCardRange, horizontal bool) (cardWidth, plotHeight float32) {
	plotHeight = 224
	if horizontal {
		if rng == chartCardRange14D {
			plotHeight = 360
		} else {
			plotHeight = 248
		}
	}
	cardWidth = 468
	if rng == chartCardRange14D && !horizontal {
		cardWidth = 540
	}
	return cardWidth, plotHeight
}

func renderChartCard(c *ui.Context, index int, d *chartCardDemo, compact bool) {
	locale := c.Locale()
	d.prepare(index, locale)
	total, activeCount, peakLabel, peakVal, items := d.computeTotals(c)

	if compact {
		c.Key("chart-card-preview")
		chart.ChartCard(c, chart.ChartCardOptions{
			Title:        chartCardCopy(locale, "CardTitle"),
			Metric:       formatCompactTokens(total),
			MetricValue:  total,
			MetricUnit:   "Tokens",
			ReduceMotion: true,
		}, func(scope chart.ChartCardScope) {
			plotH := float32(92)
			if d.Horizontal {
				plotH = 112
			}
			c.Key("bar")
			chart.BarChart(c, &d.Chart, chart.BarChartOptions{
				Height:            plotH,
				Mode:              chart.BarStacked,
				Horizontal:        d.Horizontal,
				Segmented:         true,
				HideValueAxis:     true,
				HideLegend:        true,
				HideHelp:          true,
				HighlightSeriesID: scope.HighlightedSeriesID,
				ReduceMotion:      true,
				FormatValue:       formatCompactTokens,
			})
		})
		return
	}

	subtitleKey := "Range7DSubtitle"
	if d.Range == chartCardRange14D {
		subtitleKey = "Range14DSubtitle"
	}
	cardWidth, plotHeight := chartCardMetrics(d.Range, d.Horizontal)

	t := theme.TokensFor(c.Theme())
	nDays := max(1, len(d.snapshot.Categories))
	avgPerDay := total / float64(nDays)

	c.Key("chart-card")
	chart.ChartCard(c, chart.ChartCardOptions{
		Title:        chartCardCopy(locale, "CardTitle"),
		Subtitle:     chartCardCopy(locale, subtitleKey),
		Metric:       formatCompactTokens(total),
		MetricValue:  total,
		MetricUnit:   "Tokens",
		Width:        cardWidth,
		Disabled:     d.Disabled,
		ReduceMotion: d.Reduced,
		Controls: func() {
			c.Key("range-wrap")
			ui.Box(c).Width(92).Children(func() {
				c.Key("range")
				seg := segmented.Segmented(c, &d.Range, []segmented.SegmentOption{
					{ID: string(chartCardRange7D), Label: "7D"},
					{ID: string(chartCardRange14D), Label: "14D"},
				}, segmented.Options{
					Label:        chartCardCopy(locale, "RangeLabel"),
					Size:         button.Small,
					Block:        true,
					Disabled:     d.Disabled,
					ReduceMotion: d.Reduced,
				})
				if t.Mode == theme.AppearanceDark {
					seg.Background(t.Surface.Inset)
				}
			})
		},
		Series: items,
		OnSeriesToggle: func(id string, visible bool) {
			d.Chart.SetSeriesVisible(id, visible)
		},
		DetailsLabel:    chartCardCopy(locale, "DetailsLabel"),
		DetailsExpanded: &d.DetailsOpen,
		Details: func() {
			renderChartCardStatRow(c, t, chartCardCopy(locale, "DailyAvg"), formatCompactTokens(avgPerDay))
			peakText := "—"
			if peakLabel != "" && peakVal > 0 {
				peakText = fmt.Sprintf("%s · %s", peakLabel, formatCompactTokens(peakVal))
			}
			renderChartCardStatRow(c, t, chartCardCopy(locale, "PeakDay"), peakText)
			renderChartCardStatRow(c, t, chartCardCopy(locale, "ActiveSources"), fmt.Sprintf("%d / %d", activeCount, len(d.snapshot.Series)))
		},
	}, func(scope chart.ChartCardScope) {
		c.Key("bar")
		chart.BarChart(c, &d.Chart, chart.BarChartOptions{
			Label:              chartCardCopy(locale, "PlotLabel"),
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
			HighlightSeriesID:  scope.HighlightedSeriesID,
			Disabled:           d.Disabled,
			ReduceMotion:       d.Reduced,
			FormatValue:        formatCompactTokens,
		})
	})
}

func renderChartCardStatRow(c *ui.Context, t theme.Tokens, label, value string) {
	ui.Row(c).FillWidth().MinWidth(0).Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
		theme.TypeCaption.Apply(ui.Text(c, label)).TextColor(t.Text.Secondary).SingleLine().MinWidth(0)
		theme.TypeCaption.Apply(ui.Text(c, value)).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum").SingleLine().Shrink(0)
	})
}

func (d *chartCardDemo) source(index int, language string) string {
	d.prepare(index, language)
	key := chartCardCodeKey{Data: d.dataKey, Horizontal: d.Horizontal, Reduced: d.Reduced, Disabled: d.Disabled}
	return d.code.get(key, func() string {
		cardWidth, plotHeight := chartCardMetrics(d.Range, d.Horizontal)
		subtitle := chartCardCopy(language, map[bool]string{false: "Range7DSubtitle", true: "Range14DSubtitle"}[d.Range == chartCardRange14D])
		var b strings.Builder
		b.WriteString("// Retain chart.BarChartState and DetailsOpen on your window model.\n")
		b.WriteString("formatTokens := func(v float64) string {\n    switch {\n    case v >= 1_000_000:\n        return fmt.Sprintf(\"%.2fM\", v/1_000_000)\n    case v >= 1_000:\n        return fmt.Sprintf(\"%.1fK\", v/1_000)\n    default:\n        return fmt.Sprintf(\"%.0f\", v)\n    }\n}\n\n")
		b.WriteString("snapshot := chart.BarChartSnapshot{\n    Categories: []chart.BarChartCategory{\n")
		for _, cat := range d.snapshot.Categories {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q},\n", cat.ID, cat.Label)
		}
		b.WriteString("    },\n    Series: []chart.BarChartSeries{\n")
		for _, s := range d.snapshot.Series {
			fmt.Fprintf(&b, "        {ID: %q, Label: %q, Values: []float64{", s.ID, s.Label)
			for _, v := range s.Values {
				fmt.Fprintf(&b, "%g, ", v)
			}
			b.WriteString("}},\n")
		}
		b.WriteString("    },\n}\n")
		b.WriteString("if err := model.Chart.Replace(snapshot); err != nil { return err }\n\n")
		b.WriteString("// View\nvar total float64\nactiveSources := 0\nseriesRows := make([]chart.ChartCardSeries, len(snapshot.Series))\nfor i, s := range snapshot.Series {\n    visible := model.Chart.SeriesVisible(s.ID)\n    var sub float64\n    for _, v := range s.Values {\n        sub += v\n    }\n    if visible {\n        total += sub\n        activeSources++\n    }\n    seriesRows[i] = chart.ChartCardSeries{\n        ID: s.ID, Label: s.Label, Value: formatTokens(sub),\n        Color: model.Chart.SeriesColor(c.Theme(), s.ID), Inactive: !visible,\n    }\n}\n\n")
		b.WriteString("c.Key(\"token-spend-card\")\n")
		fmt.Fprintf(&b, "chart.ChartCard(c, chart.ChartCardOptions{\n    Title: %q, Subtitle: %q,\n    Metric: formatTokens(total), MetricValue: total, MetricUnit: \"Tokens\",\n    Width: %g, Disabled: %t, ReduceMotion: %t,\n    Series: seriesRows,\n    OnSeriesToggle: func(id string, visible bool) { model.Chart.SetSeriesVisible(id, visible) },\n    DetailsLabel: %q, DetailsExpanded: &model.DetailsOpen,\n    Details: func() {\n        avg := total / float64(max(1, len(snapshot.Categories)))\n        ui.Text(c, fmt.Sprintf(\"%s: %%s\", formatTokens(avg)))\n        ui.Text(c, fmt.Sprintf(\"%s: %%d / %%d\", activeSources, len(snapshot.Series)))\n    },\n}, func(scope chart.ChartCardScope) {\n    c.Key(\"bar\")\n    chart.BarChart(c, &model.Chart, chart.BarChartOptions{\n        Label: %q, Height: %g,\n        Mode: chart.BarStacked, Horizontal: %t,\n        Segmented: true, HideLabel: true, HideValueAxis: true, HideLegend: true, HideHelp: true,\n        ShowShares: true, SortReadoutByValue: true,\n        HighlightSeriesID: scope.HighlightedSeriesID,\n        Disabled: %t, ReduceMotion: %t,\n        FormatValue: formatTokens,\n    })\n})",
			chartCardCopy(language, "CardTitle"), subtitle,
			cardWidth, d.Disabled, d.Reduced,
			chartCardCopy(language, "DetailsLabel"),
			chartCardCopy(language, "DailyAvg"),
			chartCardCopy(language, "ActiveSources"),
			chartCardCopy(language, "PlotLabel"), plotHeight,
			d.Horizontal, d.Disabled, d.Reduced,
		)
		return b.String()
	})
}

func (s *State) chartCardSections(index int) []documentSection {
	d := &s.ChartCards.Forms[index]
	if s.Browser.ModuleStageOnly {
		d = &s.ChartCards.Modules[index]
	}
	d.init(index)
	return []documentSection{
		{ID: "usage", Title: chartCardCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{
				ID:    chartCardIDs[index],
				Label: chartCardCopy(c.Locale(), "Usage"),
				Code:  d.source(index, c.Locale()),
				Preview: func() {
					ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Children(func() {
						renderChartCard(c, index, d, false)
					})
				},
				Settings: func() {
					ui.Row(c).Wrap().Gap(12).Children(func() {
						checkbox.Checkbox(c, &d.Horizontal, checkbox.Options{Label: chartCardCopy(c.Locale(), "Horizontal")})
						checkbox.Checkbox(c, &d.ZeroDay, checkbox.Options{Label: chartCardCopy(c.Locale(), "ZeroDay")})
						checkbox.Checkbox(c, &d.Spike, checkbox.Options{Label: chartCardCopy(c.Locale(), "Spike")})
						checkbox.Checkbox(c, &d.DetailsOpen, checkbox.Options{Label: chartCardCopy(c.Locale(), "DetailsOpen")})
						checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: lineCopy(c.Locale(), "Reduced")})
						checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: lineCopy(c.Locale(), "Disabled")})
					})
				},
			})
		}},
		{ID: "contract", Title: lineCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, chartCardCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func chartCardCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{
		Index:            806 + index,
		ID:               chartCardIDs[index],
		Name:             chartCardCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		ShortName:        chartCardCopy("zh-Hans", fmt.Sprintf("Title%d", index)),
		Purpose:          chartCardCopy("zh-Hans", fmt.Sprintf("Purpose%d", index)),
		PurposeKey:       fmt.Sprintf("chartCardPurpose%d", index),
		NavigationGroup:  "专业组件",
		NavigationModule: "图表卡片",
		Category:         "数据展示",
		Topic:            "chart-card",
		sourceFile:       "chart_card.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		sections:         func(s *State) []documentSection { return s.chartCardSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.chartCardSections(index) {
				section.Body(c, size.ContentWidth)
			}
		},
	}
}
