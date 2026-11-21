package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// facetRowChildren shares presentation while each native host owns its input.
func facetRowChildren(c *ui.Context, pal filterPalette, label, hint string, icon *ui.SVG, branch, checked, disabled bool) {
	t := c.Theme()
	activeBranch := branch && !disabled && hint != ""
	if icon != nil {
		ink := t.TextMuted
		switch {
		case checked:
			ink = t.Text
		case activeBranch:
			ink = pal.activeIconInk
		}
		ui.Icon(c, icon).Size(14, 14).TextColor(ink).Shrink(0).AccessHidden(true)
	}
	weight := 400
	if checked {
		weight = 500
	}
	ui.Text(c, label).FontSize(13).FontWeight(weight).Grow(1).MinWidth(0).SingleLine()
	if hint != "" {
		if activeBranch && !pal.black {
			ui.Box(c).Padding(1, 6).Radius(4).Background(pal.hintBg).Border(1, pal.hintBorder).Shrink(0).Children(func() {
				ui.Text(c, hint).FontSize(11.5).TextColor(pal.hintInk).MaxWidth(96).MinWidth(0).SingleLine()
			})
		} else {
			ui.Text(c, hint).FontSize(11.5).TextColor(t.TextMuted).MaxWidth(104).MinWidth(0).SingleLine()
		}
	}
	switch {
	case branch:
		chevron := icons.ChevronRight()
		if c.Direction() == ui.RightToLeft {
			chevron = icons.ChevronLeft()
		}
		ui.Icon(c, chevron).Size(12, 12).TextColor(t.TextMuted.Alpha(.72)).Shrink(0).AccessHidden(true)
	case checked:
		ui.Icon(c, icons.Check()).Size(14, 14).TextColor(pal.checkInk).Shrink(0).AccessHidden(true)
	default:
		ui.Box(c).Size(14, 14).Shrink(0)
	}
}
