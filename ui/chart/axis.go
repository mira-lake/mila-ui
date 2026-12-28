package chart

import (
	"math"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	v := *r
	return chartcore.Range{Min: v.Min, Max: v.Max}, true
}

func readRange(fn func() *LineChartRange) (chartcore.Range, bool) {
	if fn == nil {
		return chartcore.Range{}, false
	}
	return coreRange(fn())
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

func uiAlign(a chartcore.Align) style.Alignment {
	switch a {
	case chartcore.AlignCenter:
		return style.Center
	case chartcore.AlignEnd:
		return style.End
	default:
		return style.Start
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
	locale := c.Locale()
	return chartcore.TrendLocale{
		Missing:      i18n.TextFor(locale, "lineMissing", nil),
		ShareUnknown: i18n.TextFor(locale, "areaShareUnknown", nil),
		Total:        i18n.TextFor(locale, "areaTotal", nil),
	}
}

type plotAxisFit struct {
	ctx          *ui.Context
	tokens       ui.Reader[*theme.Tokens]
	core         chartcore.AxisFitState
	uiFittedGen  uint64
	uiFitted     []chart.Tick
	uiVertGen    uint64
	uiVertFitted []chart.Tick
	leftSrc      []chartcore.Tick
	uiLeft       []chart.Tick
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

func (f *plotAxisFit) axisMeasureKey(owner any, labelRev, geomRev uint64, horizontal bool) chartcore.AxisMeasureKey {
	c := f.ctx
	tok := f.tokens.Get()
	return chartcore.AxisMeasureKey{
		Owner:    owner,
		LabelRev: labelRev,
		GeomRev:  geomRev,
		Font: chartcore.FontKey{
			Family:   tok.Typography.UIFont,
			Size:     tok.Typography.Micro,
			Features: "tnum",
			Lang:     c.Locale(),
		},
		Horizontal: horizontal,
	}
}

func axisMeasureFunc(font chartcore.FontKey, needed bool) func(string) float32 {
	if !needed {
		return nil
	}
	return func(label string) float32 {
		return ui.ShapeText(label, style.Of(style.Font(font.Family), style.FontSize(font.Size), style.FontFeatures(font.Features)), 0).Width
	}
}

func axisLineHeightFunc(font chartcore.FontKey) func() float32 {
	return func() float32 {
		return ui.ShapeText("Ag", style.Of(style.Font(font.Family), style.FontSize(font.Size), style.FontFeatures(font.Features)), 0).Height
	}
}

func (f *plotAxisFit) fitCategories(owner any, labelRev uint64, ticks []chartcore.Tick, allUI []chart.Tick, plotW float32) ([]chartcore.Tick, []chart.Tick, []float32) {
	key := f.axisMeasureKey(owner, labelRev, 0, false)
	fitted, widths := f.core.FitCategories(key, ticks, plotW, axisMeasureFunc(key.Font, f.core.NeedsCategoriesMeasure(key, len(ticks))))
	if len(allUI) == len(fitted) && len(fitted) == len(ticks) {
		f.uiFitted = allUI
		f.uiFittedGen = f.core.FittedGen
		return fitted, allUI, widths
	}
	return fitted, f.syncUIFitted(fitted), widths
}

func (f *plotAxisFit) fitVerticalCategories(owner any, labelRev uint64, ticks []chartcore.Tick, allUI []chart.Tick, plotH float32) []chart.Tick {
	key := f.axisMeasureKey(owner, labelRev, 0, true)
	fitted, gen := f.core.FitVerticalCategories(key, ticks, plotH, axisLineHeightFunc(key.Font))
	if len(allUI) == len(fitted) && len(fitted) == len(ticks) {
		f.uiVertFitted = allUI
		f.uiVertGen = gen
		return allUI
	}
	if f.uiVertGen != gen {
		f.uiVertFitted = toUITicks(fitted)
		f.uiVertGen = gen
	}
	return f.uiVertFitted
}

func (f *plotAxisFit) fitNumericBottom(owner any, ticks []chartcore.Tick, plotW float32) ([]chartcore.Tick, []chart.Tick, []float32) {
	key := f.axisMeasureKey(owner, 0, 0, true)
	fitted, widths := f.core.FitNumericBottom(key, ticks, plotW, axisMeasureFunc(key.Font, f.core.NeedsNumericBottomMeasure(key, ticks)))
	return fitted, f.syncUIFitted(fitted), widths
}

func (f *plotAxisFit) fitTrendX(owner any, labelRev, geomRev uint64, points []chartcore.TrendPoint, xs []float32, regular bool, plotW float32) ([]chartcore.Tick, []chart.Tick, []float32, float32) {
	key := f.axisMeasureKey(owner, labelRev, geomRev, false)
	fitted, widths, maxW := f.core.FitTrendX(key, points, xs, regular, plotW, axisMeasureFunc(key.Font, f.core.NeedsTrendXFit(key, len(points), regular, plotW)))
	return fitted, f.syncUIFitted(fitted), widths, maxW
}

// chartPaletteColor returns a perceptually balanced, theme-aware series color.
func chartPaletteColor(t *theme.Tokens, slot int) style.Color {
	palette := t.Chart.Series
	return palette[chartcore.PaletteIndex(slot, len(palette))]
}

func seriesColorAt(s *chartcore.TrendState, explicit []style.Color, t *theme.Tokens, idx int) style.Color {
	if idx >= 0 && idx < len(explicit) && explicit[idx] != (style.Color{}) {
		return explicit[idx]
	}
	series := s.Series()
	if idx >= 0 && idx < len(series) {
		return chartPaletteColor(t, s.ColorSlot(series[idx].ID))
	}
	return chartPaletteColor(t, 0)
}

func chartDataTone(t *theme.Tokens, color style.Color) theme.Tone {
	// Plot fills share the grid and may overlap. The dark tone keeps those
	// data washes translucent over the OLED canvas.
	if t.Traits.FlatRestingSurfaces {
		alt := *t
		alt.Mode = theme.AppearanceDark
		return alt.ToneFromSeed(color)
	}
	return t.ToneFromSeed(color)
}

type header struct {
	keyboard    *ui.Signal[bool]
	state       *chartcore.TrendState
	updates     *changes
	colors      func() []style.Color
	label, unit prop.Text
	hide        bool
	disabled    ui.Reader[bool]
	target      func() string
	change      func(string, bool) bool
	onChange    func(string, bool)
}

func (h header) build() func() string {
	c := ui.Current()
	tokens := theme.TokensOf()
	hover, focus := ui.NewSignal(""), ui.NewSignal("")
	var pointer chartcore.PlotPointer
	hasLegend := func() bool { h.updates.data.Get(); return !h.hide && len(h.state.Series()) > 0 }
	hasTitle := func() bool { return prop.ReadText(h.label) != "" || prop.ReadText(h.unit) != "" }
	ui.Show(func() bool { return hasLegend() || hasTitle() }, func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Justify(style.SpaceBetween), style.Align(style.Center), style.GapX(12), style.GapY(6)).Children(func() {
			if h.label != nil || h.unit != nil {
				ui.Show(hasTitle, func() {
					ui.Row().Style(style.Align(style.Baseline), style.Gap(6)).Children(func() {
						mount.OptionalText(h.label, style.FontWeight(600), theme.Style(func(t *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(t.Typography.Body), style.TextColor(t.Text.Primary))
						}))
						mount.OptionalText(h.unit, style.FontWeight(500), theme.Style(func(t *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(t.Typography.Caption-.5), style.TextColor(t.Text.Tertiary))
						}))
					})
				})
			}
			ui.Show(hasLegend, func() {
				ui.Row().Style(style.Wrap(true), style.Gap(4), style.Align(style.Center)).Children(func() {
					type legend struct {
						ids    []string
						labels map[string]string
						index  map[string]int
					}
					textRev := ui.NewMemo(func() uint64 { h.updates.data.Get(); return h.state.TextStructRev() })
					items := ui.NewMemoFunc(func() *legend {
						textRev.Get()
						series := h.state.Series()
						next := &legend{make([]string, len(series)), make(map[string]string, len(series)), make(map[string]int, len(series))}
						for i, v := range series {
							next.ids[i], next.labels[v.ID], next.index[v.ID] = v.ID, v.Label, i
						}
						return next
					}, nil)
					mount.ForStrings(func() []string { return items.Get().ids }, func(id string) {
						label := func() string { return items.Get().labels[id] }
						on := ui.NewSignal(h.state.SeriesVisible(id)).OwnedWrite()
						ui.Watch(func() bool { h.updates.data.Get(); return h.state.SeriesVisible(id) }, func(v, _ bool) { on.Set(v) })
						toggle := button.ToggleButton(on, label, button.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Compact},
							Content: func() {
								ui.Box().Style(style.Width(8), style.Height(8), style.Radius(theme.RadiusPill), style.Dynamic(func() style.Attr {
									t := tokens.Get()
									h.updates.data.Get()
									if on.Get() {
										return style.Background(seriesColorAt(h.state, h.colors(), t, items.Get().index[id]))
									}
									return style.Of(style.BorderWidth(1.5), style.BorderColor(t.Border.Control))
								}))
								ui.Text(label).Style(style.FontWeight(500), style.NoWrap(true), style.Dynamic(func() style.Attr {
									t := tokens.Get()
									color := t.Text.Primary
									if !on.Get() {
										color = t.Text.Muted
									}
									return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(color), style.Strikethrough(!on.Get()))
								}))
							},
						}).Style(style.Padding(3, 8), style.Gap(6), style.Dynamic(func() style.Attr {
							t := tokens.Get()
							if !on.Get() {
								return style.Radius(t.Radius.Control)
							}
							return t.Recipes.ButtonQuiet
						}))
						gate := overlay.TrackAvailability(toggle, h.disabled, nil)
						ui.TooltipBase(toggle, i18n.Live(c, "lineLegendHelp"), func(tip ui.Element) {
							offscreen := func() bool { return !gate.Get().CanAct() }
							tip.Hidden(offscreen).IgnoreInput(true).AccessHidden(offscreen)
						})
						set := func(sig *ui.Signal[string], yes bool) {
							if yes {
								sig.Set(id)
							} else if sig.Peek() == id {
								sig.Set("")
							}
						}
						if h.keyboard != nil {
							toggle.OnPointerMove(func(x, y float32) {
								wx, wy := toggle.LocalToWindow(x, y)
								b := toggle.Bounds()
								if pointer.UpdatePosition(wx, wy, b.W, b.H) {
									h.keyboard.Set(false)
								}
							})
						}
						toggle.OnHover(func(v bool) { set(hover, v) })
						ui.Watch(toggle.FocusVisible, func(v, _ bool) {
							if v && h.keyboard != nil {
								h.keyboard.Set(true)
							}
							set(focus, v)
						})
						ui.OnCleanup(func() { set(hover, false); set(focus, false) })
						toggle.OnChange(func() {
							v := on.Peek()
							if !gate.Peek().CanAct() || h.state.SeriesVisible(id) == v || !h.change(id, v) {
								on.Set(h.state.SeriesVisible(id))
								return
							}
							if h.onChange != nil {
								h.onChange(id, v)
							}
						})
					})
					if h.target != nil {
						ui.Dynamic(func() {
							label := h.target()
							if label == "" {
								return
							}
							t := tokens.Get()
							ui.Row().Style(style.Padding(3, 8), style.Gap(6), style.Align(style.Center)).Children(func() {
								ui.Box().Style(style.Width(12), style.Height(2), style.Radius(theme.RadiusPill), style.Background(t.Chart.Threshold))
								ui.Text(label).Style(paintutil.SecondaryCaption(tokens), style.FontWeight(500), style.NoWrap(true))
							})
						})
					}
				})
			})
		})
	})
	return func() string {
		if h.disabled.Get() {
			return ""
		}
		h.updates.data.Get()
		if h.keyboard == nil || !h.keyboard.Get() {
			if v := hover.Get(); v != "" && h.state.SeriesVisible(v) {
				return v
			}
		}
		if v := focus.Get(); v != "" && h.state.SeriesVisible(v) {
			return v
		}
		return ""
	}
}

