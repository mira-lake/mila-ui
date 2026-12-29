package menucore

import "github.com/mira-lake/mila-ui/internal/uikernel/colorcore"

// Keep the strongest progress wash that leaves the label readable. Allow
// a small margin for rounding in the renderer when reducing opacity.
func fitHoldWash(fill, bg, ink colorcore.RGBA8) colorcore.RGBA8 {
	if ink.A == 0 || rgbaContrastRatio(ink, rgbaComposite(fill, bg)) >= contrastNormalText {
		return fill
	}
	lo, hi := 0, int(fill.A)
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		fill.A = uint8(mid)
		if rgbaContrastRatio(ink, rgbaComposite(fill, bg)) >= contrastNormalText+0.06 {
			lo = mid
		} else {
			hi = mid
		}
	}
	fill.A = uint8(lo)
	return fill
}

// HoldPalette extends EntryVisualPalette with the accent, border, and focus
// colors required for hold-to-confirm progress washes and leading edges.
type HoldPalette struct {
	EntryVisualPalette
	StatusDangerSurfacePressed colorcore.RGBA8
	FocusRing                  colorcore.RGBA8
	ActionInlineHover          colorcore.RGBA8
	BorderHairline             colorcore.RGBA8
	SelectionSurfacePressed    colorcore.RGBA8
	StatusInfoFill             colorcore.RGBA8
	StatusDangerFill           colorcore.RGBA8
}

// HoldColorSpec describes the hold-to-confirm row's tone and highlight input.
type HoldColorSpec struct {
	Danger        bool
	Pressed       bool
	HasHighlight  bool
	HighlightBg   colorcore.RGBA8
	HighlightText colorcore.RGBA8
}

// HoldColors holds the full-row hold fill, leading edge, and optional dual-tone
// edge backing for translucent backdrops.
type HoldColors struct {
	Fill     colorcore.RGBA8
	Edge     colorcore.RGBA8
	EdgeBack colorcore.RGBA8
}

