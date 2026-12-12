package calendar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

// bindAnchorReleaseGuard detects synchronous ancestor disable on a returned
// focusable trigger element between PointerPress and PointerRelease without
// occupying ObserveInput or OnPress slots that the caller may attach.
func bindAnchorReleaseGuard(anchor ui.Element) func() bool {
	if !anchor.Valid() {
		return readers.False
	}
	c := ui.Current()
	alive := true
	ui.OnCleanup(func() { alive = false })
	var (
		pressed  bool
		hadFocus bool
		blocked  bool
	)
	anchor.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				pressed = true
				hadFocus = ui.Untrack(anchor.Focused)
				blocked = false
			}
		case ui.PointerCancel:
			pressed = false
			hadFocus = false
			blocked = false
		case ui.PointerRelease:
			if ev.Button != 0 {
				return
			}
			lostFocus := pressed && hadFocus && !ui.Untrack(anchor.Focused)
			pressed = false
			hadFocus = false
			r := anchor.LayoutBounds()
			inBox := ev.X >= 0 && ev.Y >= 0 && ev.X < r.W && ev.Y < r.H
			if lostFocus && inBox {
				blocked = true
				c.Post(func() {
					if alive {
						blocked = false
					}
				})
			} else {
				blocked = false
			}
		}
	})
	return func() bool {
		if blocked {
			blocked = false
			return true
		}
		return false
	}
}

// verifyAnchorLiveForClose verifies synchronously at popup-commit time that
// anchor is mounted, enabled across all ancestors, shown, and not inert.
// Closing commits already return keyboard focus to the trigger, so focusing
// with PreventScroll performs an exact zero-frame SDK disabledIn/shown/inert
// check without side-effects when the commit succeeds.
func verifyAnchorLiveForClose(anchor ui.Element) bool {
	if !anchor.Valid() {
		return false
	}
	anchor.Focus(ui.FocusOptions{PreventScroll: true})
	return ui.Untrack(anchor.Focused)
}
