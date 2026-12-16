package menucore

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

const (
	// contrastNormalText is the WCAG 2.1 AA minimum ratio for body/UI text.
	contrastNormalText = 4.5
	// contrastNonText is the WCAG 1.4.11 minimum ratio for icons, marks, and edges.
	contrastNonText = 3.0
	// edgeLabelMinContrast ensures the advancing hold edge stays distinct from
	// label ink so strokes remain readable as the edge passes behind text.
	edgeLabelMinContrast = 1.30
	// dualEdgeMinContrast pairs a light and dark stripe with >= 9:1 mutual
	// contrast so max(CR(edge, B), CR(edgeBack, B)) >= 3:1 over every backdrop B.
	dualEdgeMinContrast = 9.0
)

var (
	rgbaWhite = colorcore.RGBA8{R: 255, G: 255, B: 255, A: 255}
	rgbaBlack = colorcore.RGBA8{A: 255}
)

func rgbaMix(a, b colorcore.RGBA8, t float32) colorcore.RGBA8 {
	ct := kernelbase.Clamp32(t, 0, 1)
	ch := func(x, y uint8) uint8 {
		return uint8(float32(x)*(1-ct) + float32(y)*ct + .5)
	}
	return colorcore.RGBA8{
		R: ch(a.R, b.R),
		G: ch(a.G, b.G),
		B: ch(a.B, b.B),
		A: ch(a.A, b.A),
	}
}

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

func rgbaContrastPole(bg colorcore.RGBA8) colorcore.RGBA8 {
	if rgbaContrastRatio(rgbaWhite, bg) >= rgbaContrastRatio(rgbaBlack, bg) {
		return rgbaWhite
	}
	return rgbaBlack
}

func rgbaFitInk(preferred, backdrop colorcore.RGBA8, minContrast float64, fallback colorcore.RGBA8) colorcore.RGBA8 {
	if rgbaContrastRatio(preferred, backdrop) >= minContrast {
		return preferred
	}
	pole := rgbaContrastPole(backdrop)
	if rgbaContrastRatio(pole, backdrop) < minContrast {
		return pole
	}
	preferred.A = 255
	if rgbaContrastRatio(preferred, backdrop) >= minContrast {
		return preferred
	}
	end := pole
	lum := colorcore.RelativeLuminance(backdrop)
	if fallback.A == 255 && rgbaContrastRatio(fallback, backdrop) >= minContrast &&
		(colorcore.RelativeLuminance(pole) > lum) == (colorcore.RelativeLuminance(fallback) > lum) {
		end = fallback
	}
	lo, hi := float32(0), float32(1)
	best := end
	for range 12 {
		mid := (lo + hi) * 0.5
		if cand := rgbaMix(preferred, end, mid); rgbaContrastRatio(cand, backdrop) >= minContrast {
			best, hi = cand, mid
		} else {
			lo = mid
		}
	}
	return best
}

func contrastInk(bg, light, dark colorcore.RGBA8) colorcore.RGBA8 {
	if rgbaContrastRatio(light, bg) >= rgbaContrastRatio(dark, bg) {
		return light
	}
	return dark
}

func fitAnimatedInk(surface, offInk, onInk colorcore.RGBA8, minContrast float64) colorcore.RGBA8 {
	preferred := contrastInk(surface, offInk, onInk)
	return rgbaFitInk(preferred, surface, minContrast, colorcore.RGBA8{})
}

func fitSupportingInk(preferred, backdrop, selectionText colorcore.RGBA8, fitSupporting bool) colorcore.RGBA8 {
	if fitSupporting {
		return rgbaFitInk(preferred, backdrop, contrastNormalText, selectionText)
	}
	return preferred
}

func disabledOverlayBackdrop(surfaceOverlay, surfaceCanvas, backdrop colorcore.RGBA8) colorcore.RGBA8 {
	if surfaceOverlay.A < 255 {
		return rgbaComposite(surfaceOverlay, rgbaContrastPole(surfaceCanvas))
	}
	return backdrop
}

func resolveDisabledInks(disabledText, disabledIcon, textMuted, surfaceOverlay, surfaceCanvas, backdrop colorcore.RGBA8) (text, icon colorcore.RGBA8) {
	backdrop = disabledOverlayBackdrop(surfaceOverlay, surfaceCanvas, backdrop)
	text = rgbaFitInk(disabledText, backdrop, contrastNonText, textMuted)
	icon = rgbaFitInk(disabledIcon, backdrop, contrastNonText, textMuted)
	return text, icon
}

