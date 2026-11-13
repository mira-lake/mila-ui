package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StyleMenuPanel styles a native MenuBase or ContextMenuBase panel. In narrow
// windows each level uses at most half the available width, leaving room for a
// submenu on either side. MyGo owns positioning, scrolling, keys and focus.
func StyleMenuPanel(c *ui.Context, panel ui.Element, appearance ...*theme.Appearance) ui.Element {
	w, _ := c.Size()
	return surface.StyleFloating(c, panel, appearance).Width(min(280, (w-48)/2)).Padding(4).Radius(c.Theme().Radius+2).Border(1, c.Theme().Border)
}

// StyleMenuItem styles an item created by native menu parts. Label supplies its
// accessible name and typeahead text even when visible content is truncated.
func StyleMenuItem(c *ui.Context, item ui.Element) ui.Element {
	t := c.Theme()
	item.Padding(8, 10).Radius(t.Radius).MinWidth(0)
	if item.Highlighted() {
		item.Background(t.Accent).TextColor(t.AccentText)
	}
	return item
}
