package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/chart"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var barSegmentedIDs = []string{"bar-segmented", "bar-segmented-horizontal"}

func barSegmentedIndex(id string) int            { return stringIndex(barSegmentedIDs, id) }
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

type barSegmentedDemo struct {
	Chart                                         chart.BarChartState
	Range                                         *ui.Signal[string]
	Horizontal, ZeroDay, Spike, Reduced, Disabled *ui.Signal[bool]
}

type barSegmentedFamily struct {
	Forms, Modules, Previews [2]barSegmentedDemo
}

func (d *barSegmentedDemo) init(index int) {
	if d.Range == nil {
		d.Range = ui.NewSignal(string(barSegmentedRange7D))
		d.Horizontal = ui.NewSignal(index == 1)
		d.ZeroDay, d.Spike = ui.NewSignal(false), ui.NewSignal(false)
		d.Reduced, d.Disabled = ui.NewSignal(false), ui.NewSignal(false)
	}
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

func (d *barSegmentedDemo) dataKey(language string) barSegmentedDataKey {
	return barSegmentedDataKey{language, barSegmentedRange(d.Range.Get()), d.ZeroDay.Get(), d.Spike.Get()}
}

func (k barSegmentedDataKey) snapshot() chart.BarChartSnapshot {
	return barSegmentedFixture(k.Range, k.ZeroDay, k.Spike, k.Language)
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
	id       string
	label    func() string
	active   *ui.Signal[bool]
	subtotal *ui.Memo[float64]
	toggle   ui.Element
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

func renderBarSegmented(index int, d *barSegmentedDemo, compact bool) {
	d.init(index)
	c := ui.Current()
	var curData chart.BarChartSnapshot
	dataVer := memoVersion(func() bool {
		curData = d.dataKey(c.Locale()).snapshot()
		return true
	})
	getData := func() chart.BarChartSnapshot { dataVer.Get(); return curData }
	peekData := func() chart.BarChartSnapshot { dataVer.Peek(); return curData }
	readers.WatchUint64(dataVer.Get, func(_, _ uint64) {
		if err := d.Chart.Replace(curData); err != nil {
			panic(err)
		}
	})

	plot := chart.BarChartOptions{
		Height: 96, Mode: chart.BarStacked, Segmented: true,
		HideLabel: true, HideValueAxis: true, HideLegend: true, HideHelp: true,
		FormatValue: formatCompactTokens,
	}
	if compact {
		galleryReduced(true, func() {
			ui.DynamicOn(d.Horizontal.Get, func(horizontal bool) {
				opts := plot
				opts.Horizontal = horizontal
				chart.BarChart(&d.Chart, opts)
			})
		}, style.Width(style.Fill), style.MinWidth(0))
		return
	}

	rows := make([]barSegmentedRow, len(peekData().Series))
	for i, series := range peekData().Series {
		rows[i] = barSegmentedRow{
			id: series.ID, label: func() string { return getData().Series[i].Label }, active: ui.NewSignal(d.Chart.SeriesVisible(series.ID)),
			subtotal: ui.NewMemo(func() float64 {
				var sum float64
				for _, v := range getData().Series[i].Values {
					if !math.IsNaN(v) {
						sum += v
					}
				}
				return sum
			}),
		}
	}
	total := ui.NewMemo(func() float64 {
		var sum float64
		for _, row := range rows {
			if row.active.Get() {
				sum += row.subtotal.Get()
			}
		}
		return sum
	})
	activeCount := ui.NewMemo(func() int {
		var n int
		for _, row := range rows {
			if row.active.Get() {
				n++
			}
		}
		return n
	})
	filtered := func() bool { return activeCount.Get() < len(rows) }
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(600), style.AlignSelf(style.Center), style.Gap(theme.SpaceGroup)).Disabled(d.Disabled)
	gate := overlay.TrackAvailability(root, nil, nil)
	hovered := ui.NewSignal("")
	root.Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Justify(style.SpaceBetween), style.Align(style.Start), style.GapX(theme.SpaceControl), style.GapY(theme.SpaceTight)).Children(func() {
			ui.Column().Style(style.MinWidth(0), style.Shrink(1), style.Gap(theme.SpaceMicro)).Children(func() {
				ui.Text(liveText(barSegmentedCopy, "Heading")).Style(theme.TextRoleStyle(theme.TextSubheading), paintutil.PrimaryText(theme.TokensOf()), style.MinWidth(0))
				ui.Text(func() string {
					if barSegmentedRange(d.Range.Get()) == barSegmentedRange14D {
						return barSegmentedCopy(c.Locale(), "Range14DSubtitle")
					}
					return barSegmentedCopy(c.Locale(), "Range7DSubtitle")
				}).Style(theme.TextRoleStyle(theme.TextCaption), style.TextColor(style.Palette.TextMuted), style.MinWidth(0))
			})
			ui.Box().Style(style.Width(92), style.NoShrink(true)).Children(func() {
				galleryWithReduced(d.Reduced, func() {
					segmented.Segmented(d.Range, []segmented.SegmentOption{
						{ID: string(barSegmentedRange7D), Label: "7D"},
						{ID: string(barSegmentedRange14D), Label: "14D"},
					}, segmented.Options{Label: liveText(barSegmentedCopy, "RangeLabel"), Size: button.Small, Block: true}).Disabled(d.Disabled)
				}, style.Width(style.Fill))
			})
		})
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.GapX(theme.SpaceTight), style.GapY(theme.SpaceMicro)).Children(func() {
			ui.Row().Style(style.MinWidth(0), style.Align(style.Baseline), style.Gap(theme.SpaceTight)).Children(func() {
				// Keep one current reading while the previous digits roll out.
				galleryWithReduced(d.Reduced, func() {
					reading := ui.Text(func() string { return formatCompactTokens(total.Get()) }).Style(theme.TextRoleStyle(theme.TextTitle), style.TextColor(style.Palette.Text))
					motion.ApplyNumeric(reading, total.Get, motion.NumericOptions{Tempo: motion.NumericMetric})
				})
				ui.Text("Tokens").Style(theme.TextRoleStyle(theme.TextLabel), paintutil.TertiaryText(theme.TokensOf()))
			})
			ui.Show(filtered, func() {
				ui.Row().Style(style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Gap(theme.SpaceMicro)).Children(func() {
					tag.Tag(func() string { return barCopy(c.Locale(), "SegmentedTotal") }, tag.Options{Size: tag.Micro, Variant: tag.Subtle})
					tag.Tag(func() string {
						return galleryText(c.Locale(), "barSegmentedSelectedScope", map[string]any{"count": activeCount.Get(), "total": len(rows)})
					}, tag.Options{Size: tag.Micro, Variant: tag.Subtle})
				})
			})
		})
		slot := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
			for i := range rows {
				d.seriesToggle(&rows[i], hovered)
			}
		})
		plot.Label = liveText(barSegmentedCopy, "PlotLabel")
		plot.ShowShares, plot.SortReadoutByValue = true, true
		plot.HighlightSeriesID = func() string {
			if d.Disabled.Get() || !stageVisible(gate.Get()) {
				return ""
			}
			id, focus := hovered.Get(), ""
			for _, row := range rows {
				if !row.active.Get() {
					continue
				}
				if row.id == id {
					return id
				}
				if row.toggle.FocusVisible() {
					focus = row.id
				}
			}
			return focus
		}
		plotKey := func() uint64 {
			horiz := d.Horizontal.Get()
			h := barSegmentedPlotHeight(barSegmentedRange(d.Range.Get()), horiz)
			k := uint64(math.Float32bits(h)) << 1
			if horiz {
				k |= 1
			}
			return k
		}
		slot.Children(func() {
			galleryWithReduced(d.Reduced, func() {
				ui.DynamicOn(plotKey, func(k uint64) {
					opts := plot
					opts.Height = math.Float32frombits(uint32(k >> 1))
					opts.Horizontal = k&1 != 0
					chart.BarChart(&d.Chart, opts).Disabled(d.Disabled.Get)
				})
			}, style.Width(style.Fill), style.MinWidth(0))
		})
	})
}

