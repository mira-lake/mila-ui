// Package paintutil provides geometry, motion guards and phase calculations for native paint.
package paintutil

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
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

// CosinePulse returns a 0-to-1-to-0 wave over each period, aligned to Unix time.
// A nonpositive period returns the resting value of zero.
func CosinePulse(now time.Time, period time.Duration) float32 {
	return CosineAtPhase(CyclePhase(now, period))
}

// CosineAtPhase evaluates the pulse for a caller-supplied phase in cycles.
func CosineAtPhase(phase float64) float32 {
	return float32((1 - math.Cos(phase*2*math.Pi)) / 2)
}

// InsideStroke paints a rounded stroke strictly inside e's bounds by insetting
// the stroke rectangle and radius by half the stroke width. Non-positive widths
// or fully transparent colors are ignored.
func InsideStroke(e ui.Element, width float32, color ui.Color, radius float32) {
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
		p.Stroke(box, color, max(0, radius-inset), width)
	})
}

// StrokeArc strokes a circular arc from startAngle to endAngle (in radians,
// clockwise in screen coordinates) centered at (cx, cy) with the given radius
// and stroke width. Non-positive spans are ignored.
func StrokeArc(p *ui.Painter, cx, cy, radius, stroke float32, startAngle, endAngle float64, color ui.Color) {
	span := endAngle - startAngle
	if span <= 0 {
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
