package chart

import (
	"fmt"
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
	t := theme.TokensFor(c.Theme())
	before := s.SelectedID()
	activated := ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled)
	root.Children(func() {
		hasData := len(s.data.Points) > 0 && len(s.data.Series) > 0
		highlighted := ""
		if hasData {
			highlighted = chartHeader(c, s, o.Label, o.Unit, o.HideLegend, o.Disabled)
		} else if o.Label != "" || o.Unit != "" {
			chartHeader(c, s, o.Label, o.Unit, true, o.Disabled)
		}
		chartStatus(c, t, o.Loading, o.Error)
		positions := ui.Local(root, "line-x-positions", func() []float32 { return nil })
		if o.Range != nil && (!lineFinite(o.Range.Min) || !lineFinite(o.Range.Max) || o.Range.Max <= o.Range.Min || !lineFinite(o.Range.Max-o.Range.Min) || math.Abs(o.Range.Min) > math.MaxFloat64/8 || math.Abs(o.Range.Max) > math.MaxFloat64/8) {
			*positions = nil
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(theme.FontCaption).TextColor(t.Status.Danger.Text)
			return
		}
		if !hasData {
			*positions = nil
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
				*positions = nil
				ui.Text(c, i18n.Text(c, "areaInvalidData", nil)).FontSize(theme.FontCaption).TextColor(t.Status.Danger.Text).Height(o.Height)
				return
			}
			y, ticks = areaGeometry.scale(s, *areaOptions)
		}
		xs := lineXPositions(positions, s.data.Points)
		footer, hasMarks := trendFooter(s, areaOptions)
		xTicks := lineXTicks(s.data.Points, xs)
		label := func(_ chart.Side, tick chart.Tick) {
			ui.Text(c, tick.Label).NoWrap().FontSize(11).TextColor(t.Chart.Axis).FontFeatures("tnum")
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
			reduced := o.ReduceMotion || c.Preferences().ReduceMotion || still || !hasMarks
			paint.prepare(c.Now(), s, xs, y, reduced, areaGeometry)
			for k, series := range s.data.Series {
				v := paint.series[k]
				v.color, v.hidden = s.lineColor(t, series), s.hidden[series.ID]
				if areaOptions != nil || s.selected >= 0 {
					v.tone = chartDataTone(t, v.color)
				}
			}
			selected := s.selected
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				if !guard.active(c, r, p.Visible()) {
					paint.started = time.Time{}
					if !paintutil.VisibleOverlap(lineMarkerBounds(r), p.Visible()) {
						return
					}
				}
				drawAxisGridH(p, r, ticks, t)
				p.Clip(r, 0, func() {
					for _, threshold := range thresholds {
						yy := chart.Y(r, y.At(threshold.value))
						drawDashedHLine(p, r.X, r.X+r.W, yy, 1.25, 5, 4, threshold.rule)
					}
					paint.draw(p, r, o, areaOptions, highlighted, selected, t)
				})
				paint.drawMarkers(p, r, o, highlighted, selected, t)
			})
			strip, below := placeThresholds(c, thresholds, y, t)
			thresholdsBelow = below
			if s.selected >= 0 && s.selected < len(s.data.Points) {
				readout := newChartReadout(c, s, areaGeometry, s.selected, format, nil)
				// The spacer yields to the panel as the plot narrows. Both
				// dimensions resolve against this frame's actual plot.
				x := xs[s.selected]
				c.Key("shared-readout")
				layer := ui.Row(c).Absolute().Fill().Clip().Padding(trendReadoutInset, trendReadoutInset+strip, trendReadoutInset, trendReadoutInset).ZIndex(2).AlignItems(ui.Start)
				fromRight := x >= .5
				if fromRight != (c.Direction() == ui.RightToLeft) {
					layer.Reverse()
				}
				if fromRight {
					x = 1 - x
				}
				layer.Children(func() {
					spacer := ui.Box(c).WidthPercent(100 * (x + .028)).MinWidth(0).Shrink(1)
					if strip > 0 {
						// Selection X is relative to the whole plot, even when the
						// panel must stop short of the threshold column.
						distance := (x + .028) * (area.LayoutBounds().W - 2*trendReadoutInset)
						if fromRight {
							distance -= strip
						}
						spacer.Width(max(0, distance))
					}
					panel := ui.Scroll(c).Width(readout.preferredWidth).MaxWidthPercent(100).MinWidth(0).MaxHeightPercent(100).Shrink(0)
					readout.render(c, panel)
				})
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
			ui.Text(c, message).FontSize(theme.FontCaption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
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
	for _, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		visible = true
		for _, v := range series.Values {
			if !math.IsNaN(v) {
				if area != nil && area.Mode == AreaNormalized {
					return "areaNormalizedHelp", true
				}
				return "lineInspectHelp", true
			}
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

func lineXPositions(positions *[]float32, points []LineChartPoint) []float32 {
	xs := resizeSamples(*positions, len(points))
	*positions = xs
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
	lo, hi, known := 0.0, 0.0, false
	include := func(v float64) {
		if !lineFinite(v) {
			return
		}
		if !known {
			lo, hi, known = v, v, true
		} else {
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	for _, series := range s.data.Series {
		for _, v := range series.Values {
			include(v)
		}
	}
	for _, threshold := range o.Thresholds {
		if math.Abs(threshold.Value) <= math.MaxFloat64/8 {
			include(threshold.Value)
		}
	}
	if !known {
		lo, hi = 0, 1
	} else if lo == hi {
		pad := max(1, math.Abs(lo)*.1)
		lo, hi = lo-pad, hi+pad
	} else {
		pad := (hi - lo) * .12
		lo, hi = lo-pad, hi+pad
	}

	if o.Range != nil {
		lo, hi = o.Range.Min, o.Range.Max
	}
	y := chart.NewLinear(lo, hi)
	// Native nice scales and round ticks use decimal reciprocals. Keep
	// subnormal domains in their original scale and label the endpoints.
	const minTickSpan = 4 * 0x1p-1022
	if o.Range == nil && hi-lo >= minTickSpan {
		y = y.Nice(4)
	}
	y.Format = axisTickFormatter(y, o.FormatValue)
	if y.Hi-y.Lo >= minTickSpan {
		if ticks := y.Ticks(4); len(ticks) != 0 {
			return y, ticks
		}
	}
	format := y.Format
	if format == nil {
		format = lineFormatValue
	}
	return y, []chart.Tick{
		{At: 0, Value: y.Lo, Label: format(y.Lo)},
		{At: 1, Value: y.Hi, Label: format(y.Hi)},
	}
}

func lineXTicks(points []LineChartPoint, xs []float32) []chart.Tick {
	ticks := []chart.Tick{{At: xs[0], Label: points[0].Label}}
	last := xs[0]
	for i := 1; i < len(points)-1; i++ {
		if xs[i]-last >= .22 && xs[len(xs)-1]-xs[i] >= .18 {
			ticks = append(ticks, chart.Tick{At: xs[i], Label: points[i].Label})
			last = xs[i]
		}
	}
	if len(points) > 1 {
		ticks = append(ticks, chart.Tick{At: xs[len(xs)-1], Label: points[len(points)-1].Label})
	}
	return ticks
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
			value = format(v) + " " + unit
		}
		fmt.Fprintf(&out, ", %s: %s", series.Label, value)
	}
	return out.String()
}
