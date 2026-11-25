package chart

import (
	"cmp"
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/chart"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	thresholdGap   = 3
	thresholdInset = 4
)

type trendThreshold struct {
	value     float64
	top       float32
	label     string
	rule, ink ui.Color
	size      *thresholdSize
}

type thresholdSize struct {
	w, h float32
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
	layer := ui.Box(c.Key("thresholds")).Absolute().Fill().IgnoreInput(true)
	plot := layer.LayoutBounds()
	services := c.Services()
	layer.DrawOver(func(_ *ui.Painter, r ui.Rect) {
		if plot.W != r.W || plot.H != r.H {
			services.Invalidate()
		}
	})

	// Labels can inherit a font, letter spacing or line height from their
	// host. Pack their native border boxes, including multiline labels.
	sizes := ui.Local(layer, "threshold-sizes", func() []thresholdSize { return nil })
	if len(*sizes) != len(labels) {
		*sizes = make([]thresholdSize, len(labels))
		// A host may clip the key below the plot on the first frame.
		// Its labels will still have committed layout on the next build.
		services.Invalidate()
	}
	ready := true
	var next, widest float32
	for i := range labels {
		b := &labels[i]
		b.size = &(*sizes)[i]
		ready = ready && b.size.h > 0
		b.top = max(next, (1-scale.At(b.value))*plot.H-b.size.h)
		next = b.top + b.size.h + thresholdGap
		widest = max(widest, b.size.w)
	}
	bottom := plot.H
	for i := len(labels) - 1; i >= 0; i-- {
		b := &labels[i]
		b.top = min(b.top, bottom-b.size.h)
		bottom = b.top - thresholdGap
	}
	strip = widest + 2*thresholdInset
	// Use a wrapping key below the axes if the column is too tall or
	// would take the space for an ordinary reading. Hover won't move it.
	if !ready || labels[0].top < 0 || plot.W-strip < readoutMinWidth+2*trendReadoutInset {
		return 0, true
	}
	layer.Children(func() {
		for _, b := range labels {
			b.badge(c, t).Absolute().Right(thresholdInset).Top(b.top).NoWrap()
		}
	})
	return strip, false
}

func (b trendThreshold) badge(c *ui.Context, t theme.Tokens) ui.Element {
	services := c.Services()
	badge := ui.Text(c, b.label).FontSize(10.5).FontWeight(500).FontFeatures("tnum").
		TextColor(b.ink).Background(t.Surface.Overlay).Border(1, t.Border.Floating).
		Radius(4).Padding(2, 6).IgnoreInput(true)
	measure := func(r ui.Rect) {
		if size := (thresholdSize{r.W, r.H}); size.h > 0 && size != *b.size {
			*b.size = size
			services.Invalidate()
		}
	}
	measure(badge.LayoutBounds())
	return badge.DrawOver(func(_ *ui.Painter, r ui.Rect) { measure(r) })
}
