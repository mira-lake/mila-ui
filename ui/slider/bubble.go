package slider

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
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

type sliderBubbleOverlayKey overlay.AnchorKey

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

// sliderBubbleController mounts one floating value bubble inside a window
// overlay and drives open/close/position/tilt strictly at paint time via
// LivePose and LiveOpacity so dragging and spring settling perform zero layout
// rebuilds (Made == 0, Measured == 0).
type sliderBubbleController struct {
	c          *ui.Context
	control    ui.Element
	bounds     ui.Reader[ui.Rect]
	baseTokens ui.Reader[*theme.Tokens]
	core       slidercore.BubbleTracker

	openAnim *ui.Animated
	tiltAnim *ui.Animated

	shownSig   *ui.Signal[bool]
	labelSig   *ui.Signal[string]
	boxWSig    *ui.Signal[float32]
	boxHSig    *ui.Signal[float32]
	flippedSig *ui.Signal[bool]
	poseRevSig *ui.Signal[uint64]
	styleSig   *ui.Signal[*bubbleVisualStyle]

	keyStepTickSig *ui.Signal[uint64]
	cancelKeyStep  func()
	cancelIdlePoll func()
	velLoop        *ui.FrameLoop
	alive          bool

	// Plain cached placement inputs read inside LivePose / Draw.
	lastTextW     float32
	lastAnchorX   float32
	lastAnchorTop float32
	lastAnchorBot float32
	lastViewportW float32
	lastViewportH float32

	lastTargetOpen float32
	lastDragging   bool
	lastStill      bool
	lastThumbIdx   int

	bubbleBox    ui.Element
	measureValid bool
	measureKey   bubbleMeasureKey
	measureW     float32

	pathValid bool
	pathKey   bubblePathKey
	path      ui.Path
}

type bubbleVisualStyle struct {
	bg          s.Color
	fg          s.Color
	captionSize float32
}

