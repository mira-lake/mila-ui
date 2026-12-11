package menucore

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

// ColorOps injects backend-native color, luminance, and WCAG contrast
// operations so menucore evaluates contrast, cutout compositing, switch
// travel, custom highlight, and hold-edge policies from one authoritative
// color engine without depending on a UI toolkit.
type ColorOps[C comparable] struct {
	Alpha         func(C) uint8
	Mix           func(a, b C, t float32) C
	Composite     func(fg, bg C) C
	Luminance     func(C) float64
	ContrastRatio func(fg, bg C) float64
	ContrastPole  func(bg C) C
	FitInk        func(preferred, backdrop C, minContrast float64, fallback C) C
	Transparent   C
}

func (o *ColorOps[C]) contrastInk(bg, light, dark C) C {
	if o.ContrastRatio(light, bg) >= o.ContrastRatio(dark, bg) {
		return light
	}
	return dark
}

func (o *ColorOps[C]) fitAnimatedInk(surface, offInk, onInk C, minContrast float64) C {
	preferred := o.contrastInk(surface, offInk, onInk)
	return o.FitInk(preferred, surface, minContrast, o.Transparent)
}

func (o *ColorOps[C]) fitSupportingInk(preferred, backdrop, selectionText C, fitSupporting bool) C {
	if fitSupporting {
		return o.FitInk(preferred, backdrop, contrastNormalText, selectionText)
	}
	return preferred
}

func (o *ColorOps[C]) resolveDisabledInks(disabledText, disabledIcon, textMuted, surfaceOverlay, surfaceCanvas, backdrop C) (text, icon C) {
	if o.Alpha(surfaceOverlay) < 255 {
		backdrop = o.Composite(surfaceOverlay, o.ContrastPole(surfaceCanvas))
	}
	text = o.FitInk(disabledText, backdrop, contrastNonText, textMuted)
	icon = o.FitInk(disabledIcon, backdrop, contrastNonText, textMuted)
	return text, icon
}

// ItemStylePalette carries the theme surface/text/border colors needed to style
// a native menu item row and compute its cutout backdrop.
type ItemStylePalette[C comparable] struct {
	SurfaceCanvas      C
	SurfaceOverlay     C
	SurfaceHover       C
	SurfacePressed     C
	SelectionSurface   C
	SelectionHover     C
	SelectionPressed   C
	SelectionBorder    C
	BorderStrong       C
	TextPrimary        C
	TextMuted          C
	DisabledText       C
	DisabledIcon       C
	StrokeElevation    bool
	FlatRestingSurface bool
}

// ItemStyleResult holds the resolved surface fill, avatar/badge cutout surface,
// base text color, and optional OLED highlight stroke for one menu item.
type ItemStyleResult[C comparable] struct {
	Fill        C
	Cutout      C
	TextColor   C
	StrokeEdge  C
	DrawStroke  bool
	ClearBorder bool
}

func interactiveSurface[C comparable](ops *ColorOps[C], p *ItemStylePalette[C], selected, highlighted, pressed bool) C {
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
		return ops.Transparent
	}
}

// ResolveItemStyle resolves a menu item's resting, selected, highlighted,
// pressed, and disabled surface/cutout/text styling, preserving pure-black
// OLED stroke elevation borders without tinting the row interior.
func ResolveItemStyle[C comparable](ops *ColorOps[C], p *ItemStylePalette[C], selected, highlighted, pressed, disabled bool) ItemStyleResult[C] {
	effHighlighted := highlighted && !disabled
	effPressed := pressed && !disabled
	var res ItemStyleResult[C]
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
		fill := interactiveSurface(ops, p, selected, effHighlighted, effPressed)
		res.Fill = fill
		res.ClearBorder = !selected
		if selected || effHighlighted || effPressed {
			res.Cutout = ops.Composite(fill, p.SurfaceOverlay)
		} else {
			res.Cutout = p.SurfaceOverlay
		}
	}
	if disabled {
		res.TextColor, _ = ops.resolveDisabledInks(p.DisabledText, p.DisabledIcon, p.TextMuted, p.SurfaceOverlay, p.SurfaceCanvas, res.Cutout)
	} else {
		res.TextColor = p.TextPrimary
	}
	return res
}

