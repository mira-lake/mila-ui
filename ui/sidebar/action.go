package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
)

// RowAction builds a quiet icon button that appears while its current-build
// row is hovered or keyboard-focused, or the button has focus.
// It retains its 28-DIP layout slot at rest without intercepting row presses.
// Use one primary RowAction per row. Tab enters it from the focused row;
// Shift+Tab returns to the row, preserving the tree's other navigation keys.
// Set a stable key before calling; attach the host's OnClick to the result.
func RowAction(c *ui.Context, row ui.Element, label string, icon *ui.SVG) ui.Element {
	action := button.IconButton(c, label, icon, button.Style{Variant: button.Quiet, Size: button.Small})
	return StyleRowAction(row, action, false)
}

// StyleRowAction applies RowAction's hover reveal and keyboard navigation to an
// existing current-build action. Keep its layout slot allocated at rest.
// Set active while feedback or an undo window must remain visible after hover.
// The supplied control owns activation; do not add an OnClick to an UndoButton.
func StyleRowAction(row, action ui.Element, active bool) ui.Element {
	visible := active || row.Hovered() || row.FocusVisible() || action.Focused() || (row.FocusWithin() && !row.Focused())
	action.IgnoreInput(!visible)
	if !visible {
		action.Opacity(0)
	}
	if row.Focused() && action.Valid() && !action.IsDisabled() {
		row.OnShortcut(0, ui.KeyTab, func() { action.IgnoreInput(false).Focus() })
	}
	action.OnShortcut(ui.Shift, ui.KeyTab, func() { row.Focus() })
	return action
}
