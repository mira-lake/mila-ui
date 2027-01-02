package choiceface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func feedbackBlocked(owner ui.Element, blocked func() bool) *ui.Memo[bool] {
	return NewFeedback(owner, blocked).blockedMemo(nil)
}

// Feedback shares one availability and layout-disabled gate across multiple
// feedback springs attached to the same owner element.
type Feedback struct {
	reduced ui.Reader[bool]
	gate    *overlay.AvailabilityGate
	blocked func() bool
	off     *ui.Memo[bool]
}

func newFeedbackWithDisabled(owner ui.Element, dis ui.Reader[bool], blocked func() bool) *Feedback {
	return &Feedback{
		reduced: motion.Reduced(),
		gate:    overlay.TrackAvailability(owner, dis, nil),
		blocked: blocked,
	}
}

func (f *Feedback) blockedMemo(extra func() bool) *ui.Memo[bool] {
	if f == nil || f.gate == nil {
		return NewFeedback(ui.Element{}, extra).blockedMemo(nil)
	}
	if extra == nil {
		if f.off == nil {
			f.off = ui.NewMemo(func() bool {
				a := f.gate.Get()
				return !a.InView || a.Hidden || a.Inactive || a.Disabled || f.reduced.Get() || (f.blocked != nil && f.blocked())
			})
		}
		return f.off
	}
	return ui.NewMemo(func() bool {
		a := f.gate.Get()
		return !a.InView || a.Hidden || a.Inactive || a.Disabled || f.reduced.Get() || (f.blocked != nil && f.blocked()) || extra()
	})
}

// NewFeedback mounts a shared availability gate on owner that snaps feedback
// springs when owner leaves view, loses window visibility or focus, becomes
// disabled, enters reduced motion, or reports blocked.
func NewFeedback(owner ui.Element, blocked func() bool) *Feedback {
	dis, _ := paintutil.ObserveDisabled(owner)
	return newFeedbackWithDisabled(owner, dis, blocked)
}

// NewFeedbackWithDisabled mounts a shared availability gate on owner reusing
// an existing layout-level disabled reader without adding another probe.
func NewFeedbackWithDisabled(owner ui.Element, disabled ui.Reader[bool], blocked func() bool) *Feedback {
	if readers.IsNil(disabled) {
		disabled, _ = paintutil.ObserveDisabled(owner)
	}
	return newFeedbackWithDisabled(owner, disabled, blocked)
}

// MicroPulse returns a paint displacement and a restart function sharing f's
// availability gate without mounting additional probes on the owner element.
// An optional extra predicate blocks only this pulse in addition to f's gate.
func (f *Feedback) MicroPulse(blocked ...func() bool) (*ui.Memo[float32], func()) {
	var extra func() bool
	if len(blocked) > 0 {
		extra = blocked[0]
	}
	return microPulse(f.blockedMemo(extra))
}

// MarkProgress follows a binary mark sharing f's availability gate without
// mounting additional probes on the owner element. Hidden marks and
// unavailable actions snap to the current target.
func (f *Feedback) MarkProgress(shown, instant func() bool, enter, exit ui.Animation) *ui.Animated {
	off := f.blockedMemo(instant)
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

// MicroPulse returns a paint displacement and a restart function. A single
// spring travels through the crest and back, with no delayed release task.
func MicroPulse(owner ui.Element, blocked func() bool) (*ui.Memo[float32], func()) {
	return NewFeedback(owner, blocked).MicroPulse()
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
