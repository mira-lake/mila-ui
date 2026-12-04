package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Submenus supply a complete menu entry. Only a folded toolbar command
// carries switch behavior, a filter count, or an item-specific callback.
type overflowEntry struct {
	menu.Entry
	isSwitch    bool
	filterValue string
	onClick     func()
}

func foldedEntry(item Item) overflowEntry {
	return overflowEntry{
		Entry: menu.Entry{
			ID: item.ID, Label: item.Label, Description: item.Description,
			Icon: item.Icon, IconBadge: item.IconBadge, Badge: item.Badge, Shortcut: item.Shortcut,
			Disabled: item.unavailable(), Danger: item.Danger || item.Variant == VariantDanger,
			KeepOpen: item.KeepOpen, Checked: item.Checked, Children: item.Children,
		},
		isSwitch: item.isSwitch(), filterValue: item.filterValue(), onClick: item.OnClick,
	}
}

func (m *overflowMenu) row(c *ui.Context, parts ui.MenuParts, entry overflowEntry, leadSlot bool, prefixWidth float32) {
	hasSubmenu, isSwitch := len(entry.Children) != 0, entry.isSwitch
	isToggle := entry.Checked != nil && !isSwitch && !hasSubmenu

	var row ui.Element
	switch {
	case hasSubmenu:
		row = parts.SubmenuItem()
	case isSwitch || isToggle:
		row = parts.CheckItem(*entry.Checked)
	case entry.Selected != nil:
		row = parts.RadioItem(*entry.Selected)
	default:
		row = parts.Item()
	}

	disabled := m.options.Disabled || entry.Disabled
	row.Disabled(disabled)
	if entry.KeepOpen || isSwitch {
		row.KeepOpen()
	}

	label := entry.Label
	if entry.filterValue != "" {
		label += " " + entry.filterValue
	}
	menu.StyleMenuItem(c, row).Label(label).Gap(theme.SpaceInline).MinHeight(34).AlignItems(ui.Center)
	secondary, mark, cutout := styleOverflowFace(row, entry, disabled, &m.tokens)

	if entry.Shortcut != nil {
		row.KeyShortcuts(entry.Shortcut.Modifiers, entry.Shortcut.Key)
	}
	if desc := accessibleDescription(c, entry.Description, entry.IconBadge, entry.Badge, entry.filterValue, entry.Avatar); desc != "" {
		row.Description(desc)
	}

	reduced := motion.Reduced(c, m.options.ReduceMotion)
	row.Children(func() {
		if (!isSwitch && leadSlot) || (isSwitch && entry.Icon != nil) {
			entry.leading(c, disabled, reduced, isToggle, mark, cutout)
		}
		entry.label(c, &m.tokens, secondary, prefixWidth)

		if entry.Avatar == nil && entry.Icon == nil && entry.IconBadge != nil && badge.BadgeVisible(*entry.IconBadge) {
			bo := compactBadge(*entry.IconBadge, disabled, reduced, nil)
			c.Key("icon-badge-fallback")
			badge.Badge(c, bo)
		}
		if value := entry.filterValue; value != "" {
			filterCounter(c, value, disabled)
		} else if entry.Badge != nil && badge.BadgeVisible(*entry.Badge) {
			bo := compactBadge(*entry.Badge, disabled, reduced, nil)
			c.Key("trailing-badge")
			badge.Badge(c, bo)
		}
		if isToggle && *entry.Checked && (entry.Icon != nil || entry.Avatar != nil) {
			c.Key("toggle-check")
			ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(mark).AccessHidden(true)
		}
		if !hasSubmenu && !isToggle && !isSwitch && entry.Selected != nil && *entry.Selected {
			c.Key("radio-check")
			ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		}
		if entry.Shortcut != nil && entry.Shortcut.Hint != "" {
			ui.Text(c, entry.Shortcut.Hint).FontSize(m.tokens.Typography.Caption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		if isSwitch {
			c.Key("menu-switch-track")
			renderCompactSwitchTrack(c, row, cutout, *entry.Checked, button.Small, disabled, reduced)
		} else if hasSubmenu {
			chev := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				chev = icons.ChevronLeft()
			}
			ui.Icon(c, chev).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		} else if entry.TrailingIcon != nil {
			ui.Icon(c, entry.TrailingIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(secondary).AccessHidden(true)
		}
	})

	if hasSubmenu {
		parts.Submenu(row, func(panel ui.Element) {
			winW, _ := c.Size()
			width, prefix := childMenuDimensions(c, entry.Children, m.options, m.options.FontSize)
			width = min(width, max(0, winW-24))
			// Equal edge anchors let native layout shift the cascade when neither side fits.
			panel.AttachTo(row, ui.AnchorTopEnd, ui.AnchorTopEnd)
			m.stylePanel(c, panel, width, 120).MarginStart(width)
			m.groups(c, parts, entry.Children, prefix)
		})
		return
	}

	row.OnClick(func() {
		if disabled || !m.available() {
			return
		}
		if entry.Checked != nil {
			*entry.Checked = !*entry.Checked
		}
		invokeItemCallbacks(entry.ID, entry.onClick, m.options.OnAction)
	})
}

func styleOverflowFace(row ui.Element, entry overflowEntry, disabled bool, tok *theme.Tokens) (ui.Color, ui.Color, ui.Color) {
	fg, secondary := tok.Text.Primary, tok.Text.Muted
	cutout := tok.Surface.Overlay
	danger := entry.Danger && !entry.isSwitch
	h := entry.Highlight
	customHighlight := h != nil && (h.Background.A != 0 || h.Text.A != 0)
	if danger {
		fg = tok.Action.DangerText
	}
	if row.Highlighted() && !disabled && tok.Mode != theme.AppearanceBlack {
		cutout = theme.Composite(tok.Surface.Hover, tok.Surface.Overlay)
		if row.Pressed() {
			cutout = theme.Composite(tok.Surface.Pressed, tok.Surface.Overlay)
		}
		if danger {
			cutout = tok.Action.DangerFill
			fg, secondary = tok.Action.OnDangerFill, tok.Action.OnDangerFill
			row.Background(cutout)
		}
		if customHighlight {
			if h.Background.A != 0 {
				fill := h.Background
				cutout = theme.Composite(fill, theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas))
				// Give automatic ink a known background even on a translucent panel.
				if h.Text.A == 0 {
					fill = cutout
					light := tok.Status.Danger.OnFill
					dark := theme.ContrastInk(light, tok.Text.Primary, tok.Surface.Inset)
					fg = theme.ContrastInk(cutout, light, dark)
					if theme.ContrastRatio(fg, cutout) < theme.ContrastNormalText {
						fg = theme.ContrastInk(cutout, light, tok.ToneFromSeed(light).OnFill)
					}
				}
				row.Background(fill)
			}
			if h.Text.A != 0 {
				fg = h.Text
			}
			secondary = fg
		}
	}
	mark := tok.Selection.Mark
	if disabled {
		fg, secondary, mark = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Icon
	} else if (danger || customHighlight) && row.Highlighted() && tok.Mode != theme.AppearanceBlack {
		mark = fg
	}
	row.TextColor(fg)
	return secondary, mark, cutout
}

func (entry overflowEntry) leading(c *ui.Context, disabled, reduced, isToggle bool, mark, cutout ui.Color) {
	renderSlot := func() {
		if entry.Avatar != nil {
			avatar := *entry.Avatar
			avatar.Size, avatar.Decorative = 28, true
			avatar.Disabled = avatar.Disabled || disabled
			avatar.ReduceMotion = avatar.ReduceMotion || reduced
			avatar.CutoutColor = cutout
			badge.PresenceAvatar(c, avatar)
			return
		}
		ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).Center().AccessHidden(true).Children(func() {
			switch {
			case entry.Icon != nil:
				ic := ui.Icon(c, entry.Icon).Size(theme.IconDefault, theme.IconDefault)
				if isToggle && *entry.Checked {
					ic.TextColor(mark)
				}
			case isToggle && *entry.Checked:
				ui.Icon(c, icons.Check()).Size(theme.IconDefault, theme.IconDefault).TextColor(mark)
			}
		})
	}
	if entry.IconBadge != nil && badge.BadgeVisible(*entry.IconBadge) && (entry.Icon != nil || entry.Avatar != nil) {
		bo := compactBadge(*entry.IconBadge, disabled, reduced, &cutout)
		if entry.Avatar != nil && entry.Avatar.Shape == badge.AvatarCircle {
			bo.Overlap = badge.BadgeCircular
		}
		c.Key("icon-badge")
		badge.BadgeBox(c, bo, renderSlot)
	} else {
		c.Key("lead-slot")
		renderSlot()
	}
}

func (entry overflowEntry) label(c *ui.Context, tok *theme.Tokens, secondary ui.Color, prefixWidth float32) {
	ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
			if entry.Prefix != "" {
				ui.Text(c, entry.Prefix).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).TextColor(secondary).
					Width(prefixWidth).Shrink(0).SingleLine().AccessHidden(true)
			}
			if entry.InlineDescription && entry.Description != "" {
				ui.RichText(c, ui.Span{Text: entry.Label, Weight: 600}, ui.Span{Text: "  " + entry.Description, Weight: 400, Color: secondary}).
					MinWidth(0).Shrink(1).SingleLine().AccessHidden(true)
				return
			}
			lbl := ui.Text(c, entry.Label).MinWidth(0).Shrink(1).SingleLine()
			if entry.isSwitch {
				lbl.FontWeight(500)
			}
		})
		if !entry.InlineDescription && entry.Description != "" {
			ui.Text(c, entry.Description).FontSize(tok.Typography.Caption).TextColor(secondary).LineHeight(1.35).AccessHidden(true)
		}
	})
}
