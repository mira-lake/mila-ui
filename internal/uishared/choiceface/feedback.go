package choiceface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func feedbackBlocked(owner ui.Element, blocked func() bool) *ui.Memo[bool] {
	c := ui.Current()
	hidden, active := c.WindowHidden(), c.WindowActive()
	reduced := motion.Reduced()
	visible := owner.InView(ui.InViewOptions{})
	return ui.NewMemo(func() bool {
		return !visible.Get() || hidden.Get() || !active.Get() || reduced.Get() || (blocked != nil && blocked())
	})
}

// MicroPulse returns a paint displacement and a restart function. A single
// spring travels through the crest and back, with no delayed release task.
func MicroPulse(owner ui.Element, blocked func() bool) (*ui.Memo[float32], func()) {
	off := feedbackBlocked(owner, blocked)
	x := ui.NewAnimated(0, ui.Animation{Spring: ui.SpringOptions{Duration: theme.DurationNormal, Bounce: 0.30, Precision: 0.004}})
	ui.Watch(off.Get, func(stop, _ bool) {
		if stop {
			paintutil.Snap(x, 0)
		}
	})
	amount := ui.NewMemo(func() float32 {
		v := x.Get()
		return 4 * v * (1 - v)
	})
	return amount, func() {
		if off.Peek() {
			return
		}
		// Mirror an interrupted descent onto the rising half at the same height.
		v := x.Peek()
		x.Jump(max(v, 1-v))
		x.Stop()
		x.Set(0)
	}
}

// MarkProgress follows a binary mark without animating its initial state.
// Hidden marks and unavailable actions snap to the current target.
func MarkProgress(owner ui.Element, shown, instant func() bool, enter, exit ui.Animation) *ui.Animated {
	off := feedbackBlocked(owner, instant)
	target := func() float32 {
		if shown() {
			return 1
		}
		return 0
	}
	x := ui.NewAnimated(ui.Untrack(target), enter)
	type state struct {
		value float32
		snap  bool
	}
	ui.Watch(func() state { return state{target(), off.Get()} }, func(next, _ state) {
		switch {
		case next.snap:
			paintutil.Snap(x, next.value)
		case next.value == 0:
			x.Animate(0, exit)
		default:
			x.Set(1)
		}
	})
	return x
}
