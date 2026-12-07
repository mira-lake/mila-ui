package chart

import (
	"fmt"
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LineChartRange is an explicit finite increasing Y domain.
type LineChartRange struct{ Min, Max float64 }

// LineChartThreshold marks Value with a dashed horizontal rule and a badge
// showing Label and the formatted value. Value uses Y-axis units, including
// fractions from 0 to 1 for normalized areas. Only finite values inside the
// displayed domain (including its endpoints) are drawn. Zero Color uses the theme.
type LineChartThreshold struct {
	Label string
	Value float64
	Color ui.Color
}

// LineChartOptions configures chart presentation and caller callbacks.
type LineChartOptions struct {
	Label, Description, Unit string
	Height                   float32 // plot height; default 240 DIPs
	Curve                    chart.Curve
	Range                    *LineChartRange
	Thresholds               []LineChartThreshold
	ShowPoints, HideLegend   bool
	Disabled, ReduceMotion   bool
	Loading                  bool
	Error                    string // supplied by the host; existing data stays visible
	FormatValue              func(float64) string
	OnInspect                func(pointID string)
	OnActivate               func(pointID string) // click / Enter, distinct from inspection
}

// LineChart composes MyGo axes, line paths, plot inspection and legend buttons. The
// caller retains state; the component performs no I/O or periodic data sampling.
func LineChart(c *ui.Context, s *LineChartState, o LineChartOptions) ui.Element {
	return trendChart(c, s, o, nil)
}

const trendReadoutInset = 4

func trendChart(c *ui.Context, s *LineChartState, o LineChartOptions, areaOptions *AreaChartOptions) ui.Element {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	if !s.ready {
		s.selected, s.ready = -1, true
	}
	if !chartFinitePositive(o.Height) {
		o.Height = 240
	}
	format := o.FormatValue
	if format == nil {
		format = lineFormatValue
	}
	t := theme.TokensOf(c)
	before := s.SelectedID()
	activated := ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled)
	axisFit := ui.Local(root, "line-axis-fit", func() plotAxisFit { return plotAxisFit{} })
	root.Children(func() {
		hasData := len(s.data.Points) > 0 && len(s.data.Series) > 0
		highlighted := ""
		if hasData {
			highlighted = chartHeader(c, s, o.Label, o.Unit, o.HideLegend, o.Disabled)
		} else if o.Label != "" || o.Unit != "" {
			chartHeader(c, s, o.Label, o.Unit, true, o.Disabled)
		}
		chartStatus(c, t, o.Loading, o.Error)
		if !validChartRange(o.Range) {
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text)
			return
		}
		if !hasData {
			axisFit.reset()
			chartEmpty(c, t, o.Height, o.Loading, o.Error)
			return
		}
		var y chart.Linear
		var ticks []chart.Tick
		var areaGeometry *areaChartGeometry
		if areaOptions == nil {
			y, ticks = s.lineScale(o)
		} else {
			areaGeometry = s.areaGeometry(areaOptions.Mode)
			if !areaGeometry.valid {
				ui.Text(c, i18n.Text(c, "areaInvalidData", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).Height(o.Height)
				return
			}
			y, ticks = areaGeometry.scale(*areaOptions)
		}
		points := s.data.Points
		xs, xRegular := s.xPositions()
		plotW := axisFit.estimatedWidth(c, root, false)
		xTicks, xWidths, xMaxW := axisFit.fitTrendX(c, s, s.pointsRev, points, xs, xRegular, plotW)
		footer, hasMarks := trendFooter(s, areaOptions)
		axisFontSize, axisColor := t.Typography.Micro, t.Chart.Axis
		label := func(_ chart.Side, tick chart.Tick) {
			ui.Text(c, tick.Label).NoWrap().FontSize(axisFontSize).TextColor(axisColor).FontFeatures("tnum")
		}
		if o.Description == "" && !o.Disabled {
			o.Description = i18n.Text(c, "lineInspectHelp", nil)
		}
		thresholds := trendThresholds(o.Thresholds, y, format, t)
		var thresholdsBelow bool
		showKeys := false
		c.Key("plot")
		chart.Plot(c, chart.Axes{Left: ticks, Bottom: xTicks, Label: label}, func(area ui.Element) {
			area.Key("line-plot").Role(ui.RoleGroup).Label(o.Label).Description(o.Description).Disabled(o.Disabled)
			describe := func(i int) string {
				if areaGeometry != nil {
					return compositionReading(c, s, areaGeometry, i, format, o.Unit)
				}
				return s.lineReading(c, i, format, o.Unit)
			}
			activated = areaSelect(c, area, s, xs, describe, areaGeometry == nil, o.OnActivate != nil)
			showKeys = !area.IsDisabled() && area.FocusVisible()
			paint := ui.Local(area, "mila.line.paint", func() lineChartPaint { return lineChartPaint{} })
			guard, still := bindPlotMotion(c, area)
			reduced := motion.Reduced(c, o.ReduceMotion) || still || !hasMarks
			paint.prepare(c.Now(), s, xs, y, reduced, areaGeometry)
			for k, series := range s.data.Series {
				v := paint.series[k]
				v.color, v.hidden = s.lineColor(t, series), s.hidden[series.ID]
				if areaOptions != nil || s.selected >= 0 {
					v.tone = chartDataTone(t, v.color)
				}
			}
			selected := s.selected
			services := c.Services()
			winW, _ := c.Size()
			baselineColor, gridColor := t.Chart.Baseline, t.Chart.Grid
			cursorColor, canvasColor := t.Chart.Cursor, t.Surface.Canvas
			black := t.Mode == theme.AppearanceBlack
			drawZero := y.Lo <= 0 && y.Hi >= 0
			zeroAt := float32(0)
			if drawZero {
				zeroAt = y.At(0)
			}
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				if !guard.active(c, r, p.Visible()) {
					paint.started = time.Time{}
					if !paintutil.VisibleOverlap(lineMarkerBounds(r), p.Visible()) {
						return
					}
				}
				if !c.WindowHidden() && paintutil.VisibleOverlap(r, p.Visible()) &&
					axisFit.observePlotWidth(r, winW, false, xTicks, func(w float32) []chart.Tick {
						return selectTrendXTicks(points, xs, xWidths, xMaxW, xRegular, w)
					}) {
					services.Invalidate()
				}
				drawAxisGridH(p, r, ticks, baselineColor, gridColor)
				var crosshairGaps []ui.Rect
				if !thresholdsBelow && len(thresholds) > 0 {
					crosshairGaps = make([]ui.Rect, 0, len(thresholds))
					for _, b := range thresholds {
						if b.width > 0 && b.height > 0 {
							crosshairGaps = append(crosshairGaps, ui.Rect{
								X: r.X + r.W - thresholdInset - b.width,
								Y: r.Y + b.top,
								W: b.width,
								H: b.height,
							})
						}
					}
				}
				p.Clip(r, 0, func() {
					if drawZero && areaOptions == nil && y.Lo < 0 && y.Hi > 0 {
						zy := chart.Y(r, zeroAt)
						p.Line(r.X, zy, r.X+r.W, zy, 1, baselineColor)
					}
					for _, threshold := range thresholds {
						yy := chart.Y(r, y.At(threshold.value))
						drawDashedHLine(p, r.X, r.X+r.W, yy, 1.25, 5, 4, threshold.rule)
					}
					paint.draw(p, interactivePace, r, o, areaOptions, highlighted, selected, cursorColor, canvasColor, baselineColor, black, drawZero, zeroAt, crosshairGaps)
				})
				paint.drawMarkers(p, r, o, highlighted, selected, canvasColor, black)
			})
			strip, below := placeThresholds(c, thresholds, y, t)
			thresholdsBelow = below
			if s.selected >= 0 && s.selected < len(s.data.Points) {
				reverseStack := areaGeometry != nil && areaGeometry.mode != AreaOverlay
				readout := newChartReadout(c, s, areaGeometry, s.selected, format, reverseStack)
				plotBounds := area.LayoutBounds()
				c.Key("shared-readout")
				if plotBounds.W > 0 && plotBounds.H > 0 {
					avail := ui.Rect{
						X: trendReadoutInset,
						Y: trendReadoutInset,
						W: max(0, plotBounds.W-2*trendReadoutInset-strip),
						H: max(0, plotBounds.H-2*trendReadoutInset),
					}
					panelW := min(readout.preferredWidth, avail.W)
					panelH := min(readout.heightForWidth(panelW, t.Typography), avail.H)
					anchorX := xs[s.selected] * plotBounds.W
					anchors := make([]float32, 0, len(s.data.Series))
					curvePoints := make([]trendPoint2D, 0, len(s.data.Series)*len(xs))
					for k, series := range s.data.Series {
						if s.hidden[series.ID] {
							continue
						}
						for i, raw := range series.Values {
							val := raw
							if areaGeometry != nil {
								val = areaGeometry.high[k][i]
							}
							if math.IsNaN(val) {
								continue
							}
							yf := y.At(val)
							if yf < 0 || yf > 1 {
								continue
							}
							py := (1 - yf) * plotBounds.H
							curvePoints = append(curvePoints, trendPoint2D{X: xs[i] * plotBounds.W, Y: py})
							if i == s.selected {
								anchors = append(anchors, py)
							}
						}
					}
					pos := placeTrendReadout(avail, panelW, panelH, anchorX, anchors, curvePoints)
					layer := ui.Box(c).Absolute().Fill().Clip().ZIndex(2)
					layer.Children(func() {
						panel := ui.Scroll(c).Absolute().Left(pos.X).Top(pos.Y).Width(pos.W).MaxHeight(avail.H).MinWidth(0)
						readout.render(c, panel)
					})
				} else {
					// Fallback before the plot has measured layout bounds.
					x := xs[s.selected]
					layer := ui.Row(c).Absolute().Fill().Clip().Padding(trendReadoutInset, trendReadoutInset+strip, trendReadoutInset, trendReadoutInset).ZIndex(2).AlignItems(ui.Start)
					fromRight := x >= .5
					if fromRight != (c.Direction() == ui.RightToLeft) {
						layer.Reverse()
					}
					if fromRight {
						x = 1 - x
					}
					layer.Children(func() {
						ui.Box(c).WidthPercent(100 * (x + .028)).MinWidth(0).Shrink(1)
						panel := ui.Scroll(c).Width(readout.preferredWidth).MaxWidthPercent(100).MinWidth(0).MaxHeightPercent(100).Shrink(0)
						readout.render(c, panel)
					})
				}
			}
		}).Height(o.Height).FillWidth().MinWidth(0).Padding(8, 14, 6, 4).GapX(10).GapY(8)
		if thresholdsBelow {
			ui.Row(c.Key("threshold-key")).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Start).Gap(thresholdGap).Children(func() {
				for _, b := range thresholds {
					b.badge(c, t).MaxWidthPercent(100).MinWidth(0)
				}
			})
		}
		if !hasMarks || showKeys {
			message := i18n.Text(c, footer, nil)
			if showKeys && footer != "lineInspectHelp" {
				message += " " + i18n.Text(c, "lineInspectHelp", nil)
			}
			ui.Text(c, message).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		}
	})
	if before != s.SelectedID() && o.OnInspect != nil {
		o.OnInspect(s.SelectedID())
	}
	if activated != "" {
		o.OnActivate(activated)
	}
	return root
}

