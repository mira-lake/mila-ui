package mount

import "github.com/egoist/mygo/ui"

// Blur clears focus from an enabled element or a descendant without disabling it.
func Blur(el ui.Element) {
	if !el.Valid() || !ui.Untrack(el.FocusWithin) {
		return
	}
	el.IgnoreInput(true)
	el.IgnoreInput(false)
}

// FocusedEnabled checks focus and the painted disabled state after pending changes.
func FocusedEnabled(focused ui.Element, probe ui.Reader[bool]) bool {
	ui.Flush()
	if probe != nil && probe.Peek() {
		return false
	}
	return focused.Valid() && ui.Untrack(focused.Focused)
}

// StopInputCaretOnCleanup cancels a native text input's pending caret blink
// when its owning scope cleans up.
func StopInputCaretOnCleanup(ed *ui.TextInputElement) {
	if ed == nil {
		return
	}
	c := ui.Current()
	ui.OnCleanup(func() {
		// A row can retire its nodes before cleanup. An editor removed
		// earlier can also have its slot reused by the focused input.
		if !ed.Valid() && c.FocusTakesText() {
			return
		}
		ed.ReadOnly(true)
	})
}

// StopAreaCaretOnCleanup cancels a native text area's pending caret blink
// when its owning scope cleans up.
func StopAreaCaretOnCleanup(ta *ui.TextAreaElement) {
	if ta == nil {
		return
	}
	c := ui.Current()
	ui.OnCleanup(func() {
		if !ta.Valid() && c.FocusTakesText() {
			return
		}
		ta.ReadOnly(true)
	})
}

// DisableOnBlur leaves the current keyboard target in place during a refresh.
// Callers still gate pointer actions while the target is unavailable.
func DisableOnBlur(el ui.Element, unavailable, refreshing func() bool) {
	el.AccessDisabled(unavailable).Disabled(func() bool {
		return unavailable() && !(el.FocusVisible() && refreshing())
	})
	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods&^ui.Shift != 0 || !el.Focused() || !ui.Untrack(unavailable) {
			return false
		}
		switch k.Key {
		case ui.KeyEnter, ui.KeySpace, ui.KeyHome, ui.KeyEnd:
			return k.Mods == 0
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
			return true
		}
		return false
	})
}
