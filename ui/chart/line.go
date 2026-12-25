package chart

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LineChartRange is an explicit finite increasing Y domain.
type LineChartRange struct {
	// Min is the lower bound of the explicit Y-axis domain.
	Min float64
	// Max is the upper bound of the explicit Y-axis domain.
	Max float64
}

// LineChartThreshold marks Value with a dashed horizontal rule and a badge
// showing Label and the formatted value. Value uses Y-axis units, including
// fractions from 0 to 1 for normalized areas. Only finite values inside the
// displayed domain (including its endpoints) are drawn. Zero Color uses the theme.
type LineChartThreshold struct {
	// Label names the threshold badge displayed beside the rule.
	Label string
	// Value sets the horizontal rule position in Y-axis units.
	Value float64
	// Color overrides the threshold rule and badge color; zero uses the theme's threshold color.
	Color style.Color
}

// LineChartOptions configures chart presentation and caller callbacks.
// Chain Element.Disabled on the returned element to disable the chart.
type LineChartOptions struct {
	// Label names the chart in the visible header and accessibility tree.
	Label prop.Text
	// Description provides supplementary accessible context for the chart plot.
	Description prop.Text
	// Unit appends a measurement unit to the header, readout values, and accessible readings.
	Unit prop.Text
	// Error is supplied by the host; existing data stays visible.
	Error prop.Text
	// Loading indicates an in-flight host refresh while keeping adopted data visible.
	Loading prop.Bool
	// Range optionally returns an explicit finite increasing Y-axis domain; nil fits the data automatically.
	Range func() *LineChartRange
	// Thresholds optionally returns horizontal reference rules drawn within the visible Y domain.
	Thresholds func() []LineChartThreshold

	// Height sets the plot height in DIPs; non-positive values default to 240 DIPs.
	Height float32
	// Curve selects the segment interpolation style used between adjacent known points.
	Curve chart.Curve
	// ShowPoints renders circular point markers at known observations when true.
	ShowPoints bool
	// HideLegend omits the interactive series legend bar when true.
	HideLegend bool
	// FormatValue formats numeric values for ticks, readouts, and thresholds; nil uses the default formatter.
	FormatValue func(float64) string
	// OnInspect is invoked when the inspected point ID changes (empty string when cleared).
	OnInspect func(pointID string)
	// OnActivate is invoked on primary click or Enter for the inspected point, distinct from inspection.
	OnActivate func(pointID string)
}

// LineChart composes MyGo axes, line paths, plot inspection and legend buttons. The
// caller retains state; the component performs no I/O or periodic data sampling.
func LineChart(s *LineChartState, o LineChartOptions) ui.Element {
	if s == nil {
		panic("chart: LineChart requires a non-nil *LineChartState")
	}
	return trendChart(s, o, nil)
}

const trendReadoutInset = 4

