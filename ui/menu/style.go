package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type menuPanelAnchorMemory struct {
	set                  bool
	askedAt, askedSelf   ui.Anchor
	placedAt, placedSelf ui.Anchor
	hasPlaced            bool
}

func menuAnchorAxis(at, self ui.Anchor) uint8 {
	switch {
	case (at == ui.AnchorBottomStart || at == ui.AnchorBottomEnd) && (self == ui.AnchorTopStart || self == ui.AnchorTopEnd),
		(at == ui.AnchorTopStart || at == ui.AnchorTopEnd) && (self == ui.AnchorBottomStart || self == ui.AnchorBottomEnd):
		return 1
	case (at == ui.AnchorTopEnd && self == ui.AnchorTopStart) || (at == ui.AnchorTopStart && self == ui.AnchorTopEnd):
		return 2
	default:
		return 0
	}
}

// StyleMenuPanel styles a native MenuBase or ContextMenuBase panel. In narrow
// windows each level uses at most half the available width, leaving room for a
// submenu on either side. Short menus fit content with a 120 DIP minimum and a
// 280 DIP cap. Call AttachTo before StyleMenuPanel when requesting an explicit
// side so the attachment gap follows the requested anchors across native flips.
// MyGo owns positioning, scrolling, keys and focus.
func StyleMenuPanel(c *ui.Context, panel ui.Element, appearance ...*theme.Appearance) ui.Element {
	w, _ := c.Size()
	limit := max(float32(0), min(280, (w-48)/2))
	at, self := panel.AttachedAnchors()
	// Native parts and callers request anchors on build; on subsequent frames
	// AttachedAnchors returns last frame's placed (possibly flipped) anchors
	// when the requested AttachTo did not change, or the new requested anchors
	// when AttachTo changed. Compare against last frame's post-layout placed
	// anchors so native flips keep their 4 DIP gap while explicit same-axis
	// placement changes update the gap immediately.
	mem := ui.Local(panel, "menu-panel-anchors", func() menuPanelAnchorMemory { return menuPanelAnchorMemory{} })
	axis := menuAnchorAxis(at, self)
	readbackMatchesPlaced := mem.hasPlaced && at == mem.placedAt && self == mem.placedSelf
	if !mem.set || axis == 0 || menuAnchorAxis(mem.askedAt, mem.askedSelf) != axis || !readbackMatchesPlaced {
		mem.askedAt, mem.askedSelf = at, self
		mem.set = axis != 0
		mem.hasPlaced = false
	} else {
		at, self = mem.askedAt, mem.askedSelf
	}
	menuPanelGap(panel, at, self)
	panel.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if panel.Valid() {
			mem.placedAt, mem.placedSelf = panel.AttachedAnchors()
			mem.hasPlaced = true
		}
	})
	return surface.StyleFloating(c, panel, appearance).MinWidth(min(120, limit)).MaxWidth(limit).
		Padding(6).Radius(theme.RadiusPanel+2).Border(1, theme.FloatingBorderColor(c.Theme()))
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
	if item.Highlighted() && !item.IsDisabled() {
		item.Background(theme.PopupHighlightColor(t)).TextColor(t.Text)
	}
	return item
}