func newSliderBubbleController(c *ui.Context, control ui.Element, baseTokens ui.Reader[*theme.Tokens]) *sliderBubbleController {
	if baseTokens == nil {
		baseTokens = theme.TokensOf()
	}
	bc := &sliderBubbleController{
		c:              c,
		control:        control,
		bounds:         overlay.WatchAnchorLayout(control).Bounds(),
		baseTokens:     baseTokens,
		openAnim:       ui.NewAnimated(0, bubbleOpenSpring),
		tiltAnim:       ui.NewAnimated(0, bubbleTiltSpring),
		shownSig:       ui.NewSignal(false).OwnedWrite(),
		labelSig:       ui.NewSignal("").OwnedWrite(),
		boxWSig:        ui.NewSignal(slidercore.BubbleMinWidth).OwnedWrite(),
		boxHSig:        ui.NewSignal(slidercore.BubbleCapsuleHeight + slidercore.BubbleTipHeight).OwnedWrite(),
		flippedSig:     ui.NewSignal(false).OwnedWrite(),
		poseRevSig:     ui.NewSignal(uint64(0)).OwnedWrite(),
		styleSig:       ui.NewSignal(&bubbleVisualStyle{captionSize: baseTokens.Peek().Typography.Caption}).OwnedWrite(),
		keyStepTickSig: ui.NewSignal(uint64(0)).OwnedWrite(),
		alive:          true,
	}

	// Close the overlay branch once the exit spring settles. Never call
	// Settled() inside Draw; observe it strictly from Watch.
	ui.Watch(func() bool {
		return bc.openAnim.Settled()
	}, func(settled, _ bool) {
		if !bc.alive || !settled {
			return
		}
		if bc.lastTargetOpen == 0 && bc.openAnim.Peek() <= 0.005 {
			if bc.openAnim.Peek() != 0 {
				bc.openAnim.Jump(0)
			}
			if bc.tiltAnim.Peek() != 0 {
				bc.tiltAnim.Jump(0)
			}
			bc.shownSig.Set(false)
		}
	})

	ui.OnCleanup(func() {
		bc.alive = false
		bc.cancelTimers()
	})

	overlayKey := sliderBubbleOverlayKey(control.ID())
	overlay.Owner(overlayKey, func(layer ui.Element) {
		layer.AccessHidden(true).IgnoreInput(true)
		ui.Show(bc.shownSig.Get, func() {
			box := ui.Box().
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				Style(
					s.Position(s.Absolute),
					s.Left(0),
					s.Top(0),
					s.Width(bc.boxWSig.Get),
					s.Height(bc.boxHSig.Get),
					ui.LivePose(func() s.Transform {
						_ = bc.poseRevSig.Get()
						o := bc.openAnim.Get()
						t := bc.tiltAnim.Get()
						pl := bc.computePlacement(o, t)
						return s.Transform{
							X:       pl.Left,
							Y:       pl.Top,
							Scale:   pl.Scale,
							Rotate:  pl.DrawTilt,
							OriginX: s.Frac(pl.PivotX),
							OriginY: s.Frac(pl.PivotY),
						}
					}),
					ui.LiveOpacity(func() float32 {
						o := bc.openAnim.Get()
						if o < 0 {
							return 0
						}
						if o > 1 {
							return 1
						}
						return o
					}),
				)
			bc.bubbleBox = box
			box.Draw(func(painter *ui.Painter, r ui.Rect) {
				if r.W <= 0 || r.H <= 0 {
					return
				}
				vis := bc.styleSig.Peek()
				var bg s.Color
				if vis != nil {
					bg = paintutil.Color(painter.Theme(), vis.bg)
				}
				if bg.A == 0 && baseTokens != nil {
					tok := paintutil.PaintTokens(baseTokens.Peek(), painter.Theme())
					bg = paintutil.Color(painter.Theme(), tok.Text.Primary)
				}
				pl := bc.computePlacement(bc.openAnim.Peek(), bc.tiltAnim.Peek())
				painter.FillPath(bc.outlinePath(r.X, r.Y, r.W, pl.TipX, pl.Flipped), bg)
			})
			box.Children(func() {
				textBox := ui.Box().
					PassThrough(true).
					IgnoreInput(true).
					AccessHidden(true).
					Style(
						s.Width(s.Fill),
						s.Height(slidercore.BubbleCapsuleHeight),
						s.Justify(s.Center),
						s.Align(s.Center),
						s.MarginTop(func() float32 {
							if bc.flippedSig.Get() {
								return slidercore.BubbleTipHeight
							}
							return 0
						}),
					)
				textBox.Children(func() {
					ui.Text(bc.labelSig).
						AccessHidden(true).
						Style(
							s.FontWeight(s.Semibold),
							s.FontFeatures("tnum"),
							s.SingleLine(true),
							s.FontSize(func() float32 {
								if vis := bc.styleSig.Get(); vis != nil && vis.captionSize > 0 {
									return vis.captionSize
								}
								return bc.baseTokens.Get().Typography.Caption
							}),
							s.TextColor(func() s.Color {
								if vis := bc.styleSig.Get(); vis != nil {
									return vis.fg
								}
								return s.Color{}
							}),
						)
				})
			})
		})
	})

	bc.velLoop = ui.OnFrame(func(f ui.Frame) bool {
		if !bc.alive {
			return false
		}
		return bc.stepVelocity(f.Now)
	})
	bc.velLoop.Stop()

	return bc
}

func (bc *sliderBubbleController) cancelKeyStepTimer() {
	if bc.cancelKeyStep != nil {
		bc.cancelKeyStep()
		bc.cancelKeyStep = nil
	}
}

func (bc *sliderBubbleController) cancelIdlePollTimer() {
	if bc.cancelIdlePoll != nil {
		bc.cancelIdlePoll()
		bc.cancelIdlePoll = nil
	}
}

func (bc *sliderBubbleController) startVelLoop() {
	if !bc.alive || bc.velLoop == nil {
		return
	}
	bc.velLoop.Start()
}

func (bc *sliderBubbleController) stopVelLoop() {
	if bc.velLoop != nil {
		bc.velLoop.Stop()
	}
}

