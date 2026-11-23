package menu

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const menuHoldRetractDuration = 180 * time.Millisecond

type menuHoldMotion struct {
	active       bool
	start        time.Time
	duration     time.Duration
	retractStart time.Time
	retractFrom  float32
	fill         ui.Color
	edge         ui.Color
	edgeBack     ui.Color
}

func menuTokens(c *ui.Context, appearance *theme.Appearance) theme.Tokens {
	if appearance != nil {
		return theme.TokensForAppearance(appearance)
	}
	return theme.TokensFor(c.Theme())
}

func menuPureBlack(tok theme.Tokens, whitePole ui.Color) ui.Color {
	return theme.ToneFromSeed(whitePole, tok.Mode, tok.HighContrast).OnFill
}

// The row remains a native menu item. KeepOpen prevents short clicks from
// dismissing it; the focused panel retains arrows, typeahead, Tab and Escape.
func holdMenuItem(c *ui.Context, item, panel ui.Element, a ActionItem, appearance *theme.Appearance) bool {
	hint := i18n.Text(c, "holdHint", map[string]any{"seconds": a.HoldDuration.Seconds()})
	if a.Reason != "" {
		hint = a.Reason + "\n" + hint
	}
	item.KeepOpen().Description(hint)
	active := item.Highlighted() && panel.Focused()
	fired := hold.Input(c, item, panel, active, a.HoldDuration)
	m := ui.Local(item, "mila-menu-hold-motion", func() menuHoldMotion { return menuHoldMotion{} })
	reduced := c.Preferences().ReduceMotion
	radius := c.Theme().Radius
	if start := hold.Start(item); !start.IsZero() {
		tok := menuTokens(c, appearance)
		fill, edge, edgeBack := holdMenuColors(tok, a, item.Pressed() && !item.IsDisabled())
		m.active, m.start, m.duration, m.retractStart = true, start, a.HoldDuration, time.Time{}
		m.fill, m.edge, m.edgeBack = fill, edge, edgeBack
		item.Draw(func(p *ui.Painter, bounds ui.Rect) {
			fraction := min(max(float32(p.Now().Sub(start))/float32(a.HoldDuration), 0), 1)
			drawMenuHoldFill(p, bounds, radius, fraction, fill, edge, edgeBack, fraction < 1)
			if fraction < 1 {
				p.AnimationFrame()
			}
		})
	} else {
		if fired || reduced || item.IsDisabled() || !item.InView() || c.WindowHidden() {
			m.active, m.retractStart = false, time.Time{}
		} else if m.active {
			m.active = false
			if m.duration > 0 {
				if reached := min(max(float32(c.Now().Sub(m.start))/float32(m.duration), 0), 1); reached > 0.01 {
					m.retractStart, m.retractFrom = c.Now(), reached
				}
			}
		} else if !m.retractStart.IsZero() && c.Now().Sub(m.retractStart) >= menuHoldRetractDuration {
			m.retractStart = time.Time{}
		}
		if !m.retractStart.IsZero() {
			retractStart, retractFrom := m.retractStart, m.retractFrom
			fill, edge, edgeBack := m.fill, m.edge, m.edgeBack
			item.Draw(func(p *ui.Painter, bounds ui.Rect) {
				t := min(max(float32(p.Now().Sub(retractStart))/float32(menuHoldRetractDuration), 0), 1)
				if t >= 1 {
					return
				}
				inv := 1 - t
				fraction := retractFrom * inv * inv * inv
				fade := inv * inv
				drawMenuHoldFill(
					p, bounds, radius, fraction,
					theme.ScaleAlpha(fill, fade),
					theme.ScaleAlpha(edge, fade),
					theme.ScaleAlpha(edgeBack, fade),
					true,
				)
				p.AnimationFrame()
			})
		}
	}
	return fired
}

func drawMenuHoldFill(p *ui.Painter, bounds ui.Rect, radius, fraction float32, fill, edge, edgeBack ui.Color, showEdge bool) {
	if fraction <= 0 || bounds.W <= 0 || bounds.H <= 0 {
		return
	}
	p.Clip(bounds, radius, func() {
		const edgeWidth = float32(2)
		dx := -bounds.W * (1 - fraction)
		// Translate the full-width wash and leading edge together by continuous
		// floating-point dx so GPU/CPU OpFill applies subpixel antialiasing
		// without Painter.snap integer stepping or 1px fill/edge seam shimmer.
		p.Transform(ui.Translation(dx, 0), 0, 0, func() {
			if fill.A > 0 {
				fillRect := bounds
				if showEdge && edge.A == 255 && fillRect.W > 1 {
					fillRect.W -= 1
				}
				p.Fill(fillRect, fill, 0)
			}
			if showEdge && edge.A > 0 {
				edgeX := bounds.X + bounds.W - edgeWidth
				if edgeBack.A > 0 {
					if bounds.W*fraction > edgeWidth {
						p.Fill(ui.Rect{X: edgeX - edgeWidth, Y: bounds.Y, W: edgeWidth, H: bounds.H}, edgeBack, 0)
					} else {
						p.Fill(ui.Rect{X: bounds.X + bounds.W, Y: bounds.Y, W: edgeWidth, H: bounds.H}, edgeBack, 0)
					}
				}
				p.Fill(ui.Rect{X: edgeX, Y: bounds.Y, W: edgeWidth, H: bounds.H}, edge, 0)
			}
		})
	})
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
			fallbackBg = tok.Action.DangerSurfaceHover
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
		// The highlighted danger row uses a translucent tinted surface. Layer
		// a matching danger wash over the filled span and mark its advancing
		// front with Danger.Mark so progress feels airy and restrained while
		// holding >= 3:1 edge visibility and >= 4.5:1 label legibility.
		unfilled := theme.Composite(tok.Action.DangerSurfaceHover, panelBg)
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
		if cand := theme.ToneFromSeed(unfilled, tok.Mode, tok.HighContrast).FillPressed; acceptable(cand) {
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
