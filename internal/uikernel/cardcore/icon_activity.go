package cardcore

import (
	"math"
	"time"
)

// IconPhase identifies the current animation state of a leading tool-call icon.
type IconPhase uint8

const (
	// IconIdle paints the static icon with zero frame scheduling overhead.
	IconIdle IconPhase = iota
	// IconRunning continuously loops the animated icon recipe while busy.
	IconRunning
	// IconSettling smoothly returns the icon from its running phase to rest.
	IconSettling
	// IconHovering plays a one-shot hover micro-motion and stops cleanly.
	IconHovering
)

// IconMotion tracks the phase state machine for an animated leading tool icon.
type IconMotion struct {
	initialized bool
	phase       IconPhase
	wasHovered  bool
	startAt     time.Time
	settleFrom  float32
	settleDur   time.Duration
}

func iconLoopPhase(now, startAt time.Time, period time.Duration) float32 {
	if period <= 0 {
		return 0
	}
	elapsed := now.Sub(startAt)
	if elapsed <= 0 {
		return 0
	}
	// Use integer remainder first so huge elapsed durations never lose precision
	// or overflow float64 division.
	rem := elapsed % period
	p := float32(float64(rem) / float64(period))
	if math.IsNaN(float64(p)) || math.IsInf(float64(p), 0) || p < 0 {
		return 0
	}
	if p >= 1 {
		return 0
	}
	return p
}

// PrepareSettle reports whether the upcoming Step call will transition from
// IconRunning into IconSettling, and if so returns the current loop phase in
// [0, 1) so the caller can query its recipe's settle duration without
// allocating a callback closure.
func (m *IconMotion) PrepareSettle(hasIcon, hasMotion, instant, iconChanged, running bool, now time.Time, loopPeriod time.Duration) (phase float32, needSettle bool) {
	if m == nil || !hasIcon || !hasMotion || instant || running {
		return 0, false
	}
	if m.initialized && iconChanged {
		return 0, false
	}
	if m.phase != IconRunning {
		return 0, false
	}
	return iconLoopPhase(now, m.startAt, loopPeriod), true
}

// Step updates the icon animation state machine for one build pass and returns
// the resulting IconPhase.
func (m *IconMotion) Step(hasIcon, hasMotion, instant, iconChanged, running, hovered bool, now time.Time, loopPeriod, hoverDur, settleDur time.Duration) IconPhase {
	if m.initialized && iconChanged {
		m.phase = IconIdle
		m.settleFrom = 0
		m.settleDur = 0
	}
	if !hasIcon || !hasMotion || instant {
		m.initialized = true
		m.wasHovered = hovered
		m.phase = IconIdle
		m.settleFrom = 0
		m.settleDur = 0
		return IconIdle
	}

	// Expire completed transient states on view rebuilds even if offscreen.
	switch m.phase {
	case IconSettling:
		if m.settleDur <= 0 || now.Sub(m.startAt) >= m.settleDur {
			m.phase = IconIdle
			m.settleFrom = 0
			m.settleDur = 0
		}
	case IconHovering:
		if hoverDur <= 0 || now.Sub(m.startAt) >= hoverDur {
			m.phase = IconIdle
		}
	}

	if running {
		if m.phase != IconRunning {
			m.phase = IconRunning
			m.startAt = now
		}
	} else {
		if m.phase == IconRunning {
			phase := iconLoopPhase(now, m.startAt, loopPeriod)
			if settleDur > 0 {
				m.phase = IconSettling
				m.settleFrom = phase
				m.settleDur = settleDur
				m.startAt = now
			} else {
				m.phase = IconIdle
				m.settleFrom = 0
				m.settleDur = 0
			}
		} else if m.initialized && !m.wasHovered && hovered && m.phase == IconIdle && hoverDur > 0 {
			m.phase = IconHovering
			m.startAt = now
		}
	}
	m.initialized = true
	m.wasHovered = hovered
	return m.phase
}

// Pause retires transient hover or settle motion when painting becomes inactive.
func (m *IconMotion) Pause() {
	if m == nil {
		return
	}
	if m.phase == IconHovering || m.phase == IconSettling {
		m.phase = IconIdle
		m.settleFrom = 0
		m.settleDur = 0
	}
}

// IconSample holds the paint-time phase parameters computed by IconMotion.Sample.
type IconSample struct {
	Phase              IconPhase
	PhaseVal           float32
	SettleFrom         float32
	Progress           float32
	RequestAmbient     bool
	RequestInteractive bool
}

// Sample evaluates the icon animation at paint timestamp pNow, retiring
// completed settle or hover animations and clamping non-monotonic timestamps.
func (m *IconMotion) Sample(pNow time.Time, loopPeriod, hoverDur time.Duration) IconSample {
	if m == nil {
		return IconSample{Phase: IconIdle}
	}
	switch m.phase {
	case IconRunning:
		return IconSample{
			Phase:          IconRunning,
			PhaseVal:       iconLoopPhase(pNow, m.startAt, loopPeriod),
			RequestAmbient: true,
		}
	case IconSettling:
		elapsed := pNow.Sub(m.startAt)
		if m.settleDur <= 0 || elapsed >= m.settleDur {
			m.phase = IconIdle
			m.settleFrom = 0
			m.settleDur = 0
			return IconSample{Phase: IconIdle}
		}
		if elapsed < 0 {
			elapsed = 0
		}
		progress := clamp01(float32(elapsed) / float32(m.settleDur))
		return IconSample{
			Phase:              IconSettling,
			SettleFrom:         m.settleFrom,
			Progress:           progress,
			RequestInteractive: true,
		}
	case IconHovering:
		elapsed := pNow.Sub(m.startAt)
		if hoverDur <= 0 || elapsed >= hoverDur {
			m.phase = IconIdle
			return IconSample{Phase: IconIdle}
		}
		if elapsed < 0 {
			elapsed = 0
		}
		phase := clamp01(float32(elapsed) / float32(hoverDur))
		return IconSample{
			Phase:              IconHovering,
			PhaseVal:           phase,
			RequestInteractive: true,
		}
	default:
		return IconSample{Phase: IconIdle}
	}
}