const plotEndPadding float32 = 14

func axisLabel(horizontal bool, area *ui.Element, padding float32) func(chart.Side, chart.Tick) {
	return func(side chart.Side, tick chart.Tick) {
		el := ui.Text(tick.Label).Style(
			style.NoWrap(true),
			style.FontFeatures("tnum"),
			theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(t.Typography.Micro), style.TextColor(t.Chart.Axis))
			}),
		)
		if side == chart.Left || side == chart.Bottom && !horizontal {
			el.Style(style.MaxWidth(88), style.SingleLine(true))
		}
		// The tick sits inside the plot. Allow for that inset as well as
		// the outer padding before shifting a centered label inward.
		if side == chart.Bottom && (tick.At < .03 || tick.At > .97) {
			size := area.Size()
			el.Style(theme.Style(func(t *theme.Tokens) style.Attr {
				w := ui.ShapeText(tick.Label, style.Of(style.FontSize(t.Typography.Micro), style.FontFeatures("tnum")), 0).Width
				inset := min(tick.At, 1-tick.At) * size.Get().Width
				if !horizontal {
					w = min(88, w)
				}
				shift := max(0, w-2*(padding+inset))
				if tick.At < .03 {
					return style.MarginLeft(shift)
				}
				return style.MarginRight(shift)
			}))
		}
	}
}

