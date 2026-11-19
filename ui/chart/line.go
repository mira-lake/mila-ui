package chart

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strings"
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

// LineChart composes MyGo Plot, Line, Select and native legend buttons. The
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
		format = func(v float64) string { return fmt.Sprintf("%g", v) }
	}
	t := c.Theme()
	before := s.SelectedID()
	activated := ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Disabled(o.Disabled).Children(func() {
		if o.Label != "" {
			ui.Text(c, o.Label).FontSize(theme.FontBody).FontWeight(600)
		}
		if o.Loading {
			ui.Text(c, i18n.Text(c, "lineLoading", nil)).TextColor(t.TextMuted)
		}
		if o.Error != "" {
			ui.Text(c, o.Error).TextColor(t.Danger).Selectable()
		}
		if o.Range != nil && (!lineFinite(o.Range.Min) || !lineFinite(o.Range.Max) || o.Range.Max <= o.Range.Min || !lineFinite(o.Range.Max-o.Range.Min) || math.Abs(o.Range.Min) > math.MaxFloat64/8 || math.Abs(o.Range.Max) > math.MaxFloat64/8) {
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).TextColor(t.Danger)
			return
		}
		if len(s.data.Points) == 0 || len(s.data.Series) == 0 {
			if !o.Loading && o.Error == "" {
				ui.Text(c, i18n.Text(c, "lineEmpty", nil)).TextColor(t.TextMuted).Height(o.Height).AlignSelf(ui.Center)
			}
			return
		}
		highlighted := chartLegend(c, s, o)
		if o.Unit != "" {
			ui.Text(c, o.Unit).FontSize(theme.FontCaption).TextColor(t.TextMuted)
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
				ui.Text(c, i18n.Text(c, "areaInvalidData", nil)).TextColor(t.Danger).Height(o.Height)
				return
			}
			y, ticks = areaGeometry.scale(s, *areaOptions)
		}
		xTicks := lineXTicks(s.data.Points, xs)
		label := func(_ chart.Side, tick chart.Tick) {
			ui.Text(c, tick.Label).NoWrap().FontSize(11).TextColor(t.TextMuted)
		}
		c.Key("plot")
		chart.Plot(c, chart.Axes{Left: ticks, Bottom: xTicks, Label: label}, func(area ui.Element) {
			area.Key("line-plot").Role(ui.RoleGroup).Label(o.Label).Description(o.Description).Disabled(o.Disabled)
			if !o.Disabled {
				describe := func(i int) string {
					if areaGeometry != nil {
						return areaReading(c, s, areaGeometry, i, format, o.Unit)
					}
					return s.lineReading(c, i, format, o.Unit)
				}
				if areaGeometry != nil {
					areaSelect(c, area, &s.selected, xs, describe)
				} else {
					chart.Select(c, area, &s.selected, xs, describe)
				}
			}
			if o.OnActivate != nil && !o.Disabled && s.SelectedID() != "" && (area.Clicked() || area.Shortcut(0, ui.KeyEnter)) {
				activated = s.SelectedID()
			}
			paint := ui.Local(area, "mila.line.paint", func() lineChartPaint { return lineChartPaint{} })
			reduced := o.ReduceMotion || c.Preferences().ReduceMotion
			paint.prepare(c.Now(), s, xs, y, reduced, areaGeometry)
			for k, series := range s.data.Series {
				paint.series[k].color, paint.series[k].hidden = s.lineColor(t, series), s.hidden[series.ID]
			}
			selected := s.selected
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				for _, tick := range ticks {
					p.Line(r.X, chart.Y(r, tick.At), r.X+r.W, chart.Y(r, tick.At), 1, t.Border.Alpha(.5))
				}
				p.Clip(r, 0, func() {
					for _, threshold := range o.Thresholds {
						if !lineFinite(threshold.Value) || math.Abs(threshold.Value) > math.MaxFloat64/8 {
							continue
						}
						color := threshold.Color
						if color == (ui.Color{}) {
							color = t.Warning
						}
						yy := chart.Y(r, y.At(threshold.Value))
						for xx := r.X; xx < r.X+r.W; xx += 9 {
							p.Line(xx, yy, min(xx+5, r.X+r.W), yy, 1, color)
						}
					}
					paint.draw(p, r, o, areaOptions, highlighted, selected, reduced, t)
				})
			})
			for i, threshold := range o.Thresholds {
				if !lineFinite(threshold.Value) || y.At(threshold.Value) < 0 || y.At(threshold.Value) > 1 {
					continue
				}
				c.Key(fmt.Sprintf("threshold-%d", i))
				chart.Anchor(c, 1, y.At(threshold.Value), ui.End, ui.End, func() {
					ui.Text(c, threshold.Label+" · "+format(threshold.Value)).NoWrap().FontSize(11).TextColor(t.TextMuted).Background(t.Background).Padding(2, 4)
				})
			}
			if s.selected >= 0 && s.selected < len(s.data.Points) {
				// Native plot anchoring keeps one shared readout inside the plot.
				// It ignores pointer input so it cannot steal the plot's hover.
				width := min(float32(208), max(float32(100), area.Bounds().W-16))
				edge := min(float32(.5), (width/2+8)/max(float32(1), area.Bounds().W))
				x := max(edge, min(1-edge, xs[s.selected]))
				c.Key("shared-readout")
				chart.Anchor(c, x, .96, ui.Center, ui.Start, func() {
					chartReadout(c, s, areaGeometry, s.selected, format, width, nil)
				}).IgnoreInput(true).ZIndex(2)
			}

		}).Height(o.Height).FillWidth().MinWidth(0).Padding(8, 28, 12, 8).GapX(10).GapY(12)
		// A stable footer keeps selection and tooltip size out of plot layout.
		footer := "lineInspectHelp"
		if areaOptions != nil && areaOptions.Mode == AreaNormalized {
			footer = "areaNormalizedHelp"
		}
		visible, known := false, false
		for _, series := range s.data.Series {
			if s.hidden[series.ID] {
				continue
			}
			visible = true
			for _, v := range series.Values {
				if !math.IsNaN(v) {
					known = true
					break
				}
			}
		}
		if !visible {
			footer = "lineAllHidden"
		} else if !known {
			footer = "lineAllMissing"
		}
		ui.Text(c, i18n.Text(c, footer, nil)).FontSize(theme.FontCaption).TextColor(t.TextMuted).MinHeight(32)

	})
	if before != s.SelectedID() && o.OnInspect != nil {
		o.OnInspect(s.SelectedID())
	}
	if activated != "" {
		o.OnActivate(activated)
	}
	return root
}

func lineFinite(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

func (s *LineChartState) lineColor(t *ui.Theme, series LineChartSeries) ui.Color {
	if series.Color != (ui.Color{}) {
		return series.Color
	}
	ink := t.Accent
	if t.Dark {
		ink = t.Focus
	}
	colors := [...]ui.Color{ink, t.Success, theme.Colors(t.Dark).Brand, t.Warning, t.Danger}
	return colors[s.colors[series.ID]%len(colors)]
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
	if o.Range == nil {
		y = y.Nice(4)
	}
	if o.FormatValue != nil {
		y.Format = o.FormatValue
	}
	return y, y.Ticks(4)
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
