package chart

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// chartPaletteColor returns a perceptually balanced, theme-aware series color.
func chartPaletteColor(t *ui.Theme, slot int) ui.Color {
	var palette [6]ui.Color
	switch theme.ModeOf(t) {
	case theme.AppearanceBlack:
		palette = [6]ui.Color{
			ui.Hex("#6db2ff"), // vivid sky
			ui.Hex("#4fd8a8"), // luminous mint
			ui.Hex("#f29272"), // warm clay
			ui.Hex("#f5c969"), // bright amber
			ui.Hex("#b79cff"), // crisp lavender
			ui.Hex("#f58697"), // bright coral
		}
	case theme.AppearanceDark:
		palette = [6]ui.Color{
			ui.Hex("#60a5fa"), // sky blue
			ui.Hex("#45c99e"), // mint emerald
			ui.Hex("#eb8563"), // warm clay
			ui.Hex("#f0be5b"), // soft amber
			ui.Hex("#a78bfa"), // lavender
			ui.Hex("#f27c8c"), // soft coral
		}
	default:
		palette = [6]ui.Color{
			ui.Hex("#2563eb"), // cobalt blue
			ui.Hex("#0f9f76"), // emerald teal
			ui.Hex("#d4623f"), // terracotta clay
			ui.Hex("#d98a1c"), // warm amber
			ui.Hex("#7c5cdb"), // iris violet
			ui.Hex("#d64b65"), // rose coral
		}
	}
	idx := slot % len(palette)
	if idx < 0 {
		idx += len(palette)
	}
	return palette[idx]
}

// chartHeader renders a unified single-row header with title + inline unit on the
// left and dot-swatch legend toggles on the right, wrapping cleanly on narrow widths.
func chartHeader(c *ui.Context, s *LineChartState, label, unit string, hideLegend, disabled bool) string {
	hasTitle := label != "" || unit != ""
	hasLegend := !hideLegend && len(s.data.Series) > 0
	if !hasTitle && !hasLegend {
		return ""
	}
	t := c.Theme()
	var highlighted string
	c.Key("header")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).GapX(12).GapY(6).Children(func() {
		if hasTitle {
			ui.Row(c).AlignItems(ui.Baseline).Gap(6).Children(func() {
				if label != "" {
					ui.Text(c, label).FontSize(theme.FontBody).FontWeight(600).TextColor(t.Text)
				}
				if unit != "" {
					ui.Text(c, unit).FontSize(11.5).FontWeight(500).TextColor(t.TextMuted.Alpha(.85))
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
	t := c.Theme()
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
						toggle.Background(t.Text.Alpha(.09))
					} else if toggle.Hovered() || toggle.FocusVisible() {
						bgAlpha := float32(.055)
						if t.Dark {
							bgAlpha = .085
						}
						toggle.Background(t.Text.Alpha(bgAlpha))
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
						dot.Border(1.5, t.TextMuted.Alpha(.55))
					}
					txt := ui.Text(c, series.Label).FontSize(theme.FontCaption).FontWeight(500).NoWrap()
					if visible {
						txt.TextColor(t.Text.Alpha(.88))
					} else {
						txt.TextColor(t.TextMuted.Alpha(.65)).Strikethrough()
					}
				})
				toggle.OnClick(func() { s.SetSeriesVisible(series.ID, visible) })
			}
		})
	}
	return highlighted
}

func chartReadoutDivider(c *ui.Context) {
	t := c.Theme()
	ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(.42))
}

func chartReadoutRow(c *ui.Context, color ui.Color, label, value string, showDot, boldLabel bool) {
	t := c.Theme()
	ui.Row(c).FillWidth().MinWidth(0).Wrap().GapX(8).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).MaxWidthPercent(100).Gap(8).AlignItems(ui.Center).Children(func() {
			if showDot {
				ui.Box(c).Width(7).Height(7).Radius(3.5).Background(color)
			}
			lbl := ui.Text(c, label).FontSize(theme.FontCaption).SingleLine().MinWidth(0)
			if boldLabel {
				lbl.FontWeight(600).TextColor(t.Text)
			} else {
				lbl.TextColor(t.TextMuted)
			}
		})
		ui.Text(c, value).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text).FontFeatures("tnum").SingleLine().MinWidth(0).MaxWidthPercent(100)
	})
}

