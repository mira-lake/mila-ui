package splitcore

import "math"

func isFinite(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func clampFloat64To32(v float64) float32 {
	if math.IsNaN(v) {
		return 0
	}
	if v > math.MaxFloat32 {
		return math.MaxFloat32
	}
	if v < -math.MaxFloat32 {
		return -math.MaxFloat32
	}
	return float32(v)
}

func sanitizePositive(v float32) float32 {
	if !isFinite(v) || v <= 0 {
		return 0
	}
	return v
}

func sanitizeNonNegative(v float32) float32 {
	if !isFinite(v) || v < 0 {
		return 0
	}
	return v
}

func clampFloat32(v, lo, hi float32) float32 {
	if !isFinite(lo) {
		lo = 0
	}
	if !isFinite(hi) || hi < lo {
		return lo
	}
	if math.IsNaN(float64(v)) || v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func boundedWidth(proposed, fallback float32) float32 {
	switch {
	case !(proposed > 0):
		return 0
	case proposed+1 == proposed:
		// The layout needs to distinguish a one-DIP divider. Use the
		// viewport if the proposed width has lost that precision.
		if !(fallback > 0) || fallback+1 == fallback {
			return 0
		}
		return fallback
	default:
		return proposed
	}
}

func fittedWidth(saved float32, hasSaved bool, minPane, room float32) float32 {
	minPane = sanitizePositive(minPane)
	room = sanitizePositive(room)
	if !hasSaved || !(saved >= minPane) {
		return minPane
	}
	maxShown := max(minPane, room-1-minPane)
	if saved > maxShown {
		return maxShown
	}
	return saved
}

func savedOrDefault(saved float32, hasSaved bool, fallback float32) float32 {
	if !hasSaved || !isFinite(saved) || !(saved > 0) {
		return fallback
	}
	return saved
}

func lerpFloat32(a, b, t float32) float32 {
	if !isFinite(a) {
		a = 0
	}
	if !isFinite(b) {
		b = 0
	}
	if !isFinite(t) || t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	res := float64(a) + (float64(b)-float64(a))*float64(t)
	if math.IsNaN(res) || math.IsInf(res, 0) {
		return b
	}
	return float32(res)
}

func revealFraction(p, from, to float32) float32 {
	if !isFinite(p) || !isFinite(from) || !isFinite(to) {
		return 1
	}
	span := float64(to) - float64(from)
	if span > -1e-4 && span < 1e-4 {
		return 1
	}
	u := (float64(p) - float64(from)) / span
	if u <= 0 {
		return 0
	}
	if u >= 1 {
		return 1
	}
	return float32(u)
}

// DividerMetrics computes the minimum pane width and hit/focus gutter width in
// DIPs from theme spacing and focus-ring metrics.
func DividerMetrics(minPaneSpace, gripSpace, focusRingOffset, focusRingWidth float32) (minPane, gutter float32) {
	minPane = sanitizePositive(minPaneSpace)
	grip := sanitizePositive(gripSpace)
	off := sanitizeNonNegative(focusRingOffset)
	ringW := sanitizeNonNegative(focusRingWidth)
	maxGutter := 2*float64(minPane) + 1
	rawGutter := float64(grip) + 2*(float64(off)+float64(ringW))
	g := min(maxGutter, rawGutter)
	if g > math.MaxFloat32 {
		g = math.MaxFloat32
	}
	return minPane, float32(g)
}
