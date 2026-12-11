package recordercore

import (
	"math"
	"time"
)

const (
	// InPlaceEqBarCount is the fixed number of equalizer bars rendered in
	// ExpansionInPlace recording mode.
	InPlaceEqBarCount = 4

	inPlaceAudibleThreshold float32 = 0.001
	inPlaceAlphaThreshold   float32 = 0.01
	inPlaceOpaqueThreshold  float32 = 0.999
	inPlaceMicScaleBase     float32 = 0.84
	inPlaceMicScaleRange    float32 = 0.16
)

// InPlaceAction identifies the primary button intent in ExpansionInPlace mode.
type InPlaceAction uint8

const (
	// InPlaceNoAction disables click activation on the in-place button.
	InPlaceNoAction InPlaceAction = iota
	// InPlaceStart invokes OnStart from Idle.
	InPlaceStart
	// InPlaceConfirm invokes OnConfirm from Recording.
	InPlaceConfirm
)

// InPlaceSignal holds the four newest sanitized amplitude bins and mean energy
// for the in-place equalizer and acoustic breath ring.
type InPlaceSignal struct {
	Bins     [InPlaceEqBarCount]float32
	Energy   float32
	Supplied bool
}

// RecentInPlaceSamples distinguishes omitted samples (Supplied=false, simulated
// vocal cadence) from host-supplied samples (Supplied=true, strictly driven by
// the newest sanitized amplitudes, settling to a quiet baseline on silence).
func RecentInPlaceSamples(samples []float32) InPlaceSignal {
	if len(samples) == 0 {
		return InPlaceSignal{}
	}
	var out InPlaceSignal
	var sum float32
	for i := range out.Bins {
		idx := max(0, len(samples)-InPlaceEqBarCount+i)
		v := clamp01Finite(samples[idx])
		out.Bins[i] = v
		sum += v
	}
	out.Energy = sum / float32(InPlaceEqBarCount)
	out.Supplied = true
	return out
}

// InPlaceActionPlan reports the initial action and button disabled/interactive
// flags derived from phase and callback presence before ancestor disable checks.
type InPlaceActionPlan struct {
	Action         InPlaceAction
	NativeDisabled bool
	Interactive    bool
}

// ResolveInPlaceAction determines the primary action, native disabled state,
// and interactivity for an in-place recorder button.
func ResolveInPlaceAction(phase Phase, disabled, hasStart, hasConfirm bool) InPlaceActionPlan {
	p := NormalizePhase(phase)
	action := InPlaceNoAction
	if !disabled {
		switch p {
		case PhaseIdle:
			if hasStart {
				action = InPlaceStart
			}
		case PhaseRecording:
			if hasConfirm {
				action = InPlaceConfirm
			}
		}
	}
	nativeDisabled := disabled || (p == PhaseIdle && !hasStart)
	return InPlaceActionPlan{
		Action:         action,
		NativeDisabled: nativeDisabled,
		Interactive:    !nativeDisabled && action != InPlaceNoAction,
	}
}

// InPlaceHintKind selects the localized tooltip/description format for an
// in-place recorder button.
type InPlaceHintKind uint8

const (
	// InPlaceHintPlain uses the action label directly as tooltip/description.
	InPlaceHintPlain InPlaceHintKind = iota
	// InPlaceHintRecordingWithCancel shows confirm label, elapsed time, and Esc hint.
	InPlaceHintRecordingWithCancel
	// InPlaceHintRecordingNoCancel shows confirm label and elapsed time.
	InPlaceHintRecordingNoCancel
	// InPlaceHintBusyWithCancel shows busy label and Esc hint.
	InPlaceHintBusyWithCancel
)

// ResolveInPlaceHint selects which tooltip/accessible-description variant to
// format for phase and cancel availability.
func ResolveInPlaceHint(phase Phase, hasCancel bool) InPlaceHintKind {
	switch NormalizePhase(phase) {
	case PhaseRecording:
		if hasCancel {
			return InPlaceHintRecordingWithCancel
		}
		return InPlaceHintRecordingNoCancel
	case PhaseProcessing:
		if hasCancel {
			return InPlaceHintBusyWithCancel
		}
		return InPlaceHintPlain
	default:
		return InPlaceHintPlain
	}
}

// InPlacePhaseSnapshot captures the phase transition state and active clock
// origins produced by InPlaceState.SyncPhase for one build pass.
type InPlacePhaseSnapshot struct {
	PhaseChanged  bool
	FromPhase     Phase
	Transitioning bool
	TransitionAt  time.Time
	RecordingAt   time.Time
	ProcessingAt  time.Time
}

