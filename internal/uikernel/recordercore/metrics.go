package recordercore

import (
	"math"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	defaultStripWidth float32 = 320
	stripVisibleEps   float32 = 0.001
	stripOpacitySpan  float32 = 0.25
	quietRevealSpan   float32 = 0.35
	micAlphaSpan      float32 = 0.45
	finishAlphaStart  float32 = 0.4
	finishAlphaSpan   float32 = 0.6
	glyphScaleBase    float32 = 0.88
	glyphScaleRange   float32 = 0.12
	processingArcPts          = 25
)

// Phase describes the caller-reported recording state.
type Phase uint8

const (
	// PhaseIdle shows the microphone, ready to request a recording.
	PhaseIdle Phase = iota
	// PhaseRecording shows supplied samples and elapsed time with cancel and finish.
	PhaseRecording
	// PhaseProcessing keeps the recorder open while the caller prepares the result.
	PhaseProcessing
)

// NormalizePhase clamps unsupported phase values to PhaseIdle.
func NormalizePhase(p Phase) Phase {
	if p > PhaseProcessing {
		return PhaseIdle
	}
	return p
}

// Size selects the recorder's height, anchor slot, ring radius, equalizer
// dimensions, and compact layout thresholds.
type Size uint8

const (
	// SizeDefault is the standard 40-DIP recorder slot and capsule height.
	SizeDefault Size = iota
	// SizeMedium is the 36-DIP size matching medium buttons.
	SizeMedium
	// SizeSmall is the compact 28-DIP size matching small buttons.
	SizeSmall
)

func normalizeSize(s Size) Size {
	switch s {
	case SizeMedium, SizeSmall:
		return s
	default:
		return SizeDefault
	}
}

// Expansion selects how the capsule opens around the microphone.
type Expansion uint8

const (
	// expansionCentered grows the control's layout width around its parent's alignment.
	expansionCentered Expansion = iota
	// ExpansionSlideLeft keeps a fixed square slot and reveals the capsule leftward.
	ExpansionSlideLeft
	// ExpansionSlideRight keeps a fixed square slot and reveals the capsule rightward.
	ExpansionSlideRight
	// ExpansionSlideAuto prefers leftward expansion when it fits, otherwise chooses
	// the side with more room inside the available slide bounds.
	ExpansionSlideAuto
	// expansionInPlace keeps a fixed square slot and switches states in place.
	expansionInPlace
)

// IsSliding reports whether e uses one of the fixed-slot sliding capsule modes.
func IsSliding(e Expansion) bool {
	return e >= ExpansionSlideLeft && e <= ExpansionSlideAuto
}

// Rect describes an axis-aligned rectangle in DIP coordinates.
type Rect = kernelbase.Rect

// Metrics holds UI-independent recorder layout, waveform, processing-ring,
// and in-place equalizer geometry for a normalized Size.
type Metrics struct {
	Size            Size
	Slot            float32
	Inner           float32
	ActiveDiameter  float32
	CancelSize      float32
	StripPadX       float32
	StripGap        float32
	GlyphBox        float32
	RingRadius      float32
	RingStroke      float32
	WaveformHeight  float32
	WaveformAmp     float32
	TimeMinWidth    float32
	TimeMaxWidth    float32
	MinTwoActions   float32
	HideSignalWidth float32
	HideTimeWidth   float32
	MinWidth        float32
	EqBarWidth      float32
	EqGap           float32
	EqMinHeight     float32
	EqMaxHeight     float32
}

