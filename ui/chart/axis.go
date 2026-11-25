package chart

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Fixed decimal labels for extreme domains can consume the entire plot.
func axisTickFormatter(axis chart.Linear, format func(float64) string) func(float64) string {
	if format == nil && (axis.Hi-axis.Lo < 1e-6 || max(math.Abs(axis.Lo), math.Abs(axis.Hi)) >= 1e12) {
		return lineFormatValue
	}
	return format
}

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

const (
	readoutMinWidth  = 184
	readoutPaddingX  = 12
	readoutRowGap    = 8
	readoutDotSize   = 7
	readoutTitleSize = 11.5
)

type readoutRow struct {
	label, value string
	color        ui.Color
	total        bool
}

func (row readoutRow) render(c *ui.Context, t theme.Tokens) {
	ui.Row(c).FillWidth().MinWidth(0).Wrap().GapX(readoutRowGap).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Grow(1).MinWidth(0).MaxWidthPercent(100).Gap(readoutRowGap).AlignItems(ui.Center).Children(func() {
			if !row.total {
				ui.Box(c).Size(readoutDotSize, readoutDotSize).Shrink(0).Radius(readoutDotSize / 2.0).Background(row.color)
			}
			lbl := ui.Text(c, row.label).FontSize(theme.FontCaption).SingleLine().MinWidth(0)
			if row.total {
				lbl.FontWeight(600).TextColor(t.Text.Primary)
			} else {
				lbl.TextColor(t.Text.Secondary)
			}
		})
		ui.Text(c, row.value).FontSize(theme.FontCaption).FontWeight(600).TextColor(t.Text.Primary).FontFeatures("tnum").SingleLine().MinWidth(0).MaxWidthPercent(100)
	})
}

type chartReadout struct {
	title          string
	rows           []readoutRow
	preferredWidth float32
}

func newChartReadout(c *ui.Context, s *LineChartState, geometry *areaChartGeometry, index int, format func(float64) string, target *readoutRow) chartReadout {
	t := theme.TokensFor(c.Theme())
	title := s.data.Points[index].Label
	rows := make([]readoutRow, 0, len(s.data.Series)+2)
	for _, series := range s.data.Series {
		if !s.hidden[series.ID] {
			value := chartSeriesValue(c, series.Values[index], geometry, index, format)
			rows = append(rows, readoutRow{label: series.Label, value: value, color: s.lineColor(t, series)})
		}
	}
	if geometry != nil && geometry.mode != AreaOverlay {
		rows = append(rows, readoutRow{label: i18n.Text(c, "areaTotal", nil), value: stackTotal(c, geometry, index, format), total: true})
	}
	if target != nil {
		rows = append(rows, *target)
	}

	width, _ := c.MeasureText(0, ui.Span{Text: title, Size: readoutTitleSize, Weight: 600})
	for _, row := range rows {
		label := ui.Span{Text: row.label, Size: theme.FontCaption}
		dotWidth := float32(readoutDotSize + readoutRowGap)
		if row.total {
			label.Weight = 600
			dotWidth = 0
		}
		labelWidth, _ := c.MeasureText(0, label)
		valueWidth, _ := c.MeasureText(0, ui.Span{Text: row.value, Size: theme.FontCaption, Weight: 600, Features: "tnum"})
		width = max(width, dotWidth+labelWidth+readoutRowGap+valueWidth)
	}
	// Keep compact readings steady and allow for the border and pixel rounding.
	return chartReadout{title: title, rows: rows, preferredWidth: max(readoutMinWidth, width+2*readoutPaddingX+4)}
}

func (r chartReadout) render(c *ui.Context, panel ui.Element) {
	t := theme.TokensFor(c.Theme())
	t.ApplyFloating(panel)
	if t.Mode != theme.AppearanceBlack {
		// Keep the chart's existing shadow around the clipped readout.
		t.Shadow.Floating.Apply(panel)
	}
	panel.
		Clip().
		Padding(10, readoutPaddingX).
		Gap(6).
		Children(func() {
			ui.Text(c, r.title).FontSize(readoutTitleSize).FontWeight(600).TextColor(t.Text.Primary).SingleLine()
			chartReadoutDivider(c)
			for _, row := range r.rows {
				if row.total {
					chartReadoutDivider(c)
				}
				row.render(c, t)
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
