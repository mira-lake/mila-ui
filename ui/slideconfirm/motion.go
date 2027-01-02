package slideconfirm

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

func (ctrl *slideController) attachMotionWatch() {
	st := ctrl.st
	type slideMotionState struct {
		done, busy, disabled, hidden, reduced, rtl                 bool
		dragging, dragged, keyMode, hovered, focused, focusVisible bool
		dragProgress, keyProgress                                  float32
	}
	readers.WatchAny(func() any {
		return slideMotionState{
			done:         ctrl.readDone(),
			busy:         ctrl.readBusy(),
			disabled:     ctrl.readDisabled(),
			reduced:      ctrl.reduced.Get() || ctrl.c.Instant(),
			hidden:       ctrl.winHidden.Get() || !ctrl.winActive.Get() || !ctrl.inView.Get(),
			rtl:          ctrl.rtlReader.Get(),
			dragging:     st.draggingSig.Get(),
			dragged:      st.draggedSig.Get(),
			dragProgress: st.dragProgressSig.Get(),
			keyMode:      st.keyModeSig.Get(),
			keyProgress:  st.keyProgressSig.Get(),
			hovered:      ctrl.hoveredSig.Get(),
			focused:      ctrl.track.Focused(),
			focusVisible: ctrl.track.FocusVisible(),
		}
	}, func(nextRaw, prevRaw any) {
		next := nextRaw.(slideMotionState)
		prev, hasPrev := prevRaw.(slideMotionState)
		rtlChanged := hasPrev && next.rtl != prev.rtl

		unavailable := next.disabled || next.busy || next.done
		still := next.reduced || next.disabled || next.hidden
		focusLost := !next.focused && (next.keyMode || (next.dragging && st.dragRequiresFocus))
		if rtlChanged || unavailable || next.hidden || focusLost {
			ctrl.cancelPendingConfirm()
			st.cancelGesture()
			next.dragging, next.keyMode = false, false
		}
		if rtlChanged || still || unavailable || next.dragging || next.keyMode {
			st.nudgeAnim.Jump(0)
		}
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
		armed := raw >= ctrl.threshold && (!next.dragging || next.dragged)
		st.armedSig.Set(armed)
		position, detent, heat := raw, float32(0), float32(0)
		if armed || next.done || next.busy {
			position, detent = 1, 1
		}
		if !unavailable && (next.dragging || next.hovered || next.focusVisible) {
			heat = 1
		}
		if rtlChanged || still {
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

	const (
		escWatching = 1 << iota
		escDown
	)
	readers.WatchInt(func() int {
		watching := (st.draggingSig.Get() && !st.dragRequiresFocus) || ctrl.pendingConfirm.Get()
		if !watching {
			return 0
		}
		mask := escWatching
		if ctrl.c.KeyDown(ui.KeyEscape) {
			mask |= escDown
		}
		return mask
	}, func(next, prev int) {
		if prev&escWatching != 0 && next&escDown != 0 && prev&escDown == 0 {
			ctrl.cancelPendingConfirm()
			if st.draggingSig.Peek() && !st.dragRequiresFocus {
				st.cancelGesture()
			}
		}
	})
}
