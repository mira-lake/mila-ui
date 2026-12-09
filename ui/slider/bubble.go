package slider

import (
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	bubbleCapsuleHeight float32 = 24
	bubbleCapsuleRadius float32 = 10
	bubblePadX          float32 = 8
	bubbleMinWidth      float32 = 36
	bubbleTipWidth      float32 = 10
	bubbleTipHeight     float32 = 4.5
	bubbleThumbGap      float32 = 7
	bubbleEdgeMargin    float32 = 8
	bubbleLiftDistance  float32 = 6
	bubbleMinScale      float32 = 0.72

	bubbleMaxTiltDeg  float64 = 14
	bubbleVelDeadzone float64 = 55
	bubbleVelScale    float64 = 520
	bubbleVelSnapEps  float64 = 5
	bubbleVelHoldSec  float64 = 0.028
	bubbleVelDecaySec float64 = 0.055
	bubbleVelEMAConst float64 = 0.028
	bubbleMaxGapSec   float64 = 0.12
	bubbleMinDtSec    float64 = 0.008

	sliderBubbleKeyStepHold      = 900 * time.Millisecond
	sliderBubbleIdlePollInterval = 30 * time.Millisecond
)

var (
	bubbleOpenSpring = ui.Animation{
		Spring: ui.SpringOptions{Stiffness: 420, Damping: 26, Precision: 0.005},
	}
	bubbleCloseSpring = ui.Animation{
		Spring: ui.SpringOptions{Stiffness: 520, Damping: 42, Precision: 0.005},
	}
	bubbleTiltSpring = ui.Animation{
		Spring: ui.SpringOptions{Stiffness: 200, Damping: 13.5, Precision: 0.05},
	}
)

type bubbleMeasureKey struct {
	text      string
	font      string
	size      float32
	textScale float32
}

type bubblePathKey struct {
	ox      float32
	oy      float32
	w       float32
	tipX    float32
	flipped bool
}

type sliderBubbleState struct {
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
	paintDisabled bool

	measureValid bool
	measureKey   bubbleMeasureKey
	measureW     float32

	pathValid bool
	pathKey   bubblePathKey
	path      ui.Path
}

func (bs *sliderBubbleState) reset() {
	bs.hasPos = false
	bs.velX = 0
	bs.lastPressed = false
	bs.lastThumbIdx = 0
	bs.lastLabel = ""
	bs.hasAnchor = false
	bs.keyStepUntil = time.Time{}
}

func (bs *sliderBubbleState) armKeyStep(now time.Time) {
	bs.keyStepUntil = now.Add(sliderBubbleKeyStepHold)
}

func (bs *sliderBubbleState) keyStepActive(c *ui.Context, now time.Time, eligible bool) bool {
	if !eligible || bs.keyStepUntil.IsZero() {
		bs.keyStepUntil = time.Time{}
		return false
	}
	if !now.Before(bs.keyStepUntil) {
		bs.keyStepUntil = time.Time{}
		return false
	}
	c.After(bs.keyStepUntil.Sub(now))
	return true
}

type bubbleFrameState struct {
	still        bool
	hardCut      bool
	bubbleActive bool
}

// resolveFrame centralizes keyboard-step dwell consumption, reduced-motion
// settlement, and bubble activation across single and range sliders.
func (bs *sliderBubbleState) resolveFrame(
	c *ui.Context,
	o Options,
	disabled, visible, rotated bool,
	pressed, focusVisible, hasFocus bool,
	keyStepFired bool,
	keyStepAt time.Time,
) bubbleFrameState {
	if rotated || disabled {
		bs.reset()
	}
	windowActive := c.WindowActive()
	if keyStepFired && !disabled && !o.HideBubble && visible && windowActive {
		at := keyStepAt
		if at.IsZero() {
			at = c.Now()
		}
		bs.armKeyStep(at)
	}
	still := motion.Reduced(c, o.ReduceMotion) || c.Instant() || disabled || !visible || !windowActive
	hardCut := rotated || disabled || !visible || !windowActive || o.HideBubble
	keyActive := bs.keyStepActive(c, c.Now(), hasFocus && !pressed && !disabled && !o.HideBubble && visible && windowActive)
	bubbleActive := !o.HideBubble && !disabled && visible && windowActive && (pressed || focusVisible || keyActive)
	return bubbleFrameState{
		still:        still,
		hardCut:      hardCut,
		bubbleActive: bubbleActive,
	}
}

