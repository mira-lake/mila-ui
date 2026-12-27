package toolbarcore

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

func rgbaComposite(fg, bg colorcore.RGBA8) colorcore.RGBA8 {
	if fg.A == 255 {
		return fg
	}
	if fg.A == 0 {
		bg.A = 255
		return bg
	}
	comp, _, _, _ := colorcore.CompositeOver(fg, bg)
	return comp
}

func rgbaContrastRatio(fg, bg colorcore.RGBA8) float64 {
	if fg.A < 255 {
		fg = rgbaComposite(fg, bg)
	}
	l1 := colorcore.RelativeLuminance(fg)
	l2 := colorcore.RelativeLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func contrastInk(bg, light, dark colorcore.RGBA8) colorcore.RGBA8 {
	if rgbaContrastRatio(light, bg) >= rgbaContrastRatio(dark, bg) {
		return light
	}
	return dark
}

// InlineFacePalette carries the resolved theme color slots consumed by inline
// toolbar actions, toggles, and compact switches.
type InlineFacePalette struct {
	SurfaceCanvas           colorcore.RGBA8
	SurfaceBase             colorcore.RGBA8
	SurfaceRaised           colorcore.RGBA8
	SurfaceHover            colorcore.RGBA8
	SurfacePressed          colorcore.RGBA8
	BorderSubtle            colorcore.RGBA8
	TextPrimary             colorcore.RGBA8
	DisabledSurface         colorcore.RGBA8
	DisabledBorder          colorcore.RGBA8
	DisabledText            colorcore.RGBA8
	DangerText              colorcore.RGBA8
	DangerSurface           colorcore.RGBA8
	GhostHover              colorcore.RGBA8
	GhostPressed            colorcore.RGBA8
	DangerSurfaceHover      colorcore.RGBA8
	DangerSurfacePressed    colorcore.RGBA8
	SelectionSurface        colorcore.RGBA8
	SelectionSurfaceHover   colorcore.RGBA8
	SelectionSurfacePressed colorcore.RGBA8
	SelectionBorder         colorcore.RGBA8
	SelectionMark           colorcore.RGBA8
	SelectionText           colorcore.RGBA8
	Primary                 colorcore.RGBA8
	PrimaryHover            colorcore.RGBA8
	PrimaryPressed          colorcore.RGBA8
}

// InlineFaceInput holds the per-frame visual state flags for one inline item.
type InlineFaceInput struct {
	Variant         ItemVariant
	ButtonVariant   ButtonVariant
	Danger          bool
	Disabled        bool
	Unavailable     bool
	IconOnly        bool
	Toggled         bool
	Open            bool
	Hovered         bool
	Pressed         bool
	Chrome          bool
	DarkMode        bool
	StrokeElevation bool
}

// InlineFaceResult describes the style overrides and badge cutout color for
// one inline toolbar item.
type InlineFaceResult struct {
	IsFilter    bool
	ApplyBg     bool
	ApplyBorder bool
	ApplyText   bool
	Background  colorcore.RGBA8
	Border      colorcore.RGBA8
	Text        colorcore.RGBA8
	Cutout      colorcore.RGBA8
}

// subtleToolbarFill selects the resting surface for VariantSubtle toolbar items.
func subtleToolbarFill(surfaceBase, surfaceRaised, surfaceCanvas colorcore.RGBA8, chrome, darkMode bool) colorcore.RGBA8 {
	if !chrome {
		return surfaceBase
	}
	if darkMode {
		return surfaceRaised
	}
	return surfaceCanvas
}

// ResolveInlineFace resolves background, border, ink, and corner-badge cutout
// colors for an inline toolbar button, toggle, or submenu trigger.
func ResolveInlineFace(pal InlineFacePalette, in InlineFaceInput) InlineFaceResult {
	restingCutout := pal.SurfaceCanvas
	if in.Chrome {
		restingCutout = pal.SurfaceBase
	}

	if in.Variant == VariantFilter && !in.Danger {
		return InlineFaceResult{IsFilter: true, Cutout: restingCutout}
	}

	// Keep the shared disabled face and its cutout underneath corner badges.
	if in.Disabled {
		if in.Toggled {
			return InlineFaceResult{
				ApplyBg:     true,
				ApplyBorder: true,
				Background:  pal.DisabledSurface,
				Border:      pal.DisabledBorder,
				Cutout:      rgbaComposite(pal.DisabledSurface, restingCutout),
			}
		}
		if in.ButtonVariant == ButtonQuiet || (in.IconOnly && in.ButtonVariant != ButtonPrimary) {
			return InlineFaceResult{Cutout: restingCutout}
		}
		return InlineFaceResult{Cutout: rgbaComposite(pal.DisabledSurface, restingCutout)}
	}

	// Preserve subtle surface & hairline border even for icon-only VariantSubtle items.
	if in.Variant == VariantSubtle && !in.Danger && !in.Toggled {
		bg := subtleToolbarFill(pal.SurfaceBase, pal.SurfaceRaised, pal.SurfaceCanvas, in.Chrome, in.DarkMode)
		base := restingCutout
		cutout := bg
		if !in.Unavailable {
			if in.Open || in.Pressed {
				bg = pal.SurfacePressed
				cutout = rgbaComposite(pal.SurfacePressed, base)
			} else if in.Hovered {
				bg = pal.SurfaceHover
				cutout = rgbaComposite(pal.SurfaceHover, base)
			}
		}
		return InlineFaceResult{
			ApplyBg:     true,
			ApplyBorder: true,
			ApplyText:   true,
			Background:  bg,
			Border:      pal.BorderSubtle,
			Text:        pal.TextPrimary,
			Cutout:      cutout,
		}
	}

	if (in.Danger || in.Variant == VariantDanger) && in.IconOnly && !in.Toggled {
		bg := colorcore.RGBA8{}
		if !in.Unavailable {
			if in.Open || in.Pressed {
				bg = pal.DangerSurfacePressed
			} else if in.Hovered {
				bg = pal.DangerSurfaceHover
			}
		}
		return InlineFaceResult{
			ApplyBg:     true,
			ApplyBorder: true,
			ApplyText:   true,
			Background:  bg,
			Border:      colorcore.RGBA8{},
			Text:        pal.DangerText,
			Cutout:      rgbaComposite(bg, restingCutout),
		}
	}

	if in.Toggled {
		fill, rim := pal.SelectionSurface, pal.SelectionBorder
		if in.StrokeElevation {
			fill, rim = pal.SelectionSurfaceHover, pal.SelectionMark
		}
		if !in.Unavailable {
			switch {
			case in.Pressed:
				fill = pal.SelectionSurfacePressed
			case in.Hovered:
				fill = pal.SelectionSurfaceHover
				if in.StrokeElevation {
					fill = pal.SelectionSurfacePressed
				}
			}
		}
		ink := pal.SelectionText
		if in.Unavailable {
			ink, rim = pal.DisabledText, pal.DisabledBorder
		}
		return InlineFaceResult{
			ApplyBg:     true,
			ApplyBorder: true,
			ApplyText:   true,
			Background:  fill,
			Border:      rim,
			Text:        ink,
			Cutout:      rgbaComposite(fill, restingCutout),
		}
	}

	if in.Open && !in.Unavailable {
		bg := pal.SurfacePressed
		if in.ButtonVariant == ButtonPrimary {
			bg = pal.PrimaryPressed
		}
		return InlineFaceResult{
			ApplyBg:    true,
			Background: bg,
			Cutout:     rgbaComposite(bg, restingCutout),
		}
	}

	if in.ButtonVariant == ButtonPrimary {
		if !in.Unavailable && in.Pressed {
			return InlineFaceResult{Cutout: pal.PrimaryPressed}
		}
		if !in.Unavailable && in.Hovered {
			return InlineFaceResult{Cutout: pal.PrimaryHover}
		}
		return InlineFaceResult{Cutout: pal.Primary}
	}

	var base colorcore.RGBA8
	hover, press := pal.GhostHover, pal.GhostPressed
	if in.ButtonVariant == ButtonDanger {
		base, hover, press = pal.DangerSurface, pal.DangerSurfaceHover, pal.DangerSurfacePressed
	}
	if !in.Unavailable {
		if in.Pressed {
			base = press
		} else if in.Hovered {
			base = hover
		}
	}
	return InlineFaceResult{Cutout: rgbaComposite(base, restingCutout)}
}

// SwitchFaceInput holds the visual state flags for an inline switch button.
type SwitchFaceInput struct {
	Subtle      bool
	Unavailable bool
	Hovered     bool
	Pressed     bool
	Chrome      bool
	DarkMode    bool
}

// ResolveSwitchFace resolves background, optional border, ink, and cutout
// colors for an inline toolbar switch control.
func ResolveSwitchFace(pal InlineFacePalette, in SwitchFaceInput) InlineFaceResult {
	bg := colorcore.RGBA8{}
	cutout := pal.SurfaceCanvas
	if in.Chrome {
		cutout = pal.SurfaceBase
	}
	base := cutout
	var border colorcore.RGBA8
	applyBorder := false
	if in.Subtle {
		bg = subtleToolbarFill(pal.SurfaceBase, pal.SurfaceRaised, pal.SurfaceCanvas, in.Chrome, in.DarkMode)
		cutout = rgbaComposite(bg, base)
		border = pal.BorderSubtle
		applyBorder = true
	}
	if !in.Unavailable {
		if in.Pressed {
			bg = pal.SurfacePressed
			cutout = rgbaComposite(pal.SurfacePressed, base)
		} else if in.Hovered {
			bg = pal.SurfaceHover
			cutout = rgbaComposite(pal.SurfaceHover, base)
		}
	}
	ink := pal.TextPrimary
	if in.Unavailable {
		ink = pal.DisabledText
		if in.Subtle {
			bg = pal.DisabledSurface
			cutout = rgbaComposite(bg, base)
			border = pal.DisabledBorder
			applyBorder = true
		}
	}
	return InlineFaceResult{
		ApplyBg:     true,
		ApplyBorder: applyBorder,
		ApplyText:   true,
		Background:  bg,
		Border:      border,
		Text:        ink,
		Cutout:      cutout,
	}
}

// OverflowFacePalette carries the theme color slots for overflow and cascaded
// submenu rows.
type OverflowFacePalette struct {
	TextPrimary    colorcore.RGBA8
	TextMuted      colorcore.RGBA8
	SurfaceOverlay colorcore.RGBA8
	SurfaceCanvas  colorcore.RGBA8
	SurfaceHover   colorcore.RGBA8
	SurfacePressed colorcore.RGBA8
	SurfaceInset   colorcore.RGBA8
	DangerText     colorcore.RGBA8
	DangerFill     colorcore.RGBA8
	OnDangerFill   colorcore.RGBA8
	DangerOnFill   colorcore.RGBA8
	SelectionMark  colorcore.RGBA8
	DisabledText   colorcore.RGBA8
	DisabledIcon   colorcore.RGBA8
}

// OverflowFaceInput carries the state and optional custom highlight for one
// overflow or submenu row.
type OverflowFaceInput struct {
	Danger             bool
	IsSwitch           bool
	Disabled           bool
	Highlighted        bool
	Pressed            bool
	FlatResting        bool
	HasHighlight       bool
	HighlightBg        colorcore.RGBA8
	HighlightText      colorcore.RGBA8
	ContrastNormalText float64
}

// OverflowFaceResult holds the resolved foreground, secondary ink, checkmark,
// cutout, and optional row background for one overflow or submenu row.
type OverflowFaceResult struct {
	ApplyBackground     bool
	Background          colorcore.RGBA8
	Foreground          colorcore.RGBA8
	Secondary           colorcore.RGBA8
	Mark                colorcore.RGBA8
	Cutout              colorcore.RGBA8
	UseRawHighlightBg   bool
	UseRawHighlightText bool
}

// ResolveOverflowFace resolves row surface, ink, and WCAG automatic contrast
// ink fallback for an overflow or cascaded submenu entry.
func ResolveOverflowFace(pal OverflowFacePalette, in OverflowFaceInput) OverflowFaceResult {
	fg, secondary := pal.TextPrimary, pal.TextMuted
	panelBg := rgbaComposite(pal.SurfaceOverlay, pal.SurfaceCanvas)
	cutout := panelBg
	danger := in.Danger && !in.IsSwitch
	customHighlight := in.HasHighlight && (in.HighlightBg.A != 0 || in.HighlightText.A != 0)
	if danger {
		fg = pal.DangerText
	}

	var bg colorcore.RGBA8
	applyBg := false
	useRawHighlightBg := false
	useRawHighlightText := false
	if in.Highlighted && !in.Disabled && !in.FlatResting {
		cutout = rgbaComposite(pal.SurfaceHover, panelBg)
		if in.Pressed {
			cutout = rgbaComposite(pal.SurfacePressed, panelBg)
		}
		if danger {
			cutout = pal.DangerFill
			fg, secondary = pal.OnDangerFill, pal.OnDangerFill
			bg = cutout
			applyBg = true
		}
		if customHighlight {
			if in.HighlightBg.A != 0 {
				whitePole := pal.DangerOnFill
				darkPole := contrastInk(whitePole, pal.TextPrimary, pal.SurfaceInset)
				resolvedBg, resolvedFg := colorcore.ResolveCustomHighlight(
					panelBg,
					panelBg,
					in.HighlightBg,
					in.HighlightText,
					bg,
					fg,
					whitePole,
					darkPole,
					in.ContrastNormalText,
				)
				cutout = rgbaComposite(resolvedBg, panelBg)
				// Give automatic ink a known background even on a translucent panel.
				if in.HighlightText.A == 0 {
					resolvedBg = cutout
				}
				bg = resolvedBg
				fg = resolvedFg
				applyBg = true
				useRawHighlightBg = in.HighlightText.A != 0 && resolvedBg == in.HighlightBg
				useRawHighlightText = in.HighlightText.A != 0 && resolvedFg == in.HighlightText
			} else if in.HighlightText.A != 0 {
				fg = in.HighlightText
				useRawHighlightText = true
			}
			secondary = fg
		}
	}

	mark := pal.SelectionMark
	if in.Disabled {
		fg, secondary, mark = pal.DisabledText, pal.DisabledText, pal.DisabledIcon
		useRawHighlightBg = false
		useRawHighlightText = false
	} else if (danger || customHighlight) && in.Highlighted && !in.FlatResting {
		mark = fg
	}
	return OverflowFaceResult{
		ApplyBackground:     applyBg,
		Background:          bg,
		Foreground:          fg,
		Secondary:           secondary,
		Mark:                mark,
		Cutout:              cutout,
		UseRawHighlightBg:   useRawHighlightBg,
		UseRawHighlightText: useRawHighlightText,
	}
}

// FilterFaceInput carries visual state flags for a VariantFilter item.
type FilterFaceInput struct {
	Disabled        bool
	Selected        bool
	Open            bool
	Hovered         bool
	Pressed         bool
	Focused         bool
	FocusVisible    bool
	StrokeElevation bool
	FocusOffset     float32
	FocusWidth      float32
	StrongBorderW   float32
	ControlRadius   float32
}

// FilterWashKind selects which wash token fills behind an interactive filter item.
type FilterWashKind uint8

const (
	// FilterWashNone omits any wash fill.
	FilterWashNone FilterWashKind = iota
	// FilterWashSurfaceHover uses Surface.Hover.
	FilterWashSurfaceHover
	// FilterWashSurfacePressed uses Surface.Pressed.
	FilterWashSurfacePressed
	// FilterWashSelection uses Selection.Surface.
	FilterWashSelection
	// FilterWashSelectionHover uses Selection.SurfaceHover.
	FilterWashSelectionHover
	// FilterWashSelectionPressed uses Selection.SurfacePressed.
	FilterWashSelectionPressed
)

// FilterFaceResult holds resolved ink, wash, underline, and OLED focus geometry
// decisions for a VariantFilter item.
type FilterFaceResult struct {
	PrimaryInk      bool
	DisabledInk     bool
	Wash            FilterWashKind
	ShowUnderline   bool
	DisabledMark    bool
	PaintOLEDFocus  bool
	OLEDFocusWidth  float32
	OLEDFocusExpand float32
	OLEDFocusRadius float32
}

// ResolveFilterFace computes visual state and OLED focus-ring geometry for a
// VariantFilter toolbar item.
func ResolveFilterFace(in FilterFaceInput) FilterFaceResult {
	res := FilterFaceResult{
		DisabledInk:   in.Disabled,
		PrimaryInk:    !in.Disabled && (in.Selected || in.Open || in.Hovered || in.Focused),
		ShowUnderline: in.Selected || in.Open,
		DisabledMark:  in.Disabled,
	}
	if !in.StrokeElevation && !in.Disabled && (in.Selected || in.Open || in.Hovered || in.Pressed) {
		switch {
		case in.Selected || in.Open:
			switch {
			case in.Pressed:
				res.Wash = FilterWashSelectionPressed
			case in.Hovered:
				res.Wash = FilterWashSelectionHover
			default:
				res.Wash = FilterWashSelection
			}
		case in.Pressed:
			res.Wash = FilterWashSurfacePressed
		default:
			res.Wash = FilterWashSurfaceHover
		}
	}
	if res.ShowUnderline && in.StrokeElevation && !in.Disabled && in.FocusVisible {
		w := kernelbase.ClampNonNeg32(in.FocusWidth)
		if w <= 0 {
			w = kernelbase.ClampNonNeg32(in.StrongBorderW)
		}
		offset := kernelbase.FiniteOrZero32(in.FocusOffset)
		expand := offset + w
		if !kernelbase.IsFinite32(expand) {
			expand = w
		}
		radius := kernelbase.ClampNonNeg32(in.ControlRadius)
		ringRadius := radius + expand
		if !kernelbase.IsFinite32(ringRadius) || ringRadius < 0 {
			ringRadius = 0
		}
		res.PaintOLEDFocus = true
		res.OLEDFocusWidth = w
		res.OLEDFocusExpand = expand
		res.OLEDFocusRadius = ringRadius
	}
	return res
}

// FilterUnderlineGeometry returns the centered selection underline rectangle
// inside a filter button's bounds, or ok=false when the button is too narrow
// or has non-finite/overflowing coordinates.
func FilterUnderlineGeometry(x, y, w, h float32) (ux, uy, uw, uh, radius float32, ok bool) {
	if !kernelbase.IsFinite32(x) || !kernelbase.IsFinite32(y) || !kernelbase.IsFinite32(w) || !kernelbase.IsFinite32(h) || h < 4 {
		return 0, 0, 0, 0, 0, false
	}
	uw = min(float32(24), w-10)
	if !kernelbase.PosFinite32(uw) {
		return 0, 0, 0, 0, 0, false
	}
	ux = x + (w-uw)/2
	uy = y + h - 4
	if !kernelbase.IsFinite32(ux) || !kernelbase.IsFinite32(uy) {
		return 0, 0, 0, 0, 0, false
	}
	return ux, uy, uw, 1.75, 0.875, true
}
