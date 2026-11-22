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
		progress := theme.TokensFor(c.Theme()).Progress
		item.Children(func() {
			// A dedicated track gives the moving edge a known backing and
			// keeps progress paint out of the host's label and highlight.
			const height = 3.0
			track := ui.Box(c.Key("hold-progress")).Absolute().Left(4).Right(4).Bottom(3).
				Height(height).Radius(height / 2).Background(progress.Track).IgnoreInput(true).AccessHidden(true)
			hold.Fill(track, start, a.HoldDuration, height/2, progress.Active)
		})
	}
	return fired
}
