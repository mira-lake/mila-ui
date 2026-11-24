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

func finiteNonNegative(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0) && v >= 0
}

func easeOutCubic(t float32) float32 {
	u := 1 - clamp01(t)
	return 1 - u*u*u
}

// evalCubicBezier evaluates CSS cubic-bezier(x1, y1, x2, y2) at normalized
// progress t in [0, 1] using Newton-Raphson with bisection fallback.
func evalCubicBezier(x1, y1, x2, y2, t float64) float32 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	sampleX := func(u float64) float64 {
		inv := 1 - u
		return 3*inv*inv*u*x1 + 3*inv*u*u*x2 + u*u*u
	}
	sampleDX := func(u float64) float64 {
		inv := 1 - u
		return 3*inv*inv*x1 + 6*inv*u*(x2-x1) + 3*u*u*(1-x2)
	}
	sampleY := func(u float64) float64 {
		inv := 1 - u
		return 3*inv*inv*u*y1 + 3*inv*u*u*y2 + u*u*u
	}
	lo, hi := 0.0, 1.0
	u := t
	for range 8 {
		x := sampleX(u) - t
		if math.Abs(x) < 1e-5 {
			break
		}
		if x < 0 {
			lo = u
		} else {
			hi = u
		}
		dx := sampleDX(u)
		if math.Abs(dx) < 1e-6 {
			u = 0.5 * (lo + hi)
			continue
		}
		next := u - x/dx
		if next <= lo || next >= hi {
			u = 0.5 * (lo + hi)
		} else {
			u = next
		}
	}
	return float32(sampleY(u))
}

// rectVisible reports whether r has positive area and intersects the painter's
// current visible clip rectangle.
func rectVisible(p *ui.Painter, r ui.Rect) bool {
	if r.W <= 0 || r.H <= 0 {
		return false
	}
	vis := p.Visible()
	if vis.W <= 0 || vis.H <= 0 {
		return false
	}
	return r.X+r.W > vis.X && r.X < vis.X+vis.W && r.Y+r.H > vis.Y && r.Y < vis.Y+vis.H
}
