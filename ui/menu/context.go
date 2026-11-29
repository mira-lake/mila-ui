package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// ContextMenuOptions describes the shared menu beside an existing target. Native
// context placement follows the pointer, or the target for keyboard entry;
// there is no hover trigger or requested side. Disabled suppresses the menu
// without disabling the target's other interactions.
type ContextMenuOptions struct {
	Label, Title, Detail string
	HeaderIcon           *ui.SVG
	Width, MaxHeight     float32
	Disabled             bool
	// Appearance supplies menu colors and material only when Appearance.Theme == c.Theme().
	Appearance *theme.Appearance
	OnAction   func(string)
}

// ContextMenu attaches the shared action menu to a current-build target. Right
// click, the platform context-menu key and Shift+F10 open it natively. Opening
// does not invoke an action or change host selection. Make the target focusable
// for keyboard entry, and key the target/menu to the original object/window.
// The host retains open and any check values; it owns commands and execution.
func ContextMenu(c *ui.Context, target ui.Element, open *bool, groups []MenuGroup, o ContextMenuOptions) {
	// The target can outlive this attachment. Keep teardown on a separate
	// layout-free element owned by the menu call.
	binding := ui.Box(c).Hidden(true)
	mount.Bind(c, binding, menuMountKey{}, open, closeMenu)
	if open == nil {
		return
	}
	targetID := target.ID()
	previous := ui.Local(binding, "target", func() uint64 { return targetID })
	if *previous != targetID {
		*open = false
		*previous = targetID
	}
	if c.WindowHidden() || o.Disabled || menuAnchorUnavailable(target) {
		*open = false
		return
	}
	m := ui.ContextMenuBase(c, target, open)
	BuildPopup(c, m, groups, Options{
		Label: o.Label, Title: o.Title, Detail: o.Detail, HeaderIcon: o.HeaderIcon,
		Width: o.Width, MaxHeight: o.MaxHeight, Appearance: o.Appearance, OnAction: o.OnAction,
	}, false)
}