// Clip before dashing. A plot can be much wider than the viewport and
// the number of path segments must stay bounded even at very large scales.
func dashSpan(lo, hi, edge, span, period float32) (float32, float32, bool) {
	if !kernelbase.PosFinite32(hi-lo) || !kernelbase.PosFinite32(span) || !kernelbase.PosFinite32(period) {
		return 0, 0, false
	}
	if lo < edge-period {
		lo = edge - float32(math.Mod(float64(edge)-float64(lo), float64(period)))
	}
	hi = min(hi, edge+span+period, lo+period*16384)
	return lo, hi, kernelbase.PosFinite32(hi - lo)
}

type axisGrid struct{ path ui.Path }

func (g *axisGrid) drawDashedHLine(p *ui.Painter, x0, x1, y, width, dash, gap float32, c style.Color) {
	v := p.Visible()
	x0, x1, ok := dashSpan(x0, x1, v.X, v.W, dash+gap)
	if !ok {
		return
	}
	g.path.Reset().MoveTo(x0, y).LineTo(x1, y).Cap(ui.ButtCap).Dash(0, dash, gap)
	p.StrokePath(&g.path, width, c)
}

func (g *axisGrid) drawDashedVLine(p *ui.Painter, x, y0, y1, width, dash, gap float32, c style.Color) {
	v := p.Visible()
	y0, y1, ok := dashSpan(y0, y1, v.Y, v.H, dash+gap)
	if !ok {
		return
	}
	g.path.Reset().MoveTo(x, y0).LineTo(x, y1).Cap(ui.ButtCap).Dash(0, dash, gap)
	p.StrokePath(&g.path, width, c)
}

func (g *axisGrid) drawAxisGridH(p *ui.Painter, r ui.Rect, ticks []chartcore.Tick, baseline, grid style.Color) {
	for _, tick := range ticks {
		y := chart.Y(r, tick.At)
		if tick.At <= 0.001 || tick.Value == 0 {
			p.Line(r.X, y, r.X+r.W, y, 1, baseline)
		} else {
			g.drawDashedHLine(p, r.X, r.X+r.W, y, 1, 3, 3, grid)
		}
	}
}

func (g *axisGrid) drawAxisGridV(p *ui.Painter, r ui.Rect, ticks []chartcore.Tick, baseline, grid style.Color) {
	for _, tick := range ticks {
		x := chart.X(r, tick.At)
		if tick.At <= 0.001 || tick.Value == 0 {
			p.Line(x, r.Y, x, r.Y+r.H, 1, baseline)
		} else {
			g.drawDashedVLine(p, x, r.Y, r.Y+r.H, 1, 3, 3, grid)
		}
	}
}
