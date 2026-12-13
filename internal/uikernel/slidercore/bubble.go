package slidercore

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Floating value bubble geometry, lift, and velocity-tilt constants.
const (
	BubbleCapsuleHeight float32 = 24
	BubbleCapsuleRadius float32 = 10
	BubblePadX          float32 = 8
	BubbleMinWidth      float32 = 36
	BubbleTipWidth      float32 = 10
	BubbleTipHeight     float32 = 4.5
	BubbleThumbGap      float32 = 7
	BubbleEdgeMargin    float32 = 8
	BubbleLiftDistance  float32 = 6
	BubbleMinScale      float32 = 0.72

	BubbleMaxTiltDeg  float64 = 14
	BubbleVelDeadzone float64 = 55
	BubbleVelScale    float64 = 520
	BubbleVelSnapEps  float64 = 5
	BubbleVelHoldSec  float64 = 0.028
	BubbleVelDecaySec float64 = 0.055
	BubbleVelEMAConst float64 = 0.028
	BubbleMaxGapSec   float64 = 0.12
	BubbleMinDtSec    float64 = 0.008
)

// BubbleSchedule describes the follow-up wake required after sampling bubble
// tilt inertia.
type BubbleSchedule uint8

const (
	// BubbleScheduleNone indicates bubble velocity is settled and no wake is needed.
	BubbleScheduleNone BubbleSchedule = iota
	// BubbleScheduleFrame requests another animation frame to continue velocity decay.
	BubbleScheduleFrame
	// BubbleScheduleIdlePoll requests a short delayed check until the velocity hold window expires.
	BubbleScheduleIdlePoll
)

// BubbleFrameInput carries the interaction flags needed to decide bubble
// visibility, motion settlement, and key-step dwell for one frame.
type BubbleFrameInput struct {
	Now          time.Time
	KeyStepHold  time.Duration
	HideBubble   bool
	Reduced      bool
	Instant      bool
	Disabled     bool
	Visible      bool
	WindowActive bool
	Rotated      bool
	Pressed      bool
	FocusVisible bool
	HasFocus     bool
	KeyStepFired bool
	KeyStepAt    time.Time
}

// BubbleFrameDecision reports the resolved bubble visibility and settlement
// flags for a single frame.
type BubbleFrameDecision struct {
	Still            bool
	HardCut          bool
	BubbleActive     bool
	KeyStepRemaining time.Duration
}

// BubblePlacementInput supplies measured text width, thumb anchor coordinates,
// viewport bounds, and current animation channels for bubble placement.
type BubblePlacementInput struct {
	TextWidth float32
	AnchorX   float32
	AnchorTop float32
	AnchorBot float32
	ViewportW float32
	ViewportH float32
	Open      float32
	Tilt      float32
}

// BubblePlacement holds the computed screen-space box, tip offset, transform
// pivot, clamped rotation, scale, and opacity for a floating value bubble.
type BubblePlacement struct {
	Width    float32
	Height   float32
	Left     float32
	Top      float32
	TipX     float32
	Flipped  bool
	PivotX   float32
	PivotY   float32
	DrawTilt float32
	Scale    float32
	Opacity  float32
}

// PathOpKind identifies a vector path primitive in a bubble outline.
type PathOpKind = kernelbase.PathOpKind

const (
	// PathMoveTo starts a subpath at (X1, Y1).
	PathMoveTo = kernelbase.PathMoveTo
	// PathLineTo adds a straight segment to (X1, Y1).
	PathLineTo = kernelbase.PathLineTo
	// PathQuadTo adds a quadratic Bezier curve with control (X1, Y1) to (X2, Y2).
	PathQuadTo = kernelbase.PathQuadTo
	// PathCubeTo adds a cubic Bezier curve with controls (X1, Y1), (X2, Y2) to (X3, Y3).
	PathCubeTo = kernelbase.PathCubeTo
	// PathClose closes the current subpath.
	PathClose = kernelbase.PathClose
)

