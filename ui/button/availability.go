package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// BindClick binds a single action to a mounted button. Supply capture to take
// a snapshot of the target on pointer or Space press. If the returned predicate
// fails on release, the click is ignored. A press that loses button focus
// is canceled with or without capture. The caller still checks availability when the action runs.
//
// Use this in place of OnClick. It also observes pointer and focus events.
func BindClick(b ui.Element, capture func() func() bool, action func()) {
	if !b.Valid() || action == nil {
		return
	}
	c := ui.Current()
	if c == nil {
		return
	}
	hidden := c.WindowHidden()
	ui.OnCleanup(func() { b = ui.Element{} })
	if capture == nil {
		mount.BindFocusedClick(b, func() bool { return b.Valid() && !hidden.Peek() }, action)
		return
	}
	blocked := mount.GuardTargetRelease(b, capture)
	b.OnClick(func() {
		if !blocked() && b.Valid() && !hidden.Peek() {
			action()
		}
	})
}

// bindClickFocusCheck guards clicks on el using mount.GuardSelfRelease and
// returns a predicate reporting whether the current activation is permitted.
func bindClickFocusCheck(el ui.Element) func() bool {
	blocked := mount.GuardSelfRelease(el)
	return func() bool {
		return !blocked()
	}
}
