package slideconfirm

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type slideState struct {
	draggingSig, draggedSig *ui.Signal[bool]
	dragProgressSig         *ui.Signal[float32]
	dragRequiresFocus       bool
	grabStart               ui.Point
	grabProgress, grabSpan  float32
	returnProgress          *ui.Signal[float32]

	keyModeSig     *ui.Signal[bool]
	keyProgressSig *ui.Signal[float32]
	armedSig       *ui.Signal[bool]

	visualAnim *ui.Animated
	hoverAnim  *ui.Animated
	armedAnim  *ui.Animated
	nudgeAnim  *ui.Animated
}

func newSlideState(initPos float32) *slideState {
	return &slideState{
		draggingSig:     ui.NewSignal(false).OwnedWrite(),
		draggedSig:      ui.NewSignal(false).OwnedWrite(),
		dragProgressSig: ui.NewSignal(float32(0)).OwnedWrite(),
		returnProgress:  ui.NewSignal(float32(0)).OwnedWrite(),
		keyModeSig:      ui.NewSignal(false).OwnedWrite(),
		keyProgressSig:  ui.NewSignal(float32(0)).OwnedWrite(),
		armedSig:        ui.NewSignal(false).OwnedWrite(),
		visualAnim:      ui.NewAnimated(initPos, slideSpring),
		hoverAnim:       ui.NewAnimated(0, ui.Animation{Duration: theme.DurationFast}),
		armedAnim:       ui.NewAnimated(initPos, ui.Animation{Duration: theme.DurationNormal}),
		nudgeAnim:       ui.NewAnimated(0, slideSpring),
	}
}

func (st *slideState) cancelGesture() {
	st.draggingSig.Set(false)
	st.draggedSig.Set(false)
	st.dragProgressSig.Set(0)
	st.dragRequiresFocus = false
	st.keyModeSig.Set(false)
	st.keyProgressSig.Set(0)
	st.armedSig.Set(false)
	st.returnProgress.Set(0)
}

func packSlidePoint(x, y float32) uint64 {
	return uint64(math.Float32bits(x))<<32 | uint64(math.Float32bits(y))
}

func unpackSlidePoint(bits uint64) (x, y float32) {
	return math.Float32frombits(uint32(bits >> 32)), math.Float32frombits(uint32(bits))
}

type slidePctShapeKey struct {
	pct     int
	font    string
	size    float32
	scale   float32
	rtl     bool
	hasSys  bool
	textGen uint64
}

type slideController struct {
	c               *ui.Context
	alive           bool
	confirmGen      uint64
	pendingConfirm  *ui.Signal[bool]
	inPressDown     bool
	pressLostFocus  bool
	track, thumb    ui.Element
	st              *slideState
	sched           *mount.Scheduler
	o               Options
	h               float32
	confirmed       *ui.Signal[bool]
	threshold       float32
	tokens          ui.Reader[*theme.Tokens]
	reduced         ui.Reader[bool]
	rtlReader       ui.Reader[bool]
	inView          ui.Reader[bool]
	winHidden       ui.Reader[bool]
	winActive       ui.Reader[bool]
	hoveredSig      ui.Reader[bool]
	pointerPos      *ui.Signal[uint64]
	busyPace        ui.Reader[motion.FramePace]
	cancelSpin      func()
	spinInView      ui.Reader[bool]
	palette         ui.Reader[*slidePalette]
	glyph           ui.Reader[*ui.SVG]
	pctKey          slidePctShapeKey
	pctLayout       *ui.TextLayout
	readDisabled    func() bool
	readBusy        func() bool
	readDone        func() bool
	readUnavailable func() bool
}

func (ctrl *slideController) rawProgress() float32 {
	if ctrl.readDone() || ctrl.readBusy() {
		return 1
	}
	if ctrl.st.draggingSig.Get() {
		return ctrl.st.dragProgressSig.Get()
	}
	if ctrl.st.keyModeSig.Get() {
		return ctrl.st.keyProgressSig.Get()
	}
	return 0
}

