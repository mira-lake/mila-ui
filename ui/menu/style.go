package menu

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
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
	case BelowEnd:
		return menucore.PlacementBelowEnd
	case AboveStart:
		return menucore.PlacementAboveStart
	case AboveEnd:
		return menucore.PlacementAboveEnd
	case After:
		return menucore.PlacementAfter
	case Before:
		return menucore.PlacementBefore
	default:
		return menucore.PlacementBelowStart
	}
}

func toCoreControl(c MenuControl) menucore.Control {
	switch c {
	case ControlSwitch:
		return menucore.ControlSwitch
	case ControlCheckbox:
		return menucore.ControlCheckbox
	case ControlVisibility:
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
	case BelowEnd:
		return ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: offset, EdgeMargin: edgeMargin}
	case AboveStart:
		return ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: offset, EdgeMargin: edgeMargin}
	case AboveEnd:
		return ui.Placement{Side: ui.SideTop, Align: s.End, Offset: offset, EdgeMargin: edgeMargin}
	case After:
		side := ui.SideRight
		if rtl {
			side = ui.SideLeft
		}
		return ui.Placement{Side: side, Align: s.Start, Offset: offset, EdgeMargin: edgeMargin}
	case Before:
		side := ui.SideLeft
		if rtl {
			side = ui.SideRight
		}
		return ui.Placement{Side: side, Align: s.Start, Offset: offset, EdgeMargin: edgeMargin}
	default:
		return ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: offset, EdgeMargin: edgeMargin}
	}
}

func itemStylePalette(tok *theme.Tokens) menucore.ItemStylePalette {
	return menucore.ItemStylePalette{
		SurfaceCanvas:      toRGBA8(tok.Surface.Canvas),
		SurfaceOverlay:     toRGBA8(tok.Surface.Overlay),
		SurfaceHover:       toRGBA8(tok.Surface.Hover),
		SurfacePressed:     toRGBA8(tok.Surface.Pressed),
		SelectionSurface:   toRGBA8(tok.Selection.Surface),
		SelectionHover:     toRGBA8(tok.Selection.SurfaceHover),
		SelectionPressed:   toRGBA8(tok.Selection.SurfacePressed),
		SelectionBorder:    toRGBA8(tok.Selection.Border),
		BorderStrong:       toRGBA8(tok.Border.Strong),
		TextPrimary:        toRGBA8(tok.Text.Primary),
		TextMuted:          toRGBA8(tok.Text.Muted),
		DisabledText:       toRGBA8(tok.Disabled.Text),
		DisabledIcon:       toRGBA8(tok.Disabled.Icon),
		StrokeElevation:    tok.Traits.StrokeElevation,
		FlatRestingSurface: tok.Traits.FlatRestingSurfaces,
	}
}

