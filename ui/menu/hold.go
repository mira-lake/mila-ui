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
		t := c.Theme()
		color := t.Focus.Alpha(.22)
		switch {
		case theme.ModeOf(t) == theme.AppearanceBlack:
			color = t.TextMuted.Alpha(.24)
		case a.Highlight != nil:
			color = a.Highlight.Text.Alpha(.24)
		case a.Danger:
			color = theme.Colors(t.Dark).OnDestructive.Alpha(.24)
		}
		hold.Fill(item, start, a.HoldDuration, t.Radius, color)
	}
	return fired
}
