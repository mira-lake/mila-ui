package kernelbase

// StepCyclicEnabled moves cyclically from current in the direction of delta,
// skipping indices where enabled returns false. A nil predicate treats every
// index as enabled. When current is out of range, positive delta starts at 0
// and negative delta starts at count-1. It returns -1 when count <= 0,
// delta == 0, or no enabled index exists.
func StepCyclicEnabled(count, current, delta int, enabled func(int) bool) int {
	if count <= 0 || delta == 0 {
		return -1
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	if current < 0 || current >= count {
		if step > 0 {
			current = count - 1
		} else {
			current = 0
		}
	}
	for range count {
		current += step
		if current >= count {
			current = 0
		} else if current < 0 {
			current = count - 1
		}
		if enabled == nil || enabled(current) {
			return current
		}
	}
	return -1
}

// StepLinearEnabled advances linearly from current in the direction of delta
// without wrapping, skipping indices where enabled returns false. A nil
// predicate treats every index as enabled. When current < 0, positive delta
// scans from 0 and negative delta scans from count-1. When current >= count,
// negative delta scans from count-1 and positive delta cannot advance. It
// returns -1 when count <= 0, and current when delta == 0 or no enabled index
// exists in that direction.
func StepLinearEnabled(count, current, delta int, enabled func(int) bool) int {
	if count <= 0 {
		return -1
	}
	if delta == 0 {
		return current
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	var start int
	switch {
	case current < 0:
		if step > 0 {
			start = 0
		} else {
			start = count - 1
		}
	case current >= count:
		if step < 0 {
			start = count - 1
		} else {
			return current
		}
	default:
		start = current + step
	}
	for i := start; i >= 0 && i < count; i += step {
		if enabled == nil || enabled(i) {
			return i
		}
	}
	return current
}