// InPlaceState holds persistent UI-independent state for an ExpansionInPlace
// recorder across frames, including cross-phase pointer/key press gating,
// phase transition timing, tooltip suppression, and elapsed-string caching.
type InPlaceState struct {
	phase         Phase
	phaseSet      bool
	fromPhase     Phase
	transitionAt  time.Time
	transitioning bool
	recordingAt   time.Time
	processingAt  time.Time
	rendered      InPlaceAction
	pressed       InPlaceAction
	rejectRelease bool
	tooltip       tooltipSuppressor
	elapsed       elapsedCache
}

// ObserveKeyDown handles Enter/Space key-down events so auto-repeat is consumed
// and never crosses phases, while a fresh press clears stale pointer rejections.
func (s *InPlaceState) ObserveKeyDown(modsZero, isActivateKey, repeat bool) (consume bool) {
	if modsZero && isActivateKey {
		if repeat {
			return true
		}
		s.rejectRelease = false
		return false
	}
	return false
}

// ObservePointer tracks the action rendered at primary pointer-down so a host
// phase change before pointer-up rejects the obsolete release.
func (s *InPlaceState) ObservePointer(isPrimary, isDown, isUp, canceled bool) {
	if !isPrimary {
		return
	}
	if isDown {
		s.pressed = s.rendered
		s.rejectRelease = false
	} else if isUp {
		s.rejectRelease = !canceled && (s.pressed == InPlaceNoAction || s.pressed != s.rendered)
		s.pressed = InPlaceNoAction
	}
}

// AllowClick validates whether an activation for action belongs to the same
// phase action that was rendered when the interaction began, and updates the
// rendered action for the current build.
func (s *InPlaceState) AllowClick(action InPlaceAction, buttonHeld bool) bool {
	if s.pressed != action {
		s.pressed = InPlaceNoAction
	}
	allow := action != InPlaceNoAction && action == s.rendered
	if s.rejectRelease && !buttonHeld {
		allow = false
		s.rejectRelease = false
	}
	s.rendered = action
	return allow
}

// SyncPhase updates phase-transition timestamps, crossfade activation, and
// elapsed cache cleanup (resetting cached strings when Idle).
func (s *InPlaceState) SyncPhase(phase Phase, action InPlaceAction, now time.Time, reduced, animPaused bool) InPlacePhaseSnapshot {
	cur := NormalizePhase(phase)
	phaseChanged := s.phaseSet && cur != s.phase
	if !s.phaseSet {
		s.fromPhase = cur
		s.rendered = action
		s.phaseSet = true
		if cur == PhaseRecording {
			s.recordingAt = now
		} else if cur == PhaseProcessing {
			s.processingAt = now
		}
	} else if phaseChanged {
		if cur == PhaseRecording {
			s.recordingAt = now
		} else if cur == PhaseProcessing {
			s.processingAt = now
		}
		if reduced || animPaused {
			s.fromPhase = cur
			s.transitioning = false
		} else {
			s.fromPhase = s.phase
			s.transitionAt = now
			s.transitioning = true
		}
	} else if reduced || animPaused {
		s.fromPhase = cur
		s.transitioning = false
	}
	if cur == PhaseIdle {
		s.elapsed.reset()
	}
	s.phase = cur
	return InPlacePhaseSnapshot{
		PhaseChanged:  phaseChanged,
		FromPhase:     s.fromPhase,
		Transitioning: s.transitioning,
		TransitionAt:  s.transitionAt,
		RecordingAt:   s.recordingAt,
		ProcessingAt:  s.processingAt,
	}
}

// SyncTooltip updates hover tooltip suppression across phase changes and
// reports whether the visual tooltip should be displayed.
func (s *InPlaceState) SyncTooltip(phaseChanged, hasBounds, over bool) bool {
	return s.tooltip.sync(phaseChanged, hasBounds, over)
}

// FormatElapsed returns a cached "M:SS" reading for elapsed with zero
// allocations when the whole second is unchanged.
func (s *InPlaceState) FormatElapsed(elapsed time.Duration) string {
	return s.elapsed.format(elapsed)
}

// InPlacePulseFrame describes the inner acoustic breath ring painted during
// ExpansionInPlace recording.
type InPlacePulseFrame struct {
	Ring       Rect
	Alpha      float32
	Visible    bool
	NeedsFrame bool
}

