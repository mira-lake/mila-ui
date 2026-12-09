package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type menuHoldMotion struct {
	retract hold.RetractTracker
	pressed bool
}

func menuPureBlack(tok theme.Tokens, whitePole ui.Color) ui.Color {
	return tok.ToneFromSeed(whitePole).OnFill
}

// resolveDangerRowSurface keeps the danger wash when the label and hold edge
// stay legible across host backdrops, including under the hold progress wash.
func resolveDangerRowSurface(tok theme.Tokens) ui.Color {
	bg := tok.Action.DangerSurfaceHover
	if bg.A == 255 || tok.Surface.Overlay.A == 255 {
		return bg
	}
	white := tok.Status.Neutral.OnFill
	black := theme.ContrastPole(white)
	dark := theme.Composite(bg, theme.Composite(tok.Surface.Overlay, black))
	light := theme.Composite(bg, theme.Composite(tok.Surface.Overlay, white))
	wash := tok.Status.Danger.SurfaceHover
	darkFilled, lightFilled := theme.Composite(wash, dark), theme.Composite(wash, light)
	if theme.RelativeLuminance(darkFilled) < theme.RelativeLuminance(dark) {
		dark = darkFilled
	}
	if theme.RelativeLuminance(lightFilled) > theme.RelativeLuminance(light) {
		light = lightFilled
	}
	fg, edge := tok.Action.DangerText, tok.Status.Danger.Mark
	if dangerContrastAcross(fg, dark, light, theme.ContrastNormalText) &&
		dangerContrastAcross(edge, dark, light, theme.ContrastNonText) &&
		edgeLabelContrast(fg, dark, light, edge) >= 1.30 {
		return bg
	}
	panelBg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
	return theme.Composite(bg, panelBg)
}

func dangerContrastAcross(ink, darkest, brightest ui.Color, floor float64) bool {
	luminance := theme.RelativeLuminance(ink)
	return (luminance <= theme.RelativeLuminance(darkest) || luminance >= theme.RelativeLuminance(brightest)) &&
		theme.ContrastRatio(ink, darkest) >= floor && theme.ContrastRatio(ink, brightest) >= floor
}

// The row remains a native menu item. KeepOpen prevents short clicks from
// dismissing it; the focused panel retains arrows, typeahead, Tab and Escape.
func holdMenuItem(c *ui.Context, item, panel ui.Element, a ActionItem, tok *theme.Tokens, reduceMotion bool) bool {
	hint := i18n.Text(c, "holdHint", map[string]any{"seconds": a.HoldDuration.Seconds()})
	if a.Reason != "" {
		hint = a.Reason + "\n" + hint
	}
	item.KeepOpen().Description(hint)
	active := item.Highlighted() && panel.Focused()
	fired := hold.Input(c, item, panel, active, a.HoldDuration)
	m := ui.Local(item, "mila-menu-hold-motion", func() menuHoldMotion { return menuHoldMotion{} })
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	reduced := motion.Reduced(c, reduceMotion)
	radius := tok.Radius.Control
	start := hold.Start(item)
	if start.IsZero() {
		allow := !reduced && !item.IsDisabled() && item.InView() && !c.WindowHidden()
		if !m.retract.Sync(c.Now(), allow, fired, hold.DefaultRetractBase, hold.DefaultRetractExtra) {
			return fired
		}
	} else {
		m.retract.TrackActive(start, a.HoldDuration)
		m.pressed = item.Pressed() && !item.IsDisabled()
	}
	fill, edge, edgeBack := holdMenuColors(*tok, a, m.pressed)
	if !start.IsZero() {
		item.Draw(func(p *ui.Painter, bounds ui.Rect) {
			fraction := min(max(float32(p.Now().Sub(start))/float32(a.HoldDuration), 0), 1)
			hold.PaintFill(p, bounds, radius, fraction, fill, edge, edgeBack, fraction < 1, !reduced)
			if fraction < 1 {
				motion.RequestFrame(p, pace)
			}
		})
	} else {
		retractStart, retractDur, retractFrom := m.retract.RetractTiming()
		item.Draw(func(p *ui.Painter, bounds ui.Rect) {
			t := min(max(float32(p.Now().Sub(retractStart))/float32(retractDur), 0), 1)
			if t >= 1 {
				return
			}
			fraction, fillFade, edgeFade := hold.RetractSample(retractFrom, t)
			hold.PaintFill(
				p, bounds, radius, fraction,
				theme.ScaleAlpha(fill, fillFade),
				theme.ScaleAlpha(edge, edgeFade),
				theme.ScaleAlpha(edgeBack, edgeFade),
				true,
				true,
			)
			motion.RequestFrame(p, pace)
		})
	}
	return fired
}

