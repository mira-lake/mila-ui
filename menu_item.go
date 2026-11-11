package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// menuEntryContent owns the same visible columns for dropdown and object menus.
// legacyIcon preserves existing ObjectAction icon callbacks without retaining UI.
func menuEntryContent(c *ui.Context, item ui.Element, e MenuEntry, legacyIcon func(*ui.Context), submenu bool) {
	t := c.Theme()
	StyleMenuItem(c, item).Label(e.Label).Gap(SpaceInline).MinHeight(34).AlignItems(ui.Center)
	foreground, secondary := t.Text, t.TextMuted
	item.Background(ui.Transparent)
	if e.Danger {
		foreground = t.Danger
	}
	if item.Highlighted() && !item.IsDisabled() {
		item.Background(t.SurfaceHover)
		if e.Danger {
			p := Colors(t.Dark)
			item.Background(p.DestructiveFill)
			foreground, secondary = p.OnDestructive, p.OnDestructive.Alpha(.8)
		}
		if e.Highlight != nil {
			item.Background(e.Highlight.Background)
			foreground, secondary = e.Highlight.Text, e.Highlight.Text.Alpha(.8)
		}
	}
	item.TextColor(foreground)
	if e.Shortcut != nil {
		item.KeyShortcuts(e.Shortcut.Modifiers, e.Shortcut.Key)
	}
	item.Children(func() {
		ui.Box(c).Size(IconDefault, IconDefault).Shrink(0).Center().AccessHidden(true).Children(func() {
			switch {
			case e.Checked != nil && *e.Checked:
				ui.Icon(c, icons.Check()).Size(IconDefault, IconDefault)
			case e.Icon != nil:
				ui.Icon(c, e.Icon).Size(IconDefault, IconDefault)
			case legacyIcon != nil:
				legacyIcon(c)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(SpaceMicro).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(SpaceInline).Children(func() {
				if e.Prefix != "" {
					ui.Text(c, e.Prefix).Font("monospace").FontSize(FontCaption).TextColor(secondary).Shrink(0).AccessHidden(true)
				}
				ui.Text(c, e.Label).MinWidth(0).Shrink(1).SingleLine()
			})
			if e.Description != "" {
				item.DescribedBy(ui.Text(c, e.Description).FontSize(FontCaption).TextColor(secondary).LineHeight(1.5))
			}
		})
		if e.Shortcut != nil && e.Shortcut.Hint != "" {
			ui.Text(c, e.Shortcut.Hint).FontSize(FontCaption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		if submenu {
			chevron := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				chevron = icons.ChevronLeft()
			}
			ui.Icon(c, chevron).Size(IconSmall, IconSmall).Shrink(0).AccessHidden(true)
		} else if e.TrailingIcon != nil {
			ui.Icon(c, e.TrailingIcon).Size(IconSmall, IconSmall).Shrink(0).TextColor(secondary).AccessHidden(true)
		}
	})
}
