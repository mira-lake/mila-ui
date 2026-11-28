package chart

import (
	"math"
	"strings"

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

func trimDecimalZero(label string) string {
	if !strings.ContainsRune(label, '.') || strings.ContainsAny(label, "eE") {
		return label
	}
	trimmed := strings.TrimRight(label, "0")
	trimmed = strings.TrimRight(trimmed, ".")
	if trimmed == "-0" {
		return "0"
	}
	return trimmed
}

func trimDefaultTicks(ticks []chart.Tick) []chart.Tick {
	for i := range ticks {
		ticks[i].Label = trimDecimalZero(ticks[i].Label)
	}
	return ticks
}

type plotAxisFit struct {
	owner      any
	plotW      float32
	winW       float32
	rev        uint64
	horizontal bool
	widths     []float32
	maxW       float32
	fittedW    float32
	fitted     []chart.Tick
}

func (f *plotAxisFit) reset() {
	f.owner = nil
	f.rev = 0
	f.widths = nil
	f.maxW = 0
	f.fittedW = -1
	f.fitted = nil
}

func (f *plotAxisFit) estimatedWidth(c *ui.Context, root ui.Element) float32 {
	winW, _ := c.Size()
	if f.plotW > 0 && f.winW == winW {
		return f.plotW
	}
	w := root.LayoutBounds().W
	if w <= 0 || f.winW != winW {
		w = winW
	}
	if w <= 0 {
		return 600
	}
	return max(float32(60), w-40)
}

func (f *plotAxisFit) fitCategories(c *ui.Context, owner any, rev uint64, ticks []chart.Tick, plotW float32) []chart.Tick {
	if len(ticks) <= 1 {
		f.owner, f.rev, f.horizontal, f.fittedW, f.fitted = owner, rev, false, plotW, ticks
		return ticks
	}
	if f.owner != owner || f.rev != rev || f.horizontal || len(f.widths) != len(ticks) {
		if cap(f.widths) < len(ticks) {
			f.widths = make([]float32, len(ticks))
		} else {
			f.widths = f.widths[:len(ticks)]
		}
		f.maxW = 0
		for i, tick := range ticks {
			w, _ := c.MeasureText(0, ui.Span{Text: tick.Label, Size: theme.FontMicro, Features: "tnum"})
			f.widths[i] = w
			f.maxW = max(f.maxW, w)
		}
		f.owner = owner
		f.rev = rev
		f.horizontal = false
		f.fittedW = -1
	}
	if f.fittedW == plotW && f.fitted != nil {
		return f.fitted
	}
	f.fitted = selectCategoryTicks(ticks, f.widths, plotW)
	f.fittedW = plotW
	return f.fitted
}

func (f *plotAxisFit) fitTrendX(c *ui.Context, owner any, rev uint64, points []LineChartPoint, xs []float32, regular bool, plotW float32) []chart.Tick {
	if len(points) == 0 {
		f.reset()
		return nil
	}
	if len(points) == 1 {
		out := []chart.Tick{{At: xs[0], Label: points[0].Label}}
		f.owner, f.rev, f.fittedW, f.fitted = owner, rev, plotW, out
		return out
	}
	if f.owner != owner || f.rev != rev || len(f.widths) != len(points) {
		if cap(f.widths) < len(points) {
			f.widths = make([]float32, len(points))
		} else {
			f.widths = f.widths[:len(points)]
		}
		f.maxW = 0
		for i, p := range points {
			w, _ := c.MeasureText(0, ui.Span{Text: p.Label, Size: theme.FontMicro, Features: "tnum"})
			f.widths[i] = w
			f.maxW = max(f.maxW, w)
		}
		f.owner = owner
		f.rev = rev
		f.fittedW = -1
	}
	if f.fittedW == plotW && f.fitted != nil {
		return f.fitted
	}
	f.fitted = selectTrendXTicks(points, xs, f.widths, f.maxW, regular, plotW)
	f.fittedW = plotW
	return f.fitted
}

func fitNumericBottomTicks(c *ui.Context, ticks []chart.Tick, plotW float32) []chart.Tick {
	if len(ticks) <= 1 || plotW <= 0 {
		return ticks
	}
	var inline [12]float32
	widths := inline[:0]
	if len(ticks) > len(inline) {
		widths = make([]float32, 0, len(ticks))
	}
	for _, tick := range ticks {
		w, _ := c.MeasureText(0, ui.Span{Text: tick.Label, Size: theme.FontMicro, Features: "tnum"})
		widths = append(widths, w)
	}
	return selectCategoryTicks(ticks, widths, plotW)
}

func selectCategoryTicks(ticks []chart.Tick, widths []float32, plotW float32) []chart.Tick {
	n := len(ticks)
	if n <= 1 || plotW <= 0 {
		return ticks
	}
	const minGap = float32(8)
	for step := 1; step < n; step++ {
		fits := true
		for i := step; i < n; i += step {
			prev := i - step
			need := (widths[prev]+widths[i])/2 + minGap
			if (ticks[i].At-ticks[prev].At)*plotW < need {
				fits = false
				break
			}
		}
		if fits {
			if step == 1 {
				return ticks
			}
			out := make([]chart.Tick, 0, (n+step-1)/step)
			for i := 0; i < n; i += step {
				out = append(out, ticks[i])
			}
			return out
		}
	}
	return ticks[:1]
}

func isRegularX(points []LineChartPoint) bool {
	if len(points) < 3 {
		return true
	}
	dx := points[1].X - points[0].X
	if dx <= 0 {
		return false
	}
	tol := 1e-6 * max(1, math.Abs(dx))
	for i := 2; i < len(points); i++ {
		if math.Abs((points[i].X-points[i-1].X)-dx) > tol {
			return false
		}
	}
	return true
}

func selectTrendXTicks(points []LineChartPoint, xs []float32, widths []float32, maxW float32, regular bool, plotW float32) []chart.Tick {
	n := len(points)
	if n == 0 {
		return nil
	}
	if n == 1 {
		return []chart.Tick{{At: xs[0], Label: points[0].Label}}
	}
	if plotW <= 0 {
		plotW = 600
	}
	const minGap = float32(6)
	minPitch := max(maxW+minGap, 28)
	if regular && n >= 3 {
		last := n - 1
		spanPx := (xs[last] - xs[0]) * plotW
		if spanPx <= 0 {
			return []chart.Tick{{At: xs[0], Label: points[0].Label}}
		}
		unitPx := spanPx / float32(last)
		minStep := max(1, int(math.Ceil(float64(minPitch/unitPx))))
		densityStep := max(1, (last+7)/8)
		baseStep := max(minStep, densityStep)
		if baseStep >= last {
			return []chart.Tick{
				{At: xs[0], Label: points[0].Label},
				{At: xs[last], Label: points[last].Label},
			}
		}
		step := baseStep
		maxSearch := min(last-1, baseStep+max(2, baseStep/2))
		for d := baseStep; d <= maxSearch; d++ {
			if last%d == 0 && last/d >= 3 {
				step = d
				break
			}
		}
		out := make([]chart.Tick, 0, last/step+1)
		for i := 0; i < n; i += step {
			out = append(out, chart.Tick{At: xs[i], Label: points[i].Label})
		}
		return out
	}
	out := []chart.Tick{{At: xs[0], Label: points[0].Label}}
	lastIdx := 0
	for i := 1; i < n-1; i++ {
		needPrev := (widths[lastIdx]+widths[i])/2 + minGap
		needEnd := (widths[i]+widths[n-1])/2 + minGap
		if (xs[i]-xs[lastIdx])*plotW >= needPrev && (xs[n-1]-xs[i])*plotW >= needEnd {
			out = append(out, chart.Tick{At: xs[i], Label: points[i].Label})
			lastIdx = i
		}
	}
	if (xs[n-1]-xs[lastIdx])*plotW >= (widths[lastIdx]+widths[n-1])/2+minGap || len(out) == 1 {
		out = append(out, chart.Tick{At: xs[n-1], Label: points[n-1].Label})
	}
	return out
}

func sameTickSlice(a, b []chart.Tick) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].At != b[i].At || a[i].Label != b[i].Label {
			return false
		}
	}
	return true
}

func (f *plotAxisFit) observePlotWidth(r ui.Rect, winW float32, rendered []chart.Tick, next func(float32) []chart.Tick) bool {
	if r.W <= 0 {
		return false
	}
	if f.plotW == r.W && f.winW == winW {
		return false
	}
	f.plotW, f.winW = r.W, winW
	return !sameTickSlice(rendered, next(r.W))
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
