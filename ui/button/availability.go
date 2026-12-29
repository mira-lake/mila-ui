package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	gate := overlay.TrackAvailability(b, nil, nil)
	var focusLosses uint64
	readers.WatchBool(b.Focused, func(focused, wasFocused bool) {
		if wasFocused && !focused {
			focusLosses++
		}
	})
	blocked := mount.GuardTargetRelease(b, func() func() bool {
		start := focusLosses
		var valid func() bool
		if capture != nil {
			valid = capture()
		}
		return func() bool {
			return (valid == nil || valid()) && start == focusLosses
		}
	})
	b.OnClick(func() {
		if !blocked() && b.Valid() && !gate.Peek().Hidden {
			action()
		}
	})
}
