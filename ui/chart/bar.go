package chart

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarChartMode defines a chart model or configuration value.
type BarChartMode uint8

const (
	BarGrouped BarChartMode = iota
	BarStacked
	BarNormalized
)

// BarChartOptions configures chart presentation and caller callbacks.
type BarChartOptions struct {
	Label, Description, Unit           string
	Height                             float32
	Mode                               BarChartMode
	Horizontal                         bool
	HideLegend, Disabled, ReduceMotion bool
	Loading                            bool
	Error                              string
	Range                              *LineChartRange // Overrides the axis of grouped and stacked bars.
	NegativeColor                      ui.Color
	FormatValue                        func(float64) string
	OnInspect, OnActivate              func(categoryID string)
}

// BarChart composes native Plot/Band/Rect marks and trend legend/readouts.
// Inspection uses native focus/shortcuts and nearest-category lookup along the
// category axis. No sampling job is started.
func BarChart(c *ui.Context, state *BarChartState, o BarChartOptions) ui.Element {
	s := &state.trend
	if !s.ready {
		s.ready = true
		s.selected = -1
	}
	if o.Height <= 0 {
		o.Height = 250
	}
	if o.Mode == BarNormalized {
		o.Range = nil
	}
	format := o.FormatValue
	if format == nil {
		format = func(v float64) string { return fmt.Sprintf("%g", v) }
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
		if !hasData {
			if !o.Loading && o.Error == "" {
				ui.Box(c).FillWidth().Height(o.Height).Justify(ui.Center).AlignItems(ui.Center).Children(func() {
					ui.Text(c, i18n.Text(c, "lineEmpty", nil)).FontSize(theme.FontCaption).TextColor(t.TextMuted)
				})
			}
			return
		}
		if o.Range != nil && (!lineFinite(o.Range.Min) || !lineFinite(o.Range.Max) || o.Range.Min >= o.Range.Max || !lineFinite(o.Range.Max-o.Range.Min) || math.Abs(o.Range.Min) > math.MaxFloat64/8 || math.Abs(o.Range.Max) > math.MaxFloat64/8) {
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(theme.FontCaption).TextColor(t.Danger).Height(o.Height)
			return
		}
		g := state.barGeometry(o.Mode)
		if !g.valid || (o.Mode == BarNormalized && len(state.targets) > 0) {
			ui.Text(c, i18n.Text(c, "barInvalidData", nil)).FontSize(theme.FontCaption).TextColor(t.Danger).Height(o.Height)
			return
		}
		value, ticks := state.barScale(g, o)
		labels := make([]string, len(s.data.Points))
		xs := make([]float32, len(labels))
		for i, p := range s.data.Points {
			labels[i] = p.Label
		}
		band := chart.NewBand(labels...).Padding(.3, .18)
		categoryTicks := band.Ticks()
		for i := range xs {
			xs[i] = band.At(i)
		}
		if o.Horizontal {
			for i := range categoryTicks {
				categoryTicks[i].At = 1 - categoryTicks[i].At
			}
		}
		if !o.Horizontal && len(categoryTicks) > 5 {
			sparse := []chart.Tick{}
			for i, tick := range categoryTicks {
				if i == 0 || i == len(categoryTicks)-1 || i%max(1, (len(categoryTicks)+3)/4) == 0 {
					sparse = append(sparse, tick)
				}
			}
			categoryTicks = sparse
		}
		axis := chart.Axes{Left: ticks, Bottom: categoryTicks}
		if o.Horizontal {
			labels := ticks
			if len(ticks) > 5 {
				labels = nil
				for i, tick := range ticks {
					if i == 0 || i == len(ticks)-1 || i%max(1, (len(ticks)+3)/4) == 0 {
						labels = append(labels, tick)
					}
				}
			}
			axis = chart.Axes{Left: categoryTicks, Bottom: labels}
		}
		axis.Label = func(side chart.Side, tick chart.Tick) {
			text := ui.Text(c, tick.Label).NoWrap().FontSize(11).TextColor(t.TextMuted.Alpha(.85)).FontFeatures("tnum")
			if o.Horizontal && side == chart.Left {
				text.MaxWidth(88).SingleLine()
			}
		}
		c.Key("plot")
		chart.Plot(c, axis, func(area ui.Element) {
			area.Key("bar-plot").Role(ui.RoleGroup).Label(o.Label).Description(o.Description).Disabled(o.Disabled).Clip()
			reading := func(i int) string {
				text := barReading(c, s, g, i, format, o.Unit)
				if target, ok := state.targets[s.data.Points[i].ID]; ok {
					text += ", " + barTargetLabel(c, target) + ": " + format(target.Value) + " " + o.Unit
				}
				return text
			}
			if !o.Disabled {
				activated = barSelect(c, area, state, xs, reading, o.Horizontal, o.OnActivate != nil)
			}
			selected := s.selected
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				if o.Horizontal {
					drawAxisGridV(p, r, ticks, t)
				} else {
					drawAxisGridH(p, r, ticks, t)
				}
				if value.Lo < 0 && value.Hi > 0 {
					if o.Horizontal {
						x := chart.X(r, value.At(0))
						p.Line(x, r.Y, x, r.Y+r.H, 1, t.TextMuted.Alpha(.55))
					} else {
						y := chart.Y(r, value.At(0))
						p.Line(r.X, y, r.X+r.W, y, 1, t.TextMuted.Alpha(.55))
					}
				}
				// Subtle hover/focus highlight band behind the inspected category.
				if selected >= 0 && selected < len(s.data.Points) {
					cat := band.Band(selected)
					pad := (cat.Hi - cat.Lo) * .16
					bandAlpha := float32(.045)
					if t.Dark {
						bandAlpha = .065
					}
					if o.Horizontal {
						y0 := chart.Y(r, min(1, 1-cat.Lo+pad))
						y1 := chart.Y(r, max(0, 1-cat.Hi-pad))
						p.Fill(ui.Rect{X: r.X, Y: y0, W: r.W, H: max(0, y1-y0)}, t.Text.Alpha(bandAlpha), 6)
					} else {
						x0 := chart.X(r, max(0, cat.Lo-pad))
						x1 := chart.X(r, min(1, cat.Hi+pad))
						p.Fill(ui.Rect{X: x0, Y: r.Y, W: max(0, x1-x0), H: r.H}, t.Text.Alpha(bandAlpha), 6)
					}
				}
			})
			visible := 0
			for _, series := range s.data.Series {
				if !s.hidden[series.ID] {
					visible++
				}
			}
			// Precompute outermost stacked segment index per category for directional outer caps.
			var topPos, botNeg []int
			if o.Mode != BarGrouped {
				topPos = make([]int, len(s.data.Points))
				botNeg = make([]int, len(s.data.Points))
				for i := range s.data.Points {
					topPos[i], botNeg[i] = -1, -1
					for k, series := range s.data.Series {
						if s.hidden[series.ID] {
							continue
						}
						lo, hi := g.low[k][i], g.high[k][i]
						if !lineFinite(lo) || !lineFinite(hi) || hi == lo {
							continue
						}
						if series.Values[i] > 0 {
							topPos[i] = k
						} else if series.Values[i] < 0 {
							botNeg[i] = k
						}
					}
				}
			}
			slot := 0
			for k, series := range s.data.Series {
				if s.hidden[series.ID] {
					continue
				}
				for i, p := range s.data.Points {
					lo, hi := g.low[k][i], g.high[k][i]
					if !lineFinite(lo) || !lineFinite(hi) || (series.Values[i] == 0 && (value.At(0) < 0 || value.At(0) > 1)) {
						continue
					}
					category := band.Band(i)
					if o.Mode == BarGrouped && visible > 1 {
						width := (category.Hi - category.Lo) / float32(visible)
						gap := .06 * width
						category = chart.Span{Lo: category.Lo + float32(slot)*width + gap, Hi: category.Lo + float32(slot+1)*width - gap}
					}
					numeric := value.Span(lo, hi)
					// Clip numeric geometry before construction; inspection keeps raw values.
					numeric.Lo = max(0, min(1, numeric.Lo))
					numeric.Hi = max(0, min(1, numeric.Hi))
					x, y := category, numeric
					if o.Horizontal {
						x, y = numeric, chart.Span{Lo: 1 - category.Hi, Hi: 1 - category.Lo}
					}
					color := s.lineColor(t, series)
					if series.Values[i] < 0 && o.NegativeColor != (ui.Color{}) {
						color = o.NegativeColor
					}
					factor := float32(1)
					if highlighted != "" && highlighted != series.ID {
						factor *= .22
					}
					if selected >= 0 && selected != i {
						factor *= .76
					}
					color = color.Alpha(factor)
					c.Key(struct{ Category, Series string }{p.ID, series.ID})
					mark := chart.Rect(c, x, y).Background(color).Label(p.Label + ", " + series.Label + ": " + format(series.Values[i]))
					const barRadius = float32(4)
					if series.Values[i] != 0 {
						roundPos := o.Mode == BarGrouped || (topPos != nil && topPos[i] == k)
						roundNeg := o.Mode == BarGrouped || (botNeg != nil && botNeg[i] == k)
						if series.Values[i] > 0 && roundPos {
							if o.Horizontal {
								mark.Radius(0, barRadius, barRadius, 0)
							} else {
								mark.Radius(barRadius, barRadius, 0, 0)
							}
						} else if series.Values[i] < 0 && roundNeg {
							if o.Horizontal {
								mark.Radius(barRadius, 0, 0, barRadius)
							} else {
								mark.Radius(0, 0, barRadius, barRadius)
							}
						}
					}
					if !o.ReduceMotion {
						mark.Transition(ui.ElementTransition{Duration: 280 * time.Millisecond})
					}
					if hi == lo && series.Values[i] == 0 {
						// A baseline hairline reports true zero without inventing height.
						if o.Horizontal {
							mark.Width(1).Margin(0, 0, 0, -.5)
						} else {
							mark.Height(1).Margin(-.5, 0, 0, 0)
						}
					}
				}
				slot++
			}
			for i, point := range s.data.Points {
				target, ok := state.targets[point.ID]
				if !ok {
					continue
				}
				at := value.At(target.Value)
				if at < 0 || at > 1 {
					continue
				}
				category := band.Band(i)
				c.Key("target-" + point.ID)
				var mark ui.Element
				if o.Horizontal {
					mark = chart.Rect(c, chart.Span{Lo: at, Hi: at}, chart.Span{Lo: 1 - category.Hi, Hi: 1 - category.Lo}).Width(2.5).Margin(0, 0, 0, -1.25).Radius(1.25)
				} else {
					mark = chart.Rect(c, category, chart.Span{Lo: at, Hi: at}).Height(2.5).Margin(-1.25, 0, 0, 0).Radius(1.25)
				}
				mark.Background(t.Warning).Label(barTargetLabel(c, target) + ": " + format(target.Value))
				if !o.ReduceMotion {
					mark.Transition(ui.ElementTransition{Duration: 280 * time.Millisecond})
				}
			}
			if s.selected >= 0 && s.selected < len(s.data.Points) {
				plotW := area.Bounds().W
				width := chartReadoutWidth(plotW)
				var x, y float32 = .5, .96
				var hAlign, vAlign ui.Align = ui.Center, ui.Start
				if o.Horizontal {
					x, hAlign = .98, ui.End
					if xs[s.selected] < .5 {
						y, vAlign = .04, ui.End
					}
				} else {
					cat := band.Band(s.selected)
					refX := cat.Hi
					if xs[s.selected] >= .50 {
						refX = cat.Lo
					}
					x, hAlign = chartReadoutAnchorX(plotW, refX, width)
				}
				c.Key("shared-readout")
				chart.Anchor(c, x, y, hAlign, vAlign, func() {
					barReadout(c, s, g, s.selected, format, width, func() {
						if target, ok := state.targets[s.SelectedID()]; ok {
							chartReadoutRow(c, t.Warning, barTargetLabel(c, target), format(target.Value), true, false)
						}
					})
				}).IgnoreInput(true).ZIndex(2)
			}
		}).Height(o.Height).FillWidth().MinWidth(0).Padding(8, 14, 6, 4).GapX(10).GapY(8)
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
			ui.Text(c, i18n.Text(c, "lineAllHidden", nil)).FontSize(theme.FontCaption).TextColor(t.TextMuted).AlignSelf(ui.Center)
		} else if !known {
			ui.Text(c, i18n.Text(c, "lineAllMissing", nil)).FontSize(theme.FontCaption).TextColor(t.TextMuted).AlignSelf(ui.Center)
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

func barTargetLabel(c *ui.Context, t BarChartTarget) string {
	if t.Label != "" {
		return t.Label
	}
	return i18n.Text(c, "barTarget", nil)
}

type barSelection struct {
	owner        *BarChartState
	pointerOwned bool
	known        bool
	x, y         float32
}

// Reuse native focus/commands and nearest-point lookup for either orientation,
// remembering absolute pointer movement so layout changes do not
// masquerade as mouse input after a keyboard choice.
func barSelect(c *ui.Context, area ui.Element, state *BarChartState, positions []float32, describe func(int) string, horizontal, activatable bool) string {
	area.Focusable()
	// Clickable native elements also take Space by default. A chart activates
	// only through a pointer click or Enter, not button-style Space presses.
	area.Shortcut(0, ui.KeySpace)
	st := ui.Local(area, "bar.selection", func() barSelection { return barSelection{} })
	if st.owner != state {
		// Keep the native plot's focus and pointer position. Inspection
		// ownership belongs to the model currently bound to that plot.
		st.owner, st.pointerOwned = state, false
	}
	s := &state.trend
	old := s.selected
	keyboard := false
	move := func(i int) {
		s.selected = max(0, min(len(positions)-1, i))
		keyboard = true
	}
	next, previous := ui.KeyRight, ui.KeyLeft
	if horizontal {
		next, previous = ui.KeyDown, ui.KeyUp
	}
	switch {
	case area.Shortcut(0, next):
		if s.selected < 0 {
			move(0)
		} else {
			move(s.selected + 1)
		}
	case area.Shortcut(0, previous):
		if s.selected < 0 {
			move(len(positions) - 1)
		} else {
			move(s.selected - 1)
		}
	case area.Shortcut(0, ui.KeyHome):
		move(0)
	case area.Shortcut(0, ui.KeyEnd):
		move(len(positions) - 1)
	case s.selected >= 0 && area.Shortcut(0, ui.KeyEscape):
		s.selected = -1
		keyboard = true
	}
	x, y, over := area.PointerPosition()
	bounds := area.LayoutBounds()
	wx, wy := area.LocalToWindow(x, y)
	position, extent := x, bounds.W
	if horizontal {
		position, extent = y, bounds.H
	}
	moved := !st.known || math.Abs(float64(wx-st.x)) > 1e-3 || math.Abs(float64(wy-st.y)) > 1e-3
	pressed := area.Pressed() && area.PressedInside()
	clicked := activatable && area.Clicked()
	pointer := -1
	if over && extent > 0 && (moved || pressed || clicked) {
		pointer = chart.Nearest(positions, position/extent)
	}
	switch {
	case keyboard:
		st.pointerOwned = false
	case pointer >= 0 && (moved || pressed):
		s.selected = pointer
		st.pointerOwned = true
	case !over && st.pointerOwned:
		s.selected = -1
		st.pointerOwned = false
	}
	if bounds.W > 0 && bounds.H > 0 {
		st.known, st.x, st.y = true, wx, wy
	}
	if s.selected >= 0 {
		reading := describe(s.selected)
		area.Value(reading)
		if keyboard && old != s.selected {
			c.Announce(reading)
		}
	}
	if activatable && s.selected >= 0 && area.Shortcut(0, ui.KeyEnter) {
		return s.SelectedID()
	}
	if clicked {
		// A key can move inspection while the pointer is held. Activation
		// still follows the category at the pointer when the click completes.
		if pointer >= 0 {
			return s.data.Points[pointer].ID
		}
		return s.SelectedID()
	}
	return ""
}

func (s *BarChartState) barScale(g *areaChartGeometry, o BarChartOptions) (chart.Linear, []chart.Tick) {
	lo, hi := 0.0, 0.0
	for k, series := range s.trend.data.Series {
		if s.trend.hidden[series.ID] {
			continue
		}
		for i, high := range g.high[k] {
			if lineFinite(high) {
				lo, hi = min(lo, high), max(hi, high)
			}
			if low := g.low[k][i]; lineFinite(low) {
				lo, hi = min(lo, low), max(hi, low)
			}
		}
	}
	for _, target := range s.targets {
		lo, hi = min(lo, target.Value), max(hi, target.Value)
	}
	if lo == hi {
		hi = lo + 1
	} else {
		pad := (hi - lo) * .1
		if lo < 0 {
			lo -= pad
		}
		if hi > 0 {
			hi += pad
		}
	}
	scale := chart.NewLinear(lo, hi)
	// Native decimal ticks use a reciprocal power of ten below one. Avoid
	// overflow there without changing the scale of supported tiny observations.
	if hi-lo >= 4e-308 {
		scale = scale.Nice(4)
	}
	if o.Range != nil {
		scale = chart.NewLinear(o.Range.Min, o.Range.Max)
	}
	scale.Format = o.FormatValue
	if o.Mode == BarNormalized {
		scale = chart.NewLinear(0, 1)
		scale.Format = func(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }
	}
	if scale.Format == nil && (max(math.Abs(scale.Lo), math.Abs(scale.Hi)) >= 1e12 || scale.Hi-scale.Lo < 1e-6) {
		// Keep extreme values from consuming the plot with fixed-point labels.
		scale.Format = func(v float64) string { return fmt.Sprintf("%g", v) }
	}
	if scale.Hi-scale.Lo >= 4e-308 {
		return scale, scale.Ticks(4)
	}
	return scale, []chart.Tick{
		{At: 0, Value: scale.Lo, Label: scale.Format(scale.Lo)},
		{At: 1, Value: scale.Hi, Label: scale.Format(scale.Hi)},
	}
}
