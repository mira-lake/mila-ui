package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
)

// menuEntryContent owns the same visible columns for dropdown and object menus.
// legacyIcon preserves existing ObjectAction icon callbacks without retaining UI.
func menuEntryContent(c *ui.Context, item ui.Element, e MenuEntry, legacyIcon func(*ui.Context), submenu bool, prefixWidth float32) {
	t := c.Theme()
	StyleMenuItem(c, item).Label(e.Label).Gap(theme.SpaceInline).MinHeight(34).AlignItems(ui.Center)
	foreground, secondary := t.Text, t.TextMuted
	cutout := t.Surface
	item.Background(ui.Transparent)
	if e.Danger {
		foreground = t.Danger
	}
	if item.Highlighted() && !item.IsDisabled() {
		item.Background(t.SurfaceHover)
		cutout = t.SurfaceHover
		if e.Danger {
			p := theme.Colors(t.Dark)
			item.Background(p.DestructiveFill)
			cutout = p.DestructiveFill
			foreground, secondary = p.OnDestructive, p.OnDestructive.Alpha(.8)
		}
		if e.Highlight != nil {
			item.Background(e.Highlight.Background)
			cutout = e.Highlight.Background
			foreground, secondary = e.Highlight.Text, e.Highlight.Text.Alpha(.8)
		}
	}
	item.TextColor(foreground)
	if e.Shortcut != nil {
		item.KeyShortcuts(e.Shortcut.Modifiers, e.Shortcut.Key)
	}

	var badgeSummaries []string
	if e.IconBadge != nil {
		if s := badge.AccessibleSummary(c, *e.IconBadge); s != "" {
			badgeSummaries = append(badgeSummaries, s)
		}
	}
	if e.Badge != nil {
		if s := badge.AccessibleSummary(c, *e.Badge); s != "" && (len(badgeSummaries) == 0 || badgeSummaries[0] != s) {
			badgeSummaries = append(badgeSummaries, s)
		}
	}
	badgeDesc := strings.Join(badgeSummaries, " · ")
	if e.Description == "" && badgeDesc != "" {
		item.Description(badgeDesc)
	}

	disabled := item.IsDisabled()
	item.Children(func() {
		renderSlot := func() {
			ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).Center().AccessHidden(true).Children(func() {
				switch {
				case e.Checked != nil && *e.Checked:
					ui.Icon(c, icons.Check()).Size(theme.IconDefault, theme.IconDefault)
				case e.Icon != nil:
					ui.Icon(c, e.Icon).Size(theme.IconDefault, theme.IconDefault)
				case legacyIcon != nil:
					legacyIcon(c)
				}
			})
		}
		if e.IconBadge != nil && (e.Icon != nil || legacyIcon != nil || (e.Checked != nil && *e.Checked)) {
			bo := *e.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.Disabled = bo.Disabled || disabled
			if bo.CutoutColor.A == 0 && !bo.NoCutout {
				bo.CutoutColor = cutout
			}
			c.Key("icon-badge")
			badge.BadgeBox(c, bo, renderSlot)
		} else {
			renderSlot()
		}

		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				if e.Prefix != "" {
					ui.Text(c, e.Prefix).Font("monospace").FontSize(theme.FontCaption).TextColor(foreground).Width(prefixWidth).Shrink(0).SingleLine().AccessHidden(true)
				}
				ui.Text(c, e.Label).MinWidth(0).Shrink(1).SingleLine()
			})
			if e.Description != "" {
				descText := e.Description
				if badgeDesc != "" {
					item.Description(descText + " · " + badgeDesc)
				}
				descNode := ui.Text(c, descText).FontSize(theme.FontCaption).TextColor(secondary).LineHeight(1.5)
				if badgeDesc == "" {
					item.DescribedBy(descNode)
				} else {
					descNode.AccessHidden(true)
				}
			}
		})
		if e.Icon == nil && legacyIcon == nil && e.IconBadge != nil {
			bo := *e.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			c.Key("icon-badge-fallback")
			badge.Badge(c, bo)
		}
		if e.Badge != nil {
			bo := *e.Badge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			c.Key("trailing-badge")
			badge.Badge(c, bo)
		}
		if e.Shortcut != nil && e.Shortcut.Hint != "" {
			ui.Text(c, e.Shortcut.Hint).FontSize(theme.FontCaption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		if submenu {
			chevron := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				chevron = icons.ChevronLeft()
			}
			ui.Icon(c, chevron).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		} else if e.TrailingIcon != nil {
			ui.Icon(c, e.TrailingIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(secondary).AccessHidden(true)
		}
	})
}

func menuCommandWidth(c *ui.Context, command string) float32 {
	w, _ := c.MeasureText(0, ui.Span{Text: command, Font: "monospace", Size: theme.FontCaption})
	return w
}

func menuCommandRowWidth(c *ui.Context, e MenuEntry, prefixWidth float32) float32 {
	label, _ := c.MeasureText(0, ui.Span{Text: e.Label, Font: c.Theme().Font, Size: c.Theme().FontSize})
	// Row padding, leading icon slot, panel padding/border and scrollbar allowance.
	w := float32(20) + theme.IconDefault + theme.SpaceInline + label + 22
	if e.Prefix != "" {
		w += prefixWidth + theme.SpaceInline
	}
	if e.Shortcut != nil && e.Shortcut.Hint != "" {
		hint, _ := c.MeasureText(0, ui.Span{Text: e.Shortcut.Hint, Font: c.Theme().Font, Size: theme.FontCaption})
		w += hint + theme.SpaceInline
	}
	if e.TrailingIcon != nil || len(e.Children) > 0 {
		w += theme.IconSmall + theme.SpaceInline
	}
	return w
}

func menuCommandLayout(c *ui.Context, groups []MenuGroup) (prefixWidth, panelWidth float32) {
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, e.Prefix))
			}
		}
	}
	if prefixWidth == 0 {
		return
	}
	for _, group := range groups {
		for _, e := range group.Items {
			panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth))
		}
	}
	return
}
