package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// chartPaletteColor returns a perceptually balanced, theme-aware series color.
func chartPaletteColor(t theme.Tokens, slot int) ui.Color {
	palette := t.Chart.Series
	idx := slot % len(palette)
	if idx < 0 {
		idx += len(palette)
	}
	return palette[idx]
}

func chartDataTone(t theme.Tokens, color ui.Color) theme.Tone {
	mode := t.Mode
	// Plot fills share the grid and may overlap. The dark tone keeps those
	// data washes translucent over the OLED canvas.
	if mode == theme.AppearanceBlack {
		mode = theme.AppearanceDark
	}
	return theme.ToneFromSeed(color, mode, t.HighContrast)
}

// chartHeader renders a unified single-row header with title + inline unit on the
// left and dot-swatch legend toggles on the right, wrapping cleanly on narrow widths.
func chartHeader(c *ui.Context, s *LineChartState, label, unit string, hideLegend, disabled bool) string {
	hasTitle := label != "" || unit != ""
	hasLegend := !hideLegend && len(s.data.Series) > 0
	if !hasTitle && !hasLegend {
		return ""
	}
	t := theme.TokensFor(c.Theme())
	var highlighted string
	c.Key("header")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).GapX(12).GapY(6).Children(func() {
		if hasTitle {
			ui.Row(c).AlignItems(ui.Baseline).Gap(6).Children(func() {
				if label != "" {
					ui.Text(c, label).FontSize(theme.FontBody).FontWeight(600).TextColor(t.Text.Primary)
				}
				if unit != "" {
					ui.Text(c, unit).FontSize(11.5).FontWeight(500).TextColor(t.Text.Tertiary)
				}
			})
		}
		if hasLegend {
			highlighted = chartLegend(c, s, LineChartOptions{HideLegend: hideLegend, Disabled: disabled})
		}
	})
	return highlighted
}

func chartLegend(c *ui.Context, s *LineChartState, o LineChartOptions) string {
	t := theme.TokensFor(c.Theme())
	var highlighted string
	if !o.HideLegend {
		c.Key("legend")
		ui.Row(c).Wrap().GapX(4).GapY(4).AlignItems(ui.Center).Children(func() {
			for _, series := range s.data.Series {
				visible := !s.hidden[series.ID]
				c.Key(series.ID)
				color := s.lineColor(t, series)
				toggle := ui.ToggleBase(c, &visible).
					Label(series.Label).
					Disabled(o.Disabled).
					Tooltip(i18n.Text(c, "lineLegendHelp", nil)).
					Padding(3, 8).
					Radius(6).
					Gap(6).
					AlignItems(ui.Center)
				if !o.Disabled {
					toggle.Cursor(ui.CursorPointer)
					if toggle.Pressed() {
						toggle.Background(t.Action.GhostPressed)
					} else if toggle.Hovered() || toggle.FocusVisible() {
						toggle.Background(t.Action.GhostHover)
					}
				}
				if toggle.Hovered() || toggle.FocusVisible() {
					highlighted = series.ID
				}
				toggle.Children(func() {
					dot := ui.Box(c).Width(8).Height(8).Radius(4)
					if visible {
						dot.Background(color)
					} else {
						dot.Border(1.5, t.Border.Control)
					}
					txt := ui.Text(c, series.Label).FontSize(theme.FontCaption).FontWeight(500).NoWrap()
					if visible {
						txt.TextColor(t.Text.Primary)
					} else {
						txt.TextColor(t.Text.Muted).Strikethrough()
					}
				})
				toggle.OnClick(func() { s.SetSeriesVisible(series.ID, visible) })
			}
		})
	}
	return highlighted
}

func chartReadoutDivider(c *ui.Context) {
	t := theme.TokensFor(c.Theme())
	ui.Box(c).FillWidth().Height(1).Background(t.Border.Hairline)
}

