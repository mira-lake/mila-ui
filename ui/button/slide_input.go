package button

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type slideState struct {
	lastConfirmed *ui.Signal[bool]
	lastTargetKey string

	draggingSig     *ui.Signal[bool]
	dragProgressSig *ui.Signal[float32]
	grabOffset      float32

	keyModeSig     *ui.Signal[bool]
	keyProgressSig *ui.Signal[float32]
	armedSig       *ui.Signal[bool]

	visualAnim *ui.Animated
	hoverAnim  *ui.Animated
	armedAnim  *ui.Animated

	snapToRest bool
	wasArmed   bool
	wasWake    bool
	wasActive  bool
	wasDone    bool

	// Finite one-shot visual impulse timestamps (zero when idle).
	detentStart  time.Time
	confirmStart time.Time
	nudgeStart   time.Time
	sweepStart   time.Time

	allowReturnGrab bool
}

func newSlideState(initSig *ui.Signal[bool], targetKey string, initDone bool, initPos float32) *slideState {
	initArmed := float32(0)
	if initPos >= 1 {
		initArmed = 1
	}
	return &slideState{
		lastConfirmed:   initSig,
		lastTargetKey:   targetKey,
		draggingSig:     ui.NewSignal(false).OwnedWrite(),
		dragProgressSig: ui.NewSignal(float32(0)).OwnedWrite(),
		keyModeSig:      ui.NewSignal(false).OwnedWrite(),
		keyProgressSig:  ui.NewSignal(float32(0)).OwnedWrite(),
		armedSig:        ui.NewSignal(false).OwnedWrite(),
		visualAnim:      ui.NewAnimated(initPos, slideReturnSpring),
		hoverAnim:       ui.NewAnimated(0, slideHoverSpring),
		armedAnim:       ui.NewAnimated(initArmed, slideArmedSpring),
		wasDone:         initDone,
	}
}

func (st *slideState) cancelGesture() {
	st.draggingSig.Set(false)
	st.dragProgressSig.Set(0)
	st.grabOffset = 0
	st.keyModeSig.Set(false)
	st.keyProgressSig.Set(0)
	st.armedSig.Set(false)
	st.wasArmed = false
	st.allowReturnGrab = false
}

func (st *slideState) clearPulses() {
	st.detentStart = time.Time{}
	st.confirmStart = time.Time{}
	st.nudgeStart = time.Time{}
	st.sweepStart = time.Time{}
}

type slideController struct {
	c               *ui.Context
	track           ui.Element
	hoverProbe      ui.Element
	st              *slideState
	sched           *mount.Scheduler
	o               SlideConfirmOptions
	h               float32
	tokens          ui.Reader[*theme.Tokens]
	reduced         ui.Reader[bool]
	rtlReader       ui.Reader[bool]
	inView          ui.Reader[bool]
	seenInView      *bool
	winHidden       ui.Reader[bool]
	winActive       ui.Reader[bool]
	hoveredSig      *ui.Signal[bool]
	probe           *disabledProbe
	readSig         func() *ui.Signal[bool]
	readVariant     func() SlideVariant
	readThreshold   func() float32
	readTargetKey   func() string
	readExplicitDis func() bool
	readDisabled    func() bool
	peekDisabled    func() bool
	readBusy        func() bool
	readDone        func() bool
	readUnavailable func() bool
	repaint         func()
	alive           *bool
}

func (ctrl *slideController) isHiddenNow() bool {
	if ctrl.winHidden.Peek() {
		return true
	}
	return *ctrl.seenInView && !ctrl.inView.Peek()
}

func (ctrl *slideController) isReducedNow() bool {
	return ctrl.reduced.Peek()
}

