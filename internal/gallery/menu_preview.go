package gallery

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderMenuPreview(index int, d *menuDemo) {
	c := ui.Current()
	if index >= 8 {
		renderMenu(index, d)
		return
	}
	tok := theme.TokensOf()
	ui.DynamicOn(c.Locale, func(language string) {
		o := readers.UntrackValue(func() menu.Options { return menuDemoOptions(index, d) })
		o.Trigger.Style.Size = button.Small
		groups := readers.UntrackValue(func() []menu.MenuGroup { return menuDemoGroups(language, index, d) })
		groupsFn := func() []menu.MenuGroup { return menuDemoGroups(c.Locale(), index, d) }
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Start)).Children(func() {
			switch index {
			case 0:
				menuDropdown(index, d, groupsFn, groups, o)
				items := groups[0].Items
				menuPreviewPanel().Style(s.MaxWidth(210)).Children(func() {
					for _, idx := range []int{0, 1, len(items) - 1} {
						renderMenuPreviewRow(tok, items[idx], false)
					}
				})
			case 1:
				menuDropdown(index, d, groupsFn, groups, o)
				viewGroup := groups[1]
				lifecycleGroup := groups[2]
				menuPreviewPanel().Style(s.MaxWidth(220)).Children(func() {
					if viewGroup.Label != "" {
						ui.Text(viewGroup.Label).Style(s.Padding(0, 6), s.FontSize(10), s.FontWeight(600), paintutil.TertiaryText(tok), s.SingleLine(true))
					}
					for _, item := range viewGroup.Items {
						renderMenuPreviewRow(tok, item, false)
					}
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(2, 4), s.Background(func() s.Color { return tok.Get().Border.Hairline }))
					for _, item := range lifecycleGroup.Items {
						renderMenuPreviewRow(tok, item, false)
					}
				})
			case 2:
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
					menuDropdown(index, d, groupsFn, groups, o)
					menuPreviewBadge(func() string { return menuCopy(c.Locale(), "PreviewHover") }, func() bool { return true })
				})
				menuPreviewPanel().Style(s.MaxWidth(210)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Padding(2, 6), s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Icon(icons.Sparkles()).Style(s.Width(12), s.Height(12), s.TextColor(func() s.Color { return tok.Get().Brand.Text }))
						ui.Text(menuCopy(language, "PreviewHoverHint")).Style(s.FontSize(11), paintutil.SecondaryText(tok), s.SingleLine(true))
					})
					renderMenuPreviewRow(tok, groups[0].Items[2], false)
				})
			case 3:
				renderMenuPlacementPreview(groupsFn, groups, o, d)
			case 4:
				menuDropdown(index, d, groupsFn, groups, o)
				menuPreviewPanel().Style(s.MaxWidth(220)).Children(func() {
					renderMenuPreviewRow(tok, groups[0].Items[1], false)
					renderMenuPreviewRow(tok, groups[1].Items[0], false)
				})
			case 5:
				renderMenuScrollPreview(tok, groupsFn, groups, o, d)
			case 6:
				menuDropdown(index, d, groupsFn, groups, o)
				menuPreviewPanel().Style(s.MaxWidth(256)).Children(func() {
					for _, item := range groups[0].Items[1:] {
						renderMenuPreviewRow(tok, item, false)
					}
				})
			case 7:
				menuDropdown(index, d, groupsFn, groups, o)
				move := groups[0].Items[1]
				export := groups[0].Items[2]
				ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(6), s.Align(s.Start)).Children(func() {
					menuPreviewPanel().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
						renderMenuPreviewRow(tok, move, true)
						renderMenuPreviewRow(tok, export, false)
					})
					if len(move.Children) > 0 {
						menuPreviewPanel().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
							for _, child := range move.Children[0].Items {
								renderMenuPreviewRow(tok, child, false)
							}
						})
					}
				})
			}
		})
	})
}

func menuPreviewPanel() ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(5, 6), s.Gap(2), s.BorderWidth(theme.BorderWidthBase), theme.Style(func(tok *theme.Tokens) s.Attr {
		bg, border := tok.Surface.Overlay, tok.Border.Base
		if tok.Mode == theme.AppearanceBlack {
			bg, border = tok.Surface.Canvas, tok.Border.Floating
		}
		return s.Of(s.Radius(tok.Radius.Card), s.Background(bg), s.BorderColor(border))
	}))
}

func menuPreviewBadge(text func() string, selected func() bool) {
	ui.Row().Style(s.Padding(2, 6), s.Align(s.Center), s.NoShrink(true), s.BorderWidth(theme.BorderWidthBase), theme.Style(func(tok *theme.Tokens) s.Attr {
		bg, border, fg := tok.Surface.Inset, tok.Border.Subtle, tok.Text.Secondary
		if selected() {
			bg, border, fg = tok.Selection.Surface, tok.Selection.Border, tok.Selection.Text
		}
		if tok.Mode == theme.AppearanceBlack {
			bg = tok.Surface.Canvas
			if selected() {
				border = tok.Border.Base
			}
		}
		return s.Of(s.Radius(tok.Radius.Small), s.Background(bg), s.BorderColor(border), s.TextColor(fg))
	})).Children(func() {
		ui.Text(text).Style(theme.Style(func(tok *theme.Tokens) s.Attr { return s.Font(tok.Typography.MonoFont) }), s.FontSize(10), s.SingleLine(true))
	})
}

