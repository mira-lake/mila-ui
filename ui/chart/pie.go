package chart

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PieChartOptions configures chart presentation and caller callbacks.
type PieChartOptions struct {
	Label, Description, Unit           string
	Height                             float32
	Donut, ShowTotal                   bool
	CenterLabel                        string
	HideLegend, Disabled, ReduceMotion bool
	HideReadout                        bool
	Loading                            bool
	Error                              string
	// SelectedID is a host-owned selection, independent of inspection.
	SelectedID            string
	FormatValue           func(float64) string
	OnInspect, OnActivate func(categoryID string)
}

// PieChart composes native pie sectors, focus and legend controls.
// Reading does not apply a filter; only click/Enter emits OnActivate.
func PieChart(c *ui.Context, s *PieChartState, o PieChartOptions) ui.Element {
	if s == nil {
		panic("chart: PieChart requires a non-nil *PieChartState")
	}
	interactivePace := motion.PaceOf(c, motion.CadenceInteractive)
	if !chartFinitePositive(o.Height) {
		o.Height = 260
	}
	format := o.FormatValue
	if format == nil {
		format = lineFormatValue
	}
	t := theme.TokensOf(c)
	before, activated := s.inspected, ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled).Children(func() {
		hasData := len(s.legend.data.Series) > 0
		legendHighlight := ""
		if hasData {
			legendHighlight = chartHeader(c, &s.legend, o.Label, o.Unit, o.HideLegend, o.Disabled)
		} else if o.Label != "" || o.Unit != "" {
			chartHeader(c, &s.legend, o.Label, o.Unit, true, o.Disabled)
		}
		chartStatus(c, t, o.Loading, o.Error)
		if !hasData {
			chartEmpty(c, t, o.Height, o.Loading, o.Error)
			return
		}
		if !s.ItemVisible(s.inspected) {
			s.inspected = ""
		}
		g := s.composition(o.Donut)
		status := ""
		switch {
		case len(g.visible) == 0:
			status = i18n.Text(c, "lineAllHidden", nil)
		case !g.complete:
			status = i18n.Text(c, "pieUnknown", nil)
		case g.total == 0:
			status = i18n.Text(c, "pieZero", nil)
		}
		area := ui.Box(c.Key("pie-plot")).FillWidth().Height(o.Height).Role(ui.RoleGroup).Label(o.Label).Description(o.Description).Disabled(o.Disabled)
		animation := ui.Local(area, "pie-animation", func() pieChartPaint { return pieChartPaint{} })
		disabled := o.Disabled || area.IsDisabled()
		guard, still := bindPlotMotion(c, area)
		reduced := motion.Reduced(c, o.ReduceMotion) || still
		animation.prepare(c.Now(), g, reduced)
		innerRatio := float32(0)
		if o.Donut {
			innerRatio = .63
		}
		var announce bool
		activated, announce = pieSelect(c, area, s, g, animation)
		if legendHighlight != "" && !s.ItemVisible(legendHighlight) {
			legendHighlight = ""
		}
		highlight := legendHighlight
		if highlight == "" {
			highlight = s.inspected
		}
		if highlight == "" && s.ItemVisible(o.SelectedID) {
			highlight = o.SelectedID
		}
		colors := make([]ui.Color, len(g.ids))
		for i, k := range g.indices {
			colors[i] = s.legend.lineColor(t, s.legend.data.Series[k])
		}
		selected := o.SelectedID
		gridColor, canvasColor, selectionColor := t.Chart.Grid, t.Surface.Canvas, t.Text.Primary
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if !guard.active(c, r, p.Visible()) {
				animation.started = time.Time{}
				if !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
			}
			q := animation.progress(p.Now())
			paths := animation.sectorPaths(q, r, innerRatio)
			if status != "" {
				p.FillPath(pieSector(r, innerRatio, 0, chart.Slice{End: 2 * math.Pi}), gridColor)
				return
			}
			for i := range paths {
				color := colors[i]
				active := highlight != "" && highlight == g.ids[i]
				isSelected := selected == g.ids[i]
				if highlight != "" && !active {
					if isSelected {
						color = color.Mix(canvasColor, .15)
					} else {
						color = color.Mix(canvasColor, .52)
					}
				}
				if animation.enter && q < 1 {
					color = color.Alpha(float32(.5 + .5*q))
				}
				drawPath := paths[i].paintPath(r, innerRatio, active || isSelected)
				p.FillPath(drawPath, color)
				if isSelected {
					p.StrokePath(drawPath, 1.75, selectionColor)
				}
			}
			if q < 1 {
				motion.RequestFrame(p, interactivePace)
			}
		})
		activeID := legendHighlight
		if activeID == "" {
			activeID = s.inspected
		}
		if activeID == "" && o.SelectedID != "" && s.ItemVisible(o.SelectedID) {
			activeID = o.SelectedID
		}
		area.Children(func() {
			if o.Donut && o.ShowTotal {
				label := o.CenterLabel
				if label == "" {
					label = i18n.Text(c, "pieTotal", nil)
				}
				value := i18n.Text(c, "lineMissing", nil)
				meta := o.Unit
				if activeID != "" {
					if item, ok := pieItem(s, activeID); ok {
						label = item.Label
						var share string
						value, share = formatPieItem(c, g, item.Values[0], format, "")
						meta = share
						if !math.IsNaN(item.Values[0]) && o.Unit != "" {
							meta = o.Unit + " · " + share
						}
					}
				} else if g.complete && len(g.visible) > 0 {
					value = format(g.total)
				}
				chart.Anchor(c, .5, .5, ui.Center, ui.Center, func() {
					ui.Column(c).Width(120).AlignItems(ui.Center).Gap(2).Children(func() {
						ui.Text(c, label).FontSize(t.Typography.Micro).FontWeight(500).TextColor(t.Text.Secondary).SingleLine().Ellipsis("…").MaxWidth(120)
						ui.Text(c, value).FontSize(26).FontWeight(700).TextColor(t.Text.Primary).FontFeatures("tnum").SingleLine().Ellipsis("…").MaxWidth(120)
						if meta != "" {
							ui.Text(c, meta).FontSize(t.Typography.Micro).TextColor(t.Text.Tertiary).FontFeatures("tnum").SingleLine().Ellipsis("…").MaxWidth(120)
						}
					})
				}).IgnoreInput(true)
			}
		})
		if activeID != "" {
			reading := pieReading(c, s, g, activeID, format, o.Unit)
			if !disabled {
				area.Value(reading)
				if announce && before != s.inspected {
					c.Announce(reading)
				}
			}
		}
		if !o.HideReadout {
			pieReadoutStrip(c, s, g, activeID, status, format, o.Unit)
		}
		if status != "" && activeID != "" {
			ui.Text(c, status).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		}
		if o.Description != "" {
			ui.Text(c, o.Description).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
		}
	})
	if o.OnInspect != nil && before != s.inspected {
		o.OnInspect(s.inspected)
	}
	if activated != "" && o.OnActivate != nil {
		o.OnActivate(activated)
	}
	return root
}

