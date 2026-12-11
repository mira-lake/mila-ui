package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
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
	meta := itemMeta(item)
	return overflowEntry{
		Entry: menu.Entry{
			ID: item.ID, Label: item.Label, Description: item.Description,
			Icon: item.Icon, IconBadge: item.IconBadge, Badge: item.Badge, Shortcut: item.Shortcut,
			Disabled: meta.Unavailable(), Danger: item.Danger || item.Variant == VariantDanger,
			KeepOpen: item.KeepOpen, Checked: item.Checked, Children: item.Children,
		},
		isSwitch: meta.IsSwitch(), filterValue: item.filterValue(), onClick: item.OnClick,
	}
}

func (m *overflowMenu) row(
	c *ui.Context, parts ui.MenuParts, entry overflowEntry, leadSlot bool, prefixWidth float32,
	submenuRoot []menu.MenuGroup, submenuPath toolbarcore.MenuPath,
) {
	spec := toolbarcore.ClassifyOverflowRow(toolbarcore.OverflowRowInput{
		HasChildren: len(entry.Children) != 0, HasChecked: entry.Checked != nil, CheckedValue: entry.Checked != nil && *entry.Checked,
		IsSwitch: entry.isSwitch, HasSelected: entry.Selected != nil, SelectedValue: entry.Selected != nil && *entry.Selected,
		HasIcon: entry.Icon != nil, HasAvatar: entry.Avatar != nil,
		HasIconBadge: entry.IconBadge != nil, IconBadgeVisible: entry.IconBadge != nil && badge.BadgeVisible(*entry.IconBadge),
		HasBadge: entry.Badge != nil, BadgeVisible: entry.Badge != nil && badge.BadgeVisible(*entry.Badge),
		HasTrailingIcon: entry.TrailingIcon != nil, HasFilterValue: entry.filterValue != "",
		KeepOpen: entry.KeepOpen, ToolbarDisabled: m.options.Disabled, EntryDisabled: entry.Disabled, LeadSlot: leadSlot,
	})

	var row ui.Element
	switch spec.Kind {
	case toolbarcore.RowSubmenu:
		row = parts.SubmenuItem()
	case toolbarcore.RowCheck:
		row = parts.CheckItem(*entry.Checked)
	case toolbarcore.RowRadio:
		row = parts.RadioItem(*entry.Selected)
	default:
		row = parts.Item()
	}

	row.Disabled(spec.Disabled)
	if spec.KeepOpen {
		row.KeepOpen()
	}
	menu.StyleMenuItem(c, row).Label(toolbarcore.AccessibleLabel(entry.Label, entry.filterValue)).Gap(theme.SpaceInline).MinHeight(34).AlignItems(ui.Center)
	secondary, mark, cutout := styleOverflowFace(row, entry, spec.Disabled, &m.tokens)
	if entry.Shortcut != nil {
		row.KeyShortcuts(entry.Shortcut.Modifiers, entry.Shortcut.Key)
	}
	if desc := accessibleDescription(c, entry.Description, entry.IconBadge, entry.Badge, entry.filterValue, entry.Avatar); desc != "" {
		row.Description(desc)
	}

	reduced := motion.Reduced(c, m.options.ReduceMotion)
	row.Children(func() {
		if spec.ShowLeading {
			entry.leading(c, spec, reduced, mark, cutout)
		}
		entry.label(c, &m.tokens, secondary, prefixWidth)
		if spec.ShowFallbackIconBadge {
			c.Key("icon-badge-fallback")
			badge.Badge(c, compactBadge(*entry.IconBadge, spec.Disabled, reduced, nil))
		}
		if entry.filterValue != "" {
			filterCounter(c, entry.filterValue, spec.Disabled)
		} else if spec.ShowTrailingBadge {
			c.Key("trailing-badge")
			badge.Badge(c, compactBadge(*entry.Badge, spec.Disabled, reduced, nil))
		}
		if spec.ShowToggleCheck {
			c.Key("toggle-check")
			ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(mark).AccessHidden(true)
		}
		if spec.ShowRadioCheck {
			c.Key("radio-check")
			ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		}
		if entry.Shortcut != nil && entry.Shortcut.Hint != "" {
			ui.Text(c, entry.Shortcut.Hint).FontSize(m.tokens.Typography.Caption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		switch spec.Trailing {
		case toolbarcore.TrailingSwitchTrack:
			c.Key("menu-switch-track")
			renderCompactSwitchTrack(c, row, cutout, *entry.Checked, button.Small, spec.Disabled, reduced)
		case toolbarcore.TrailingSubmenuChevron:
			chev := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				chev = icons.ChevronLeft()
			}
			ui.Icon(c, chev).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		case toolbarcore.TrailingIcon:
			ui.Icon(c, entry.TrailingIcon).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(secondary).AccessHidden(true)
		}
	})

	if spec.Kind == toolbarcore.RowSubmenu {
		childRoot, childPrefix := submenuRoot, submenuPath
		if childRoot == nil {
			childRoot, childPrefix = entry.Children, toolbarcore.MenuPath{}
		}
		parts.Submenu(row, func(panel ui.Element) {
			winW, _ := c.Size()
			width, prefix := childMenuDimensions(c, entry.Children, m.options, m.options.FontSize)
			width = toolbarcore.ClampPopupWidth(width, winW)
			// Equal edge anchors let native layout shift the cascade when neither side fits.
			panel.AttachTo(row, ui.AnchorTopEnd, ui.AnchorTopEnd)
			m.stylePanel(c, panel, width, toolbarcore.SubmenuPanelFallbackMinWidth).MarginStart(width)
			m.groups(c, parts, childRoot, entry.Children, childPrefix, prefix)
		})
		return
	}

	toolbarDisabled, onAction := m.options.Disabled, m.options.OnAction
	if submenuRoot != nil {
		liveRoot, livePath := submenuRoot, submenuPath
		row.OnClick(func() {
			if toolbarDisabled || !m.available() {
				return
			}
			live, ancestorDisabled := toolbarcore.ResolveMenuPath(liveRoot, livePath, &menuSubmenuAdapter)
			if live == nil {
				return
			}
			toggle, invoke := toolbarcore.CanDispatchMenuEntry(ancestorDisabled, live.Disabled, len(live.Children) > 0, live.Checked != nil, onAction != nil)
			if toggle {
				*live.Checked = !*live.Checked
			}
			if invoke && live.ID != "" {
				onAction(live.ID)
			}
		})
		return
	}

	itemDisabled, itemID, checked, onClick := entry.Disabled, entry.ID, entry.Checked, entry.onClick
	row.OnClick(func() {
		if !m.available() {
			return
		}
		toggle, invoke := toolbarcore.CanDispatchOverflowItem(toolbarDisabled, itemDisabled, false, checked != nil)
		if !invoke {
			return
		}
		if toggle {
			*checked = !*checked
		}
		invokeItemCallbacks(itemID, onClick, onAction)
	})
}

func styleOverflowFace(row ui.Element, entry overflowEntry, disabled bool, tok *theme.Tokens) (ui.Color, ui.Color, ui.Color) {
	var hBg, hText ui.Color
	if entry.Highlight != nil {
		hBg, hText = entry.Highlight.Background, entry.Highlight.Text
	}
	res := toolbarcore.ResolveOverflowFace(uiColorOps(tok), toolbarcore.OverflowFacePalette[ui.Color]{
		TextPrimary: tok.Text.Primary, TextMuted: tok.Text.Muted,
		SurfaceOverlay: tok.Surface.Overlay, SurfaceCanvas: tok.Surface.Canvas,
		SurfaceHover: tok.Surface.Hover, SurfacePressed: tok.Surface.Pressed, SurfaceInset: tok.Surface.Inset,
		DangerText: tok.Action.DangerText, DangerFill: tok.Action.DangerFill, OnDangerFill: tok.Action.OnDangerFill,
		DangerOnFill: tok.Status.Danger.OnFill, SelectionMark: tok.Selection.Mark,
		DisabledText: tok.Disabled.Text, DisabledIcon: tok.Disabled.Icon,
	}, toolbarcore.OverflowFaceInput[ui.Color]{
		Danger: entry.Danger, IsSwitch: entry.isSwitch, Disabled: disabled,
		Highlighted: row.Highlighted(), Pressed: row.Pressed(), FlatResting: tok.Traits.FlatRestingSurfaces,
		HasHighlight: entry.Highlight != nil, HighlightBg: hBg, HighlightText: hText,
		ContrastNormalText: theme.ContrastNormalText,
	})
	if res.ApplyBackground {
		row.Background(res.Background)
	}
	row.TextColor(res.Foreground)
	return res.Secondary, res.Mark, res.Cutout
}

func (entry overflowEntry) leading(c *ui.Context, spec toolbarcore.OverflowRowSpec, reduced bool, mark, cutout ui.Color) {
	renderSlot := func() {
		if entry.Avatar != nil {
			avatar := *entry.Avatar
			avatar.Size, avatar.Decorative = 28, true
			avatar.Disabled = avatar.Disabled || spec.Disabled
			avatar.ReduceMotion = avatar.ReduceMotion || reduced
			avatar.CutoutColor = cutout
			badge.PresenceAvatar(c, avatar)
			return
		}
		ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).Center().AccessHidden(true).Children(func() {
			switch {
			case entry.Icon != nil:
				ic := ui.Icon(c, entry.Icon).Size(theme.IconDefault, theme.IconDefault)
				if spec.IsToggle && *entry.Checked {
					ic.TextColor(mark)
				}
			case spec.IsToggle && *entry.Checked:
				ui.Icon(c, icons.Check()).Size(theme.IconDefault, theme.IconDefault).TextColor(mark)
			}
		})
	}
	if spec.OverlayLeadingIconBadge {
		bo := compactBadge(*entry.IconBadge, spec.Disabled, reduced, &cutout)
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
