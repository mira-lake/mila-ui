package splitcore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func clampFloat32(v, lo, hi float32) float32 {
	if !kernelbase.IsFinite32(lo) {
		lo = 0
	}
	if !kernelbase.IsFinite32(hi) {
		return lo
	}
	return kernelbase.Clamp32(v, lo, hi)
}

func clampGutter(rawGutter float64, minPane float32) float32 {
	maxGutter := 2*float64(minPane) + 1
	g := min(maxGutter, rawGutter)
	if g > math.MaxFloat32 {
		return math.MaxFloat32
	}
	return float32(g)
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
	minPane = kernelbase.ClampNonNeg32(minPane)
	room = kernelbase.ClampNonNeg32(room)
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
	if !hasSaved || !kernelbase.IsFinite32(saved) || !(saved > 0) {
		return fallback
	}
	return saved
}

func lerpFloat32(a, b, t float32) float32 {
	if !kernelbase.IsFinite32(a) {
		a = 0
	}
	if !kernelbase.IsFinite32(b) {
		b = 0
	}
	if !kernelbase.IsFinite32(t) || t <= 0 {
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
	if !kernelbase.IsFinite32(p) || !kernelbase.IsFinite32(from) || !kernelbase.IsFinite32(to) {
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
	minPane = kernelbase.ClampNonNeg32(minPaneSpace)
	grip := kernelbase.ClampNonNeg32(gripSpace)
	off := kernelbase.NonNegFinite32(focusRingOffset)
	ringW := kernelbase.NonNegFinite32(focusRingWidth)
	rawGutter := float64(grip) + 2*(float64(off)+float64(ringW))
	return minPane, clampGutter(rawGutter, minPane)
}