// ResolveHoldColors selects the full-row hold fill, contrasting leading edge,
// and optional dual-tone edge backing beneath the row's label across Light,
// Dark, OLED Black, High Contrast, danger, default, and custom highlights.
func ResolveHoldColors(p *HoldPalette, spec HoldColorSpec, seedFillPressed func(colorcore.RGBA8) colorcore.RGBA8) HoldColors {
	extremePole := rgbaContrastPole(p.StatusDangerOnFill)
	if p.FlatRestingSurface {
		unfilled := p.SurfaceHover
		if spec.Pressed {
			unfilled = p.SurfacePressed
		}
		whitePole := p.StatusDangerOnFill
		darkPole := contrastInk(whitePole, p.TextPrimary, p.SurfaceInset)
		if spec.Danger {
			// Restrained dark-rose hold wash with a >= 3:1 advancing edge against
			// both the grayscale pressed face and the danger hold fill.
			fill := p.StatusDangerSurfacePressed
			edge := p.StatusDangerMark
			if !validHoldEdge(p.ActionDangerText, unfilled, fill, edge) {
				edge = holdEdgeColor(p, unfilled, fill, p.ActionDangerText, whitePole, darkPole, extremePole)
			}
			return HoldColors{Fill: fill, Edge: edge}
		}
		fill := p.SelectionSurfacePressed
		edge := p.FocusRing
		if edge == p.TextPrimary {
			// In High Contrast OLED both Focus.Ring and Text.Primary are #ffffff;
			// use InlineHover so the edge stays >= 3:1 on both sides without
			// matching the white label ink.
			edge = p.ActionInlineHover
		}
		if !validHoldEdge(p.TextPrimary, unfilled, fill, edge) {
			edge = holdEdgeColor(p, unfilled, fill, p.TextPrimary, whitePole, darkPole, extremePole)
		}
		return HoldColors{Fill: fill, Edge: edge}
	}
	panelBg := rgbaComposite(p.SurfaceOverlay, p.SurfaceCanvas)
	whitePole := p.StatusDangerOnFill
	darkPole := contrastInk(whitePole, p.TextPrimary, p.SurfaceInset)
	if spec.HasHighlight && (spec.HighlightBg.A > 0 || spec.HighlightText.A > 0) {
		fallbackBg := p.SurfaceHover
		if spec.Pressed {
			fallbackBg = p.SurfacePressed
		}
		fallbackFg := p.TextPrimary
		if spec.Danger {
			fallbackBg = resolveDangerRowSurface(&p.EntryVisualPalette)
			fallbackFg = p.ActionDangerText
		}
		bg, fg := resolveMenuHighlight(&p.EntryVisualPalette, spec.HighlightBg, spec.HighlightText, fallbackBg, fallbackFg)
		if bg.A < 255 && p.SurfaceOverlay.A < 255 {
			// Both the menu panel and the custom highlight are translucent, so
			// pixels beneath the label depend on arbitrary host content behind
			// the panel. Preserve those pixels so text legibility never drops
			// and guarantee >= 3:1 edge visibility over EVERY possible backdrop
			// in [black..white], upgrading to a dual-tone edge when no single
			// color clears the entire backdrop luminance interval.
			unfilledDark := rgbaComposite(bg, rgbaComposite(p.SurfaceOverlay, rgbaBlack))
			unfilledLight := rgbaComposite(bg, rgbaComposite(p.SurfaceOverlay, rgbaWhite))
			edge, edgeBack := holdTranslucentEdge(p, unfilledDark, unfilledLight, fg, rgbaWhite, darkPole, rgbaBlack)
			return HoldColors{Fill: colorcore.RGBA8{}, Edge: edge, EdgeBack: edgeBack}
		}
		unfilled := rgbaComposite(bg, panelBg)
		return customHoldColors(p, unfilled, fg, whitePole, darkPole, extremePole, bg.A == 255, seedFillPressed)
	}
	if spec.Danger {
		// Use the same backdrop-safe resolved danger surface as item rendering so
		// translucent overlay panels stay >= 4.5:1 AA over arbitrary backdrops
		// while opaque panels keep the airy translucent danger wash.
		unfilled := rgbaComposite(resolveDangerRowSurface(&p.EntryVisualPalette), panelBg)
		fill := fitHoldWash(p.StatusDangerSurfaceHover, unfilled, p.ActionDangerText)
		filledBg := rgbaComposite(fill, unfilled)
		edge := p.StatusDangerMark
		if !validHoldEdge(p.ActionDangerText, unfilled, filledBg, edge) {
			edge = holdEdgeColor(p, unfilled, filledBg, p.ActionDangerText, whitePole, darkPole, extremePole)
		}
		return HoldColors{Fill: fill, Edge: edge}
	}
	unfilled := p.SurfaceHover
	if spec.Pressed {
		unfilled = p.SurfacePressed
	}
	unfilled = rgbaComposite(unfilled, panelBg)
	fill := fitHoldWash(p.SelectionSurfacePressed, unfilled, p.TextPrimary)
	filledBg := rgbaComposite(fill, unfilled)
	edge := holdEdgeColor(p, unfilled, filledBg, p.TextPrimary, whitePole, darkPole, extremePole)
	return HoldColors{Fill: fill, Edge: edge}
}

