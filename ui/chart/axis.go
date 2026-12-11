package chart

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func coreRect(r ui.Rect) chartcore.Rect {
	return chartcore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func uiRect(r chartcore.Rect) ui.Rect {
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func uiSpan(s chartcore.Span) chart.Span {
	return chart.Span{Lo: s.Lo, Hi: s.Hi}
}

func coreRange(r *LineChartRange) (chartcore.Range, bool) {
	if r == nil {
		return chartcore.Range{}, false
	}
	return chartcore.Range{Min: r.Min, Max: r.Max}, true
}

func coreCurve(k chart.Curve) chartcore.Curve {
	switch k {
	case chart.CurveMonotone:
		return chartcore.CurveMonotone
	case chart.CurveStepAfter:
		return chartcore.CurveStepAfter
	case chart.CurveStepBefore:
		return chartcore.CurveStepBefore
	case chart.CurveStep:
		return chartcore.CurveStep
	default:
		return chartcore.CurveLinear
	}
}

func uiAlign(a chartcore.Align) ui.Align {
	switch a {
	case chartcore.AlignCenter:
		return ui.Center
	case chartcore.AlignEnd:
		return ui.End
	default:
		return ui.Start
	}
}

func toUITicks(src []chartcore.Tick) []chart.Tick {
	if len(src) == 0 {
		return nil
	}
	out := make([]chart.Tick, len(src))
	for i, tick := range src {
		out[i] = chart.Tick{At: tick.At, Value: tick.Value, Label: tick.Label}
	}
	return out
}

func trendLocale(c *ui.Context) chartcore.TrendLocale {
	return chartcore.TrendLocale{
		Missing:      i18n.Text(c, "lineMissing", nil),
		ShareUnknown: i18n.Text(c, "areaShareUnknown", nil),
		Total:        i18n.Text(c, "areaTotal", nil),
	}
}

type plotAxisFit struct {
	core        chartcore.AxisFitState
	uiFittedGen uint64
	uiFitted    []chart.Tick
	leftSrc     []chartcore.Tick
	uiLeft      []chart.Tick
}

func (f *plotAxisFit) reset() {
	f.core.Reset()
	f.uiFittedGen = f.core.FittedGen
	f.uiFitted = nil
	f.leftSrc = nil
	f.uiLeft = nil
}

func (f *plotAxisFit) estimatedWidth(c *ui.Context, root ui.Element, horizontal bool) float32 {
	winW, _ := c.Size()
	return f.core.EstimatedWidth(winW, root.LayoutBounds().W, horizontal)
}

func (f *plotAxisFit) syncUIFitted(fitted []chartcore.Tick) []chart.Tick {
	if f.uiFittedGen != f.core.FittedGen {
		f.uiFitted = toUITicks(fitted)
		f.uiFittedGen = f.core.FittedGen
	}
	return f.uiFitted
}

func (f *plotAxisFit) cachedUITicks(src []chartcore.Tick) []chart.Tick {
	if len(src) == 0 {
		return nil
	}
	if len(f.uiLeft) == len(src) && slices.Equal(f.leftSrc, src) {
		return f.uiLeft
	}
	f.leftSrc = src
	f.uiLeft = toUITicks(src)
	return f.uiLeft
}

func axisMeasureKey(c *ui.Context, owner any, labelRev uint64, horizontal bool) chartcore.AxisMeasureKey {
	tok := theme.TokensOf(c)
	return chartcore.AxisMeasureKey{
		Owner:    owner,
		LabelRev: labelRev,
		Font: chartcore.FontKey{
			Family:   tok.Typography.UIFont,
			Size:     tok.Typography.Micro,
			Features: "tnum",
			Lang:     c.Locale(),
		},
		Horizontal: horizontal,
	}
}

func axisMeasureFunc(c *ui.Context, font chartcore.FontKey, needed bool) func(string) float32 {
	if !needed {
		return nil
	}
	return func(label string) float32 {
		w, _ := c.MeasureText(0, ui.Span{
			Text:     label,
			Font:     font.Family,
			Size:     font.Size,
			Features: font.Features,
			Lang:     font.Lang,
		})
		return w
	}
}

func (f *plotAxisFit) fitCategories(c *ui.Context, owner any, labelRev uint64, ticks []chartcore.Tick, allUI []chart.Tick, plotW float32) ([]chartcore.Tick, []chart.Tick, []float32) {
	key := axisMeasureKey(c, owner, labelRev, false)
	fitted, widths := f.core.FitCategories(key, ticks, plotW, axisMeasureFunc(c, key.Font, f.core.NeedsCategoriesMeasure(key, len(ticks))))
	if len(allUI) == len(fitted) && len(fitted) == len(ticks) {
		f.uiFitted = allUI
		f.uiFittedGen = f.core.FittedGen
		return fitted, allUI, widths
	}
	return fitted, f.syncUIFitted(fitted), widths
}

func (f *plotAxisFit) fitNumericBottom(c *ui.Context, owner any, ticks []chartcore.Tick, plotW float32) ([]chartcore.Tick, []chart.Tick, []float32) {
	key := axisMeasureKey(c, owner, 0, true)
	fitted, widths := f.core.FitNumericBottom(key, ticks, plotW, axisMeasureFunc(c, key.Font, f.core.NeedsNumericBottomMeasure(key, ticks)))
	return fitted, f.syncUIFitted(fitted), widths
}

func (f *plotAxisFit) fitTrendX(c *ui.Context, owner any, labelRev uint64, points []chartcore.TrendPoint, xs []float32, regular bool, plotW float32) ([]chartcore.Tick, []chart.Tick, []float32, float32) {
	key := axisMeasureKey(c, owner, labelRev, false)
	fitted, widths, maxW := f.core.FitTrendX(key, points, xs, regular, plotW, axisMeasureFunc(c, key.Font, f.core.NeedsTrendXMeasure(key, len(points))))
	return fitted, f.syncUIFitted(fitted), widths, maxW
}

func (f *plotAxisFit) observePlotWidth(r ui.Rect, winW float32, horizontal bool, rendered []chartcore.Tick, next func(float32) []chartcore.Tick) bool {
	return f.core.ObservePlotWidth(coreRect(r), winW, horizontal, rendered, next)
}

// chartPaletteColor returns a perceptually balanced, theme-aware series color.
func chartPaletteColor(t theme.Tokens, slot int) ui.Color {
	palette := t.Chart.Series
	return palette[chartcore.PaletteIndex(slot, len(palette))]
}

func seriesColorAt(s *chartcore.TrendState, explicit []ui.Color, t theme.Tokens, idx int) ui.Color {
	if idx >= 0 && idx < len(explicit) && explicit[idx] != (ui.Color{}) {
		return explicit[idx]
	}
	series := s.Series()
	if idx >= 0 && idx < len(series) {
		return chartPaletteColor(t, s.ColorSlot(series[idx].ID))
	}
	return chartPaletteColor(t, 0)
}

func chartDataTone(t theme.Tokens, color ui.Color) theme.Tone {
	// Plot fills share the grid and may overlap. The dark tone keeps those
	// data washes translucent over the OLED canvas.
	if t.Traits.FlatRestingSurfaces {
		t.Mode = theme.AppearanceDark
	}
	return t.ToneFromSeed(color)
}

// chartHeader renders a unified single-row header with title + inline unit on the
// left and dot-swatch legend toggles on the right, wrapping cleanly on narrow widths.
func chartHeader(c *ui.Context, s *chartcore.TrendState, colors []ui.Color, label, unit string, hideLegend, disabled, reduceMotion bool) string {
	return chartHeaderWithTarget(c, s, colors, label, unit, hideLegend, disabled, reduceMotion, "", nil)
}

func chartHeaderWithTarget(c *ui.Context, s *chartcore.TrendState, colors []ui.Color, label, unit string, hideLegend, disabled, reduceMotion bool, targetLabel string, onVisibility func(string, bool)) string {
	hasTitle := label != "" || unit != ""
	hasLegend := !hideLegend && (len(s.Series()) > 0 || targetLabel != "")
	if !hasTitle && !hasLegend {
		return ""
	}
	t := theme.TokensOf(c)
	var highlighted string
	c.Key("header")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).GapX(12).GapY(6).Children(func() {
		if hasTitle {
			ui.Row(c).AlignItems(ui.Baseline).Gap(6).Children(func() {
				if label != "" {
					ui.Text(c, label).FontSize(t.Typography.Body).FontWeight(600).TextColor(t.Text.Primary)
				}
				if unit != "" {
					ui.Text(c, unit).FontSize(t.Typography.Caption - 0.5).FontWeight(500).TextColor(t.Text.Tertiary)
				}
			})
		}
		if hasLegend {
			highlighted = chartLegendWithCallback(c, s, colors, disabled, reduceMotion, targetLabel, onVisibility)
		}
	})
	return highlighted
}

func chartLegendWithCallback(c *ui.Context, s *chartcore.TrendState, colors []ui.Color, disabled, reduceMotion bool, targetLabel string, onVisibility func(string, bool)) string {
	t := theme.TokensOf(c)
	borderControl := t.Border.Control
	captionSize := t.Typography.Caption
	textPrimary := t.Text.Primary
	textMuted := t.Text.Muted
	var hoveredID, focusedID string
	c.Key("legend")
	ui.Row(c).Wrap().GapX(4).GapY(4).AlignItems(ui.Center).Children(func() {
		for i, series := range s.Series() {
			visible := !s.SeriesHidden(series.ID)
			c.Key(series.ID)
			color := seriesColorAt(s, colors, t, i)
			toggle := button.ToggleButton(c, &visible, series.Label, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     disabled,
					ReduceMotion: reduceMotion,
				},
				Content: func() {
					dot := ui.Box(c).Width(8).Height(8).Radius(theme.RadiusPill)
					if visible {
						dot.Background(color)
					} else {
						dot.Border(1.5, borderControl)
					}
					txt := ui.Text(c, series.Label).FontSize(captionSize).FontWeight(500).NoWrap()
					if visible {
						txt.TextColor(textPrimary)
					} else {
						txt.TextColor(textMuted).Strikethrough()
					}
				},
			}).Tooltip(i18n.Text(c, "lineLegendHelp", nil)).
				Padding(3, 8).
				Radius(t.Radius.Control).
				Gap(6)
			if visible {
				// Legend items rest quietly when visible; active state is shown by the swatch.
				bg, edge := ui.Transparent, ui.Transparent
				if !disabled && !toggle.IsDisabled() {
					switch {
					case toggle.Pressed():
						bg = t.Action.GhostPressed
						if t.Traits.StrongBorders {
							edge = t.Action.GhostBorderPressed
						}
					case toggle.Hovered():
						bg = t.Action.GhostHover
						if t.Traits.StrongBorders {
							edge = t.Action.GhostBorderHover
						}
					}
					if t.Traits.FlatRestingSurfaces && (toggle.Hovered() || toggle.Pressed()) {
						bg = t.Surface.Canvas
					}
				}
				toggle.Background(bg).Border(theme.BorderWidthBase, edge)
			}
			if !disabled && !toggle.IsDisabled() {
				if toggle.Hovered() && hoveredID == "" {
					hoveredID = series.ID
				} else if toggle.FocusVisible() && focusedID == "" {
					focusedID = series.ID
				}
			}
			seriesID := series.ID
			toggle.OnClick(func() {
				before := s.SeriesVisible(seriesID)
				if s.SetSeriesVisible(seriesID, visible) {
					after := s.SeriesVisible(seriesID)
					if onVisibility != nil && before != after {
						onVisibility(seriesID, after)
					}
				}
			})
		}
		if targetLabel != "" {
			ui.Row(c.Key("target-legend")).Padding(3, 8).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(12).Height(2).Radius(theme.RadiusPill).Background(t.Chart.Threshold)
				ui.Text(c, targetLabel).FontSize(t.Typography.Caption).FontWeight(500).TextColor(t.Text.Secondary).NoWrap()
			})
		}
	})
	if hoveredID != "" {
		return hoveredID
	}
	return focusedID
}

