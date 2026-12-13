// Package draggeom computes drag landing positions along one axis.
package draggeom

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Landing returns the moving item's leading coordinate in its new slot.
// The axis function returns a physical minimum coordinate and extent.
// Set reversed when item indices increase toward smaller coordinates.
func Landing[S any](slots []S, from, to int, reversed bool, axis func(S) (start, extent float32)) float32 {
	if from < 0 || from >= len(slots) || to < 0 || to >= len(slots) {
		return 0
	}
	start, extent := axis(slots[to])
	if (!reversed && to > from) || (reversed && to < from) {
		_, movingExtent := axis(slots[from])
		return start + extent - movingExtent
	}
	return start
}

// Nearest returns the closest landing slot and distance. Ties favor the
// starting slot, then the first candidate in index order.
func Nearest[S any](slots []S, from int, position float32, reversed bool, axis func(S) (start, extent float32)) (index int, distance float32) {
	distanceTo := func(to int) float32 {
		return float32(math.Abs(float64(position - Landing(slots, from, to, reversed, axis))))
	}
	index, distance = from, distanceTo(from)
	for candidate := range slots {
		if d := distanceTo(candidate); d < distance {
			index, distance = candidate, d
		}
	}
	return index, distance
}

// ClampVelocity limits a drag release velocity v to [-maxAbs, maxAbs] for
// spring settlement. NaN velocities normalize to 0 so non-finite input cannot
// poison a spring integrator; ±Inf clamps to ±maxAbs when maxAbs is finite and
// positive. A nonpositive or NaN bound returns 0, and a +Inf bound preserves v.
func ClampVelocity(v, maxAbs float32) float32 {
	if math.IsNaN(float64(v)) || math.IsNaN(float64(maxAbs)) || maxAbs <= 0 {
		return 0
	}
	return kernelbase.Clamp32(v, -maxAbs, maxAbs)
}

// NeighborShift returns the displacement of a slot crossed by a move.
// step is the moving extent plus gap in the direction of increasing indices.
func NeighborShift(i, from, to int, step float32) float32 {
	if to > from && i > from && i <= to {
		return -step
	}
	if to < from && i >= to && i < from {
		return step
	}
	return 0
}
