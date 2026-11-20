package menu

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const menuItemGap float32 = 10

// menuEntryContent owns the same visible columns for dropdown and object menus.
// legacyIcon preserves existing ObjectAction icon callbacks without retaining UI.
func menuEntryContent(c *ui.Context, item ui.Element, e MenuEntry, legacyIcon func(*ui.Context), submenu, leadingSlot bool, prefixWidth float32) {
	t := c.Theme()
	StyleMenuItem(c, item).Label(e.Label).Gap(menuItemGap).MinHeight(36).FontSize(theme.FontBody).AlignItems(ui.Center)
	foreground, secondary := t.Text, t.TextMuted
	iconColor := t.TextMuted
	highlighted := item.Highlighted() && !item.IsDisabled()
	cutout := t.Surface
	black := theme.ModeOf(t) == theme.AppearanceBlack
	if black {
		cutout = theme.OverlaySurfaceColor(t)
	}
	item.Background(ui.Transparent)
	if e.Danger {
		foreground = t.Danger
		iconColor = foreground
	}
	if !black && e.Checked == nil && e.Selected != nil && *e.Selected && !item.IsDisabled() {
		item.Background(t.SurfaceHover)
		cutout = t.SurfaceHover
	}
	if highlighted && !black {
		cutout = theme.PopupHighlightColor(t)
		item.Background(cutout)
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
	if highlighted {
		iconColor = foreground
	}
	item.TextColor(foreground)
	if e.Shortcut != nil {
		item.KeyShortcuts(e.Shortcut.Modifiers, e.Shortcut.Key)
	}

	var badgeSummaries []string
	if e.Avatar != nil && e.Avatar.Presence != badge.PresenceNone && !e.Avatar.Invisible {
		status := e.Avatar.StatusLabel
		if status == "" {
			status = badge.PresenceText(c, e.Avatar.Presence)
		}
		badgeSummaries = append(badgeSummaries, status)
	}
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
			if e.Avatar != nil {
				menuAvatar(c, *e.Avatar, 28, disabled, cutout)
				return
			}
			ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).Center().TextColor(iconColor).AccessHidden(true).Children(func() {
				switch {
				case e.Checked != nil && *e.Checked:
					menuGlyph(c, icons.Check(), theme.IconDefault, foreground, highlighted)
				case e.Checked != nil && e.Avatar == nil && e.Icon == nil:
					menuGlyph(c, icons.Square(), theme.IconDefault, iconColor, highlighted)
				case e.Icon != nil:
					menuGlyph(c, e.Icon, theme.IconDefault, iconColor, highlighted)
				case legacyIcon != nil:
					legacyIcon(c)
				}
			})
		}
		if e.IconBadge != nil && (e.Avatar != nil || e.Icon != nil || legacyIcon != nil || (e.Checked != nil && *e.Checked)) {
			bo := *e.IconBadge
			if e.Avatar != nil && e.Avatar.Shape == badge.AvatarCircle {
				bo.Overlap = badge.BadgeCircular
			}
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.Disabled = bo.Disabled || disabled
			if bo.CutoutColor.A == 0 && !bo.NoCutout {
				bo.CutoutColor = cutout
			}
			c.Key("icon-badge")
			badge.BadgeBox(c, bo, renderSlot)
		} else if leadingSlot {
			renderSlot()
		}

		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				if e.Prefix != "" {
					ui.Text(c, e.Prefix).Font("monospace").FontSize(theme.FontCaption).TextColor(secondary).Width(prefixWidth).Shrink(0).SingleLine().AccessHidden(true)
				}
				if e.InlineDescription && e.Description != "" {
					description := e.Description
					if badgeDesc != "" {
						description += " · " + badgeDesc
					}
					item.Description(description)
					ui.RichText(c,
						ui.Span{Text: e.Label, Weight: 600},
						ui.Span{Text: "  " + e.Description, Weight: 400, Color: secondary},
					).MinWidth(0).Shrink(1).SingleLine().AccessHidden(true)
				} else {
					ui.Text(c, e.Label).MinWidth(0).Shrink(1).SingleLine().FontWeight(600)
				}
			})
			if e.Description != "" && !e.InlineDescription {
				descText := e.Description
				if badgeDesc != "" {
					item.Description(descText + " · " + badgeDesc)
				}
				descNode := ui.Text(c, descText).FontSize(theme.FontCaption).FontWeight(400).TextColor(secondary).LineHeight(1.5)
				if badgeDesc == "" {
					item.DescribedBy(descNode)
				} else {
					descNode.AccessHidden(true)
				}
			}
		})
		if e.Icon == nil && legacyIcon == nil && e.IconBadge != nil && e.Avatar == nil {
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
		if (e.Selected != nil && e.Checked == nil) || (e.Avatar != nil && e.Checked != nil) {
			ui.Box(c).Size(16, 16).Shrink(0).Center().AccessHidden(true).Children(func() {
				checked := e.Checked
				if checked == nil {
					checked = e.Selected
				}
				if *checked {
					ui.Icon(c, icons.Check()).Size(14, 14).TextColor(foreground)
				}
			})
		}
		if submenu {
			chevron := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				chevron = icons.ChevronLeft()
			}
			ui.Icon(c, chevron).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		} else if e.TrailingIcon != nil {
			ink := secondary
			if highlighted {
				ink = foreground
			}
			menuGlyph(c, e.TrailingIcon, theme.IconSmall, ink, highlighted)
		}
	})
}