// MetricsFor returns the geometry metrics for size, falling back to SizeDefault
// for zero and unsupported values.
func MetricsFor(size Size) Metrics {
	switch size {
	case SizeMedium:
		const slot = float32(36)
		return Metrics{
			Size:            SizeMedium,
			Slot:            slot,
			Inner:           slot - 2,
			ActiveDiameter:  28,
			CancelSize:      28,
			StripPadX:       3,
			StripGap:        6,
			GlyphBox:        20,
			RingRadius:      6.5,
			RingStroke:      1.4,
			WaveformHeight:  24,
			WaveformAmp:     21,
			TimeMinWidth:    34,
			TimeMaxWidth:    54,
			MinTwoActions:   slot * 2,
			HideSignalWidth: slot*2 + 24,
			HideTimeWidth:   144,
			MinWidth:        144,
			EqBarWidth:      3.0,
			EqGap:           2.0,
			EqMinHeight:     4.5,
			EqMaxHeight:     16.5,
		}
	case SizeSmall:
		const slot = float32(28)
		return Metrics{
			Size:            SizeSmall,
			Slot:            slot,
			Inner:           slot - 2,
			ActiveDiameter:  22,
			CancelSize:      22,
			StripPadX:       2,
			StripGap:        6,
			GlyphBox:        16,
			RingRadius:      5.5,
			RingStroke:      1.3,
			WaveformHeight:  18,
			WaveformAmp:     16,
			TimeMinWidth:    30,
			TimeMaxWidth:    48,
			MinTwoActions:   slot * 2,
			HideSignalWidth: slot*2 + 24,
			HideTimeWidth:   128,
			MinWidth:        128,
			EqBarWidth:      2.0,
			EqGap:           2.0,
			EqMinHeight:     3.5,
			EqMaxHeight:     13.0,
		}
	default:
		const slot = float32(40)
		return Metrics{
			Size:            SizeDefault,
			Slot:            slot,
			Inner:           slot - 2,
			ActiveDiameter:  32,
			CancelSize:      32,
			StripPadX:       3,
			StripGap:        8,
			GlyphBox:        20,
			RingRadius:      7,
			RingStroke:      1.4,
			WaveformHeight:  28,
			WaveformAmp:     25,
			TimeMinWidth:    36,
			TimeMaxWidth:    56,
			MinTwoActions:   slot * 2,
			HideSignalWidth: slot*2 + 24,
			HideTimeWidth:   160,
			MinWidth:        160,
			EqBarWidth:      3.0,
			EqGap:           3.0,
			EqMinHeight:     5.0,
			EqMaxHeight:     18.0,
		}
	}
}

// NormalizeWidth resolves a caller-requested strip width, substituting the
// default width for nonpositive or nonfinite inputs and enforcing m.MinWidth.
func NormalizeWidth(requested float32, m Metrics) float32 {
	w := requested
	if !kernelbase.PosFinite32(w) {
		w = defaultStripWidth
	}
	minW := kernelbase.ClampNonNeg32(m.MinWidth)
	if w < minW {
		return minW
	}
	return w
}

// StripSpan interpolates the capsule width between slot and width at expansion
// amount in [0, 1], preserving float32-primary parity on finite normal inputs
// and saturating via float64 on overflow.
func StripSpan(slot, width, amount float32) float32 {
	s := kernelbase.ClampNonNeg32(slot)
	w := kernelbase.ClampNonNeg32(width)
	a := kernelbase.Clamp01(amount)
	return kernelbase.FiniteLerp32(s, w, a)
}

// StripLayout describes the visibility and reveal opacities of an expanding
// recording capsule for one frame.
type StripLayout struct {
	ShowStrip    bool
	ShowSignal   bool
	ShowTime     bool
	StripOpacity float32
	QuietReveal  float32
}

// ResolveStripLayout evaluates strip, signal, and elapsed-time visibility plus
// reveal opacities from active state, visible phase, available signal width,
// and spring expansion amount.
func ResolveStripLayout(active bool, visiblePhase Phase, signalWidth, amount float32, m Metrics) StripLayout {
	a := kernelbase.Clamp01(amount)
	showStrip := active || a > stripVisibleEps
	sw := kernelbase.ClampNonNeg32(signalWidth)
	hideSignal := kernelbase.ClampNonNeg32(m.HideSignalWidth)
	hideTime := kernelbase.ClampNonNeg32(m.HideTimeWidth)
	vp := NormalizePhase(visiblePhase)
	showTime := sw >= hideTime
	showSignal := sw >= hideSignal && (vp != PhaseProcessing || showTime)
	return StripLayout{
		ShowStrip:    showStrip,
		ShowSignal:   showSignal,
		ShowTime:     showTime,
		StripOpacity: kernelbase.Clamp01(a / stripOpacitySpan),
		QuietReveal:  kernelbase.Clamp01(a / quietRevealSpan),
	}
}

// CrossedStripThresholds reports whether the actual committed width crossed
// either the hide-time or hide-signal threshold relative to signalWidth.
// Nonfinite widths never trigger spurious invalidation loops.
func CrossedStripThresholds(signalWidth, actualWidth float32, m Metrics) bool {
	if !kernelbase.IsFinite32(signalWidth) || !kernelbase.IsFinite32(actualWidth) {
		return false
	}
	hideTime := kernelbase.ClampNonNeg32(m.HideTimeWidth)
	hideSignal := kernelbase.ClampNonNeg32(m.HideSignalWidth)
	return (signalWidth >= hideTime) != (actualWidth >= hideTime) ||
		(signalWidth >= hideSignal) != (actualWidth >= hideSignal)
}