func (bs *sliderBubbleState) measureWidth(c *ui.Context, label string, fontSize float32) float32 {
	key := bubbleMeasureKey{
		text:      label,
		font:      theme.TokensOf(c).Typography.UIFont,
		size:      fontSize,
		textScale: c.Preferences().TextScale,
	}
	if bs.measureValid && bs.measureKey == key {
		return bs.measureW
	}
	textW, _ := c.MeasureText(0, ui.Span{
		Text:     label,
		Size:     fontSize,
		Weight:   600,
		Features: "tnum",
	})
	bs.measureValid = true
	bs.measureKey = key
	bs.measureW = textW
	return textW
}

func (bs *sliderBubbleState) outlinePath(ox, oy, w, tipX float32, flipped bool) *ui.Path {
	key := bubblePathKey{ox: ox, oy: oy, w: w, tipX: tipX, flipped: flipped}
	if !bs.pathValid || bs.pathKey != key {
		writeBubbleOutlinePath(&bs.path, ox, oy, w, bubbleCapsuleHeight, bubbleCapsuleRadius, tipX, bubbleTipWidth, bubbleTipHeight, flipped)
		bs.pathKey = key
		bs.pathValid = true
	}
	return &bs.path
}

func (bs *sliderBubbleState) sampleTiltTarget(c *ui.Context, now time.Time, dragging, still bool, thumbIdx int, anchorX float32) float32 {
	if !dragging || still {
		bs.velX = 0
		bs.hasPos = false
		bs.lastPressed = false
		return 0
	}
	if !bs.hasPos || !bs.lastPressed || bs.lastThumbIdx != thumbIdx {
		bs.hasPos = true
		bs.lastPressed = true
		bs.lastThumbIdx = thumbIdx
		bs.lastThumbX = anchorX
		bs.lastMoveTime = now
		bs.lastFrameTime = now
		bs.velX = 0
		return 0
	}
	dtFrame := now.Sub(bs.lastFrameTime).Seconds()
	dx := float64(anchorX - bs.lastThumbX)
	if math.Abs(dx) > 0.01 {
		dtMove := now.Sub(bs.lastMoveTime).Seconds()
		switch {
		case dtMove > 0 && dtMove <= bubbleMaxGapSec:
			instV := dx / max(dtMove, bubbleMinDtSec)
			alpha := 1 - math.Exp(-dtMove/bubbleVelEMAConst)
			if instV*bs.velX < 0 {
				alpha = max(alpha, 0.75)
			}
			bs.velX += (instV - bs.velX) * alpha
		case dtMove == 0:
			instV := dx / 0.016
			bs.velX += (instV - bs.velX) * 0.5
		default:
			bs.velX = 0
		}
		bs.lastThumbX = anchorX
		bs.lastMoveTime = now
	} else if bs.velX != 0 {
		idle := now.Sub(bs.lastMoveTime).Seconds()
		if idle > bubbleVelHoldSec {
			if dtFrame > 0 {
				bs.velX *= math.Exp(-dtFrame / bubbleVelDecaySec)
			}
			if math.Abs(bs.velX) < bubbleVelSnapEps {
				bs.velX = 0
			} else {
				motion.RequestContextFrame(c)
			}
		} else {
			c.After(sliderBubbleIdlePollInterval)
		}
	}
	bs.lastFrameTime = now

	absV := math.Abs(bs.velX)
	if absV <= bubbleVelDeadzone {
		return 0
	}
	mag := bubbleMaxTiltDeg * math.Tanh((absV-bubbleVelDeadzone)/bubbleVelScale)
	return float32(-math.Copysign(mag, bs.velX))
}