func trendChart(s *LineChartState, o LineChartOptions, areaOptions *AreaChartOptions) ui.Element {
	c := ui.Current()
	s.core.EnsureReady()
	s.updates.init()
	height := o.Height
	if !kernelbase.PosFinite32(height) {
		height = 240
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	reduced := motion.Reduced()
	tokens := theme.TokensOf()

	return chartRoot(func(effDisabled ui.Reader[bool]) {
		highlight := (header{
			state:    &s.core,
			updates:  &s.updates,
			colors:   func() []style.Color { return s.seriesColors },
			label:    o.Label,
			unit:     o.Unit,
			hide:     o.HideLegend,
			disabled: effDisabled,
			change:   func(id string, v bool) bool { return s.SetSeriesVisible(id, v) },
		}).build()

		type model struct {
			status, footer string
			marks          bool
			y              chartcore.Linear
			ticks          []chartcore.Tick
			geometry       *chartcore.AreaGeometry
		}
		var scratch thresholdScratch
		data := ui.NewMemo(func() *model {
			s.updates.data.Get()
			var mode AreaChartMode
			if areaOptions != nil {
				mode = areaOptions.Mode
			}
			var r chartcore.Range
			var has bool
			if mode != AreaNormalized {
				r, has = readRange(o.Range)
			}
			if !chartcore.ValidRange(r, has) {
				return &model{status: "lineInvalidRange"}
			}
			if len(s.core.Points()) == 0 || len(s.core.Series()) == 0 {
				return &model{status: "empty"}
			}
			d := new(model)
			var thresholds []LineChartThreshold
			if o.Thresholds != nil {
				thresholds = o.Thresholds()
			}
			values := scratch.fillValues(thresholds)
			if areaOptions == nil {
				d.y, d.ticks = s.core.LineScale(r, has, values, o.FormatValue)
			} else {
				coreMode := chartcore.AreaMode(mode)
				d.geometry = s.core.AreaGeometry(coreMode)
				if !d.geometry.Valid {
					return &model{status: "areaInvalidData"}
				}
				d.y, d.ticks = d.geometry.Scale(coreMode, r, has, values, o.FormatValue)
			}
			d.footer, d.marks = s.core.FooterStatus(mode == AreaNormalized)
			return d
		})

		plotBody(height, o.Loading, o.Error, func() string { return data.Get().status }, func() {
			fit := plotAxisFit{ctx: c, tokens: tokens}
			var area ui.Element
			var paint lineChartPaint
			var start motionStart
			type badges struct {
				labels []trendThreshold
				strip  float32
				below  bool
			}
			var placement *ui.Memo[*badges]
			axes := chart.Axes{Gap: 8, Label: axisLabel(false), Ticks: func(side chart.Side) []chart.Tick {
				d := data.Get()
				if side == chart.Left {
					return fit.cachedUITicks(d.ticks)
				}
				if side != chart.Bottom || d.status != "" {
					return nil
				}
				xs, regular := s.core.XPositions()
				w := area.Size().Get().Width
				if w <= 0 {
					w = c.Size().Get().Width
				}
				_, ticks, _, _ := fit.fitTrendX(s, s.core.PointsRev(), s.core.Points(), xs, regular, w)
				return ticks
			}}
			chart.Plot(axes, func(el ui.Element) {
				area = el.Role(ui.RoleGroup)
				mount.BindLabel(area, o.Label)
				area.Description(func() string {
					desc := prop.ReadText(o.Description)
					if desc == "" && !effDisabled.Get() {
						return i18n.TextFor(c.Locale(), "lineInspectHelp", nil)
					}
					return desc
				})
				ui.OnCleanup(func() { area = ui.Element{} })
				guard := bindPlotMotion(area, effDisabled, reduced, func() { paint.core.StopMotion() })
				reading := func() string {
					s.updates.cursor.Get()
					d := data.Get()
					i := s.core.SelectedIndex()
					if d.status != "" || i < 0 {
						return ""
					}
					loc := trendLocale(c)
					unit := prop.ReadText(o.Unit)
					if d.geometry != nil {
						return chartcore.FormatCompositionReading(&s.core, d.geometry, i, format, unit, loc)
					}
					return chartcore.FormatLineReading(&s.core, i, format, unit, loc.Missing)
				}
				trendInput(area, s, o, effDisabled, areaOptions == nil, reading)
				ui.Effect(func() {
					d := data.Get()
					if d.status != "" {
						return
					}
					if guard.paused {
						guard.settle()
					}
					xs, _ := s.core.XPositions()
					before := paint.core.Started
					paint.prepare(start.sample(c.Now()), s, xs, d.y, guard.still() || !d.marks, d.geometry)
					start.prepare(before, paint.core.Started)
					for k, v := range s.core.Series() {
						paint.core.Series[k].Hidden = s.core.SeriesHidden(v.ID)
					}
					if !d.marks {
						guard.clear()
					}
					area.Repaint()
				})
				ui.Effect(func() {
					s.updates.cursor.Get()
					highlight()
					tokens.Get()
					area.Repaint()
				})
				if o.Thresholds != nil {
					placement = ui.NewMemo(func() *badges {
						d := data.Get()
						if d.status != "" {
							return &badges{}
						}
						t := *tokens.Get()
						labels := scratch.filter(o.Thresholds(), d.y, format, t)
						strip, below := scratch.layout(labels, d.y, t, area.Size().Get())
						return &badges{labels, strip, below}
					})
					ui.Dynamic(func() {
						a := placement.Get()
						t := *tokens.Get()
						if !a.below {
							for _, b := range a.labels {
								b.badge(t).Style(style.Position(style.Absolute), style.Right(thresholdInset), style.Top(b.top), style.NoWrap(true), style.ZIndex(1))
							}
						}
						area.Repaint()
					})
				}
				area.Draw(func(p *ui.Painter, r ui.Rect) {
					d := data.Peek()
					if d.status != "" || !paintutil.VisibleOverlap(uiRect(chartcore.LineMarkerBounds(coreRect(r))), p.Visible()) {
						return
					}
					t := *paintutil.PainterTokens(p.Theme(), tokens.Peek())
					selected := s.core.SelectedIndex()
					highlighted := ui.Untrack(highlight)
					q := float32(1)
					if guard.active(p, r) {
						start.align(&paint.core.Started, p.Now())
						q = paint.core.Progress(p.Now(), lineMotionDuration)
					}
					for k := range paint.visuals {
						vis := &paint.visuals[k]
						vis.color = paintutil.Color(p.Theme(), s.lineColor(t, k))
						if areaOptions != nil || selected >= 0 {
							vis.tone = chartDataTone(t, vis.color)
						}
					}
					y := d.y
					drawZero := y.Lo <= 0 && y.Hi >= 0
					var zeroAt float32
					if drawZero {
						zeroAt = y.At(0)
					}
					drawAxisGridH(p, r, d.ticks, t.Chart.Baseline, t.Chart.Grid)
					var thresholds, avoid []trendThreshold
					below := false
					if placement != nil {
						a := placement.Peek()
						thresholds, below = a.labels, a.below
					}
					if selected >= 0 && !below {
						avoid = thresholds
					}
					p.Clip(r, 0, func() {
						if areaOptions == nil && y.Lo < 0 && y.Hi > 0 {
							zy := chart.Y(r, zeroAt)
							p.Line(r.X, zy, r.X+r.W, zy, 1, t.Chart.Baseline)
						}
						for _, b := range thresholds {
							drawDashedHLine(p, r.X, r.X+r.W, chart.Y(r, y.At(b.value)), 1.25, 5, 4, paintutil.Color(p.Theme(), b.rule))
						}
						paint.draw(p, q, r, o, areaOptions, highlighted, selected, t.Chart.Cursor, t.Surface.Canvas, t.Chart.Baseline, t.Traits.FlatRestingSurfaces, drawZero, zeroAt, avoid)
					})
					paint.drawMarkers(p, q, r, o, highlighted, selected, t.Surface.Canvas, t.Traits.FlatRestingSurfaces)
					if q < 1 {
						guard.next(p)
					}
				})
				ui.Dynamic(func() {
					s.updates.cursor.Get()
					d := data.Get()
					selected := s.core.SelectedIndex()
					if selected < 0 || d.status != "" {
						return
					}
					areaGeometry, y := d.geometry, d.y
					xs, _ := s.core.XPositions()
					t := tokens.Get()
					reverseStack := areaGeometry != nil && areaGeometry.Mode != chartcore.AreaOverlay
					readout := newChartReadout(c, tokens, s, areaGeometry, selected, format, reverseStack)
					size := area.Size().Get()
					plotBounds := ui.Rect{W: size.Width, H: size.Height}

					if plotBounds.W > 0 && plotBounds.H > 0 {
						strip := float32(0)
						if placement != nil {
							strip = placement.Get().strip
						}
						avail := chartcore.Rect{
							X: trendReadoutInset,
							Y: trendReadoutInset,
							W: max(0, plotBounds.W-2*trendReadoutInset-strip),
							H: max(0, plotBounds.H-2*trendReadoutInset),
						}
						panelW := min(readout.preferredWidth, avail.W)
						panelH := min(readout.heightForWidth(panelW, t.Typography), avail.H)
						anchorX := xs[selected] * plotBounds.W
						paint.anchors, paint.curvePoints = chartcore.CollectTrendReadoutPoints(
							paint.anchors, paint.curvePoints, &s.core, areaGeometry, xs, y, selected, plotBounds.W, plotBounds.H,
						)
						pos := chartcore.PlaceTrendReadout(avail, panelW, panelH, anchorX, paint.anchors, paint.curvePoints)
						layer := ui.Box().Style(style.Position(style.Absolute), style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Clip), style.ZIndex(2))
						layer.Children(func() {
							// The plot and its reserved threshold strip use physical coordinates.
							panel := ui.ScrollView().Style(
								style.Attach(style.AnchorTopLeft, style.AnchorTopLeft),
								style.Margin(pos.Y, 0, 0, pos.X),
								style.Width(pos.W), style.MaxHeight(avail.H), style.MinWidth(0),
							)
							readout.render(panel)
							panel.Style(style.Overflow(style.Scroll))
						})
					}
				})
			}).Style(style.Height(height), style.Width(style.Fill), style.MinWidth(0), style.Padding(8, 14, 6, 4))
			if placement != nil {
				ui.Dynamic(func() {
					a := placement.Get()
					below, thresholds := a.below, a.labels
					t := *tokens.Get()
					if below {
						ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Start), style.Gap(thresholdGap)).Children(func() {
							for _, b := range thresholds {
								b.badge(t).Style(style.MaxWidth(style.Percent(100)), style.MinWidth(0))
							}
						})
					}
				})
			}
			ui.Dynamic(func() {
				d := data.Get()
				showKeys := !effDisabled.Get() && area.FocusVisible()
				if d.status != "" || d.marks && !showKeys {
					return
				}
				message := i18n.TextFor(c.Locale(), d.footer, nil)
				if showKeys && d.footer != "lineInspectHelp" {
					message += " " + i18n.TextFor(c.Locale(), "lineInspectHelp", nil)
				}
				ui.Text(message).Style(paintutil.SecondaryCaption(tokens), style.AlignSelf(style.Center))
			})
		})
	})
}