func (ctrl *slideController) cancelPendingConfirm() {
	ctrl.confirmGen++
	if ctrl.pendingConfirm != nil && ctrl.pendingConfirm.Peek() {
		ctrl.pendingConfirm.Set(false)
	}
	ctrl.sched.CancelAll()
}

func (ctrl *slideController) canConfirmGesture(requireFocus bool) bool {
	return ctrl.available() && (!requireFocus || ui.Untrack(ctrl.track.Focused))
}

func (ctrl *slideController) canConfirm() bool {
	return ctrl.canConfirmGesture(true)
}

func (ctrl *slideController) available() bool {
	return ctrl.confirmed != nil && ctrl.track.Valid() &&
		!ctrl.winHidden.Peek() && ctrl.winActive.Peek() && ctrl.inView.Peek() &&
		!ctrl.sched.Disabled()
}

func (ctrl *slideController) scheduleConfirm(progress float32, requireFocus bool) {
	st := ctrl.st
	sig := ctrl.confirmed
	if sig == nil || progress < ctrl.threshold {
		return
	}
	ctrl.confirmGen++
	gen := ctrl.confirmGen
	commit := func() {
		if ctrl.pendingConfirm != nil && ctrl.pendingConfirm.Peek() {
			ctrl.pendingConfirm.Set(false)
		}
		if !ctrl.alive || ctrl.confirmGen != gen || sig == nil || !ctrl.canConfirmGesture(requireFocus) || progress < ctrl.threshold {
			return
		}
		sig.Set(true)
		if ctrl.o.OnConfirm != nil {
			ctrl.o.OnConfirm()
		}
		// A synchronous rejection must not leave a docked grip or residual
		// motion on the next attempt.
		if ctrl.track.Valid() && !sig.Peek() && !ui.Untrack(ctrl.readBusy) {
			st.visualAnim.Jump(0)
			st.armedAnim.Jump(0)
			st.nudgeAnim.Jump(0)
			st.hoverAnim.Jump(0)
		}
	}
	if requireFocus {
		ctrl.sched.Schedule(commit)
		return
	}
	// Focusless pointer releases verify live visibility after layout publishes
	// updated InView without disturbing external keyboard focus.
	ctrl.pendingConfirm.Set(true)
	ctrl.track.Repaint()
	overlay.AfterLayout(ctrl.c, func() {
		if !ctrl.alive || ctrl.confirmGen != gen {
			return
		}
		ctrl.sched.Schedule(commit)
	})
}

func (ctrl *slideController) attachInput() {
	st := ctrl.st
	ctrl.attachGripInput()
	ctrl.track.OnFocus(func(focused bool) {
		if ctrl.inPressDown && (!focused || !ui.Untrack(ctrl.track.Focused)) {
			ctrl.pressLostFocus = true
		}
	}).OnFocusLeave(func() {
		ctrl.cancelPendingConfirm()
		st.cancelGesture()
	}).OnPressOutside(func() {
		// A second press can take capture without moving keyboard focus.
		if st.draggingSig.Peek() {
			ctrl.cancelPendingConfirm()
			st.cancelGesture()
		}
	})
	activate := func() {
		ctrl.track.Focus(ui.FocusOptions{FocusVisible: true, PreventScroll: true})
		if progress := st.keyProgressSig.Peek(); progress >= ctrl.threshold {
			st.cancelGesture()
			ctrl.scheduleConfirm(progress, true)
		} else {
			ctrl.nudge()
		}
	}
	ctrl.track.OnKey(func(ev ui.KeyEvent) bool {
		if ev.Key == ui.KeyEscape {
			ctrl.cancelPendingConfirm()
			st.cancelGesture()
			return false // Allow the host's Escape shortcut.
		}
		if ev.Mods != 0 {
			return false
		}
		if st.draggingSig.Peek() {
			return ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace
		}
		if !ctrl.canConfirm() {
			return false
		}
		forward, back := ui.KeyRight, ui.KeyLeft
		if ctrl.rtlReader.Peek() {
			forward, back = back, forward
		}
		progress := st.keyProgressSig.Peek()
		switch ev.Key {
		case forward:
			progress = min(1, progress+slideKeyboardStep)
		case back:
			progress = max(0, progress-slideKeyboardStep)
		case ui.KeyEnd:
			progress = 1
		case ui.KeyHome:
			progress = 0
		case ui.KeyEnter, ui.KeySpace:
			if !ev.Repeat {
				activate()
			}
			return true
		default:
			return false
		}
		if !ev.Repeat {
			ctrl.track.Focus(ui.FocusOptions{FocusVisible: true, PreventScroll: true})
			st.returnProgress.Set(0)
			st.keyModeSig.Set(progress > 0)
			st.keyProgressSig.Set(progress)
		}
		return true
	})
	// A border or hit slop can receive a release outside the grip layer.
	// Its synchronous native click is never an accessibility action.
	physical := false
	ctrl.track.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind == ui.PointerRelease {
			physical = true
			ctrl.c.Post(func() { physical = false })
		}
	})
	ctrl.track.OnClick(func() {
		if physical {
			physical = false
			return
		}
		if !st.draggingSig.Peek() && ctrl.available() {
			activate()
		}
	})
}

