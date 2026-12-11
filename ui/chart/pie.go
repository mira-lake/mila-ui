package chart

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/tag"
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
	if !chartcore.FinitePositive(o.Height) {
		o.Height = 260
	}
	format := o.FormatValue
	if format == nil {
		format = chartcore.FormatValue
	}
	t := theme.TokensOf(c)
	before, activated := s.InspectedID(), ""
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(10).Disabled(o.Disabled).Children(func() {
		hasData := len(s.core.Legend.Series()) > 0
		legendHighlight := ""
		reduced := motion.Reduced(c, o.ReduceMotion)
		if hasData {
			legendHighlight = chartHeader(c, &s.core.Legend, s.itemColors, o.Label, o.Unit, o.HideLegend, o.Disabled, reduced)
		} else if o.Label != "" || o.Unit != "" {
			chartHeader(c, &s.core.Legend, s.itemColors, o.Label, o.Unit, true, o.Disabled, reduced)
		}
		chartStatus(c, t, o.Loading, o.Error)
		if !hasData {
			chartEmpty(c, t, o.Height, o.Loading, o.Error)
			return
		}
		s.core.SanitizeInspection()
		g := s.core.Composition(o.Donut)
		status := ""
		switch chartcore.PieStatus(g) {
		case chartcore.PieStatusAllHidden:
			status = i18n.Text(c, "lineAllHidden", nil)
		case chartcore.PieStatusUnknown:
			status = i18n.Text(c, "pieUnknown", nil)
		case chartcore.PieStatusZero:
			status = i18n.Text(c, "pieZero", nil)
		}
		area := ui.Box(c.Key("pie-plot")).FillWidth().Height(o.Height).Role(ui.RoleGroup).Label(o.Label).Description(o.Description).Disabled(o.Disabled)
		animation := ui.Local(area, "pie-animation", func() pieChartPaint { return pieChartPaint{} })
		disabled := o.Disabled || area.IsDisabled()
		guard, still := bindPlotMotion(c, area)
		reduced = reduced || still
		animation.prepare(c.Now(), g, reduced)
		innerRatio := float32(0)
		if o.Donut {
			innerRatio = .63
		}
		var announce bool
		activated, announce = pieSelect(c, area, s, g, animation)
		activeID := s.core.ActiveItemID(legendHighlight, o.SelectedID)
		colors := make([]ui.Color, len(g.IDs))
		for i, k := range g.Indices {
			colors[i] = seriesColorAt(&s.core.Legend, s.itemColors, t, k)
		}
		selected := o.SelectedID
		highlight := activeID
		gridColor, canvasColor, selectionColor := t.Chart.Grid, t.Surface.Canvas, t.Text.Primary
		area.Draw(func(p *ui.Painter, r ui.Rect) {
			if !guard.active(c, r, p.Visible()) {
				animation.core.StopMotion()
				if !paintutil.VisibleOverlap(r, p.Visible()) {
					return
				}
			}
			q := animation.progress(p.Now())
			paths := animation.sectorPaths(q, r, innerRatio)
			if status != "" {
				p.FillPath(pieSector(r, innerRatio, 0, chartcore.Slice{End: 2 * math.Pi}), gridColor)
				return
			}
			for i := range paths {
				color := colors[i]
				active := highlight != "" && highlight == g.IDs[i]
				isSelected := selected == g.IDs[i]
				if highlight != "" && !active {
					if isSelected {
						color = color.Mix(canvasColor, .15)
					} else {
						color = color.Mix(canvasColor, .52)
					}
				}
				if animation.core.Enter && q < 1 {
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
		missingText := i18n.Text(c, "lineMissing", nil)
		area.Children(func() {
			if o.Donut && o.ShowTotal {
				label := o.CenterLabel
				if label == "" {
					label = i18n.Text(c, "pieTotal", nil)
				}
				value := missingText
				meta := o.Unit
				if activeID != "" {
					if item, _, ok := s.core.Item(activeID); ok {
						label = item.Label
						var share string
						value, share = chartcore.FormatPieItem(g, item.Values[0], format, "", missingText)
						meta = share
						if !math.IsNaN(item.Values[0]) && o.Unit != "" {
							meta = o.Unit + " · " + share
						}
					}
				} else if g.Complete && len(g.Visible) > 0 {
					value = format(g.Total)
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
			if item, _, ok := s.core.Item(activeID); ok {
				reading := chartcore.FormatPieReading(item.Label, g, item.Values[0], format, o.Unit, missingText)
				if !disabled {
					area.Value(reading)
					if announce && before != s.InspectedID() {
						c.Announce(reading)
					}
				}
			}
		}
		if !o.HideReadout {
			pieReadoutStrip(c, s, g, activeID, status, format, o.Unit, missingText)
		}
		if status != "" && activeID != "" {
			ui.Text(c, status).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary).AlignSelf(ui.Center)
		}
		if o.Description != "" {
			ui.Text(c, o.Description).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
		}
	})
	if o.OnInspect != nil && before != s.InspectedID() {
		o.OnInspect(s.InspectedID())
	}
	if activated != "" && o.OnActivate != nil {
		o.OnActivate(activated)
	}
	return root
}

func pieReadoutStrip(c *ui.Context, s *PieChartState, g *chartcore.PieGeometry, activeID, status string, format func(float64) string, unit, missingText string) {
	t := theme.TokensOf(c)
	ui.Row(c).FillWidth().Justify(ui.Center).AlignItems(ui.Center).Gap(8).MinHeight(26).Children(func() {
		if activeID != "" {
			if item, idx, ok := s.core.Item(activeID); ok {
				color := seriesColorAt(&s.core.Legend, s.itemColors, t, idx)
				value, share := chartcore.FormatPieItem(g, item.Values[0], format, unit, missingText)
				ui.Box(c).Width(8).Height(8).Radius(theme.RadiusPill).Background(color)
				ui.Text(c, item.Label).FontSize(t.Typography.Caption).FontWeight(500).TextColor(t.Text.Primary)
				ui.Text(c, value).FontSize(t.Typography.Caption).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum")
				tag.Tag(c, share, tag.Options{
					Size:       tag.TagMicro,
					Pill:       true,
					Borderless: true,
					Color:      color,
				}).FontFeatures("tnum")
				return
			}
		}
		if status != "" {
			ui.Text(c, status).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
			return
		}
		totalText := chartcore.WithUnit(format(g.Total), unit)
		ui.Text(c, i18n.Text(c, "pieTotal", nil)).FontSize(t.Typography.Caption).TextColor(t.Text.Secondary)
		ui.Text(c, totalText).FontSize(t.Typography.Caption).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum")
	})
}

func pieSelect(c *ui.Context, area ui.Element, s *PieChartState, g *chartcore.PieGeometry, motion *pieChartPaint) (activated string, announce bool) {
	area.Focusable()
	st := ui.Local(area, "pie-input", func() plotPointer { return plotPointer{} })
	_, x, y, over, moved, _ := bindPlotPointer(c, area, &st.core, &st.retire, s)
	_, _, held := area.PressedPointer()
	interactive := plotInteractive(c, area)
	var key chartcore.KeyAction
	var enter bool
	if interactive {
		// MyGo otherwise turns Enter and Space into indistinguishable clicks.
		enter = area.Shortcut(0, ui.KeyEnter)
		area.Shortcut(0, ui.KeySpace)
		if len(g.Visible) > 0 {
			switch {
			case area.Shortcut(0, ui.KeyRight), area.Shortcut(0, ui.KeyDown):
				key = chartcore.KeyNext
			case area.Shortcut(0, ui.KeyLeft), area.Shortcut(0, ui.KeyUp):
				key = chartcore.KeyPrev
			case area.Shortcut(0, ui.KeyHome):
				key = chartcore.KeyHome
			case area.Shortcut(0, ui.KeyEnd):
				key = chartcore.KeyEnd
			case area.Shortcut(0, ui.KeyEscape):
				key = chartcore.KeyEscape
			}
		}
	}
	res := chartcore.StepPieSelection(&st.core, s.InspectedID(), g.Visible, s.ItemVisible, func() string {
		return motion.paintedSectorAt(x, y)
	}, chartcore.PieSelectInput{
		Interactive: interactive,
		Over:        over,
		Moved:       moved,
		Held:        held,
		Clicked:     area.Clicked(),
		Key:         key,
		Enter:       enter,
	})
	s.core.SetInspectedID(res.Inspected)
	return res.Activated, res.Announce
}
