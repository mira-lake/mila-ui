package motion

import (
	"math"

	"github.com/egoist/mygo/ui"
)

func clamp01(v float32) float32 {
	if v <= 0 {
		return 0
	}
	if v >= 1 {
		return 1
	}
	return v
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func finitePositive(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) && v > 0
}

func easeOutCubic(t float32) float32 {
	u := 1 - clamp01(t)
	return 1 - u*u*u
}

type nonReflexiveKeySentinel struct{}

// normalizeReplayKey maps non-reflexive comparable keys (such as math.NaN() or
// a struct containing NaN) to a single canonical sentinel so repeated builds
// with the same invalid key do not restart motion on every frame.
func normalizeReplayKey(k any) any {
	if k != k {
		return nonReflexiveKeySentinel{}
	}
	return k
}

// intersectRect returns the overlap between a and b, or a zero-sized rect when
// they do not intersect.
func intersectRect(a, b ui.Rect) ui.Rect {
	x0 := max(a.X, b.X)
	y0 := max(a.Y, b.Y)
	x1 := min(a.X+a.W, b.X+b.W)
	y1 := min(a.Y+a.H, b.Y+b.H)
	if x1 <= x0 || y1 <= y0 {
		return ui.Rect{}
	}
	return ui.Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// rectVisible reports whether r has positive area and intersects the painter's
// current visible clip rectangle.
func rectVisible(p *ui.Painter, r ui.Rect) bool {
	if r.W <= 0 || r.H <= 0 {
		return false
	}
	return intersectRect(r, p.Visible()).W > 0
}
