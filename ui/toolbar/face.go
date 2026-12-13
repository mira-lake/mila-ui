package toolbar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func uiColorOps(tok *theme.Tokens) toolbarcore.ColorOps[s.Color] {
	return toolbarcore.ColorOps[s.Color]{
		Transparent: s.Transparent,
		Alpha:       func(col s.Color) uint8 { return paintutil.TokenColor(tok, col).A },
		Composite: func(fg, bg s.Color) s.Color {
			return theme.Composite(paintutil.TokenColor(tok, fg), paintutil.TokenColor(tok, bg))
		},
		ContrastInk: func(bg, light, dark s.Color) s.Color {
			return theme.ContrastInk(paintutil.TokenColor(tok, bg), paintutil.TokenColor(tok, light), paintutil.TokenColor(tok, dark))
		},
		ContrastRatio: func(fg, bg s.Color) float64 {
			return theme.ContrastRatio(paintutil.TokenColor(tok, fg), paintutil.TokenColor(tok, bg))
		},
		OnFillFor: func(seed s.Color) s.Color {
			return tok.ToneFromSeed(paintutil.TokenColor(tok, seed)).OnFill
		},
	}
}

func inlineFacePalette(tok *theme.Tokens) toolbarcore.InlineFacePalette[s.Color] {
	return toolbarcore.InlineFacePalette[s.Color]{
		SurfaceCanvas: tok.Surface.Canvas, SurfaceBase: tok.Surface.Base, SurfaceRaised: tok.Surface.Raised,
		SurfaceHover: tok.Surface.Hover, SurfacePressed: tok.Surface.Pressed,
		BorderSubtle: tok.Border.Subtle, TextPrimary: tok.Text.Primary,
		DisabledSurface: tok.Disabled.Surface, DisabledBorder: tok.Disabled.Border, DisabledText: tok.Disabled.Text,
		DangerText: tok.Action.DangerText, DangerSurfaceHover: tok.Action.DangerSurfaceHover, DangerSurfacePressed: tok.Action.DangerSurfacePressed,
		SelectionSurface: tok.Selection.Surface, SelectionSurfaceHover: tok.Selection.SurfaceHover, SelectionSurfacePressed: tok.Selection.SurfacePressed,
		SelectionBorder: tok.Selection.Border, SelectionMark: tok.Selection.Mark, SelectionText: tok.Selection.Text,
		Primary: tok.Action.Primary, PrimaryHover: tok.Action.PrimaryHover, PrimaryPressed: tok.Action.PrimaryPressed,
	}
}

func mapButtonVariant(v toolbarcore.ButtonVariant) button.Variant {
	switch v {
	case toolbarcore.ButtonDanger:
		return button.Danger
	case toolbarcore.ButtonNeutral:
		return button.Neutral
	case toolbarcore.ButtonPrimary:
		return button.Primary
	default:
		return button.Quiet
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
	readChrome func() bool,
	readSize func() theme.ControlSize,
	readFontSize func() float32,
	reduced ui.Reader[bool],
	tokens ui.Reader[*theme.Tokens],
) ui.Reader[s.Color] {
	initSize := readers.UntrackValue(readSize)
	initIconOnly := ui.Untrack(readIconOnly)
	button.StyleButton(elem, button.Style{
		VariantFunc: func() button.Variant {
			return mapButtonVariant(itemMeta(readItem()).ButtonVariant())
		},
		Size:             initSize,
		IconOnly:         initIconOnly,
		SelectedFunc:     readToggled,
		DisabledFunc:     readNativeDisabled,
		BusyFunc:         readBusy,
		ReduceMotionFunc: reduced.Get,
	}).FocusRingOffset(1)

	faceMemo := ui.NewMemoFunc(func() *toolbarcore.InlineFaceResult[s.Color] {
		tok := tokens.Get()
		item := readItem()
		meta := itemMeta(item)
		dis := readVisualDisabled()
		busy := readBusy()
		snapshot := toolbarcore.ResolveInlineFace(uiColorOps(tok), inlineFacePalette(tok), toolbarcore.InlineFaceInput{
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
			Chrome:          readChrome(),
			DarkMode:        tok.Mode == theme.AppearanceDark,
			StrokeElevation: tok.Traits.StrokeElevation,
		})
		return &snapshot
	}, nil)

	// Filter items paint wash, underline, and OLED focus rings in pure paint passes.
	attachFilterPainters(elem, faceMemo, readToggled, readOpen, readHovered, readPressed, readVisualDisabled, tokens)

	elem.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		res := faceMemo.Get()
		sz := readSize()
		w := readWidth()
		fs := readFontSize()
		iconOnly := readIconOnly()

		var padAttr s.Attr
		if iconOnly {
			padAttr = s.Of(s.Padding(0), s.Gap(0))
		} else {
			pad, gap := toolbarSizeSpacing(tok, sz)
			padAttr = s.Of(s.Padding(0, pad), s.Gap(gap))
		}
		attrs := []s.Attr{
			s.Width(w),
			s.Height(sz.Height()),
			s.NoShrink(true),
			s.FontSize(fs),
			padAttr,
		}
		if res.IsFilter {
			attrs = append(attrs, filterStyleAttr(tok, elem, readToggled(), readOpen(), readHovered(), readPressed(), readVisualDisabled()))
			return s.Of(attrs...)
		}
		var stateOverrides []s.Attr
		if res.ApplyBg {
			attrs = append(attrs, s.Background(res.Background))
			stateOverrides = append(stateOverrides, s.Background(res.Background))
		}
		if res.ApplyBorder {
			attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(res.Border))
			stateOverrides = append(stateOverrides, s.BorderColor(res.Border))
		}
		if res.ApplyText {
			attrs = append(attrs, s.TextColor(res.Text))
			stateOverrides = append(stateOverrides, s.TextColor(res.Text))
		}
		if len(stateOverrides) > 0 {
			ov := s.Of(stateOverrides...)
			attrs = append(attrs, s.Hover(ov), s.Pressed(ov), s.Disabled(ov))
		}
		return s.Of(attrs...)
	}))

	// Sync FocusRing configuration when switching between filter / OLED / regular modes.
	ui.Effect(func() {
		if !elem.Valid() {
			return
		}
		tok := tokens.Get()
		res := faceMemo.Get()
		if res.IsFilter {
			configureFilterFocusRing(tok, elem, readVisualDisabled())
		} else {
			tok.ConfigureFocusRing(elem, false).FocusRingOffset(1)
		}
	})

	return readers.Memo(func() s.Color {
		return faceMemo.Get().Cutout
	})
}
