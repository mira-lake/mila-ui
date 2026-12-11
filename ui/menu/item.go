package menu

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/menucore"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// menuEntryContent owns the same visible columns for dropdown and object menus.
// legacyIcon preserves existing ObjectAction icon callbacks without retaining UI.
func menuEntryContent(c *ui.Context, item ui.Element, e Entry, legacyIcon func(), submenu, leadingSlot bool, prefixWidth float32, searchCategory string, trailingMode TrailingIconMode, tok *theme.Tokens, pal *menucore.EntryVisualPalette[ui.Color], reduceMotion bool) {
	disabled := item.IsDisabled()
	selected := !disabled && e.Checked == nil && e.Selected != nil && *e.Selected
	style := styleMenuItem(item, &pal.ItemStylePalette, tok.Radius.Control, selected)
	item.Label(e.Label).Gap(menucore.ItemGap).MinHeight(36).FontSize(tok.Typography.Body).AlignItems(ui.Center)
	highlighted := !disabled && (item.Highlighted() || item.Hovered())
	isVisHidden := e.Control == MenuControlVisibility && e.Checked != nil && !*e.Checked

	visIn := menucore.EntryVisualInput[ui.Color]{
		Selected:    selected,
		Highlighted: highlighted,
		Pressed:     item.Pressed(),
		Disabled:    disabled,
		Danger:      e.Danger,
		Active:      e.Active,
		IsVisHidden: isVisHidden,
	}
	var pureBlackFn func() ui.Color
	if e.Highlight != nil {
		visIn.HasHighlight = true
		visIn.HighlightBg = e.Highlight.Background
		visIn.HighlightText = e.Highlight.Text
		pureBlackFn = func() ui.Color { return menuPureBlack(tok) }
	}
	vis := menucore.ResolveEntryVisuals(&uiColorOps, pal, style, visIn, pureBlackFn)
	if vis.SetBackground {
		item.Background(vis.Fill)
	}
	cutout := vis.Cutout
	foreground := vis.Foreground
	secondary := vis.Secondary
	iconColor := vis.IconColor
	checkInk := vis.CheckInk
	item.TextColor(foreground)
	if e.Shortcut != nil {
		item.KeyShortcuts(e.Shortcut.Modifiers, e.Shortcut.Key)
	}

	var presenceStatus, iconBadgeSummary, badgeSummary string
	if e.Avatar != nil && e.Avatar.Presence != badge.PresenceNone && !e.Avatar.Invisible {
		presenceStatus = e.Avatar.StatusLabel
		if presenceStatus == "" {
			presenceStatus = badge.PresenceText(c, e.Avatar.Presence)
		}
	}
	if e.IconBadge != nil {
		iconBadgeSummary = badge.AccessibleSummary(c, *e.IconBadge)
	}
	if e.Badge != nil {
		badgeSummary = badge.AccessibleSummary(c, *e.Badge)
	}
	badgeDesc := menucore.AccessibleMetaSummary(e.Value, presenceStatus, iconBadgeSummary, badgeSummary, searchCategory)
	itemDesc, useDescribedBy := menucore.ResolveAccessibleDescription(e.Description, badgeDesc, e.InlineDescription)
	if itemDesc != "" {
		item.Description(itemDesc)
	}

	checkedVal := e.Checked != nil && *e.Checked
	iconBadgePlace := menucore.ResolveIconBadgePlacement(
		e.IconBadge != nil,
		e.Avatar != nil,
		e.Icon != nil,
		legacyIcon != nil,
		e.Checked != nil,
		checkedVal,
	)
	coreTrailingMode := toCoreTrailingMode(trailingMode)

	item.Children(func() {
		if iconBadgePlace == menucore.IconBadgeLeading {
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
			badge.BadgeBox(c, bo, func() {
				renderEntryLeadingSlot(c, item, e, legacyIcon, tok, iconColor, checkInk, cutout, highlighted, disabled, reduceMotion)
			})
		} else if leadingSlot {
			renderEntryLeadingSlot(c, item, e, legacyIcon, tok, iconColor, checkInk, cutout, highlighted, disabled, reduceMotion)
		}

		ui.Column(c).Grow(1).MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			rowGap := theme.SpaceInline
			if e.Prefix != "" {
				rowGap = menucore.CommandGap
			}
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(rowGap).Children(func() {
				if e.Prefix != "" {
					ui.Row(c).Width(prefixWidth).Shrink(0).AlignItems(ui.Center).AccessHidden(true).Children(func() {
						ui.Text(c, e.Prefix).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
					})
				}
				if e.InlineDescription && e.Description != "" {
					ui.RichText(c,
						ui.Span{Text: e.Label, Weight: 600},
						ui.Span{Text: "  " + e.Description, Weight: 400, Color: secondary},
					).MinWidth(0).Shrink(1).SingleLine().AccessHidden(true)
				} else {
					ui.Text(c, e.Label).MinWidth(0).Shrink(1).SingleLine().Ellipsis("…").FontWeight(600)
				}
			})
			if e.Description != "" && !e.InlineDescription {
				descNode := ui.Text(c, e.Description).FontSize(tok.Typography.Caption).FontWeight(400).TextColor(secondary).LineHeight(1.5)
				if useDescribedBy {
					item.DescribedBy(descNode)
				} else {
					descNode.AccessHidden(true)
				}
			}
		})
		if iconBadgePlace == menucore.IconBadgeFallback {
			bo := *e.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			c.Key("icon-badge-fallback")
			badge.Badge(c, bo)
		}
		if searchCategory != "" {
			c.Key("search-category-badge")
			badge.Badge(c, badge.Options{
				Text:       searchCategory,
				Tone:       badge.BadgeNeutral,
				Size:       badge.BadgeSmall,
				Decorative: true,
				NoCutout:   true,
				Disabled:   disabled,
			})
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
		if e.Value != "" {
			ui.Text(c, e.Value).FontSize(tok.Typography.Caption).FontFeatures("tnum").
				TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		if e.Shortcut != nil && e.Shortcut.Hint != "" {
			ui.Text(c, e.Shortcut.Hint).FontSize(tok.Typography.Caption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		if e.Checked != nil && e.Control == MenuControlSwitch {
			renderMenuInlineSwitch(c, item, *tok, cutout, *e.Checked, disabled, reduceMotion)
		} else if e.Checked != nil && e.Control == MenuControlVisibility {
			renderMenuVisibilityIcon(c, *tok, vis.Backdrop, vis.FitSupporting, *e.Checked, e.Active, highlighted, disabled)
		} else if (e.Selected != nil && e.Checked == nil) || (e.Avatar != nil && e.Checked != nil) {
			ui.Box(c).Size(menucore.RadioCheckSlotSize, menucore.RadioCheckSlotSize).Shrink(0).Center().AccessHidden(true).Children(func() {
				checked := e.Checked
				if checked == nil {
					checked = e.Selected
				}
				if *checked {
					ui.Icon(c, icons.Check()).Size(14, 14).TextColor(checkInk)
				}
			})
		}
		switch menucore.ResolveTrailingPresentation(coreTrailingMode, submenu, e.TrailingIcon != nil, highlighted, disabled) {
		case menucore.TrailingSubmenuChevron:
			chevron := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				chevron = icons.ChevronLeft()
			}
			ui.Icon(c, chevron).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(iconColor).AccessHidden(true)
		case menucore.TrailingReserveOnly:
			ui.Box(c).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Center().AccessHidden(true)
		case menucore.TrailingGlyph:
			ink := menucore.ResolveTrailingIconInk(
				&uiColorOps,
				coreTrailingMode,
				pal.SurfaceOverlay,
				pal.DisabledIcon,
				pal.TextMuted,
				vis.Foreground,
				vis.Backdrop,
				pal.SelectionText,
				vis.FitSupporting,
				highlighted,
				disabled,
			)
			if trailingMode == TrailingIconHoverOnly {
				ui.Box(c).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Center().AccessHidden(true).Children(func() {
					menuGlyph(c, e.TrailingIcon, theme.IconSmall, ink, true)
				})
			} else {
				menuGlyph(c, e.TrailingIcon, theme.IconSmall, ink, highlighted)
			}
		}
	})
}

func renderEntryLeadingSlot(c *ui.Context, item ui.Element, e Entry, legacyIcon func(), tok *theme.Tokens, iconColor, checkInk, cutout ui.Color, highlighted, disabled, reduceMotion bool) {
	if e.Avatar != nil {
		menuAvatar(c, *e.Avatar, menucore.AvatarSlotWidth, disabled, cutout)
		return
	}
	ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).Center().TextColor(iconColor).AccessHidden(true).Children(func() {
		switch {
		case e.Checked != nil && e.Control == MenuControlCheckbox:
			renderMenuInlineCheckbox(c, item, *tok, *e.Checked, disabled, reduceMotion)
		case e.Checked != nil && e.Control == MenuControlDefault && *e.Checked:
			menuGlyph(c, icons.Check(), theme.IconDefault, checkInk, highlighted)
		case e.Checked != nil && e.Control == MenuControlDefault && e.Avatar == nil && e.Icon == nil:
			menuGlyph(c, icons.Square(), theme.IconDefault, iconColor, highlighted)
		case e.Icon != nil:
			menuGlyph(c, e.Icon, theme.IconDefault, iconColor, highlighted)
		case legacyIcon != nil:
			legacyIcon()
		}
	})
}