func (d *barSegmentedDemo) seriesToggle(row *barSegmentedRow, hovered *ui.Signal[string]) {
	text := func(value bool) style.Attr {
		return theme.Style(func(t *theme.Tokens) style.Attr {
			if !row.active.Get() {
				return style.Of(style.Strikethrough(true), style.TextColor(t.Text.Muted))
			}
			if value {
				return style.Of(style.FontWeight(500), style.TextColor(t.Text.Secondary))
			}
			return style.TextColor(t.Text.Primary)
		})
	}
	row.toggle = button.ToggleButton(row.active, row.label, button.Options{
		Style: button.Style{Size: button.Small, Variant: button.Quiet},
		Content: func() {
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceInline)).Children(func() {
				ui.Box().Style(style.Width(8), style.Height(8), style.NoShrink(true), style.Radius(theme.RadiusPill), theme.Style(func(t *theme.Tokens) style.Attr {
					if !row.active.Get() {
						return style.Of(style.BorderWidth(1.5), style.BorderColor(t.Border.Control))
					}
					return style.Background(d.Chart.SeriesColor(t, row.id))
				})).AccessHidden(true)
				ui.Text(row.label).Style(theme.TextRoleStyle(theme.TextLabel), style.SingleLine(true), style.MinWidth(0), text(false))
			})
			ui.Text(func() string { return formatCompactTokens(row.subtotal.Get()) }).Style(theme.TextRoleStyle(theme.TextLabel), style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true), text(true))
		},
	}).Disabled(d.Disabled.Get).Style(style.Width(style.Fill), style.Height(style.Auto), style.MinWidth(0), style.Padding(theme.SpaceMicro, theme.SpaceTight), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(theme.SpaceInline), theme.Style(func(t *theme.Tokens) style.Attr {
		border, pressBorder := style.Transparent, style.Transparent
		if t.Mode == theme.AppearanceBlack {
			border, pressBorder = t.Action.GhostBorderHover, t.Action.GhostBorderPressed
		}
		return style.Of(style.Radius(t.Radius.Control), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(style.Transparent), style.Background(style.Transparent),
			style.Hover(style.Background(t.Action.GhostHover), style.BorderColor(border)),
			style.FocusVisible(style.Background(t.Action.GhostHover)),
			style.Pressed(style.Background(t.Action.GhostPressed), style.BorderColor(pressBorder), style.Scale(1)))
	})).OnChange(func() {
		d.Chart.SetSeriesVisible(row.id, row.active.Peek())
	}).OnHover(func(in bool) {
		if in {
			hovered.Set(row.id)
		} else if hovered.Peek() == row.id {
			hovered.Set("")
		}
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
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start)).Children(func() {
					renderBarSegmented(index, d, false)
				})
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(12)).Children(func() {
					checkbox.Checkbox(d.Horizontal, checkbox.Options{Label: func() string { return barSegmentedCopy(c.Locale(), "Horizontal") }})
					checkbox.Checkbox(d.ZeroDay, checkbox.Options{Label: func() string { return barSegmentedCopy(c.Locale(), "ZeroDay") }})
					checkbox.Checkbox(d.Spike, checkbox.Options{Label: func() string { return barSegmentedCopy(c.Locale(), "Spike") }})
					checkbox.Checkbox(d.Reduced, checkbox.Options{Label: func() string { return lineCopy(c.Locale(), "Reduced") }})
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: func() string { return lineCopy(c.Locale(), "Disabled") }})
				})
			},
		}},
		Code: compiledExample(fmt.Sprintf("BarChart-%02d", 8+index)),
	}
}

func barSegmentedCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{
		key:              barSegmentedIDs[index],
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
	}
}
