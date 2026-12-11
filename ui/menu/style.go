package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var uiColorOps = menucore.ColorOps[ui.Color]{
	Alpha:         func(c ui.Color) uint8 { return c.A },
	Mix:           ui.Color.Mix,
	Composite:     theme.Composite,
	Luminance:     theme.RelativeLuminance,
	ContrastRatio: theme.ContrastRatio,
	ContrastPole:  theme.ContrastPole,
	FitInk:        paintutil.FitInk,
	Transparent:   ui.Transparent,
}

func toCoreRect(r ui.Rect) menucore.Rect {
	return menucore.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func toCorePlacement(p Placement) menucore.Placement {
	switch p {
	case MenuBelowEnd:
		return menucore.PlacementBelowEnd
	case MenuAboveStart:
		return menucore.PlacementAboveStart
	case MenuAboveEnd:
		return menucore.PlacementAboveEnd
	case MenuAfter:
		return menucore.PlacementAfter
	case MenuBefore:
		return menucore.PlacementBefore
	default:
		return menucore.PlacementBelowStart
	}
}

func toCoreControl(c MenuControl) menucore.Control {
	switch c {
	case MenuControlSwitch:
		return menucore.ControlSwitch
	case MenuControlCheckbox:
		return menucore.ControlCheckbox
	case MenuControlVisibility:
		return menucore.ControlVisibility
	default:
		return menucore.ControlDefault
	}
}

func toCoreTrailingMode(m TrailingIconMode) menucore.TrailingIconMode {
	switch m {
	case TrailingIconHoverOnly:
		return menucore.TrailingHoverOnly
	case TrailingIconOff:
		return menucore.TrailingOff
	default:
		return menucore.TrailingWatermark
	}
}

func toCoreAnchor(a ui.Anchor) menucore.Anchor {
	switch a {
	case ui.AnchorBottomStart:
		return menucore.AnchorBottomStart
	case ui.AnchorBottomEnd:
		return menucore.AnchorBottomEnd
	case ui.AnchorTopStart:
		return menucore.AnchorTopStart
	case ui.AnchorTopEnd:
		return menucore.AnchorTopEnd
	case ui.AnchorStart:
		return menucore.AnchorStart
	case ui.AnchorEnd:
		return menucore.AnchorEnd
	default:
		return menucore.AnchorNone
	}
}

func fromCoreAnchor(a menucore.Anchor) ui.Anchor {
	switch a {
	case menucore.AnchorBottomStart:
		return ui.AnchorBottomStart
	case menucore.AnchorBottomEnd:
		return ui.AnchorBottomEnd
	case menucore.AnchorTopStart:
		return ui.AnchorTopStart
	case menucore.AnchorTopEnd:
		return ui.AnchorTopEnd
	case menucore.AnchorStart:
		return ui.AnchorStart
	case menucore.AnchorEnd:
		return ui.AnchorEnd
	default:
		return ui.AnchorTopStart
	}
}

func toCoreNavKey(k ui.Key) menucore.NavKey {
	switch k {
	case ui.KeyUp:
		return menucore.KeyUp
	case ui.KeyDown:
		return menucore.KeyDown
	case ui.KeyLeft:
		return menucore.KeyLeft
	case ui.KeyRight:
		return menucore.KeyRight
	case ui.KeyHome:
		return menucore.KeyHome
	case ui.KeyEnd:
		return menucore.KeyEnd
	case ui.KeyEnter:
		return menucore.KeyEnter
	case ui.KeySpace:
		return menucore.KeySpace
	case ui.KeyTab:
		return menucore.KeyTab
	case ui.KeyEscape:
		return menucore.KeyEscape
	default:
		if (k >= ui.KeyA && k <= ui.KeyZ) || (k >= ui.Key0 && k <= ui.Key9) {
			return menucore.KeyAlnum
		}
		return menucore.KeyOther
	}
}

func itemStylePalette(tok *theme.Tokens) menucore.ItemStylePalette[ui.Color] {
	return menucore.ItemStylePalette[ui.Color]{
		SurfaceCanvas:      tok.Surface.Canvas,
		SurfaceOverlay:     tok.Surface.Overlay,
		SurfaceHover:       tok.Surface.Hover,
		SurfacePressed:     tok.Surface.Pressed,
		SelectionSurface:   tok.Selection.Surface,
		SelectionHover:     tok.Selection.SurfaceHover,
		SelectionPressed:   tok.Selection.SurfacePressed,
		SelectionBorder:    tok.Selection.Border,
		BorderStrong:       tok.Border.Strong,
		TextPrimary:        tok.Text.Primary,
		TextMuted:          tok.Text.Muted,
		DisabledText:       tok.Disabled.Text,
		DisabledIcon:       tok.Disabled.Icon,
		StrokeElevation:    tok.Traits.StrokeElevation,
		FlatRestingSurface: tok.Traits.FlatRestingSurfaces,
	}
}

func entryVisualPalette(tok *theme.Tokens) menucore.EntryVisualPalette[ui.Color] {
	return menucore.EntryVisualPalette[ui.Color]{
		ItemStylePalette:         itemStylePalette(tok),
		TextSecondary:            tok.Text.Secondary,
		ActionDangerText:         tok.Action.DangerText,
		ActionDangerSurfaceHover: tok.Action.DangerSurfaceHover,
		StatusDangerSurfaceHover: tok.Status.Danger.SurfaceHover,
		StatusDangerMark:         tok.Status.Danger.Mark,
		StatusDangerOnFill:       tok.Status.Danger.OnFill,
		StatusNeutralOnFill:      tok.Status.Neutral.OnFill,
		StatusInfoText:           tok.Status.Info.Text,
		SelectionText:            tok.Selection.Text,
		SelectionMark:            tok.Selection.Mark,
		SurfaceInset:             tok.Surface.Inset,
	}
}

func applyMenuMargins(panel ui.Element, m menucore.Margins) {
	panel.Margin(0)
	if m.Top != 0 || m.Right != 0 || m.Bottom != 0 || m.Left != 0 {
		panel.Margin(m.Top, m.Right, m.Bottom, m.Left)
	}
	if m.Start != 0 {
		panel.MarginStart(m.Start)
	}
	if m.End != 0 {
		panel.MarginEnd(m.End)
	}
}

// StyleMenuPanel styles a native MenuBase or ContextMenuBase panel. In narrow
// windows each level uses at most half the available width, leaving room for a
// submenu on either side. Short menus fit content with a 120 DIP minimum and a
// 280 DIP cap. Call AttachTo before StyleMenuPanel when requesting an explicit
// side so the attachment gap follows the requested anchors across native flips.
// MyGo owns positioning, scrolling, keys and focus.
func StyleMenuPanel(c *ui.Context, panel ui.Element) ui.Element {
	tok := theme.TokensOf(c)
	return stylePanel(c, panel, &tok)
}

func stylePanel(c *ui.Context, panel ui.Element, tok *theme.Tokens) ui.Element {
	w, _ := c.Size()
	minW, maxW := menucore.StylePanelWidthLimits(w)
	at, self := panel.AttachedAnchors()
	mem := ui.Local(panel, "menu-panel-anchors", func() menucore.AnchorMemory { return menucore.AnchorMemory{} })
	resolvedAt, resolvedSelf := mem.Resolve(toCoreAnchor(at), toCoreAnchor(self))
	applyMenuMargins(panel, menucore.PanelGap(resolvedAt, resolvedSelf))
	tok.ApplyFloating(panel)
	panel.MinWidth(minW).MaxWidth(maxW).Padding(6)
	panel.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if panel.Valid() {
			pAt, pSelf := panel.AttachedAnchors()
			mem.RecordPlaced(toCoreAnchor(pAt), toCoreAnchor(pSelf))
		}
	})
	return panel
}

