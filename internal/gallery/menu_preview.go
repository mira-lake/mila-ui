package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderMenuPreview(c *ui.Context, index int, d *menuDemo) {
	if index >= 8 {
		renderMenu(c, index, d)
		return
	}
	tok := theme.TokensFor(c.Theme())
	o := menuDemoOptions(c, index, d)
	o.Trigger.Style.Size = button.Small
	groups := menuDemoGroups(c, index, d)
	o.OnAction = func(id string) { d.Last = menuIntentLabel(groups, id) }
	if !d.Disabled {
		menuBindHints(c, groups, o.OnAction)
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Start).Children(func() {
		switch index {
		case 0:
			menu.DropdownMenu(c, &d.Open, groups, o)
			items := groups[0].Items
			menuPreviewPanel(c, tok).MaxWidth(210).Children(func() {
				for _, idx := range []int{0, 1, len(items) - 1} {
					renderMenuPreviewRow(c, tok, items[idx], false)
				}
			})
		case 1:
			menu.DropdownMenu(c, &d.Open, groups, o)
			viewGroup := groups[1]
			lifecycleGroup := groups[2]
			menuPreviewPanel(c, tok).MaxWidth(220).Children(func() {
				if viewGroup.Label != "" {
					ui.Text(c, viewGroup.Label).Padding(0, 6).FontSize(10).FontWeight(600).TextColor(tok.Text.Tertiary).SingleLine()
				}
				for _, item := range viewGroup.Items {
					renderMenuPreviewRow(c, tok, item, false)
				}
				ui.Box(c).FillWidth().Height(1).Margin(2, 4).Background(tok.Border.Hairline)
				for _, item := range lifecycleGroup.Items {
					renderMenuPreviewRow(c, tok, item, false)
				}
			})
		case 2:
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				menu.DropdownMenu(c, &d.Open, groups, o)
				menuPreviewBadge(c, tok, menuCopy(c.Locale(), "PreviewHover"), true)
			})
			menuPreviewPanel(c, tok).MaxWidth(210).Children(func() {
				ui.Row(c).FillWidth().Padding(2, 6).Gap(6).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, icons.Sparkles()).Size(12, 12).TextColor(tok.Brand.Text)
					ui.Text(c, menuCopy(c.Locale(), "PreviewHoverHint")).FontSize(11).TextColor(tok.Text.Secondary).SingleLine()
				})
				renderMenuPreviewRow(c, tok, groups[0].Items[2], false)
			})
		case 3:
			renderMenuPlacementPreview(c, tok, groups, o, d)
		case 4:
			menu.DropdownMenu(c, &d.Open, groups, o)
			menuPreviewPanel(c, tok).MaxWidth(220).Children(func() {
				renderMenuPreviewRow(c, tok, groups[0].Items[1], false)
				renderMenuPreviewRow(c, tok, groups[1].Items[0], false)
			})
		case 5:
			renderMenuScrollPreview(c, tok, groups, o, d)
		case 6:
			menu.DropdownMenu(c, &d.Open, groups, o)
			menuPreviewPanel(c, tok).MaxWidth(256).Children(func() {
				for _, item := range groups[0].Items[1:] {
					renderMenuPreviewRow(c, tok, item, false)
				}
			})
		case 7:
			menu.DropdownMenu(c, &d.Open, groups, o)
			move := groups[0].Items[1]
			export := groups[0].Items[2]
			ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Start).Children(func() {
				menuPreviewPanel(c, tok).Grow(1).MinWidth(0).Children(func() {
					renderMenuPreviewRow(c, tok, move, true)
					renderMenuPreviewRow(c, tok, export, false)
				})
				if len(move.Children) > 0 {
					menuPreviewPanel(c, tok).Grow(1).MinWidth(0).Children(func() {
						for _, child := range move.Children[0].Items {
							renderMenuPreviewRow(c, tok, child, false)
						}
					})
				}
			})
		}
	})
}

func menuPreviewPanel(c *ui.Context, tok theme.Tokens) ui.Element {
	panel := ui.Column(c).FillWidth().MinWidth(0).Padding(5, 6).Gap(2).Radius(theme.TokensOf(c).Radius.Card).
		Background(tok.Surface.Overlay).Border(theme.BorderWidthBase, tok.Border.Base)
	if tok.Mode == theme.AppearanceBlack {
		panel.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Floating)
	}
	return panel
}

