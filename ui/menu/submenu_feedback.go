package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// Only mounted child panels observe placement. The native popup can flip
// independently of text direction, including after a resize.
func trackSubmenuSide(item, panel ui.Element, side *ui.Signal[ui.Side]) {
	ui.AfterFrame(func() {
		parent, child := item.Bounds(), panel.Bounds()
		if parent.W <= 0 || child.W <= 0 {
			return
		}
		// Equal centers leave the reading direction in charge.
		var next ui.Side
		if dx := child.Center().X - parent.Center().X; dx < 0 {
			next = ui.SideLeft
		} else if dx > 0 {
			next = ui.SideRight
		}
		side.Set(next)
	})
	ui.OnCleanup(func() { side.Set(0) })
}

// A single-level dismissal returns to its opener. Tab and activation
// close the whole chain. Let native handlers decide whether and where
// focus moves before restoring keyboard visibility.
func showMenuReturnFocus(c *ui.Context, panel, opener, trigger ui.Element) {
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		if ev.Mods&^ui.Shift != 0 {
			return
		}
		// Space activates on release, which can be many frames later.
		var target ui.Element
		switch {
		case ev.Kind == ui.InputKeyUp && ev.Key == ui.KeySpace,
			ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyTab || ev.Key == ui.KeyEnter):
			target = trigger
		case ev.Kind == ui.InputKeyDown && (ev.Key == ui.KeyEscape || ev.Key == ui.KeyLeft || ev.Key == ui.KeyRight):
			target = opener
		default:
			return
		}
		reveal := func() {
			if !panel.Valid() && target.Valid() && target.Focused() && !target.FocusVisible() {
				target.Focus(ui.FocusOptions{FocusVisible: true, PreventScroll: true})
			}
		}
		c.Post(func() {
			// Cleanup-time focus restoration can run in a later Post; wait one
			// turn when nothing holds focus yet.
			if !panel.Valid() && target.Valid() && !target.Focused() && !c.FocusInOverlay() && !c.Root().FocusWithin() {
				c.Post(reveal)
				return
			}
			reveal()
		})
	})
}
