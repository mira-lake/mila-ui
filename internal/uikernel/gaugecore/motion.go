package gaugecore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Motion tracks a normalized scalar reading using caller-supplied time.
// A critically damped curve settles in 700ms and stays inside its endpoints.
type Motion struct {
	from, to, stepVel float64
	at                time.Time
	Ready             bool
}

// Begin starts at zero, or lands immediately when reduced motion is requested.
func (m *Motion) Begin(now time.Time, target float64, reduced bool) {
	target = kernelbase.FiniteOrZero64(target)
	m.Ready = true
	m.from = 0
	m.to = target
	m.at = now
	m.stepVel = 0
	if reduced {
		m.from = target
	}
}

// Retarget preserves the current position and bounded inward velocity. Before
// Begin it records the target without advancing the curve.
func (m *Motion) Retarget(now time.Time, target float64, reduced bool) {
	target = kernelbase.FiniteOrZero64(target)
	if !m.Ready {
		m.to = target
		return
	}
	if reduced {
		m.from, m.to, m.at, m.stepVel = target, target, now, 0
		return
	}
	if m.to != target {
		v, stepVel, _ := m.position(now)
		// Preserve momentum toward the new target so streamed readings do not
		// restart a zero-velocity ease on every update. Bound it to prevent
		// overshoot, and cancel outward momentum when direction reverses.
		distance := target - v
		if target >= v {
			stepVel = min(max(stepVel, 0), distance)
		} else {
			stepVel = max(min(stepVel, 0), distance)
		}
		m.from, m.to, m.at, m.stepVel = v, target, now, stepVel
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
		return m.from, m.stepVel, true
	}
	// Evaluate the critically damped curve as a convex endpoint blend plus a
	// dimensionless velocity term (velocity/14) so extreme finite targets cannot
	// overflow intermediate products to ±Inf or NaN.
	u := 14 * elapsed
	decay := math.Exp(-u)
	f1 := (1 + u) * decay
	f2 := u * decay
	pos := m.from*f1 + m.to*(1-f1) + m.stepVel*f2
	lo, hi := min(m.from, m.to), max(m.from, m.to)
	pos = min(max(pos, lo), hi)
	stepVel := m.stepVel*((1-u)*decay) + (m.to*f2 - m.from*f2)
	if !kernelbase.IsFinite64(stepVel) {
		stepVel = kernelbase.Clamp64(stepVel, -math.MaxFloat64, math.MaxFloat64)
	}
	return pos, stepVel, true
}
