package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/buttonface"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func toRGBA8(tok *theme.Tokens, c s.Color) colorcore.RGBA8 {
	resolved := paintutil.TokenColor(tok, c)
	return colorcore.RGBA8{R: resolved.R, G: resolved.G, B: resolved.B, A: resolved.A}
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

	isFilter := ui.NewMemo(func() bool {
		item := readItem()
		return item.Variant == VariantFilter && !item.Danger
	})

	var (
		curTok  *theme.Tokens
		curIn   toolbarcore.InlineFaceInput
		curPlan themerecipe.ToolbarFacePlan
		hasPlan bool
	)
	faceVer := readers.VersionMemo(func() bool {
		tok := tokens.Get()
		item := readItem()
		meta := itemMeta(item)
		dis := readVisualDisabled()
		busy := readBusy()
		in := toolbarcore.InlineFaceInput{
			Variant:       meta.Variant,
			ButtonVariant: meta.ButtonVariant(),
			Danger:        item.Danger,
			Disabled:      dis,
			Unavailable:   dis || busy,
			IconOnly:      readIconOnly(),
			Toggled:       readToggled(),
			Open:          readOpen(),
			Hovered:       readHovered(),
			Pressed:       readPressed(),
			Chrome:        chrome,
		}
		if hasPlan && tok == curTok && in == curIn {
			return false
		}
		hasPlan = true
		curTok, curIn = tok, in
		curPlan = themerecipe.ToolbarInlineFace(tok, inlineFacePalette(tok), in)
		return true
	})
	readFace := func() themerecipe.ToolbarFacePlan {
		_ = faceVer.Get()
		return curPlan
	}

	filterDisabled := func() bool { return readVisualDisabled() || readBusy() }
	// Filter items paint wash, underline, and OLED focus rings in pure paint passes.
	attachFilterPainters(elem, isFilter, readToggled, readOpen, readHovered, readPressed, filterDisabled, tokens)

	elem.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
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
		if isFilter.Get() {
			return s.Of(
				s.Width(w),
				s.Height(size.Height()),
				s.NoShrink(true),
				s.FontSize(fs),
				padAttr,
				filterStyleAttr(tok, elem, readToggled(), readOpen(), readHovered(), readPressed(), filterDisabled()),
			)
		}
		face := readFace()
		return s.Of(
			s.Width(w),
			s.Height(size.Height()),
			s.NoShrink(true),
			s.FontSize(fs),
			padAttr,
			face.Override,
		)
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
		face := readFace()
		if isFilter.Get() {
			tok := tokens.Get()
			return themerecipe.ToolbarFilterCutout(tok, buildFilterInput(elem, readToggled(), readOpen(), readHovered(), readPressed(), filterDisabled()), face.Cutout)
		}
		return face.Cutout
	})
}
