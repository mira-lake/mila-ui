package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var slideSpring = ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationSpring, Bounce: .09, Precision: .001}}

func (ctrl *slideController) nudge() {
	if ctrl.reduced.Peek() || ctrl.st.visualAnim.Peek() >= .05 {
		return
	}
	ctrl.st.nudgeAnim.Play([]ui.Keyframe{
		{At: 0, Value: 0},
		{At: theme.DurationFast, Value: 6, Ease: ui.EaseOut},
		{At: theme.DurationSlow, Value: 0, Ease: ui.EaseInOut},
	})
}

type slideMotionWatchSnap struct {
	sig                                               *ui.Signal[bool]
	targetKey                                         string
	done, busy, disabled, hidden, reduced, rtl        bool
	dragging, keyMode, hovered, focused, focusVisible bool
	dragProgress, keyProgress, threshold              float32
}

func (ctrl *slideController) attachMotionWatch() {
	st := ctrl.st
	readers.WatchSnapshot(func() slideMotionWatchSnap {
		sig := ctrl.readSig()
		return slideMotionWatchSnap{
			sig: sig, targetKey: ctrl.readTargetKey(),
			done: sig != nil && sig.Get(), busy: ctrl.readBusy(),
			disabled: ctrl.readDisabled(), reduced: ctrl.reduced.Get() || ctrl.c.Instant(),
			hidden: ctrl.winHidden.Get() || !ctrl.winActive.Get() || !ctrl.inView.Get(),
			rtl:    ctrl.rtlReader.Get(), dragging: st.draggingSig.Get(),
			dragProgress: st.dragProgressSig.Get(), keyMode: st.keyModeSig.Get(),
			keyProgress: st.keyProgressSig.Get(), threshold: ctrl.readThreshold(),
			hovered: ctrl.hoveredSig.Get(), focused: ctrl.track.Focused(), focusVisible: ctrl.track.FocusVisible(),
		}
	}, func(next, prev slideMotionWatchSnap) {
		changed := st.lastConfirmed != next.sig || st.lastTargetKey != next.targetKey || next.rtl != prev.rtl
		st.lastConfirmed, st.lastTargetKey = next.sig, next.targetKey
		unavailable := next.disabled || next.busy || next.done
		still := next.reduced || next.disabled || next.hidden
		if changed || unavailable || next.hidden || !next.focused {
			ctrl.sched.CancelAll()
			st.cancelGesture()
			next.dragging, next.keyMode = false, false
		}
		if changed || still || unavailable || next.dragging || next.keyMode {
			st.nudgeAnim.Jump(0)
		}
		// The wake only repaints the grip. A new owner that is also busy
		// may have an identical face and need no separate repaint.
		if !next.busy || still {
			ctrl.stopSpin()
		}

		raw := float32(0)
		switch {
		case next.dragging:
			raw = next.dragProgress
		case next.keyMode:
			raw = next.keyProgress
		}
		armed := raw >= next.threshold
		st.armedSig.Set(armed)
		position, detent, heat := raw, float32(0), float32(0)
		if armed || next.done || next.busy {
			position, detent = 1, 1
		}
		if !unavailable && (next.dragging || next.hovered || next.focusVisible) {
			heat = 1
		}
		if changed || still {
			st.visualAnim.Jump(position)
			st.hoverAnim.Jump(heat)
			st.armedAnim.Jump(detent)
			return
		}

		// Follow the hand directly until the detent catches. A fast flick
		// below threshold must recoil without coasting into the dock.
		if next.dragging && !armed {
			st.visualAnim.Jump(raw)
		} else if st.visualAnim.Target() != position {
			if next.dragging && armed {
				st.visualAnim.Jump(raw)
			}
			if ui.Untrack(st.visualAnim.Settled) {
				st.visualAnim.Stop()
			}
			st.visualAnim.Set(position)
		}
		st.hoverAnim.Set(heat)
		st.armedAnim.Set(detent)
	})
}
