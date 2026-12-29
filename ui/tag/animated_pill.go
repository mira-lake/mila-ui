package tag

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveSelectedPillColors(tok theme.Tokens, item AnimatedItem, optTone Tone, variant Variant) tagFaceColors {
	custom := paintutil.Color(tok.Native, item.Color)
	tone := item.Tone
	if tone == Neutral && custom.A == 0 {
		tone = optTone
	}
	resolved := resolveTagTone(tok, tok.AccentSeed(), tone, custom)
	if tone == Neutral && custom.A == 0 {
		resolved.Surface = tok.RestingSurface(tok.Surface.Raised)
		resolved.Text = tok.Text.Primary
		resolved.Border = tok.Border.Control
	}
	return resolveTagColors(tok, resolved, tone, custom, variant, false)
}

func animatedFace(tok theme.Tokens, item AnimatedItem, selected bool, tone Tone, variant Variant) (tagFaceColors, tagFaceColors) {
	backdrop := tok.Surface.Canvas
	colors := tagFaceColors{
		bg: tok.Surface.Base, edge: tok.Action.SecondaryBorder, fg: tok.Text.Primary,
		hoverBg: tok.Surface.Hover, pressBg: tok.Surface.Pressed,
	}
	if selected {
		backdrop = tok.RestingSurface(tok.Surface.Inset)
		colors = resolveSelectedPillColors(tok, item, tone, variant)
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

func animatedLabelStyle(size float32) s.Attr {
	return s.Of(s.FontSize(size),
		s.FontWeight(s.Medium),
		s.LineHeight(1.33),
		s.MinWidth(0),
		s.NoWrap(true),
		s.MaxLines(1),
		s.Ellipsis("…"),
		s.Shrink(1),
	)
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
		hoverEdge, pressEdge = tok.Action.SecondaryBorderHover, tok.Action.SecondaryBorderPressed
	}
	scale := float32(1)
	if !reduced {
		scale = .975
	}
	return s.Of(
		s.MinWidth(0),
		s.MaxWidth(s.Percent(100)),
		s.MinHeight(animatedTagHeight),
		s.Padding(s.Pad(0, animatedTagRemovePad, 0, padStart).Logical()),
		s.Overflow(s.Clip),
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

func animatedMarkColors(tok *theme.Tokens, colors tagFaceColors, selected, disabled, hovered, pressed bool) (s.Color, s.Color) {
	bg, fg := s.Transparent, colors.fg
	switch {
	case disabled:
		fg = tok.Disabled.Icon
	case !selected:
		if !pressed && !hovered {
			fg = tok.Text.Muted
		}
	case pressed:
		bg = colors.hoverBg
	case hovered:
		bg = colors.pressBg
	default:
		fg = themerecipe.AnimatedPillSelectedMarkInk(tok, colors.fg, colors.bg)
	}
	return bg, fg
}

func renderAnimatedPill(rt *animatedTagsRuntime, id string) {
	initial, _ := rt.part.Peek().entry(id)
	cur := initial.animatedAction
	entryVer := readers.VersionMemo(func() bool {
		if current, ok := rt.part.Get().entry(id); ok && current.animatedAction != cur {
			cur = current.animatedAction
			return true
		}
		return false
	})
	readEntry := func() animatedAction {
		entryVer.Get()
		return cur
	}
	peekEntry := func() animatedAction {
		entryVer.Peek()
		return cur
	}
	selected := func() bool { return readEntry().selected }
	itemDisabled := ui.NewMemo(func() bool { return readEntry().item.Disabled })
	disabled := ui.NewMemo(func() bool { return rt.readDisabled() || itemDisabled.Get() })
	hovered := ui.NewSignal(false)
	pressed := ui.NewSignal(false)
	actionLabel := func() string {
		key := "animatedTagAdd"
		if selected() {
			key = "animatedTagRemove"
		}
		return i18n.TextFor(i18n.ResolveLocaleIn(rt.c), key, map[string]any{"label": readEntry().item.Label})
	}

	btn := ui.ButtonBase().Label(actionLabel).Disabled(itemDisabled).DimDisabled(false)
	rt.buttons[id] = btn
	ui.OnCleanup(func() {
		delete(rt.buttons, id)
		delete(rt.reflows, btn)
	})
	bindAnimatedAction(rt, btn, mount.OwnerGeneration(entryVer.Get), func(pointer bool) { rt.transfer(id, pointer) })
	var removedBy ui.Key
	btn.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 || (k.Key != ui.KeyDelete && k.Key != ui.KeyBackspace) {
			return false
		}
		if k.Repeat {
			// The same pill can already be back in the available list.
			return removedBy == k.Key || peekEntry().selected
		}
		removedBy = ui.KeyUnknown
		if !btn.Valid() || !peekEntry().selected {
			return false
		}
		removedBy = k.Key
		rt.transfer(id, false)
		return true
	})
	btn.OnHover(func(in bool) { hovered.Set(in) })
	btn.OnPress(func(down bool) { pressed.Set(down) })
	bindTagFocusRing(btn, rt.tokens)

	palette := ui.NewMemoFunc(func() *animatedPalette {
		var tone Tone
		var variant Variant
		tok, it := rt.tokens.Get(), readEntry()
		if it.selected {
			variant = rt.opts.Variant
			if it.item.Tone == Neutral && paintutil.Color(tok.Native, it.item.Color).A == 0 {
				tone = readToneOrNeutral(rt.opts.Tone)
			}
		}
		colors, dc := animatedFace(*tok, it.item, it.selected, tone, variant)
		return &animatedPalette{colors, dc, tone, variant}
	}, func(a, b *animatedPalette) bool { return *a == *b })
	btn.Style(s.Dynamic(func() s.Attr {
		return animatedPillStyle(rt.tokens.Get(), readEntry(), *palette.Get(), rt.readReduced())
	}))
	animateTransfer(rt, btn, id)
	// A raw Themed scope can repaint before the scoped token binding
	// catches up. Resolve a symbolic seed against this paint's palette.
	var leading, label, mark ui.Element
	var layout *ui.TextLayout
	btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
		it := peekEntry()
		if !it.selected || !it.item.Color.Themed() || !btn.Valid() || !mark.Valid() || !label.Valid() || layout == nil {
			return
		}
		base := rt.tokens.Peek()
		tok := paintutil.PaintTokens(base, p.Theme())
		if tok == base {
			return
		}
		face := palette.Peek()
		colors, dc := animatedFace(*tok, it.item, true, face.tone, face.variant)
		markBG, markFG := animatedMarkColors(tok, colors, true, p.Disabled(), hovered.Peek(), pressed.Peek())
		switch {
		case p.Disabled():
			colors = dc
		case p.Pressed():
			colors.bg = colors.pressBg
		case p.Hovered():
			colors.bg = colors.hoverBg
		}
		if colors.bg.A != 255 {
			return
		}
		p.Fill(r, colors.bg, tok.Radius.Control)
		p.Border(r, colors.edge, theme.BorderWidthBase, tok.Radius.Control)
		// Reuse the native child geometry, including RTL order and truncation.
		origin := btn.LayoutBounds()
		rect := func(el ui.Element) ui.Rect {
			b := el.LayoutBounds()
			b.X += r.X - origin.X
			b.Y += r.Y - origin.Y
			return b
		}
		if it.item.Icon != nil && leading.Valid() {
			p.Icon(it.item.Icon, rect(leading), colors.fg)
		}
		if b := rect(label); !b.Empty() {
			p.Text(layout, b.X, b.Y, colors.fg)
		}
		b := rect(mark)
		if markBG.A != 0 {
			p.Fill(b, markBG, theme.RadiusPill)
		}
		b.X += (b.W - animatedTagMicroIcon) / 2
		b.Y += (b.H - animatedTagMicroIcon) / 2
		b.W, b.H = animatedTagMicroIcon, animatedTagMicroIcon
		p.Icon(icons.X(), b, markFG)
	})

	markStyle := s.Dynamic(func() s.Attr {
		tok := rt.tokens.Get()
		colors := palette.Get().colors
		bg, fg := animatedMarkColors(tok, colors, selected(), disabled.Get(), hovered.Get(), pressed.Get())
		return s.Of(s.Background(bg), s.TextColor(fg),
			s.Disabled(s.Background(s.Transparent), s.TextColor(tok.Disabled.Icon)))
	})
	btn.Children(func() {
		ui.Show(func() bool { return readEntry().item.Icon != nil }, func() {
			leading = ui.Icon(func() *ui.SVG { return readEntry().item.Icon }).
				Style(s.Size(s.Px(animatedTagGlyphSize), s.Px(animatedTagGlyphSize)), s.NoShrink(true), s.Dynamic(func() s.Attr {
					if !selected() && !hovered.Get() && !pressed.Get() {
						return s.Of(s.TextColor(rt.tokens.Get().Text.Muted), s.Disabled(s.TextColor(rt.tokens.Get().Disabled.Icon)))
					}
					return s.Attr{}
				})).
				AccessHidden(true)
		})
		label = ui.Text(func() string { return readEntry().item.Label }).Style(s.Dynamic(func() s.Attr { return animatedLabelStyle(rt.tokens.Get().Typography.Label) })).AccessHidden(true)
		// Only symbolic selected pills need a text layout for an early native repaint.
		ui.Effect(func() {
			it := readEntry()
			layout = nil
			if it.selected && it.item.Color.Themed() && label.Valid() {
				if w := label.Size().Get().Width; w > 0 {
					tok := rt.tokens.Get()
					layout = rt.c.ShapeText(it.item.Label, s.Of(s.Font(tok.Typography.UIFont), animatedLabelStyle(tok.Typography.Label)), w)
				}
			}
		})
		mark = ui.Row().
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
