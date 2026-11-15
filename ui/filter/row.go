package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

// facetRowChildren shares presentation while each native host owns its input.
func facetRowChildren(c *ui.Context, label, hint string, icon *ui.SVG, branch, checked bool) {
	if icon != nil {
		ui.Icon(c, icon).Size(14, 14).TextColor(c.Theme().TextMuted).AccessHidden(true)
	}
	ui.Text(c, label).FontSize(13).Grow(1).MinWidth(0).SingleLine()
	if hint != "" {
		ui.Text(c, hint).FontSize(12).TextColor(c.Theme().TextMuted).MaxWidth(104).MinWidth(0).SingleLine()
	}
	switch {
	case branch:
		ui.Icon(c, icons.ChevronRight()).Size(14, 14).TextColor(c.Theme().TextMuted).AccessHidden(true)
	case checked:
		ui.Icon(c, icons.Check()).Size(14, 14).TextColor(c.Theme().Text).AccessHidden(true)
	default:
		ui.Box(c).Size(14, 14)
	}
}