func drawDashedHLine(p *ui.Painter, x0, x1, y, width, dash, gap float32, c ui.Color) {
	var path ui.Path
	path.MoveTo(x0, y).LineTo(x1, y).Cap(ui.ButtCap).Dash(0, dash, gap)
	p.StrokePath(&path, width, c)
}

func drawDashedVLine(p *ui.Painter, x, y0, y1, width, dash, gap float32, c ui.Color) {
	var path ui.Path
	path.MoveTo(x, y0).LineTo(x, y1).Cap(ui.ButtCap).Dash(0, dash, gap)
	p.StrokePath(&path, width, c)
}

func drawAxisGridH(p *ui.Painter, r ui.Rect, ticks []chartcore.Tick, baseline, grid ui.Color) {
	for _, tick := range ticks {
		y := chart.Y(r, tick.At)
		if tick.At <= 0.001 || tick.Value == 0 {
			p.Line(r.X, y, r.X+r.W, y, 1, baseline)
		} else {
			drawDashedHLine(p, r.X, r.X+r.W, y, 1, 3, 3, grid)
		}
	}
}

func drawAxisGridV(p *ui.Painter, r ui.Rect, ticks []chartcore.Tick, baseline, grid ui.Color) {
	for _, tick := range ticks {
		x := chart.X(r, tick.At)
		if tick.At <= 0.001 || tick.Value == 0 {
			p.Line(x, r.Y, x, r.Y+r.H, 1, baseline)
		} else {
			drawDashedVLine(p, x, r.Y, r.Y+r.H, 1, 3, 3, grid)
		}
	}
}
