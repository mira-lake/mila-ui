package choiceface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	return microPulse(feedbackBlocked(owner, blocked))
}

func microPulse(off *ui.Memo[bool]) (*ui.Memo[float32], func()) {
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
	readers.WatchInt(func() int {
		var bits int
		if target() != 0 {
			bits |= 1
		}
		if off.Get() {
			bits |= 2
		}
		return bits
	}, func(next, _ int) {
		val := float32(next & 1)
		switch {
		case next&2 != 0:
			paintutil.Snap(x, val)
		case val == 0:
			x.Animate(0, exit)
		default:
			x.Set(1)
		}
	})
	return x
}
