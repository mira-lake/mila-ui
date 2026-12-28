// Package paintutil provides geometry, motion guards and phase calculations for native paint.
package paintutil

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	RepaintOn(func() any {
		return [2]bool{active.Get(), hidden.Get()}
	}, el)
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

// LeadingSelectionMarkStyle returns an inset leading-edge bar style attribute
// matching the horizontal selection indicator (left in LTR, right in RTL).
// Zero-alpha colors or invalid widths clear the shadow.
func LeadingSelectionMarkStyle(width float32, color s.Color, rtl bool) s.Attr {
	if !(width > 0 && width <= math.MaxFloat32) || color.A == 0 {
		return s.Shadow(s.BoxShadow{})
	}
	x := width
	if rtl {
		x = -width
	}
	return s.Shadow(s.BoxShadow{X: x, Color: color, Inset: true})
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
	// Additional turns cover the same circle. Normalize their origin too,
	// since adding a small step to a large angle can lose the entire step.
	if span > 2*math.Pi {
		span = 2 * math.Pi
		startAngle = 0
	}
	steps := max(3, int(math.Ceil(span/(2*math.Pi)*128)))
	var buf [129][2]float32
	for i := 0; i <= steps; i++ {
		angle := startAngle + span*(float64(i)/float64(steps))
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
// covers a synchronous sample. Delayed first samples and later changes
// repaint live targets.
func Bind[T comparable](compute func() T, targets ...ui.Element) func() T {
	var current, next T
	targets = append([]ui.Element(nil), targets...)
	mounted := false
	readers.Watch(func() bool {
		next = compute()
		return mounted && next == current
	}, func() {
		current = next
		if !mounted {
			return
		}
		for _, target := range targets {
			if target.Valid() {
				target.Repaint()
			}
		}
	})
	mounted = true

	return func() T { return current }
}
