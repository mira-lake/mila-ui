package clustercore

import "math"

// SpringParams defines the physical stiffness, damping, and rest precision of
// a second-order damped harmonic oscillator with unit mass.
type SpringParams struct {
	Stiffness float64
	Damping   float64
	Precision float64
}

var (
	// OpenItemSpring produces an energetic liquid split with gentle overshoot.
	OpenItemSpring = SpringParams{Stiffness: 340, Damping: 23.5, Precision: 0.0015}
	// CloseItemSpring pulls droplets back cleanly without rebounding past center.
	CloseItemSpring = SpringParams{Stiffness: 460, Damping: 38.0, Precision: 0.0015}
	// TriggerSpring rotates the primary "+" glyph crisply into "x" and back.
	TriggerSpring = SpringParams{Stiffness: 420, Damping: 29.0, Precision: 0.0015}
)

const (
	// OpenStaggerSeconds is the per-item launch stagger when expanding.
	OpenStaggerSeconds = 0.036
	// CloseStaggerSeconds is the reverse per-item stagger when retracting.
	CloseStaggerSeconds = 0.022
	maxStepSeconds      = 0.1
)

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
// mid-flight reversals.
func (s *SpringTrack) SetTarget(target, delay float64, params SpringParams) {
	if !isFinite(target) {
		target = 0
	}
	if !isFinite(delay) || delay < 0 {
		delay = 0
	}
	if !isFinite(params.Stiffness) || params.Stiffness <= 0 {
		params = OpenItemSpring
	}
	if !isFinite(params.Damping) || params.Damping <= 0 {
		params.Damping = OpenItemSpring.Damping
	}
	if !isFinite(params.Precision) || params.Precision <= 0 {
		params.Precision = OpenItemSpring.Precision
	}
	s.Target = target
	s.Params = params
	s.DelayLeft = delay
	if delay == 0 && s.atRest() {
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

	k := s.Params.Stiffness
	c := s.Params.Damping
	if !isFinite(k) || k <= 0 {
		k = OpenItemSpring.Stiffness
	}
	if !isFinite(c) || c <= 0 {
		c = OpenItemSpring.Damping
	}

	x, v := solveSpring(s.Value-s.Target, s.Velocity, k, c, dt)
	s.Value = s.Target + x
	s.Velocity = v
	if s.atRest() {
		s.Value = s.Target
		s.Velocity = 0
		s.Moving = false
		return false
	}
	return true
}

func (s *SpringTrack) atRest() bool {
	eps := s.Params.Precision
	if !isFinite(eps) || eps <= 0 {
		eps = OpenItemSpring.Precision
	}
	k := s.Params.Stiffness
	if !isFinite(k) || k <= 0 {
		k = OpenItemSpring.Stiffness
	}
	return math.Abs(s.Value-s.Target) <= eps && math.Abs(s.Velocity) <= eps*math.Sqrt(k)
}

// solveSpring solves x” + c*x' + k*x = 0 analytically for unit mass.
func solveSpring(x, v, k, c, dt float64) (float64, float64) {
	if x == 0 && v == 0 {
		return 0, 0
	}
	w := math.Sqrt(k)
	a := c / 2
	d := a*a - w*w
	switch {
	case math.Abs(d) < 1e-8*w*w:
		b := v + a*x
		decay := math.Exp(-a * dt)
		return (x + b*dt) * decay, (v - a*b*dt) * decay
	case d < 0:
		f := math.Sqrt(-d)
		sn, cs := math.Sincos(f * dt)
		b := (v + a*x) / f
		decay := math.Exp(-a * dt)
		y := x*cs + b*sn
		return y * decay, (f*(-x*sn+b*cs) - a*y) * decay
	default:
		f := math.Sqrt(d)
		r1 := -w * w / (a + f)
		r2 := -a - f
		c1 := (v - r2*x) / (r1 - r2)
		c2 := x - c1
		e1 := math.Exp(r1 * dt)
		e2 := math.Exp(r2 * dt)
		return c1*e1 + c2*e2, c1*r1*e1 + c2*r2*e2
	}
}

// ClusterMotion coordinates the trigger rotation track and staggered per-item
// expansion/retraction tracks for one action cluster instance. Tracks are
// preserved by stable item ID across insertions and reorders.
type ClusterMotion struct {
	Initialized bool
	Open        bool
	Trigger     SpringTrack
	ItemIDs     []string
	Items       []SpringTrack
}

// Sync updates target tracks by positional count when callers do not supply
// stable item IDs.
func (m *ClusterMotion) Sync(open bool, count int, instant bool) {
	if count < 0 {
		count = 0
	}
	ids := make([]string, count)
	for i := range count {
		if i < len(m.ItemIDs) {
			ids[i] = m.ItemIDs[i]
		}
	}
	m.SyncIDs(open, ids, instant)
}

// SyncIDs updates target tracks while preserving each item's motion state by
// its stable ID across insertions, deletions, and reorders. When instant is
// true (for example under ReduceMotion or initial mount), all tracks snap
// directly to their targets with zero animation.
func (m *ClusterMotion) SyncIDs(open bool, ids []string, instant bool) {
	count := len(ids)
	target := 0.0
	if open {
		target = 1.0
	}

	if !m.Initialized {
		m.Initialized = true
		m.SnapIDs(open, ids)
		return
	}

	if !sameIDs(m.ItemIDs, ids) {
		prevByID := make(map[string]SpringTrack, len(m.Items))
		for i, id := range m.ItemIDs {
			if id != "" && i < len(m.Items) {
				prevByID[id] = m.Items[i]
			}
		}
		nextItems := make([]SpringTrack, count)
		nextIDs := make([]string, count)
		for i, id := range ids {
			nextIDs[i] = id
			if id != "" {
				if existing, ok := prevByID[id]; ok {
					nextItems[i] = existing
					continue
				}
			} else if i < len(m.Items) && (i >= len(m.ItemIDs) || m.ItemIDs[i] == "") {
				nextItems[i] = m.Items[i]
				continue
			}
			nextItems[i].Snap(target)
		}
		m.ItemIDs = nextIDs
		m.Items = nextItems
	}

	if instant {
		m.SnapIDs(open, ids)
		return
	}

	if open == m.Open {
		return
	}
	m.Open = open
	m.Trigger.SetTarget(target, 0, TriggerSpring)

	if open {
		for i := range m.Items {
			// If reversing mid-retraction while still noticeably extended, omit
			// launch delay so droplets respond immediately without freezing.
			delay := float64(i) * OpenStaggerSeconds
			if m.Items[i].Value > 0.08 {
				delay = 0
			}
			m.Items[i].SetTarget(1, delay, OpenItemSpring)
		}
		return
	}

	for i := range m.Items {
		rev := count - 1 - i
		delay := float64(rev) * CloseStaggerSeconds
		// Items that have not separated far retract right away.
		if m.Items[i].Value < 0.25 {
			delay = 0
		}
		m.Items[i].SetTarget(0, delay, CloseItemSpring)
	}
}

// Snap immediately settles the trigger and count positional tracks onto open.
func (m *ClusterMotion) Snap(open bool, count int) {
	if count < 0 {
		count = 0
	}
	ids := make([]string, count)
	for i := range count {
		if i < len(m.ItemIDs) {
			ids[i] = m.ItemIDs[i]
		}
	}
	m.SnapIDs(open, ids)
}

// SnapIDs immediately settles the trigger and every ID-keyed item onto open
// without motion.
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
	} else {
		m.ItemIDs = m.ItemIDs[:count]
	}
	for i := range count {
		m.ItemIDs[i] = ids[i]
		m.Items[i].Snap(target)
	}
}

func sameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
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
	u := clamp((progress-0.22)/0.56, 0, 1)
	return u * u * (3 - 2*u)
}