func resolveDisabledDescriptionInk(textMuted, textPrimary, surfaceOverlay, surfaceCanvas, backdrop colorcore.RGBA8) colorcore.RGBA8 {
	backdrop = disabledOverlayBackdrop(surfaceOverlay, surfaceCanvas, backdrop)
	return rgbaFitInk(textMuted, backdrop, contrastNormalText, textPrimary)
}

// ItemStylePalette carries the theme surface/text/border colors needed to style
// a native menu item row and compute its cutout backdrop.
type ItemStylePalette struct {
	SurfaceCanvas      colorcore.RGBA8
	SurfaceOverlay     colorcore.RGBA8
	SurfaceHover       colorcore.RGBA8
	SurfacePressed     colorcore.RGBA8
	SelectionSurface   colorcore.RGBA8
	SelectionHover     colorcore.RGBA8
	SelectionPressed   colorcore.RGBA8
	SelectionBorder    colorcore.RGBA8
	BorderStrong       colorcore.RGBA8
	TextPrimary        colorcore.RGBA8
	TextMuted          colorcore.RGBA8
	DisabledText       colorcore.RGBA8
	DisabledIcon       colorcore.RGBA8
	StrokeElevation    bool
	FlatRestingSurface bool
}

// ItemStyleResult holds the resolved surface fill, avatar/badge cutout surface,
// base text color, and optional OLED highlight stroke for one menu item.
type ItemStyleResult struct {
	Fill        colorcore.RGBA8
	Cutout      colorcore.RGBA8
	TextColor   colorcore.RGBA8
	StrokeEdge  colorcore.RGBA8
	DrawStroke  bool
	ClearBorder bool
}

func interactiveSurface(p *ItemStylePalette, selected, highlighted, pressed bool) colorcore.RGBA8 {
	switch {
	case selected && pressed:
		return p.SelectionPressed
	case selected && highlighted:
		return p.SelectionHover
	case selected:
		return p.SelectionSurface
	case pressed:
		return p.SurfacePressed
	case highlighted:
		return p.SurfaceHover
	default:
		if p.FlatRestingSurface {
			return p.SurfaceCanvas
		}
		return colorcore.RGBA8{}
	}
}

// ResolveItemStyle resolves a menu item's resting, selected, highlighted,
// pressed, and disabled surface/cutout/text styling, preserving pure-black
// OLED stroke elevation borders without tinting the row interior.
func ResolveItemStyle(p *ItemStylePalette, selected, highlighted, pressed, disabled bool) ItemStyleResult {
	effHighlighted := highlighted && !disabled
	effPressed := pressed && !disabled
	var res ItemStyleResult
	if p.StrokeElevation {
		res.Fill = p.SurfaceCanvas
		res.Cutout = p.SurfaceCanvas
		if effPressed || effHighlighted {
			res.DrawStroke = true
			res.StrokeEdge = p.BorderStrong
			if effPressed {
				res.StrokeEdge = p.SelectionBorder
			}
		}
	} else {
		fill := interactiveSurface(p, selected, effHighlighted, effPressed)
		res.Fill = fill
		res.ClearBorder = !selected
		if selected || effHighlighted || effPressed {
			res.Cutout = rgbaComposite(fill, p.SurfaceOverlay)
		} else {
			res.Cutout = p.SurfaceOverlay
		}
	}
	if disabled {
		res.TextColor, _ = resolveDisabledInks(p.DisabledText, p.DisabledIcon, p.TextMuted, p.SurfaceOverlay, p.SurfaceCanvas, res.Cutout)
	} else {
		res.TextColor = p.TextPrimary
	}
	return res
}

// EntryVisualPalette extends ItemStylePalette with semantic accents and danger
// surfaces used by full menu entry rendering.
type EntryVisualPalette struct {
	ItemStylePalette
	TextSecondary            colorcore.RGBA8
	ActionDangerText         colorcore.RGBA8
	ActionDangerSurfaceHover colorcore.RGBA8
	StatusDangerSurfaceHover colorcore.RGBA8
	StatusDangerMark         colorcore.RGBA8
	StatusDangerOnFill       colorcore.RGBA8
	StatusNeutralOnFill      colorcore.RGBA8
	StatusInfoText           colorcore.RGBA8
	SelectionText            colorcore.RGBA8
	SelectionMark            colorcore.RGBA8
	SurfaceInset             colorcore.RGBA8
}

