// Package paintutil provides geometry, motion guards and phase calculations for native paint.
package paintutil

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// VisibleOverlap reports whether finite paint and clip bounds intersect with
// positive area. Touching edges and degenerate rectangles do not overlap.
func VisibleOverlap(r, visible ui.Rect) bool {
	right, bottom := r.X+r.W, r.Y+r.H
	clipRight, clipBottom := visible.X+visible.W, visible.Y+visible.H
	return min(r.X, visible.X) >= -math.MaxFloat32 && max(right, clipRight) <= math.MaxFloat32 &&
		min(r.Y, visible.Y) >= -math.MaxFloat32 && max(bottom, clipBottom) <= math.MaxFloat32 &&
		max(r.X, visible.X) < min(right, clipRight) && max(r.Y, visible.Y) < min(bottom, clipBottom)
}

// PaintActive reports whether the window is active and visible with a
// positive-area overlap. It samples window state via Peek so Draw callbacks do
// not register reactive dependencies; pair animated surfaces with
// RepaintOnWindowState so they wake when activity or visibility changes.
func PaintActive(c *ui.Context, r, clip ui.Rect) bool {
	if c == nil {
		return false
	}
	return !c.WindowHidden().Peek() && c.WindowActive().Peek() && VisibleOverlap(r, clip)
}

// RepaintOnWindowState repaints el whenever the window's active or hidden
// state changes. Call it once at mount time for animated surfaces that gate
// frame pacing with PaintActive.
func RepaintOnWindowState(el ui.Element) {
	c := ui.Current()
	active := c.WindowActive()
	hidden := c.WindowHidden()
	initialized := false
	ui.Watch(func() [2]bool {
		return [2]bool{active.Get(), hidden.Get()}
	}, func(_, _ [2]bool) {
		if initialized {
			el.Repaint()
		}
		initialized = true
	})
}

// CosinePulse returns a 0-to-1-to-0 wave over each period, aligned to Unix time.
// A nonpositive period returns the resting value of zero.
func CosinePulse(now time.Time, period time.Duration) float32 {
	return CosineAtPhase(CyclePhase(now, period))
}

// CosineAtPhase evaluates the pulse for a caller-supplied phase in cycles.
func CosineAtPhase(phase float64) float32 {
	return float32((1 - math.Cos(phase*2*math.Pi)) / 2)
}

// InsideStrokeStyle converts a measured inset stroke to a style attribute.
// Invalid measurements leave the element's appearance unchanged.
func InsideStrokeStyle(width float32, color s.Color) s.Attr {
	if !(width > 0 && width <= math.MaxFloat32) {
		return s.Attr{}
	}
	return theme.InsideStrokeStyle(width, color)
}

// InsideStroke paints a rounded stroke strictly inside e's bounds by insetting
// the stroke rectangle and radius by half the stroke width. Non-positive widths
// or fully transparent colors are ignored.
func InsideStroke(e ui.Element, width float32, color s.Color, radius float32) {
	if width <= 0 || color.A == 0 {
		return
	}
	e.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		inset := width / 2
		box := ui.Rect{
			X: r.X + inset,
			Y: r.Y + inset,
			W: max(0, r.W-width),
			H: max(0, r.H-width),
		}
		p.Border(box, color, width, max(0, radius-inset))
	})
}

// StrokeArc strokes a circular arc from startAngle to endAngle (in radians,
// clockwise in screen coordinates) centered at (cx, cy) with the given radius
// and stroke width. Degenerate, transparent, non-finite, or non-positive spans
// are ignored.
func StrokeArc(p *ui.Painter, cx, cy, radius, stroke float32, startAngle, endAngle float64, color s.Color) {
	if p == nil || radius <= 0 || stroke <= 0 || color.A == 0 ||
		!finite32(cx) || !finite32(cy) || !finite32(radius) || !finite32(stroke) ||
		!finite64(startAngle) || !finite64(endAngle) {
		return
	}
	span := endAngle - startAngle
	if !finite64(span) || span <= 0 {
		return
	}
	steps := max(3, int(math.Ceil(span/(2*math.Pi)*128)))
	var buf [129][2]float32
	if steps > len(buf)-1 {
		steps = len(buf) - 1
	}
	for i := 0; i <= steps; i++ {
		angle := startAngle + span*float64(i)/float64(steps)
		buf[i] = [2]float32{cx + radius*float32(math.Cos(angle)), cy + radius*float32(math.Sin(angle))}
	}
	p.StrokePolyline(buf[:steps+1], stroke, color)
}

func finite32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func finite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// TransparentOf returns color with zero alpha while preserving its RGB channels
// so linear and radial gradient endpoints do not interpolate through black.
func TransparentOf(color s.Color) s.Color {
	return theme.WithAlpha8(color, 0)
}

// Bind observes the inputs of one or more paint layers. Read the returned
// value in Draw or DrawOver without subscribing there. The initial paint
// already covers the first value. A change repaints only live targets.
func Bind[T comparable](compute func() T, targets ...ui.Element) func() T {
	var current T
	ready := false
	ui.Watch(compute, func(next, _ T) {
		current = next
		if !ready {
			ready = true
			return
		}
		for _, target := range targets {
			if target.Valid() {
				target.Repaint()
			}
		}
	})
	return func() T { return current }
}
