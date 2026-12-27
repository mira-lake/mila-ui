package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toRGBA8(tok *theme.Tokens, c s.Color) colorcore.RGBA8 {
	resolved := paintutil.TokenColor(tok, c)
	return colorcore.RGBA8{R: resolved.R, G: resolved.G, B: resolved.B, A: resolved.A}
}

func fromRGBA8(c colorcore.RGBA8) s.Color {
	if c == (colorcore.RGBA8{}) {
		return s.Transparent
	}
	return theme.SRGBA8(c.R, c.G, c.B, c.A)
}

func inlineFacePalette(tok *theme.Tokens) toolbarcore.InlineFacePalette {
	return toolbarcore.InlineFacePalette{
		SurfaceCanvas: toRGBA8(tok, tok.Surface.Canvas), SurfaceBase: toRGBA8(tok, tok.Surface.Base), SurfaceRaised: toRGBA8(tok, tok.Surface.Raised),
		SurfaceHover: toRGBA8(tok, tok.Surface.Hover), SurfacePressed: toRGBA8(tok, tok.Surface.Pressed),
		BorderSubtle: toRGBA8(tok, tok.Border.Subtle), TextPrimary: toRGBA8(tok, tok.Text.Primary),
		DisabledSurface: toRGBA8(tok, tok.Disabled.Surface), DisabledBorder: toRGBA8(tok, tok.Disabled.Border), DisabledText: toRGBA8(tok, tok.Disabled.Text),
		DangerSurface: toRGBA8(tok, tok.Action.DangerSurface), GhostHover: toRGBA8(tok, tok.Action.GhostHover), GhostPressed: toRGBA8(tok, tok.Action.GhostPressed),
		DangerText: toRGBA8(tok, tok.Action.DangerText), DangerSurfaceHover: toRGBA8(tok, tok.Action.DangerSurfaceHover), DangerSurfacePressed: toRGBA8(tok, tok.Action.DangerSurfacePressed),
		SelectionSurface: toRGBA8(tok, tok.Selection.Surface), SelectionSurfaceHover: toRGBA8(tok, tok.Selection.SurfaceHover), SelectionSurfacePressed: toRGBA8(tok, tok.Selection.SurfacePressed),
		SelectionBorder: toRGBA8(tok, tok.Selection.Border), SelectionMark: toRGBA8(tok, tok.Selection.Mark), SelectionText: toRGBA8(tok, tok.Selection.Text),
		Primary: toRGBA8(tok, tok.Action.Primary), PrimaryHover: toRGBA8(tok, tok.Action.PrimaryHover), PrimaryPressed: toRGBA8(tok, tok.Action.PrimaryPressed),
	}
}

func mapButtonVariant(v toolbarcore.ButtonVariant) buttonface.Variant {
	switch v {
	case toolbarcore.ButtonDanger:
		return buttonface.Danger
	case toolbarcore.ButtonNeutral:
		return buttonface.Neutral
	case toolbarcore.ButtonPrimary:
		return buttonface.Primary
	default:
		return buttonface.Quiet
	}
}

