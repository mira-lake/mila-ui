package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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
	fired := hold.Input(c, item, panel, item.Highlighted() && panel.Focused(), a.HoldDuration)
	if start := hold.Start(item); !start.IsZero() {
		tok := menuTokens(c, appearance)
		fill, edge := holdMenuColors(tok, a, item.Pressed() && !item.IsDisabled())
		hold.FillWithEdge(item, start, a.HoldDuration, c.Theme().Radius, fill, edge)
	}
	return fired
}

// resolveMenuHighlight resolves host-supplied MenuHighlight colors against the
// row's fallback face and foreground ink so zero-alpha fields never paint
// transparent text, auto-selected text always meets WCAG AA (>= 4.5:1), and
// item rendering agrees with hold-progress rendering.
func resolveMenuHighlight(tok theme.Tokens, h *MenuHighlight, fallbackBg, fallbackFg ui.Color) (bg, fg ui.Color) {
	bg, fg = fallbackBg, fallbackFg
	if h == nil {
		return bg, fg
	}
	if h.Background.A > 0 {
		bg = h.Background
	}
	if h.Text.A > 0 {
		fg = h.Text
	} else if h.Background.A > 0 {
		panelBg := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
		surface := theme.Composite(bg, panelBg)
		whitePole := tok.Status.Danger.OnFill
		darkPole := theme.ContrastInk(whitePole, tok.Text.Primary, tok.Surface.Inset)
		fg = theme.ContrastInk(surface, whitePole, darkPole)
		if theme.ContrastRatio(fg, surface) < theme.ContrastNormalText {
			fg = theme.ContrastInk(surface, whitePole, menuPureBlack(tok, whitePole))
		}
	}
	return bg, fg
}

// holdMenuColors selects the full-row hold fill and contrasting leading edge
// beneath the row's label across Light, Dark, OLED Black, High Contrast,
// danger, default, and host-supplied custom highlights.
func holdMenuColors(tok theme.Tokens, a ActionItem, pressed bool) (fill, edge ui.Color) {
	if tok.Mode == theme.AppearanceBlack {
		if a.Danger {
			// Keep Danger.Mark in both normal and High Contrast OLED so the
			// leading edge stays distinct from Danger.Text while holding >= 3:1
			// against both pure black and Danger.FillPressed.
			return tok.Status.Danger.FillPressed, tok.Status.Danger.Mark
		}
		edge = tok.Focus.Ring
		if edge == tok.Text.Primary {
			// In High Contrast OLED both Focus.Ring and Text.Primary are #ffffff;
			// use InlineHover so the edge stays >= 3:1 on both sides without
			// matching the white label ink.
			edge = tok.Action.InlineHover
		}
		return tok.Border.Hairline, edge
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
			fallbackBg = tok.Action.DangerFill
			fallbackFg = tok.Action.OnDangerFill
		}
		bg, fg := resolveMenuHighlight(tok, a.Highlight, fallbackBg, fallbackFg)
		if bg.A < 255 && tok.Surface.Overlay.A < 255 {
			// Both the menu panel and the custom highlight are translucent, so
			// pixels beneath the label depend on arbitrary host content behind
			// the panel. Preserve those pixels so text legibility never drops
			// and use the advancing edge (evaluated against both dark and light
			// backdrop extremes) to carry progress.
			pureBlack := menuPureBlack(tok, whitePole)
			unfilledDark := theme.Composite(bg, theme.Composite(tok.Surface.Overlay, pureBlack))
			unfilledLight := theme.Composite(bg, theme.Composite(tok.Surface.Overlay, whitePole))
			edge = holdEdgeColor(tok, unfilledDark, unfilledLight, fg, whitePole, darkPole)
			return ui.Transparent, edge
		}
		unfilled := theme.Composite(bg, panelBg)
		fill = customHoldFill(tok, unfilled, fg, whitePole, darkPole, bg.A == 255)
		filledBg := theme.Composite(fill, unfilled)
		edge = holdEdgeColor(tok, unfilled, filledBg, fg, whitePole, darkPole)
		return fill, edge
	}
	if a.Danger {
		// The highlighted row uses a solid danger fill. Fill the full row with
		// the pressed danger shade and mark its advancing edge with a rose-white
		// mix that stays >= 3:1 against both danger fills without matching the
		// white label ink.
		edge = tok.Status.Danger.Fill.Mix(tok.Status.Danger.OnFill, .60)
		return tok.Status.Danger.FillPressed, edge
	}
	unfilled := tok.Surface.Hover
	if pressed {
		unfilled = tok.Surface.Pressed
	}
	unfilled = theme.Composite(unfilled, panelBg)
	fill = tok.Selection.SurfacePressed
	filledBg := theme.Composite(fill, unfilled)
	edge = holdEdgeColor(tok, unfilled, filledBg, tok.Text.Primary, whitePole, darkPole)
	return fill, edge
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