func (ctrl *slideController) pointer(ev ui.PointerEvent) {
	st := ctrl.st
	// Any button can take capture, and the next release can have a
	// different button number. Only a matching primary drag may commit.
	if ev.Kind == ui.PointerCancel || ev.Button != 0 {
		ctrl.inPressDown, ctrl.pressLostFocus = false, false
		if st.draggingSig.Peek() {
			ctrl.cancelPendingConfirm()
			st.cancelGesture()
		}
		return
	}
	if ev.Kind != ui.PointerPress && !st.draggingSig.Peek() {
		return
	}
	if ev.Kind == ui.PointerPress {
		lostFocus := ctrl.pressLostFocus
		ctrl.inPressDown, ctrl.pressLostFocus = false, false
		if lostFocus {
			ctrl.cancelPendingConfirm()
			st.cancelGesture()
			return
		}
	}
	x, y, ok := ctrl.track.WindowToLocal(ev.Window.X, ev.Window.Y)
	r := ctrl.track.LayoutBounds()
	_, _, span := slideThumbMetrics(r.W, r.H)
	if !ok || span <= 0 || !ctrl.canConfirmGesture(ev.Kind != ui.PointerPress && st.dragRequiresFocus) {
		ctrl.cancelPendingConfirm()
		st.cancelGesture()
		return
	}
	if ev.Kind == ui.PointerRelease {
		if ev.Pointer == ui.PointerMouse {
			ctrl.pointerPos.Set(packSlidePoint(x, y))
		} else {
			ctrl.pointerPos.Set(packSlidePoint(-1, 0))
		}
	}
	rtl := ctrl.rtlReader.Peek()
	if rtl {
		x = r.W - x
	}

	if ev.Kind == ui.PointerPress {
		ctrl.cancelPendingConfirm()
		if st.draggingSig.Peek() {
			// The preceding press lost capture to a different element.
			st.cancelGesture()
		}
		cur := ui.Untrack(func() float32 { return st.grabPosition() })
		if !slideGripHit(r.W, r.H, x, y, cur) {
			ctrl.nudge()
			return
		}
		// The visible grip can lead the logical position during recoil.
		cur = min(cur, max(st.keyProgressSig.Peek(), st.returnProgress.Peek()))
		st.grabStart, st.grabProgress, st.grabSpan = ev.Window, cur, span
		st.dragRequiresFocus = ui.Untrack(ctrl.track.Focused)
		st.returnProgress.Set(0)
		st.keyModeSig.Set(false)
		st.keyProgressSig.Set(0)
		st.dragProgressSig.Set(cur)
		st.draggingSig.Set(true)
		st.nudgeAnim.Jump(0)
		return
	}
	// Map both endpoints through the same transform so layout motion never
	// counts as a drag, including flicks with no intermediate move.
	// Allow one track height of vertical drift on either side of the rail
	// for both the pointer and the original press. Horizontal overshoot is fine.
	start, startY, ok := ctrl.track.WindowToLocal(st.grabStart.X, st.grabStart.Y)
	if !ok || span != st.grabSpan || min(y, startY) < -r.H || max(y, startY) > 2*r.H {
		st.cancelGesture()
		return
	}
	if rtl {
		start = r.W - start
	}
	travel := x - start
	if travel >= slideDragSlop {
		st.draggedSig.Set(true)
	} else if travel <= 0 {
		// Keep the drag tolerance only while still ahead of the press.
		st.draggedSig.Set(false)
	}
	progress := min(max(st.grabProgress+travel/span, 0), 1)
	if ev.Kind == ui.PointerMove {
		st.dragProgressSig.Set(progress)
		return
	}
	dragged := st.draggedSig.Peek()
	requireFocus := st.dragRequiresFocus
	st.cancelGesture()
	if progress >= ctrl.threshold && dragged {
		ctrl.scheduleConfirm(progress, requireFocus)
	} else if progress > .02 && progress < ctrl.threshold {
		st.returnProgress.Set(progress)
	}
}

