package filter

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// facetRowChildren shares presentation while each native host owns its input.
func facetRowChildren(c *ui.Context, tok theme.Tokens, label, hint string, icon *ui.SVG, branch, checked, disabled bool) {
	activeBranch := branch && !disabled && hint != ""
	if icon != nil {
		ink := tok.Text.Muted
		switch {
		case checked:
			ink = tok.Text.Primary
		case activeBranch:
			ink = tok.Text.Secondary
		}
		ui.Icon(c, icon).Size(14, 14).TextColor(ink).Shrink(0).AccessHidden(true)
	}
	weight := 400
	if checked {
		weight = 500
	}
	ui.Text(c, label).FontSize(tok.Typography.Label).FontWeight(weight).Grow(1).MinWidth(0).SingleLine()
	if hint != "" {
		if activeBranch && tok.Mode != theme.AppearanceBlack {
			ui.Box(c).Padding(1, 6).Radius(tok.Radius.Small).Background(tok.Surface.Raised).Border(1, tok.Border.Subtle).Shrink(0).Children(func() {
				ui.Text(c, hint).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).MaxWidth(96).MinWidth(0).SingleLine()
			})
		} else {
			ui.Text(c, hint).FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).MaxWidth(104).MinWidth(0).SingleLine()
		}
	}
	switch {
	case branch:
		chevron := icons.ChevronRight()
		if c.Direction() == ui.RightToLeft {
			chevron = icons.ChevronLeft()
		}
		ui.Icon(c, chevron).Size(12, 12).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
	case checked:
		ui.Icon(c, icons.Check()).Size(14, 14).TextColor(tok.Selection.Mark).Shrink(0).AccessHidden(true)
	default:
		ui.Box(c).Size(14, 14).Shrink(0)
	}
}
