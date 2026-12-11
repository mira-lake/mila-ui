package toolbarcore

// ColorOps supplies color composition and contrast primitives from the UI
// shell while keeping toolbarcore strictly standard-library-only.
type ColorOps[C any] struct {
	Transparent   C
	Alpha         func(C) uint8
	Composite     func(fg, bg C) C
	ContrastInk   func(bg, light, dark C) C
	ContrastRatio func(fg, bg C) float64
	OnFillFor     func(seed C) C
}

// InlineFacePalette carries the resolved theme color slots consumed by inline
// toolbar actions, toggles, and compact switches.
type InlineFacePalette[C any] struct {
	SurfaceCanvas           C
	SurfaceBase             C
	SurfaceRaised           C
	SurfaceHover            C
	SurfacePressed          C
	BorderSubtle            C
	TextPrimary             C
	DisabledSurface         C
	DisabledBorder          C
	DisabledText            C
	DangerText              C
	DangerSurfaceHover      C
	DangerSurfacePressed    C
	SelectionSurface        C
	SelectionSurfaceHover   C
	SelectionSurfacePressed C
	SelectionBorder         C
	SelectionMark           C
	SelectionText           C
	Primary                 C
	PrimaryHover            C
	PrimaryPressed          C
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
type InlineFaceResult[C any] struct {
	IsFilter    bool
	ApplyBg     bool
	ApplyBorder bool
	ApplyText   bool
	Background  C
	Border      C
	Text        C
	Cutout      C
}

// subtleToolbarFill selects the resting surface for VariantSubtle toolbar items.
func subtleToolbarFill[C any](surfaceBase, surfaceRaised, surfaceCanvas C, chrome, darkMode bool) C {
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
func ResolveInlineFace[C any](ops ColorOps[C], pal InlineFacePalette[C], in InlineFaceInput) InlineFaceResult[C] {
	restingCutout := pal.SurfaceCanvas
	if in.Chrome {
		restingCutout = pal.SurfaceBase
	}

	if in.Variant == VariantFilter && !in.Danger {
		return InlineFaceResult[C]{IsFilter: true, Cutout: restingCutout}
	}

	// Keep the shared disabled face and its cutout underneath corner badges.
	if in.Disabled {
		if in.Toggled {
			return InlineFaceResult[C]{
				ApplyBg:     true,
				ApplyBorder: true,
				Background:  pal.DisabledSurface,
				Border:      pal.DisabledBorder,
				Cutout:      ops.Composite(pal.DisabledSurface, restingCutout),
			}
		}
		if in.ButtonVariant == ButtonQuiet || (in.IconOnly && in.ButtonVariant != ButtonPrimary) {
			return InlineFaceResult[C]{Cutout: restingCutout}
		}
		return InlineFaceResult[C]{Cutout: ops.Composite(pal.DisabledSurface, restingCutout)}
	}

	// Preserve subtle surface & hairline border even for icon-only VariantSubtle items.
	if in.Variant == VariantSubtle && !in.Danger && !in.Toggled {
		bg := subtleToolbarFill(pal.SurfaceBase, pal.SurfaceRaised, pal.SurfaceCanvas, in.Chrome, in.DarkMode)
		base := restingCutout
		cutout := bg
		if !in.Unavailable {
			if in.Open || in.Pressed {
				bg = pal.SurfacePressed
				cutout = ops.Composite(pal.SurfacePressed, base)
			} else if in.Hovered {
				bg = pal.SurfaceHover
				cutout = ops.Composite(pal.SurfaceHover, base)
			}
		}
		return InlineFaceResult[C]{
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
		bg := ops.Transparent
		if !in.Unavailable {
			if in.Open || in.Pressed {
				bg = pal.DangerSurfacePressed
			} else if in.Hovered {
				bg = pal.DangerSurfaceHover
			}
		}
		return InlineFaceResult[C]{
			ApplyBg:     true,
			ApplyBorder: true,
			ApplyText:   true,
			Background:  bg,
			Border:      ops.Transparent,
			Text:        pal.DangerText,
			Cutout:      ops.Composite(bg, restingCutout),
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
		return InlineFaceResult[C]{
			ApplyBg:     true,
			ApplyBorder: true,
			ApplyText:   true,
			Background:  fill,
			Border:      rim,
			Text:        ink,
			Cutout:      ops.Composite(fill, restingCutout),
		}
	}

	if in.Open && !in.Unavailable {
		bg := pal.SurfacePressed
		if in.ButtonVariant == ButtonPrimary {
			bg = pal.PrimaryPressed
		}
		return InlineFaceResult[C]{
			ApplyBg:    true,
			Background: bg,
			Cutout:     ops.Composite(bg, restingCutout),
		}
	}

	if in.ButtonVariant == ButtonPrimary {
		if !in.Unavailable && in.Pressed {
			return InlineFaceResult[C]{Cutout: pal.PrimaryPressed}
		}
		if !in.Unavailable && in.Hovered {
			return InlineFaceResult[C]{Cutout: pal.PrimaryHover}
		}
		return InlineFaceResult[C]{Cutout: pal.Primary}
	}

	if !in.Unavailable {
		if in.Pressed {
			return InlineFaceResult[C]{Cutout: ops.Composite(pal.SurfacePressed, restingCutout)}
		}
		if in.Hovered {
			return InlineFaceResult[C]{Cutout: ops.Composite(pal.SurfaceHover, restingCutout)}
		}
	}
	return InlineFaceResult[C]{Cutout: restingCutout}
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
func ResolveSwitchFace[C any](ops ColorOps[C], pal InlineFacePalette[C], in SwitchFaceInput) InlineFaceResult[C] {
	bg := ops.Transparent
	cutout := pal.SurfaceCanvas
	if in.Chrome {
		cutout = pal.SurfaceBase
	}
	base := cutout
	var border C
	applyBorder := false
	if in.Subtle {
		bg = subtleToolbarFill(pal.SurfaceBase, pal.SurfaceRaised, pal.SurfaceCanvas, in.Chrome, in.DarkMode)
		cutout = ops.Composite(bg, base)
		border = pal.BorderSubtle
		applyBorder = true
	}
	if !in.Unavailable {
		if in.Pressed {
			bg = pal.SurfacePressed
			cutout = ops.Composite(pal.SurfacePressed, base)
		} else if in.Hovered {
			bg = pal.SurfaceHover
			cutout = ops.Composite(pal.SurfaceHover, base)
		}
	}
	ink := pal.TextPrimary
	if in.Unavailable {
		ink = pal.DisabledText
		if in.Subtle {
			bg = pal.DisabledSurface
			cutout = ops.Composite(bg, base)
			border = pal.DisabledBorder
			applyBorder = true
		}
	}
	return InlineFaceResult[C]{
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
type OverflowFacePalette[C any] struct {
	TextPrimary    C
	TextMuted      C
	SurfaceOverlay C
	SurfaceCanvas  C
	SurfaceHover   C
	SurfacePressed C
	SurfaceInset   C
	DangerText     C
	DangerFill     C
	OnDangerFill   C
	DangerOnFill   C
	SelectionMark  C
	DisabledText   C
	DisabledIcon   C
}

// OverflowFaceInput carries the state and optional custom highlight for one
// overflow or submenu row.
type OverflowFaceInput[C any] struct {
	Danger             bool
	IsSwitch           bool
	Disabled           bool
	Highlighted        bool
	Pressed            bool
	FlatResting        bool
	HasHighlight       bool
	HighlightBg        C
	HighlightText      C
	ContrastNormalText float64
}

// OverflowFaceResult holds the resolved foreground, secondary ink, checkmark,
// cutout, and optional row background for one overflow or submenu row.
type OverflowFaceResult[C any] struct {
	ApplyBackground bool
	Background      C
	Foreground      C
	Secondary       C
	Mark            C
	Cutout          C
}

// ResolveOverflowFace resolves row surface, ink, and WCAG automatic contrast
// ink fallback for an overflow or cascaded submenu entry.
func ResolveOverflowFace[C any](ops ColorOps[C], pal OverflowFacePalette[C], in OverflowFaceInput[C]) OverflowFaceResult[C] {
	fg, secondary := pal.TextPrimary, pal.TextMuted
	cutout := pal.SurfaceOverlay
	danger := in.Danger && !in.IsSwitch
	customHighlight := in.HasHighlight && (ops.Alpha(in.HighlightBg) != 0 || ops.Alpha(in.HighlightText) != 0)
	if danger {
		fg = pal.DangerText
	}

	var bg C
	applyBg := false
	if in.Highlighted && !in.Disabled && !in.FlatResting {
		cutout = ops.Composite(pal.SurfaceHover, pal.SurfaceOverlay)
		if in.Pressed {
			cutout = ops.Composite(pal.SurfacePressed, pal.SurfaceOverlay)
		}
		if danger {
			cutout = pal.DangerFill
			fg, secondary = pal.OnDangerFill, pal.OnDangerFill
			bg = cutout
			applyBg = true
		}
		if customHighlight {
			if ops.Alpha(in.HighlightBg) != 0 {
				fill := in.HighlightBg
				cutout = ops.Composite(fill, ops.Composite(pal.SurfaceOverlay, pal.SurfaceCanvas))
				// Give automatic ink a known background even on a translucent panel.
				if ops.Alpha(in.HighlightText) == 0 {
					fill = cutout
					light := pal.DangerOnFill
					dark := ops.ContrastInk(light, pal.TextPrimary, pal.SurfaceInset)
					fg = ops.ContrastInk(cutout, light, dark)
					if ops.ContrastRatio(fg, cutout) < in.ContrastNormalText {
						fg = ops.ContrastInk(cutout, light, ops.OnFillFor(light))
					}
				}
				bg = fill
				applyBg = true
			}
			if ops.Alpha(in.HighlightText) != 0 {
				fg = in.HighlightText
			}
			secondary = fg
		}
	}

	mark := pal.SelectionMark
	if in.Disabled {
		fg, secondary, mark = pal.DisabledText, pal.DisabledText, pal.DisabledIcon
	} else if (danger || customHighlight) && in.Highlighted && !in.FlatResting {
		mark = fg
	}
	return OverflowFaceResult[C]{
		ApplyBackground: applyBg,
		Background:      bg,
		Foreground:      fg,
		Secondary:       secondary,
		Mark:            mark,
		Cutout:          cutout,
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
		w := nonNegFinite32(in.FocusWidth)
		if w <= 0 {
			w = nonNegFinite32(in.StrongBorderW)
		}
		offset := in.FocusOffset
		if !isFinite32(offset) {
			offset = 0
		}
		expand := offset + w
		if !isFinite32(expand) {
			expand = w
		}
		radius := nonNegFinite32(in.ControlRadius)
		ringRadius := radius + expand
		if !isFinite32(ringRadius) || ringRadius < 0 {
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
	if !isFinite32(x) || !isFinite32(y) || !isFinite32(w) || !isFinite32(h) {
		return 0, 0, 0, 0, 0, false
	}
	uw = min(float32(24), w-10)
	if !isFinite32(uw) || uw <= 0 {
		return 0, 0, 0, 0, 0, false
	}
	ux = x + (w-uw)/2
	uy = y + h - 4
	if !isFinite32(ux) || !isFinite32(uy) {
		return 0, 0, 0, 0, 0, false
	}
	return ux, uy, uw, 1.75, 0.875, true
}
