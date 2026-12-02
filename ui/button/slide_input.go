package button

import (
	"time"

	"github.com/egoist/mygo/ui"
)

type slideStateKey struct{}

type slideState struct {
	initialized   bool
	lastConfirmed *bool
	lastTargetKey string

	dragging     bool
	dragProgress float32
	grabOffset   float32

	keyMode     bool
	keyProgress float32

	pendingConfirm bool
	snapToRest     bool
	wasArmed       bool
	wasWake        bool
	wasActive      bool
	wasDone        bool

	// Finite one-shot visual impulse timestamps (zero when idle).
	detentStart  time.Time
	confirmStart time.Time
	nudgeStart   time.Time
	sweepStart   time.Time

	// Last committed geometry and rendered puck position for pointer hit-testing.
	lastW              float32
	lastH              float32
	lastRTL            bool
	lastVisualProgress float32
	allowReturnGrab    bool
}

func (st *slideState) cancelGesture() {
	st.dragging = false
	st.dragProgress = 0
	st.grabOffset = 0
	st.keyMode = false
	st.keyProgress = 0
	st.pendingConfirm = false
	st.wasArmed = false
	st.allowReturnGrab = false
}

func (st *slideState) clearPulses() {
	st.detentStart = time.Time{}
	st.confirmStart = time.Time{}
	st.nudgeStart = time.Time{}
	st.sweepStart = time.Time{}
}

func reconcileSlideIdentity(
	track ui.Element,
	st *slideState,
	confirmed *bool,
	targetKey string,
	disabled, busy, initiallyDone, hidden bool,
) bool {
	targetSwitched := false
	if !st.initialized {
		st.initialized = true
		st.lastConfirmed = confirmed
		st.lastTargetKey = targetKey
		st.wasDone = initiallyDone
		initPos := float32(0)
		if initiallyDone {
			initPos = 1
		}
		track.Jump("mila-slide-pos", initPos)
		st.lastVisualProgress = initPos
	} else if st.lastConfirmed != confirmed || st.lastTargetKey != targetKey {
		st.lastConfirmed = confirmed
		st.lastTargetKey = targetKey
		st.cancelGesture()
		st.clearPulses()
		targetSwitched = true
	}

	if disabled || busy || initiallyDone || hidden {
		st.cancelGesture()
		if disabled || hidden {
			st.clearPulses()
		}
	}
	if (st.dragging || st.keyMode) && !track.Focused() {
		st.cancelGesture()
	}
	return targetSwitched
}

func handleSlideKeyboard(
	c *ui.Context,
	track ui.Element,
	st *slideState,
	threshold float32,
	rtl, unavailable, hidden, reduced bool,
	now time.Time,
) {
	if unavailable || hidden {
		return
	}
	forwardKey, backKey := ui.KeyRight, ui.KeyLeft
	if rtl {
		forwardKey, backKey = ui.KeyLeft, ui.KeyRight
	}
	if track.Shortcut(0, forwardKey) && !c.ShortcutRepeated() && !st.dragging {
		st.keyMode = true
		st.keyProgress = min(1, st.keyProgress+slideKeyboardStep)
	}
	if track.Shortcut(0, backKey) && !c.ShortcutRepeated() && !st.dragging {
		if st.keyProgress <= slideKeyboardStep {
			st.keyProgress = 0
			st.keyMode = false
		} else {
			st.keyProgress = max(0, st.keyProgress-slideKeyboardStep)
		}
	}
	if track.Shortcut(0, ui.KeyEnd) && !c.ShortcutRepeated() && !st.dragging {
		st.keyMode = true
		st.keyProgress = 1
	}
	if track.Shortcut(0, ui.KeyHome) && !c.ShortcutRepeated() && !st.dragging {
		st.keyProgress = 0
		st.keyMode = false
	}
	for _, commitKey := range [2]ui.Key{ui.KeyEnter, ui.KeySpace} {
		if track.Shortcut(0, commitKey) && !c.ShortcutRepeated() && !st.dragging {
			if st.keyMode && st.keyProgress >= threshold {
				st.pendingConfirm = true
				st.keyMode = false
				st.keyProgress = 0
			} else if !reduced {
				st.nudgeStart = now
			}
		}
	}
}