func (bc *sliderBubbleController) cancelTimers() {
	bc.cancelKeyStepTimer()
	bc.cancelIdlePollTimer()
	bc.stopVelLoop()
}

func (bc *sliderBubbleController) scheduleKeyStep(d time.Duration) {
	bc.cancelKeyStepTimer()
	if !bc.alive || d <= 0 {
		return
	}
	bc.cancelKeyStep = bc.c.After(d, func() {
		bc.cancelKeyStep = nil
		if !bc.alive {
			return
		}
		bc.keyStepTickSig.Set(bc.keyStepTickSig.Peek() + 1)
	})
}

func (bc *sliderBubbleController) scheduleIdlePoll() {
	bc.cancelIdlePollTimer()
	if !bc.alive {
		return
	}
	bc.cancelIdlePoll = bc.c.After(sliderBubbleIdlePollInterval, func() {
		bc.cancelIdlePoll = nil
		if !bc.alive {
			return
		}
		bc.stepVelocity(bc.c.Now())
	})
}

func (bc *sliderBubbleController) stepVelocity(now time.Time) bool {
	if !bc.lastDragging || bc.lastStill || bc.lastTargetOpen <= 0.5 {
		bc.cancelIdlePollTimer()
		bc.stopVelLoop()
		return false
	}
	anchorX, _, _ := bc.core.Anchor()
	targetTilt, sched := bc.core.SampleTiltTarget(now, true, false, bc.lastThumbIdx, anchorX)
	if bc.tiltAnim.Target() != targetTilt {
		bc.tiltAnim.Animate(targetTilt, bubbleTiltSpring)
	}
	switch sched {
	case slidercore.BubbleScheduleFrame:
		bc.cancelIdlePollTimer()
		bc.startVelLoop()
		return true
	case slidercore.BubbleScheduleIdlePoll:
		bc.stopVelLoop()
		bc.scheduleIdlePoll()
		return false
	default:
		bc.cancelIdlePollTimer()
		bc.stopVelLoop()
		return false
	}
}

func (bc *sliderBubbleController) computePlacement(open, tilt float32) slidercore.BubblePlacement {
	return slidercore.ComputeBubblePlacement(slidercore.BubblePlacementInput{
		TextWidth: bc.lastTextW,
		AnchorX:   bc.lastAnchorX,
		AnchorTop: bc.lastAnchorTop,
		AnchorBot: bc.lastAnchorBot,
		ViewportW: bc.lastViewportW,
		ViewportH: bc.lastViewportH,
		Open:      open,
		Tilt:      tilt,
	})
}

func (bc *sliderBubbleController) measureWidth(tok *theme.Tokens, label string, fontSize, textScale float32) float32 {
	font := ""
	if tok != nil {
		font = tok.Typography.UIFont
		if font == "" && tok.Native != nil {
			font = tok.Native.Font
		}
	}
	key := bubbleMeasureKey{
		text:      label,
		font:      font,
		size:      fontSize,
		textScale: textScale,
	}
	if bc.measureValid && bc.measureKey == key {
		return bc.measureW
	}
	attrs := s.Of(s.FontSize(fontSize), s.FontWeight(s.Semibold), s.FontFeatures("tnum"))
	if font != "" {
		attrs = s.Of(s.Font(font), attrs)
	}
	textW := bc.c.ShapeText(label, attrs, 0).Width
	bc.measureValid = true
	bc.measureKey = key
	bc.measureW = textW
	return textW
}

func (bc *sliderBubbleController) outlinePath(ox, oy, w, tipX float32, flipped bool) *ui.Path {
	key := bubblePathKey{ox: ox, oy: oy, w: w, tipX: tipX, flipped: flipped}
	if !bc.pathValid || bc.pathKey != key {
		writeBubbleOutlinePath(
			&bc.path,
			ox, oy, w,
			slidercore.BubbleCapsuleHeight, slidercore.BubbleCapsuleRadius,
			tipX, slidercore.BubbleTipWidth, slidercore.BubbleTipHeight,
			flipped,
		)
		bc.pathKey = key
		bc.pathValid = true
	}
	return &bc.path
}

