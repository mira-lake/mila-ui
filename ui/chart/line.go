package chart

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// LineChartRange is an explicit finite increasing Y domain.
type LineChartRange struct{ Min, Max float64 }

// LineChartThreshold defines a chart model or configuration value.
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

func trendChart(c *ui.Context, s *LineChartState, o LineChartOptions, areaOptions *AreaChartOptions) ui.Element {
	if !s.ready {
		s.selected, s.ready = -1, true
	}
	if o.Height <= 0 {
		o.Height = 240
	}
	format := o.FormatValue
	if format == nil {
		format = lineFormatValue
	}
	t := c.Theme()
	before := s.SelectedID()
	activated := ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled).Children(func() {
		hasData := len(s.data.Points) > 0 && len(s.data.Series) > 0
		highlighted := ""
		if hasData {
			highlighted = chartHeader(c, s, o.Label, o.Unit, o.HideLegend, o.Disabled)
		} else if o.Label != "" || o.Unit != "" {
			chartHeader(c, s, o.Label, o.Unit, true, o.Disabled)
		}
		if o.Loading {
			ui.Text(c, i18n.Text(c, "lineLoading", nil)).FontSize(theme.FontCaption).TextColor(t.TextMuted)
		}
		if o.Error != "" {
			ui.Text(c, o.Error).FontSize(theme.FontCaption).TextColor(t.Danger).Selectable()
		}
		if o.Range != nil && (!lineFinite(o.Range.Min) || !lineFinite(o.Range.Max) || o.Range.Max <= o.Range.Min || !lineFinite(o.Range.Max-o.Range.Min) || math.Abs(o.Range.Min) > math.MaxFloat64/8 || math.Abs(o.Range.Max) > math.MaxFloat64/8) {
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(theme.FontCaption).TextColor(t.Danger)
			return
		}
		if !hasData {
			if !o.Loading && o.Error == "" {
				ui.Box(c).FillWidth().Height(o.Height).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.Text(c, "lineEmpty", nil)).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				})
			}
			return
		}
		xs := lineXPositions(s.data.Points)
		var y chart.Linear
		var ticks []chart.Tick
		var areaGeometry *areaChartGeometry
		if areaOptions == nil {
			y, ticks = s.lineScale(o)
		} else {
			areaGeometry = s.areaGeometry(areaOptions.Mode)
			if !areaGeometry.valid {
				ui.Text(c, i18n.Text(c, "areaInvalidData", nil)).FontSize(theme.FontCaption).TextColor(t.Danger).Height(o.Height)
				return
			}
			y, ticks = areaGeometry.scale(s, *areaOptions)
		}
		footer, hasMarks := trendFooter(s, areaOptions)
		xTicks := lineXTicks(s.data.Points, xs)
		label := func(_ chart.Side, tick chart.Tick) {
			ui.Text(c, tick.Label).NoWrap().FontSize(11).TextColor(t.TextMuted.Alpha(.85)).FontFeatures("tnum")
		}
		if o.Description == "" && !o.Disabled {
			o.Description = i18n.Text(c, "lineInspectHelp", nil)
		}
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
			clicked := false
			if !o.Disabled {
				showKeys = area.FocusVisible()
				if areaGeometry == nil {
					clicked = area.Clicked()
					// A fast click can put both edges in one build. Use
					// the press record even after Pressed becomes false.
					if clicked && area.PressedInside() {
						width := area.LayoutBounds().W
						if x, _, over := area.PointerPosition(); over && width > 0 {
							s.selected = chart.Nearest(xs, x/width)
						}
					}
				}
				areaSelect(c, area, &s.selected, xs, describe)
			} else if s.selected >= 0 && s.selected < len(xs) {
				area.Value(describe(s.selected))
			}
			if o.OnActivate != nil && !o.Disabled && s.SelectedID() != "" &&
				(clicked || (areaGeometry != nil && area.Clicked()) || area.Shortcut(0, ui.KeyEnter)) {
				activated = s.SelectedID()
			}
			paint := ui.Local(area, "mila.line.paint", func() lineChartPaint { return lineChartPaint{} })
			reduced := o.ReduceMotion || c.Preferences().ReduceMotion || (areaOptions == nil && !hasMarks)
			paint.prepare(c.Now(), s, xs, y, reduced, areaGeometry)
			for k, series := range s.data.Series {
				paint.series[k].color, paint.series[k].hidden = s.lineColor(t, series), s.hidden[series.ID]
			}
			selected := s.selected
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				drawAxisGridH(p, r, ticks, t)
				p.Clip(r, 0, func() {
					for _, threshold := range o.Thresholds {
						if !lineFinite(threshold.Value) || threshold.Value < y.Lo || threshold.Value > y.Hi {
							continue
						}
						color := threshold.Color
						if color == (ui.Color{}) {
							color = t.Warning
						}
						yy := chart.Y(r, y.At(threshold.Value))
						drawDashedHLine(p, r.X, r.X+r.W, yy, 1.25, 5, 4, color.Alpha(.8))
					}
					paint.draw(p, r, o, areaOptions, highlighted, selected, reduced, t)
				})
				paint.drawMarkers(p, r, o, highlighted, selected, reduced, t)
			})
			for i, threshold := range o.Thresholds {
				if !lineFinite(threshold.Value) || threshold.Value < y.Lo || threshold.Value > y.Hi {
					continue
				}
				color := threshold.Color
				if color == (ui.Color{}) {
					color = t.Warning
				}
				c.Key(fmt.Sprintf("threshold-%d", i))
				chart.Anchor(c, .99, y.At(threshold.Value), ui.End, ui.End, func() {
					ui.Text(c, threshold.Label+" · "+format(threshold.Value)).
						NoWrap().
						FontSize(10.5).
						FontWeight(500).
						FontFeatures("tnum").
						TextColor(color).
						Background(theme.OverlaySurfaceColor(t).Alpha(.92)).
						Border(1, color.Alpha(.35)).
						Radius(4).
						Padding(2, 6)
				}).IgnoreInput(true)
			}
			if s.selected >= 0 && s.selected < len(s.data.Points) {
				// The spacer yields to the panel as the plot narrows. Both
				// dimensions resolve against this frame's actual plot.
				x := xs[s.selected]
				c.Key("shared-readout")
				layer := ui.Row(c).Absolute().Fill().Clip().Padding(4).ZIndex(2).AlignItems(ui.Start)
				if (x >= .5) != (c.Direction() == ui.RightToLeft) {
					layer.Reverse()
				}
				if x >= .5 {
					x = 1 - x
				}
				layer.Children(func() {
					ui.Box(c).WidthPercent(100 * (x + .028)).MinWidth(0).Shrink(1)
					panel := ui.Scroll(c).Width(184).MaxWidthPercent(100).MinWidth(0).MaxHeightPercent(100).Shrink(0)
					buildChartReadout(c, panel, s, areaGeometry, s.selected, format, nil)
				})
			}
		}).Height(o.Height).FillWidth().MinWidth(0).Padding(8, 14, 6, 4).GapX(10).GapY(8)
		if !hasMarks || showKeys {
			message := i18n.Text(c, footer, nil)
			if showKeys && footer != "lineInspectHelp" {
				message += " " + i18n.Text(c, "lineInspectHelp", nil)
			}
			ui.Text(c, message).FontSize(theme.FontCaption).TextColor(t.TextMuted).AlignSelf(ui.Center)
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

func lineFormatValue(v float64) string { return fmt.Sprintf("%g", v) }

func (s *LineChartState) lineColor(t *ui.Theme, series LineChartSeries) ui.Color {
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
	y.Format = o.FormatValue
	// Fixed decimals at extreme magnitudes can consume the entire plot.
	if y.Format == nil && (y.Hi-y.Lo < 1e-6 || max(math.Abs(y.Lo), math.Abs(y.Hi)) >= 1e12) {
		y.Format = lineFormatValue
	}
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