// SampleInPlacePulse evaluates the inner breathing ring geometry and opacity
// at time now. Nonfinite bounds, degenerate rings, or nonpositive periods are
// handled without NaN or infinite loops.
func SampleInPlacePulse(bounds Rect, now, started time.Time, period time.Duration, signal InPlaceSignal, animPaused, strokeElevation bool) InPlacePulseFrame {
	if !bounds.allFinite() {
		return InPlacePulseFrame{}
	}
	ring := Rect{
		X: finiteAdd32(bounds.X, 1),
		Y: finiteAdd32(bounds.Y, 1),
		W: finiteSub32(bounds.W, 2),
		H: finiteSub32(bounds.H, 2),
	}
	if !ring.allFinite() || ring.W <= 0 || ring.H <= 0 {
		return InPlacePulseFrame{}
	}
	pulse := float32(0.5)
	needsFrame := false
	if !animPaused && period > 0 {
		elapsed := max(time.Duration(0), now.Sub(started))
		rad := float64(elapsed%period) / float64(period) * 2 * math.Pi
		pulse = clamp01Finite(float32(0.5 - 0.5*math.Cos(rad)))
		needsFrame = true
	}
	if signal.Supplied {
		energy := clamp01Finite(signal.Energy)
		pulse = clamp01Finite(0.55*pulse + 0.45*energy)
	}
	minA, maxA := float32(0.04), float32(0.22)
	if strokeElevation {
		minA, maxA = 0.08, 0.32
	}
	return InPlacePulseFrame{
		Ring:       ring,
		Alpha:      minA + (maxA-minA)*pulse,
		Visible:    true,
		NeedsFrame: needsFrame,
	}
}

// InPlaceTransitionFrame describes the cubic ease-out glyph crossfade between
// fromPhase and phase at time now.
type InPlaceTransitionFrame struct {
	HasFrom    bool
	FromPhase  Phase
	FromAlpha  float32
	HasTo      bool
	ToPhase    Phase
	ToAlpha    float32
	NeedsFrame bool
}

// SampleInPlaceTransition evaluates the glyph crossfade weights for one paint
// pass. Non-monotonic clocks clamp to 0; nonpositive durations or reduced/paused
// modes settle immediately to phase with alpha 1.
func SampleInPlaceTransition(phase, fromPhase Phase, transitioning bool, transitionAt, now time.Time, duration time.Duration, reduced, paused bool) InPlaceTransitionFrame {
	cur := NormalizePhase(phase)
	prev := NormalizePhase(fromPhase)
	if !transitioning || reduced || paused || prev == cur || duration <= 0 {
		return InPlaceTransitionFrame{
			HasTo:   true,
			ToPhase: cur,
			ToAlpha: 1,
		}
	}
	dt := max(time.Duration(0), now.Sub(transitionAt))
	if dt >= duration {
		return InPlaceTransitionFrame{
			HasTo:   true,
			ToPhase: cur,
			ToAlpha: 1,
		}
	}
	t := clamp01Finite(float32(dt) / float32(duration))
	inv := 1 - t
	eased := clamp01Finite(1 - inv*inv*inv)
	fromAlpha := 1 - eased
	return InPlaceTransitionFrame{
		HasFrom:    fromAlpha > inPlaceAlphaThreshold,
		FromPhase:  prev,
		FromAlpha:  fromAlpha,
		HasTo:      eased > inPlaceAlphaThreshold,
		ToPhase:    cur,
		ToAlpha:    eased,
		NeedsFrame: true,
	}
}

// InPlaceEqSpec configures one bar of the four-bar in-place equalizer.
// Period is supplied by the UI caller so timing constants stay single-sourced.
type InPlaceEqSpec struct {
	Peak    float32
	StaticH float32
	Period  time.Duration
	Phase   float64
	Inner   bool
}

// InPlaceEqBar holds the computed rectangle and color mix weight for one bar.
type InPlaceEqBar struct {
	Rect      Rect
	MixWeight float32
}

// InPlaceEqFrame holds the zero-allocation paint layout for all four equalizer
// bars plus the corner radius and animation continuation signal.
type InPlaceEqFrame struct {
	Bars       [InPlaceEqBarCount]InPlaceEqBar
	Radius     float32
	NeedsFrame bool
	Valid      bool
}