// EntryVisualPalette extends ItemStylePalette with semantic accents and danger
// surfaces used by full menu entry rendering.
type EntryVisualPalette[C comparable] struct {
	ItemStylePalette[C]
	TextSecondary            C
	ActionDangerText         C
	ActionDangerSurfaceHover C
	StatusDangerSurfaceHover C
	StatusDangerMark         C
	StatusDangerOnFill       C
	StatusNeutralOnFill      C
	StatusInfoText           C
	SelectionText            C
	SelectionMark            C
	SurfaceInset             C
}

// EntryVisualInput describes the per-entry visual state flags and optional
// caller highlight override.
type EntryVisualInput[C comparable] struct {
	Selected      bool
	Highlighted   bool
	Pressed       bool
	Disabled      bool
	Danger        bool
	Active        bool
	IsVisHidden   bool
	HasHighlight  bool
	HighlightBg   C
	HighlightText C
}

// EntryVisuals holds every resolved surface, cutout, backdrop, and ink color
// for rendering a menu entry.
type EntryVisuals[C comparable] struct {
	Fill          C
	Cutout        C
	Backdrop      C
	Foreground    C
	Secondary     C
	IconColor     C
	CheckInk      C
	FitSupporting bool
	SetBackground bool
}

func dangerContrastAcross[C comparable](ops *ColorOps[C], ink, darkest, brightest C, floor float64) bool {
	lum := ops.Luminance(ink)
	return (lum <= ops.Luminance(darkest) || lum >= ops.Luminance(brightest)) &&
		ops.ContrastRatio(ink, darkest) >= floor && ops.ContrastRatio(ink, brightest) >= floor
}

// resolveDangerRowSurface keeps the danger wash when the label and hold edge
// stay legible across host backdrops, including under the hold progress wash.
func resolveDangerRowSurface[C comparable](ops *ColorOps[C], p *EntryVisualPalette[C]) C {
	bg := p.ActionDangerSurfaceHover
	if ops.Alpha(bg) == 255 || ops.Alpha(p.SurfaceOverlay) == 255 {
		return bg
	}
	white := p.StatusNeutralOnFill
	black := ops.ContrastPole(white)
	dark := ops.Composite(bg, ops.Composite(p.SurfaceOverlay, black))
	light := ops.Composite(bg, ops.Composite(p.SurfaceOverlay, white))
	wash := p.StatusDangerSurfaceHover
	darkFilled, lightFilled := ops.Composite(wash, dark), ops.Composite(wash, light)
	if ops.Luminance(darkFilled) < ops.Luminance(dark) {
		dark = darkFilled
	}
	if ops.Luminance(lightFilled) > ops.Luminance(light) {
		light = lightFilled
	}
	fg, edge := p.ActionDangerText, p.StatusDangerMark
	if dangerContrastAcross(ops, fg, dark, light, contrastNormalText) &&
		dangerContrastAcross(ops, edge, dark, light, contrastNonText) &&
		edgeLabelContrast(ops, fg, dark, light, edge) >= edgeLabelMinContrast {
		return bg
	}
	panelBg := ops.Composite(p.SurfaceOverlay, p.SurfaceCanvas)
	return ops.Composite(bg, panelBg)
}

