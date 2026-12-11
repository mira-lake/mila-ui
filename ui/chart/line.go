package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	if s == nil {
		panic("chart: LineChart requires a non-nil *LineChartState")
	}
	return trendChart(c, s, o, nil)
}

const trendReadoutInset = 4

func trendChart(c *ui.Context, s *LineChartState, o LineChartOptions, areaOptions *AreaChartOptions) ui.Element {
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	s.core.EnsureReady()
	if !chartcore.FinitePositive(o.Height) {
		o.Height = 240
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	t := theme.TokensOf(c)
	before := s.SelectedID()
	activated := ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled)
	axisFit := ui.Local(root, "line-axis-fit", func() plotAxisFit { return plotAxisFit{} })
	thScratch := ui.Local(root, "line-thresholds", func() thresholdScratch { return thresholdScratch{} })
	root.Children(func() {
		points := s.core.Points()
		seriesList := s.core.Series()
		hasData := len(points) > 0 && len(seriesList) > 0
		highlighted := ""
		reduced := motion.Reduced(c, o.ReduceMotion)
		if hasData {
			highlighted = chartHeader(c, &s.core, s.seriesColors, o.Label, o.Unit, o.HideLegend, o.Disabled, reduced)
		} else if o.Label != "" || o.Unit != "" {
			chartHeader(c, &s.core, s.seriesColors, o.Label, o.Unit, true, o.Disabled, reduced)
		}
		chartStatus(c, t, o.Loading, o.Error)
		rng, hasRange := coreRange(o.Range)
		if !chartcore.ValidRange(rng, hasRange) {
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text)
			return
		}
		if !hasData {
			axisFit.reset()
			chartEmpty(c, t, o.Height, o.Loading, o.Error)
			return
		}
		thVals := thScratch.fillValues(o.Thresholds)
		var y chartcore.Linear
		var ticks []chartcore.Tick
		var areaGeometry *chartcore.AreaGeometry
		if areaOptions == nil {
			y, ticks = s.core.LineScale(rng, hasRange, thVals, o.FormatValue)
		} else {
			areaGeometry = s.core.AreaGeometry(chartcore.AreaMode(areaOptions.Mode))
			if !areaGeometry.Valid {
				ui.Text(c, i18n.Text(c, "areaInvalidData", nil)).FontSize(t.Typography.Caption).TextColor(t.Status.Danger.Text).Height(o.Height)
				return
			}
			y, ticks = areaGeometry.Scale(chartcore.AreaMode(areaOptions.Mode), rng, hasRange, thVals, o.FormatValue)
		}
		xs, xRegular := s.core.XPositions()
		plotW := axisFit.estimatedWidth(c, root, false)
		xTicks, xUITicks, xWidths, xMaxW := axisFit.fitTrendX(c, s, s.core.PointsRev(), points, xs, xRegular, plotW)
		footer, hasMarks := s.core.FooterStatus(areaOptions != nil && areaOptions.Mode == AreaNormalized)
		axisFontSize, axisColor := t.Typography.Micro, t.Chart.Axis
		label := func(_ chart.Side, tick chart.Tick) {
			ui.Text(c, tick.Label).NoWrap().FontSize(axisFontSize).TextColor(axisColor).FontFeatures("tnum")
		}
		if o.Description == "" && !o.Disabled {
			o.Description = i18n.Text(c, "lineInspectHelp", nil)
		}
		thresholds := thScratch.filter(o.Thresholds, y, format, t)
		var thresholdsBelow bool
		showKeys := false
		c.Key("plot")
		chart.Plot(c, chart.Axes{Left: axisFit.cachedUITicks(ticks), Bottom: xUITicks, Label: label}, func(area ui.Element) {
			area.Key("line-plot").Role(ui.RoleGroup).Label(o.Label).Description(o.Description).Disabled(o.Disabled)
			describe := func(i int) string {
				if areaGeometry != nil {
					return chartcore.FormatCompositionReading(&s.core, areaGeometry, i, format, o.Unit, trendLocale(c))
				}
				return chartcore.FormatLineReading(&s.core, i, format, o.Unit, i18n.Text(c, "lineMissing", nil))
			}
			activated = areaSelect(c, area, s, xs, describe, areaGeometry == nil, o.OnActivate != nil)
			showKeys = !area.IsDisabled() && area.FocusVisible()
			paint := ui.Local(area, "mila.line.paint", func() lineChartPaint { return lineChartPaint{} })
			guard, still := bindPlotMotion(c, area)
			plotReduced := motion.Reduced(c, o.ReduceMotion) || still || !hasMarks
			paint.prepare(c.Now(), s, xs, y, plotReduced, areaGeometry)
			selected := s.core.SelectedIndex()
			for k, series := range seriesList {
				paint.core.Series[k].Hidden = s.core.SeriesHidden(series.ID)
				vis := &paint.visuals[k]
				vis.color = s.lineColor(t, k)
				if areaOptions != nil || selected >= 0 {
					vis.tone = chartDataTone(t, vis.color)
				}
			}
			services := c.Services()
			winW, _ := c.Size()
			baselineColor, gridColor := t.Chart.Baseline, t.Chart.Grid
			cursorColor, canvasColor := t.Chart.Cursor, t.Surface.Canvas
			black := t.Traits.FlatRestingSurfaces
			drawZero := y.Lo <= 0 && y.Hi >= 0
			zeroAt := float32(0)
			if drawZero {
				zeroAt = y.At(0)
			}
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				if !guard.active(c, r, p.Visible()) {
					paint.core.StopMotion()
					if !paintutil.VisibleOverlap(uiRect(chartcore.LineMarkerBounds(coreRect(r))), p.Visible()) {
						return
					}
				}
				if !c.WindowHidden() && paintutil.VisibleOverlap(r, p.Visible()) &&
					axisFit.observePlotWidth(r, winW, false, xTicks, func(w float32) []chartcore.Tick {
						return chartcore.SelectTrendXTicks(points, xs, xWidths, xMaxW, xRegular, w)
					}) {
					services.Invalidate()
				}
				drawAxisGridH(p, r, ticks, baselineColor, gridColor)
				var crosshairThresholds []trendThreshold
				if selected >= 0 && !thresholdsBelow && len(thresholds) > 0 {
					crosshairThresholds = thresholds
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
					paint.draw(p, interactivePace, r, o, areaOptions, highlighted, selected, cursorColor, canvasColor, baselineColor, black, drawZero, zeroAt, crosshairThresholds)
				})
				paint.drawMarkers(p, r, o, highlighted, selected, canvasColor, black)
			})
			strip, below := placeThresholds(c, thScratch, thresholds, y, t)
			thresholdsBelow = below
			if selected >= 0 && selected < len(points) {
				reverseStack := areaGeometry != nil && areaGeometry.Mode != chartcore.AreaOverlay
				readout := newChartReadout(c, s, areaGeometry, selected, format, reverseStack)
				plotBounds := area.LayoutBounds()
				c.Key("shared-readout")
				if plotBounds.W > 0 && plotBounds.H > 0 {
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
					layer := ui.Box(c).Absolute().Fill().Clip().ZIndex(2)
					layer.Children(func() {
						panel := ui.Scroll(c).Absolute().Left(pos.X).Top(pos.Y).Width(pos.W).MaxHeight(avail.H).MinWidth(0)
						readout.render(c, panel)
					})
				} else {
					// Fallback before the plot has measured layout bounds.
					x := xs[selected]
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
