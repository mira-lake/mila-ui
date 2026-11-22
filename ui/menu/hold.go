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
		fill, edge := holdMenuColors(tok, a)
		hold.FillWithEdge(item, start, a.HoldDuration, c.Theme().Radius, fill, edge)
	}
	return fired
}

// holdMenuColors selects the full-row hold fill and contrasting leading edge
// beneath the row's label across Light, Dark, OLED Black, High Contrast,
// danger, default, and host-supplied custom highlights.
func holdMenuColors(tok theme.Tokens, a ActionItem) (fill, edge ui.Color) {
	if tok.Mode == theme.AppearanceBlack {
		if a.Danger {
			edge = tok.Status.Danger.Mark
			if tok.HighContrast {
				edge = tok.Status.Danger.Text
			}
			return tok.Status.Danger.FillPressed, edge
		}
		return tok.Border.Hairline, tok.Focus.Ring
	}
	if a.Highlight != nil {
		bg, fg := a.Highlight.Background, a.Highlight.Text
		fill = theme.ToneFromSeed(bg, tok.Mode, tok.HighContrast).FillPressed
		if fill == bg || theme.ContrastRatio(fg, fill) < theme.ContrastNormalText {
			if alt := bg.Mix(fg, .18); theme.ContrastRatio(fg, alt) >= theme.ContrastNormalText {
				fill = alt
			}
		}
		edge = fg
		if theme.ContrastRatio(edge, bg) < theme.ContrastNonText || theme.ContrastRatio(edge, fill) < theme.ContrastNonText {
			edge = theme.ContrastInk(bg, tok.Text.Primary, tok.Surface.Canvas)
		}
		return fill, edge
	}
	if a.Danger {
		// The highlighted row uses a solid danger fill. Fill the full row with
		// the pressed danger shade and mark its advancing edge cleanly.
		edge = tok.Status.Danger.Fill.Mix(tok.Status.Danger.OnFill, .65)
		if tok.HighContrast {
			edge = tok.Status.Danger.OnFill
		}
		return tok.Status.Danger.FillPressed, edge
	}
	return tok.Selection.SurfacePressed, tok.Focus.Ring
}
