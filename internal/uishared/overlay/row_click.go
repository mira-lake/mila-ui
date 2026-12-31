package overlay

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

// RowClick protects a popup whose rows move after a click.
// A disclosure or search confirmation can replace the row under a stationary
// pointer. Remember the displaced target for the next press only. Some hosts
// deliver two separate clicks without a native multi-click count.
type RowClick struct {
	point               ui.Point
	displaced, repeated string
}

// WatchRowClick tracks primary presses for one mounted popup.
func WatchRowClick(panel ui.Element) *RowClick {
	click := new(RowClick)
	moved := func(x, y float32) bool {
		x, y = panel.LocalToWindow(x, y)
		return PointerMoved(x, y, click.point.X, click.point.Y, 0.001)
	}
	panel.OnPointerMove(func(x, y float32) {
		if click.displaced != "" && moved(x, y) {
			click.displaced = ""
		}
	})
	panel.OnScroll(func(ui.ScrollEvent) bool {
		click.displaced = ""
		return false
	})
	mount.ObserveInput(panel, func(ev ui.InputEvent) {
		switch ev.Kind {
		case ui.InputPointerDown:
			switch {
			case ev.Button != 0:
				click.repeated = ""
			case click.displaced != "" && (ev.Clicks > 1 || !moved(ev.X, ev.Y)):
				click.repeated = click.displaced
			case ev.Clicks <= 1:
				click.repeated = ""
			}
			click.displaced = ""
		case ui.InputPointerUp:
			click.point.X, click.point.Y = panel.LocalToWindow(ev.X, ev.Y)
		case ui.InputKeyDown:
			*click = RowClick{}
		}
	})
	return click
}

// Displace records the nonempty identity of an action that changed the rows.
func (click *RowClick) Displace(id string) {
	click.displaced = id
}

// Allows rejects a repeated press on a different target.
func (click *RowClick) Allows(id string) bool {
	return click.repeated == "" || click.repeated == id
}
