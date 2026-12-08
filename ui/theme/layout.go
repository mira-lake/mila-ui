package theme

import "math"

const (
	// ReadingWidthRegular is the regular reading and composer width.
	ReadingWidthRegular float32 = 680
	// ReadingWidthWide is the wide reading and composer width.
	ReadingWidthWide float32 = 960
	// UserBubbleRegularMaxWidth caps framed messages in regular columns.
	UserBubbleRegularMaxWidth float32 = 640
	// UserBubbleWideMaxWidth caps framed messages in wide columns.
	UserBubbleWideMaxWidth float32 = 760
	// ReadingSafePaddingX is the horizontal inset in full-width columns.
	ReadingSafePaddingX float32 = 24
)

var zoomLevels = [5]float32{0.85, 1.0, 1.10, 1.25, 1.50}

// ZoomLevels returns the discrete window zoom stops in ascending order.
func ZoomLevels() [5]float32 {
	return zoomLevels
}

// StepZoom moves current to the next discrete zoom stop in ZoomLevels without
// floating-point drift. Positive dir steps up, negative dir steps down, and
// zero snaps to the nearest stop. Nonpositive or nonfinite inputs default to 1.0
// before stepping.
func StepZoom(current float32, dir int) float32 {
	const eps float32 = 1e-4
	if !finiteFloat32(current) || current <= 0 {
		current = 1.0
	}
	switch {
	case dir > 0:
		for _, level := range zoomLevels {
			if level > current+eps {
				return level
			}
		}
		return zoomLevels[len(zoomLevels)-1]
	case dir < 0:
		for i := len(zoomLevels) - 1; i >= 0; i-- {
			if zoomLevels[i] < current-eps {
				return zoomLevels[i]
			}
		}
		return zoomLevels[0]
	default:
		if current <= zoomLevels[0] {
			return zoomLevels[0]
		}
		if current >= zoomLevels[len(zoomLevels)-1] {
			return zoomLevels[len(zoomLevels)-1]
		}
		best := zoomLevels[0]
		bestDiff := math.Abs(float64(current) - float64(best))
		for _, level := range zoomLevels[1:] {
			diff := math.Abs(float64(current) - float64(level))
			if diff < bestDiff {
				best = level
				bestDiff = diff
			}
		}
		return best
	}
}

func finiteFloat32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}
