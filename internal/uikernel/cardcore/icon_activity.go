package cardcore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
	return kernelbase.ElapsedLoopPhase(now, m.startAt, loopPeriod), true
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
			phase := kernelbase.ElapsedLoopPhase(now, m.startAt, loopPeriod)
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
// completed settle or hover animations and treating negative elapsed time as zero.
func (m *IconMotion) Sample(pNow time.Time, loopPeriod, hoverDur time.Duration) IconSample {
	if m == nil {
		return IconSample{Phase: IconIdle}
	}
	switch m.phase {
	case IconRunning:
		return IconSample{
			Phase:          IconRunning,
			PhaseVal:       kernelbase.ElapsedLoopPhase(pNow, m.startAt, loopPeriod),
			RequestAmbient: loopPeriod > 0,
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
		progress := kernelbase.Clamp01(float32(elapsed) / float32(m.settleDur))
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
		phase := kernelbase.Clamp01(float32(elapsed) / float32(hoverDur))
		return IconSample{
			Phase:              IconHovering,
			PhaseVal:           phase,
			RequestInteractive: true,
		}
	default:
		return IconSample{Phase: IconIdle}
	}
}

// OutlinePart ends at (X, Y). A turn spans Bend DIPs on each axis,
// using (CX, CY) as its control point or the vertex of a square turn.
// From and To trim this part by length, while
// TrailFrom and TrailTo locate the same interval on the tail-to-head ramp.
type OutlinePart struct {
	X, Y, CX, CY       float32
	Length, Bend       float32
	Square             bool
	From, To           float32
	TrailFrom, TrailTo float32
}

// ActivityOutlineFrame follows the path clockwise from the top left tangent,
// alternating straight runs and corners.
type ActivityOutlineFrame struct {
	X, Y          float32
	Right, Bottom float32
	Radius        float32
	BaseAlpha     float32
	Parts         [8]OutlinePart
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
// opacity, and visible length of each part of a running ToolCall border.
func SampleActivityOutline(rectX, rectY, rectW, rectH float32, expandedHeader bool, wave, head float32) ActivityOutlineFrame {
	if !kernelbase.IsFinite32(rectX) || !kernelbase.IsFinite32(rectY) || !kernelbase.IsFinite32(rectW) || !kernelbase.IsFinite32(rectH) || rectW <= 2 || rectH <= 2 {
		return ActivityOutlineFrame{}
	}
	x, y := rectX+.5, rectY+.5
	right, bottom := rectX+rectW-.5, rectY+rectH-.5
	boxW, boxH := right-x, bottom-y
	// Rounding at large coordinates can consume the room for both
	// half-stroke insets even when the supplied extent exceeds two DIPs.
	if !kernelbase.IsFinite32(boxW) || !kernelbase.IsFinite32(boxH) || boxW <= 1 || boxH <= 1 {
		return ActivityOutlineFrame{}
	}
	rad := min(float32(6.5), boxW/2, boxH/2)
	// Arc length of the unit quadratic (2t-t², t²): 1 + asinh(1)/√2.
	const corner = 1.6232252401402305
	lower, turn := rad, corner*rad
	if expandedHeader {
		// Keep both half-strokes of a square joint in one path so its
		// inside corner is covered only once and the outside stays joined.
		lower, turn = .5, 1
	}
	side := boxH - rad - lower
	frame := ActivityOutlineFrame{
		X:         x,
		Y:         y,
		Right:     right,
		Bottom:    bottom,
		Radius:    rad,
		BaseAlpha: .07 + .11*kernelbase.Clamp01(wave),
		Parts: [8]OutlinePart{
			{X: right - rad, Y: y, Length: boxW - 2*rad},
			{X: right, Y: y + rad, CX: right, CY: y, Length: corner * rad, Bend: rad},
			{X: right, Y: bottom - lower, Length: side},
			{X: right - lower, Y: bottom, CX: right, CY: bottom, Length: turn, Bend: lower, Square: expandedHeader},
			{X: x + lower, Y: bottom, Length: boxW - 2*lower},
			{X: x, Y: bottom - lower, CX: x, CY: bottom, Length: turn, Bend: lower, Square: expandedHeader},
			{X: x, Y: y + rad, Length: side},
			{X: x + rad, Y: y, CX: x, CY: y, Length: corner * rad, Bend: rad},
		},
	}
	var perimeter float32
	for i := range frame.Parts {
		perimeter += frame.Parts[i].Length
	}
	if !kernelbase.PosFinite32(perimeter) {
		return ActivityOutlineFrame{}
	}
	// Measure from each part's start to the head, wrapping once. The trail
	// is shorter than half a lap, so it meets each part at most once.
	tail := min(float32(112), .22*perimeter)
	pos := wrapUnitPhase(head) * perimeter
	var offset float32
	for i := range frame.Parts {
		part := &frame.Parts[i]
		d := pos - offset
		if d < 0 {
			d += perimeter
		}
		offset += part.Length
		lo, hi := max(0, d-tail), min(part.Length, d)
		if hi > lo {
			part.From, part.To = lo/part.Length, hi/part.Length
			// At large coordinates both ends can round to the same fraction.
			if part.To > part.From {
				frame.Valid = true
			}
			part.TrailFrom = max(0, 1-d/tail)
			part.TrailTo = min(1, 1-(d-part.Length)/tail)
		}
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
	if !kernelbase.IsFinite32(rectX) || !kernelbase.IsFinite32(rectW) || !kernelbase.IsFinite32(rectH) || rectW <= 2 || rectH <= 2 {
		return RecapBeamFrame{}
	}
	p := wrapUnitPhase(phase)
	// Soft sine envelope fades the beam gently at entry and exit.
	envelope := float32(math.Sin(math.Pi * float64(p)))
	envelope = .35 + .65*envelope
	w := min(float32(156), rectW*.38)
	if !kernelbase.PosFinite32(w) {
		return RecapBeamFrame{}
	}
	x := rectX - w + p*(rectW+w)
	if !kernelbase.IsFinite32(x) {
		return RecapBeamFrame{}
	}
	return RecapBeamFrame{
		X:        x,
		W:        w,
		Envelope: envelope,
		Valid:    true,
	}
}
