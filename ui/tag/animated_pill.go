package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveSelectedPillColors(tok theme.Tokens, accent s.Color, item AnimatedItem, optTone Tone, optVariant Variant) tagFaceColors {
	custom := resolveColorSeed(tok, item.Color)
	tone := item.Tone
	if tone == TagNeutral && custom.A == 0 {
		tone = optTone
	}
	if tone != TagNeutral || custom.A != 0 {
		resolved := resolveTagTone(tok, accent, tone, custom)
		return resolveTagColors(tok, resolved, tone, custom, optVariant, false)
	}
	if optVariant == Solid {
		return resolveTagColors(tok, resolveTagTone(tok, accent, TagProcessing, s.Color{}), TagProcessing, s.Color{}, Solid, false)
	}
	if optVariant == Outline {
		return tagFaceColors{
			bg:      s.Transparent,
			fg:      outlineTagInk(tok, tok.Selection.Text, tok.Selection.SurfaceHover, tok.Selection.SurfacePressed),
			edge:    tok.Selection.Border,
			hoverBg: tok.Selection.SurfaceHover,
			pressBg: tok.Selection.SurfacePressed,
		}
	}
	return tagFaceColors{
		bg:      tok.Selection.Surface,
		fg:      tok.Selection.Text,
		edge:    tok.Selection.Border,
		hoverBg: tok.Selection.SurfaceHover,
		pressBg: tok.Selection.SurfacePressed,
	}
}

func animatedPillText(readLabel func() string, tokens ui.Reader[*theme.Tokens]) ui.Element {
	return ui.Text(readLabel).
		Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(
				s.FontSize(tok.Typography.Label),
				s.FontWeight(s.Medium),
				s.LineHeight(1.33),
				s.MinWidth(0),
				s.NoWrap(true),
				s.MaxLines(1),
				s.Ellipsis("…"),
				s.Shrink(1),
			)
		})).
		AccessHidden(true)
}