// EntryVisualInput describes the per-entry visual state flags and optional
// caller highlight override.
type EntryVisualInput struct {
	Selected      bool
	Highlighted   bool
	Pressed       bool
	Disabled      bool
	Danger        bool
	Active        bool
	IsVisHidden   bool
	HasHighlight  bool
	HighlightBg   colorcore.RGBA8
	HighlightText colorcore.RGBA8
}

// EntryVisuals holds every resolved surface, cutout, backdrop, and ink color
// for rendering a menu entry.
type EntryVisuals struct {
	Fill                colorcore.RGBA8
	Cutout              colorcore.RGBA8
	Backdrop            colorcore.RGBA8
	Foreground          colorcore.RGBA8
	Secondary           colorcore.RGBA8
	Description         colorcore.RGBA8
	IconColor           colorcore.RGBA8
	CheckInk            colorcore.RGBA8
	FitSupporting       bool
	SetBackground       bool
	UseRawHighlightBg   bool
	UseRawHighlightText bool
}

func dangerContrastAcross(ink, darkest, brightest colorcore.RGBA8, floor float64) bool {
	lum := colorcore.RelativeLuminance(ink)
	return (lum <= colorcore.RelativeLuminance(darkest) || lum >= colorcore.RelativeLuminance(brightest)) &&
		rgbaContrastRatio(ink, darkest) >= floor && rgbaContrastRatio(ink, brightest) >= floor
}

// resolveDangerRowSurface keeps the danger wash when the label and hold edge
// stay legible across host backdrops, including under the hold progress wash.
func resolveDangerRowSurface(p *EntryVisualPalette) colorcore.RGBA8 {
	bg := p.ActionDangerSurfaceHover
	if bg.A == 255 || p.SurfaceOverlay.A == 255 {
		return bg
	}
	white := p.StatusNeutralOnFill
	black := rgbaContrastPole(white)
	dark := rgbaComposite(bg, rgbaComposite(p.SurfaceOverlay, black))
	light := rgbaComposite(bg, rgbaComposite(p.SurfaceOverlay, white))
	wash := p.StatusDangerSurfaceHover
	darkFilled, lightFilled := rgbaComposite(wash, dark), rgbaComposite(wash, light)
	if colorcore.RelativeLuminance(darkFilled) < colorcore.RelativeLuminance(dark) {
		dark = darkFilled
	}
	if colorcore.RelativeLuminance(lightFilled) > colorcore.RelativeLuminance(light) {
		light = lightFilled
	}
	fg, edge := p.ActionDangerText, p.StatusDangerMark
	if dangerContrastAcross(fg, dark, light, contrastNormalText) &&
		dangerContrastAcross(edge, dark, light, contrastNonText) &&
		edgeLabelContrast(fg, dark, light, edge) >= edgeLabelMinContrast {
		return bg
	}
	panelBg := rgbaComposite(p.SurfaceOverlay, p.SurfaceCanvas)
	return rgbaComposite(bg, panelBg)
}

// resolveMenuHighlight resolves host-supplied highlight colors against the
// row's fallback face and foreground ink so zero-alpha fields never paint
// transparent text, auto-selected text always meets WCAG AA (>= 4.5:1) across
// any backdrop, and item rendering agrees with hold-progress rendering.
func resolveMenuHighlight(p *EntryVisualPalette, hBg, hText, fallbackBg, fallbackFg colorcore.RGBA8) (bg, fg colorcore.RGBA8) {
	panelBg := rgbaComposite(p.SurfaceOverlay, p.SurfaceCanvas)
	whitePole := p.StatusDangerOnFill
	darkPole := contrastInk(whitePole, p.TextPrimary, p.SurfaceInset)
	return colorcore.ResolveCustomHighlight(
		panelBg,
		p.SurfaceOverlay,
		hBg,
		hText,
		fallbackBg,
		fallbackFg,
		whitePole,
		darkPole,
		contrastNormalText,
	)
}