func entryVisualPalette(tok *theme.Tokens) menucore.EntryVisualPalette {
	return menucore.EntryVisualPalette{
		ItemStylePalette:         itemStylePalette(tok),
		TextSecondary:            toRGBA8(tok.Text.Secondary),
		ActionDangerText:         toRGBA8(tok.Action.DangerText),
		ActionDangerSurfaceHover: toRGBA8(tok.Action.DangerSurfaceHover),
		StatusDangerSurfaceHover: toRGBA8(tok.Status.Danger.SurfaceHover),
		StatusDangerMark:         toRGBA8(tok.Status.Danger.Mark),
		StatusDangerOnFill:       toRGBA8(tok.Status.Danger.OnFill),
		StatusNeutralOnFill:      toRGBA8(tok.Status.Neutral.OnFill),
		StatusInfoText:           toRGBA8(tok.Status.Info.Text),
		SelectionText:            toRGBA8(tok.Selection.Text),
		SelectionMark:            toRGBA8(tok.Selection.Mark),
		SurfaceInset:             toRGBA8(tok.Surface.Inset),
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
	tokens := paintutil.ObserveTheme(panel)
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
	host := observeMenuTarget(item, true)
	// Let the native press style follow capture even when the release is
	// outside. Styling a caller's element must not install input handlers.
	styleMenuItemReactive(item, host.tokens, host.effDis, nil, nil, nil, nil)
	return item
}

func trackItemPressed(item ui.Element) *ui.Signal[bool] {
	pressedSig := ui.NewSignal(false).OwnedWrite()
	if !item.Valid() {
		return pressedSig
	}
	alive := true
	ui.OnCleanup(func() { alive = false })
	mount.ObserveInput(item, func(ev ui.InputEvent) {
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
	subOpen ui.Reader[bool],
	selection func() (selected, separateFocus bool),
	extraStyle func(tok *theme.Tokens, res menucore.ItemStyleResult) s.Attr,
) {
	item.DimDisabled(false)
	item.FocusRing(false)
	item.KeepFocus()
	var strokeOverlay ui.Element
	if pressed != nil {
		strokeOverlay, _ = paintutil.PassiveCanvas(item, paintutil.CanvasStyle)
	}

	type itemDrawSnap struct {
		edge          s.Color
		width, radius float32
	}
	var drawSnap itemDrawSnap

	if strokeOverlay.Valid() {
		strokeOverlay.DrawOver(func(pt *ui.Painter, r ui.Rect) {
			if drawSnap.width <= 0 || r.W <= 0 || r.H <= 0 {
				return
			}
			edge := resolveColorWithTheme(pt.Theme(), tokens.Peek(), drawSnap.edge)
			pt.Border(r, edge, drawSnap.width, drawSnap.radius)
		})
	}

	item.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		pal := itemStylePalette(tok)
		dis := readers.Flag(disabled)
		var sel, separateFocus bool
		if selection != nil && !dis {
			sel, separateFocus = selection()
		}
		hi := (item.Focused() || readers.Flag(subOpen)) && !dis
		pr := readers.Flag(pressed) && !dis
		res := menucore.ResolveItemStyle(&pal, sel, hi, pr, dis)

		// One overlay owns the outline so the ordinary edge cannot cover the ring.
		nextSnap := itemDrawSnap{radius: tok.Radius.Control}
		if separateFocus && !pr && item.FocusVisible() {
			nextSnap.edge, nextSnap.width = tok.Focus.Ring, tok.Focus.Width
			if nextSnap.width <= 0 {
				nextSnap.width = theme.BorderWidthStrong
			}
		} else if res.DrawStroke {
			nextSnap.edge, nextSnap.width = fromRGBA8(res.StrokeEdge), theme.BorderWidthBase
		}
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
			s.Background(fromRGBA8(res.Fill)),
			s.TextColor(fromRGBA8(res.TextColor)),
		}
		if res.ClearBorder {
			attrs = append(attrs, s.BorderWidth(0), s.BorderColor(s.Transparent))
		}
		if pressed == nil && !dis {
			down := s.Background(tok.Surface.Pressed)
			if pal.StrokeElevation {
				if res.DrawStroke {
					attrs = append(attrs, theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Strong))
				}
				down = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Selection.Border)
			}
			attrs = append(attrs, s.Pressed(down))
		}
		// Keep pointer feedback when the keyboard moves focus to another row.
		if separateFocus && !hi && !pr {
			hover := s.Background(tok.InteractiveSurface(sel, true, false))
			if pal.StrokeElevation {
				hover = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Subtle)
			}
			attrs = append(attrs, s.Hover(hover))
		}
		if extraStyle != nil {
			if ex := extraStyle(tok, res); ex != (s.Attr{}) {
				attrs = append(attrs, ex)
			}
		}
		return s.Of(attrs...)
	}))
}

func styleBlackMenuTrigger(trigger ui.Element, tokens ui.Reader[*theme.Tokens], readVariant func() button.Variant, open, disabled, hovered ui.Reader[bool]) {
	if !trigger.Valid() {
		return
	}
	pressedSig := trackItemPressed(trigger)
	if hovered == nil {
		hoveredSig := ui.NewSignal(false).OwnedWrite()
		alive := true
		ui.OnCleanup(func() { alive = false })
		trigger.OnHover(func(in bool) {
			if alive {
				hoveredSig.Set(in)
			}
		})
		hovered = hoveredSig
	}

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
			hovered.Get(),
			toRGBA8(tok.Focus.Ring),
			toRGBA8(tok.Border.Strong),
		)
		if !clearFace {
			return s.Attr{}
		}
		if applyBorder {
			return s.Of(s.Background(s.Transparent), s.BorderColor(fromRGBA8(border)))
		}
		return s.Background(s.Transparent)
	}))
}
