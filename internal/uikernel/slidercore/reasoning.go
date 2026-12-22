package slidercore

import (
	"math"
	"strconv"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Reasoning slider geometry, label spacing, and particle stream constants.
const (
	ReasoningInset       float32 = 16
	ReasoningTrackMargin float32 = 2
	ReasoningThumbRest   float32 = 28
	ReasoningThumbDrag   float32 = 32
	ReasoningTickSize    float32 = 4

	BasicReasoningTrackInset  float32 = 10
	BasicReasoningTickSize    float32 = 4
	BasicReasoningHandleWidth float32 = 4
	BasicReasoningHandleRest  float32 = 15
	BasicReasoningHandleDrag  float32 = 19
	BasicReasoningEdgePull    float32 = 8

	ReasoningLabelGap      float32 = 2
	ReasoningFallbackWidth float32 = 280
	ReasoningParticleCount         = 14
)

// Reasoning speed tier constants matching ui/slider.ReasoningSpeed values.
const (
	ReasoningSpeedStandard  = 0
	ReasoningSpeedFast      = 1
	ReasoningSpeedUltrafast = 2
)

// NormalizeReasoningSpeed resolves a reasoning speed tier to one of the
// recognized constants, defaulting unknown values to ReasoningSpeedStandard.
func NormalizeReasoningSpeed(speed int) int {
	switch speed {
	case ReasoningSpeedFast, ReasoningSpeedUltrafast:
		return speed
	default:
		return ReasoningSpeedStandard
	}
}

// FindReasoningIndex returns the index of the first stop with non-empty ID
// equal to selected, or -1 if no stop matches.
func FindReasoningIndex(count int, idAt func(int) string, selected string) int {
	if count <= 0 || idAt == nil {
		return -1
	}
	for i := range count {
		id := idAt(i)
		if id != "" && id == selected {
			return i
		}
	}
	return -1
}

// ReasoningSelectionFraction maps a selected stop index within count stops to
// [0, 1], returning 0 when unselected and 1 for a single selected stop.
func ReasoningSelectionFraction(index, count int) float32 {
	if index < 0 || count <= 0 {
		return 0
	}
	if count == 1 {
		return 1
	}
	if index >= count {
		return 1
	}
	return float32(index) / float32(count-1)
}

// ReasoningStopFraction returns the normalized [0, 1] track position for stop i
// out of count stops (returning 1 when count == 1).
func ReasoningStopFraction(i, count int) float32 {
	if count <= 0 {
		return 0
	}
	if count == 1 {
		return 1
	}
	if i <= 0 {
		return 0
	}
	if i >= count-1 {
		return 1
	}
	return float32(i) / float32(count-1)
}

// ReasoningClampIndex rounds numeric to a valid stop index in [0, count-1].
func ReasoningClampIndex(numeric float64, count int) int {
	if count <= 0 || math.IsNaN(numeric) {
		return 0
	}
	if math.IsInf(numeric, -1) {
		return 0
	}
	if math.IsInf(numeric, 1) {
		return count - 1
	}
	last := count - 1
	rounded := math.Round(numeric)
	if rounded <= 0 {
		return 0
	}
	if rounded >= float64(last) {
		return last
	}
	return int(rounded)
}

// AppendReasoningSignature appends a length-prefixed signature of all stop IDs
// into dst so callers can detect ordered ID changes without NUL ambiguity.
func AppendReasoningSignature(dst []byte, count int, idAt func(int) string) []byte {
	if count <= 0 || idAt == nil {
		return dst
	}
	for i := range count {
		id := idAt(i)
		dst = strconv.AppendInt(dst, int64(len(id)), 10)
		dst = append(dst, ':')
		dst = append(dst, id...)
	}
	return dst
}

// ReasoningStopDisplayText returns shortLabel when non-empty, otherwise label.
func ReasoningStopDisplayText(label, shortLabel string) string {
	if shortLabel != "" {
		return shortLabel
	}
	return label
}

// ReasoningStopFullText returns label when non-empty, otherwise shortLabel.
func ReasoningStopFullText(label, shortLabel string) string {
	if label != "" {
		return label
	}
	return shortLabel
}

// ReasoningLabelFontSize computes the label font size from the theme micro size
// and stop count, tightening slightly for 6 or more stops.
func ReasoningLabelFontSize(microSize float32, count int) float32 {
	if !IsFinite32(microSize) || microSize <= 0 {
		return 9.5
	}
	if count >= 6 {
		return max(float32(9.5), microSize-0.5)
	}
	return microSize
}

// ReasoningStopSlotWidth returns the clickable label slot width (at least 28 DIP)
// for a measured text width.
func ReasoningStopSlotWidth(textW float32) float32 {
	return max(float32(28), kernelbase.NonNegFinite32(textW)+8)
}

// ReasoningLabelSlot describes the placement and alignment of one clickable
// reasoning stop label below the track.
type ReasoningLabelSlot struct {
	At          float32
	SlotWidth   float32
	MarginStart float32
	Align       Align
	TextCenter  float32 // Logical distance from the slot start to the label center.
}

// ReasoningLabelsFit reports whether all stop label hit targets fit inside
// trackW without clipping or overlapping.
func ReasoningLabelsFit(widths []float32, trackW, trackInset, edgePull float32) bool {
	n := len(widths)
	if n <= 1 {
		return true
	}
	measureW := trackW
	if !IsFinite32(measureW) || measureW <= 0 {
		measureW = ReasoningFallbackWidth
	}
	trackInset = kernelbase.NonNegFinite32(trackInset)
	edgePull = kernelbase.FiniteOrZero32(edgePull)

	inset := min(trackInset, measureW/2)
	span := max(float32(0), measureW-2*inset)
	var prevRight float32
	for i := range n {
		slotW := ReasoningStopSlotWidth(widths[i])
		var left, right float32
		switch i {
		case 0:
			left = inset - edgePull
			right = left + slotW
		case n - 1:
			right = measureW - inset + edgePull
			left = right - slotW
		default:
			cx := inset + span*float32(i)/float32(n-1)
			left = cx - slotW/2
			right = cx + slotW/2
		}
		if left < -1 || right > measureW+1 {
			return false
		}
		if i > 0 && prevRight+ReasoningLabelGap > left {
			return false
		}
		prevRight = right
	}
	return true
}

// AppendReasoningLabelSlots checks whether the stop labels fit and appends one
// ReasoningLabelSlot per stop into dst when they do, reusing caller capacity.
func AppendReasoningLabelSlots(
	dst []ReasoningLabelSlot,
	widths []float32,
	trackW, trackInset, edgePull float32,
) ([]ReasoningLabelSlot, bool) {
	if !ReasoningLabelsFit(widths, trackW, trackInset, edgePull) {
		return dst, false
	}
	n := len(widths)
	edgePull = kernelbase.FiniteOrZero32(edgePull)
	for i := range n {
		at := float32(0)
		if n == 1 {
			at = 0.5
		} else {
			at = float32(i) / float32(n-1)
		}
		slotW := ReasoningStopSlotWidth(widths[i])
		marginStart := -slotW / 2
		align := AlignCenter
		textCenter := slotW / 2
		if n > 1 {
			if i == 0 {
				marginStart = -edgePull
				align = AlignStart
				textCenter = kernelbase.NonNegFinite32(widths[i]) / 2
			} else if i == n-1 {
				marginStart = -slotW + edgePull
				align = AlignEnd
				textCenter = slotW - kernelbase.NonNegFinite32(widths[i])/2
			}
		}
		dst = append(dst, ReasoningLabelSlot{
			At:          at,
			SlotWidth:   slotW,
			MarginStart: marginStart,
			Align:       align,
			TextCenter:  textCenter,
		})
	}
	return dst, true
}

// ReasoningCompactReadout builds the compact active label and step counter
// shown when full stop labels cannot fit without colliding.
func ReasoningCompactReadout(index, count int, fullText string) (activeText, stepText string) {
	if count < 0 {
		count = 0
	}
	if index < 0 || index >= count {
		return "—", "0 / " + strconv.Itoa(count)
	}
	return fullText, strconv.Itoa(index+1) + " / " + strconv.Itoa(count)
}

// BasicReasoningDragFraction maps a local pointer X during continuous drag on a
// BasicReasoningSlider into a clamped logical [0, 1] fraction.
func BasicReasoningDragFraction(pointerX, layoutW, inset float32, rtl bool) float32 {
	if !IsFinite32(pointerX) || !IsFinite32(layoutW) || !IsFinite32(inset) || layoutW <= 2*inset {
		return 0
	}
	raw := (pointerX - inset) / (layoutW - 2*inset)
	raw = kernelbase.Clamp01(raw)
	if rtl {
		return 1 - raw
	}
	return raw
}

// ReasoningTrackGeometry holds the precomputed capsule track, center span,
// handle/thumb anchor, and filled progress region for a reasoning slider.
type ReasoningTrackGeometry struct {
	TrackRect   Rect
	TrackRadius float32
	Inset       float32
	CenterLeft  float32
	CenterSpan  float32
	ThumbCX     float32
	ThumbCY     float32
	FillRect    Rect
	HasFill     bool
}

// ComputeReasoningTrack computes track, thumb center, and fill geometry for
// either ReasoningSlider (flushFill=false, trackMargin=2) or
// BasicReasoningSlider (flushFill=true, trackMargin=0).
func ComputeReasoningTrack(
	r Rect,
	trackHeight, trackMargin, inset, frac float32,
	rtl, hasSelection, flushFill bool,
) ReasoningTrackGeometry {
	if !IsFinite32(r.X) || !IsFinite32(r.Y) || !IsFinite32(r.W) || !IsFinite32(r.H) ||
		!IsFinite32(r.X+r.W) || !IsFinite32(r.Y+r.H) {
		return ReasoningTrackGeometry{}
	}
	trackHeight = kernelbase.NonNegFinite32(trackHeight)
	trackMargin = kernelbase.NonNegFinite32(trackMargin)
	inset = kernelbase.NonNegFinite32(inset)
	frac = kernelbase.Clamp01(frac)

	trackY := r.Y + (r.H-trackHeight)/2
	var trackRect Rect
	if flushFill {
		trackRect = Rect{
			X: r.X,
			Y: trackY,
			W: max(float32(0), r.W),
			H: trackHeight,
		}
	} else {
		trackRect = Rect{
			X: r.X + trackMargin,
			Y: trackY,
			W: max(trackHeight, r.W-2*trackMargin),
			H: trackHeight,
		}
	}
	trackRadius := trackHeight / 2

	effInset := min(inset, max(float32(0), r.W/2))
	centerLeft := r.X + effInset
	centerSpan := max(float32(0), r.W-2*effInset)
	logicalFrac := frac
	if rtl {
		logicalFrac = 1 - frac
	}
	thumbCX := centerLeft + logicalFrac*centerSpan
	thumbCY := r.Y + r.H/2
	if flushFill {
		thumbCY = trackRect.Y + trackRect.H/2
	}

	var fillRect Rect
	hasFill := false
	if hasSelection {
		atFull := frac >= 0.995
		if flushFill {
			if rtl {
				leftEdge := max(trackRect.X, thumbCX-effInset)
				if atFull {
					leftEdge = trackRect.X
				}
				fillRect = Rect{
					X: leftEdge,
					Y: trackRect.Y,
					W: max(float32(0), trackRect.X+trackRect.W-leftEdge),
					H: trackRect.H,
				}
			} else {
				rightEdge := min(trackRect.X+trackRect.W, thumbCX+effInset)
				if atFull {
					rightEdge = trackRect.X + trackRect.W
				}
				fillRect = Rect{
					X: trackRect.X,
					Y: trackRect.Y,
					W: max(float32(0), rightEdge-trackRect.X),
					H: trackRect.H,
				}
			}
		} else {
			if rtl {
				leftEdge := thumbCX
				if atFull {
					leftEdge = r.X
				}
				fillRect = Rect{
					X: leftEdge,
					Y: trackY,
					W: max(float32(0), (r.X+r.W)-leftEdge),
					H: trackHeight,
				}
			} else {
				rightEdge := thumbCX
				if atFull {
					rightEdge = r.X + r.W
				}
				fillRect = Rect{
					X: r.X,
					Y: trackY,
					W: max(float32(0), rightEdge-r.X),
					H: trackHeight,
				}
			}
		}
		hasFill = fillRect.W > 0
	}

	return ReasoningTrackGeometry{
		TrackRect:   trackRect,
		TrackRadius: trackRadius,
		Inset:       effInset,
		CenterLeft:  centerLeft,
		CenterSpan:  centerSpan,
		ThumbCX:     thumbCX,
		ThumbCY:     thumbCY,
		FillRect:    fillRect,
		HasFill:     hasFill,
	}
}

// BasicReasoningHandleRect computes the clamped vertical pill handle rectangle
// centered on geom's thumb anchor.
func BasicReasoningHandleRect(geom ReasoningTrackGeometry, handleWidth, handleHeight float32) Rect {
	handleWidth = kernelbase.NonNegFinite32(handleWidth)
	handleHeight = kernelbase.NonNegFinite32(handleHeight)
	clampedH := min(handleHeight, max(float32(4), geom.TrackRect.H-4))
	return Rect{
		X: geom.ThumbCX - handleWidth/2,
		Y: geom.ThumbCY - clampedH/2,
		W: handleWidth,
		H: clampedH,
	}
}

// ReasoningTick describes one circular stop dot along a reasoning slider track.
type ReasoningTick struct {
	Rect     Rect
	Radius   float32
	StopFrac float32
	Covered  bool
	InFill   bool
}

// AppendReasoningTicks appends one ReasoningTick per stop into dst, reusing
// caller capacity with zero heap allocations.
func AppendReasoningTicks(
	dst []ReasoningTick,
	geom ReasoningTrackGeometry,
	count int,
	tickSize, frac float32,
	rtl, hasSelection bool,
) []ReasoningTick {
	if count <= 0 {
		return dst
	}
	tickSize = kernelbase.NonNegFinite32(tickSize)
	tickR := tickSize / 2
	frac = kernelbase.Clamp01(frac)
	for i := range count {
		stopFrac := ReasoningStopFraction(i, count)
		visFrac := stopFrac
		if rtl {
			visFrac = 1 - stopFrac
		}
		tx := geom.CenterLeft + visFrac*geom.CenterSpan
		covered := hasSelection && stopFrac <= frac+0.001
		inFill := hasSelection && geom.HasFill && tx >= geom.FillRect.X && tx <= geom.FillRect.X+geom.FillRect.W
		dst = append(dst, ReasoningTick{
			Rect: Rect{
				X: tx - tickR,
				Y: geom.ThumbCY - tickR,
				W: tickSize,
				H: tickSize,
			},
			Radius:   tickR,
			StopFrac: stopFrac,
			Covered:  covered,
			InFill:   inFill,
		})
	}
	return dst
}

// ReasoningParticle defines the deterministic seed parameters for one stream
// or ambient particle along a ReasoningSlider track.
type ReasoningParticle struct {
	Delay    time.Duration
	Duration time.Duration
	Opacity  float32
	Scale    float32
	Top      float32
	X        float32
}

var reasoningParticleTable = buildReasoningParticles()

// ReasoningHash returns a deterministic pseudo-random value in [0, 1) for index
// and seed.
func ReasoningHash(index, seed int) float64 {
	v := math.Sin(float64(index+1)*12.9898+float64(seed)*78.233) * 43758.5453
	return v - math.Floor(v)
}

func buildReasoningParticles() [ReasoningParticleCount]ReasoningParticle {
	var out [ReasoningParticleCount]ReasoningParticle
	for i := range out {
		speed := 0.8 + ReasoningHash(i, 21)*0.4
		out[i] = ReasoningParticle{
			Delay:    time.Duration((float64(i)*0.14 + ReasoningHash(i, 17)*1.2) * float64(time.Second)),
			Duration: time.Duration(1.9 / speed * float64(time.Second)),
			Opacity:  float32(0.42 + ReasoningHash(i, 11)*0.55),
			Scale:    float32(0.55 + ReasoningHash(i, 12)*0.45),
			Top:      float32(0.16 + ReasoningHash(i, 23)*0.68),
			X:        float32(0.06 + ReasoningHash(i, 14)*0.88),
		}
	}
	return out
}

// ReasoningParticleSample holds the painted geometry and alpha values for one
// active particle in a ReasoningSlider stream frame.
type ReasoningParticleSample struct {
	HaloRect  Rect
	HaloR     float32
	HaloAlpha float32
	DotRect   Rect
	DotR      float32
	DotAlpha  float32
	HasTail   bool
	TailRect  Rect
	TailR     float32
	TailAngle float32
	TailAlpha float32
}

// ReasoningGlowSample holds the painted geometry and alpha scale for one
// ambient radial glow along an Ultra ReasoningSlider track.
type ReasoningGlowSample struct {
	Rect       Rect
	Radius     float32
	AlphaScale float32
}

// ReasoningStream tracks the monotonic stream phase and tick state for
// ReasoningSlider speed particles and Ultra track glow drift.
type ReasoningStream struct {
	phase    float64
	lastTick time.Time
	ticking  bool
}

// Stop halts phase accumulation until the next active Advance call.
func (s *ReasoningStream) Stop() {
	s.ticking = false
}

// isTicking reports whether the stream is currently accumulating speed phase.
func (s *ReasoningStream) isTicking() bool {
	return s.ticking
}

// lastTickAt returns the timestamp of the most recent Advance call.
func (s *ReasoningStream) lastTickAt() time.Time {
	return s.lastTick
}

// streamPhase returns the accumulated particle stream phase in seconds.
func (s *ReasoningStream) streamPhase() float64 {
	return s.phase
}

// Advance updates the stream phase to now when streamSpeed is active.
func (s *ReasoningStream) Advance(now time.Time, streamSpeed bool, ultrafastBlend float32) {
	blend := kernelbase.Clamp01(ultrafastBlend)
	if streamSpeed && s.ticking {
		if dt := now.Sub(s.lastTick).Seconds(); dt > 0 && dt < 0.25 {
			s.phase += dt * (1 + 0.85*float64(blend))
		}
	}
	s.ticking, s.lastTick = streamSpeed, now
}

// SampleUltraGlows computes the three ambient radial glows across trackRect.
func (s *ReasoningStream) SampleUltraGlows(trackRect Rect, rtl, effects bool, ultraBlend float32) [3]ReasoningGlowSample {
	blend := kernelbase.Clamp01(ultraBlend)
	drift := float32(0)
	if effects {
		phase := CyclePhase(s.lastTick, 6*time.Second)
		drift = float32(math.Sin(phase * 2 * math.Pi))
	}
	return [3]ReasoningGlowSample{
		reasoningGlowSample(trackRect, rtl, 0.16+0.04*drift, -14, 42, 52, 0.45*blend),
		reasoningGlowSample(trackRect, rtl, 0.66-0.05*drift, -10, 48, 46, 0.42*blend),
		reasoningGlowSample(trackRect, rtl, 0.88+0.03*drift, -6, 36, 40, 0.38*blend),
	}
}

func reasoningGlowSample(track Rect, rtl bool, position, dy, radius, height, alphaScale float32) ReasoningGlowSample {
	if rtl {
		position = 1 - position
	}
	return ReasoningGlowSample{
		Rect: Rect{
			X: track.X + track.W*position - radius,
			Y: track.Y + dy,
			W: 2 * radius,
			H: height,
		},
		Radius:     radius,
		AlphaScale: alphaScale,
	}
}

// SampleParticles appends the visible particles for one ReasoningSlider frame
// into dst, reusing caller capacity with zero heap allocations.
func (s *ReasoningStream) SampleParticles(
	trackRect, fillRect Rect,
	streamSpeed, rtl bool,
	particleAlpha, ultrafastBlend float32,
	dst []ReasoningParticleSample,
) []ReasoningParticleSample {
	pAlpha := kernelbase.Clamp01(particleAlpha)
	uBlend := kernelbase.Clamp01(ultrafastBlend)
	if pAlpha <= 0.01 ||
		!IsFinite32(trackRect.X) || !IsFinite32(trackRect.Y) || !IsFinite32(trackRect.W) || !IsFinite32(trackRect.H) ||
		!IsFinite32(fillRect.X) || !IsFinite32(fillRect.W) ||
		!IsFinite32(trackRect.X+trackRect.W) || !IsFinite32(trackRect.Y+trackRect.H) || !IsFinite32(fillRect.X+fillRect.W) {
		return dst
	}
	for _, pt := range reasoningParticleTable {
		var px, py, env float32
		py = trackRect.Y + pt.Top*trackRect.H
		if streamSpeed {
			period := pt.Duration.Seconds()
			cycle := math.Mod(s.phase+pt.Delay.Seconds(), period) / period
			if cycle < 0 {
				cycle += 1
			}
			travel := float32(1 - cycle)
			if rtl {
				travel = float32(cycle)
			}
			px = fillRect.X + travel*fillRect.W
			switch {
			case cycle < 0.08:
				env = float32(cycle / 0.08)
			case cycle > 0.92:
				env = float32((1 - cycle) / 0.08)
			default:
				env = 1
			}
		} else {
			phase := 2 * math.Pi * CyclePhase(s.lastTick.Add(pt.Delay), pt.Duration)
			dx := float32(math.Sin(phase)) * 3.5
			dy := float32(math.Cos(phase*0.85)) * 2.2
			px = trackRect.X + pt.X*trackRect.W + dx
			py += dy
			env = 1
		}
		a := pt.Opacity * env * pAlpha
		if a <= 0.01 {
			continue
		}
		dotR := 1.65 * pt.Scale
		haloR := dotR * 2.4
		sample := ReasoningParticleSample{
			HaloRect:  Rect{X: px - haloR, Y: py - haloR, W: haloR * 2, H: haloR * 2},
			HaloR:     haloR,
			HaloAlpha: 0.24 * a,
			DotRect:   Rect{X: px - dotR, Y: py - dotR, W: dotR * 2, H: dotR * 2},
			DotR:      dotR,
			DotAlpha:  0.88 * a,
		}
		if streamSpeed && uBlend > 0.05 {
			tailLen := (9 + 8*pt.Scale) * uBlend
			tailH := dotR * 1.35
			tailX := px
			tailAngle := float32(90)
			if rtl {
				tailX = px - tailLen
				tailAngle = 270
			}
			sample.HasTail = true
			sample.TailRect = Rect{X: tailX, Y: py - tailH/2, W: tailLen, H: tailH}
			sample.TailR = tailH / 2
			sample.TailAngle = tailAngle
			sample.TailAlpha = 0.72 * a * uBlend
		}
		dst = append(dst, sample)
	}
	return dst
}