func trendFooter(s *LineChartState, area *AreaChartOptions) (message string, hasMarks bool) {
	visible := false
	for i, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		visible = true
		if s.hasValues[i] {
			if area != nil && area.Mode == AreaNormalized {
				return "areaNormalizedHelp", true
			}
			return "lineInspectHelp", true
		}
	}
	if !visible {
		return "lineAllHidden", false
	}
	return "lineAllMissing", false
}

func lineFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func chartFinitePositive(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) && v > 0
}

func lineFormatValue(v float64) string { return fmt.Sprintf("%g", v) }

func (s *LineChartState) lineColor(t theme.Tokens, series LineChartSeries) ui.Color {
	if series.Color != (ui.Color{}) {
		return series.Color
	}
	return chartPaletteColor(t, s.colors[series.ID])
}

func lineXPositions(points []LineChartPoint) []float32 {
	xs := make([]float32, len(points))
	loX, hiX := points[0].X, points[len(points)-1].X
	for i, point := range points {
		xs[i] = .5
		if hiX > loX {
			xs[i] = .025 + .95*float32((point.X-loX)/(hiX-loX))
		}
	}
	return xs
}

func (s *LineChartState) lineScale(o LineChartOptions) (chart.Linear, []chart.Tick) {
	extent := s.extent
	for _, threshold := range o.Thresholds {
		if math.Abs(threshold.Value) <= math.MaxFloat64/8 {
			extent.include(threshold.Value)
		}
	}
	lo, hi := extent.lo, extent.hi
	if !extent.known {
		lo, hi = 0, 1
	} else if lo == hi {
		pad := max(1, math.Abs(lo)*.1)
		lo, hi = lo-pad, hi+pad
	} else {
		pad := (hi - lo) * .12
		lo, hi = lo-pad, hi+pad
	}

	return finishLinearScale(lo, hi, o.Range, o.FormatValue)
}

func (s *LineChartState) lineReading(c *ui.Context, index int, format func(float64) string, unit string) string {
	var out strings.Builder
	out.WriteString(s.data.Points[index].Label)
	for _, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		value := i18n.Text(c, "lineMissing", nil)
		if v := series.Values[index]; !math.IsNaN(v) {
			value = withUnit(format(v), unit)
		}
		fmt.Fprintf(&out, ", %s: %s", series.Label, value)
	}
	return out.String()
}