func menuCommandWidth(c *ui.Context, command string) float32 {
	tok := theme.TokensOf(c)
	w, _ := c.MeasureText(0, ui.Span{Text: command, Font: tok.Typography.MonoFont, Size: tok.Typography.Caption})
	return menucore.CommandPrefixWidth(w)
}

func menuBadgeWidth(c *ui.Context, o *badge.Options) float32 {
	if o == nil {
		return 0
	}
	visible := badge.BadgeVisible(*o)
	if !visible {
		return 0
	}
	text := badge.BadgeDisplayText(*o)
	var measured float32
	if !o.Dot && text != "" {
		tok := theme.TokensOf(c)
		fontSize := max(float32(9), tok.Typography.Micro-1)
		span := ui.Span{Text: text, Font: tok.Typography.UIFont, Size: fontSize, Weight: 600}
		if o.Text == "" && (o.Count > 0 || (o.Count == 0 && o.ShowZero)) {
			span.Features = "tnum"
		}
		measured, _ = c.MeasureText(0, span)
	}
	return menucore.BadgeWidth(menucore.BadgeMetrics{
		Visible:       visible,
		Dot:           o.Dot,
		HasIcon:       o.Icon != nil,
		Subtle:        o.Subtle,
		Text:          text,
		MeasuredTextW: measured,
	})
}