// readLabel subscribes to layout, preferences and formatter dependencies
// only while the bubble needs fresh content. Exit uses the cached label.
func (bc *sliderBubbleController) readLabel(o Options, value, minVal, maxVal float64, active, focused, keyStep bool) string {
	if o.HideBubble || !(active || focused && (keyStep || bc.cancelKeyStep != nil)) {
		return ""
	}
	_ = bc.bounds.Get()
	_ = bc.c.Preferences().TextScale
	return slidercore.FormatBubbleValue(value, minVal, maxVal, o.Step, o.FormatBubble)
}

type bubbleUpdateInput struct {
	now          time.Time
	hideBubble   bool
	reduced      bool
	disabled     bool
	visible      bool
	windowActive bool
	pressed      bool
	focusVisible bool
	hasFocus     bool
	keyStepFired bool
	keyStepAt    time.Time

	value    float64
	minVal   float64
	maxVal   float64
	step     float64
	thumbIdx int
	localX   float32
	cy       float32

	label string // pre-formatted reactively when caller passes FormatBubble
	tok   *theme.Tokens
}

func (bc *sliderBubbleController) update(in bubbleUpdateInput) slidercore.BubbleFrameDecision {
	if in.tok == nil {
		in.tok = theme.TokensPtrFor(nil)
	}
	decision := bc.core.ResolveFrame(slidercore.BubbleFrameInput{
		Now:          in.now,
		KeyStepHold:  sliderBubbleKeyStepHold,
		HideBubble:   in.hideBubble,
		Reduced:      in.reduced,
		Instant:      false,
		Disabled:     in.disabled,
		Visible:      in.visible,
		WindowActive: in.windowActive,
		Pressed:      in.pressed,
		FocusVisible: in.focusVisible,
		HasFocus:     in.hasFocus,
		KeyStepFired: in.keyStepFired,
		KeyStepAt:    in.keyStepAt,
	})
	if decision.KeyStepRemaining > 0 {
		bc.scheduleKeyStep(decision.KeyStepRemaining)
	} else {
		bc.cancelKeyStepTimer()
	}

	layout := bc.control.LayoutBounds()
	hasGeometry := layout.W > 0 && layout.H > 0

	if decision.BubbleActive && !decision.HardCut && hasGeometry {
		anchorX, anchorTop := bc.control.LocalToWindow(in.localX, in.cy-slidercore.PrecisionThumbActiveR)
		_, anchorBot := bc.control.LocalToWindow(in.localX, in.cy+slidercore.PrecisionThumbActiveR)
		label := in.label
		if label == "" {
			label = slidercore.FormatBubbleValue(in.value, in.minVal, in.maxVal, in.step, nil)
		}
		bc.core.SetAnchor(anchorX, anchorTop, anchorBot, label)
	}

	targetOpen := float32(0)
	if decision.BubbleActive && hasGeometry && bc.core.HasAnchor() && !decision.HardCut {
		targetOpen = 1
	}

	anchorX, anchorTop, anchorBot := bc.core.Anchor()
	dragging := in.pressed && targetOpen > 0.5
	stillOrCut := decision.Still || decision.HardCut
	targetTilt, sched := bc.core.SampleTiltTarget(in.now, dragging, stillOrCut, in.thumbIdx, anchorX)
	if decision.BubbleActive && hasGeometry {
		bc.core.SetLastThumbIdx(in.thumbIdx)
	}

	bc.lastTargetOpen = targetOpen
	bc.lastDragging = dragging
	bc.lastStill = stillOrCut
	bc.lastThumbIdx = in.thumbIdx

	if !dragging || stillOrCut {
		bc.cancelIdlePollTimer()
		bc.stopVelLoop()
	} else {
		switch sched {
		case slidercore.BubbleScheduleFrame:
			bc.cancelIdlePollTimer()
			bc.startVelLoop()
		case slidercore.BubbleScheduleIdlePoll:
			bc.stopVelLoop()
			bc.scheduleIdlePoll()
		default:
			// When a pointer move produced non-zero velocity (dx > 0.01),
			// arm an idle poll so holding still afterwards decays velocity
			// smoothly back to upright without relying on view rebuilds.
			if math.Abs(float64(targetTilt)) > 0.01 {
				bc.stopVelLoop()
				bc.scheduleIdlePoll()
			} else {
				bc.cancelIdlePollTimer()
				bc.stopVelLoop()
			}
		}
	}

	if stillOrCut {
		if bc.openAnim.Peek() != targetOpen || !ui.Untrack(bc.openAnim.Settled) {
			bc.openAnim.Jump(targetOpen)
		}
		if bc.tiltAnim.Peek() != 0 || !ui.Untrack(bc.tiltAnim.Settled) {
			bc.tiltAnim.Jump(0)
		}
	} else {
		if bc.openAnim.Target() != targetOpen {
			openAnim := bubbleCloseSpring
			if targetOpen > 0.5 {
				openAnim = bubbleOpenSpring
			}
			bc.openAnim.Animate(targetOpen, openAnim)
		}
		if bc.tiltAnim.Target() != targetTilt {
			bc.tiltAnim.Animate(targetTilt, bubbleTiltSpring)
		}
	}

	curOpen := bc.openAnim.Peek()
	label := bc.core.Label()
	if (targetOpen == 0 && curOpen <= 0.005) || !bc.core.HasAnchor() || label == "" {
		if targetOpen == 0 {
			if curOpen != 0 {
				bc.openAnim.Jump(0)
			}
			if bc.tiltAnim.Peek() != 0 {
				bc.tiltAnim.Jump(0)
			}
		}
		bc.shownSig.Set(false)
		return decision
	}

	captionSize := in.tok.Typography.Caption
	winSz := bc.c.Size().Peek()
	textScale := ui.Untrack(func() float32 { return bc.c.Preferences().TextScale })
	textW := bc.measureWidth(in.tok, label, captionSize, textScale)

	bc.lastTextW = textW
	bc.lastAnchorX = anchorX
	bc.lastAnchorTop = anchorTop
	bc.lastAnchorBot = anchorBot
	bc.lastViewportW = winSz.Width
	bc.lastViewportH = winSz.Height

	pl := bc.computePlacement(curOpen, bc.tiltAnim.Peek())

	pal := themerecipe.PrecisionTrack(in.tok, in.tok.Native, in.disabled)
	nextStyle := bubbleVisualStyle{
		bg:          pal.BubbleBg,
		fg:          pal.BubbleFg,
		captionSize: captionSize,
	}
	if prev := bc.styleSig.Peek(); prev == nil || *prev != nextStyle {
		changed := nextStyle
		bc.styleSig.Set(&changed)
	}
	bc.labelSig.Set(label)
	bc.boxWSig.Set(pl.Width)
	bc.boxHSig.Set(pl.Height)
	bc.flippedSig.Set(pl.Flipped)
	bc.shownSig.Set(true)
	bc.poseRevSig.Set(bc.poseRevSig.Peek() + 1)
	if bc.bubbleBox.Valid() {
		bc.bubbleBox.Repaint()
	}
	return decision
}

func writeBubbleOutlinePath(path *ui.Path, ox, oy, w, ch, r, tipX, tipW, tipH float32, flipped bool) {
	path.Reset()
	var opsBuf [16]slidercore.PathOp
	for _, op := range slidercore.AppendBubbleOutline(opsBuf[:0], ox, oy, w, ch, r, tipX, tipW, tipH, flipped) {
		switch op.Kind {
		case slidercore.PathMoveTo:
			path.MoveTo(op.X, op.Y)
		case slidercore.PathLineTo:
			path.LineTo(op.X, op.Y)
		case slidercore.PathQuadTo:
			path.QuadTo(op.X1, op.Y1, op.X, op.Y)
		case slidercore.PathCubeTo:
			path.CubeTo(op.X1, op.Y1, op.X2, op.Y2, op.X, op.Y)
		case slidercore.PathClose:
			path.Close()
		}
	}
}