// holdTranslucentEdge picks a single leading edge when one lies strictly outside
// the translucent backdrop luminance interval [unfilledDark..unfilledLight] by
// >= 3:1 (which mathematically guarantees >= 3:1 over every intermediate backdrop
// including mid-gray). Otherwise it pairs a light and dark stripe with >= 9:1
// mutual contrast so max(CR(edge, B), CR(edgeBack, B)) >= 3:1 for every possible
// backdrop B while keeping both stripes distinct from the label ink.
func holdTranslucentEdge(p *HoldPalette, unfilledDark, unfilledLight, fg, whitePole, darkPole, pureBlack colorcore.RGBA8) (edge, edgeBack colorcore.RGBA8) {
	lMin := colorcore.RelativeLuminance(unfilledDark)
	lMax := colorcore.RelativeLuminance(unfilledLight)
	if lMin > lMax {
		lMin, lMax = lMax, lMin
	}
	for _, cand := range holdEdgeCandidates(p, whitePole, darkPole, pureBlack) {
		if cand.A != 255 || edgeMatchesLabel(fg, unfilledDark, unfilledLight, cand) {
			continue
		}
		lc := colorcore.RelativeLuminance(cand)
		if (lc <= lMin || lc >= lMax) &&
			rgbaContrastRatio(cand, unfilledDark) >= contrastNonText &&
			rgbaContrastRatio(cand, unfilledLight) >= contrastNonText &&
			edgeLabelContrast(fg, unfilledDark, unfilledLight, cand) >= edgeLabelMinContrast {
			return cand, colorcore.RGBA8{}
		}
	}
	lightCands := [4]colorcore.RGBA8{
		whitePole,
		rgbaMix(whitePole, p.StatusInfoFill, 0.22),
		rgbaMix(whitePole, p.StatusInfoFill, 0.35),
		rgbaMix(whitePole, pureBlack, 0.32),
	}
	darkCands := [4]colorcore.RGBA8{
		pureBlack,
		darkPole,
		rgbaMix(darkPole, p.StatusInfoFill, 0.35),
		rgbaMix(pureBlack, whitePole, 0.25),
	}
	bestLight, bestDark := whitePole, pureBlack
	bestPairContrast := -1.0
	for _, lc := range lightCands {
		if lc.A != 255 || rgbaComposite(fg, lc) == lc || rgbaContrastRatio(fg, lc) < edgeLabelMinContrast {
			continue
		}
		for _, dc := range darkCands {
			if dc.A != 255 || rgbaComposite(fg, dc) == dc || rgbaContrastRatio(fg, dc) < edgeLabelMinContrast {
				continue
			}
			if ratio := rgbaContrastRatio(lc, dc); ratio >= dualEdgeMinContrast && ratio > bestPairContrast {
				bestLight, bestDark, bestPairContrast = lc, dc, ratio
			}
		}
	}
	// If no pair also clears label contrast, retain the black/white
	// default so at least one stripe is visible on every host.
	return bestLight, bestDark
}

// customHoldColors derives a filled-region color for host-supplied highlights
// that stays visibly distinct from the composited unfilled surface, preserves
// label legibility, and admits a >= 3:1 leading edge distinct from label ink.
// When no fill shift can satisfy both constraints (e.g., #757575 on #ffffff),
// it preserves unfilled so label readability never regresses and lets the
// advancing edge carry progress.
func customHoldColors(p *HoldPalette, unfilled, fg, whitePole, darkPole, pureBlack colorcore.RGBA8, opaqueHighlight bool, seedFillPressed func(colorcore.RGBA8) colorcore.RGBA8) HoldColors {
	orig := rgbaContrastRatio(fg, unfilled)
	minText := min(orig, contrastNormalText)
	var edge colorcore.RGBA8
	acceptable := func(cand colorcore.RGBA8) bool {
		filled := rgbaComposite(cand, unfilled)
		if rgbaContrastRatio(fg, filled) < minText || rgbaContrastRatio(filled, unfilled) < 1.15 {
			return false
		}
		var ok bool
		edge, ok = strictHoldEdge(p, unfilled, filled, fg, whitePole, darkPole, pureBlack)
		return ok
	}
	if opaqueHighlight && seedFillPressed != nil {
		if cand := seedFillPressed(unfilled); acceptable(cand) {
			return HoldColors{Fill: cand, Edge: edge}
		}
	}
	// Prefer subtle pressed darkening when it keeps label contrast and edge
	// readability intact (e.g., translucent or light custom highlights).
	for _, step := range [2]float32{0.18, 0.28} {
		if cand := rgbaMix(unfilled, darkPole, step); acceptable(cand) {
			return HoldColors{Fill: cand, Edge: edge}
		}
	}
	// Shift away from fg to improve or preserve label contrast (e.g., mid-gray
	// #757575 with black text lightens toward whitePole).
	away := contrastInk(rgbaComposite(fg, unfilled), whitePole, darkPole)
	for _, step := range [3]float32{0.20, 0.32, 0.50} {
		if cand := rgbaMix(unfilled, away, step); acceptable(cand) {
			return HoldColors{Fill: cand, Edge: edge}
		}
	}
	// Try a gentle shift toward the opposite pole (e.g., pure black background
	// with white text lightens gently while staying well above AA).
	other := darkPole
	if away == darkPole {
		other = whitePole
	}
	for _, step := range [2]float32{0.18, 0.28} {
		if cand := rgbaMix(unfilled, other, step); acceptable(cand) {
			return HoldColors{Fill: cand, Edge: edge}
		}
	}
	fill := unfilled
	if orig < contrastNonText {
		// Degenerate host highlight with already-unreadable fg/bg: produce a
		// visible fill shift away from unfilled so progress remains observable.
		awayBg := contrastInk(unfilled, whitePole, darkPole)
		fill = rgbaMix(unfilled, awayBg, 0.24)
	}
	return HoldColors{Fill: fill, Edge: holdEdgeColor(p, unfilled, rgbaComposite(fill, unfilled), fg, whitePole, darkPole, pureBlack)}
}