// PathOp is a single UI-independent vector path command.
type PathOp struct {
	Kind PathOpKind
	X1   float32
	Y1   float32
	X2   float32
	Y2   float32
	X3   float32
	Y3   float32
}

// BubbleTracker maintains floating value bubble anchor retention, keyboard-step
// dwell expiration, and velocity-driven tilt inertia across frames. The zero
// value is idle and ready for use.
type BubbleTracker struct {
	hasPos        bool
	lastThumbX    float32
	lastMoveTime  time.Time
	lastFrameTime time.Time
	velX          float64
	lastPressed   bool
	lastThumbIdx  int
	lastLabel     string
	lastAnchorX   float32
	lastAnchorTop float32
	lastAnchorBot float32
	hasAnchor     bool
	keyStepUntil  time.Time
}

// Reset clears active inertia, cached anchor geometry, and key-step dwell state.
func (b *BubbleTracker) Reset() {
	b.hasPos = false
	b.velX = 0
	b.lastPressed = false
	b.lastThumbIdx = 0
	b.lastLabel = ""
	b.hasAnchor = false
	b.keyStepUntil = time.Time{}
}

// ArmKeyStep extends the keyboard-step bubble dwell deadline from now by hold.
func (b *BubbleTracker) ArmKeyStep(now time.Time, hold time.Duration) {
	if hold <= 0 {
		b.keyStepUntil = time.Time{}
		return
	}
	b.keyStepUntil = now.Add(hold)
}

// KeyStepRemaining reports whether a keyboard-step bubble dwell is still active
// at now and, if so, the positive duration remaining until it expires.
func (b *BubbleTracker) KeyStepRemaining(now time.Time, eligible bool) (bool, time.Duration) {
	if !eligible || b.keyStepUntil.IsZero() {
		b.keyStepUntil = time.Time{}
		return false, 0
	}
	if !now.Before(b.keyStepUntil) {
		b.keyStepUntil = time.Time{}
		return false, 0
	}
	return true, b.keyStepUntil.Sub(now)
}

// ResolveFrame centralizes reset, keyboard-step dwell consumption, motion
// settlement, and bubble activation for single and range sliders.
func (b *BubbleTracker) ResolveFrame(in BubbleFrameInput) BubbleFrameDecision {
	if in.Rotated || in.Disabled {
		b.Reset()
	}
	if in.KeyStepFired && !in.Disabled && !in.HideBubble && in.Visible && in.WindowActive {
		at := in.KeyStepAt
		if at.IsZero() {
			at = in.Now
		}
		b.ArmKeyStep(at, in.KeyStepHold)
	}
	still := in.Reduced || in.Instant || in.Disabled || !in.Visible || !in.WindowActive
	hardCut := in.Rotated || in.Disabled || !in.Visible || !in.WindowActive || in.HideBubble
	keyActive, remaining := b.KeyStepRemaining(
		in.Now,
		in.HasFocus && !in.Pressed && !in.Disabled && !in.HideBubble && in.Visible && in.WindowActive,
	)
	bubbleActive := !in.HideBubble && !in.Disabled && in.Visible && in.WindowActive && (in.Pressed || in.FocusVisible || keyActive)
	return BubbleFrameDecision{
		Still:            still,
		HardCut:          hardCut,
		BubbleActive:     bubbleActive,
		KeyStepRemaining: remaining,
	}
}

// SetAnchor updates the cached window-space anchor when all coordinates are
// finite, and stores label as the most recently formatted value text.
func (b *BubbleTracker) SetAnchor(x, top, bot float32, label string) {
	if IsFinite32(x) && IsFinite32(top) && IsFinite32(bot) {
		b.lastAnchorX = x
		b.lastAnchorTop = top
		b.lastAnchorBot = bot
		b.hasAnchor = true
	}
	b.lastLabel = label
}

// HasAnchor reports whether a valid anchor position has been recorded.
func (b *BubbleTracker) HasAnchor() bool {
	return b.hasAnchor
}

// Anchor returns the most recently recorded anchor coordinates.
func (b *BubbleTracker) Anchor() (x, top, bot float32) {
	return b.lastAnchorX, b.lastAnchorTop, b.lastAnchorBot
}