func (ctrl *slideController) isStillNow() bool {
	return ctrl.isReducedNow() || ctrl.peekDisabled() || !ctrl.winActive.Peek() || ctrl.isHiddenNow()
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

func (ctrl *slideController) scheduleConfirm() {
	capturedSig := ui.Untrack(ctrl.readSig)
	capturedKey := ui.Untrack(ctrl.readTargetKey)
	if capturedSig == nil || capturedSig.Peek() || ctrl.peekDisabled() || ui.Untrack(ctrl.readBusy) || ctrl.isHiddenNow() {
		return
	}
	now := ctrl.c.Now()
	reduced := ctrl.isReducedNow() || !ctrl.winActive.Peek()
	ctrl.sched.Schedule(func() {
		if !*ctrl.alive || ctrl.st.lastConfirmed != capturedSig || ctrl.st.lastTargetKey != capturedKey || capturedSig.Peek() {
			return
		}
		if ctrl.peekDisabled() || ui.Untrack(ctrl.readBusy) || ctrl.isHiddenNow() {
			return
		}
		capturedSig.Set(true)
		ctrl.st.cancelGesture()
		if !reduced {
			ctrl.st.confirmStart = now
		}
		if ctrl.o.OnConfirm != nil {
			ctrl.o.OnConfirm()
		}
		if !capturedSig.Peek() {
			ctrl.st.snapToRest = true
			ctrl.st.clearPulses()
			ctrl.st.visualAnim.Jump(0)
			ctrl.st.armedAnim.Jump(0)
			ctrl.st.hoverAnim.Jump(0)
		}
		ctrl.repaint()
	})
}

func (ctrl *slideController) attachInput() {
	st := ctrl.st
	track := ctrl.track

	// Observe Escape via a passive inert child so Escape cancels an active drag
	// or keyboard arming without blocking host Escape shortcuts or overwriting
	// track.ObserveInput.
	track.Children(func() {
		ui.Box().
			Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			ObserveInput(func(ev ui.InputEvent) {
				if !*ctrl.alive {
					return
				}
				if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape {
					if st.draggingSig.Peek() || st.keyModeSig.Peek() || st.keyProgressSig.Peek() > 0 {
						st.cancelGesture()
						ctrl.repaint()
					}
				}
			})
	})

	// Keyboard stepping and confirmation.
	track.OnKey(func(ev ui.KeyEvent) bool {
		if !*ctrl.alive || ev.Mods != 0 {
			return false
		}
		if ev.Key == ui.KeyEscape {
			if st.draggingSig.Peek() || st.keyModeSig.Peek() || st.keyProgressSig.Peek() > 0 {
				st.cancelGesture()
				ctrl.repaint()
			}
			// Always return false so host Escape shortcuts still receive Escape.
			return false
		}
		if ui.Untrack(ctrl.readUnavailable) || ctrl.isHiddenNow() {
			return false
		}
		if st.draggingSig.Peek() {
			return false
		}
		rtl := ctrl.rtlReader.Peek()
		forwardKey, backKey := ui.KeyRight, ui.KeyLeft
		if rtl {
			forwardKey, backKey = ui.KeyLeft, ui.KeyRight
		}
		switch ev.Key {
		case forwardKey:
			if ev.Repeat {
				return true
			}
			st.keyModeSig.Set(true)
			st.keyProgressSig.Set(min(1, st.keyProgressSig.Peek()+slideKeyboardStep))
			return true
		case backKey:
			if ev.Repeat {
				return true
			}
			cur := st.keyProgressSig.Peek()
			if cur <= slideKeyboardStep {
				st.keyProgressSig.Set(0)
				st.keyModeSig.Set(false)
			} else {
				st.keyProgressSig.Set(max(0, cur-slideKeyboardStep))
			}
			return true
		case ui.KeyEnd:
			if ev.Repeat {
				return true
			}
			st.keyModeSig.Set(true)
			st.keyProgressSig.Set(1)
			return true
		case ui.KeyHome:
			if ev.Repeat {
				return true
			}
			st.keyProgressSig.Set(0)
			st.keyModeSig.Set(false)
			return true
		case ui.KeyEnter, ui.KeySpace:
			if ev.Repeat {
				return true
			}
			threshold := ui.Untrack(ctrl.readThreshold)
			if st.keyModeSig.Peek() && st.keyProgressSig.Peek() >= threshold {
				st.keyModeSig.Set(false)
				st.keyProgressSig.Set(0)
				ctrl.scheduleConfirm()
			} else if !ctrl.isReducedNow() && !ctrl.isStillNow() {
				st.nudgeStart = ctrl.c.Now()
				ctrl.repaint()
			}
			return true
		}
		return false
	})

	// Native pointer capture and 1:1 horizontal thumb dragging using WindowToLocal
	// so transformed ancestors preserve accurate thumb coordinates.
	var hadFocusOnPress bool
	applyDragAt := func(lx float32) {
		if !st.draggingSig.Peek() {
			return
		}
		if ui.Untrack(ctrl.readUnavailable) || ctrl.isHiddenNow() {
			st.cancelGesture()
			hadFocusOnPress = false
			return
		}
		lb := track.LayoutBounds()
		w, hh := lb.W, lb.H
		if w <= 0 || hh <= 0 {
			w, hh = slideDefaultWidth, ctrl.h
		}
		pad, thumbW, _, span := slideThumbMetrics(w, hh)
		if span <= 0 {
			return
		}
		rtl := ctrl.rtlReader.Peek()
		targetX := lx - st.grabOffset
		var raw float32
		if rtl {
			homeX := w - pad - thumbW
			raw = (homeX - targetX) / span
		} else {
			raw = (targetX - pad) / span
		}
		st.dragProgressSig.Set(min(max(raw, 0), 1))
	}
	finishPrimaryRelease := func() {
		if !st.draggingSig.Peek() {
			return
		}
		lostFocus := hadFocusOnPress && !ui.Untrack(track.Focused)
		hadFocusOnPress = false
		prog := st.dragProgressSig.Peek()
		threshold := ui.Untrack(ctrl.readThreshold)
		if !lostFocus && !ctrl.peekDisabled() && !ui.Untrack(ctrl.readBusy) && prog >= threshold {
			st.allowReturnGrab = false
			st.draggingSig.Set(false)
			st.dragProgressSig.Set(0)
			st.grabOffset = 0
			ctrl.scheduleConfirm()
			return
		}
		st.allowReturnGrab = prog > 0.02
		st.draggingSig.Set(false)
		st.dragProgressSig.Set(0)
		st.grabOffset = 0
	}
	track.OnPointer(func(ev ui.PointerEvent) {
		if !*ctrl.alive {
			return
		}
		if ev.Kind == ui.PointerCancel {
			if st.draggingSig.Peek() {
				st.draggingSig.Set(false)
				st.dragProgressSig.Set(0)
				st.grabOffset = 0
				st.allowReturnGrab = false
			}
			hadFocusOnPress = false
			return
		}
		if ui.Untrack(ctrl.readUnavailable) || ctrl.isHiddenNow() {
			if st.draggingSig.Peek() {
				st.cancelGesture()
			}
			hadFocusOnPress = false
			return
		}
		lb := track.LayoutBounds()
		w, hh := lb.W, lb.H
		if w <= 0 || hh <= 0 {
			w, hh = slideDefaultWidth, ctrl.h
		}
		pad, thumbW, _, span := slideThumbMetrics(w, hh)
		rtl := ctrl.rtlReader.Peek()
		lx, _, ok := track.WindowToLocal(ev.Window.X, ev.Window.Y)
		if !ok {
			lx = ev.X
		}

		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button != 0 || span <= 0 || st.draggingSig.Peek() {
				return
			}
			hadFocusOnPress = ui.Untrack(track.Focused)
			// Hit-test against the visible puck during keyboard staging or an
			// aborted-drag spring return; never treat a freshly reset/canceled
			// docked puck as an instant grab-to-confirm target.
			curP := float32(0)
			if st.keyModeSig.Peek() {
				curP = st.keyProgressSig.Peek()
			} else if st.allowReturnGrab {
				curP = min(max(st.visualAnim.Peek(), 0), 1)
			}
			tx := slideThumbX(0, w, pad, thumbW, span, curP, rtl)
			const apron = float32(10)
			hitLo, hitHi := tx-pad, tx+thumbW+apron
			if rtl {
				hitLo, hitHi = tx-apron, tx+thumbW+pad
			}
			if lx < hitLo || lx > hitHi {
				if !ctrl.isReducedNow() && !ctrl.isStillNow() {
					st.nudgeStart = ctrl.c.Now()
					ctrl.repaint()
				}
				return
			}
			st.draggingSig.Set(true)
			st.allowReturnGrab = false
			st.keyModeSig.Set(false)
			st.keyProgressSig.Set(0)
			st.dragProgressSig.Set(curP)
			st.grabOffset = lx - tx
			st.nudgeStart = time.Time{}

		case ui.PointerMove:
			applyDragAt(lx)

		case ui.PointerRelease:
			if !st.draggingSig.Peek() {
				return
			}
			// Native pointer capture ends on any button release; cancel the
			// active drag explicitly on non-primary release so an out-of-bounds
			// primary release cannot leave a stale armed drag behind.
			if ev.Button != 0 {
				st.cancelGesture()
				hadFocusOnPress = false
				return
			}
			// Project release coordinates through WindowToLocal before settling
			// so rapid drags that end without an intermediate move evaluate at
			// the actual release position.
			applyDragAt(lx)
			finishPrimaryRelease()
		}
	})
}
