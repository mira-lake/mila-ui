package chart

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

// PieChart composes native Pie/Sector/SliceAt, focus and legend controls.
// Reading does not apply a filter; only click/Enter emits OnActivate.
func PieChart(c *ui.Context, s *PieChartState, o PieChartOptions) ui.Element {
	if o.Height <= 0 {
		o.Height = 260
	}
	format := o.FormatValue
	if format == nil {
		format = func(v float64) string { return fmt.Sprintf("%g", v) }
	}
	t := c.Theme()
	before, activated := s.inspected, ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled).Children(func() {
		hasData := len(s.legend.data.Series) > 0
		highlight := ""
		if hasData {
			highlight = chartHeader(c, &s.legend, o.Label, o.Unit, o.HideLegend, o.Disabled)
		} else if o.Label != "" || o.Unit != "" {
			chartHeader(c, &s.legend, o.Label, o.Unit, true, o.Disabled)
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
		c.Key("plot")
		area := ui.Box(c).Key("pie-plot").FillWidth().Height(o.Height).Role(ui.RoleGroup).Label(o.Label).Description(o.Description).Disabled(o.Disabled)
		motion := ui.Local(area, "pie-motion", func() pieChartPaint { return pieChartPaint{} })
		reduced := o.ReduceMotion || c.Preferences().ReduceMotion
		motion.prepare(c.Now(), g, reduced)
		innerRatio := float32(0)
		if o.Donut {
			innerRatio = .63
		}
		announce := false
		if !o.Disabled {
			activated, announce = pieSelect(c.Now(), area, s, g, motion, innerRatio)
		}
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
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if status != "" {
				inner, outer := pieRadii(r, innerRatio)
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				p.FillPath(chart.Sector(cx, cy, inner, outer, chart.Slice{End: 2 * math.Pi}), t.Border.Alpha(.35))
				return
			}
			q := motion.progress(p.Now())
			angles := motion.angles(q)
			inner, outer := pieRadii(r, innerRatio)
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			basePaths := motion.sectorPaths(q, r, innerRatio)
			for i, path := range basePaths {
				color := colors[i]
				active := highlight != "" && highlight == g.ids[i]
				isSelected := selected == g.ids[i]
				if highlight != "" && !active {
					if isSelected {
						color = color.Alpha(.85)
					} else {
						color = color.Alpha(.48)
					}
				}
				if motion.enter && q < 1 {
					color = color.Alpha(float32(.5 + .5*q))
				}
				drawPath := path
				if active || isSelected {
					drawPath = chart.Sector(cx, cy, inner, outer+pieActiveLift, angles[i])
				}
				p.FillPath(drawPath, color)
				if isSelected {
					p.StrokePath(drawPath, 1.75, t.Text.Alpha(.9))
				}
			}
			if q < 1 {
				p.AnimationFrame()
			}
		})
		area.Children(func() {
			if o.Donut && o.ShowTotal {
				label := o.CenterLabel
				if label == "" {
					label = i18n.Text(c, "pieTotal", nil)
				}
				value := i18n.Text(c, "lineMissing", nil)
				if g.complete && len(g.visible) > 0 {
					value = format(g.total)
				}
				chart.Anchor(c, .5, .5, ui.Center, ui.Center, func() {
					ui.Column(c).Width(120).AlignItems(ui.Center).Gap(2).Children(func() {
						ui.Text(c, label).FontSize(11).FontWeight(500).TextColor(t.TextMuted).SingleLine().MaxWidth(120)
						ui.Text(c, value).FontSize(26).FontWeight(700).TextColor(t.Text).FontFeatures("tnum").SingleLine().MaxWidth(120)
						if o.Unit != "" {
							ui.Text(c, o.Unit).FontSize(11).TextColor(t.TextMuted.Alpha(.85))
						}
					})
				}).IgnoreInput(true)
			}
		})
		if s.inspected != "" {
			reading := pieReading(c, s, g, s.inspected, format, o.Unit)
			if !o.Disabled {
				area.Value(reading)
				if announce && before != s.inspected {
					c.Announce(reading)
				}
			}
		}
		if !o.HideReadout {
			pieReadoutStrip(c, s, g, status, format, o.Unit)
		}
		if status != "" && s.inspected != "" {
			ui.Text(c, status).FontSize(theme.FontCaption).TextColor(t.TextMuted).AlignSelf(ui.Center)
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

func pieReadoutStrip(c *ui.Context, s *PieChartState, g *pieChartGeometry, status string, format func(float64) string, unit string) {
	t := c.Theme()
	ui.Row(c).FillWidth().Justify(ui.Center).AlignItems(ui.Center).Gap(8).MinHeight(26).Children(func() {
		if s.inspected != "" {
			for _, item := range s.legend.data.Series {
				if item.ID != s.inspected {
					continue
				}
				color := s.legend.lineColor(t, item)
				value, share := i18n.Text(c, "lineMissing", nil), "—"
				if v := item.Values[0]; !math.IsNaN(v) {
					value = format(v)
					if unit != "" {
						value += " " + unit
					}
					if g.complete && g.total > 0 {
						share = fmt.Sprintf("%.1f%%", v/g.total*100)
					}
				}
				ui.Box(c).Width(8).Height(8).Radius(4).Background(color)
				ui.Text(c, item.Label).FontSize(theme.FontCaption).FontWeight(500).TextColor(t.Text.Alpha(.85))
				ui.Text(c, value).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text).FontFeatures("tnum")
				ui.Text(c, share).
					FontSize(11).
					FontWeight(600).
					FontFeatures("tnum").
					TextColor(color).
					Background(color.Alpha(.15)).
					Radius(999).
					Padding(2, 7)
				return
			}
		}
		if status != "" {
			ui.Text(c, status).FontSize(theme.FontCaption).TextColor(t.TextMuted)
			return
		}
		totalText := format(g.total)
		if unit != "" {
			totalText += " " + unit
		}
		ui.Text(c, i18n.Text(c, "pieTotal", nil)).FontSize(theme.FontCaption).TextColor(t.TextMuted)
		ui.Text(c, totalText).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text).FontFeatures("tnum")
	})
}