func commitSlideConfirm(
	c *ui.Context,
	track ui.Element,
	st *slideState,
	confirmed *bool,
	o SlideConfirmOptions,
	disabled, hidden, reduced bool,
	now time.Time,
) bool {
	if st.pendingConfirm {
		st.pendingConfirm = false
		if !disabled && !o.Busy && !hidden && confirmed != nil && !*confirmed {
			onButtonDeadline(c, track, func() {
				if st.lastConfirmed != confirmed || st.lastTargetKey != o.TargetKey || *confirmed {
					return
				}
				*confirmed = true
				// Clear all gesture state before running OnConfirm so a host that
				// synchronously resets *confirmed = false never inherits stale progress.
				st.cancelGesture()
				if !reduced {
					st.confirmStart = now
				}
				if o.OnConfirm != nil {
					o.OnConfirm()
				}
				if !*confirmed {
					st.snapToRest = true
					st.clearPulses()
				}
			})
		}
	}

	done := confirmed != nil && *confirmed
	if done && !o.Busy {
		track.Disabled(true)
	}
	if !done && st.wasDone {
		// A later host reset clears the pulse and lets the handle spring home.
		st.confirmStart = time.Time{}
		st.cancelGesture()
	}
	st.wasDone = done
	return done
}

func attachSlideInput(
	c *ui.Context,
	track ui.Element,
	st *slideState,
	h, threshold float32,
	disabled, busy, done, unavailable, rtl, reduced bool,
) {
	lb := track.LayoutBounds()
	if lb.W > 0 && lb.H > 0 {
		st.lastW, st.lastH = lb.W, lb.H
	}
	st.lastRTL = rtl

	// Observe Escape even when a host shortcut also listens for it.
	services := c.Services()
	track.ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyEscape {
			if st.dragging || st.keyMode || st.keyProgress > 0 {
				st.cancelGesture()
				services.Invalidate()
			}
		}
	})

	// Native pointer capture and 1:1 horizontal thumb dragging.
	track.HandleInput(func(ev ui.InputEvent) bool {
		if disabled || busy || done {
			return false
		}
		w, hh := st.lastW, st.lastH
		if w <= 0 || hh <= 0 {
			w, hh = slideDefaultWidth, h
		}
		pad, thumbW, _, span := slideThumbMetrics(w, hh)
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button != 0 || span <= 0 || st.dragging {
				return false
			}
			// Hit-test against the visible puck during keyboard staging or an
			// aborted-drag spring return; never treat a freshly reset/canceled
			// docked puck as an instant grab-to-confirm target.
			curP := float32(0)
			if st.keyMode {
				curP = st.keyProgress
			} else if st.allowReturnGrab {
				curP = min(max(st.lastVisualProgress, 0), 1)
			}
			tx := slideThumbX(0, w, pad, thumbW, span, curP, st.lastRTL)
			const apron = float32(10)
			hitLo, hitHi := tx-pad, tx+thumbW+apron
			if st.lastRTL {
				hitLo, hitHi = tx-apron, tx+thumbW+pad
			}
			if ev.X < hitLo || ev.X > hitHi {
				if !reduced {
					st.nudgeStart = ev.Time
				}
				return true
			}
			st.dragging = true
			st.allowReturnGrab = false
			st.keyMode = false
			st.keyProgress = 0
			st.dragProgress = curP
			st.grabOffset = ev.X - tx
			st.nudgeStart = time.Time{}
			return true

		case ui.InputPointerMove:
			if !st.dragging || span <= 0 {
				return false
			}
			targetX := ev.X - st.grabOffset
			var raw float32
			if st.lastRTL {
				homeX := w - pad - thumbW
				raw = (homeX - targetX) / span
			} else {
				raw = (targetX - pad) / span
			}
			st.dragProgress = min(max(raw, 0), 1)
			return true

		case ui.InputPointerUp:
			if !st.dragging {
				return false
			}
			if ev.Canceled {
				st.dragging = false
				st.dragProgress = 0
				st.grabOffset = 0
				st.allowReturnGrab = false
				return true
			}
			// Ignore non-primary button releases while keeping primary capture active.
			if ev.Button != 0 {
				return false
			}
			if st.dragProgress >= threshold {
				st.pendingConfirm = true
				st.allowReturnGrab = false
			} else {
				st.allowReturnGrab = st.dragProgress > 0.02
			}
			st.dragging = false
			st.dragProgress = 0
			st.grabOffset = 0
			return true
		}
		return false
	})

	if !unavailable {
		if st.dragging {
			track.Cursor(ui.CursorGrabbing)
		} else {
			track.Cursor(ui.CursorGrab)
		}
	} else {
		track.Cursor(ui.CursorDefault)
	}
}