func applyInlineToolbarFace(
	elem ui.Element,
	readItem func() Item,
	readWidth func() float32,
	readIconOnly func() bool,
	readToggled func() bool,
	readOpen func() bool,
	readHovered func() bool,
	readPressed func() bool,
	readNativeDisabled func() bool,
	readVisualDisabled func() bool,
	readBusy func() bool,
	chrome bool,
	size theme.ControlSize,
	readFontSize func() float32,
	tokens ui.Reader[*theme.Tokens],
) ui.Reader[s.Color] {
	buttonface.StyleButton(elem, buttonface.Style{
		Size:     size,
		Selected: readToggled,
		Busy:     readBusy,
	}, buttonface.StyleOpts{
		SkipFocusRing: true, ApplySize: true,
		TabStop: prop.True,
		Tokens:  tokens,
		VariantRead: func() buttonface.Variant {
			return mapButtonVariant(itemMeta(readItem()).ButtonVariant())
		},
		OverrideFace: func(tok *theme.Tokens, variant buttonface.Variant, selected, busy, red bool) (s.Attr, bool) {
			face := buttonface.Style{
				Variant:  variant,
				Size:     size,
				IconOnly: readIconOnly(),
				Selected: readToggled,
				Busy:     readBusy,
			}
			return buttonface.BuildFaceAttr(tok, face, variant, selected, busy, red, false, false), true
		},
	}).Disabled(readNativeDisabled).FocusRingOffset(1)

	faceMemo := memoInlineFace(func() toolbarcore.InlineFaceResult {
		tok := tokens.Get()
		item := readItem()
		meta := itemMeta(item)
		dis := readVisualDisabled()
		busy := readBusy()
		snapshot := toolbarcore.ResolveInlineFace(inlineFacePalette(tok), toolbarcore.InlineFaceInput{
			Variant:         meta.Variant,
			ButtonVariant:   meta.ButtonVariant(),
			Danger:          item.Danger,
			Disabled:        dis,
			Unavailable:     dis || busy,
			IconOnly:        readIconOnly(),
			Toggled:         readToggled(),
			Open:            readOpen(),
			Hovered:         readHovered(),
			Pressed:         readPressed(),
			Chrome:          chrome,
			DarkMode:        tok.Mode == theme.AppearanceDark,
			StrokeElevation: tok.Traits.StrokeElevation,
		})
		return snapshot
	})

	filterDisabled := func() bool { return readVisualDisabled() || readBusy() }
	// Filter items paint wash, underline, and OLED focus rings in pure paint passes.
	attachFilterPainters(elem, faceMemo, readToggled, readOpen, readHovered, readPressed, filterDisabled, tokens)

	elem.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		res := faceMemo.Get()
		w := readWidth()
		fs := readFontSize()
		iconOnly := readIconOnly()

		var padAttr s.Attr
		if iconOnly {
			padAttr = s.Of(s.Padding(0), s.Gap(0))
		} else {
			pad, gap := buttonface.SizeSpacing(size, tok)
			padAttr = s.Of(s.Padding(0, pad), s.Gap(gap))
		}
		attrs := []s.Attr{
			s.Width(w),
			s.Height(size.Height()),
			s.NoShrink(true),
			s.FontSize(fs),
			padAttr,
		}
		if res.IsFilter {
			attrs = append(attrs, filterStyleAttr(tok, elem, readToggled(), readOpen(), readHovered(), readPressed(), filterDisabled()))
			return s.Of(attrs...)
		}
		var stateOverrides []s.Attr
		if res.ApplyBg {
			bg := fromRGBA8(res.Background)
			attrs = append(attrs, s.Background(bg))
			stateOverrides = append(stateOverrides, s.Background(bg))
		}
		if res.ApplyBorder {
			border := fromRGBA8(res.Border)
			attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(border))
			stateOverrides = append(stateOverrides, s.BorderColor(border))
		}
		if res.ApplyText {
			text := fromRGBA8(res.Text)
			attrs = append(attrs, s.TextColor(text))
			stateOverrides = append(stateOverrides, s.TextColor(text))
		}
		if len(stateOverrides) > 0 {
			ov := s.Of(stateOverrides...)
			if readVisualDisabled() {
				attrs = append(attrs, s.Hover(ov), s.Pressed(ov), s.Disabled(ov))
			} else {
				attrs = append(attrs, s.Hover(ov), s.Pressed(ov))
			}
		}
		return s.Of(attrs...)
	}))

	// Sync FocusRing configuration when switching between filter / OLED / regular modes.
	ui.Effect(func() {
		if !elem.Valid() {
			return
		}
		tok := tokens.Get()
		item := readItem()
		if item.Variant == VariantFilter && !item.Danger {
			configureFilterFocusRing(tok, elem)
		} else {
			tok.ConfigureFocusRing(elem, false).FocusRingOffset(1)
		}
	})

	return ui.NewMemo(func() s.Color {
		face := faceMemo.Get()
		base := fromRGBA8(face.Cutout)
		if face.IsFilter {
			tok := tokens.Get()
			if wash := resolveFilterResult(tok, elem, readToggled(), readOpen(), readHovered(), readPressed(), filterDisabled()).Wash; wash != toolbarcore.FilterWashNone {
				return theme.Composite(filterWashColor(tok, wash), base)
			}
		}
		return base
	})
}

func memoInlineFace(read func() toolbarcore.InlineFaceResult) ui.Reader[toolbarcore.InlineFaceResult] {
	var current toolbarcore.InlineFaceResult
	version := readers.VersionMemo(func() bool {
		next := read()
		changed := next != current
		current = next
		return changed
	})
	return readers.Func[toolbarcore.InlineFaceResult](func() toolbarcore.InlineFaceResult {
		_ = version.Get()
		return current
	})
}