func menuPreviewBadge(c *ui.Context, tok theme.Tokens, text string, selected bool) {
	black := tok.Mode == theme.AppearanceBlack
	pill := ui.Row(c).Padding(2, 6).Radius(theme.TokensOf(c).Radius.Small).AlignItems(ui.Center).Shrink(0).
		Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Subtle)
	fg := tok.Text.Secondary
	if selected {
		fg = tok.Selection.Text
		if black {
			pill.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Base)
		} else {
			pill.Background(tok.Selection.Surface).Border(theme.BorderWidthBase, tok.Selection.Border)
		}
	} else if black {
		pill.Background(tok.Surface.Canvas)
	}
	pill.Children(func() {
		ui.Text(c, text).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(10).TextColor(fg).SingleLine()
	})
}

func renderMenuPreviewRow(c *ui.Context, tok theme.Tokens, item menu.Entry, selected bool) {
	black := tok.Mode == theme.AppearanceBlack
	c.Key(item.ID)
	fg := tok.Text.Primary
	weight := 400
	row := ui.Row(c).FillWidth().MinWidth(0).Padding(2, 6).Gap(6).Radius(theme.TokensOf(c).Radius.Small).AlignItems(ui.Center)
	switch {
	case item.Disabled:
		fg = tok.Disabled.Text
	case item.Danger:
		fg = tok.Status.Danger.Text
	case item.Highlight != nil:
		weight = 500
		if black {
			row.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Brand.Primary)
		} else {
			row.Background(item.Highlight.Background)
			fg = item.Highlight.Text
		}
	case selected:
		fg = tok.Selection.Text
		weight = 500
		if black {
			row.Background(tok.Surface.Canvas).Border(theme.BorderWidthBase, tok.Border.Base)
		} else {
			row.Background(tok.Selection.Surface)
		}
	}

	row.Children(func() {
		if item.Icon != nil {
			ui.Icon(c, item.Icon).Size(12, 12).TextColor(fg).Shrink(0)
		}
		if item.Prefix != "" {
			ui.Text(c, item.Prefix).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(10).TextColor(tok.Text.Tertiary).SingleLine().Shrink(0)
		}
		ui.Text(c, item.Label).FontSize(11).FontWeight(weight).TextColor(fg).SingleLine().Grow(1).MinWidth(0)
		if item.Checked != nil {
			if *item.Checked {
				ui.Icon(c, icons.Check()).Size(12, 12).TextColor(tok.Selection.Mark).Shrink(0)
			} else {
				ui.Box(c).Size(10, 10).Radius(theme.TokensOf(c).Radius.Micro).Border(theme.BorderWidthBase, tok.Border.Control).Shrink(0)
			}
		}
		if item.Shortcut != nil && item.Shortcut.Hint != "" {
			ui.Text(c, item.Shortcut.Hint).Font(theme.TokensOf(c).Typography.MonoFont).FontSize(10).TextColor(tok.Text.Muted).SingleLine().Shrink(0)
		}
		if item.TrailingIcon != nil {
			ui.Icon(c, item.TrailingIcon).Size(12, 12).TextColor(tok.Text.Secondary).Shrink(0)
		}
		if len(item.Children) > 0 {
			chevronColor := tok.Text.Tertiary
			if selected {
				chevronColor = tok.Selection.Text
			}
			ui.Icon(c, icons.ChevronRight()).Size(11, 11).TextColor(chevronColor).Shrink(0)
		}
	})
}

func renderMenuPlacementPreview(c *ui.Context, tok theme.Tokens, groups []menu.MenuGroup, o menu.Options, d *menuDemo) {
	ui.Column(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			menuPreviewBadge(c, tok, "↑ above-start", d.Placement == "above-start")
			menuPreviewBadge(c, tok, "↑ above-end", d.Placement == "above-end")
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			menuPreviewBadge(c, tok, "← before", d.Placement == "before")
			menu.DropdownMenu(c, &d.Open, groups, o)
			menuPreviewBadge(c, tok, "after →", d.Placement == "after")
		})
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			menuPreviewBadge(c, tok, "↓ below-start", d.Placement == "" || d.Placement == "below-start")
			menuPreviewBadge(c, tok, "↓ below-end", d.Placement == "below-end")
		})
	})
}

func renderMenuScrollPreview(c *ui.Context, tok theme.Tokens, groups []menu.MenuGroup, o menu.Options, d *menuDemo) {
	items := groups[0].Items
	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		menu.DropdownMenu(c, &d.Open, groups, o)
		menuPreviewBadge(c, tok, fmt.Sprintf("%d · max %g", len(items), o.MaxHeight), false)
	})
	menuPreviewPanel(c, tok).MaxWidth(220).Children(func() {
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Stretch).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				for _, item := range items[:min(3, len(items))] {
					renderMenuPreviewRow(c, tok, item, false)
				}
			})
			ui.Column(c).Width(4).Padding(2, 0).Radius(theme.RadiusPill).Background(tok.Surface.Inset).Children(func() {
				ui.Box(c).FillWidth().Height(20).Radius(theme.RadiusPill).Background(tok.Border.Strong)
			})
		})
	})
}