func menuCategoryBadgeWidth(c *ui.Context, category string) float32 {
	if category == "" {
		return 0
	}
	tok := theme.TokensOf(c)
	w, _ := c.MeasureText(0, ui.Span{Text: category, Font: tok.Typography.UIFont, Size: 10, Weight: 600})
	return menucore.CategoryBadgeWidth(w)
}

func menuCommandRowWidth(c *ui.Context, e Entry, prefixWidth float32, leadingSlot bool, trailingMode TrailingIconMode) float32 {
	tok := theme.TokensOf(c)
	labelW, _ := c.MeasureText(0, ui.Span{Text: e.Label, Font: tok.Typography.UIFont, Size: tok.Typography.Body, Weight: 600})
	var inlineDescW, valueW, shortcutW float32
	if e.InlineDescription && e.Description != "" {
		inlineDescW, _ = c.MeasureText(0, ui.Span{Text: "  " + e.Description, Font: tok.Typography.UIFont, Size: tok.Typography.Body, Weight: 400})
	}
	if e.Value != "" {
		valueW, _ = c.MeasureText(0, ui.Span{Text: e.Value, Font: tok.Typography.UIFont, Size: tok.Typography.Caption})
	}
	if e.Shortcut != nil && e.Shortcut.Hint != "" {
		shortcutW, _ = c.MeasureText(0, ui.Span{Text: e.Shortcut.Hint, Font: tok.Typography.UIFont, Size: tok.Typography.Caption})
	}
	return menucore.CommandRowWidth(menucore.RowWidthInput{
		MeasuredLabelW:      labelW,
		PrefixWidth:         prefixWidth,
		MeasuredInlineDescW: inlineDescW,
		BadgeW:              menuBadgeWidth(c, e.Badge),
		MeasuredValueW:      valueW,
		MeasuredShortcutW:   shortcutW,
		LeadingSlot:         leadingSlot,
		HasAvatar:           e.Avatar != nil,
		HasPrefix:           e.Prefix != "",
		HasInlineDesc:       e.InlineDescription && e.Description != "",
		HasValue:            e.Value != "",
		HasShortcut:         e.Shortcut != nil && e.Shortcut.Hint != "",
		HasChildren:         len(e.Children) > 0,
		HasTrailingIcon:     e.TrailingIcon != nil,
		HasChecked:          e.Checked != nil,
		HasSelected:         e.Selected != nil,
		Control:             toCoreControl(e.Control),
		TrailingMode:        toCoreTrailingMode(trailingMode),
	})
}

func menuPrefixWidth(c *ui.Context, groups []MenuGroup) float32 {
	var prefixWidth float32
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, e.Prefix))
			}
		}
	}
	return prefixWidth
}

func menuCommandLayout(c *ui.Context, groups []MenuGroup, trailingMode TrailingIconMode) (prefixWidth, panelWidth float32) {
	measure := false
	for _, group := range groups {
		for _, e := range group.Items {
			if e.Prefix != "" {
				prefixWidth = max(prefixWidth, menuCommandWidth(c, e.Prefix))
				measure = true
			}
			if e.Value != "" || e.Control != MenuControlDefault || (e.InlineDescription && e.Description != "") || (e.Badge != nil && badge.BadgeVisible(*e.Badge)) {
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
			panelWidth = max(panelWidth, menuCommandRowWidth(c, e, prefixWidth, leadingSlot, trailingMode))
		}
	}
	return
}
