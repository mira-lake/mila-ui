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
		color := tok.Focus.Halo
		switch {
		case tok.Mode == theme.AppearanceBlack:
			color = tok.Border.Hairline
		case a.Highlight != nil:
			color = theme.ToneFromSeed(a.Highlight.Text, tok.Mode, tok.HighContrast).SurfacePressed
		case a.Danger:
			// The highlighted row uses a solid danger fill. Its progress
			// needs the matching solid state to stay visible under the label.
			color = tok.Status.Danger.FillPressed
		}
		hold.Fill(item, start, a.HoldDuration, c.Theme().Radius, color)
	}
	return fired
}