type bubbleRenderParams struct {
	value    float64
	minVal   float64
	maxVal   float64
	step     float64
	thumbIdx int
	localX   float32
	cy       float32
	active   bool
	dragging bool
	still    bool
	hardCut  bool
	palette  precisionPalette
	format   func(float64) string
}

func renderSliderBubble(c *ui.Context, scope, control ui.Element, bs *sliderBubbleState, p bubbleRenderParams) {
	now := c.Now()
	layout := control.LayoutBounds()
	hasGeometry := layout.W > 0 && layout.H > 0

	if p.active && hasGeometry {
		anchorX, anchorTop := control.LocalToWindow(p.localX, p.cy-precisionThumbActiveR)
		_, anchorBot := control.LocalToWindow(p.localX, p.cy+precisionThumbActiveR)
		if uimath.IsFinite(anchorX) && uimath.IsFinite(anchorTop) && uimath.IsFinite(anchorBot) {
			bs.lastAnchorX = anchorX
			bs.lastAnchorTop = anchorTop
			bs.lastAnchorBot = anchorBot
			bs.hasAnchor = true
		}
		bs.lastLabel = formatBubbleValue(p.value, p.minVal, p.maxVal, p.step, p.format)
	}

	targetOpen := float32(0)
	if p.active && bs.hasAnchor && !p.hardCut {
		targetOpen = 1
	}

	targetTilt := bs.sampleTiltTarget(c, now, p.dragging && targetOpen > 0.5, p.still || p.hardCut, p.thumbIdx, bs.lastAnchorX)
	if p.active && hasGeometry {
		bs.lastThumbIdx = p.thumbIdx
	}

	var open, tilt float32
	if p.still || p.hardCut {
		open = scope.Jump("slider-bubble-open", targetOpen)
		tilt = scope.Jump("slider-bubble-tilt", 0)
	} else {
		openAnim := bubbleCloseSpring
		if targetOpen > 0.5 {
			openAnim = bubbleOpenSpring
		}
		open = scope.AnimateTo("slider-bubble-open", targetOpen, openAnim)
		tilt = scope.AnimateTo("slider-bubble-tilt", targetTilt, bubbleTiltSpring)
	}

	if targetOpen == 0 && open <= 0.005 {
		if open != 0 {
			scope.Jump("slider-bubble-open", 0)
		}
		if tilt != 0 {
			scope.Jump("slider-bubble-tilt", 0)
		}
		return
	}
	if !bs.hasAnchor || bs.lastLabel == "" {
		return
	}

	captionSize := theme.TokensOf(c).Typography.Caption
	winW, winH := c.Size()
	textW := bs.measureWidth(c, bs.lastLabel, captionSize)
	bubbleW := max(bubbleMinWidth, float32(math.Ceil(float64(textW)))+2*bubblePadX)
	if winW > 2*bubbleEdgeMargin {
		bubbleW = min(bubbleW, max(bubbleMinWidth, winW-2*bubbleEdgeMargin))
	}
	totalH := bubbleCapsuleHeight + bubbleTipHeight

	anchorRect := ui.Rect{
		X: bs.lastAnchorX - precisionThumbActiveR,
		Y: bs.lastAnchorTop,
		W: 2 * precisionThumbActiveR,
		H: max(0, bs.lastAnchorBot-bs.lastAnchorTop),
	}
	above, below := overlay.VerticalRoom(winH, anchorRect, bubbleEdgeMargin, bubbleThumbGap)
	flipped := above < totalH && below > above

	left := bs.lastAnchorX - bubbleW/2
	if winW > 0 {
		maxLeft := max(bubbleEdgeMargin, winW-bubbleEdgeMargin-bubbleW)
		left = max(bubbleEdgeMargin, min(maxLeft, left))
	}

	var top float32
	lift := (1 - open) * bubbleLiftDistance
	if flipped {
		top = bs.lastAnchorBot + bubbleThumbGap - lift
	} else {
		top = bs.lastAnchorTop - bubbleThumbGap - totalH + lift
	}

	minTipX := min(bubbleW/2, bubbleCapsuleRadius+bubbleTipWidth/2+1)
	tipX := max(minTipX, min(bubbleW-minTipX, bs.lastAnchorX-left))
	pivotX := tipX / bubbleW
	pivotY := float32(1)
	// Clamp rendered angle so underdamped spring reversals stay within the cap.
	maxTilt := float32(bubbleMaxTiltDeg)
	drawTilt := max(-maxTilt, min(maxTilt, tilt))
	if flipped {
		pivotY = 0
		drawTilt = -drawTilt
	}

	scale := bubbleMinScale + (1-bubbleMinScale)*open
	if scale < 0.05 {
		scale = 0.05
	}
	opacity := max(0, min(1, open))

	label := bs.lastLabel
	bg := p.palette.bubbleBg
	fg := p.palette.bubbleFg

	layer := overlay.Owner(c, "slider-bubble-"+strconv.FormatUint(scope.ID(), 10)).AccessHidden(true)
	layer.Children(func() {
		bubble := ui.Box(c.Key("bubble")).
			Absolute().
			Left(left).
			Top(top).
			Size(bubbleW, totalH).
			TransformOrigin(pivotX, pivotY).
			Scale(scale, scale).
			Rotate(drawTilt).
			Opacity(opacity).
			PassThrough().
			AccessHidden(true)
		bubble.Draw(func(painter *ui.Painter, r ui.Rect) {
			painter.FillPath(bs.outlinePath(r.X, r.Y, r.W, tipX, flipped), bg)
		})
		bubble.Children(func() {
			textBox := ui.Box(c).FillWidth().Height(bubbleCapsuleHeight).Center().PassThrough().AccessHidden(true)
			if flipped {
				textBox.Margin(bubbleTipHeight, 0, 0, 0)
			}
			textBox.Children(func() {
				ui.Text(c, label).
					FontSize(captionSize).
					FontWeight(600).
					FontFeatures("tnum").
					TextColor(fg).
					SingleLine().
					AccessHidden(true)
			})
		})
	})
}