// SampleInPlaceEqualizer computes bar rectangles and color mix weights for the
// four-bar in-place equalizer with zero heap allocations.
func SampleInPlaceEqualizer(
	bounds Rect,
	specs [InPlaceEqBarCount]InPlaceEqSpec,
	signal InPlaceSignal,
	reveal float32,
	reduced, paused bool,
	now, started time.Time,
	m Metrics,
) InPlaceEqFrame {
	if !bounds.allFinite() || bounds.W <= 0 || bounds.H <= 0 {
		return InPlaceEqFrame{}
	}
	barW := clampNonNegFinite(m.EqBarWidth)
	gap := clampNonNegFinite(m.EqGap)
	minH := clampNonNegFinite(m.EqMinHeight)
	maxH := max(minH, clampNonNegFinite(m.EqMaxHeight))
	rev := clamp01Finite(reveal)

	totalW := float32(InPlaceEqBarCount)*barW + float32(InPlaceEqBarCount-1)*gap
	startX := bounds.X + (bounds.W-totalW)/2
	midY := bounds.Y + bounds.H/2
	if !isFinite(startX) {
		startX = saturateFloat32(float64(bounds.X) + (float64(bounds.W)-float64(totalW))/2)
	}
	if !isFinite(midY) {
		midY = saturateFloat32(float64(bounds.Y) + float64(bounds.H)/2)
	}

	hasAudibleSample := false
	if signal.Supplied {
		for _, v := range signal.Bins {
			if clamp01Finite(v) > inPlaceAudibleThreshold {
				hasAudibleSample = true
				break
			}
		}
	}

	hasValidPeriod := false
	for _, spec := range specs {
		if spec.Period > 0 {
			hasValidPeriod = true
			break
		}
	}

	animated := !reduced && !paused && hasValidPeriod && (!signal.Supplied || hasAudibleSample)
	var elapsed time.Duration
	if animated {
		elapsed = max(time.Duration(0), now.Sub(started))
	}

	out := InPlaceEqFrame{
		Radius:     barW / 2,
		NeedsFrame: animated,
		Valid:      true,
	}
	for i, spec := range specs {
		peak := clamp01Finite(spec.Peak)
		staticH := clamp01Finite(spec.StaticH)
		phase := spec.Phase
		if !isFinite64(phase) {
			phase = 0
		}

		var ratio float32
		if signal.Supplied {
			sample := clamp01Finite(signal.Bins[i])
			if sample > inPlaceAudibleThreshold {
				base := peak * (0.14 + 0.86*sample)
				if animated && spec.Period > 0 {
					sec := float64(elapsed) / float64(spec.Period)
					w1 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec+phase))
					w2 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec*1.87+phase*1.73))
					shimmer := float32(0.88 + 0.12*(0.74*w1+0.26*w2))
					ratio = clamp01Finite(base * shimmer)
				} else {
					ratio = clamp01Finite(base)
				}
			}
		} else if animated && spec.Period > 0 {
			sec := float64(elapsed) / float64(spec.Period)
			w1 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec+phase))
			w2 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec*1.87+phase*1.73))
			organic := float32(0.24 + 0.76*(0.74*w1+0.26*w2))
			ratio = clamp01Finite(peak * organic)
		} else {
			ratio = staticH
		}

		// Scale height smoothly out of the vertical centerline during morph-in/out.
		targetH := finiteLerp32(minH, maxH, ratio)
		h := finiteLerp32(minH, targetH, rev)
		x := finiteAdd32(startX, float32(i)*(barW+gap))
		barY := finiteSub32(midY, h/2)

		mixWeight := float32(0.18) + 0.52*ratio
		if spec.Inner {
			mixWeight = float32(0.55) + 0.45*ratio
		}
		out.Bars[i] = InPlaceEqBar{
			Rect:      Rect{X: x, Y: barY, W: barW, H: h},
			MixWeight: clamp01Finite(mixWeight),
		}
	}
	return out
}

// InPlaceMicRect returns the centered microphone icon rectangle inside bounds,
// applying a subtle scale-in curve during crossfades when motion is enabled.
func InPlaceMicRect(bounds Rect, iconSize, alpha float32, reduced bool) Rect {
	size := clampNonNegFinite(iconSize)
	a := clamp01Finite(alpha)
	if !reduced && a < inPlaceOpaqueThreshold {
		size *= inPlaceMicScaleBase + inPlaceMicScaleRange*a
	}
	return CenteredSquare(bounds, size)
}
