package chart

import (
	"math"
	"slices"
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

func validChartRange(r *LineChartRange) bool {
	return r == nil || (lineFinite(r.Min) && lineFinite(r.Max) && r.Min < r.Max &&
		lineFinite(r.Max-r.Min) && max(math.Abs(r.Min), math.Abs(r.Max)) <= math.MaxFloat64/8)
}

func finishLinearScale(lo, hi float64, domain *LineChartRange, format func(float64) string) (chart.Linear, []chart.Tick) {
	if domain != nil {
		lo, hi = domain.Min, domain.Max
	}
	scale := chart.NewLinear(lo, hi)
	// Native nice scales and round ticks use decimal reciprocals. Keep tiny
	// domains in their original scale and label the endpoints.
	const minTickSpan = 4 * 0x1p-1022
	if domain == nil && hi-lo >= minTickSpan {
		scale = scale.Nice(4)
	}
	scale.Format = axisTickFormatter(scale, format)
	if scale.Hi-scale.Lo >= minTickSpan {
		if ticks := scale.Ticks(4); len(ticks) != 0 {
			if scale.Format == nil {
				ticks = trimDefaultTicks(ticks)
			}
			return scale, ticks
		}
	}
	format = scale.Format
	if format == nil {
		format = lineFormatValue
	}
	return scale, []chart.Tick{
		{At: scale.At(scale.Lo), Value: scale.Lo, Label: format(scale.Lo)},
		{At: scale.At(scale.Hi), Value: scale.Hi, Label: format(scale.Hi)},
	}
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

type axisMeasureKey struct {
	owner      any
	labelRev   uint64
	font       string
	locale     string
	horizontal bool
}

type plotAxisFit struct {
	plotW        float32
	winW         float32
	plotHoriz    bool
	measureKey   axisMeasureKey
	numericTicks []chart.Tick
	widths       []float32
	maxW         float32
	fittedW      float32
	fitted       []chart.Tick
}

func (f *plotAxisFit) reset() {
	f.measureKey = axisMeasureKey{}
	f.numericTicks = nil
	f.widths = nil
	f.maxW = 0
	f.fittedW = -1
	f.fitted = nil
}

func (f *plotAxisFit) estimatedWidth(c *ui.Context, root ui.Element, horizontal bool) float32 {
	winW, _ := c.Size()
	if f.plotW > 0 && f.winW == winW && f.plotHoriz == horizontal {
		return f.plotW
	}
	w := root.LayoutBounds().W
	if w <= 0 || f.winW != winW {
		w = winW
	}
	if w <= 0 {
		return 600
	}
	leftEstimate := float32(40)
	if horizontal {
		leftEstimate = 108
	}
	return max(float32(60), w-leftEstimate)
}

func (f *plotAxisFit) fitCategories(c *ui.Context, owner any, labelRev uint64, ticks []chart.Tick, plotW float32) ([]chart.Tick, []float32) {
	key := axisMeasureKey{
		owner:      owner,
		labelRev:   labelRev,
		font:       c.Theme().Font,
		locale:     c.Locale(),
		horizontal: false,
	}
	if len(ticks) <= 1 {
		f.measureKey, f.numericTicks, f.widths, f.maxW, f.fittedW, f.fitted = key, nil, nil, 0, plotW, ticks
		return ticks, nil
	}
	if f.measureKey != key || len(f.widths) != len(ticks) {
		// Allocate a fresh slice so any Draw callback from an earlier pass keeps
		// its own immutable measurement snapshot.
		widths := make([]float32, len(ticks))
		maxW := float32(0)
		for i, tick := range ticks {
			w, _ := c.MeasureText(0, ui.Span{Text: tick.Label, Size: theme.FontMicro, Features: "tnum"})
			widths[i] = w
			maxW = max(maxW, w)
		}
		f.measureKey = key
		f.numericTicks = nil
		f.widths = widths
		f.maxW = maxW
		f.fittedW = -1
	}
	if f.fittedW == plotW && f.fitted != nil {
		return f.fitted, f.widths
	}
	f.fitted = selectCategoryTicks(ticks, f.widths, plotW)
	f.fittedW = plotW
	return f.fitted, f.widths
}

func (f *plotAxisFit) fitNumericBottom(c *ui.Context, owner any, ticks []chart.Tick, plotW float32) ([]chart.Tick, []float32) {
	key := axisMeasureKey{
		owner:      owner,
		font:       c.Theme().Font,
		locale:     c.Locale(),
		horizontal: true,
	}
	if len(ticks) <= 1 {
		f.measureKey, f.numericTicks, f.widths, f.maxW, f.fittedW, f.fitted = key, nil, nil, 0, plotW, ticks
		return ticks, nil
	}
	if f.measureKey != key || !slices.Equal(f.numericTicks, ticks) || len(f.widths) != len(ticks) {
		widths := make([]float32, len(ticks))
		maxW := float32(0)
		for i, tick := range ticks {
			w, _ := c.MeasureText(0, ui.Span{Text: tick.Label, Size: theme.FontMicro, Features: "tnum"})
			widths[i] = w
			maxW = max(maxW, w)
		}
		f.measureKey = key
		f.numericTicks = slices.Clone(ticks)
		f.widths = widths
		f.maxW = maxW
		f.fittedW = -1
	}
	if f.fittedW == plotW && f.fitted != nil {
		return f.fitted, f.widths
	}
	f.fitted = selectCategoryTicks(ticks, f.widths, plotW)
	f.fittedW = plotW
	return f.fitted, f.widths
}

func (f *plotAxisFit) fitTrendX(c *ui.Context, owner any, labelRev uint64, points []LineChartPoint, xs []float32, regular bool, plotW float32) ([]chart.Tick, []float32, float32) {
	if len(points) == 0 {
		f.reset()
		return nil, nil, 0
	}
	key := axisMeasureKey{
		owner:    owner,
		labelRev: labelRev,
		font:     c.Theme().Font,
		locale:   c.Locale(),
	}
	if len(points) == 1 {
		out := []chart.Tick{{At: xs[0], Label: points[0].Label}}
		f.measureKey, f.numericTicks, f.widths, f.maxW, f.fittedW, f.fitted = key, nil, nil, 0, plotW, out
		return out, nil, 0
	}
	if f.measureKey != key || len(f.widths) != len(points) {
		// Allocate a fresh slice so any Draw callback from an earlier pass keeps
		// its own immutable measurement snapshot.
		widths := make([]float32, len(points))
		maxW := float32(0)
		for i, p := range points {
			w, _ := c.MeasureText(0, ui.Span{Text: p.Label, Size: theme.FontMicro, Features: "tnum"})
			widths[i] = w
			maxW = max(maxW, w)
		}
		f.measureKey = key
		f.numericTicks = nil
		f.widths = widths
		f.maxW = maxW
		f.fittedW = -1
	}
	if f.fittedW == plotW && f.fitted != nil {
		return f.fitted, f.widths, f.maxW
	}
	f.fitted = selectTrendXTicks(points, xs, f.widths, f.maxW, regular, plotW)
	f.fittedW = plotW
	return f.fitted, f.widths, f.maxW
}

func selectCategoryTicks(ticks []chart.Tick, widths []float32, plotW float32) []chart.Tick {
	n := len(ticks)
	if n <= 1 || plotW <= 0 || len(widths) < n {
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
	tol := 1e-6 * math.Abs(dx)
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
	if n == 1 || len(xs) < n || len(widths) < n {
		return []chart.Tick{{At: xs[0], Label: points[0].Label}}
	}
	if plotW <= 0 {
		plotW = 600
	}
	const minGap = float32(6)
	minPitch := max(maxW+minGap, 28)
	last := n - 1
	spanPx := (xs[last] - xs[0]) * plotW
	endNeed := (widths[0]+widths[last])/2 + minGap
	if regular && n >= 3 {
		if spanPx <= 0 {
			return []chart.Tick{{At: xs[0], Label: points[0].Label}}
		}
		unitPx := spanPx / float32(last)
		minStep := max(1, int(math.Ceil(float64(minPitch/unitPx))))
		densityStep := max(1, (last+7)/8)
		baseStep := max(minStep, densityStep)
		if baseStep >= last {
			if spanPx < endNeed {
				return []chart.Tick{{At: xs[0], Label: points[0].Label}}
			}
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
		needEnd := (widths[i]+widths[last])/2 + minGap
		if (xs[i]-xs[lastIdx])*plotW >= needPrev && (xs[last]-xs[i])*plotW >= needEnd {
			out = append(out, chart.Tick{At: xs[i], Label: points[i].Label})
			lastIdx = i
		}
	}
	if (xs[last]-xs[lastIdx])*plotW >= (widths[lastIdx]+widths[last])/2+minGap {
		out = append(out, chart.Tick{At: xs[last], Label: points[last].Label})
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

func (f *plotAxisFit) observePlotWidth(r ui.Rect, winW float32, horizontal bool, rendered []chart.Tick, next func(float32) []chart.Tick) bool {
	if r.W <= 0 {
		return false
	}
	if f.plotW == r.W && f.winW == winW && f.plotHoriz == horizontal {
		return false
	}
	f.plotW, f.winW, f.plotHoriz = r.W, winW, horizontal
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

func newChartReadout(c *ui.Context, s *LineChartState, geometry *areaChartGeometry, index int, format func(float64) string, target *readoutRow, reverseStack bool) chartReadout {
	t := theme.TokensFor(c.Theme())
	title := s.data.Points[index].Label
	rows := make([]readoutRow, 0, len(s.data.Series)+2)
	addSeries := func(series LineChartSeries) {
		if !s.hidden[series.ID] {
			value := chartSeriesValue(c, series.Values[index], geometry, index, format)
			rows = append(rows, readoutRow{label: series.Label, value: value, color: s.lineColor(t, series)})
		}
	}
	if reverseStack {
		// Vertical stacks place positive bands upward from 0 (highest index on top)
		// and negative bands downward from 0 (lowest index closest to 0).
		for k := len(s.data.Series) - 1; k >= 0; k-- {
			series := s.data.Series[k]
			if v := series.Values[index]; !math.IsNaN(v) && v > 0 {
				addSeries(series)
			}
		}
		for _, series := range s.data.Series {
			if v := series.Values[index]; math.IsNaN(v) || v <= 0 {
				addSeries(series)
			}
		}
	} else {
		for _, series := range s.data.Series {
			addSeries(series)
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
