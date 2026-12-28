package clustercore

import (
	"math"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// SpringParams defines the physical stiffness, damping, and rest precision of
// a second-order damped harmonic oscillator with unit mass.
// Stiffness values must lie in (0, 1e6] and Damping values in (0, 1e4]; values
// outside these ranges fall back to the default opening spring preset.
type SpringParams struct {
	Stiffness float64
	Damping   float64
	Precision float64
}

func openItemSpring() SpringParams {
	return SpringParams{Stiffness: 340, Damping: 23.5, Precision: 0.0015}
}

func closeItemSpring() SpringParams {
	return SpringParams{Stiffness: 460, Damping: 38.0, Precision: 0.0015}
}

func triggerSpring() SpringParams {
	return SpringParams{Stiffness: 420, Damping: 29.0, Precision: 0.0015}
}

const (
	// OpenStaggerSeconds is the per-item launch stagger when expanding.
	OpenStaggerSeconds = 0.036
	// CloseStaggerSeconds is the reverse per-item stagger when retracting.
	CloseStaggerSeconds = 0.022
	maxStepSeconds      = 0.1
	maxSpringStiffness  = 1e6
	maxSpringDamping    = 1e4
)

func sanitizeSpringParams(params SpringParams) SpringParams {
	def := openItemSpring()
	if !isFinite(params.Stiffness) || params.Stiffness <= 0 || params.Stiffness > maxSpringStiffness {
		params.Stiffness = def.Stiffness
	}
	if !isFinite(params.Damping) || params.Damping <= 0 || params.Damping > maxSpringDamping {
		params.Damping = def.Damping
	}
	if !isFinite(params.Precision) || params.Precision <= 0 {
		params.Precision = def.Precision
	}
	return params
}

// SpringTrack stores the analytical motion state of a single scalar channel.
type SpringTrack struct {
	Value     float64
	Velocity  float64
	Target    float64
	DelayLeft float64
	Params    SpringParams
	Moving    bool
}

// SetTarget retargets s while preserving instantaneous velocity for smooth
// mid-flight reversals. Use a short delay in seconds that can be decremented
// by a frame interval.
func (s *SpringTrack) SetTarget(target, delay float64, params SpringParams) {
	if !isFinite(target) {
		target = 0
	}
	if !isFinite(delay) || delay < 0 {
		delay = 0
	}
	params = sanitizeSpringParams(params)
	if !isFinite(s.Value) {
		s.Value = target
	}
	if !isFinite(s.Velocity) {
		s.Velocity = 0
	}
	s.Target = target
	s.Params = params
	s.DelayLeft = delay
	if delay == 0 && s.atRest(params) {
		s.Value = target
		s.Velocity = 0
		s.Moving = false
		return
	}
	s.Moving = true
}

// Snap immediately settles s onto target with zero velocity.
func (s *SpringTrack) Snap(target float64) {
	if !isFinite(target) {
		target = 0
	}
	s.Value = target
	s.Velocity = 0
	s.Target = target
	s.DelayLeft = 0
	s.Moving = false
}

// Step advances s by dt seconds using the exact analytical solution of a damped
// harmonic oscillator and returns whether s is still moving.
func (s *SpringTrack) Step(dt float64) bool {
	if !s.Moving {
		return false
	}
	if !isFinite(dt) || dt <= 0 {
		return true
	}
	if dt > maxStepSeconds {
		dt = maxStepSeconds
	}
	if s.DelayLeft > 0 {
		if dt <= s.DelayLeft {
			s.DelayLeft -= dt
			return true
		}
		dt -= s.DelayLeft
		s.DelayLeft = 0
	}
	if !isFinite(s.Target) || !isFinite(s.Value) || !isFinite(s.Velocity) {
		s.Snap(s.Target)
		return false
	}

	params := sanitizeSpringParams(s.Params)
	x, v := solveSpring(s.Value-s.Target, s.Velocity, params.Stiffness, params.Damping, dt)
	nextVal := s.Target + x
	if !isFinite(nextVal) || !isFinite(v) {
		s.Snap(s.Target)
		return false
	}
	s.Value = nextVal
	s.Velocity = v
	if s.atRest(params) {
		s.Value = s.Target
		s.Velocity = 0
		s.Moving = false
		return false
	}
	return true
}

func (s *SpringTrack) atRest(params SpringParams) bool {
	return math.Abs(s.Value-s.Target) <= params.Precision &&
		math.Abs(s.Velocity) <= params.Precision*math.Sqrt(params.Stiffness)
}

// solveSpring solves x” + c*x' + k*x = 0 analytically for unit mass using
// ratio-scaled discriminants to avoid intermediate squaring overflow.
func solveSpring(x, v, k, c, dt float64) (float64, float64) {
	if x == 0 && v == 0 {
		return 0, 0
	}
	w := math.Sqrt(k)
	a := c / 2
	if a >= w {
		q := w / a
		disc := 1 - q*q
		if disc < 1e-8 {
			b := v + a*x
			decay := math.Exp(-a * dt)
			return (x + b*dt) * decay, (v - a*b*dt) * decay
		}
		s := math.Sqrt(disc)
		r1 := -w * q / (1 + s)
		r2 := -a * (1 + s)
		c1 := (v/a + (1+s)*x) / (2 * s)
		c2 := x - c1
		e1 := math.Exp(r1 * dt)
		e2 := math.Exp(r2 * dt)
		val := c1*e1 + c2*e2
		vel := c1 * r1 * e1
		if e2 != 0 {
			vel += c2 * r2 * e2
		}
		return val, vel
	}
	q := a / w
	disc := 1 - q*q
	if disc < 1e-8 {
		b := v + a*x
		decay := math.Exp(-a * dt)
		return (x + b*dt) * decay, (v - a*b*dt) * decay
	}
	f := w * math.Sqrt(disc)
	sn, cs := math.Sincos(f * dt)
	b := (v + a*x) / f
	decay := math.Exp(-a * dt)
	y := x*cs + b*sn
	return y * decay, (f*(-x*sn+b*cs) - a*y) * decay
}

// ClusterMotion coordinates the trigger rotation track and staggered per-item
// expansion/retraction tracks for one action cluster instance. Tracks are
// preserved by stable item ID across insertions and reorders. Because
// ClusterMotion owns mutable slices, update each instance serially without
// shallow copying.
type ClusterMotion struct {
	Initialized bool
	Open        bool
	Trigger     SpringTrack
	ItemIDs     []string
	Items       []SpringTrack
}

// SyncIDs updates target tracks while preserving each item's motion state by
// its stable ID across insertions, deletions, and reorders. When instant is
// true (for example under ReduceMotion or initial mount), all tracks snap
// directly to their targets with zero animation.
func (m *ClusterMotion) SyncIDs(open bool, ids []string, instant bool) {
	if !m.Initialized || instant {
		m.SnapIDs(open, ids)
		return
	}

	count := len(ids)
	target := 0.0
	if open {
		target = 1.0
	}

	if !kernelbase.StringsEqual(m.ItemIDs, ids) {
		prevTarget := 0.0
		if m.Open {
			prevTarget = 1.0
		}
		var prevTrack kernelbase.OccurrenceTracker
		prevByID := make(map[kernelbase.IdentityKey]SpringTrack, len(m.Items))
		for i, id := range m.ItemIDs {
			if id != "" && i < len(m.Items) {
				prevByID[prevTrack.Next(id)] = m.Items[i]
			}
		}
		var nextTrack kernelbase.OccurrenceTracker
		nextItems := make([]SpringTrack, count)
		nextIDs := make([]string, count)
		for i, id := range ids {
			nextIDs[i] = id
			if id != "" {
				if existing, ok := prevByID[nextTrack.Next(id)]; ok {
					nextItems[i] = existing
					continue
				}
			} else if i < len(m.Items) && (i >= len(m.ItemIDs) || m.ItemIDs[i] == "") {
				nextItems[i] = m.Items[i]
				continue
			}
			nextItems[i].Snap(prevTarget)
		}
		m.ItemIDs = nextIDs
		m.Items = nextItems
	}

	if open == m.Open {
		// When visible items shrink or reorder mid-flight, cap any inherited
		// stagger delay to the current track index's maximum delay so surviving
		// droplets do not stall behind dropped tail items.
		for i := range m.Items {
			if !m.Items[i].Moving || m.Items[i].DelayLeft <= 0 {
				continue
			}
			var maxDelay float64
			if m.Open {
				maxDelay = float64(i) * OpenStaggerSeconds
			} else {
				maxDelay = float64(count-1-i) * CloseStaggerSeconds
			}
			if m.Items[i].DelayLeft > maxDelay {
				m.Items[i].DelayLeft = maxDelay
			}
		}
		return
	}
	m.Open = open
	m.Trigger.SetTarget(target, 0, triggerSpring())

	if open {
		openParams := openItemSpring()
		for i := range m.Items {
			// If reversing mid-retraction while still noticeably extended, omit
			// launch delay so droplets respond immediately without freezing.
			delay := float64(i) * OpenStaggerSeconds
			if m.Items[i].Value > 0.08 {
				delay = 0
			}
			m.Items[i].SetTarget(1, delay, openParams)
		}
		return
	}

	closeParams := closeItemSpring()
	for i := range m.Items {
		rev := count - 1 - i
		delay := float64(rev) * CloseStaggerSeconds
		// Items that have not separated far retract right away.
		if m.Items[i].Value < 0.25 {
			delay = 0
		}
		m.Items[i].SetTarget(0, delay, closeParams)
	}
}

// SnapIDs immediately settles the trigger and every ID-keyed item onto open
// without motion. Settled tracks retain their prior Params until the next
// animated SetTarget call overwrites them.
func (m *ClusterMotion) SnapIDs(open bool, ids []string) {
	count := len(ids)
	target := 0.0
	if open {
		target = 1.0
	}
	m.Initialized = true
	m.Open = open
	m.Trigger.Snap(target)
	if cap(m.Items) < count {
		m.Items = make([]SpringTrack, count)
	} else {
		m.Items = m.Items[:count]
	}
	if cap(m.ItemIDs) < count {
		m.ItemIDs = make([]string, count)
		copy(m.ItemIDs, ids)
	} else {
		prevCap := cap(m.ItemIDs)
		m.ItemIDs = m.ItemIDs[:count]
		copy(m.ItemIDs, ids)
		if count < prevCap {
			clear(m.ItemIDs[count:prevCap])
		}
	}
	for i := range count {
		m.Items[i].Snap(target)
	}
}

// Step advances every active track by dt seconds and reports whether any track
// remains in motion.
func (m *ClusterMotion) Step(dt float64) bool {
	moving := m.Trigger.Step(dt)
	for i := range m.Items {
		if m.Items[i].Step(dt) {
			moving = true
		}
	}
	return moving
}

// Animating reports whether the trigger or any item track is still moving.
func (m *ClusterMotion) Animating() bool {
	if m.Trigger.Moving {
		return true
	}
	for i := range m.Items {
		if m.Items[i].Moving {
			return true
		}
	}
	return false
}

// Active reports whether the floating overlay should remain mounted (either
// logically open or finishing its liquid retraction back into the trigger).
func (m *ClusterMotion) Active() bool {
	if m.Open || m.Animating() {
		return true
	}
	for i := range m.Items {
		if m.Items[i].Value > 0.002 {
			return true
		}
	}
	return false
}

// ItemReveal maps a droplet's spring progress onto a crisp icon/badge reveal
// opacity in [0, 1], keeping glyphs quiet until the droplet clears the trigger.
func ItemReveal(progress float64) float64 {
	if !isFinite(progress) {
		return 0
	}
	return kernelbase.Smoothstep64(0.22, 0.78, progress)
}