// resolveMenuHighlight resolves host-supplied MenuHighlight colors against the
// row's fallback face and foreground ink so zero-alpha fields never paint
// transparent text, auto-selected text always meets WCAG AA (>= 4.5:1) across
// any backdrop, and item rendering agrees with hold-progress rendering.
func resolveMenuHighlight[C comparable](ops *ColorOps[C], p *EntryVisualPalette[C], hBg, hText, fallbackBg, fallbackFg C, pureBlackFn func() C) (bg, fg C) {
	bg, fg = fallbackBg, fallbackFg
	if ops.Alpha(hBg) > 0 {
		bg = hBg
	}
	if ops.Alpha(hText) > 0 {
		return bg, hText
	}
	if ops.Alpha(hBg) == 0 {
		return bg, fg
	}
	panelBg := ops.Composite(p.SurfaceOverlay, p.SurfaceCanvas)
	whitePole := p.StatusDangerOnFill
	darkPole := ops.contrastInk(whitePole, p.TextPrimary, p.SurfaceInset)
	var pureBlack C
	var hasPureBlack bool
	getPureBlack := func() C {
		if !hasPureBlack {
			if pureBlackFn != nil {
				pureBlack = pureBlackFn()
			} else {
				pureBlack = ops.ContrastPole(whitePole)
			}
			hasPureBlack = true
		}
		return pureBlack
	}
	if ops.Alpha(bg) < 255 && ops.Alpha(p.SurfaceOverlay) < 255 {
		// Both the menu panel and the custom highlight are translucent while
		// the caller omitted Text. Verify whether a single ink stays >= 4.5:1
		// across the entire possible backdrop luminance interval [black..white].
		pb := getPureBlack()
		surfaceDark := ops.Composite(bg, ops.Composite(p.SurfaceOverlay, pb))
		surfaceLight := ops.Composite(bg, ops.Composite(p.SurfaceOverlay, whitePole))
		lMin := ops.Luminance(surfaceDark)
		lMax := ops.Luminance(surfaceLight)
		if lMin > lMax {
			lMin, lMax = lMax, lMin
		}
		for _, cand := range [3]C{darkPole, whitePole, pb} {
			lc := ops.Luminance(cand)
			if (lc <= lMin || lc >= lMax) &&
				ops.ContrastRatio(cand, surfaceDark) >= contrastNormalText &&
				ops.ContrastRatio(cand, surfaceLight) >= contrastNormalText {
				return bg, cand
			}
		}
		// No single ink can guarantee >= 4.5:1 across all possible backdrops
		// behind the translucent panel; promote bg to a deterministic opaque
		// surface derived from the theme panel so auto text is always AA.
		bg = ops.Composite(bg, panelBg)
	}
	surface := ops.Composite(bg, panelBg)
	fg = ops.contrastInk(surface, whitePole, darkPole)
	if ops.ContrastRatio(fg, surface) < contrastNormalText {
		fg = ops.contrastInk(surface, whitePole, getPureBlack())
	}
	return bg, fg
}