// IgnoreInput lets a press through. A disabled sibling catches just the
// locked slider's footprint so a clickable parent cannot take that press.
func attachSlideShield(track ui.Element, locked, inView ui.Reader[bool]) {
	shield := ui.Box().Style(paintutil.CanvasStyle).
		Disabled(true).AccessHidden(true).OnHover(func(bool) {}).
		IgnoreInput(func() bool { return !locked.Get() || !inView.Get() })
	shield.HitTest(func(x, y float32, r ui.Rect) bool {
		if !track.Valid() {
			return false
		}
		lx, ly, ok := track.WindowToLocal(shield.LocalToWindow(x-r.X, y-r.Y))
		b := track.LayoutBounds()
		return ok && lx >= 0 && ly >= 0 && lx < b.W && ly < b.H
	})
}

func (ctrl *slideController) attachGripInput() {
	st := ctrl.st
	pos := ui.NewSignal(packSlidePoint(-1, 0)).OwnedWrite()
	ctrl.pointerPos = pos
	// The grip layer owns pointer capture. Only semantic presses click
	// the focusable slider, so releasing a drag cannot activate it twice.
	grip := paintutil.HoverLayer(ctrl.track, 0, func(in bool) {
		if !in {
			pos.Set(packSlidePoint(-1, 0))
		}
	}, func(x, y float32) { pos.Set(packSlidePoint(x, y)) })
	mount.ObserveInput(grip, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerDown && ev.Button == 0 {
			ctrl.inPressDown = true
			ctrl.pressLostFocus = false
			ctrl.c.Post(func() {
				ctrl.inPressDown = false
				ctrl.pressLostFocus = false
			})
		}
	})
	grip.OnPointer(func(ev ui.PointerEvent) { ctrl.pointer(ev) })
	size := ctrl.track.Size()
	ctrl.hoveredSig = ui.NewMemo(func() bool {
		px, py := unpackSlidePoint(pos.Get())
		if px < 0 || st.draggingSig.Get() {
			return false
		}
		r := size.Get()
		if ctrl.rtlReader.Get() {
			px = r.Width - px
		}
		return slideGripHit(r.Width, r.Height, px, py, st.grabPosition())
	})
	ctrl.track.Style(s.Dynamic(func() s.Attr {
		if !ctrl.readUnavailable() {
			if st.draggingSig.Get() {
				return s.Cursor(s.CursorGrabbing)
			}
			if ctrl.hoveredSig.Get() {
				return s.Cursor(s.CursorGrab)
			}
		}
		return s.Cursor(s.CursorDefault)
	}))
}