// ResolveEntryVisuals computes all surface, cutout, backdrop, and ink colors
// for a menu entry row, handling danger/active/visibility-hidden semantics,
// host highlight overrides, translucent backdrop contrast fitting, and
// disabled readability.
func ResolveEntryVisuals(p *EntryVisualPalette, style ItemStyleResult, in EntryVisualInput) EntryVisuals {
	fill, cutout := style.Fill, style.Cutout
	foreground, secondary := p.TextPrimary, p.TextMuted
	iconColor := p.TextMuted
	highlighted := !in.Disabled && in.Highlighted
	if in.Danger {
		foreground = p.ActionDangerText
		iconColor = foreground
	} else if in.IsVisHidden {
		foreground = p.TextMuted
		secondary = p.TextMuted
		iconColor = p.TextMuted
	} else if in.Active {
		foreground = p.StatusInfoText
		secondary = p.StatusInfoText
		iconColor = p.StatusInfoText
	}
	setBackground := false
	useRawHighlightBg := false
	useRawHighlightText := false
	if highlighted && !p.FlatRestingSurface {
		if in.Danger {
			fill = resolveDangerRowSurface(p)
			cutout = rgbaComposite(fill, p.SurfaceOverlay)
			foreground = p.ActionDangerText
			secondary = p.TextSecondary
		}
		if in.HasHighlight {
			base := fill
			if in.Selected && !in.Danger {
				base = cutout
			}
			fill, foreground = resolveMenuHighlight(p, in.HighlightBg, in.HighlightText, base, foreground)
			cutout = rgbaComposite(fill, p.SurfaceOverlay)
			if in.HighlightBg.A > 0 && fill == in.HighlightBg {
				useRawHighlightBg = true
			}
			if in.HighlightText.A > 0 && foreground == in.HighlightText {
				useRawHighlightText = true
			}
			if in.HighlightBg.A > 0 || in.HighlightText.A > 0 {
				secondary = foreground
			}
		}
		setBackground = true
	}
	if highlighted {
		if in.IsVisHidden && !in.Danger && !in.HasHighlight {
			foreground = p.TextSecondary
			iconColor = p.TextSecondary
		} else if !in.Active {
			iconColor = foreground
		}
	}
	description := secondary
	if in.Disabled {
		disabledText, disabledIcon := resolveDisabledInks(p.DisabledText, p.DisabledIcon, p.TextMuted, p.SurfaceOverlay, p.SurfaceCanvas, cutout)
		foreground, secondary, iconColor = disabledText, disabledText, disabledIcon
		description = resolveDisabledDescriptionInk(p.TextMuted, p.TextPrimary, p.SurfaceOverlay, p.SurfaceCanvas, cutout)
		useRawHighlightBg = false
		useRawHighlightText = false
	}
	fitSupporting := !in.Disabled && (in.Selected || highlighted || in.Pressed)
	backdrop := cutout
	if fitSupporting && p.SurfaceOverlay.A < 255 {
		ov := rgbaComposite(p.SurfaceOverlay, rgbaContrastPole(p.SurfaceCanvas))
		backdrop = rgbaComposite(fill, ov)
	}
	secondary = fitSupportingInk(secondary, backdrop, p.SelectionText, fitSupporting)
	if !in.Disabled {
		description = secondary
	}
	iconColor = fitSupportingInk(iconColor, backdrop, p.SelectionText, fitSupporting)
	checkInk := p.SelectionMark
	if in.Disabled || highlighted && (in.Danger || in.HasHighlight) {
		checkInk = foreground
	}
	checkInk = fitSupportingInk(checkInk, backdrop, p.SelectionText, fitSupporting)
	return EntryVisuals{
		Fill:                fill,
		Cutout:              cutout,
		Backdrop:            backdrop,
		Foreground:          foreground,
		Secondary:           secondary,
		Description:         description,
		IconColor:           iconColor,
		CheckInk:            checkInk,
		FitSupporting:       fitSupporting,
		SetBackground:       setBackground,
		UseRawHighlightBg:   useRawHighlightBg,
		UseRawHighlightText: useRawHighlightText,
	}
}

