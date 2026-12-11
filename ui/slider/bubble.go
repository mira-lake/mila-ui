package slider

import (
	"strconv"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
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
	core          slidercore.BubbleTracker
	paintDisabled bool

	measureValid bool
	measureKey   bubbleMeasureKey
	measureW     float32

	pathValid bool
	pathKey   bubblePathKey
	path      ui.Path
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
) slidercore.BubbleFrameDecision {
	decision := bs.core.ResolveFrame(slidercore.BubbleFrameInput{
		Now:          c.Now(),
		KeyStepHold:  sliderBubbleKeyStepHold,
		HideBubble:   o.HideBubble,
		Reduced:      motion.Reduced(c, o.ReduceMotion),
		Instant:      c.Instant(),
		Disabled:     disabled,
		Visible:      visible,
		WindowActive: c.WindowActive(),
		Rotated:      rotated,
		Pressed:      pressed,
		FocusVisible: focusVisible,
		HasFocus:     hasFocus,
		KeyStepFired: keyStepFired,
		KeyStepAt:    keyStepAt,
	})
	if decision.KeyStepRemaining > 0 {
		c.After(decision.KeyStepRemaining)
	}
	return decision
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
		writeBubbleOutlinePath(
			&bs.path,
			ox, oy, w,
			slidercore.BubbleCapsuleHeight, slidercore.BubbleCapsuleRadius,
			tipX, slidercore.BubbleTipWidth, slidercore.BubbleTipHeight,
			flipped,
		)
		bs.pathKey = key
		bs.pathValid = true
	}
	return &bs.path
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
		anchorX, anchorTop := control.LocalToWindow(p.localX, p.cy-slidercore.PrecisionThumbActiveR)
		_, anchorBot := control.LocalToWindow(p.localX, p.cy+slidercore.PrecisionThumbActiveR)
		label := slidercore.FormatBubbleValue(p.value, p.minVal, p.maxVal, p.step, p.format)
		bs.core.SetAnchor(anchorX, anchorTop, anchorBot, label)
	}

	targetOpen := float32(0)
	if p.active && bs.core.HasAnchor() && !p.hardCut {
		targetOpen = 1
	}

	anchorX, anchorTop, anchorBot := bs.core.Anchor()
	targetTilt, schedule := bs.core.SampleTiltTarget(now, p.dragging && targetOpen > 0.5, p.still || p.hardCut, p.thumbIdx, anchorX)
	switch schedule {
	case slidercore.BubbleScheduleFrame:
		motion.RequestContextFrame(c)
	case slidercore.BubbleScheduleIdlePoll:
		c.After(sliderBubbleIdlePollInterval)
	}
	if p.active && hasGeometry {
		bs.core.SetLastThumbIdx(p.thumbIdx)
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
	label := bs.core.Label()
	if !bs.core.HasAnchor() || label == "" {
		return
	}

	captionSize := theme.TokensOf(c).Typography.Caption
	winW, winH := c.Size()
	textW := bs.measureWidth(c, label, captionSize)
	place := slidercore.ComputeBubblePlacement(slidercore.BubblePlacementInput{
		TextWidth: textW,
		AnchorX:   anchorX,
		AnchorTop: anchorTop,
		AnchorBot: anchorBot,
		ViewportW: winW,
		ViewportH: winH,
		Open:      open,
		Tilt:      tilt,
	})

	bg := p.palette.bubbleBg
	fg := p.palette.bubbleFg

	layer := overlay.Owner(c, "slider-bubble-"+strconv.FormatUint(scope.ID(), 10)).AccessHidden(true)
	layer.Children(func() {
		bubble := ui.Box(c.Key("bubble")).
			Absolute().
			Left(place.Left).
			Top(place.Top).
			Size(place.Width, place.Height).
			TransformOrigin(place.PivotX, place.PivotY).
			Scale(place.Scale, place.Scale).
			Rotate(place.DrawTilt).
			Opacity(place.Opacity).
			PassThrough().
			AccessHidden(true)
		bubble.Draw(func(painter *ui.Painter, r ui.Rect) {
			painter.FillPath(bs.outlinePath(r.X, r.Y, r.W, place.TipX, place.Flipped), bg)
		})
		bubble.Children(func() {
			textBox := ui.Box(c).FillWidth().Height(slidercore.BubbleCapsuleHeight).Center().PassThrough().AccessHidden(true)
			if place.Flipped {
				textBox.Margin(slidercore.BubbleTipHeight, 0, 0, 0)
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

func writeBubbleOutlinePath(path *ui.Path, ox, oy, w, ch, r, tipX, tipW, tipH float32, flipped bool) {
	path.Reset()
	var opsBuf [16]slidercore.PathOp
	for _, op := range slidercore.AppendBubbleOutline(opsBuf[:0], ox, oy, w, ch, r, tipX, tipW, tipH, flipped) {
		switch op.Kind {
		case slidercore.PathMoveTo:
			path.MoveTo(op.X1, op.Y1)
		case slidercore.PathLineTo:
			path.LineTo(op.X1, op.Y1)
		case slidercore.PathQuadTo:
			path.QuadTo(op.X1, op.Y1, op.X2, op.Y2)
		case slidercore.PathCubeTo:
			path.CubeTo(op.X1, op.Y1, op.X2, op.Y2, op.X3, op.Y3)
		case slidercore.PathClose:
			path.Close()
		}
	}
}
