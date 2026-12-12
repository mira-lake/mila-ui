package mount

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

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

// KeepFocusWhileDisabled intercepts clicks over disabled content without taking focus.
func KeepFocusWhileDisabled(dis ui.Reader[bool]) {
	if readers.IsNil(dis) {
		return
	}
	ui.Box().
		Style(paintutil.CanvasStyle).
		PassThrough(func() bool { return !dis.Get() }).
		OnClick(func() {}).
		KeepFocus().
		AccessHidden(true).
		DimDisabled(false)
}