// Label returns the most recently formatted bubble value text.
func (b *BubbleTracker) Label() string {
	return b.lastLabel
}

// LastThumbIdx returns the last thumb index recorded by the tracker.
func (b *BubbleTracker) LastThumbIdx() int {
	return b.lastThumbIdx
}

// SetLastThumbIdx updates the active thumb index tracked for range sliders.
func (b *BubbleTracker) SetLastThumbIdx(idx int) {
	b.lastThumbIdx = idx
}

// SampleTiltTarget updates the horizontal drag velocity estimate at now and
// returns the target bubble tilt angle in degrees along with any wake needed
// to finish velocity decay.
func (b *BubbleTracker) SampleTiltTarget(now time.Time, dragging, still bool, thumbIdx int, anchorX float32) (float32, BubbleSchedule) {
	if !dragging || still || !IsFinite32(anchorX) {
		b.velX = 0
		b.hasPos = false
		b.lastPressed = false
		return 0, BubbleScheduleNone
	}
	if !b.hasPos || !b.lastPressed || b.lastThumbIdx != thumbIdx {
		b.hasPos = true
		b.lastPressed = true
		b.lastThumbIdx = thumbIdx
		b.lastThumbX = anchorX
		b.lastMoveTime = now
		b.lastFrameTime = now
		b.velX = 0
		return 0, BubbleScheduleNone
	}

	schedule := BubbleScheduleNone
	dtFrame := now.Sub(b.lastFrameTime).Seconds()
	dx := float64(anchorX - b.lastThumbX)
	if math.Abs(dx) > 0.01 {
		dtMove := now.Sub(b.lastMoveTime).Seconds()
		switch {
		case dtMove > 0 && dtMove <= BubbleMaxGapSec:
			instV := dx / max(dtMove, BubbleMinDtSec)
			alpha := 1 - math.Exp(-dtMove/BubbleVelEMAConst)
			if instV*b.velX < 0 {
				alpha = max(alpha, 0.75)
			}
			b.velX += (instV - b.velX) * alpha
		case dtMove == 0:
			instV := dx / 0.016
			b.velX += (instV - b.velX) * 0.5
		default:
			b.velX = 0
		}
		if !IsFinite64(b.velX) {
			b.velX = 0
		}
		b.lastThumbX = anchorX
		b.lastMoveTime = now
	} else if b.velX != 0 {
		idle := now.Sub(b.lastMoveTime).Seconds()
		switch {
		case idle < 0:
			b.velX = 0
		case idle > BubbleVelHoldSec:
			if dtFrame > 0 {
				b.velX *= math.Exp(-dtFrame / BubbleVelDecaySec)
			}
			if !IsFinite64(b.velX) || math.Abs(b.velX) < BubbleVelSnapEps {
				b.velX = 0
			} else {
				schedule = BubbleScheduleFrame
			}
		default:
			schedule = BubbleScheduleIdlePoll
		}
	}
	b.lastFrameTime = now

	absV := math.Abs(b.velX)
	if absV <= BubbleVelDeadzone {
		return 0, schedule
	}
	mag := BubbleMaxTiltDeg * math.Tanh((absV-BubbleVelDeadzone)/BubbleVelScale)
	return float32(-math.Copysign(mag, b.velX)), schedule
}