// StyleMenuItem styles an item created by native menu parts. Label supplies its
// accessible name and typeahead text even when visible content is truncated.
func StyleMenuItem(c *ui.Context, item ui.Element) ui.Element {
	tok := theme.TokensOf(c)
	p := itemStylePalette(&tok)
	styleMenuItem(item, &p, tok.Radius.Control, false)
	return item
}

func styleMenuItem(item ui.Element, p *menucore.ItemStylePalette[ui.Color], radius float32, selected bool) menucore.ItemStyleResult[ui.Color] {
	item.Padding(8, 10).Radius(radius).MinWidth(0)
	disabled := item.IsDisabled()
	res := menucore.ResolveItemStyle(&uiColorOps, p, selected, item.Highlighted(), item.Pressed(), disabled)
	item.Background(res.Fill)
	if res.DrawStroke {
		edge := res.StrokeEdge
		item.DrawOver(func(pt *ui.Painter, r ui.Rect) { pt.Stroke(r, edge, radius, 1) })
	}
	if res.ClearBorder {
		item.Border(0, ui.Transparent)
	}
	if disabled {
		item.DimDisabled(false).TextColor(res.TextColor)
	} else {
		item.TextColor(res.TextColor)
	}
	return res
}

func styleBlackMenuTrigger(c *ui.Context, trigger ui.Element, variant button.Variant, open bool) {
	tok := theme.TokensOf(c)
	isNeutralOrQuiet := variant == button.Neutral || variant == button.Quiet
	activeOrFocus := open || trigger.Pressed() || trigger.FocusVisible()
	border, applyBorder, clearFace := menucore.ResolveOLEDTriggerBorder(
		tok.Traits.StrokeElevation,
		isNeutralOrQuiet,
		trigger.IsDisabled(),
		activeOrFocus,
		trigger.Hovered(),
		tok.Focus.Ring,
		tok.Border.Strong,
	)
	if !clearFace {
		return
	}
	trigger.Background(ui.Transparent).FocusRing(false)
	if applyBorder {
		trigger.BorderColor(border)
	}
}
