package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

func toUIPlacement(p Placement, rtl bool, offset, edgeMargin float32) ui.Placement {
	switch p {
	case MenuBelowEnd:
		return ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: offset, EdgeMargin: edgeMargin}
	case MenuAboveStart:
		return ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: offset, EdgeMargin: edgeMargin}
	case MenuAboveEnd:
		return ui.Placement{Side: ui.SideTop, Align: s.End, Offset: offset, EdgeMargin: edgeMargin}
	case MenuAfter:
		side := ui.SideRight
		if rtl {
			side = ui.SideLeft
		}
		return ui.Placement{Side: side, Align: s.Start, Offset: offset, EdgeMargin: edgeMargin}
	case MenuBefore:
		side := ui.SideLeft
		if rtl {
			side = ui.SideRight
		}
		return ui.Placement{Side: side, Align: s.Start, Offset: offset, EdgeMargin: edgeMargin}
	default:
		return ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: offset, EdgeMargin: edgeMargin}
	}
}

func itemStylePalette(tok *theme.Tokens) menucore.ItemStylePalette[s.Color] {
	return menucore.ItemStylePalette[s.Color]{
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

func entryVisualPalette(tok *theme.Tokens) menucore.EntryVisualPalette[s.Color] {
	return menucore.EntryVisualPalette[s.Color]{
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

// StyleMenuPanel styles a native MenuBase or ContextMenuBase panel. In narrow
// windows each level uses at most half the available width, leaving room for a
// submenu on either side. Short menus fit content with a 120 DIP minimum and a
// 280 DIP cap. MyGo owns positioning, scrolling, keys, and focus.
func StyleMenuPanel(panel ui.Element) ui.Element {
	if !panel.Valid() {
		return panel
	}
	c := ui.Current()
	probe := attachHostProbe(panel, false, nil)
	tokens := probe.Tokens()
	return stylePanel(c, panel, tokens)
}

func stylePanel(c *ui.Context, panel ui.Element, tokens ui.Reader[*theme.Tokens]) ui.Element {
	panel.FocusRing(false)
	sizeReader := c.Size()
	panel.MaterialFunc(func() ui.Material {
		return tokens.Get().FloatingMaterial()
	})
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		minW, maxW := menucore.StylePanelWidthLimits(sizeReader.Get().Width)
		return s.Of(
			tok.FloatingStyle(),
			s.MinWidth(minW),
			s.MaxWidth(maxW),
			s.Padding(6),
			s.Overflow(s.Scroll),
		)
	}))
	return panel
}

// StyleMenuItem styles an item created by native menu parts without altering
// caller-owned Disabled state. Label supplies its accessible name and typeahead
// text even when visible content is truncated.
func StyleMenuItem(item ui.Element) ui.Element {
	if !item.Valid() {
		return item
	}
	probe := attachHostProbe(item, true, nil)
	tokens := probe.Tokens()
	pressedSig := trackItemPressed(item)
	styleMenuItemReactive(item, tokens, probe.Disabled(), pressedSig, nil, nil)
	return item
}

func trackItemPressed(item ui.Element) *ui.Signal[bool] {
	pressedSig := ui.NewSignal(false).OwnedWrite()
	if !item.Valid() {
		return pressedSig
	}
	alive := true
	ui.OnCleanup(func() { alive = false })
	item.ObserveInput(func(ev ui.InputEvent) {
		if !alive {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 {
				pressedSig.Set(true)
			}
		case ui.InputPointerUp:
			if ev.Canceled || ev.Button == 0 {
				pressedSig.Set(false)
			}
		}
	})
	return pressedSig
}

func styleMenuItemReactive(
	item ui.Element,
	tokens ui.Reader[*theme.Tokens],
	disabled ui.Reader[bool],
	pressed ui.Reader[bool],
	selected ui.Reader[bool],
	extraStyle func(tok *theme.Tokens, res menucore.ItemStyleResult[s.Color]) s.Attr,
) {
	item.DimDisabled(false)
	item.FocusRing(false)
	var strokeOverlay ui.Element
	_ = tryMountChild(item, func() {
		strokeOverlay = ui.Box().
			Style(paintutil.CanvasStyle).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
	})

	type itemDrawSnap struct {
		drawStroke bool
		edge       s.Color
		radius     float32
	}
	var drawSnap itemDrawSnap

	if strokeOverlay.Valid() {
		strokeOverlay.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			if !drawSnap.drawStroke || r.W <= 0 || r.H <= 0 {
				return
			}
			edge := resolveColorWithTheme(pt.Theme(), tokens.Peek(), drawSnap.edge)
			pt.Border(r, edge, theme.BorderWidthBase, drawSnap.radius)
		})
	}

	item.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		pal := itemStylePalette(tok)
		dis := readers.Flag(disabled)
		sel := readers.Flag(selected) && !dis
		hi := item.Focused() && !dis
		pr := readers.Flag(pressed) && !dis
		res := menucore.ResolveItemStyle(&uiColorOps, &pal, sel, hi, pr, dis)

		nextSnap := itemDrawSnap{drawStroke: res.DrawStroke, edge: res.StrokeEdge, radius: tok.Radius.Control}
		if nextSnap != drawSnap {
			drawSnap = nextSnap
			if strokeOverlay.Valid() {
				strokeOverlay.Repaint()
			}
		}

		attrs := []s.Attr{
			s.Padding(8, 10),
			s.Radius(tok.Radius.Control),
			s.MinWidth(0),
			s.Background(res.Fill),
			s.TextColor(res.TextColor),
		}
		if res.ClearBorder {
			attrs = append(attrs, s.BorderWidth(0), s.BorderColor(s.Transparent))
		}
		if extraStyle != nil {
			if ex := extraStyle(tok, res); ex != (s.Attr{}) {
				attrs = append(attrs, ex)
			}
		}
		return s.Of(attrs...)
	}))
}

func styleBlackMenuTrigger(trigger ui.Element, tokens ui.Reader[*theme.Tokens], readVariant func() button.Variant, open ui.Reader[bool], disabled ui.Reader[bool]) {
	if !trigger.Valid() {
		return
	}
	pressedSig := trackItemPressed(trigger)
	hoveredSig := ui.NewSignal(false).OwnedWrite()
	alive := true
	ui.OnCleanup(func() { alive = false })
	trigger.OnHover(func(in bool) {
		if alive {
			hoveredSig.Set(in)
		}
	})

	ui.Watch(func() bool {
		tok := tokens.Get()
		v := readVariant()
		return tok.Traits.StrokeElevation && (v == button.Neutral || v == button.Quiet)
	}, func(oled, prev bool) {
		if trigger.Valid() && oled {
			trigger.FocusRing(false)
		} else if trigger.Valid() && prev && !oled {
			trigger.FocusRing(true)
		}
	})

	trigger.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		v := readVariant()
		isNeutralOrQuiet := v == button.Neutral || v == button.Quiet
		dis := readers.Flag(disabled)
		activeOrFocus := readers.Flag(open) || pressedSig.Get() || trigger.FocusVisible()
		border, applyBorder, clearFace := menucore.ResolveOLEDTriggerBorder(
			tok.Traits.StrokeElevation,
			isNeutralOrQuiet,
			dis,
			activeOrFocus,
			hoveredSig.Get(),
			tok.Focus.Ring,
			tok.Border.Strong,
		)
		if !clearFace {
			return s.Attr{}
		}
		if applyBorder {
			return s.Of(s.Background(s.Transparent), s.BorderColor(border))
		}
		return s.Background(s.Transparent)
	}))
}