func pieItem(s *PieChartState, id string) (LineChartSeries, bool) {
	for _, item := range s.legend.data.Series {
		if item.ID == id {
			return item, true
		}
	}
	return LineChartSeries{}, false
}

func pieReadoutStrip(c *ui.Context, s *PieChartState, g *pieChartGeometry, activeID, status string, format func(float64) string, unit string) {
	t := theme.TokensOf(c)
	ui.Row(c).FillWidth().Justify(ui.Center).AlignItems(ui.Center).Gap(8).MinHeight(26).Children(func() {
		if activeID != "" {
			if item, ok := pieItem(s, activeID); ok {
				color := s.legend.lineColor(t, item)
				value, share := formatPieItem(c, g, item.Values[0], format, unit)
				ui.Box(c).Width(8).Height(8).Radius(theme.RadiusPill).Background(color)
				ui.Text(c, item.Label).FontSize(t.Typography.Caption).FontWeight(500).TextColor(t.Text.Primary)
				ui.Text(c, value).FontSize(t.Typography.Caption).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum")
				tone := t.ToneFromSeed(color)
				ui.Text(c, share).
					FontSize(t.Typography.Micro).
					FontWeight(600).
					FontFeatures("tnum").
					TextColor(tone.Text).
					Background(tone.Surface).
					Radius(theme.RadiusPill).
					Padding(2, 7)
				return
			}
		}
		if status != "" {
			ui.Text(c, status).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
			return
		}
		totalText := format(g.total)
		if unit != "" {
			totalText += " " + unit
		}
		ui.Text(c, i18n.Text(c, "pieTotal", nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
		ui.Text(c, totalText).FontSize(t.Typography.Caption).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum")
	})
}

func pieReading(c *ui.Context, s *PieChartState, g *pieChartGeometry, id string, format func(float64) string, unit string) string {
	item, ok := pieItem(s, id)
	if !ok {
		return ""
	}
	value, share := formatPieItem(c, g, item.Values[0], format, unit)
	return item.Label + "  " + value + " · " + share
}

func formatPieItem(c *ui.Context, g *pieChartGeometry, v float64, format func(float64) string, unit string) (value, share string) {
	if math.IsNaN(v) {
		return i18n.Text(c, "lineMissing", nil), "—"
	}
	value, share = format(v), "—"
	if unit != "" {
		value += " " + unit
	}
	if g.complete && g.total > 0 {
		share = fmt.Sprintf("%.1f%%", v/g.total*100)
	}
	return value, share
}

func pieSelect(c *ui.Context, area ui.Element, s *PieChartState, g *pieChartGeometry, motion *pieChartPaint) (activated string, announce bool) {
	area.Focusable()
	st := ui.Local(area, "pie-input", func() plotPointer { return plotPointer{} })
	st.bind(c, area, s)
	x, y, over, moved := st.position(area)
	_, _, held := area.PressedPointer()
	interactive := plotInteractive(c, area)
	allowPress := st.allowPress(held, interactive)
	if !interactive {
		if st.clear(s.inspected) {
			s.inspected = ""
		}
		return "", false
	}
	// MyGo otherwise turns Enter and Space into indistinguishable clicks.
	enter := area.Shortcut(0, ui.KeyEnter)
	area.Shortcut(0, ui.KeySpace)
	clicked := area.Clicked() && allowPress
	keyboard := enter
	move := func(i int) {
		s.inspected = g.visible[max(0, min(len(g.visible)-1, i))]
		keyboard, announce = true, true
	}
	if len(g.visible) > 0 {
		index := slices.Index(g.visible, s.inspected)
		switch {
		case area.Shortcut(0, ui.KeyRight), area.Shortcut(0, ui.KeyDown):
			move(index + 1)
		case area.Shortcut(0, ui.KeyLeft), area.Shortcut(0, ui.KeyUp):
			if index < 0 {
				index = len(g.visible)
			}
			move(index - 1)
		case area.Shortcut(0, ui.KeyHome):
			move(0)
		case area.Shortcut(0, ui.KeyEnd):
			move(len(g.visible) - 1)
		case area.Shortcut(0, ui.KeyEscape):
			s.inspected = ""
			keyboard = true
		}
	}
	switch {
	case keyboard:
		st.inspected = ""
		if enter {
			activated = s.inspected
		}
	case allowPress && over && (clicked || moved):
		id := motion.paintedSectorAt(x, y)
		if !s.ItemVisible(id) {
			id = ""
		}
		s.inspected = id
		st.inspect(id)
		if clicked {
			st.commit(id)
			activated = id
		}
	case !over:
		if st.clear(s.inspected) {
			s.inspected = ""
		}
	}
	return activated, announce
}