// CometSegment describes one tapered luminous segment along the running
// tool-call perimeter. When Split is true, the segment wraps across the 0/1
// seam into [A1, B1] and [A2, B2].
type CometSegment struct {
	A1, B1 float32
	A2, B2 float32
	Split  bool
	Alpha  float32
	IsTip  bool
}

// ActivityOutlineFrame holds the geometry and tapered comet segments for the
// running tool-call border outline.
type ActivityOutlineFrame struct {
	X, Y          float32
	Right, Bottom float32
	Radius        float32
	BaseAlpha     float32
	Segments      [10]CometSegment
	Valid         bool
}

func wrapUnitPhase(phase float32) float32 {
	f := float64(phase)
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return 0
	}
	if phase >= 0 && phase < 1 {
		return phase
	}
	m := math.Mod(f, 1)
	if m < 0 {
		m += 1
	}
	if m >= 1 || math.IsNaN(m) {
		return 0
	}
	return float32(m)
}

// SampleActivityOutline computes the rounded perimeter geometry, base breath
// opacity, and 10 disjoint tapered comet segments for a running ToolCall border.
func SampleActivityOutline(rectX, rectY, rectW, rectH float32, expandedHeader bool, wave, head float32) ActivityOutlineFrame {
	rx, okX := sanitizeFinite(rectX)
	ry, okY := sanitizeFinite(rectY)
	rw, okW := sanitizeFinite(rectW)
	rh, okH := sanitizeFinite(rectH)
	if !okX || !okY || !okW || !okH || rw <= 2 || rh <= 2 {
		return ActivityOutlineFrame{}
	}
	x, y := rx+.5, ry+.5
	right, bottom := rx+rw-.5, ry+rh-.5
	boxW, boxH := right-x, bottom-y
	if !IsValidWidth(boxW) || !IsValidWidth(boxH) {
		return ActivityOutlineFrame{}
	}
	rad := min(float32(6.5), boxW/2, boxH/2)
	var perimeter float32
	if expandedHeader {
		perimeter = 2*(boxW+boxH) - (4-math.Pi)*rad
	} else {
		perimeter = 2*(boxW+boxH) - (8-2*math.Pi)*rad
	}
	if !IsValidWidth(perimeter) {
		return ActivityOutlineFrame{}
	}
	w := clamp01(wave)
	h := wrapUnitPhase(head)
	tail := min(float32(112)/perimeter, .22)
	frame := ActivityOutlineFrame{
		X:         x,
		Y:         y,
		Right:     right,
		Bottom:    bottom,
		Radius:    rad,
		BaseAlpha: .07 + .11*w,
		Valid:     true,
	}
	// Disjoint tapered segments build a fluid luminous comet along the 1px
	// border without stacking alpha at the head or touching the interior.
	const steps = 10
	const overlap = float32(.002)
	for i := range steps {
		frac := float32(i+1) / steps
		segStart := h - tail*(1-float32(i)/steps)
		segEnd := h - tail*(1-frac)
		if i < steps-1 {
			segEnd += overlap
		}
		seg := CometSegment{
			Alpha: .05 + .36*frac*frac,
			IsTip: i == steps-1,
		}
		if segStart < 0 && segEnd <= 0 {
			seg.A1 = clamp01(1 + segStart)
			seg.B1 = clamp01(1 + segEnd)
		} else if segStart < 0 {
			seg.A1 = clamp01(1 + segStart)
			seg.B1 = 1
			seg.A2 = 0
			seg.B2 = clamp01(segEnd)
			seg.Split = true
		} else {
			seg.A1 = clamp01(segStart)
			seg.B1 = clamp01(segEnd)
		}
		frame.Segments[i] = seg
	}
	return frame
}

// RecapBeamFrame holds the horizontal geometry and soft-sine opacity envelope
// for the generating conversation recap lower-edge light beam.
type RecapBeamFrame struct {
	X        float32
	W        float32
	Envelope float32
	Valid    bool
}

// SampleRecapBeam computes the beam's X position, width, and sine envelope at
// normalized cycle phase in [0, 1).
func SampleRecapBeam(rectX, rectW, rectH, phase float32) RecapBeamFrame {
	rx, okX := sanitizeFinite(rectX)
	rw, okW := sanitizeFinite(rectW)
	rh, okH := sanitizeFinite(rectH)
	if !okX || !okW || !okH || rw <= 2 || rh <= 2 {
		return RecapBeamFrame{}
	}
	p := wrapUnitPhase(phase)
	// Soft sine envelope fades the beam gently at entry and exit.
	envelope := float32(math.Sin(math.Pi * float64(p)))
	envelope = .35 + .65*envelope
	w := min(float32(156), rw*.38)
	if !IsValidWidth(w) {
		return RecapBeamFrame{}
	}
	x := rx - w + p*(rw+w)
	if _, ok := sanitizeFinite(x); !ok {
		return RecapBeamFrame{}
	}
	return RecapBeamFrame{
		X:        x,
		W:        w,
		Envelope: envelope,
		Valid:    true,
	}
}