// chartReadoutAnchorX places the floating readout beside the active crosshair
// (never directly covering the selected point) while clamping inside plot bounds.
func chartReadoutAnchorX(plotW, rawX, width float32) (x float32, align ui.Align) {
	effectiveW := plotW
	if effectiveW <= 0 {
		effectiveW = 480
	}
	const gapF = float32(.028)
	const marginF = float32(.015)
	widthF := width / effectiveW
	if widthF+2*marginF >= 1 {
		return .5, ui.Center
	}
	if rawX < .50 {
		target := rawX + gapF
		if target+widthF <= 1-marginF {
			return target, ui.Start
		}
		if rawX-gapF-widthF >= marginF {
			return rawX - gapF, ui.End
		}
		return max(marginF, 1-marginF-widthF), ui.Start
	}
	target := rawX - gapF
	if target-widthF >= marginF {
		return target, ui.End
	}
	if rawX+gapF+widthF <= 1-marginF {
		return rawX + gapF, ui.Start
	}
	return min(1-marginF, marginF+widthF), ui.End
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
	t := c.Theme()
	shadowColor := t.Text.Alpha(.11)
	switch theme.ModeOf(t) {
	case theme.AppearanceBlack:
		shadowColor = ui.RGBA(0, 0, 0, .6)
	case theme.AppearanceDark:
		shadowColor = ui.RGBA(0, 0, 0, .42)
	}
	panel.
		Clip().
		Padding(10, 12).
		Gap(6).
		Radius(8).
		Background(theme.OverlaySurfaceColor(t)).
		Border(1, theme.FloatingBorderColor(t)).
		Shadow(0, 4, 14, -2, shadowColor).
		Children(func() {
			ui.Text(c, s.data.Points[index].Label).FontSize(11.5).FontWeight(600).TextColor(t.Text).SingleLine()
			chartReadoutDivider(c)
			for k, series := range s.data.Series {
				if s.hidden[series.ID] {
					continue
				}
				value := i18n.Text(c, "lineMissing", nil)
				if v := series.Values[index]; !math.IsNaN(v) {
					value = format(v)
				}
				if geometry != nil {
					value = areaValue(c, s, geometry, k, index, format)
				}
				chartReadoutRow(c, s.lineColor(t, series), series.Label, value, true, false)
			}
			if geometry != nil && geometry.mode != AreaOverlay {
				chartReadoutDivider(c)
				value := i18n.Text(c, "lineMissing", nil)
				if geometry.complete[index] {
					value = format(geometry.total[index])
				}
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

func chartGridAlphas(t *ui.Theme) (gridAlpha, baseAlpha float32) {
	switch theme.ModeOf(t) {
	case theme.AppearanceBlack:
		return .24, .56
	case theme.AppearanceDark:
		return .32, .68
	default:
		return .38, .75
	}
}

func drawAxisGridH(p *ui.Painter, r ui.Rect, ticks []chart.Tick, t *ui.Theme) {
	gridAlpha, baseAlpha := chartGridAlphas(t)
	for _, tick := range ticks {
		y := chart.Y(r, tick.At)
		if tick.At <= 0.001 {
			p.Line(r.X, y, r.X+r.W, y, 1, t.Border.Alpha(baseAlpha))
		} else {
			drawDashedHLine(p, r.X, r.X+r.W, y, 1, 3, 3, t.Border.Alpha(gridAlpha))
		}
	}
}

func drawAxisGridV(p *ui.Painter, r ui.Rect, ticks []chart.Tick, t *ui.Theme) {
	gridAlpha, baseAlpha := chartGridAlphas(t)
	for _, tick := range ticks {
		x := chart.X(r, tick.At)
		if tick.At <= 0.001 {
			p.Line(x, r.Y, x, r.Y+r.H, 1, t.Border.Alpha(baseAlpha))
		} else {
			drawDashedVLine(p, x, r.Y, r.Y+r.H, 1, 3, 3, t.Border.Alpha(gridAlpha))
		}
	}
}
