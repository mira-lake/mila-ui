package kernelbase

import "math"

// SlotSpan describes one slot's leading coordinate and extent along a drag axis.
type SlotSpan struct {
	Start, Extent float32
}

// SlotsSpan returns the minimum start coordinate and maximum end coordinate
// across count slots, skipping non-finite starts or ends and clamping negative
// extents to zero.
func SlotsSpan(count int, at func(int) SlotSpan) (minStart, maxEnd float32) {
	if count <= 0 || at == nil {
		return 0, 0
	}
	found := false
	for i := range count {
		s := at(i)
		if !IsFinite32(s.Start) {
			continue
		}
		ext := NonNegFinite32(s.Extent)
		end := s.Start + ext
		if !IsFinite32(end) {
			continue
		}
		if !found {
			minStart, maxEnd, found = s.Start, end, true
			continue
		}
		minStart = min(minStart, s.Start)
		maxEnd = max(maxEnd, end)
	}
	return minStart, maxEnd
}

// SlotLanding returns the moving item's leading coordinate when placed at slot
// index to from slot index from. Set reversed when slot indices increase toward
// smaller physical coordinates (such as horizontal RTL layouts). Out-of-range
// or non-finite inputs return 0.
func SlotLanding(count int, at func(int) SlotSpan, from, to int, reversed bool) float32 {
	if count <= 0 || at == nil || from < 0 || from >= count || to < 0 || to >= count {
		return 0
	}
	target := at(to)
	start := target.Start
	if !IsFinite32(start) {
		return 0
	}
	if (!reversed && to > from) || (reversed && to < from) {
		extent := NonNegFinite32(target.Extent)
		movingExtent := NonNegFinite32(at(from).Extent)
		res := start + extent - movingExtent
		if IsFinite32(res) {
			return res
		}
	}
	return start
}

// NearestSlot picks the closest landing slot index to pos for a moving item
// originating at from. Ties favor from, then the earliest candidate index.
// When currentTo is in range and differs from the raw nearest candidate, a
// positive hysteresisCap and hysteresisFrac retain currentTo while
// nearestDist + min(hysteresisCap, extent(currentTo)*hysteresisFrac) >= curDist.
// Non-finite pos values resolve safely (NaN returns from; -Inf and +Inf select
// the minimum or maximum landing coordinate).
func NearestSlot(count int, at func(int) SlotSpan, from, currentTo int, pos, hysteresisCap, hysteresisFrac float32, reversed bool) int {
	if count <= 0 || at == nil || from < 0 || from >= count {
		return from
	}
	if math.IsNaN(float64(pos)) {
		return from
	}
	if math.IsInf(float64(pos), -1) {
		best, bestPos := from, SlotLanding(count, at, from, from, reversed)
		for cand := range count {
			if p := SlotLanding(count, at, from, cand, reversed); p < bestPos {
				best, bestPos = cand, p
			}
		}
		return best
	}
	if math.IsInf(float64(pos), 1) {
		best, bestPos := from, SlotLanding(count, at, from, from, reversed)
		for cand := range count {
			if p := SlotLanding(count, at, from, cand, reversed); p > bestPos {
				best, bestPos = cand, p
			}
		}
		return best
	}

	distTo := func(to int) float64 {
		return math.Abs(float64(pos) - float64(SlotLanding(count, at, from, to, reversed)))
	}
	nearest := from
	nearestDist := distTo(from)
	for cand := range count {
		if d := distTo(cand); d < nearestDist {
			nearest, nearestDist = cand, d
		}
	}

	if currentTo >= 0 && currentTo < count && currentTo != nearest &&
		PosFinite32(hysteresisFrac) && !math.IsNaN(float64(hysteresisCap)) && hysteresisCap > 0 {
		curDist := distTo(currentTo)
		ext := float64(NonNegFinite32(at(currentTo).Extent))
		hysteresis := ext * float64(hysteresisFrac)
		if IsFinite32(hysteresisCap) {
			hysteresis = min(float64(hysteresisCap), hysteresis)
		}
		if nearestDist+hysteresis >= curDist {
			return currentTo
		}
	}
	return nearest
}

// NeighborShift returns the displacement of sibling slot i when an item moves
// from index from to index to with stride step. Set reversed when slot indices
// increase toward smaller coordinates. Non-finite or zero step returns 0.
func NeighborShift(i, from, to int, step float32, reversed bool) float32 {
	if !IsFinite32(step) || step == 0 {
		return 0
	}
	if reversed {
		step = -step
	}
	if to > from && i > from && i <= to {
		return -step
	}
	if to < from && i >= to && i < from {
		return step
	}
	return 0
}

// MovedSourceIndex maps visual slot back to its source item index when an item
// moves from index from to index to, without mutating or copying the slice.
func MovedSourceIndex(slot, from, to int) int {
	if slot == to {
		return from
	}
	if from < to && slot >= from && slot < to {
		return slot + 1
	}
	if from > to && slot > to && slot <= from {
		return slot - 1
	}
	return slot
}

// ClampVelocity limits a drag release velocity v to [-maxAbs, maxAbs] for
// spring settlement. NaN velocities normalize to 0 so non-finite input cannot
// poison a spring integrator; ±Inf clamps to ±maxAbs when maxAbs is finite and
// positive. A nonpositive or NaN bound returns 0, and a +Inf bound preserves v.
func ClampVelocity(v, maxAbs float32) float32 {
	if math.IsNaN(float64(v)) || math.IsNaN(float64(maxAbs)) || maxAbs <= 0 {
		return 0
	}
	return Clamp32(v, -maxAbs, maxAbs)
}
