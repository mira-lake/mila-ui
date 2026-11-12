package mila

import "github.com/egoist/mygo/ui"

// The row remains a native menu item. KeepOpen prevents short clicks from
// dismissing it; the focused panel retains arrows, typeahead, Tab and Escape.
func holdMenuItem(c *ui.Context, item, panel ui.Element, a ObjectAction) bool {
	hint := componentText(c, "holdHint", map[string]any{"seconds": a.HoldDuration.Seconds()})
	if a.Reason != "" {
		hint = a.Reason + "\n" + hint
	}
	item.KeepOpen().Description(hint)
	fired := holdInput(c, item, panel, item.Highlighted() && panel.Focused(), a.HoldDuration)
	g := ui.Local(item, "mila-hold", func() holdGesture { return holdGesture{} })
	if !g.start.IsZero() {
		color := c.Theme().Focus.Alpha(.22)
		if a.Danger {
			color = Colors(c.Theme().Dark).OnDestructive.Alpha(.24)
		}
		if a.Highlight != nil {
			color = a.Highlight.Text.Alpha(.24)
		}
		holdFill(item, g.start, a.HoldDuration, c.Theme().Radius, color)
	}
	return fired
}
