package chart

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	thresholdGap   = 3
	thresholdInset = 4
)

type trendThreshold struct {
	value         float64
	top           float32
	label         string
	rule, ink     style.Color
	width, height float32
}

type thresholdScratch struct {
	values   []float64
	labels   []string
	filtered []chartcore.VisibleThreshold
	widths   []float32
	heights  []float32
	tops     []float32
}

func (s *thresholdScratch) fillValues(thresholds []LineChartThreshold) []float64 {
	if len(thresholds) == 0 {
		return nil
	}
	s.values = chartcore.ResizeSlice(s.values, len(thresholds))
	for i, th := range thresholds {
		s.values[i] = th.Value
	}
	return s.values
}

type formattedThresholds struct {
	items  []chartcore.VisibleThreshold
	colors []style.Color
}

type measuredThresholds struct {
	items []trendThreshold
}

func (s *thresholdScratch) filterAndFormat(thresholds []LineChartThreshold, scale chartcore.Linear, format func(float64) string) *formattedThresholds {
	clear(s.filtered)
	if len(thresholds) == 0 {
		clear(s.labels)
		return nil
	}
	n := len(thresholds)
	s.values = chartcore.ResizeSlice(s.values, n)
	s.labels = chartcore.ResizeSlice(s.labels, n)
	for i, v := range thresholds {
		s.values[i], s.labels[i] = v.Value, v.Label
	}
	s.filtered = chartcore.FilterThresholds(s.filtered, s.values, s.labels, scale, format)
	if len(s.filtered) == 0 {
		return nil
	}
	items := make([]chartcore.VisibleThreshold, len(s.filtered))
	copy(items, s.filtered)
	colors := make([]style.Color, len(items))
	for i, f := range items {
		colors[i] = thresholds[f.Index].Color
	}
	return &formattedThresholds{items: items, colors: colors}
}

func measureFormattedThresholds(src *formattedThresholds, t *theme.Tokens) *measuredThresholds {
	if src == nil || len(src.items) == 0 {
		return nil
	}
	font := style.Of(style.Font(t.Typography.UIFont), style.FontSize(max(float32(10), t.Typography.Micro-.5)), style.FontWeight(500), style.FontFeatures("tnum"))
	visible := make([]trendThreshold, len(src.items))
	for i, f := range src.items {
		rule, ink := src.colors[i], src.colors[i]
		if rule == (style.Color{}) {
			rule, ink = t.Chart.Threshold, t.Status.Warning.Text
		}
		l := ui.ShapeText(f.Label, font, 0)
		visible[i] = trendThreshold{
			value:  f.Value,
			label:  f.Label,
			rule:   rule,
			ink:    ink,
			width:  float32(math.Ceil(float64(l.Width))) + 14,
			height: float32(math.Ceil(float64(l.Height))) + 6,
		}
	}
	return &measuredThresholds{items: visible}
}

// layoutMeasured places pre-measured threshold badges for size without repeating
// filtering, formatting, sorting, or text shaping on resize.
func (scratch *thresholdScratch) layoutMeasured(measured []trendThreshold, scale chartcore.Linear, size ui.Size) ([]trendThreshold, float32, bool) {
	n := len(measured)
	if n == 0 {
		return nil, 0, false
	}
	scratch.values = chartcore.ResizeSlice(scratch.values, n)
	scratch.widths = chartcore.ResizeSlice(scratch.widths, n)
	scratch.heights = chartcore.ResizeSlice(scratch.heights, n)
	scratch.tops = chartcore.ResizeSlice(scratch.tops, n)
	for i, b := range measured {
		scratch.values[i], scratch.widths[i], scratch.heights[i] = b.value, b.width, b.height
	}
	strip, below := chartcore.LayoutThresholds(scratch.tops, scratch.values, scratch.widths, scratch.heights, scale, size.Width, size.Height, thresholdGap, thresholdInset, readoutMinWidth, trendReadoutInset)
	if below {
		return measured, strip, true
	}
	placed := make([]trendThreshold, n)
	copy(placed, measured)
	for i := range placed {
		placed[i].top = scratch.tops[i]
	}
	return placed, strip, below
}

func (b trendThreshold) badge(t *theme.Tokens) ui.Element {
	bg := theme.Composite(t.Surface.Overlay, t.Surface.Canvas)
	return ui.Text(b.label).Style(style.FontSize(max(float32(10), t.Typography.Micro-0.5)), style.FontWeight(500), style.FontFeatures("tnum"), style.TextColor(b.ink), style.Background(bg), style.BorderWidth(1), style.BorderColor(t.Border.Floating), style.Radius(t.Radius.Small), style.Padding(2, 6)).IgnoreInput(true)
}
