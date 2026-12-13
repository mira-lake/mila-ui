package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveSelectedPillColors(tok theme.Tokens, item AnimatedItem, optTone Tone, variant Variant) tagFaceColors {
	custom := paintutil.Color(tok.Native, item.Color)
	tone := item.Tone
	if tone == TagNeutral && custom.A == 0 {
		tone = optTone
	}
	resolved := resolveTagTone(tok, tok.AccentSeed(), tone, custom)
	if tone == TagNeutral && custom.A == 0 {
		resolved.Surface = tok.RestingSurface(tok.Surface.Raised)
		resolved.Text = tok.Text.Primary
		resolved.Border = tok.Border.Control
	}
	return resolveTagColors(tok, resolved, tone, custom, variant, false)
}

func animatedFace(tok theme.Tokens, item AnimatedItem, selected bool, tone Tone, variant Variant) (tagFaceColors, tagFaceColors) {
	backdrop := tok.Surface.Canvas
	colors := tagFaceColors{
		bg: tok.Surface.Base, edge: tok.Border.Control, fg: tok.Text.Primary,
		hoverBg: tok.Surface.Hover, pressBg: tok.Surface.Pressed,
	}
	if selected {
		backdrop = tok.RestingSurface(tok.Surface.Inset)
		colors = resolveSelectedPillColors(tok, item, tone, variant)
	} else if tok.Traits.StrokeElevation {
		colors.bg, colors.edge = tok.Surface.Canvas, tok.Border.Base
	}
	disabled := disabledTagColors(tok, colors, variant)
	if !selected {
		disabled.fg = tok.Disabled.Text
	}
	// Keep the background opaque when faces cross during reflow.
	if variant != Outline {
		opaque := func(c s.Color) s.Color {
			if c.A > 0 && c.A < 255 {
				return theme.Composite(c, backdrop)
			}
			return c
		}
		colors.bg, colors.hoverBg, colors.pressBg = opaque(colors.bg), opaque(colors.hoverBg), opaque(colors.pressBg)
		disabled.bg = opaque(disabled.bg)
	}
	return colors, disabled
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

type animatedPalette struct {
	colors, disabled tagFaceColors
	tone             Tone
	variant          Variant
}

func animatedPillStyle(tok *theme.Tokens, it animatedAction, face animatedPalette, reduced bool) s.Attr {
	colors, dc := face.colors, face.disabled
	transition := animatedItemTransition
	if it.selected && it.item.Color.Themed() {
		transition = animatedSeedTransition
	}
	padStart := animatedTagPadX
	if it.item.Icon != nil {
		padStart = animatedTagIconPad
	}
	hoverEdge, pressEdge := colors.edge, colors.edge
	if !it.selected {
		hoverEdge, pressEdge = tok.Border.Strong, tok.Border.Strong
		if tok.Traits.StrokeElevation {
			pressEdge = tok.Text.Primary
		}
	}
	scale := float32(1)
	if !reduced {
		scale = .975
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
		s.Background(colors.bg),
		s.TextColor(colors.fg),
		s.BorderWidth(theme.BorderWidthBase),
		s.BorderColor(colors.edge),
		s.Hover(s.Background(colors.hoverBg), s.BorderColor(hoverEdge)),
		s.Pressed(s.Background(colors.pressBg), s.BorderColor(pressEdge), s.Scale(scale)),
		s.Disabled(
			s.Cursor(s.CursorDefault),
			s.Background(dc.bg),
			s.TextColor(dc.fg),
			s.BorderColor(dc.edge),
			s.Scale(1),
		),
		animatedMotionAttr(reduced, transition, animatedEnterAttr, animatedExitAttr),
	)
}

func renderAnimatedPill(rt *animatedTagsRuntime, id string) {
	last := rt.part.Peek().byID[id].animatedAction
	entry := ui.NewMemoFunc(func() *animatedAction {
		if current, ok := rt.part.Get().byID[id]; ok {
			last = current.animatedAction
		}
		return new(last)
	}, func(a, b *animatedAction) bool { return *a == *b })
	selected := func() bool { return entry.Get().selected }
	disabled := ui.NewMemo(func() bool { return rt.readDisabled() || entry.Get().item.Disabled })
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	actionLabel := func() string {
		key := "animatedTagAdd"
		if selected() {
			key = "animatedTagRemove"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(rt.c), key, map[string]any{"label": entry.Get().item.Label})
	}

	btn := ui.ButtonBase().Label(actionLabel).Disabled(disabled).DimDisabled(false)
	rt.buttons[id] = btn
	ui.OnCleanup(func() { delete(rt.buttons, id) })
	bindAnimatedAction(rt, btn, mount.OwnerGeneration(entry.Get), func(pointer bool) { rt.transfer(id, pointer) })
	btn.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || (k.Key != ui.KeyDelete && k.Key != ui.KeyBackspace) {
			return false
		}
		ui.Flush()
		if !btn.Valid() || !entry.Peek().selected {
			return false
		}
		if !k.Repeat {
			rt.transfer(id, false)
		}
		return true
	})
	btn.OnHover(func(in bool) { hovered.Set(in) })
	btn.OnPress(func(down bool) { pressed.Set(down) })
	readers.WatchSnapshot(rt.tokens.Get, func(next, _ *theme.Tokens) {
		if btn.Valid() && next != nil {
			next.ConfigureFocusRing(btn, false)
		}
	})

	palette := ui.NewMemoFunc(func() *animatedPalette {
		var tone Tone
		var variant Variant
		if selected() {
			tone, variant = rt.readTone(), rt.readVariant()
		}
		colors, dc := animatedFace(*rt.tokens.Get(), entry.Get().item, selected(), tone, variant)
		return &animatedPalette{colors, dc, tone, variant}
	}, func(a, b *animatedPalette) bool { return *a == *b })
	btn.Style(s.Dynamic(func() s.Attr {
		return animatedPillStyle(rt.tokens.Get(), *entry.Get(), *palette.Get(), rt.readReduced())
	}))
	animateTransfer(btn, selected, rt.readReduced)
	// A raw Themed scope can repaint before the scoped token binding
	// catches up. Resolve a symbolic seed against this paint's palette.
	btn.Draw(func(p *ui.Painter, r ui.Rect) {
		it := entry.Peek()
		if !it.selected || !it.item.Color.Themed() {
			return
		}
		base := rt.tokens.Peek()
		tok := paintutil.PaintTokens(base, p.Theme())
		if tok == base {
			return
		}
		face := palette.Peek()
		colors, dc := animatedFace(*tok, it.item, true, face.tone, face.variant)
		switch {
		case p.Disabled():
			colors = dc
		case p.Pressed():
			colors.bg = colors.pressBg
		case p.Hovered():
			colors.bg = colors.hoverBg
		}
		p.Fill(r, colors.bg, tok.Radius.Control)
		p.Border(r, colors.edge, theme.BorderWidthBase, tok.Radius.Control)
	})

	markStyle := s.Dynamic(func() s.Attr {
		tok := rt.tokens.Get()
		colors := palette.Get().colors
		bg, fg := s.Transparent, colors.fg
		switch {
		case disabled.Get():
			fg = tok.Disabled.Icon
		case !selected():
			if !pressed.Get() && !hovered.Get() {
				fg = tok.Text.Muted
			}
		case pressed.Get():
			bg = colors.pressBg.Mix(colors.fg, .16)
		case hovered.Get():
			bg = colors.hoverBg.Mix(colors.fg, .12)
		default:
			backdrop := colors.bg
			if backdrop.A == 0 {
				backdrop = tok.RestingSurface(tok.Surface.Inset)
			}
			fg = colors.fg.Mix(backdrop, .24)
		}
		return s.Of(s.Background(bg), s.TextColor(fg),
			s.Disabled(s.Background(s.Transparent), s.TextColor(tok.Disabled.Icon)))
	})
	btn.Children(func() {
		ui.Show(func() bool { return entry.Get().item.Icon != nil }, func() {
			ui.Icon(func() *ui.SVG { return entry.Get().item.Icon }).
				Style(s.Size(s.Px(animatedTagGlyphSize), s.Px(animatedTagGlyphSize)), s.NoShrink(true), s.Dynamic(func() s.Attr {
					if !selected() && !hovered.Get() && !pressed.Get() {
						return s.Of(s.TextColor(rt.tokens.Get().Text.Muted), s.Disabled(s.TextColor(rt.tokens.Get().Disabled.Icon)))
					}
					return s.Attr{}
				})).
				AccessHidden(true)
		})
		animatedPillText(func() string { return entry.Get().item.Label }, rt.tokens)
		ui.Row().
			Style(
				s.Size(s.Px(animatedTagBadgeSize), s.Px(animatedTagBadgeSize)),
				s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center),
				s.Radius(theme.RadiusPill), markStyle,
			).
			AccessHidden(true).
			DimDisabled(false).
			Children(func() {
				ui.Icon(func() *ui.SVG {
					if selected() {
						return icons.X()
					}
					return icons.Plus()
				}).
					Style(s.Size(s.Px(animatedTagMicroIcon), s.Px(animatedTagMicroIcon)),
						s.Dynamic(func() s.Attr {
							return animatedMarkMotion(rt.readReduced() || disabled.Get(), hovered.Get(), selected())
						})).
					AccessHidden(true)
			})
	})
}