func renderAnimatedSelectedPill(
	rt *animatedTagsRuntime,
	id string,
	readItem func() AnimatedItem,
) (ui.Element, func() bool) {
	itemDisabled := ui.NewMemo(func() bool {
		return rt.readDisabled() || readItem().Disabled
	})
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)

	actionLabel := func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(rt.c), "animatedTagRemove", map[string]any{"label": readItem().Label})
	}

	// The full pill surface owns activation as its contents morph.
	btn := ui.ButtonBase().
		Label(actionLabel).
		Disabled(itemDisabled).
		DimDisabled(false)
	rt.focus.selected.Bind(id, btn)
	guard := attachReleaseGuard(btn, func() bool {
		return itemDisabled.Peek() || rt.probe.DisabledPeek()
	})

	btn.OnHover(func(in bool) { hovered.Set(in) })
	btn.OnPress(func(down bool) { pressed.Set(down) })

	initTok := rt.tokens.Peek()
	initTok.ConfigureFocusRing(btn, false)
	ui.Watch(rt.tokens.Get, func(next, _ *theme.Tokens) {
		if btn.Valid() && next != nil {
			next.ConfigureFocusRing(btn, false)
		}
	})

	compositeOverTray := func(col, trayBackdrop s.Color, variant Variant) s.Color {
		if variant != Outline && col.A > 0 && col.A < 255 {
			// Composite translucent tint fills over the tray surface so sliding
			// pills remain opaque and never bleed text during multi-line reflow.
			return theme.Composite(col, trayBackdrop)
		}
		return col
	}

	btn.Style(s.Dynamic(func() s.Attr {
		tok := *rt.tokens.Get()
		it := readItem()
		variant := rt.readVariant()
		colors := resolveSelectedPillColors(tok, tok.AccentSeed(), it, rt.readTone(), variant)
		trayBackdrop := tok.RestingSurface(tok.Surface.Inset)

		restBg := compositeOverTray(colors.bg, trayBackdrop, variant)
		hoverBg := compositeOverTray(colors.hoverBg, trayBackdrop, variant)
		pressBg := compositeOverTray(colors.pressBg, trayBackdrop, variant)
		dc := disabledTagColors(tok, colors, variant)

		padStart := animatedTagPadX
		if it.Icon != nil {
			padStart = animatedTagIconPad
		}
		red := rt.readReduced()
		pressAttr := s.Pressed(s.Background(pressBg))
		if !red {
			pressAttr = s.Pressed(s.Background(pressBg), s.Scale(0.975))
		}

		return s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(animatedTagHeight),
			s.Padding(0, animatedTagRemovePad, 0, padStart),
			s.Gap(animatedTagGap),
			s.Align(s.Center),
			s.Radius(tok.Radius.Control),
			s.Cursor(s.CursorPointer),
			s.Background(restBg),
			s.TextColor(colors.fg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(colors.edge),
			s.Hover(s.Background(hoverBg)),
			pressAttr,
			s.Disabled(
				s.Cursor(s.CursorDefault),
				s.Background(dc.bg),
				s.TextColor(dc.fg),
				s.BorderColor(dc.edge),
				s.Scale(1),
			),
			animatedMotionAttr(red, animatedItemTransition, animatedSelectedEnterAttr, animatedSelectedExitAttr),
		)
	}))

	btn.Children(func() {
		hasIcon := ui.NewMemo(func() bool { return readItem().Icon != nil })
		ui.Show(hasIcon, func() {
			ui.Icon(func() *ui.SVG { return readItem().Icon }).
				Style(s.Size(s.Px(animatedTagGlyphSize), s.Px(animatedTagGlyphSize)), s.NoShrink(true)).
				AccessHidden(true)
		})
		animatedPillText(func() string { return readItem().Label }, rt.tokens)
		ui.Row().
			Style(
				s.Size(s.Px(animatedTagBadgeSize), s.Px(animatedTagBadgeSize)),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Radius(theme.RadiusPill),
				s.Dynamic(func() s.Attr {
					tok := *rt.tokens.Get()
					it := readItem()
					variant := rt.readVariant()
					colors := resolveSelectedPillColors(tok, tok.AccentSeed(), it, rt.readTone(), variant)
					trayBackdrop := tok.RestingSurface(tok.Surface.Inset)

					badgeBg := s.Transparent
					badgeFg := colors.fg
					switch {
					case itemDisabled.Get():
						badgeFg = tok.Disabled.Icon
					case pressed.Get():
						bg := compositeOverTray(colors.pressBg, trayBackdrop, variant)
						badgeBg = bg.Mix(colors.fg, 0.16)
					case hovered.Get():
						bg := compositeOverTray(colors.hoverBg, trayBackdrop, variant)
						badgeBg = bg.Mix(colors.fg, 0.12)
					default:
						bg := compositeOverTray(colors.bg, trayBackdrop, variant)
						backdrop := bg
						if backdrop.A == 0 {
							backdrop = trayBackdrop
						}
						badgeFg = colors.fg.Mix(backdrop, 0.24)
					}
					return s.Of(
						s.Background(badgeBg),
						s.TextColor(badgeFg),
						s.Disabled(s.Background(s.Transparent), s.TextColor(tok.Disabled.Icon)),
					)
				}),
			).
			AccessHidden(true).
			DimDisabled(false).
			Children(func() {
				ui.Icon(icons.X()).
					Style(s.Size(s.Px(animatedTagMicroIcon), s.Px(animatedTagMicroIcon))).
					AccessHidden(true)
			})
	})
	return btn, func() bool {
		return itemDisabled.Peek() || guard.consumeBlocked()
	}
}

