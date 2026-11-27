package pathpicker

import "github.com/egoist/mygo/ui"

// clipped distinguishes an offscreen picker control from a new control
// whose first layout has yet to commit.
func clipped(e ui.Element) bool {
	return !e.InView() && e.LayoutBounds().H > 0
}

// A keyboard-focused button can receive activation after it scrolls away.
// Native click delivery checks the final inherited disabled state.
func onVisibleClick(button ui.Element, action func()) {
	if !clipped(button) {
		button.OnClick(action)
	}
}
