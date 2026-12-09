package chart

import (
	"cmp"
	"math"
	"slices"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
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

func trendThresholds(thresholds []LineChartThreshold, scale chart.Linear, format func(float64) string, t theme.Tokens) []trendThreshold {
	var visible []trendThreshold
	for _, v := range thresholds {
		if !lineFinite(v.Value) || v.Value < scale.Lo || v.Value > scale.Hi {
			continue
		}
		label := v.Label + " · " + format(v.Value)
		rule, ink := v.Color, v.Color
		if rule == (ui.Color{}) {
			rule, ink = t.Chart.Threshold, t.Status.Warning.Text
		}
		visible = append(visible, trendThreshold{
			value: v.Value, label: label, rule: rule, ink: ink,
		})
	}
	slices.SortStableFunc(visible, func(a, b trendThreshold) int { return cmp.Compare(b.value, a.value) })
	return visible
}

// placeThresholds keeps badges above their rules where possible. In descending
// value order, push collisions down, then pack back from the bottom edge.
// The returned strip stays clear for labels even while inspecting the last point.
func placeThresholds(c *ui.Context, labels []trendThreshold, scale chart.Linear, t theme.Tokens) (strip float32, below bool) {
	if len(labels) == 0 {
		return 0, false
	}
	layer := ui.Box(c.Key("thresholds")).Absolute().Fill().ZIndex(1).IgnoreInput(true)
	plot := layer.LayoutBounds()
	badges := make([]ui.Element, len(labels))
	layer.Children(func() {
		// Only these unwrapped badges feed the fit calculation. Keep their
		// native layout when the wrapping key below the plot is visible.
		ready := true
		var next, widest float32
		for i := range labels {
			b := &labels[i]
			badges[i] = b.badge(c.Key(thresholdBadgeKey(i, b.label)), t).
				Absolute().Right(thresholdInset).Top(0).NoWrap()
			bounds := badges[i].LayoutBounds()
			b.width, b.height = bounds.W, bounds.H
			ready = ready && b.height > 0
			b.top = max(next, (1-scale.At(b.value))*plot.H-b.height)
			next = b.top + b.height + thresholdGap
			widest = max(widest, b.width)
		}
		bottom := plot.H
		for i := len(labels) - 1; i >= 0; i-- {
			b := &labels[i]
			b.top = min(b.top, bottom-b.height)
			bottom = b.top - thresholdGap
		}
		strip = widest + 2*thresholdInset
		// Use a wrapping key below the axes if the column is too tall or
		// would take the space for an ordinary reading. Hover won't move it.
		below = !ready || labels[0].top < 0 || plot.W-strip < readoutMinWidth+2*trendReadoutInset
		for i, b := range labels {
			if below {
				badges[i].Invisible()
			} else {
				badges[i].Top(b.top)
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
	if below {
		strip = 0
	}
	return strip, below
}

func (b trendThreshold) badge(c *ui.Context, t theme.Tokens) ui.Element {
	bg := theme.Composite(t.Surface.Overlay, t.Surface.Canvas)
	return ui.Text(c, b.label).FontSize(max(float32(10), t.Typography.Micro-0.5)).FontWeight(500).FontFeatures("tnum").
		TextColor(b.ink).Background(bg).Border(1, t.Border.Floating).
		Radius(t.Radius.Small).Padding(2, 6).IgnoreInput(true)
}