func holdEdgeCandidates(p *HoldPalette, whitePole, darkPole, pureBlack colorcore.RGBA8) [14]colorcore.RGBA8 {
	return [14]colorcore.RGBA8{
		p.ActionInlineHover,
		p.FocusRing,
		whitePole,
		darkPole,
		pureBlack,
		p.StatusInfoFill,
		p.StatusDangerFill,
		rgbaMix(whitePole, p.StatusInfoFill, 0.22),
		rgbaMix(whitePole, p.StatusInfoFill, 0.35),
		rgbaMix(whitePole, p.StatusInfoFill, 0.55),
		rgbaMix(darkPole, p.StatusInfoFill, 0.35),
		rgbaMix(darkPole, p.StatusInfoFill, 0.55),
		rgbaMix(darkPole, p.ActionInlineHover, 0.35),
		rgbaMix(darkPole, whitePole, 0.55),
	}
}

func edgeLabelContrast(fg, unfilled, filled, cand colorcore.RGBA8) float64 {
	fgUnfilled := rgbaComposite(fg, unfilled)
	fgFilled := rgbaComposite(fg, filled)
	return min(
		rgbaContrastRatio(fg, cand),
		min(rgbaContrastRatio(cand, fgUnfilled), rgbaContrastRatio(cand, fgFilled)),
	)
}

func edgeMatchesLabel(fg, unfilled, filled, cand colorcore.RGBA8) bool {
	return rgbaComposite(fg, cand) == cand ||
		cand == rgbaComposite(fg, unfilled) ||
		cand == rgbaComposite(fg, filled)
}

func validHoldEdge(fg, unfilled, filled, cand colorcore.RGBA8) bool {
	return rgbaContrastRatio(cand, unfilled) >= contrastNonText && rgbaContrastRatio(cand, filled) >= contrastNonText && edgeLabelContrast(fg, unfilled, filled, cand) >= edgeLabelMinContrast
}

func strictHoldEdge(p *HoldPalette, unfilled, filled, fg, whitePole, darkPole, pureBlack colorcore.RGBA8) (colorcore.RGBA8, bool) {
	for _, cand := range holdEdgeCandidates(p, whitePole, darkPole, pureBlack) {
		if validHoldEdge(fg, unfilled, filled, cand) {
			return cand, true
		}
	}
	return colorcore.RGBA8{}, false
}

// holdEdgeColor picks an advancing-edge color with >= 3:1 contrast against both
// the unfilled and filled regions while staying distinct from the label ink
// (including when a translucent label is painted directly over the edge).
func holdEdgeColor(p *HoldPalette, unfilled, filled, fg, whitePole, darkPole, pureBlack colorcore.RGBA8) colorcore.RGBA8 {
	if cand, ok := strictHoldEdge(p, unfilled, filled, fg, whitePole, darkPole, pureBlack); ok {
		return cand
	}
	candidates := holdEdgeCandidates(p, whitePole, darkPole, pureBlack)
	var best colorcore.RGBA8
	bestFg := -1.0
	for _, cand := range candidates {
		if edgeMatchesLabel(fg, unfilled, filled, cand) {
			continue
		}
		if rgbaContrastRatio(cand, unfilled) >= contrastNonText &&
			rgbaContrastRatio(cand, filled) >= contrastNonText {
			score := edgeLabelContrast(fg, unfilled, filled, cand)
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
		if edgeMatchesLabel(fg, unfilled, filled, cand) {
			continue
		}
		distinct := edgeLabelContrast(fg, unfilled, filled, cand) >= edgeLabelMinContrast
		score := min(rgbaContrastRatio(cand, unfilled), rgbaContrastRatio(cand, filled))
		if (distinct && !bestDistinct) || (distinct == bestDistinct && score > bestScore) {
			best, bestScore, bestDistinct = cand, score, distinct
		}
	}
	return best
}
