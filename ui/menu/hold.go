package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/hold"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The row remains a native menu item. KeepOpen prevents short clicks from
// dismissing it; the focused panel retains arrows, typeahead, Tab and Escape.
func holdMenuItem(c *ui.Context, item, panel ui.Element, a ActionItem) bool {
	hint := i18n.Text(c, "holdHint", map[string]any{"seconds": a.HoldDuration.Seconds()})
	if a.Reason != "" {
		hint = a.Reason + "\n" + hint
	}
	item.KeepOpen().Description(hint)
	fired := hold.Input(c, item, panel, item.Highlighted() && panel.Focused(), a.HoldDuration)
	if start := hold.Start(item); !start.IsZero() {
		tok := theme.TokensFor(c.Theme())
		fill, edge := holdMenuColors(tok, a, item.Pressed() && !item.IsDisabled())
		hold.FillWithEdge(item, start, a.HoldDuration, c.Theme().Radius, fill, edge)
	}
	return fired
}

// resolveMenuHighlight resolves host-supplied MenuHighlight colors against the
// row's fallback face and foreground ink so zero-alpha fields never paint
// transparent text and item rendering agrees with hold-progress rendering.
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
		whitePole := tok.Status.Danger.OnFill
		darkPole := theme.ContrastInk(whitePole, tok.Text.Primary, tok.Surface.Inset)
		fg = theme.ContrastInk(theme.Composite(bg, panelBg), whitePole, darkPole)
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

func holdEdgeCandidates(tok theme.Tokens, whitePole, darkPole ui.Color) [12]ui.Color {
	return [12]ui.Color{
		tok.Action.InlineHover,
		tok.Focus.Ring,
		whitePole,
		darkPole,
		tok.Status.Info.Fill,
		tok.Status.Danger.Fill,
		whitePole.Mix(tok.Status.Info.Fill, .22),
		whitePole.Mix(tok.Status.Info.Fill, .35),
		whitePole.Mix(tok.Status.Info.Fill, .55),
		darkPole.Mix(tok.Status.Info.Fill, .55),
		darkPole.Mix(tok.Action.InlineHover, .35),
		darkPole.Mix(whitePole, .55),
	}
}

func strictHoldEdge(tok theme.Tokens, unfilled, filled, fg, whitePole, darkPole ui.Color) (ui.Color, bool) {
	fgUnfilled := theme.Composite(fg, unfilled)
	fgFilled := theme.Composite(fg, filled)
	for _, cand := range holdEdgeCandidates(tok, whitePole, darkPole) {
		if cand == fgUnfilled || cand == fgFilled {
			continue
		}
		if theme.ContrastRatio(cand, unfilled) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, filled) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, fgUnfilled) >= 1.30 &&
			theme.ContrastRatio(cand, fgFilled) >= 1.30 {
			return cand, true
		}
	}
	return ui.Color{}, false
}

// holdEdgeColor picks an advancing-edge color with >= 3:1 contrast against both
// the unfilled and filled regions while staying distinct from the label ink.
func holdEdgeColor(tok theme.Tokens, unfilled, filled, fg, whitePole, darkPole ui.Color) ui.Color {
	if cand, ok := strictHoldEdge(tok, unfilled, filled, fg, whitePole, darkPole); ok {
		return cand
	}
	candidates := holdEdgeCandidates(tok, whitePole, darkPole)
	fgUnfilled := theme.Composite(fg, unfilled)
	fgFilled := theme.Composite(fg, filled)
	best := ui.Color{}
	bestFg := -1.0
	for _, cand := range candidates {
		if cand == fgUnfilled || cand == fgFilled {
			continue
		}
		if theme.ContrastRatio(cand, unfilled) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, filled) >= theme.ContrastNonText {
			score := min(theme.ContrastRatio(cand, fgUnfilled), theme.ContrastRatio(cand, fgFilled))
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
		if cand == fgUnfilled || cand == fgFilled {
			continue
		}
		distinct := min(theme.ContrastRatio(cand, fgUnfilled), theme.ContrastRatio(cand, fgFilled)) >= 1.30
		score := min(theme.ContrastRatio(cand, unfilled), theme.ContrastRatio(cand, filled))
		if (distinct && !bestDistinct) || (distinct == bestDistinct && score > bestScore) {
			best, bestScore, bestDistinct = cand, score, distinct
		}
	}
	return best
}
