package kernelbase

import "math"

// SlotSpan describes one slot's leading coordinate and extent along a drag axis.
type SlotSpan struct {
	Start, Extent float32
}

func (s SlotSpan) end() (float32, bool) {
	if !IsFinite32(s.Start) || !IsFinite32(s.Extent) {
		return 0, false
	}
	end := s.Start + max(0, s.Extent)
	return end, IsFinite32(end)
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
		end, ok := s.end()
		if !ok {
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
	p, ok := slotLanding(at(to), at(from).Extent, from, to, reversed)
	if !ok {
		return 0
	}
	return p
}

func slotLanding(target SlotSpan, movingExtent float32, from, to int, reversed bool) (float32, bool) {
	end, ok := target.end()
	if !ok {
		return 0, false
	}
	if (!reversed && to > from) || (reversed && to < from) {
		if !IsFinite32(movingExtent) {
			return 0, false
		}
		p := end - max(0, movingExtent)
		return p, IsFinite32(p)
	}
	return target.Start, true
}

// distanceDelta returns |pos-a| - |pos-b|. On the same side of the
// pointer, cancel pos before subtracting so distant pointers (including
// infinities) cannot turn distinct landings into ties.
func distanceDelta(pos, a, b float64) float64 {
	if pos >= a && pos >= b {
		return b - a
	}
	if pos <= a && pos <= b {
		return a - b
	}
	return math.Abs(pos-a) - math.Abs(pos-b)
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
	movingExtent := at(from).Extent
	nearest := -1
	var bestPos, currentPos float32
	var currentExtent float32
	currentValid := false
	for i := range count {
		slot := at(i)
		p, ok := slotLanding(slot, movingExtent, from, i, reversed)
		if !ok {
			continue
		}
		if i == currentTo {
			currentPos, currentExtent, currentValid = p, max(0, slot.Extent), true
		}
		delta := distanceDelta(float64(pos), float64(p), float64(bestPos))
		if nearest < 0 || delta < 0 || (delta == 0 && i == from) {
			nearest, bestPos = i, p
		}
	}
	if nearest < 0 {
		return from
	}
	if currentValid && currentTo != nearest && IsFinite32(pos) && PosFinite32(hysteresisFrac) && hysteresisCap > 0 {
		hysteresis := min(float64(hysteresisCap), float64(currentExtent)*float64(hysteresisFrac))
		if distanceDelta(float64(pos), float64(currentPos), float64(bestPos)) <= hysteresis {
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