func chartReadoutRow(c *ui.Context, color ui.Color, label, value string, showDot, boldLabel bool) {
	t := theme.TokensFor(c.Theme())
	ui.Row(c).FillWidth().MinWidth(0).Wrap().GapX(8).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).MaxWidthPercent(100).Gap(8).AlignItems(ui.Center).Children(func() {
			if showDot {
				ui.Box(c).Width(7).Height(7).Radius(3.5).Background(color)
			}
			lbl := ui.Text(c, label).FontSize(theme.FontCaption).SingleLine().MinWidth(0)
			if boldLabel {
				lbl.FontWeight(600).TextColor(t.Text.Primary)
			} else {
				lbl.TextColor(t.Text.Secondary)
			}
		})
		ui.Text(c, value).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum").SingleLine().MinWidth(0).MaxWidthPercent(100)
	})
}

func chartReadoutWidth(plotW float32) float32 {
	if plotW <= 0 {
		return 184
	}
	return min(float32(184), plotW*.97)
}

func chartReadout(c *ui.Context, s *LineChartState, geometry *areaChartGeometry, index int, format func(float64) string, width float32, extra func()) {
	buildChartReadout(c, ui.Column(c).Width(width), s, geometry, index, format, extra)
}

func buildChartReadout(c *ui.Context, panel ui.Element, s *LineChartState, geometry *areaChartGeometry, index int, format func(float64) string, extra func()) {
	t := theme.TokensFor(c.Theme())
	t.Shadow.Floating.Apply(panel)
	panel.
		Clip().
		Padding(10, 12).
		Gap(6).
		Radius(8).
		Background(t.Surface.Overlay).
		Border(1, t.Border.Floating).
		Children(func() {
			ui.Text(c, s.data.Points[index].Label).FontSize(11.5).FontWeight(600).TextColor(t.Text.Primary).SingleLine()
			chartReadoutDivider(c)
			for _, series := range s.data.Series {
				if s.hidden[series.ID] {
					continue
				}
				value := chartSeriesValue(c, series.Values[index], geometry, index, format)
				chartReadoutRow(c, s.lineColor(t, series), series.Label, value, true, false)
			}
			if geometry != nil && geometry.mode != AreaOverlay {
				chartReadoutDivider(c)
				value := stackTotal(c, geometry, index, format)
				chartReadoutRow(c, ui.Color{}, i18n.Text(c, "areaTotal", nil), value, false, true)
			}
			if extra != nil {
				extra()
			}
		})
}

func drawDashedHLine(p *ui.Painter, x0, x1, y, width, dash, gap float32, c ui.Color) {
	var path ui.Path
	path.MoveTo(x0, y).LineTo(x1, y).Cap(ui.ButtCap).Dash(0, dash, gap)
	p.StrokePath(&path, width, c)
}

func drawDashedVLine(p *ui.Painter, x, y0, y1, width, dash, gap float32, c ui.Color) {
	var path ui.Path
	path.MoveTo(x, y0).LineTo(x, y1).Cap(ui.ButtCap).Dash(0, dash, gap)
	p.StrokePath(&path, width, c)
}

func drawAxisGridH(p *ui.Painter, r ui.Rect, ticks []chart.Tick, t theme.Tokens) {
	for _, tick := range ticks {
		y := chart.Y(r, tick.At)
		if tick.At <= 0.001 {
			p.Line(r.X, y, r.X+r.W, y, 1, t.Chart.Baseline)
		} else {
			drawDashedHLine(p, r.X, r.X+r.W, y, 1, 3, 3, t.Chart.Grid)
		}
	}
}

func drawAxisGridV(p *ui.Painter, r ui.Rect, ticks []chart.Tick, t theme.Tokens) {
	for _, tick := range ticks {
		x := chart.X(r, tick.At)
		if tick.At <= 0.001 {
			p.Line(x, r.Y, x, r.Y+r.H, 1, t.Chart.Baseline)
		} else {
			drawDashedVLine(p, x, r.Y, r.Y+r.H, 1, 3, 3, t.Chart.Grid)
		}
	}
}