func renderMenuPreviewRow(tok ui.Reader[*theme.Tokens], item menu.Entry, selected bool) {
	fg := func() s.Color {
		t := tok.Get()
		switch {
		case item.Disabled:
			return t.Disabled.Text
		case item.Danger:
			return t.Status.Danger.Text
		case item.Highlight != nil && t.Mode != theme.AppearanceBlack:
			return item.Highlight.Text
		case selected:
			return t.Selection.Text
		default:
			return t.Text.Primary
		}
	}
	weight := 400
	if item.Highlight != nil || selected {
		weight = 500
	}
	row := ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(2, 6), s.Gap(6), s.Align(s.Center), theme.Style(func(t *theme.Tokens) s.Attr {
		radius := s.Radius(t.Radius.Small)
		if item.Highlight == nil && !selected {
			return radius
		}
		bg, border := t.Selection.Surface, t.Border.Base
		if item.Highlight != nil {
			bg, border = item.Highlight.Background, t.Brand.Primary
		}
		if t.Mode == theme.AppearanceBlack {
			return s.Of(radius, s.Background(t.Surface.Canvas), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(border))
		}
		return s.Of(radius, s.Background(bg))
	}))
	row.Children(func() {
		if item.Icon != nil {
			ui.Icon(item.Icon).Style(s.Width(12), s.Height(12), s.TextColor(fg), s.NoShrink(true))
		}
		if item.Prefix != "" {
			ui.Text(item.Prefix).Style(theme.Style(func(tok *theme.Tokens) s.Attr { return s.Font(tok.Typography.MonoFont) }), s.FontSize(10), paintutil.TertiaryText(tok), s.SingleLine(true), s.NoShrink(true))
		}
		ui.Text(item.Label).Style(s.FontSize(11), s.FontWeight(s.Weight(weight)), s.TextColor(fg), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
		if item.Checked != nil {
			ui.Show(item.Checked.Get, func() {
				ui.Icon(icons.Check()).Style(s.Width(12), s.Height(12), s.TextColor(func() s.Color { return tok.Get().Selection.Mark }), s.NoShrink(true))
			}, func() {
				ui.Box().Style(s.Width(10), s.Height(10), paintutil.MicroRadius(theme.TokensOf()), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(func() s.Color { return tok.Get().Border.Control }), s.NoShrink(true))
			})
		}
		if item.Shortcut != nil && item.Shortcut.Hint != "" {
			ui.Text(item.Shortcut.Hint).Style(theme.Style(func(tok *theme.Tokens) s.Attr { return s.Font(tok.Typography.MonoFont) }), s.FontSize(10), paintutil.MutedText(tok), s.SingleLine(true), s.NoShrink(true))
		}
		if item.TrailingIcon != nil {
			ui.Icon(item.TrailingIcon).Style(s.Width(12), s.Height(12), paintutil.SecondaryText(tok), s.NoShrink(true))
		}
		if len(item.Children) > 0 {
			chevronColor := func() s.Color { return tok.Get().Text.Tertiary }
			if selected {
				chevronColor = func() s.Color { return tok.Get().Selection.Text }
			}
			ui.Icon(icons.ChevronRight()).Style(s.Width(11), s.Height(11), s.TextColor(chevronColor), s.NoShrink(true))
		}
	})
}

func renderMenuPlacementPreview(groupsFn func() []menu.MenuGroup, groups []menu.MenuGroup, o menu.Options, d *menuDemo) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			menuPreviewBadge(readers.Fixed("↑ above-start"), textEquals(d.Placement, "above-start"))
			menuPreviewBadge(readers.Fixed("↑ above-end"), textEquals(d.Placement, "above-end"))
		})
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			menuPreviewBadge(readers.Fixed("← before"), textEquals(d.Placement, "before"))
			menuDropdown(3, d, groupsFn, groups, o)
			menuPreviewBadge(readers.Fixed("after →"), textEquals(d.Placement, "after"))
		})
		ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
			menuPreviewBadge(readers.Fixed("↓ below-start"), func() bool { return d.Placement.Get() == "" || d.Placement.Get() == "below-start" })
			menuPreviewBadge(readers.Fixed("↓ below-end"), textEquals(d.Placement, "below-end"))
		})
	})
}

func renderMenuScrollPreview(tok ui.Reader[*theme.Tokens], groupsFn func() []menu.MenuGroup, groups []menu.MenuGroup, o menu.Options, d *menuDemo) {
	items := groups[0].Items
	ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
		menuDropdown(5, d, groupsFn, groups, o)
		menuPreviewBadge(func() string { return fmt.Sprintf("%d · max %g", len(items), menuDemoMaxHeight(d)) }, func() bool { return false })
	})
	menuPreviewPanel().Style(s.MaxWidth(220)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Stretch)).Children(func() {
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(2)).Children(func() {
				for _, item := range items[:min(3, len(items))] {
					renderMenuPreviewRow(tok, item, false)
				}
			})
			ui.Column().Style(s.Width(4), s.Padding(2, 0), s.Radius(theme.RadiusPill), paintutil.SurfaceInset(tok)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(20), s.Radius(theme.RadiusPill), s.Background(func() s.Color { return tok.Get().Border.Strong }))
			})
		})
	})
}
