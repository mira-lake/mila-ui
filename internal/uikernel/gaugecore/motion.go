package gaugecore

import (
	"math"
	"time"
)

// Motion tracks a normalized scalar reading using caller-supplied time.
// A critically damped curve settles in 700ms and stays inside its endpoints.
type Motion struct {
	from, to, velocity float64
	at                 time.Time
	Ready              bool
}

// Begin starts at zero, or lands immediately when reduced motion is requested.
func (m *Motion) Begin(now time.Time, target float64, reduced bool) {
	m.Ready = true
	m.from = 0
	m.to = target
	m.at = now
	m.velocity = 0
	if reduced {
		m.from = target
	}
}

// Retarget preserves the current position and bounded inward velocity. Before
// Begin it records the target without advancing the curve.
func (m *Motion) Retarget(now time.Time, target float64, reduced bool) {
	if !m.Ready {
		m.to = target
		return
	}
	if reduced {
		m.from, m.to, m.at, m.velocity = target, target, now, 0
		return
	}
	if m.to != target {
		v, velocity, _ := m.position(now)
		// Preserve momentum toward the new target so streamed readings do not
		// restart a zero-velocity ease on every update. Bound it to prevent
		// overshoot, and cancel outward momentum when direction reverses.
		distance := target - v
		if distance >= 0 {
			velocity = min(max(velocity, 0), 14*distance)
		} else {
			velocity = max(min(velocity, 0), 14*distance)
		}
		m.from, m.to, m.at, m.velocity = v, target, now, velocity
	}
}

// Sample returns the bounded position and whether the finite transition remains active.
func (m *Motion) Sample(now time.Time) (float64, bool) {
	value, _, active := m.position(now)
	return value, active
}

func (m *Motion) position(now time.Time) (float64, float64, bool) {
	elapsed := max(0, now.Sub(m.at).Seconds())
	if m.from == m.to || elapsed >= .7 {
		return m.to, 0, false
	}
	if elapsed == 0 {
		// Reconstructing from the target can erase a small departure.
		return m.from, m.velocity, true
	}
	offset := m.from - m.to
	coefficient := m.velocity + 14*offset
	decay := math.Exp(-14 * elapsed)
	displacement := offset + coefficient*elapsed
	return m.to + displacement*decay, (coefficient - 14*displacement) * decay, true
}
