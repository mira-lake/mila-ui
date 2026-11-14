package recorder

import (
	"math"

	"github.com/egoist/mygo/ui"
)

func slidePlacement(c *ui.Context, root ui.Element, o RecorderOptions, m *recorderMotion, phase Phase, width, amount float32) (right bool, span float32) {
	window, _ := c.Size()
	// Bounds come from the committed frame. Remeasure once after mounting or
	// resizing, without introducing a continuous geometry polling loop.
	if m.windowWidth != window {
		m.windowWidth = window
		c.After(0)
	}
	anchor := root.Bounds()
	if anchor.W <= 0 {
		root.Opacity(0)
		return o.Expansion == SlideRight, width
	}
	left, end := float32(0), window
	if b := o.SlideBounds; b.W > 0 && finite(b.X) && finite(b.W) {
		left, end = max(0, b.X), min(window, b.X+b.W)
	}
	leftSpace := max(40, anchor.X+40-left)
	rightSpace := max(40, end-anchor.X)
	right = o.Expansion == SlideRight
	if o.Expansion == SlideAuto {
		if !m.slideSet || m.phase == Idle && amount <= .001 {
			m.slideRight = leftSpace < width && rightSpace > leftSpace
			m.slideSet = true
		} else if m.slideRight && rightSpace < 80 && leftSpace >= 80 {
			m.slideRight = false
		} else if !m.slideRight && leftSpace < 80 && rightSpace >= 80 {
			m.slideRight = true
		}
		right = m.slideRight
	}
	// A preferred direction must not strand Cancel beyond a nearby edge.
	if right && rightSpace < 80 && leftSpace >= 80 {
		right = false
	} else if !right && leftSpace < 80 && rightSpace >= 80 {
		right = true
	}
	space := leftSpace
	if right {
		space = rightSpace
	}
	return right, min(width, space)
}

func finite(v float32) bool { return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) }