func pieReading(c *ui.Context, s *PieChartState, g *pieChartGeometry, id string, format func(float64) string, unit string) string {
	for _, item := range s.legend.data.Series {
		if item.ID != id {
			continue
		}
		value, share := i18n.Text(c, "lineMissing", nil), "—"
		if v := item.Values[0]; !math.IsNaN(v) {
			value = format(v)
			if g.complete && g.total > 0 {
				share = fmt.Sprintf("%.1f%%", v/g.total*100)
			}
		}
		return item.Label + "  " + value + " " + unit + " · " + share
	}
	return ""
}

type pieInput struct {
	hovering, keyboard bool
	x, y               float32
}

func pieSelect(now time.Time, area ui.Element, s *PieChartState, g *pieChartGeometry, motion *pieChartPaint, innerRatio float32) (activated string, announce bool) {
	area.Focusable()
	st := ui.Local(area, "pie-input", func() pieInput { return pieInput{} })
	// MyGo otherwise turns Enter and Space into indistinguishable clicks.
	enter := area.Shortcut(0, ui.KeyEnter)
	area.Shortcut(0, ui.KeySpace)
	clicked := area.Clicked()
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
	if keyboard {
		st.keyboard = true
		if enter {
			activated = s.inspected
		}
	}
	if x, y, over := area.PointerPosition(); over {
		r := area.Bounds()
		absX, absY := r.X+x, r.Y+y
		if !keyboard && (clicked || (!st.hovering && !st.keyboard) || absX != st.x || absY != st.y) {
			s.inspected = ""
			inner, outer := pieRadii(r, innerRatio)
			px, py := x-r.W/2, y-r.H/2
			angles := motion.angles(motion.progress(now))
			if i, hit := chart.SliceAt(angles, px, py, inner, outer+pieActiveLift); hit && chart.Sector(0, 0, inner, outer+pieActiveLift, angles[i]).Contains(px, py) {
				s.inspected = g.ids[i]
				if clicked {
					activated = s.inspected
				}
			}
			st.keyboard = false
		}
		st.hovering, st.x, st.y = true, absX, absY
	} else if st.hovering {
		st.hovering = false
		if !st.keyboard {
			s.inspected = ""
		}
	}
	return activated, announce
}