// writeBubbleOutlinePath populates path with a single closed outline for the
// rounded capsule joined seamlessly to its centered or clamped pointer tip.
func writeBubbleOutlinePath(path *ui.Path, ox, oy, w, ch, r, tipX, tipW, tipH float32, flipped bool) {
	path.Reset()
	if r > ch/2 {
		r = ch / 2
	}
	if r > w/2 {
		r = w / 2
	}
	const kappa = 0.55228475
	k := r * kappa
	halfTip := tipW / 2
	shoulder := float32(1.5)
	apex := float32(1.2)
	tipLeftOuter := max(r, tipX-halfTip-shoulder)
	tipRightOuter := min(w-r, tipX+halfTip+shoulder)
	tipLeftCtrl := max(r, tipX-halfTip*0.72)
	tipRightCtrl := min(w-r, tipX+halfTip*0.72)

	if !flipped {
		// Capsule spans [oy, oy+ch]; pointer tip extends downward to oy+ch+tipH.
		path.MoveTo(ox+r, oy)
		path.LineTo(ox+w-r, oy)
		path.CubeTo(ox+w-r+k, oy, ox+w, oy+r-k, ox+w, oy+r)
		path.LineTo(ox+w, oy+ch-r)
		path.CubeTo(ox+w, oy+ch-r+k, ox+w-r+k, oy+ch, ox+w-r, oy+ch)
		path.LineTo(ox+tipRightOuter, oy+ch)
		path.QuadTo(ox+tipRightCtrl, oy+ch, ox+tipX+apex, oy+ch+tipH-apex*0.7)
		path.QuadTo(ox+tipX, oy+ch+tipH+0.3, ox+tipX-apex, oy+ch+tipH-apex*0.7)
		path.QuadTo(ox+tipLeftCtrl, oy+ch, ox+tipLeftOuter, oy+ch)
		path.LineTo(ox+r, oy+ch)
		path.CubeTo(ox+r-k, oy+ch, ox, oy+ch-r+k, ox, oy+ch-r)
		path.LineTo(ox, oy+r)
		path.CubeTo(ox, oy+r-k, ox+r-k, oy, ox+r, oy)
		path.Close()
		return
	}

	// Flipped: pointer tip points upward to oy; capsule spans [oy+tipH, oy+tipH+ch].
	top := oy + tipH
	bot := top + ch
	path.MoveTo(ox+r, top)
	path.LineTo(ox+tipLeftOuter, top)
	path.QuadTo(ox+tipLeftCtrl, top, ox+tipX-apex, oy+apex*0.7)
	path.QuadTo(ox+tipX, oy-0.3, ox+tipX+apex, oy+apex*0.7)
	path.QuadTo(ox+tipRightCtrl, top, ox+tipRightOuter, top)
	path.LineTo(ox+w-r, top)
	path.CubeTo(ox+w-r+k, top, ox+w, top+r-k, ox+w, top+r)
	path.LineTo(ox+w, bot-r)
	path.CubeTo(ox+w, bot-r+k, ox+w-r+k, bot, ox+w-r, bot)
	path.LineTo(ox+r, bot)
	path.CubeTo(ox+r-k, bot, ox, bot-r+k, ox, bot-r)
	path.LineTo(ox, top+r)
	path.CubeTo(ox, top+r-k, ox+r-k, top, ox+r, top)
	path.Close()
}

