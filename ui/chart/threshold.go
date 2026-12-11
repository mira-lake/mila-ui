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

func (s *thresholdScratch) filter(thresholds []LineChartThreshold, scale chartcore.Linear, format func(float64) string, t theme.Tokens) []trendThreshold {
	if len(thresholds) == 0 {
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
	visible := make([]trendThreshold, len(s.filtered))
	for i, f := range s.filtered {
		src := thresholds[f.Index]
		rule, ink := src.Color, src.Color
		if rule == (style.Color{}) {
			rule, ink = t.Chart.Threshold, t.Status.Warning.Text
		}
		visible[i] = trendThreshold{value: f.Value, label: f.Label, rule: rule, ink: ink}
	}
	return visible
}

// placeThresholds keeps badges above their rules where possible. In descending
// value order, push collisions down, then pack back from the bottom edge.
// The returned strip stays clear for labels even while inspecting the last point.
func (scratch *thresholdScratch) layout(labels []trendThreshold, scale chartcore.Linear, t theme.Tokens, size ui.Size) (float32, bool) {
	n := len(labels)
	if n == 0 {
		return 0, false
	}
	scratch.values = chartcore.ResizeSlice(scratch.values, n)
	scratch.widths = chartcore.ResizeSlice(scratch.widths, n)
	scratch.heights = chartcore.ResizeSlice(scratch.heights, n)
	scratch.tops = chartcore.ResizeSlice(scratch.tops, n)
	font := style.Of(style.Font(t.Typography.UIFont), style.FontSize(max(float32(10), t.Typography.Micro-.5)), style.FontWeight(500), style.FontFeatures("tnum"))
	for i := range labels {
		b := &labels[i]
		l := ui.ShapeText(b.label, font, 0)
		b.width, b.height = float32(math.Ceil(float64(l.Width)))+14, float32(math.Ceil(float64(l.Height)))+6
		scratch.values[i], scratch.widths[i], scratch.heights[i] = b.value, b.width, b.height
	}
	strip, below := chartcore.LayoutThresholds(scratch.tops, scratch.values, scratch.widths, scratch.heights, scale, size.Width, size.Height, thresholdGap, thresholdInset, readoutMinWidth, trendReadoutInset)
	for i := range labels {
		labels[i].top = scratch.tops[i]
	}
	return strip, below
}

func (b trendThreshold) badge(t theme.Tokens) ui.Element {
	bg := theme.Composite(t.Surface.Overlay, t.Surface.Canvas)
	return ui.Text(b.label).Style(style.FontSize(max(float32(10), t.Typography.Micro-0.5)), style.FontWeight(500), style.FontFeatures("tnum"), style.TextColor(b.ink), style.Background(bg), style.BorderWidth(1), style.BorderColor(t.Border.Floating), style.Radius(t.Radius.Small), style.Padding(2, 6)).IgnoreInput(true)
}
