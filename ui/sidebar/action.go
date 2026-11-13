package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)

// RowAction builds a quiet icon button that appears while its current-build
// row is hovered or keyboard-focused, or the button has visible keyboard focus.
// It retains its 28-DIP layout slot at rest without intercepting row presses.
// Use one primary RowAction per row. Tab enters it from the focused row;
// Shift+Tab returns to the row, preserving the tree's other navigation keys.
// Set a stable key before calling; attach the host's OnClick to the result.
func RowAction(c *ui.Context, row ui.Element, label string, icon *ui.SVG) ui.Element {
	action := button.IconButton(c, label, icon, button.ButtonStyle{Variant: button.Quiet, Size: button.Small})
	visible := row.Hovered() || row.FocusVisible() || action.FocusVisible()
	action.IgnoreInput(!visible)
	if !visible {
		action.Opacity(0)
	}
	if row.Focused() {
		row.OnShortcut(0, ui.KeyTab, func() { action.Focus() })
	}
	action.OnShortcut(ui.Shift, ui.KeyTab, func() { row.Focus() })
	return action
}