// resolveMenuHighlight resolves host-supplied MenuHighlight colors against the
// row's fallback face and foreground ink so zero-alpha fields never paint
// transparent text, auto-selected text always meets WCAG AA (>= 4.5:1) across
// any backdrop, and item rendering agrees with hold-progress rendering.
func resolveMenuHighlight(tok theme.Tokens, h *MenuHighlight, fallbackBg, fallbackFg ui.Color) (bg, fg ui.Color) {
	bg, fg = fallbackBg, fallbackFg
	if h == nil {
		return bg, fg
	}
	if h.Background.A > 0 {
		bg = h.Background
	}
	if h.Text.A > 0 {
		return bg, h.Text
	}
	if h.Background.A == 0 {
		return bg, fg
	}
	panelBg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
	whitePole := tok.Status.Danger.OnFill
	darkPole := theme.ContrastInk(whitePole, tok.Text.Primary, tok.Surface.Inset)
	pureBlack := menuPureBlack(tok, whitePole)
	if bg.A < 255 && tok.Surface.Overlay.A < 255 {
		// Both the menu panel and the custom highlight are translucent while
		// the caller omitted Text. Verify whether a single ink stays >= 4.5:1
		// across the entire possible backdrop luminance interval [black..white].
		surfaceDark := theme.Composite(bg, theme.Composite(tok.Surface.Overlay, pureBlack))
		surfaceLight := theme.Composite(bg, theme.Composite(tok.Surface.Overlay, whitePole))
		lMin := theme.RelativeLuminance(surfaceDark)
		lMax := theme.RelativeLuminance(surfaceLight)
		if lMin > lMax {
			lMin, lMax = lMax, lMin
		}
		for _, cand := range [3]ui.Color{darkPole, whitePole, pureBlack} {
			lc := theme.RelativeLuminance(cand)
			if (lc <= lMin || lc >= lMax) &&
				theme.ContrastRatio(cand, surfaceDark) >= theme.ContrastNormalText &&
				theme.ContrastRatio(cand, surfaceLight) >= theme.ContrastNormalText {
				return bg, cand
			}
		}
		// No single ink can guarantee >= 4.5:1 across all possible backdrops
		// behind the translucent panel; promote bg to a deterministic opaque
		// surface derived from the theme panel so auto text is always AA.
		bg = theme.Composite(bg, panelBg)
	}
	surface := theme.Composite(bg, panelBg)
	fg = theme.ContrastInk(surface, whitePole, darkPole)
	if theme.ContrastRatio(fg, surface) < theme.ContrastNormalText {
		fg = theme.ContrastInk(surface, whitePole, pureBlack)
	}
	return bg, fg
}

