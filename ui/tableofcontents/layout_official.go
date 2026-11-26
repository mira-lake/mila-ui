//go:build !mila_enhanced

package tableofcontents

import "github.com/egoist/mygo/ui"

func measuredLane(_ *ui.Context, column ui.Element, measure func(), draw func(*ui.Painter, ui.Rect)) {
	column.DrawOver(func(p *ui.Painter, box ui.Rect) {
		// The first paint follows this build's committed layout. Pure repaints
		// and exit transitions can keep drawing the same projection.
		if measure != nil {
			measure()
			measure = nil
		}
		draw(p, box)
	})
}
