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

// bindClickFocusCheck records whether a primary pointer press acquired focus on
// el and rejects the matching click if a non-primary button stole capture, if
// native press state was canceled mid-press (for example when an ancestor became
// disabled under KeepFocus), or if focus was lost before release. Keyboard and
// non-pointer activations pass through.
func bindClickFocusCheck(el ui.Element) func() bool {
	c := ui.Current()
	alive := mount.Alive()
	var (
		pointerActive   bool
		primaryDown     bool
		pressedFocused  bool
		awaitingRelease bool
		clearPosted     bool
	)
	scheduleClear := func() {
		if clearPosted {
			return
		}
		clearPosted = true
		c.Post(func() {
			clearPosted = false
			if *alive && !awaitingRelease {
				pointerActive = false
				primaryDown = false
				pressedFocused = false
			}
		})
	}
	obsMounted := mount.ObserveRelease(el, func(ev ui.InputEvent) {
		if ev.Button == 0 {
			switch ev.Kind {
			case ui.InputPointerDown:
				awaitingRelease = true
			case ui.InputPointerUp:
				awaitingRelease = false
			}
		}
	})
	mount.ObservePress(el, func(down bool) {
		if !down && awaitingRelease {
			primaryDown = false
			awaitingRelease = false
			scheduleClear()
		}
	})
	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			pointerActive = true
			primaryDown = ev.Button == 0
			pressedFocused = primaryDown && ui.Untrack(el.Focused)
		case ui.PointerCancel:
			pointerActive = false
			primaryDown = false
			pressedFocused = false
			awaitingRelease = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				primaryDown = false
			}
			scheduleClear()
		}
	})
	return func() bool {
		if !pointerActive {
			return true
		}
		pointerActive = false
		ok := primaryDown && (!obsMounted || !awaitingRelease) && (!pressedFocused || ui.Untrack(el.Focused))
		primaryDown = false
		pressedFocused = false
		awaitingRelease = false
		return ok
	}
}
