package picker

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

// A disclosure or search confirmation can replace the row under a stationary
// pointer. Remember the displaced target for the next press only. Some hosts
// deliver two separate clicks without a native multi-click count.
type popupRowClick struct {
	point               ui.Point
	displaced, repeated string
}

func watchPopupRowClick(panel ui.Element) *popupRowClick {
	click := new(popupRowClick)
	moved := func(x, y float32) bool {
		x, y = panel.LocalToWindow(x, y)
		return overlay.PointerMoved(x, y, click.point.X, click.point.Y, 0.001)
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
			click.repeated = ""
			if click.displaced != "" && ev.Button == 0 && (ev.Clicks > 1 || !moved(ev.X, ev.Y)) {
				click.repeated = click.displaced
			}
			click.displaced = ""
		case ui.InputPointerUp:
			click.point.X, click.point.Y = panel.LocalToWindow(ev.X, ev.Y)
		case ui.InputKeyDown:
			*click = popupRowClick{}
		}
	})
	return click
}

func (click *popupRowClick) allows(id string) bool {
	return click.repeated == "" || click.repeated == id
}