// ComputeBubblePlacement computes the clamped floating bubble box, tip offset,
// vertical flip decision, transform pivot, draw tilt, scale, and opacity.
// Placement arithmetic runs in float64 and saturates only beyond float32 range
// so normal spring overshoot is preserved verbatim while extreme inputs stay finite.
func ComputeBubblePlacement(in BubblePlacementInput) BubblePlacement {
	textW := float64(kernelbase.NonNegFinite32(in.TextWidth))
	anchorX := float64(kernelbase.FiniteOrZero32(in.AnchorX))
	anchorTop := float64(kernelbase.FiniteOrZero32(in.AnchorTop))
	anchorBot := float64(kernelbase.FiniteOrZero32(in.AnchorBot))
	winW := float64(kernelbase.NonNegFinite32(in.ViewportW))
	winH := float64(kernelbase.NonNegFinite32(in.ViewportH))
	open := float64(kernelbase.FiniteOrZero32(in.Open))
	tilt := float64(kernelbase.FiniteOrZero32(in.Tilt))

	minW := float64(BubbleMinWidth)
	edge := float64(BubbleEdgeMargin)
	gap := float64(BubbleThumbGap)

	bubbleW := max(minW, math.Ceil(textW)+2*float64(BubblePadX))
	if winW > 2*edge {
		bubbleW = min(bubbleW, max(minW, winW-2*edge))
	}
	bubbleW = float64(kernelbase.Saturate32(bubbleW))
	totalH := float64(BubbleCapsuleHeight) + float64(BubbleTipHeight)

	anchorH := max(0.0, anchorBot-anchorTop)
	above := max(0.0, anchorTop-edge-gap)
	below := max(0.0, winH-anchorTop-anchorH-edge-gap)
	flipped := above < totalH && below > above

	left := anchorX - bubbleW/2
	if winW > 0 {
		maxLeft := max(edge, winW-edge-bubbleW)
		left = max(edge, min(maxLeft, left))
	}

	var top float64
	lift := (1 - open) * float64(BubbleLiftDistance)
	if flipped {
		top = anchorBot + gap - lift
	} else {
		top = anchorTop - gap - totalH + lift
	}

	minTipX := min(bubbleW/2, float64(BubbleCapsuleRadius)+float64(BubbleTipWidth)/2+1)
	tipX := max(minTipX, min(bubbleW-minTipX, anchorX-left))
	pivotX := tipX / bubbleW
	pivotY := float32(1)

	drawTilt := max(-BubbleMaxTiltDeg, min(BubbleMaxTiltDeg, tilt))
	if flipped {
		pivotY = 0
		drawTilt = -drawTilt
	}

	minScale := float64(BubbleMinScale)
	scale := minScale + (1-minScale)*open
	if scale < 0.05 {
		scale = 0.05
	}
	opacity := max(0.0, min(1.0, open))

	return BubblePlacement{
		Width:    kernelbase.Saturate32(bubbleW),
		Height:   kernelbase.Saturate32(totalH),
		Left:     kernelbase.Saturate32(left),
		Top:      kernelbase.Saturate32(top),
		TipX:     kernelbase.Saturate32(tipX),
		Flipped:  flipped,
		PivotX:   kernelbase.Saturate32(pivotX),
		PivotY:   pivotY,
		DrawTilt: kernelbase.Saturate32(drawTilt),
		Scale:    kernelbase.Saturate32(scale),
		Opacity:  kernelbase.Saturate32(opacity),
	}
}

