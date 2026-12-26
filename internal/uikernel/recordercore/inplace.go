package recordercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// InPlaceEqBarCount is the fixed number of equalizer bars rendered in
	// ExpansionInPlace recording mode.
	InPlaceEqBarCount = 4

	inPlaceAudibleThreshold float32 = 0.001

	inPlaceOpaqueThreshold float32 = 0.999
	inPlaceMicScaleBase    float32 = 0.84
	inPlaceMicScaleRange   float32 = 0.16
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
		v := kernelbase.Clamp01(samples[idx])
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
	PhaseChanged bool
	phase        Phase
	from         [3]float32
	transitionAt time.Time
	duration     time.Duration
	RecordingAt  time.Time
	ProcessingAt time.Time
}

// InPlaceState holds the current glyph transition, tooltip suppression and
// elapsed-string cache across builds.
type InPlaceState struct {
	snap     InPlacePhaseSnapshot
	phaseSet bool
	tooltip  tooltipSuppressor
	elapsed  elapsedCache
}

// SyncPhase starts a crossfade from the current glyph weights, including
// partially faded glyphs when another phase interrupts the transition.
func (s *InPlaceState) SyncPhase(phase Phase, now time.Time, duration time.Duration, reduced, animPaused bool) InPlacePhaseSnapshot {
	cur := NormalizePhase(phase)
	snap := &s.snap
	snap.PhaseChanged = s.phaseSet && cur != snap.phase
	if !s.phaseSet || snap.PhaseChanged {
		if cur == PhaseRecording {
			snap.RecordingAt = now
		} else if cur == PhaseProcessing {
			snap.ProcessingAt = now
		}
	}
	if reduced || animPaused || duration <= 0 {
		snap.duration = 0
	} else if snap.PhaseChanged {
		snap.from = snap.Transition(now, false, false).Alpha
		snap.transitionAt = now
		snap.duration = duration
	} else if now.Sub(snap.transitionAt) >= snap.duration {
		snap.duration = 0
	}
	if cur == PhaseIdle {
		s.elapsed.reset()
	}
	snap.phase = cur
	s.phaseSet = true
	return *snap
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
	if !kernelbase.IsFiniteRect(bounds) {
		return InPlacePulseFrame{}
	}
	ring := Rect{
		X: kernelbase.FiniteAdd32(bounds.X, 1),
		Y: kernelbase.FiniteAdd32(bounds.Y, 1),
		W: kernelbase.FiniteSub32(bounds.W, 2),
		H: kernelbase.FiniteSub32(bounds.H, 2),
	}
	if !kernelbase.IsFiniteRect(ring) || ring.W <= 0 || ring.H <= 0 {
		return InPlacePulseFrame{}
	}
	pulse := float32(0.5)
	needsFrame := false
	if !animPaused && period > 0 {
		elapsed := max(time.Duration(0), now.Sub(started))
		rad := float64(elapsed%period) / float64(period) * 2 * math.Pi
		pulse = kernelbase.Clamp01(float32(0.5 - 0.5*math.Cos(rad)))
		needsFrame = true
	}
	if signal.Supplied {
		energy := kernelbase.Clamp01(signal.Energy)
		pulse = kernelbase.Clamp01(0.55*pulse + 0.45*energy)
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

// InPlaceTransitionFrame gives the opacity of each glyph indexed by Phase.
type InPlaceTransitionFrame struct {
	Alpha      [3]float32
	NeedsFrame bool
}

// Transition samples the cubic ease-out crossfade at paint time.
func (s InPlacePhaseSnapshot) Transition(now time.Time, reduced, paused bool) InPlaceTransitionFrame {
	var f InPlaceTransitionFrame
	dt := max(time.Duration(0), now.Sub(s.transitionAt))
	if reduced || paused || dt >= s.duration {
		f.Alpha[s.phase] = 1
		return f
	}
	eased := kernelbase.EaseOutCubic(float32(dt) / float32(s.duration))
	for i, a := range s.from {
		f.Alpha[i] = a * (1 - eased)
	}
	f.Alpha[s.phase] += eased
	f.NeedsFrame = eased < 1
	return f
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
	if !kernelbase.IsFiniteRect(bounds) || bounds.W <= 0 || bounds.H <= 0 {
		return InPlaceEqFrame{}
	}
	barW := kernelbase.ClampNonNeg32(m.EqBarWidth)
	gap := kernelbase.ClampNonNeg32(m.EqGap)
	minH := kernelbase.ClampNonNeg32(m.EqMinHeight)
	maxH := max(minH, kernelbase.ClampNonNeg32(m.EqMaxHeight))
	rev := kernelbase.Clamp01(reveal)

	totalW := float32(InPlaceEqBarCount)*barW + float32(InPlaceEqBarCount-1)*gap
	startX := bounds.X + (bounds.W-totalW)/2
	midY := bounds.Y + bounds.H/2
	if !kernelbase.IsFinite32(startX) {
		startX = kernelbase.Saturate32(float64(bounds.X) + (float64(bounds.W)-float64(totalW))/2)
	}
	if !kernelbase.IsFinite32(midY) {
		midY = kernelbase.Saturate32(float64(bounds.Y) + float64(bounds.H)/2)
	}

	elapsed := max(time.Duration(0), now.Sub(started))
	out := InPlaceEqFrame{Radius: barW / 2, Valid: true}
	for i, spec := range specs {
		peak := kernelbase.Clamp01(spec.Peak)
		ratio := kernelbase.Clamp01(spec.StaticH)
		if signal.Supplied {
			sample := kernelbase.Clamp01(signal.Bins[i])
			ratio = 0
			if sample > inPlaceAudibleThreshold {
				ratio = peak * (0.14 + 0.86*sample)
			}
		}
		if !paused && !reduced && spec.Period > 0 && (!signal.Supplied || ratio > 0) {
			phase := spec.Phase
			if !kernelbase.IsFinite64(phase) {
				phase = 0
			}
			sec := float64(elapsed) / float64(spec.Period)
			w1 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec+phase))
			w2 := 0.5 - 0.5*math.Cos(2*math.Pi*(sec*1.87+phase*1.73))
			wave := 0.74*w1 + 0.26*w2
			if signal.Supplied {
				ratio *= float32(0.88 + 0.12*wave)
			} else {
				ratio = peak * float32(0.24+0.76*wave)
			}
			out.NeedsFrame = out.NeedsFrame || peak > 0
		}
		ratio = kernelbase.Clamp01(ratio)

		// Scale height smoothly out of the vertical centerline during morph-in/out.
		targetH := kernelbase.FiniteLerp32(minH, maxH, ratio)
		h := kernelbase.FiniteLerp32(minH, targetH, rev)
		x := kernelbase.FiniteAdd32(startX, float32(i)*(barW+gap))
		barY := kernelbase.FiniteSub32(midY, h/2)

		mixWeight := float32(0.18) + 0.52*ratio
		if spec.Inner {
			mixWeight = float32(0.55) + 0.45*ratio
		}
		out.Bars[i] = InPlaceEqBar{
			Rect:      Rect{X: x, Y: barY, W: barW, H: h},
			MixWeight: kernelbase.Clamp01(mixWeight),
		}
	}
	return out
}

// InPlaceMicRect returns the centered microphone icon rectangle inside bounds,
// applying a subtle scale-in curve during crossfades when motion is enabled.
func InPlaceMicRect(bounds Rect, iconSize, alpha float32, reduced bool) Rect {
	size := kernelbase.ClampNonNeg32(iconSize)
	a := kernelbase.Clamp01(alpha)
	if !reduced && a < inPlaceOpaqueThreshold {
		size *= inPlaceMicScaleBase + inPlaceMicScaleRange*a
	}
	return CenteredSquare(bounds, size)
}
