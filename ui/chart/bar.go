package chart

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarChartMode places visible series side by side (BarGrouped, the default),
// stacks positive and negative values separately (BarStacked), or shows each
// nonnegative part as a share of its category’s visible total (BarNormalized).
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
	if !chartFinitePositive(o.Height) {
		o.Height = 250
	}
	if o.Mode == BarNormalized {
		o.Range = nil
	}
	format := o.FormatValue
	if format == nil {
		format = func(v float64) string { return fmt.Sprintf("%g", v) }
	}
	t := theme.TokensFor(c.Theme())
	reduceMotion := o.ReduceMotion || c.Preferences().ReduceMotion
	before := s.SelectedID()
	activated := ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled)
	axisFit := ui.Local(root, "bar-axis-fit", func() plotAxisFit { return plotAxisFit{} })
	root.Children(func() {
		hasData := len(s.data.Points) > 0 && len(s.data.Series) > 0
		highlighted := ""
		if hasData {
			highlighted = chartHeader(c, s, o.Label, o.Unit, o.HideLegend, o.Disabled)
		} else if o.Label != "" || o.Unit != "" {
			chartHeader(c, s, o.Label, o.Unit, true, o.Disabled)
		}
		chartStatus(c, t, o.Loading, o.Error)
		if !hasData {
			axisFit.reset()
			chartEmpty(c, t, o.Height, o.Loading, o.Error)
			return
		}
		if o.Range != nil && (!lineFinite(o.Range.Min) || !lineFinite(o.Range.Max) || o.Range.Min >= o.Range.Max || !lineFinite(o.Range.Max-o.Range.Min) || math.Abs(o.Range.Min) > math.MaxFloat64/8 || math.Abs(o.Range.Max) > math.MaxFloat64/8) {
			ui.Text(c, i18n.Text(c, "lineInvalidRange", nil)).FontSize(theme.FontCaption).TextColor(t.Status.Danger.Text).Height(o.Height)
			return
		}
		g := state.barGeometry(o.Mode)
		if !g.valid || (o.Mode == BarNormalized && len(state.targets) > 0) {
			ui.Text(c, i18n.Text(c, "barInvalidData", nil)).FontSize(theme.FontCaption).TextColor(t.Status.Danger.Text).Height(o.Height)
			return
		}
		value, ticks := state.barScale(g, o)
		categories := state.categories
		band := categories.band
		plotW := axisFit.estimatedWidth(c, root, o.Horizontal)
		var sourceBottomTicks, bottomTicks []chart.Tick
		var bottomWidths []float32
		var axis chart.Axes
		if o.Horizontal {
			sourceBottomTicks = ticks
			bottomTicks, bottomWidths = axisFit.fitNumericBottom(c, state, ticks, plotW)
			axis = chart.Axes{Left: categories.left, Bottom: bottomTicks}
		} else {
			sourceBottomTicks = categories.bottom
			bottomTicks, bottomWidths = axisFit.fitCategories(c, state, state.categoriesRev, categories.bottom, plotW)
			axis = chart.Axes{Left: ticks, Bottom: bottomTicks}
		}
		axis.Label = func(side chart.Side, tick chart.Tick) {
			text := ui.Text(c, tick.Label).NoWrap().FontSize(theme.FontMicro).TextColor(t.Chart.Axis).FontFeatures("tnum")
			if o.Horizontal && side == chart.Left {
				text.MaxWidth(88).SingleLine()
			}
		}
		c.Key("plot")
		var dockReadout *chartReadout
		plot := chart.Plot(c, axis, func(area ui.Element) {
			area.Key("bar-plot").Role(ui.RoleGroup).Label(o.Label).Description(o.Description).Disabled(o.Disabled).Clip()
			guard, still := bindPlotMotion(c, area)
			motion := ui.Local(area, "bar-mark-motion", func() barMarkMotion { return barMarkMotion{} })
			motion.prepare(c, guard, state, reduceMotion || still)
			reading := func(i int) string {
				text := compositionReading(c, s, g, i, format, o.Unit)
				if target, ok := state.target(s.data.Points[i].ID); ok {
					text += ", " + barTargetLabel(c, target) + ": " + format(target.Value) + " " + o.Unit
				}
				return text
			}
			activated = barSelect(c, area, state, categories.centers, reading, o.Horizontal, o.OnActivate != nil)
			selected := s.selected
			services := c.Services()
			winW, _ := c.Size()
			horizontal := o.Horizontal
			area.Draw(func(p *ui.Painter, r ui.Rect) {
				// Marks animate through native element transitions. A late
				// disable rebuilds them once to settle their geometry.
				guard.disabledAtPaint(c)
				if !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
				if !c.WindowHidden() &&
					axisFit.observePlotWidth(r, winW, horizontal, bottomTicks, func(w float32) []chart.Tick {
						return selectCategoryTicks(sourceBottomTicks, bottomWidths, w)
					}) {
					services.Invalidate()
				}
				if o.Horizontal {
					drawAxisGridV(p, r, ticks, t)
				} else {
					drawAxisGridH(p, r, ticks, t)
				}
				if value.Lo < 0 && value.Hi > 0 {
					if o.Horizontal {
						x := chart.X(r, value.At(0))
						p.Line(x, r.Y, x, r.Y+r.H, 1, t.Chart.Baseline)
					} else {
						y := chart.Y(r, value.At(0))
						p.Line(r.X, y, r.X+r.W, y, 1, t.Chart.Baseline)
					}
				}
				// Subtle hover/focus highlight band behind the inspected category.
				if selected >= 0 && selected < len(s.data.Points) {
					cat := band.Band(selected)
					pad := (cat.Hi - cat.Lo) * .16
					if o.Horizontal {
						y0 := chart.Y(r, min(1, 1-cat.Lo+pad))
						y1 := chart.Y(r, max(0, 1-cat.Hi-pad))
						p.Fill(ui.Rect{X: r.X, Y: y0, W: r.W, H: max(0, y1-y0)}, t.Surface.Hover, 6)
					} else {
						x0 := chart.X(r, max(0, cat.Lo-pad))
						x1 := chart.X(r, min(1, cat.Hi+pad))
						p.Fill(ui.Rect{X: x0, Y: r.Y, W: max(0, x1-x0), H: r.H}, t.Surface.Hover, 6)
					}
				}
			})
			visible := 0
			for _, series := range s.data.Series {
				if !s.hidden[series.ID] {
					visible++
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
					if highlighted != "" && highlighted != series.ID {
						color = color.Mix(t.Surface.Canvas, .78)
					}
					if selected >= 0 && selected != i {
						color = color.Mix(t.Surface.Canvas, .24)
					}
					c.Key(struct{ Category, Series string }{p.ID, series.ID})
					mark := chart.Rect(c, x, y).Background(color).Label(p.Label + ", " + series.Label + ": " + format(series.Values[i]))
					const barRadius = float32(4)
					if series.Values[i] != 0 {
						roundPos := o.Mode == BarGrouped || state.stackEnds[i].positive == k+1
						roundNeg := o.Mode == BarGrouped || state.stackEnds[i].negative == k+1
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
					motion.apply(mark, 280*time.Millisecond)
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
				target, ok := state.target(point.ID)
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
				mark.Background(t.Chart.Threshold).Label(barTargetLabel(c, target) + ": " + format(target.Value))
				motion.apply(mark, 280*time.Millisecond)
			}
			if s.selected >= 0 && s.selected < len(s.data.Points) {
				var targetRow *readoutRow
				if target, ok := state.target(s.data.Points[s.selected].ID); ok {
					targetRow = &readoutRow{label: barTargetLabel(c, target), value: format(target.Value), color: t.Chart.Threshold}
				}
				readout := newChartReadout(c, s, g, s.selected, format, targetRow)
				if !barFloatingReadout(c, area, band.Band(s.selected), o.Horizontal, readout) {
					dockReadout = &readout
				}
			}
		}).Height(o.Height).FillWidth().MinWidth(0).Padding(8, 14, 6, 4).GapX(10).GapY(8)
		if dockReadout != nil {
			width := plot.LayoutBounds().W
			if width == 0 {
				width, _ = c.Size()
			}
			c.Key("docked-bar-readout")
			ui.Box(c).FillWidth().AlignItems(ui.Center).IgnoreInput(true).Children(func() {
				panel := ui.Column(c).Width(min(dockReadout.preferredWidth, width*.97)).MaxWidthPercent(100).MinWidth(0)
				dockReadout.render(c, panel)
			})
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
			ui.Text(c, i18n.Text(c, "lineAllHidden", nil)).FontSize(theme.FontCaption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		} else if !known {
			ui.Text(c, i18n.Text(c, "lineAllMissing", nil)).FontSize(theme.FontCaption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		} else if !o.Disabled {
			help := "lineInspectHelp"
			if o.Horizontal {
				help = "barInspectVerticalHelp"
			}
			ui.Text(c, i18n.Text(c, help, nil)).FontSize(theme.FontCaption).TextColor(t.Text.Secondary)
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

// Reuse native focus/commands and nearest-point lookup for either orientation,
// remembering absolute pointer movement so layout changes do not
// masquerade as mouse input after a keyboard choice.
func barSelect(c *ui.Context, area ui.Element, state *BarChartState, positions []float32, describe func(int) string, horizontal, activatable bool) string {
	area.Focusable()
	// Clickable native elements also take Space by default. A chart activates
	// only through a pointer click or Enter, not button-style Space presses.
	area.Shortcut(0, ui.KeySpace)
	st := ui.Local(area, "bar.selection", func() plotPointer { return plotPointer{} })
	s := &state.trend
	st.bind(c, area, s)
	x, y, over, moved := st.position(area)
	_, _, held := area.PressedPointer()
	interactive := plotInteractive(c, area)
	allowPress := st.allowPress(held, interactive)
	if !interactive {
		if st.clear(s.SelectedID()) {
			s.selected = -1
		}
		return ""
	}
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
	bounds := area.LayoutBounds()
	position, extent := x, bounds.W
	if horizontal {
		position, extent = y, bounds.H
	}
	pressed := area.Pressed() && area.PressedInside()
	clicked := area.Clicked() && allowPress
	pointer := -1
	if allowPress && over && extent > 0 && (moved || pressed || clicked) {
		pointer = chart.Nearest(positions, position/extent)
	}
	switch {
	case keyboard:
		st.inspected = ""
	case pointer >= 0 && (moved || pressed):
		s.selected = pointer
		st.inspect(s.SelectedID())
	case !over:
		if st.clear(s.SelectedID()) {
			s.selected = -1
		}
	}
	if s.selected >= 0 {
		reading := describe(s.selected)
		area.Value(reading)
		if keyboard && old != s.selected {
			c.Announce(reading)
		}
	}
	if clicked {
		st.commit(s.SelectedID())
	}
	if activatable && s.selected >= 0 && area.Shortcut(0, ui.KeyEnter) {
		return s.SelectedID()
	}
	if activatable && clicked {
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
	if o.Mode == BarNormalized {
		return normalizedScale()
	}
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
	scale.Format = axisTickFormatter(scale, o.FormatValue)
	if scale.Hi-scale.Lo >= 4e-308 {
		out := scale.Ticks(4)
		if scale.Format == nil {
			out = trimDefaultTicks(out)
		}
		return scale, out
	}
	return scale, []chart.Tick{
		{At: 0, Value: scale.Lo, Label: scale.Format(scale.Lo)},
		{At: 1, Value: scale.Hi, Label: scale.Format(scale.Hi)},
	}
}