// ResolveEntryVisuals computes all surface, cutout, backdrop, and ink colors
// for a menu entry row, handling danger/active/visibility-hidden semantics,
// host MenuHighlight overrides, translucent backdrop contrast fitting, and
// disabled readability.
func ResolveEntryVisuals[C comparable](ops *ColorOps[C], p *EntryVisualPalette[C], style ItemStyleResult[C], in EntryVisualInput[C], pureBlackFn func() C) EntryVisuals[C] {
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
	if highlighted && !p.FlatRestingSurface {
		if in.Danger {
			fill = resolveDangerRowSurface(ops, p)
			cutout = ops.Composite(fill, p.SurfaceOverlay)
			foreground = p.ActionDangerText
			secondary = p.TextSecondary
		}
		if in.HasHighlight {
			base := fill
			if in.Selected && !in.Danger {
				base = cutout
			}
			fill, foreground = resolveMenuHighlight(ops, p, in.HighlightBg, in.HighlightText, base, foreground, pureBlackFn)
			cutout = ops.Composite(fill, p.SurfaceOverlay)
			if ops.Alpha(in.HighlightBg) > 0 || ops.Alpha(in.HighlightText) > 0 {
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
	if in.Disabled {
		disabledText, disabledIcon := ops.resolveDisabledInks(p.DisabledText, p.DisabledIcon, p.TextMuted, p.SurfaceOverlay, p.SurfaceCanvas, cutout)
		foreground, secondary, iconColor = disabledText, disabledText, disabledIcon
	}
	fitSupporting := !in.Disabled && (in.Selected || highlighted || in.Pressed)
	backdrop := cutout
	if fitSupporting && ops.Alpha(p.SurfaceOverlay) < 255 {
		ov := ops.Composite(p.SurfaceOverlay, ops.ContrastPole(p.SurfaceCanvas))
		backdrop = ops.Composite(fill, ov)
	}
	secondary = ops.fitSupportingInk(secondary, backdrop, p.SelectionText, fitSupporting)
	iconColor = ops.fitSupportingInk(iconColor, backdrop, p.SelectionText, fitSupporting)
	checkInk := p.SelectionMark
	if in.Disabled || highlighted && (in.Danger || in.HasHighlight) {
		checkInk = foreground
	}
	checkInk = ops.fitSupportingInk(checkInk, backdrop, p.SelectionText, fitSupporting)
	return EntryVisuals[C]{
		Fill:          fill,
		Cutout:        cutout,
		Backdrop:      backdrop,
		Foreground:    foreground,
		Secondary:     secondary,
		IconColor:     iconColor,
		CheckInk:      checkInk,
		FitSupporting: fitSupporting,
		SetBackground: setBackground,
	}
}

// ResolveTrailingIconInk chooses the ink color for a visible trailing icon
// under watermark or hover-only mode.
func ResolveTrailingIconInk[C comparable](ops *ColorOps[C], mode TrailingIconMode, surfaceOverlay, disabledIcon, textMuted, foreground, backdrop, selectionText C, fitSupporting, highlighted, disabled bool) C {
	if mode == TrailingHoverOnly {
		return ops.fitSupportingInk(foreground, backdrop, selectionText, fitSupporting)
	}
	switch {
	case disabled:
		return ops.Mix(surfaceOverlay, disabledIcon, 0.45)
	case highlighted:
		return ops.fitSupportingInk(foreground, backdrop, selectionText, fitSupporting)
	default:
		// Hairline-subtle watermark at rest matching divider quietness.
		return ops.Mix(surfaceOverlay, textMuted, 0.34)
	}
}

// ResolveVisibilityInk computes the eye / eye-off glyph ink for a visibility
// toggle entry.
func ResolveVisibilityInk[C comparable](ops *ColorOps[C], textPrimary, textSecondary, textMuted, statusInfoText, disabledIcon, backdrop, selectionText C, visible, active, highlighted, disabled, fitSupporting bool) C {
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
	return ops.fitSupportingInk(ink, backdrop, selectionText, fitSupporting)
}

// ResolveSwitchColors interpolates the inline switch track and thumb colors at
// spring travel position pos, ensuring the thumb keeps >= 3:1 non-text contrast
// across the entire transition on Light, Dark, and pure-black OLED themes.
func ResolveSwitchColors[C comparable](ops *ColorOps[C], surfaceInset, surfaceCanvas, actionPrimary, textPrimary, textSecondary, textMuted, actionOnPrimary, host C, flatResting bool, pos float32) (track, thumb C) {
	offTrack, onTrack := surfaceInset, actionPrimary
	off, on := textSecondary, actionOnPrimary
	if flatResting {
		offTrack, onTrack = surfaceCanvas, textPrimary
		off, on = textMuted, surfaceCanvas
	}
	track = ops.Mix(offTrack, onTrack, pos)
	backdrop := ops.Composite(track, host)
	thumb = ops.Mix(off, on, pos)
	if ops.ContrastRatio(thumb, backdrop) < contrastNonText {
		thumb = ops.fitAnimatedInk(backdrop, off, on, contrastNonText)
	}
	return track, thumb
}

// HoldPalette extends EntryVisualPalette with the accent, border, and focus
// colors required for hold-to-confirm progress washes and leading edges.
type HoldPalette[C comparable] struct {
	EntryVisualPalette[C]
	StatusDangerSurfacePressed C
	FocusRing                  C
	ActionInlineHover          C
	BorderHairline             C
	SelectionSurfacePressed    C
	StatusInfoFill             C
	StatusDangerFill           C
}

// HoldColorSpec describes the hold-to-confirm row's tone and highlight input.
type HoldColorSpec[C comparable] struct {
	Danger        bool
	Pressed       bool
	HasHighlight  bool
	HighlightBg   C
	HighlightText C
}

// HoldColors holds the full-row hold fill, leading edge, and optional dual-tone
// edge backing for translucent backdrops.
type HoldColors[C comparable] struct {
	Fill     C
	Edge     C
	EdgeBack C
}

// ResolveHoldColors selects the full-row hold fill, contrasting leading edge,
// and optional dual-tone edge backing beneath the row's label across Light,
// Dark, OLED Black, High Contrast, danger, default, and custom highlights.
// pureBlackFn is evaluated lazily at most once only when candidate extreme
// colors are actually needed (plain OLED hold/retract paths never call it).
func ResolveHoldColors[C comparable](ops *ColorOps[C], p *HoldPalette[C], spec HoldColorSpec[C], pureBlackFn func() C, seedFillPressed func(C) C) HoldColors[C] {
	var zero C
	var cachedPureBlack C
	var hasPureBlack bool
	getPureBlack := func() C {
		if !hasPureBlack {
			if pureBlackFn != nil {
				cachedPureBlack = pureBlackFn()
			} else {
				cachedPureBlack = ops.ContrastPole(p.StatusDangerOnFill)
			}
			hasPureBlack = true
		}
		return cachedPureBlack
	}
	if p.FlatRestingSurface {
		if spec.Danger {
			// Restrained dark-rose tint over pure black with Danger.Mark as the
			// advancing edge, keeping >= 3:1 edge separation and >= 4.5:1 text.
			fill := p.StatusDangerSurfacePressed
			edge := p.StatusDangerMark
			if ops.ContrastRatio(edge, p.SurfaceCanvas) < contrastNonText ||
				ops.ContrastRatio(edge, fill) < contrastNonText ||
				edgeMatchesLabel(ops, p.ActionDangerText, p.SurfaceCanvas, fill, edge) {
				whitePole := p.StatusDangerOnFill
				darkPole := ops.contrastInk(whitePole, p.TextPrimary, p.SurfaceInset)
				edge = holdEdgeColor(ops, p, p.SurfaceCanvas, fill, p.ActionDangerText, whitePole, darkPole, getPureBlack())
			}
			return HoldColors[C]{Fill: fill, Edge: edge}
		}
		edge := p.FocusRing
		if edge == p.TextPrimary {
			// In High Contrast OLED both Focus.Ring and Text.Primary are #ffffff;
			// use InlineHover so the edge stays >= 3:1 on both sides without
			// matching the white label ink.
			edge = p.ActionInlineHover
		}
		return HoldColors[C]{Fill: p.BorderHairline, Edge: edge}
	}
	panelBg := ops.Composite(p.SurfaceOverlay, p.SurfaceCanvas)
	whitePole := p.StatusDangerOnFill
	darkPole := ops.contrastInk(whitePole, p.TextPrimary, p.SurfaceInset)
	if spec.HasHighlight && (ops.Alpha(spec.HighlightBg) > 0 || ops.Alpha(spec.HighlightText) > 0) {
		fallbackBg := p.SurfaceHover
		if spec.Pressed {
			fallbackBg = p.SurfacePressed
		}
		fallbackFg := p.TextPrimary
		if spec.Danger {
			fallbackBg = resolveDangerRowSurface(ops, &p.EntryVisualPalette)
			fallbackFg = p.ActionDangerText
		}
		bg, fg := resolveMenuHighlight(ops, &p.EntryVisualPalette, spec.HighlightBg, spec.HighlightText, fallbackBg, fallbackFg, getPureBlack)
		if ops.Alpha(bg) < 255 && ops.Alpha(p.SurfaceOverlay) < 255 {
			// Both the menu panel and the custom highlight are translucent, so
			// pixels beneath the label depend on arbitrary host content behind
			// the panel. Preserve those pixels so text legibility never drops
			// and guarantee >= 3:1 edge visibility over EVERY possible backdrop
			// in [black..white], upgrading to a dual-tone edge when no single
			// color clears the entire backdrop luminance interval.
			pb := getPureBlack()
			unfilledDark := ops.Composite(bg, ops.Composite(p.SurfaceOverlay, pb))
			unfilledLight := ops.Composite(bg, ops.Composite(p.SurfaceOverlay, whitePole))
			edge, edgeBack := holdTranslucentEdge(ops, p, unfilledDark, unfilledLight, fg, whitePole, darkPole, pb)
			return HoldColors[C]{Fill: ops.Transparent, Edge: edge, EdgeBack: edgeBack}
		}
		unfilled := ops.Composite(bg, panelBg)
		pb := getPureBlack()
		fill := customHoldFill(ops, p, unfilled, fg, whitePole, darkPole, pb, ops.Alpha(bg) == 255, seedFillPressed)
		filledBg := ops.Composite(fill, unfilled)
		edge := holdEdgeColor(ops, p, unfilled, filledBg, fg, whitePole, darkPole, pb)
		return HoldColors[C]{Fill: fill, Edge: edge, EdgeBack: zero}
	}
	if spec.Danger {
		// Use the same backdrop-safe resolved danger surface as item.go so
		// translucent overlay panels stay >= 4.5:1 AA over arbitrary backdrops
		// while opaque panels keep the airy translucent danger wash.
		unfilled := ops.Composite(resolveDangerRowSurface(ops, &p.EntryVisualPalette), panelBg)
		fill := p.StatusDangerSurfaceHover
		filledBg := ops.Composite(fill, unfilled)
		edge := p.StatusDangerMark
		if ops.ContrastRatio(edge, unfilled) < contrastNonText ||
			ops.ContrastRatio(edge, filledBg) < contrastNonText ||
			edgeMatchesLabel(ops, p.ActionDangerText, unfilled, filledBg, edge) ||
			edgeLabelContrast(ops, p.ActionDangerText, unfilled, filledBg, edge) < edgeLabelMinContrast {
			edge = holdEdgeColor(ops, p, unfilled, filledBg, p.ActionDangerText, whitePole, darkPole, getPureBlack())
		}
		return HoldColors[C]{Fill: fill, Edge: edge}
	}
	unfilled := p.SurfaceHover
	if spec.Pressed {
		unfilled = p.SurfacePressed
	}
	unfilled = ops.Composite(unfilled, panelBg)
	fill := p.SelectionSurfacePressed
	filledBg := ops.Composite(fill, unfilled)
	edge := holdEdgeColor(ops, p, unfilled, filledBg, p.TextPrimary, whitePole, darkPole, getPureBlack())
	return HoldColors[C]{Fill: fill, Edge: edge}
}

// holdTranslucentEdge picks a single leading edge when one lies strictly outside
// the translucent backdrop luminance interval [unfilledDark..unfilledLight] by
// >= 3:1 (which mathematically guarantees >= 3:1 over every intermediate backdrop
// including mid-gray). Otherwise it pairs a light and dark stripe with >= 9:1
// mutual contrast so max(CR(edge, B), CR(edgeBack, B)) >= 3:1 for every possible
// backdrop B while keeping both stripes distinct from the label ink.
func holdTranslucentEdge[C comparable](ops *ColorOps[C], p *HoldPalette[C], unfilledDark, unfilledLight, fg, whitePole, darkPole, pureBlack C) (edge, edgeBack C) {
	var zero C
	lMin := ops.Luminance(unfilledDark)
	lMax := ops.Luminance(unfilledLight)
	if lMin > lMax {
		lMin, lMax = lMax, lMin
	}
	for _, cand := range holdEdgeCandidates(ops, p, whitePole, darkPole, pureBlack) {
		if edgeMatchesLabel(ops, fg, unfilledDark, unfilledLight, cand) {
			continue
		}
		lc := ops.Luminance(cand)
		if (lc <= lMin || lc >= lMax) &&
			ops.ContrastRatio(cand, unfilledDark) >= contrastNonText &&
			ops.ContrastRatio(cand, unfilledLight) >= contrastNonText &&
			edgeLabelContrast(ops, fg, unfilledDark, unfilledLight, cand) >= edgeLabelMinContrast {
			return cand, zero
		}
	}
	lightCands := [4]C{
		whitePole,
		ops.Mix(whitePole, p.StatusInfoFill, 0.22),
		ops.Mix(whitePole, p.StatusInfoFill, 0.35),
		ops.Mix(whitePole, pureBlack, 0.32),
	}
	darkCands := [4]C{
		pureBlack,
		darkPole,
		ops.Mix(darkPole, p.StatusInfoFill, 0.35),
		ops.Mix(pureBlack, whitePole, 0.25),
	}
	bestLight, bestDark := whitePole, pureBlack
	bestPairContrast := -1.0
	for _, lc := range lightCands {
		if ops.Composite(fg, lc) == lc || ops.ContrastRatio(fg, lc) < edgeLabelMinContrast {
			continue
		}
		for _, dc := range darkCands {
			if ops.Composite(fg, dc) == dc || ops.ContrastRatio(fg, dc) < edgeLabelMinContrast {
				continue
			}
			if ratio := ops.ContrastRatio(lc, dc); ratio >= dualEdgeMinContrast && ratio > bestPairContrast {
				bestLight, bestDark, bestPairContrast = lc, dc, ratio
			}
		}
	}
	if bestPairContrast < 0 {
		for _, lc := range lightCands {
			if ops.Composite(fg, lc) == lc {
				continue
			}
			for _, dc := range darkCands {
				if ops.Composite(fg, dc) == dc {
					continue
				}
				if ratio := ops.ContrastRatio(lc, dc); ratio > bestPairContrast {
					bestLight, bestDark, bestPairContrast = lc, dc, ratio
				}
			}
		}
	}
	return bestLight, bestDark
}

// customHoldFill derives a filled-region color for host-supplied MenuHighlight
// that stays visibly distinct from the composited unfilled surface, preserves
// label legibility, and admits a >= 3:1 leading edge distinct from label ink.
// When no fill shift can satisfy both constraints (e.g., #757575 on #ffffff),
// it preserves unfilled so label readability never regresses and lets the
// advancing edge carry progress.
func customHoldFill[C comparable](ops *ColorOps[C], p *HoldPalette[C], unfilled, fg, whitePole, darkPole, pureBlack C, opaqueHighlight bool, seedFillPressed func(C) C) C {
	orig := ops.ContrastRatio(fg, unfilled)
	minText := min(orig, contrastNormalText)
	acceptable := func(cand C) bool {
		if ops.ContrastRatio(fg, cand) < minText || ops.ContrastRatio(cand, unfilled) < 1.15 {
			return false
		}
		_, ok := strictHoldEdge(ops, p, unfilled, cand, fg, whitePole, darkPole, pureBlack)
		return ok
	}
	if opaqueHighlight && seedFillPressed != nil {
		if cand := seedFillPressed(unfilled); acceptable(cand) {
			return cand
		}
	}
	// Prefer subtle pressed darkening when it keeps label contrast and edge
	// readability intact (e.g., translucent or light custom highlights).
	for _, step := range [2]float32{0.18, 0.28} {
		if cand := ops.Mix(unfilled, darkPole, step); acceptable(cand) {
			return cand
		}
	}
	// Shift away from fg to improve or preserve label contrast (e.g., mid-gray
	// #757575 with black text lightens toward whitePole).
	away := ops.contrastInk(ops.Composite(fg, unfilled), whitePole, darkPole)
	for _, step := range [3]float32{0.20, 0.32, 0.50} {
		if cand := ops.Mix(unfilled, away, step); acceptable(cand) {
			return cand
		}
	}
	// Try a gentle shift toward the opposite pole (e.g., pure black background
	// with white text lightens gently while staying well above AA).
	other := darkPole
	if away == darkPole {
		other = whitePole
	}
	for _, step := range [2]float32{0.18, 0.28} {
		if cand := ops.Mix(unfilled, other, step); acceptable(cand) {
			return cand
		}
	}
	if orig < contrastNonText {
		// Degenerate host highlight with already-unreadable fg/bg: produce a
		// visible fill shift away from unfilled so progress remains observable.
		awayBg := ops.contrastInk(unfilled, whitePole, darkPole)
		return ops.Mix(unfilled, awayBg, 0.24)
	}
	return unfilled
}

func holdEdgeCandidates[C comparable](ops *ColorOps[C], p *HoldPalette[C], whitePole, darkPole, pureBlack C) [14]C {
	return [14]C{
		p.ActionInlineHover,
		p.FocusRing,
		whitePole,
		darkPole,
		pureBlack,
		p.StatusInfoFill,
		p.StatusDangerFill,
		ops.Mix(whitePole, p.StatusInfoFill, 0.22),
		ops.Mix(whitePole, p.StatusInfoFill, 0.35),
		ops.Mix(whitePole, p.StatusInfoFill, 0.55),
		ops.Mix(darkPole, p.StatusInfoFill, 0.35),
		ops.Mix(darkPole, p.StatusInfoFill, 0.55),
		ops.Mix(darkPole, p.ActionInlineHover, 0.35),
		ops.Mix(darkPole, whitePole, 0.55),
	}
}

func edgeLabelContrast[C comparable](ops *ColorOps[C], fg, unfilled, filled, cand C) float64 {
	fgUnfilled := ops.Composite(fg, unfilled)
	fgFilled := ops.Composite(fg, filled)
	return min(
		ops.ContrastRatio(fg, cand),
		min(ops.ContrastRatio(cand, fgUnfilled), ops.ContrastRatio(cand, fgFilled)),
	)
}

func edgeMatchesLabel[C comparable](ops *ColorOps[C], fg, unfilled, filled, cand C) bool {
	return ops.Composite(fg, cand) == cand ||
		cand == ops.Composite(fg, unfilled) ||
		cand == ops.Composite(fg, filled)
}

func strictHoldEdge[C comparable](ops *ColorOps[C], p *HoldPalette[C], unfilled, filled, fg, whitePole, darkPole, pureBlack C) (C, bool) {
	var zero C
	for _, cand := range holdEdgeCandidates(ops, p, whitePole, darkPole, pureBlack) {
		if edgeMatchesLabel(ops, fg, unfilled, filled, cand) {
			continue
		}
		if ops.ContrastRatio(cand, unfilled) >= contrastNonText &&
			ops.ContrastRatio(cand, filled) >= contrastNonText &&
			edgeLabelContrast(ops, fg, unfilled, filled, cand) >= edgeLabelMinContrast {
			return cand, true
		}
	}
	return zero, false
}

// holdEdgeColor picks an advancing-edge color with >= 3:1 contrast against both
// the unfilled and filled regions while staying distinct from the label ink
// (including when a translucent label is painted directly over the edge).
func holdEdgeColor[C comparable](ops *ColorOps[C], p *HoldPalette[C], unfilled, filled, fg, whitePole, darkPole, pureBlack C) C {
	if cand, ok := strictHoldEdge(ops, p, unfilled, filled, fg, whitePole, darkPole, pureBlack); ok {
		return cand
	}
	candidates := holdEdgeCandidates(ops, p, whitePole, darkPole, pureBlack)
	var best C
	bestFg := -1.0
	for _, cand := range candidates {
		if edgeMatchesLabel(ops, fg, unfilled, filled, cand) {
			continue
		}
		if ops.ContrastRatio(cand, unfilled) >= contrastNonText &&
			ops.ContrastRatio(cand, filled) >= contrastNonText {
			score := edgeLabelContrast(ops, fg, unfilled, filled, cand)
			if score > bestFg {
				best, bestFg = cand, score
			}
		}
	}
	if bestFg >= 0 {
		return best
	}
	bestScore := -1.0
	bestDistinct := false
	for _, cand := range candidates {
		if edgeMatchesLabel(ops, fg, unfilled, filled, cand) {
			continue
		}
		distinct := edgeLabelContrast(ops, fg, unfilled, filled, cand) >= edgeLabelMinContrast
		score := min(ops.ContrastRatio(cand, unfilled), ops.ContrastRatio(cand, filled))
		if (distinct && !bestDistinct) || (distinct == bestDistinct && score > bestScore) {
			best, bestScore, bestDistinct = cand, score, distinct
		}
	}
	return best
}

// ResolveOLEDTriggerBorder decides whether a Neutral/Quiet menu trigger in
// stroke-elevation (OLED) mode clears its background and updates its border.
func ResolveOLEDTriggerBorder[C comparable](strokeElevation, isNeutralOrQuiet, disabled, activeOrFocus, hovered bool, focusRing, borderStrong C) (border C, applyBorder, clearFace bool) {
	var zero C
	if !strokeElevation || !isNeutralOrQuiet {
		return zero, false, false
	}
	if disabled {
		return zero, false, true
	}
	switch {
	case activeOrFocus:
		return focusRing, true, true
	case hovered:
		return borderStrong, true, true
	default:
		return zero, false, true
	}
}

// ResolveFooterIconInk computes the icon ink for a footer menu action item.
func ResolveFooterIconInk[C comparable](ops *ColorOps[C], p *ItemStylePalette[C], cutout C, highlighted, disabled bool) C {
	if disabled {
		_, icon := ops.resolveDisabledInks(p.DisabledText, p.DisabledIcon, p.TextMuted, p.SurfaceOverlay, p.SurfaceCanvas, cutout)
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
