//go:build mila_enhanced

package tableofcontents

import "github.com/egoist/mygo/ui"

func measuredLane(c *ui.Context, column ui.Element, measure func(), draw func(*ui.Painter, ui.Rect)) {
	ui.AfterLayout(c, measure)
	column.DrawOver(draw)
}
