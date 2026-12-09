package chart

import (
	"math"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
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
	font       ui.Font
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
	tok := theme.TokensOf(c)
	key := axisMeasureKey{
		owner:      owner,
		labelRev:   labelRev,
		font:       ui.Font{Family: tok.Typography.UIFont, Size: tok.Typography.Micro, Features: "tnum", Lang: c.Locale()},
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
			w, _ := c.MeasureText(0, ui.Span{Text: tick.Label, Font: key.font.Family, Size: key.font.Size, Features: key.font.Features, Lang: key.font.Lang})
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
	tok := theme.TokensOf(c)
	key := axisMeasureKey{
		owner:      owner,
		font:       ui.Font{Family: tok.Typography.UIFont, Size: tok.Typography.Micro, Features: "tnum", Lang: c.Locale()},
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
			w, _ := c.MeasureText(0, ui.Span{Text: tick.Label, Font: key.font.Family, Size: key.font.Size, Features: key.font.Features, Lang: key.font.Lang})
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
	tok := theme.TokensOf(c)
	if len(points) == 0 {
		f.reset()
		return nil, nil, 0
	}
	key := axisMeasureKey{
		owner:    owner,
		labelRev: labelRev,
		font:     ui.Font{Family: tok.Typography.UIFont, Size: tok.Typography.Micro, Features: "tnum", Lang: c.Locale()},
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
			w, _ := c.MeasureText(0, ui.Span{Text: p.Label, Font: key.font.Family, Size: key.font.Size, Features: key.font.Features, Lang: key.font.Lang})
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
		t.Mode = theme.AppearanceDark
	}
	return t.ToneFromSeed(color)
}

// chartHeader renders a unified single-row header with title + inline unit on the
// left and dot-swatch legend toggles on the right, wrapping cleanly on narrow widths.
func chartHeader(c *ui.Context, s *LineChartState, label, unit string, hideLegend, disabled, reduceMotion bool) string {
	return chartHeaderWithCallback(c, s, label, unit, hideLegend, disabled, reduceMotion, nil)
}

func chartHeaderWithCallback(c *ui.Context, s *LineChartState, label, unit string, hideLegend, disabled, reduceMotion bool, onVisibility func(string, bool)) string {
	return chartHeaderWithTarget(c, s, label, unit, hideLegend, disabled, reduceMotion, "", onVisibility)
}

func chartHeaderWithTarget(c *ui.Context, s *LineChartState, label, unit string, hideLegend, disabled, reduceMotion bool, targetLabel string, onVisibility func(string, bool)) string {
	hasTitle := label != "" || unit != ""
	hasLegend := !hideLegend && (len(s.data.Series) > 0 || targetLabel != "")
	if !hasTitle && !hasLegend {
		return ""
	}
	t := theme.TokensOf(c)
	var highlighted string
	c.Key("header")
	ui.Row(c).FillWidth().MinWidth(0).Wrap().Justify(ui.SpaceBetween).AlignItems(ui.Center).GapX(12).GapY(6).Children(func() {
		if hasTitle {
			ui.Row(c).AlignItems(ui.Baseline).Gap(6).Children(func() {
				if label != "" {
					ui.Text(c, label).FontSize(t.Typography.Body).FontWeight(600).TextColor(t.Text.Primary)
				}
				if unit != "" {
					ui.Text(c, unit).FontSize(t.Typography.Caption - 0.5).FontWeight(500).TextColor(t.Text.Tertiary)
				}
			})
		}
		if hasLegend {
			highlighted = chartLegendWithCallback(c, s, disabled, reduceMotion, targetLabel, onVisibility)
		}
	})
	return highlighted
}

func chartLegendWithCallback(c *ui.Context, s *LineChartState, disabled, reduceMotion bool, targetLabel string, onVisibility func(string, bool)) string {
	t := theme.TokensOf(c)
	borderControl := t.Border.Control
	captionSize := t.Typography.Caption
	textPrimary := t.Text.Primary
	textMuted := t.Text.Muted
	var hoveredID, focusedID string
	c.Key("legend")
	ui.Row(c).Wrap().GapX(4).GapY(4).AlignItems(ui.Center).Children(func() {
		for _, series := range s.data.Series {
			visible := !s.hidden[series.ID]
			c.Key(series.ID)
			color := s.lineColor(t, series)
			toggle := button.ToggleButton(c, &visible, series.Label, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					Disabled:     disabled,
					ReduceMotion: reduceMotion,
				},
				Content: func() {
					dot := ui.Box(c).Width(8).Height(8).Radius(theme.RadiusPill)
					if visible {
						dot.Background(color)
					} else {
						dot.Border(1.5, borderControl)
					}
					txt := ui.Text(c, series.Label).FontSize(captionSize).FontWeight(500).NoWrap()
					if visible {
						txt.TextColor(textPrimary)
					} else {
						txt.TextColor(textMuted).Strikethrough()
					}
				},
			}).Tooltip(i18n.Text(c, "lineLegendHelp", nil)).
				Padding(3, 8).
				Radius(t.Radius.Control).
				Gap(6)
			if visible {
				// Legend items rest quietly when visible; active state is shown by the swatch.
				bg, edge := ui.Transparent, ui.Transparent
				if !disabled && !toggle.IsDisabled() {
					switch {
					case toggle.Pressed():
						bg = t.Action.GhostPressed
						if t.Mode == theme.AppearanceBlack || t.HighContrast {
							edge = t.Action.GhostBorderPressed
						}
					case toggle.Hovered():
						bg = t.Action.GhostHover
						if t.Mode == theme.AppearanceBlack || t.HighContrast {
							edge = t.Action.GhostBorderHover
						}
					}
					if t.Mode == theme.AppearanceBlack && (toggle.Hovered() || toggle.Pressed()) {
						bg = t.Surface.Canvas
					}
				}
				toggle.Background(bg).Border(theme.BorderWidthBase, edge)
			}
			if !disabled && !toggle.IsDisabled() {
				if toggle.Hovered() && hoveredID == "" {
					hoveredID = series.ID
				} else if toggle.FocusVisible() && focusedID == "" {
					focusedID = series.ID
				}
			}
			seriesID := series.ID
			toggle.OnClick(func() {
				before := s.SeriesVisible(seriesID)
				if s.SetSeriesVisible(seriesID, visible) {
					after := s.SeriesVisible(seriesID)
					if onVisibility != nil && before != after {
						onVisibility(seriesID, after)
					}
				}
			})
		}
		if targetLabel != "" {
			ui.Row(c.Key("target-legend")).Padding(3, 8).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Box(c).Width(12).Height(2).Radius(theme.RadiusPill).Background(t.Chart.Threshold)
				ui.Text(c, targetLabel).FontSize(t.Typography.Caption).FontWeight(500).TextColor(t.Text.Secondary).NoWrap()
			})
		}
	})
	if hoveredID != "" {
		return hoveredID
	}
	return focusedID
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

func drawAxisGridH(p *ui.Painter, r ui.Rect, ticks []chart.Tick, baseline, grid ui.Color) {
	for _, tick := range ticks {
		y := chart.Y(r, tick.At)
		if tick.At <= 0.001 || tick.Value == 0 {
			p.Line(r.X, y, r.X+r.W, y, 1, baseline)
		} else {
			drawDashedHLine(p, r.X, r.X+r.W, y, 1, 3, 3, grid)
		}
	}
}

func drawAxisGridV(p *ui.Painter, r ui.Rect, ticks []chart.Tick, baseline, grid ui.Color) {
	for _, tick := range ticks {
		x := chart.X(r, tick.At)
		if tick.At <= 0.001 || tick.Value == 0 {
			p.Line(x, r.Y, x, r.Y+r.H, 1, baseline)
		} else {
			drawDashedVLine(p, x, r.Y, r.Y+r.H, 1, 3, 3, grid)
		}
	}
}