// holdMenuColors selects the full-row hold fill, contrasting leading edge, and
// optional dual-tone edge backing beneath the row's label across Light, Dark,
// OLED Black, High Contrast, danger, default, and host-supplied custom highlights.
func holdMenuColors(tok theme.Tokens, a ActionItem, pressed bool) (fill, edge, edgeBack ui.Color) {
	if tok.Mode == theme.AppearanceBlack {
		if a.Danger {
			// Restrained dark-rose tint over pure black with Danger.Mark as the
			// advancing edge, keeping >= 3:1 edge separation and >= 4.5:1 text.
			fill = tok.Status.Danger.SurfacePressed
			edge = tok.Status.Danger.Mark
			if theme.ContrastRatio(edge, tok.Surface.Canvas) < theme.ContrastNonText ||
				theme.ContrastRatio(edge, fill) < theme.ContrastNonText ||
				edgeMatchesLabel(tok.Action.DangerText, tok.Surface.Canvas, fill, edge) {
				whitePole := tok.Status.Danger.OnFill
				darkPole := theme.ContrastInk(whitePole, tok.Text.Primary, tok.Surface.Inset)
				edge = holdEdgeColor(tok, tok.Surface.Canvas, fill, tok.Action.DangerText, whitePole, darkPole)
			}
			return fill, edge, ui.Color{}
		}
		edge = tok.Focus.Ring
		if edge == tok.Text.Primary {
			// In High Contrast OLED both Focus.Ring and Text.Primary are #ffffff;
			// use InlineHover so the edge stays >= 3:1 on both sides without
			// matching the white label ink.
			edge = tok.Action.InlineHover
		}
		return tok.Border.Hairline, edge, ui.Color{}
	}
	panelBg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
	whitePole := tok.Status.Danger.OnFill
	darkPole := theme.ContrastInk(whitePole, tok.Text.Primary, tok.Surface.Inset)
	if a.Highlight != nil && (a.Highlight.Background.A > 0 || a.Highlight.Text.A > 0) {
		fallbackBg := tok.Surface.Hover
		if pressed {
			fallbackBg = tok.Surface.Pressed
		}
		fallbackFg := tok.Text.Primary
		if a.Danger {
			fallbackBg = resolveDangerRowSurface(tok)
			fallbackFg = tok.Action.DangerText
		}
		bg, fg := resolveMenuHighlight(tok, a.Highlight, fallbackBg, fallbackFg)
		if bg.A < 255 && tok.Surface.Overlay.A < 255 {
			// Both the menu panel and the custom highlight are translucent, so
			// pixels beneath the label depend on arbitrary host content behind
			// the panel. Preserve those pixels so text legibility never drops
			// and guarantee >= 3:1 edge visibility over EVERY possible backdrop
			// in [black..white], upgrading to a dual-tone edge when no single
			// color clears the entire backdrop luminance interval.
			pureBlack := menuPureBlack(tok, whitePole)
			unfilledDark := theme.Composite(bg, theme.Composite(tok.Surface.Overlay, pureBlack))
			unfilledLight := theme.Composite(bg, theme.Composite(tok.Surface.Overlay, whitePole))
			edge, edgeBack = holdTranslucentEdge(tok, unfilledDark, unfilledLight, fg, whitePole, darkPole, pureBlack)
			return ui.Transparent, edge, edgeBack
		}
		unfilled := theme.Composite(bg, panelBg)
		fill = customHoldFill(tok, unfilled, fg, whitePole, darkPole, bg.A == 255)
		filledBg := theme.Composite(fill, unfilled)
		edge = holdEdgeColor(tok, unfilled, filledBg, fg, whitePole, darkPole)
		return fill, edge, ui.Color{}
	}
	if a.Danger {
		// Use the same backdrop-safe resolved danger surface as item.go so
		// translucent overlay panels stay >= 4.5:1 AA over arbitrary backdrops
		// while opaque panels keep the airy translucent danger wash.
		unfilled := theme.Composite(resolveDangerRowSurface(tok), panelBg)
		fill = tok.Status.Danger.SurfaceHover
		filledBg := theme.Composite(fill, unfilled)
		edge = tok.Status.Danger.Mark
		if theme.ContrastRatio(edge, unfilled) < theme.ContrastNonText ||
			theme.ContrastRatio(edge, filledBg) < theme.ContrastNonText ||
			edgeMatchesLabel(tok.Action.DangerText, unfilled, filledBg, edge) ||
			edgeLabelContrast(tok.Action.DangerText, unfilled, filledBg, edge) < 1.30 {
			edge = holdEdgeColor(tok, unfilled, filledBg, tok.Action.DangerText, whitePole, darkPole)
		}
		return fill, edge, ui.Color{}
	}
	unfilled := tok.Surface.Hover
	if pressed {
		unfilled = tok.Surface.Pressed
	}
	unfilled = theme.Composite(unfilled, panelBg)
	fill = tok.Selection.SurfacePressed
	filledBg := theme.Composite(fill, unfilled)
	edge = holdEdgeColor(tok, unfilled, filledBg, tok.Text.Primary, whitePole, darkPole)
	return fill, edge, ui.Color{}
}