// AnchorFrame holds the interpolated disc and glyph visuals for the recorder's
// primary microphone/confirm/processing anchor button.
type AnchorFrame struct {
	Activation       float32
	Diameter         float32
	MicAlpha         float32
	FinishAlpha      float32
	MicScale         float32
	FinishScale      float32
	UseInverseMicInk bool
}

// ResolveAnchorFrame computes anchor disc diameter, glyph crossfade alphas,
// scales, and inverse-ink switch from expansion amount and size metrics.
func ResolveAnchorFrame(amount float32, m Metrics) AnchorFrame {
	a := kernelbase.Clamp01(amount)
	activation := kernelbase.Clamp01(a / quietRevealSpan)
	inner := kernelbase.ClampNonNeg32(m.Inner)
	activeDiam := kernelbase.ClampNonNeg32(m.ActiveDiameter)
	diameter := kernelbase.FiniteLerp32(inner, activeDiam, activation)
	micAlpha := kernelbase.Clamp01(1 - a/micAlphaSpan)
	finishAlpha := kernelbase.Clamp01((a - finishAlphaStart) / finishAlphaSpan)
	return AnchorFrame{
		Activation:       activation,
		Diameter:         diameter,
		MicAlpha:         micAlpha,
		FinishAlpha:      finishAlpha,
		MicScale:         glyphScaleBase + glyphScaleRange*micAlpha,
		FinishScale:      glyphScaleBase + glyphScaleRange*finishAlpha,
		UseInverseMicInk: activation > 0.5,
	}
}

// CenteredSquare returns a side-by-side square centered inside bounds.
// Nonfinite inputs or nonpositive side return the zero Rect.
func CenteredSquare(bounds Rect, side float32) Rect {
	if !kernelbase.IsFiniteRect(bounds) || !kernelbase.PosFinite32(side) {
		return Rect{}
	}
	x := bounds.X + (bounds.W-side)/2
	y := bounds.Y + (bounds.H-side)/2
	if !kernelbase.IsFinite32(x) {
		x = kernelbase.Saturate32(float64(bounds.X) + (float64(bounds.W)-float64(side))/2)
	}
	if !kernelbase.IsFinite32(y) {
		y = kernelbase.Saturate32(float64(bounds.Y) + (float64(bounds.H)-float64(side))/2)
	}
	return Rect{X: x, Y: y, W: side, H: side}
}

func makeProcessingArc(radius float32) [processingArcPts][2]float32 {
	var points [processingArcPts][2]float32
	for i := range points {
		a := -math.Pi/2 + float64(i)/float64(processingArcPts-1)*math.Pi*1.1
		points[i] = [2]float32{radius * float32(math.Cos(a)), radius * float32(math.Sin(a))}
	}
	return points
}

var processingArcs = [3][processingArcPts][2]float32{
	SizeDefault: makeProcessingArc(MetricsFor(SizeDefault).RingRadius),
	SizeMedium:  makeProcessingArc(MetricsFor(SizeMedium).RingRadius),
	SizeSmall:   makeProcessingArc(MetricsFor(SizeSmall).RingRadius),
}

// ProcessingArcPoints returns the precomputed polyline points for the
// processing waiting arc at size. The shared array is read-only.
func ProcessingArcPoints(size Size) *[processingArcPts][2]float32 {
	return &processingArcs[normalizeSize(size)]
}

// ProcessingRingAngle computes the clockwise rotation angle in degrees [0, 360)
// for the processing waiting ring at time now. Non-monotonic clocks, reduced
// motion, paused state, and nonpositive periods return 0.
func ProcessingRingAngle(now, started time.Time, period time.Duration, reduced, paused bool) float32 {
	if reduced || paused || period <= 0 {
		return 0
	}
	elapsed := now.Sub(started)
	if elapsed <= 0 {
		return 0
	}
	rem := elapsed % period
	angle := float32(rem) / float32(period) * 360
	if !kernelbase.IsFinite32(angle) || angle < 0 || angle >= 360 {
		return 0
	}
	return angle
}