func formatBubbleValue(v, minVal, maxVal, step float64, custom func(float64) string) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		if custom != nil {
			return custom(v)
		}
		return strconv.FormatFloat(v, 'g', 4, 64)
	}
	if v == 0 {
		v = 0 // normalize -0.0
	}
	if custom != nil {
		return custom(v)
	}

	var (
		decimals int
		res      float64
		useSci   bool
	)
	if step > 0 {
		res = step
		decimals = max(floatDecimals(step), floatDecimals(minVal))
		if decimals > 6 || (math.Abs(v) >= 1e9 && step >= 1e6) || math.Abs(v) >= 1e12 {
			useSci = true
		}
	} else {
		span := maxVal - minVal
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
	if res > 0 && !math.IsNaN(res) && !math.IsInf(res, 0) {
		expV := int(math.Floor(math.Log10(math.Abs(v))))
		expR := int(math.Floor(math.Log10(res)))
		mant := floatSignificantDigits(res)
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

func floatSignificantDigits(v float64) int {
	if v == 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 1
	}
	s := strconv.FormatFloat(math.Abs(v), 'e', -1, 64)
	mant, _, _ := strings.Cut(s, "e")
	if _, frac, ok := strings.Cut(mant, "."); ok {
		return 1 + len(frac)
	}
	return 1
}

func floatDecimals(v float64) int {
	if v == 0 || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	s := strconv.FormatFloat(math.Abs(v), 'e', -1, 64)
	mant, expStr, _ := strings.Cut(s, "e")
	exp, _ := strconv.Atoi(expStr)
	digits := 0
	if _, frac, ok := strings.Cut(mant, "."); ok {
		digits = len(frac)
	}
	return max(digits-exp, 0)
}

func isFormattedZero(s string) bool {
	for i := range len(s) {
		if s[i] != '0' && s[i] != '.' {
			return false
		}
	}
	return true
}