// AppendBubbleOutline appends the closed vector outline commands for a rounded
// bubble capsule joined seamlessly to its pointer tip into dst, reusing caller
// capacity for zero heap allocations.
func AppendBubbleOutline(dst []PathOp, ox, oy, w, ch, r, tipX, tipW, tipH float32, flipped bool) []PathOp {
	ox64 := float64(kernelbase.FiniteOrZero32(ox))
	oy64 := float64(kernelbase.FiniteOrZero32(oy))
	w64 := float64(kernelbase.NonNegFinite32(w))
	ch64 := float64(kernelbase.NonNegFinite32(ch))
	r64 := float64(kernelbase.NonNegFinite32(r))
	tipW64 := float64(kernelbase.NonNegFinite32(tipW))
	tipH64 := float64(kernelbase.NonNegFinite32(tipH))
	if r64 > ch64/2 {
		r64 = ch64 / 2
	}
	if r64 > w64/2 {
		r64 = w64 / 2
	}
	tipX64 := w64 / 2
	if IsFinite32(tipX) {
		tipX64 = float64(tipX)
	}
	tipX64 = max(r64, min(w64-r64, tipX64))

	const kappa = 0.55228475
	k := r64 * kappa
	halfTip := tipW64 / 2
	const shoulder = 1.5
	const apex = 1.2
	tipLeftOuter := max(r64, tipX64-halfTip-shoulder)
	tipRightOuter := min(w64-r64, tipX64+halfTip+shoulder)
	tipLeftCtrl := max(r64, tipX64-halfTip*0.72)
	tipRightCtrl := min(w64-r64, tipX64+halfTip*0.72)
	f := kernelbase.Saturate32

	if !flipped {
		return append(dst,
			PathOp{Kind: PathMoveTo, X1: f(ox64 + r64), Y1: f(oy64)},
			PathOp{Kind: PathLineTo, X1: f(ox64 + w64 - r64), Y1: f(oy64)},
			PathOp{Kind: PathCubeTo, X1: f(ox64 + w64 - r64 + k), Y1: f(oy64), X2: f(ox64 + w64), Y2: f(oy64 + r64 - k), X3: f(ox64 + w64), Y3: f(oy64 + r64)},
			PathOp{Kind: PathLineTo, X1: f(ox64 + w64), Y1: f(oy64 + ch64 - r64)},
			PathOp{Kind: PathCubeTo, X1: f(ox64 + w64), Y1: f(oy64 + ch64 - r64 + k), X2: f(ox64 + w64 - r64 + k), Y2: f(oy64 + ch64), X3: f(ox64 + w64 - r64), Y3: f(oy64 + ch64)},
			PathOp{Kind: PathLineTo, X1: f(ox64 + tipRightOuter), Y1: f(oy64 + ch64)},
			PathOp{Kind: PathQuadTo, X1: f(ox64 + tipRightCtrl), Y1: f(oy64 + ch64), X2: f(ox64 + tipX64 + apex), Y2: f(oy64 + ch64 + tipH64 - apex*0.7)},
			PathOp{Kind: PathQuadTo, X1: f(ox64 + tipX64), Y1: f(oy64 + ch64 + tipH64 + 0.3), X2: f(ox64 + tipX64 - apex), Y2: f(oy64 + ch64 + tipH64 - apex*0.7)},
			PathOp{Kind: PathQuadTo, X1: f(ox64 + tipLeftCtrl), Y1: f(oy64 + ch64), X2: f(ox64 + tipLeftOuter), Y2: f(oy64 + ch64)},
			PathOp{Kind: PathLineTo, X1: f(ox64 + r64), Y1: f(oy64 + ch64)},
			PathOp{Kind: PathCubeTo, X1: f(ox64 + r64 - k), Y1: f(oy64 + ch64), X2: f(ox64), Y2: f(oy64 + ch64 - r64 + k), X3: f(ox64), Y3: f(oy64 + ch64 - r64)},
			PathOp{Kind: PathLineTo, X1: f(ox64), Y1: f(oy64 + r64)},
			PathOp{Kind: PathCubeTo, X1: f(ox64), Y1: f(oy64 + r64 - k), X2: f(ox64 + r64 - k), Y2: f(oy64), X3: f(ox64 + r64), Y3: f(oy64)},
			PathOp{Kind: PathClose},
		)
	}

	top := oy64 + tipH64
	bot := top + ch64
	return append(dst,
		PathOp{Kind: PathMoveTo, X1: f(ox64 + r64), Y1: f(top)},
		PathOp{Kind: PathLineTo, X1: f(ox64 + tipLeftOuter), Y1: f(top)},
		PathOp{Kind: PathQuadTo, X1: f(ox64 + tipLeftCtrl), Y1: f(top), X2: f(ox64 + tipX64 - apex), Y2: f(oy64 + apex*0.7)},
		PathOp{Kind: PathQuadTo, X1: f(ox64 + tipX64), Y1: f(oy64 - 0.3), X2: f(ox64 + tipX64 + apex), Y2: f(oy64 + apex*0.7)},
		PathOp{Kind: PathQuadTo, X1: f(ox64 + tipRightCtrl), Y1: f(top), X2: f(ox64 + tipRightOuter), Y2: f(top)},
		PathOp{Kind: PathLineTo, X1: f(ox64 + w64 - r64), Y1: f(top)},
		PathOp{Kind: PathCubeTo, X1: f(ox64 + w64 - r64 + k), Y1: f(top), X2: f(ox64 + w64), Y2: f(top + r64 - k), X3: f(ox64 + w64), Y3: f(top + r64)},
		PathOp{Kind: PathLineTo, X1: f(ox64 + w64), Y1: f(bot - r64)},
		PathOp{Kind: PathCubeTo, X1: f(ox64 + w64), Y1: f(bot - r64 + k), X2: f(ox64 + w64 - r64 + k), Y2: f(bot), X3: f(ox64 + w64 - r64), Y3: f(bot)},
		PathOp{Kind: PathLineTo, X1: f(ox64 + r64), Y1: f(bot)},
		PathOp{Kind: PathCubeTo, X1: f(ox64 + r64 - k), Y1: f(bot), X2: f(ox64), Y2: f(bot - r64 + k), X3: f(ox64), Y3: f(bot - r64)},
		PathOp{Kind: PathLineTo, X1: f(ox64), Y1: f(top + r64)},
		PathOp{Kind: PathCubeTo, X1: f(ox64), Y1: f(top + r64 - k), X2: f(ox64 + r64 - k), Y2: f(top), X3: f(ox64 + r64), Y3: f(top)},
		PathOp{Kind: PathClose},
	)
}