// ResolveTrailingIconInk chooses the ink color for a visible trailing icon
// under watermark or hover-only mode.
func ResolveTrailingIconInk(mode TrailingIconMode, surfaceOverlay, disabledIcon, textMuted, foreground, backdrop, selectionText colorcore.RGBA8, fitSupporting, highlighted, disabled bool) colorcore.RGBA8 {
	if mode == TrailingHoverOnly {
		return fitSupportingInk(foreground, backdrop, selectionText, fitSupporting)
	}
	switch {
	case disabled:
		return rgbaMix(surfaceOverlay, disabledIcon, 0.45)
	case highlighted:
		return fitSupportingInk(foreground, backdrop, selectionText, fitSupporting)
	default:
		// Hairline-subtle watermark at rest matching divider quietness.
		return rgbaMix(surfaceOverlay, textMuted, 0.34)
	}
}

// ResolveVisibilityInk computes the eye / eye-off glyph ink for a visibility
// toggle entry.
func ResolveVisibilityInk(textPrimary, textSecondary, textMuted, statusInfoText, disabledIcon, backdrop, selectionText colorcore.RGBA8, visible, active, highlighted, disabled, fitSupporting bool) colorcore.RGBA8 {
	ink := textSecondary
	if !visible {
		ink = textMuted
		if highlighted {
			ink = textSecondary
		}
	} else if active {
		ink = statusInfoText
	} else if highlighted {
		ink = textPrimary
	}
	if disabled {
		ink = disabledIcon
	}
	return fitSupportingInk(ink, backdrop, selectionText, fitSupporting)
}

// ResolveSwitchColors interpolates the inline switch track and thumb colors at
// spring travel position pos, ensuring the thumb keeps >= 3:1 non-text contrast
// across the entire transition on Light, Dark, and pure-black OLED themes.
func ResolveSwitchColors(surfaceInset, surfaceCanvas, actionPrimary, textPrimary, textSecondary, textMuted, actionOnPrimary, host colorcore.RGBA8, flatResting bool, pos float32) (track, thumb colorcore.RGBA8) {
	offTrack, onTrack := surfaceInset, actionPrimary
	off, on := textSecondary, actionOnPrimary
	if flatResting {
		offTrack, onTrack = surfaceCanvas, textPrimary
		off, on = textMuted, surfaceCanvas
	}
	track = rgbaMix(offTrack, onTrack, pos)
	backdrop := rgbaComposite(track, host)
	thumb = rgbaMix(off, on, pos)
	if rgbaContrastRatio(thumb, backdrop) < contrastNonText {
		thumb = fitAnimatedInk(backdrop, off, on, contrastNonText)
	}
	return track, thumb
}

// ResolveOLEDTriggerBorder decides whether a Neutral/Quiet menu trigger in
// stroke-elevation (OLED) mode clears its background and updates its border.
func ResolveOLEDTriggerBorder(strokeElevation, isNeutralOrQuiet, disabled, activeOrFocus, hovered bool, focusRing, borderStrong colorcore.RGBA8) (border colorcore.RGBA8, applyBorder, clearFace bool) {
	if !strokeElevation || !isNeutralOrQuiet {
		return colorcore.RGBA8{}, false, false
	}
	if disabled {
		return colorcore.RGBA8{}, false, true
	}
	switch {
	case activeOrFocus:
		return focusRing, true, true
	case hovered:
		return borderStrong, true, true
	default:
		return colorcore.RGBA8{}, false, true
	}
}

// ResolveFooterIconInk computes the icon ink for a footer menu action item.
func ResolveFooterIconInk(p *ItemStylePalette, cutout colorcore.RGBA8, highlighted, disabled bool) colorcore.RGBA8 {
	if disabled {
		_, icon := resolveDisabledInks(p.DisabledText, p.DisabledIcon, p.TextMuted, p.SurfaceOverlay, p.SurfaceCanvas, cutout)
		return icon
	}
	if highlighted {
		return p.TextPrimary
	}
	return p.TextMuted
}

// ResolveGlyphHaloOpacity decides whether a highlighted menu glyph mounts its
// subtle blurred halo and returns the theme-appropriate opacity.
func ResolveGlyphHaloOpacity(highlighted, suppressShadows, darkMode bool) (opacity float32, drawHalo bool) {
	if !highlighted || suppressShadows {
		return 0, false
	}
	if darkMode {
		return 0.24, true
	}
	return 0.10, true
}
