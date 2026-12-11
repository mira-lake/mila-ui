package chart

import (
	"math"
	"strconv"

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
	rule, ink     ui.Color
	width, height float32
}

func thresholdBadgeKey(index int, label string) string {
	return "threshold-" + strconv.Itoa(index) + "-" + label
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
		if rule == (ui.Color{}) {
			rule, ink = t.Chart.Threshold, t.Status.Warning.Text
		}
		visible[i] = trendThreshold{value: f.Value, label: f.Label, rule: rule, ink: ink}
	}
	return visible
}

// placeThresholds keeps badges above their rules where possible. In descending
// value order, push collisions down, then pack back from the bottom edge.
// The returned strip stays clear for labels even while inspecting the last point.
func placeThresholds(c *ui.Context, scratch *thresholdScratch, labels []trendThreshold, scale chartcore.Linear, t theme.Tokens) (strip float32, below bool) {
	if len(labels) == 0 {
		return 0, false
	}
	layer := ui.Box(c.Key("thresholds")).Absolute().Fill().ZIndex(1).IgnoreInput(true)
	plot := layer.LayoutBounds()
	badges := make([]ui.Element, len(labels))
	layer.Children(func() {
		// Only these unwrapped badges feed the fit calculation. Keep their
		// native layout when the wrapping key below the plot is visible.
		n := len(labels)
		scratch.values = chartcore.ResizeSlice(scratch.values, n)
		scratch.widths = chartcore.ResizeSlice(scratch.widths, n)
		scratch.heights = chartcore.ResizeSlice(scratch.heights, n)
		scratch.tops = chartcore.ResizeSlice(scratch.tops, n)
		for i := range labels {
			b := &labels[i]
			badges[i] = b.badge(c.Key(thresholdBadgeKey(i, b.label)), t).
				Absolute().Right(thresholdInset).Top(0).NoWrap()
			bounds := badges[i].LayoutBounds()
			b.width, b.height = bounds.W, bounds.H
			scratch.values[i], scratch.widths[i], scratch.heights[i] = b.value, b.width, b.height
		}
		strip, below = chartcore.LayoutThresholds(scratch.tops, scratch.values, scratch.widths, scratch.heights, scale, plot.W, plot.H, thresholdGap, thresholdInset, readoutMinWidth, trendReadoutInset)
		for i := range labels {
			labels[i].top = scratch.tops[i]
			if below {
				badges[i].Invisible()
			} else {
				badges[i].Top(labels[i].top)
			}
		}
	})

	services := c.Services()
	layer.DrawOver(func(_ *ui.Painter, r ui.Rect) {
		if math.Abs(float64(plot.W-r.W)) > 0.5 || math.Abs(float64(plot.H-r.H)) > 0.5 {
			services.Invalidate()
			return
		}
		for i, b := range labels {
			// A host can keep an outgoing paint snapshot after unmount.
			if badges[i].Valid() {
				bounds := badges[i].LayoutBounds()
				if math.Abs(float64(bounds.W-b.width)) > 0.5 || math.Abs(float64(bounds.H-b.height)) > 0.5 {
					services.Invalidate()
					return
				}
			}
		}
	})
	return strip, below
}

func (b trendThreshold) badge(c *ui.Context, t theme.Tokens) ui.Element {
	bg := theme.Composite(t.Surface.Overlay, t.Surface.Canvas)
	return ui.Text(c, b.label).FontSize(max(float32(10), t.Typography.Micro-0.5)).FontWeight(500).FontFeatures("tnum").
		TextColor(b.ink).Background(bg).Border(1, t.Border.Floating).
		Radius(t.Radius.Small).Padding(2, 6).IgnoreInput(true)
}