func renderAnimatedAvailablePill(
	rt *animatedTagsRuntime,
	id string,
	readItem func() AnimatedItem,
) (ui.Element, func() bool) {
	itemDisabled := ui.NewMemo(func() bool {
		return rt.readDisabled() || readItem().Disabled
	})
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)

	actionLabel := func() string {
		return i18n.TextFor(i18n.ResolveLocaleIn(rt.c), "animatedTagAdd", map[string]any{"label": readItem().Label})
	}

	// The full pill surface owns activation as its contents morph.
	btn := ui.ButtonBase().
		Label(actionLabel).
		Disabled(itemDisabled).
		DimDisabled(false)
	rt.focus.available.Bind(id, btn)
	guard := attachReleaseGuard(btn, func() bool {
		return itemDisabled.Peek() || rt.probe.DisabledPeek()
	})

	btn.OnHover(func(in bool) { hovered.Set(in) })
	btn.OnPress(func(down bool) { pressed.Set(down) })

	initTok := rt.tokens.Peek()
	initTok.ConfigureFocusRing(btn, false)
	ui.Watch(rt.tokens.Get, func(next, _ *theme.Tokens) {
		if btn.Valid() && next != nil {
			next.ConfigureFocusRing(btn, false)
		}
	})

	compositeOverCanvas := func(col, canvas s.Color) s.Color {
		if col.A > 0 && col.A < 255 {
			return theme.Composite(col, canvas)
		}
		return col
	}

	btn.Style(s.Dynamic(func() s.Attr {
		tok := *rt.tokens.Get()
		bg, edge, fg := tok.Surface.Base, tok.Border.Control, tok.Text.Primary
		if tok.Traits.StrokeElevation {
			bg, edge = tok.Surface.Canvas, tok.Border.Base
		}
		restBg := compositeOverCanvas(bg, tok.Surface.Canvas)
		hoverBg := compositeOverCanvas(tok.Surface.Hover, tok.Surface.Canvas)
		pressBg := compositeOverCanvas(tok.Surface.Pressed, tok.Surface.Canvas)
		pressEdge := tok.Border.Strong
		if tok.Traits.StrokeElevation {
			pressEdge = tok.Text.Primary
		}
		disBg := compositeOverCanvas(tok.Disabled.Surface, tok.Surface.Canvas)

		red := rt.readReduced()
		pressAttr := s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge))
		if !red {
			pressAttr = s.Pressed(s.Background(pressBg), s.BorderColor(pressEdge), s.Scale(0.975))
		}

		return s.Of(
			s.MinWidth(0),
			s.MaxWidth(s.Percent(100)),
			s.MinHeight(animatedTagHeight),
			s.Padding(0, animatedTagPadX, 0, animatedTagIconPad),
			s.Gap(animatedTagGap),
			s.Align(s.Center),
			s.Radius(tok.Radius.Control),
			s.Cursor(s.CursorPointer),
			s.Background(restBg),
			s.TextColor(fg),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(edge),
			s.Hover(s.Background(hoverBg), s.BorderColor(tok.Border.Strong)),
			pressAttr,
			s.Disabled(
				s.Cursor(s.CursorDefault),
				s.Background(disBg),
				s.TextColor(tok.Disabled.Text),
				s.BorderColor(tok.Disabled.Border),
				s.Scale(1),
			),
			animatedMotionAttr(red, animatedItemTransition, animatedAvailEnterAttr, animatedAvailExitAttr),
		)
	}))

	glyphColorAttr := s.Dynamic(func() s.Attr {
		tok := *rt.tokens.Get()
		col := tok.Text.Muted
		if itemDisabled.Get() {
			col = tok.Disabled.Icon
		} else if pressed.Get() || hovered.Get() {
			col = tok.Text.Primary
		}
		return s.Of(s.TextColor(col), s.Disabled(s.TextColor(tok.Disabled.Icon)))
	})

	btn.Children(func() {
		hasIcon := ui.NewMemo(func() bool { return readItem().Icon != nil })
		ui.Show(hasIcon, func() {
			ui.Icon(func() *ui.SVG { return readItem().Icon }).
				Style(s.Size(s.Px(animatedTagGlyphSize), s.Px(animatedTagGlyphSize)), s.NoShrink(true), glyphColorAttr).
				AccessHidden(true)
			animatedPillText(func() string { return readItem().Label }, rt.tokens)
			ui.Icon(icons.Plus()).
				Style(s.Size(s.Px(animatedTagMicroIcon), s.Px(animatedTagMicroIcon)), s.NoShrink(true), glyphColorAttr).
				AccessHidden(true)
		}, func() {
			ui.Icon(icons.Plus()).
				Style(s.Size(s.Px(animatedTagMicroIcon), s.Px(animatedTagMicroIcon)), s.NoShrink(true), glyphColorAttr).
				AccessHidden(true)
			animatedPillText(func() string { return readItem().Label }, rt.tokens)
		})
	})
	return btn, func() bool {
		return itemDisabled.Peek() || guard.consumeBlocked()
	}
}
