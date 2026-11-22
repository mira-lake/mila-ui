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
	if a.Highlight != nil {
		unfilled := theme.Composite(a.Highlight.Background, panelBg)
		fg := a.Highlight.Text
		if fg.A == 0 {
			fg = tok.Text.Primary
		} else if fg.A < 255 {
			fg = theme.Composite(fg, unfilled)
		}
		fill = customHoldFill(tok, unfilled, panelBg, fg, whitePole, darkPole, a.Highlight.Background.A == 255)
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
// that stays visibly distinct from the composited unfilled surface and preserves
// label legibility (at least AA 4.5:1 whenever the host highlight is AA).
func customHoldFill(tok theme.Tokens, unfilled, panelBg, fg, whitePole, darkPole ui.Color, opaqueHighlight bool) ui.Color {
	orig := theme.ContrastRatio(fg, unfilled)
	minText := theme.ContrastNormalText
	if orig < theme.ContrastNormalText {
		if orig < theme.ContrastNonText {
			// Degenerate host highlight with unreadable fg/bg: fall back to the
			// semantic selection fill composited over the menu panel.
			fallback := theme.Composite(tok.Selection.SurfacePressed, panelBg)
			if fallback != unfilled {
				return fallback
			}
			away := theme.ContrastInk(unfilled, whitePole, darkPole)
			return unfilled.Mix(away, .24)
		}
		minText = orig
	}
	acceptable := func(cand ui.Color) bool {
		return theme.ContrastRatio(fg, cand) >= minText && theme.ContrastRatio(cand, unfilled) >= 1.15
	}
	if opaqueHighlight {
		if cand := theme.ToneFromSeed(unfilled, tok.Mode, tok.HighContrast).FillPressed; acceptable(cand) {
			return cand
		}
	}
	// Prefer subtle pressed darkening when it keeps label contrast intact
	// (e.g., translucent or light custom highlights).
	for _, step := range [2]float32{.18, .28} {
		if cand := unfilled.Mix(darkPole, step); acceptable(cand) {
			return cand
		}
	}
	// When darkening would breach label contrast (e.g., mid-gray #757575 with
	// black text), shift away from fg so contrast strictly improves while
	// remaining clearly distinct from unfilled.
	away := theme.ContrastInk(fg, whitePole, darkPole)
	for _, step := range [4]float32{.20, .32, .50, 1} {
		if cand := unfilled.Mix(away, step); acceptable(cand) {
			return cand
		}
	}
	return theme.Composite(tok.Selection.SurfacePressed, panelBg)
}

// holdEdgeColor picks an advancing-edge color with >= 3:1 contrast against both
// the unfilled and filled regions, preferring candidates distinct from label ink.
func holdEdgeColor(tok theme.Tokens, unfilled, filled, fg, whitePole, darkPole ui.Color) ui.Color {
	candidates := [...]ui.Color{
		tok.Action.InlineHover,
		tok.Focus.Ring,
		whitePole,
		darkPole,
		fg.Mix(whitePole, .35),
		fg.Mix(darkPole, .35),
		fg,
	}
	for _, cand := range candidates {
		if theme.ContrastRatio(cand, unfilled) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, filled) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, fg) >= 1.30 {
			return cand
		}
	}
	for _, cand := range candidates {
		if theme.ContrastRatio(cand, unfilled) >= theme.ContrastNonText &&
			theme.ContrastRatio(cand, filled) >= theme.ContrastNonText {
			return cand
		}
	}
	best := candidates[0]
	bestScore := min(theme.ContrastRatio(best, unfilled), theme.ContrastRatio(best, filled))
	for _, cand := range candidates[1:] {
		score := min(theme.ContrastRatio(cand, unfilled), theme.ContrastRatio(cand, filled))
		if score > bestScore {
			best, bestScore = cand, score
		}
	}
	return best
}
