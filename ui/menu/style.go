package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StyleMenuPanel styles a native MenuBase or ContextMenuBase panel. In narrow
// windows each level uses at most half the available width, leaving room for a
// submenu on either side. Short menus fit content with a 120 DIP minimum and a
// 280 DIP cap. MyGo owns positioning, scrolling, keys and focus.
func StyleMenuPanel(c *ui.Context, panel ui.Element, appearance ...*theme.Appearance) ui.Element {
	w, _ := c.Size()
	limit := max(float32(0), min(280, (w-48)/2))
	at, self := panel.AttachedAnchors()
	// Native parts ask below for roots and after for submenus. Readback may
	// report last frame's flip; margins must follow the requested anchors so
	// native attachment carries the same gap when it flips again.
	if (at == ui.AnchorTopStart || at == ui.AnchorTopEnd) && (self == ui.AnchorBottomStart || self == ui.AnchorBottomEnd) {
		at, self = ui.AnchorBottomStart, ui.AnchorTopStart
	} else if at == ui.AnchorTopStart && self == ui.AnchorTopEnd {
		at, self = ui.AnchorTopEnd, ui.AnchorTopStart
	}
	menuPanelGap(panel, at, self)
	return surface.StyleFloating(c, panel, appearance).MinWidth(min(120, limit)).MaxWidth(limit).
		Padding(6).Radius(theme.RadiusPanel+2).Border(1, c.Theme().Border.Alpha(.65))
}

func menuPanelGap(panel ui.Element, at, self ui.Anchor) {
	panel.Margin(0)
	switch {
	case (at == ui.AnchorBottomStart || at == ui.AnchorBottomEnd) && (self == ui.AnchorTopStart || self == ui.AnchorTopEnd):
		panel.Margin(4, 0, 0, 0)
	case (at == ui.AnchorTopStart || at == ui.AnchorTopEnd) && (self == ui.AnchorBottomStart || self == ui.AnchorBottomEnd):
		panel.Margin(0, 0, 4, 0)
	case at == ui.AnchorTopEnd && self == ui.AnchorTopStart:
		panel.MarginStart(4)
	case at == ui.AnchorTopStart && self == ui.AnchorTopEnd:
		panel.MarginEnd(4)
	}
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
