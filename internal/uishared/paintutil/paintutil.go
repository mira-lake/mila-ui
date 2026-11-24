// Package paintutil provides geometry and phase calculations for native paint.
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
	if period <= 0 {
		return 0
	}
	phase := float64(now.UnixNano()%int64(period)) / float64(period)
	return CosineAtPhase(phase)
}

// CosineAtPhase evaluates the pulse for a caller-supplied phase in cycles.
func CosineAtPhase(phase float64) float32 {
	return float32((1 - math.Cos(phase*2*math.Pi)) / 2)
}