// FormatBubbleValue formats v for the floating value bubble using custom when
// non-nil, or automatically choosing fixed or scientific precision from step
// and range [minVal, maxVal].
func FormatBubbleValue(v, minVal, maxVal, step float64, custom func(float64) string) string {
	if !IsFinite64(v) {
		if custom != nil {
			return custom(v)
		}
		return strconv.FormatFloat(v, 'g', 4, 64)
	}
	v = normalizeZero(v)
	if custom != nil {
		return custom(v)
	}

	var (
		decimals int
		res      float64
		useSci   bool
	)
	if IsFinite64(step) && step > 0 {
		res = step
		decimals = max(FloatDecimals(step), FloatDecimals(minVal))
		if decimals > 6 || (math.Abs(v) >= 1e9 && step >= 1e6) || math.Abs(v) >= 1e12 {
			useSci = true
		}
	} else {
		span := maxVal - minVal
		if !IsFinite64(span) || span <= 0 {
			useSci = true
		} else {
			res = span / 100
			switch {
			case span >= 20:
				decimals = 0
			case span >= 2:
				decimals = 1
			case span >= 0.2:
				decimals = 2
			case span >= 0.02:
				decimals = 3
			default:
				useSci = true
			}
			if (math.Abs(v) >= 1e9 && span >= 1e7) || math.Abs(v) >= 1e12 {
				useSci = true
			}
		}
	}

	if useSci {
		return formatBubbleScientific(v, res)
	}
	if v != 0 && decimals > 0 && math.Abs(v) < math.Pow10(-decimals-1) && step > 0 {
		return formatBubbleScientific(v, res)
	}
	out := strconv.FormatFloat(v, 'f', decimals, 64)
	if strings.HasPrefix(out, "-") && isFormattedZero(out[1:]) {
		return out[1:]
	}
	return out
}

func formatBubbleScientific(v, res float64) string {
	if v == 0 {
		return "0"
	}
	sig := 4
	if res > 0 && IsFinite64(res) {
		expV := int(math.Floor(math.Log10(math.Abs(v))))
		expR := int(math.Floor(math.Log10(res)))
		mant := FloatSignificantDigits(res)
		needed := expV - expR + mant
		if needed > sig {
			sig = needed
		}
	}
	sig = max(4, min(15, sig))
	out := strconv.FormatFloat(v, 'g', sig, 64)
	if strings.HasPrefix(out, "-") && isFormattedZero(out[1:]) {
		return out[1:]
	}
	return out
}

func isFormattedZero(s string) bool {
	for i := range len(s) {
		if s[i] != '0' && s[i] != '.' {
			return false
		}
	}
	return true
}
