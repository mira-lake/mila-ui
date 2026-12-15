package button

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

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