func menuCommandWidth(c *ui.Context, command string) float32 {
	w, _ := c.MeasureText(0, ui.Span{Text: command, Font: "monospace", Size: theme.FontCaption})
	return w
}

func menuBadgeWidth(c *ui.Context, o *badge.BadgeOptions) float32 {
	if o == nil || !badge.BadgeVisible(*o) {
		return 0
	}
	text := badge.BadgeDisplayText(*o)
	if text == "" {
		return 10
	}
	w, _ := c.MeasureText(0, ui.Span{Text: text, Font: c.Theme().Font, Size: 10, Weight: 600})
	return max(float32(15), w+8)
}

func menuCommandRowWidth(c *ui.Context, e MenuEntry, prefixWidth float32, leadingSlot bool) float32 {
	label, _ := c.MeasureText(0, ui.Span{Text: e.Label, Font: c.Theme().Font, Size: theme.FontBody, Weight: 600})
	// Row padding, optional leading slot, panel padding/border and scrollbar allowance.
	w := float32(20) + label + 22
	if leadingSlot || e.Avatar != nil {
		leading := theme.IconDefault
		if e.Avatar != nil {
			leading = 28
		}
		w += leading + menuItemGap
	}
	if e.Prefix != "" {
		w += prefixWidth + theme.SpaceInline
	}
	if e.InlineDescription && e.Description != "" {
		desc, _ := c.MeasureText(0, ui.Span{Text: "  " + e.Description, Font: c.Theme().Font, Size: theme.FontBody, Weight: 400})
		w += min(desc, 180)
	}
	if bw := menuBadgeWidth(c, e.Badge); bw > 0 {
		w += bw + menuItemGap
	}
	if e.Shortcut != nil && e.Shortcut.Hint != "" {
		hint, _ := c.MeasureText(0, ui.Span{Text: e.Shortcut.Hint, Font: c.Theme().Font, Size: theme.FontCaption})
		w += hint + menuItemGap
	}
	if e.TrailingIcon != nil || len(e.Children) > 0 {
		w += theme.IconSmall + menuItemGap
	}
	if e.Selected != nil || (e.Avatar != nil && e.Checked != nil) {
		w += 16 + menuItemGap
	}
	return w
}

func menuCommandLayout(c *ui.Context, groups []MenuGroup) (prefixWidth, panelWidth float32) {
	measure := false
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, e.Prefix))
				measure = true
			}
			if (e.InlineDescription && e.Description != "") || (e.Badge != nil && badge.BadgeVisible(*e.Badge)) {
				measure = true
			}
		}
	}
	if !measure {
		return
	}
	leadingSlot := menuHasLeadingSlot(groups)
	for _, group := range groups {
		for _, e := range group.Items {
			panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, leadingSlot))
		}
	}
	return
}