// holdTranslucentEdge picks a single leading edge when one lies strictly outside
// the translucent backdrop luminance interval [unfilledDark..unfilledLight] by
// >= 3:1 (which mathematically guarantees >= 3:1 over every intermediate backdrop
// including mid-gray). Otherwise it pairs a light and dark stripe with >= 9:1
// mutual contrast so max(CR(edge, B), CR(edgeBack, B)) >= 3:1 for every possible
// backdrop B while keeping both stripes distinct from the label ink.
func holdTranslucentEdge(tok theme.Tokens, unfilledDark, unfilledLight, fg, whitePole, darkPole, pureBlack ui.Color) (edge, edgeBack ui.Color) {
	lMin := theme.RelativeLuminance(unfilledDark)
	lMax := theme.RelativeLuminance(unfilledLight)
	if lMin > lMax {
		lMin, lMax = lMax, lMin
	}
	for _, cand := range holdEdgeCandidates(tok, whitePole, darkPole) {
		if edgeMatchesLabel(fg, unfilledDark, unfilledLight, cand) {
			continue
		}
		lc := theme.RelativeLuminance(cand)
		if (lc <= lMin || lc >= lMax) &&
			theme.ContrastRatio(cand, unfilledDark) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, unfilledLight) >= theme.ContrastNonText &&
			edgeLabelContrast(fg, unfilledDark, unfilledLight, cand) >= 1.30 {
			return cand, ui.Color{}
		}
	}
	lightCands := [4]ui.Color{
		whitePole,
		whitePole.Mix(tok.Status.Info.Fill, .22),
		whitePole.Mix(tok.Status.Info.Fill, .35),
		whitePole.Mix(pureBlack, .32),
	}
	darkCands := [4]ui.Color{
		pureBlack,
		darkPole,
		darkPole.Mix(tok.Status.Info.Fill, .35),
		pureBlack.Mix(whitePole, .25),
	}
	bestLight, bestDark := whitePole, pureBlack
	bestPairContrast := -1.0
	for _, lc := range lightCands {
		if theme.Composite(fg, lc) == lc || theme.ContrastRatio(fg, lc) < 1.30 {
			continue
		}
		for _, dc := range darkCands {
			if theme.Composite(fg, dc) == dc || theme.ContrastRatio(fg, dc) < 1.30 {
				continue
			}
			if ratio := theme.ContrastRatio(lc, dc); ratio >= 9.0 && ratio > bestPairContrast {
				bestLight, bestDark, bestPairContrast = lc, dc, ratio
			}
		}
	}
	if bestPairContrast < 0 {
		for _, lc := range lightCands {
			if theme.Composite(fg, lc) == lc {
				continue
			}
			for _, dc := range darkCands {
				if theme.Composite(fg, dc) == dc {
					continue
				}
				if ratio := theme.ContrastRatio(lc, dc); ratio > bestPairContrast {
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
func customHoldFill(tok theme.Tokens, unfilled, fg, whitePole, darkPole ui.Color, opaqueHighlight bool) ui.Color {
	orig := theme.ContrastRatio(fg, unfilled)
	minText := min(orig, theme.ContrastNormalText)
	acceptable := func(cand ui.Color) bool {
		if theme.ContrastRatio(fg, cand) < minText || theme.ContrastRatio(cand, unfilled) < 1.15 {
			return false
		}
		_, ok := strictHoldEdge(tok, unfilled, cand, fg, whitePole, darkPole)
		return ok
	}
	if opaqueHighlight {
		if cand := tok.ToneFromSeed(unfilled).FillPressed; acceptable(cand) {
			return cand
		}
	}
	// Prefer subtle pressed darkening when it keeps label contrast and edge
	// readability intact (e.g., translucent or light custom highlights).
	for _, step := range [2]float32{.18, .28} {
		if cand := unfilled.Mix(darkPole, step); acceptable(cand) {
			return cand
		}
	}
	// Shift away from fg to improve or preserve label contrast (e.g., mid-gray
	// #757575 with black text lightens toward whitePole).
	away := theme.ContrastInk(theme.Composite(fg, unfilled), whitePole, darkPole)
	for _, step := range [3]float32{.20, .32, .50} {
		if cand := unfilled.Mix(away, step); acceptable(cand) {
			return cand
		}
	}
	// Try a gentle shift toward the opposite pole (e.g., pure black background
	// with white text lightens gently while staying well above AA).
	other := darkPole
	if away == darkPole {
		other = whitePole
	}
	for _, step := range [2]float32{.18, .28} {
		if cand := unfilled.Mix(other, step); acceptable(cand) {
			return cand
		}
	}
	if orig < theme.ContrastNonText {
		// Degenerate host highlight with already-unreadable fg/bg: produce a
		// visible fill shift away from unfilled so progress remains observable.
		awayBg := theme.ContrastInk(unfilled, whitePole, darkPole)
		return unfilled.Mix(awayBg, .24)
	}
	return unfilled
}

func holdEdgeCandidates(tok theme.Tokens, whitePole, darkPole ui.Color) [14]ui.Color {
	pureBlack := menuPureBlack(tok, whitePole)
	return [14]ui.Color{
		tok.Action.InlineHover,
		tok.Focus.Ring,
		whitePole,
		darkPole,
		pureBlack,
		tok.Status.Info.Fill,
		tok.Status.Danger.Fill,
		whitePole.Mix(tok.Status.Info.Fill, .22),
		whitePole.Mix(tok.Status.Info.Fill, .35),
		whitePole.Mix(tok.Status.Info.Fill, .55),
		darkPole.Mix(tok.Status.Info.Fill, .35),
		darkPole.Mix(tok.Status.Info.Fill, .55),
		darkPole.Mix(tok.Action.InlineHover, .35),
		darkPole.Mix(whitePole, .55),
	}
}

func edgeLabelContrast(fg, unfilled, filled, cand ui.Color) float64 {
	fgUnfilled := theme.Composite(fg, unfilled)
	fgFilled := theme.Composite(fg, filled)
	return min(
		theme.ContrastRatio(fg, cand),
		min(theme.ContrastRatio(cand, fgUnfilled), theme.ContrastRatio(cand, fgFilled)),
	)
}

func edgeMatchesLabel(fg, unfilled, filled, cand ui.Color) bool {
	return theme.Composite(fg, cand) == cand ||
		cand == theme.Composite(fg, unfilled) ||
		cand == theme.Composite(fg, filled)
}

func strictHoldEdge(tok theme.Tokens, unfilled, filled, fg, whitePole, darkPole ui.Color) (ui.Color, bool) {
	for _, cand := range holdEdgeCandidates(tok, whitePole, darkPole) {
		if edgeMatchesLabel(fg, unfilled, filled, cand) {
			continue
		}
		if theme.ContrastRatio(cand, unfilled) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, filled) >= theme.ContrastNonText &&
			edgeLabelContrast(fg, unfilled, filled, cand) >= 1.30 {
			return cand, true
		}
	}
	return ui.Color{}, false
}

// holdEdgeColor picks an advancing-edge color with >= 3:1 contrast against both
// the unfilled and filled regions while staying distinct from the label ink
// (including when a translucent label is painted directly over the edge).
func holdEdgeColor(tok theme.Tokens, unfilled, filled, fg, whitePole, darkPole ui.Color) ui.Color {
	if cand, ok := strictHoldEdge(tok, unfilled, filled, fg, whitePole, darkPole); ok {
		return cand
	}
	candidates := holdEdgeCandidates(tok, whitePole, darkPole)
	best := ui.Color{}
	bestFg := -1.0
	for _, cand := range candidates {
		if edgeMatchesLabel(fg, unfilled, filled, cand) {
			continue
		}
		if theme.ContrastRatio(cand, unfilled) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, filled) >= theme.ContrastNonText {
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
		distinct := edgeLabelContrast(fg, unfilled, filled, cand) >= 1.30
		score := min(theme.ContrastRatio(cand, unfilled), theme.ContrastRatio(cand, filled))
		if (distinct && !bestDistinct) || (distinct == bestDistinct && score > bestScore) {
			best, bestScore, bestDistinct = cand, score, distinct
		}
	}
	return best
}
