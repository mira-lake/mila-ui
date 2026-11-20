package recorder

import (
	"math"

	"github.com/egoist/mygo/ui"
)

func slidePlacement(c *ui.Context, root ui.Element, o RecorderOptions, m *recorderMotion, phase Phase, width, amount float32, metrics recorderMetrics) (right bool, extent float32) {
	window, _ := c.Size()
	left, end := float32(0), window
	if b := o.SlideBounds; b.W > 0 && finite(b.X) && finite(b.W) {
		left, end = max(0, b.X), min(window, b.X+b.W)
	}
	// Bounds come from the committed frame. Remeasure once after mounting,
	// window/split-pane resize, slot-size change, or anchor repositioning, without polling.
	needsMeasure := !m.boundsSet || m.windowWidth != window || m.slideLeft != left || m.slideEnd != end || m.slot != metrics.slot
	if needsMeasure {
		m.boundsSet = true
		m.windowWidth, m.slideLeft, m.slideEnd, m.slot = window, left, end, metrics.slot
		c.After(0)
	}
	rootLayout := root.LayoutBounds()
	services := c.Services()
	root.DrawOver(func(_ *ui.Painter, pr ui.Rect) {
		if !needsMeasure && pr != rootLayout {
			services.Invalidate()
		}
	})
	anchor := root.Bounds()
	if anchor.W <= 0 {
		if phase != Idle {
			root.Opacity(0)
		}
		return o.Expansion == SlideRight, width
	}
	leftSpace := max(metrics.slot, anchor.X+metrics.slot-left)
	rightSpace := max(metrics.slot, end-anchor.X)
	right = o.Expansion == SlideRight
	if o.Expansion == SlideAuto {
		if !m.slideSet || m.phase == Idle && amount <= .001 {
			m.slideRight = leftSpace < width && rightSpace > leftSpace
			m.slideSet = true
		}
		right = m.slideRight
	}
	// A preferred direction must not strand Cancel beyond a nearby edge.
	if right && rightSpace < metrics.minTwoActions && leftSpace >= metrics.minTwoActions {
		right = false
	} else if !right && leftSpace < metrics.minTwoActions && rightSpace >= metrics.minTwoActions {
		right = true
	}
	if o.Expansion == SlideAuto {
		m.slideRight = right
	}
	space := leftSpace
	if right {
		space = rightSpace
	}
	return right, min(width, space)
}

func rectVisible(p *ui.Painter, r ui.Rect) bool {
	visible := p.Visible()
	return max(r.X, visible.X) < min(r.X+r.W, visible.X+visible.W) &&
		max(r.Y, visible.Y) < min(r.Y+r.H, visible.Y+visible.H)
}

func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
