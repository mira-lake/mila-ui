package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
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

type menuAppearance struct {
	adopted *theme.Appearance
	tokens  theme.Tokens
}

func resolveMenuAppearance(c *ui.Context, appearances ...*theme.Appearance) menuAppearance {
	if len(appearances) > 0 {
		if a := appearances[0]; a != nil && overlay.MatchTheme(c.Theme(), a.Theme) == overlay.WindowTheme {
			return menuAppearance{adopted: a, tokens: theme.TokensForAppearance(a)}
		}
	}
	return menuAppearance{tokens: theme.TokensFor(c.Theme())}
}

// StyleMenuPanel styles a native MenuBase or ContextMenuBase panel. In narrow
// windows each level uses at most half the available width, leaving room for a
// submenu on either side. Short menus fit content with a 120 DIP minimum and a
// 280 DIP cap. Call AttachTo before StyleMenuPanel when requesting an explicit
// side so the attachment gap follows the requested anchors across native flips.
// MyGo owns positioning, scrolling, keys and focus. The first appearance is
// used only when its Theme matches c.Theme().
func StyleMenuPanel(c *ui.Context, panel ui.Element, appearance ...*theme.Appearance) ui.Element {
	a := resolveMenuAppearance(c, appearance...)
	return a.stylePanel(c, panel)
}

func (a *menuAppearance) stylePanel(c *ui.Context, panel ui.Element) ui.Element {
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
	tok := &a.tokens
	menuRadius := theme.RadiusPanel
	tok.ApplyFloatingMaterial(panel, a.adopted)
	panel.MinWidth(min(120, limit)).MaxWidth(limit).Padding(6).Radius(menuRadius)
	if tok.Mode == theme.AppearanceBlack {
		spec := tok.OLEDCornerSpec(true, theme.CornerBracketRest)
		panel.Border(theme.BorderWidthBase, spec.MidBorder).DrawOver(func(p *ui.Painter, r ui.Rect) {
			if panel.Valid() {
				mem.placedAt, mem.placedSelf = panel.AttachedAnchors()
				mem.hasPlaced = true
			}
			theme.PaintCornerBrackets(p, r, menuRadius, spec)
		})
	} else {
		panel.Border(theme.BorderWidthBase, tok.Border.Floating).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
			if panel.Valid() {
				mem.placedAt, mem.placedSelf = panel.AttachedAnchors()
				mem.hasPlaced = true
			}
		})
	}
	return panel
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
	tok := theme.TokensFor(c.Theme())
	styleMenuItem(c, item, tok, false)
	return item
}

func styleMenuItem(c *ui.Context, item ui.Element, tok theme.Tokens, selected bool) ui.Color {
	radius := c.Theme().Radius
	item.Padding(8, 10).Radius(radius).MinWidth(0)
	disabled := item.IsDisabled()
	highlighted := item.Highlighted() && !disabled
	pressed := item.Pressed() && !disabled
	item.TextColor(tok.Text.Primary)
	if tok.Mode == theme.AppearanceBlack {
		item.Background(tok.Surface.Canvas)
		if pressed || highlighted {
			edge := tok.Border.Strong
			if pressed {
				edge = tok.Selection.Border
			}
			item.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, radius, 1) })
		}
		return tok.Surface.Canvas
	}
	fill := tok.InteractiveSurface(selected, highlighted, pressed)
	item.Background(fill)
	if selected {
		return theme.Composite(fill, tok.Surface.Overlay)
	}
	item.Border(0, ui.Transparent)
	if highlighted || pressed {
		return theme.Composite(fill, tok.Surface.Overlay)
	}
	return tok.Surface.Overlay
}

func styleBlackMenuTrigger(c *ui.Context, trigger ui.Element, variant button.Variant, open bool) {
	tok := theme.TokensFor(c.Theme())
	if tok.Mode != theme.AppearanceBlack || (variant != button.Neutral && variant != button.Quiet) {
		return
	}
	trigger.Background(ui.Transparent).FocusRing(false)
	if trigger.IsDisabled() {
		return
	}
	switch {
	case open || trigger.Pressed() || trigger.FocusVisible():
		trigger.BorderColor(tok.Focus.Ring)
	case trigger.Hovered():
		trigger.BorderColor(tok.Border.Strong)
	}
}
