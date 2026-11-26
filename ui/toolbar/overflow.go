package toolbar

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func badgeSeverityRank(bo badge.Options) int {
	if !badge.BadgeVisible(bo) {
		return 0
	}
	if bo.Presence != badge.PresenceNone {
		switch bo.Presence {
		case badge.PresenceError:
			return 60
		case badge.PresenceDegraded, badge.PresenceBusy:
			return 50
		case badge.PresenceOnline:
			return 20
		case badge.PresenceOffline:
			return 10
		}
	}
	switch bo.Tone {
	case badge.BadgeDanger:
		return 60
	case badge.BadgeWarning:
		return 50
	case badge.BadgeBrand:
		return 40
	case badge.BadgeAccent:
		return 30
	case badge.BadgeSuccess:
		return 20
	default:
		return 15
	}
}

func summarizeOverflowBadge(layout toolbarLayout, o Options) (badge.Options, bool) {
	if o.MoreBadge != nil && badge.BadgeVisible(*o.MoreBadge) {
		bo := *o.MoreBadge
		bo.Size = badge.BadgeSmall
		return bo, true
	}
	if o.OverflowSummary == OverflowSummaryNone || o.Disabled {
		return badge.Options{}, false
	}

	bestRank := 0
	var chosen badge.Options
	consider := func(cand *badge.Options) {
		if cand == nil {
			return
		}
		r := badgeSeverityRank(*cand)
		if r > bestRank {
			bestRank = r
			chosen = *cand
		}
	}
	for g := range layout.groups {
		for it := range g.foldedItems {
			if it.Disabled || it.Busy {
				continue
			}
			consider(it.IconBadge)
			consider(it.Badge)
		}
	}
	if bestRank == 0 {
		return badge.Options{}, false
	}
	return badge.Options{
		Dot:      true,
		Tone:     chosen.Tone,
		Presence: chosen.Presence,
		Color:    chosen.Color,
		Size:     badge.BadgeSmall,
	}, true
}

func renderMoreTrigger(c *ui.Context, open *bool, layout toolbarLayout, width float32, o Options) ui.MenuParts {
	tok := theme.TokensFor(c.Theme())
	moreLabel := o.MoreLabel
	if moreLabel == "" {
		moreLabel = i18n.Text(c, "toolbarMore", nil)
	}
	moreGlyph := o.MoreIcon
	if moreGlyph == nil {
		moreGlyph = icons.EllipsisVertical()
	}

	parts := ui.MenuBase(c, open)
	trig := parts.Trigger
	iconSz := min(o.Size.IconSize(), width)
	button.StyleButton(c, trig, button.Style{
		Variant:      button.Quiet,
		Size:         o.Size,
		IconOnly:     true,
		Disabled:     o.Disabled,
		ReduceMotion: o.ReduceMotion,
	}).Width(width).MinWidth(0).Shrink(0).Label(moreLabel).Tooltip(moreLabel)
	tok.ConfigureFocusRing(trig, false).FocusRingOffset(1)

	cutout := tok.Surface.Canvas
	if o.Chrome {
		cutout = tok.Surface.Base
	}
	if tok.Mode == theme.AppearanceBlack {
		styleBlackToolbarAction(tok, trig, parts.Open())
		cutout = tok.Surface.Canvas
	} else if !trig.IsDisabled() {
		if parts.Open() || trig.Pressed() {
			trig.Background(tok.Surface.Pressed)
			cutout = tok.Surface.Pressed
		} else if trig.Hovered() {
			trig.Background(tok.Surface.Hover)
			cutout = tok.Surface.Hover
		}
	}

	summaryBadge, hasSummary := summarizeOverflowBadge(layout, o)
	if hasSummary {
		desc := badge.AccessibleSummary(c, summaryBadge)
		if o.MoreBadge == nil || summaryBadge.Label == "" {
			desc = i18n.Text(c, "toolbarMoreAttention", nil)
		}
		if desc != "" {
			trig.Description(desc)
		}
	}

	trig.Children(func() {
		renderIcon := func() {
			ui.Box(c).Size(iconSz, iconSz).Shrink(0).Center().AccessHidden(true).Children(func() {
				ui.Icon(c, moreGlyph).Size(iconSz, iconSz).AccessHidden(true)
			})
		}
		if hasSummary {
			summaryBadge.Decorative = true
			summaryBadge.Disabled = summaryBadge.Disabled || trig.IsDisabled()
			summaryBadge.ReduceMotion = summaryBadge.ReduceMotion || o.ReduceMotion || c.Preferences().ReduceMotion
			if summaryBadge.CutoutColor.A == 0 && !summaryBadge.NoCutout {
				summaryBadge.CutoutColor = cutout
			}
			c.Key("more-summary-badge")
			badge.BadgeBox(c, summaryBadge, renderIcon)
		} else {
			c.Key("more-icon")
			renderIcon()
		}
	})
	return parts
}

func measureOverflowPanelWidth(c *ui.Context, layout toolbarLayout, o Options) float32 {
	winW, _ := c.Size()
	maxAllowed := max(float32(0), winW-24)
	if o.MenuWidth > 0 {
		return min(o.MenuWidth, maxAllowed)
	}

	t := c.Theme()
	width := float32(180)
	for g := range layout.groups {
		leadSlot := groupUsesLeadingSlot(g)
		for it := range g.foldedItems {
			rowW := float32(28) // panel + row horizontal padding
			if it.isSwitch() {
				if it.Icon != nil {
					rowW += theme.IconDefault + theme.SpaceInline
				}
			} else if leadSlot {
				rowW += theme.IconDefault + theme.SpaceInline
			}
			lw, _ := c.MeasureText(0, ui.Span{Text: it.Label, Font: t.Font, Size: t.FontSize, Weight: 500})
			textColW := float32(math.Ceil(float64(lw))) + 4
			if it.Description != "" {
				dw, _ := c.MeasureText(0, ui.Span{Text: it.Description, Font: t.Font, Size: theme.FontCaption})
				textColW = max(textColW, min(float32(210), float32(math.Ceil(float64(dw)))+4))
			}
			rowW += textColW

			if it.Badge != nil && badge.BadgeVisible(*it.Badge) {
				rowW += measureTrailingBadge(c, *it, *it.Badge) + theme.SpaceInline
			}
			if it.Icon == nil && it.IconBadge != nil && badge.BadgeVisible(*it.IconBadge) {
				rowW += measureSmallBadgeWidth(c, *it.IconBadge) + theme.SpaceInline
			}
			if it.Shortcut != nil && it.Shortcut.Hint != "" {
				sw, _ := c.MeasureText(0, ui.Span{Text: it.Shortcut.Hint, Font: t.Font, Size: theme.FontCaption})
				rowW += float32(math.Ceil(float64(sw))) + 14
			}
			if it.isSwitch() {
				rowW += 36 + 12
			} else if it.hasSubmenu() || (it.Checked != nil && *it.Checked && it.Icon != nil) {
				rowW += theme.IconSmall + theme.SpaceInline
			}
			width = max(width, rowW)
		}
	}
	return min(width, 320, maxAllowed)
}

func groupUsesLeadingSlot(g groupFit) bool {
	for it := range g.foldedItems {
		if it.Icon != nil || it.Checked != nil && !it.isSwitch() {
			return true
		}
	}
	return false
}

func buildOverflowPopup(c *ui.Context, parts ui.MenuParts, layout toolbarLayout, o Options, guard func() bool) bool {
	moreLabel := o.MoreLabel
	if moreLabel == "" {
		moreLabel = i18n.Text(c, "toolbarMore", nil)
	}
	return parts.Popup(func(panel ui.Element) {
		winW, winH := c.Size()
		panelW := measureOverflowPanelWidth(c, layout, o)
		maxH := o.MenuMaxHeight
		if maxH <= 0 {
			maxH = 360
		}
		menu.StyleMenuPanel(c, panel, o.Appearance).
			AttachEdgeMargin(12).
			MaxHeight(min(maxH, max(float32(0), winH-24))).
			Width(panelW).MinWidth(min(140, panelW)).MaxWidth(panelW)
		panel.AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(4, 0, 0, 0)
		panel.Label(moreLabel)

		seenGroupKeys := make(map[string]int)
		seenItemKeys := make(map[string]int)
		shownGroups := 0

		for g := range layout.groups {
			if g.kept == len(g.items) {
				continue
			}
			grp := g.source
			gk := seenGroupKeys[grp.ID]
			seenGroupKeys[grp.ID] = gk + 1
			if grp.ID != "" && gk == 0 {
				c.Key(grp.ID)
			} else {
				c.Key(toolbarFallbackKey{id: "ovf-grp:" + grp.ID, dup: gk + shownGroups})
			}

			grpBox := ui.Column(c).FillWidth().MinWidth(0)
			if grp.Label != "" {
				grpBox.Role(ui.RoleGroup).Label(grp.Label)
			}
			leadSlot := groupUsesLeadingSlot(g)

			grpBox.Children(func() {
				if shownGroups > 0 {
					ui.Box(c).Height(1).Margin(4, 6).Background(theme.TokensFor(c.Theme()).Border.Hairline).Role(ui.RoleSeparator)
				}
				shownGroups++
				if grp.Label != "" {
					ui.Text(c, grp.Label).Padding(6, 10).FontSize(theme.FontCaption).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
				}

				for entry := range g.foldedItems {
					dupCount := seenItemKeys[entry.ID]
					seenItemKeys[entry.ID] = dupCount + 1
					if entry.ID != "" && dupCount == 0 {
						c.Key(entry.ID)
					} else {
						c.Key(toolbarFallbackKey{id: "ovf-item:" + entry.ID, dup: dupCount})
					}

					// Bind this row's input to the entry as built. The host can
					// reuse its item slice before OnClick runs.
					renderOverflowEntry(c, parts, *entry, nil, leadSlot, winW, winH, o, guard)
				}
			})
		}
	}).Valid()
}

func renderOverflowEntry(c *ui.Context, parts ui.MenuParts, entry Item, selected *bool, leadSlot bool, winW, winH float32, o Options, guard func() bool) {
	tok := theme.TokensFor(c.Theme())
	hasSubmenu, isSwitch := entry.hasSubmenu(), entry.isSwitch()
	isToggle := entry.Checked != nil && !isSwitch && !hasSubmenu

	var row ui.Element
	switch {
	case hasSubmenu:
		row = parts.SubmenuItem()
	case isSwitch || isToggle:
		row = parts.CheckItem(*entry.Checked)
	case selected != nil:
		row = parts.RadioItem(*selected)
	default:
		row = parts.Item()
	}

	disabled := o.Disabled || entry.Disabled || entry.Busy
	row.Disabled(disabled)
	if entry.KeepOpen || isSwitch {
		row.KeepOpen()
	}

	menu.StyleMenuItem(c, row).Label(entry.accessibleLabel()).Gap(theme.SpaceInline).MinHeight(34).AlignItems(ui.Center)
	fg, secondary := tok.Text.Primary, tok.Text.Muted
	cutout := tok.Surface.Overlay
	danger := (entry.Danger || entry.Variant == VariantDanger) && !isSwitch
	if danger {
		fg = tok.Action.DangerText
	}
	if row.Highlighted() && !disabled && tok.Mode != theme.AppearanceBlack {
		cutout = tok.Surface.Hover
		if row.Pressed() {
			cutout = tok.Surface.Pressed
		}
		if danger {
			cutout = tok.Action.DangerFill
			fg, secondary = tok.Action.OnDangerFill, tok.Action.OnDangerFill
			row.Background(cutout)
		}
	}
	mark := tok.Selection.Mark
	if disabled {
		fg, secondary, mark = tok.Disabled.Text, tok.Disabled.Text, tok.Disabled.Icon
	} else if danger && row.Highlighted() && tok.Mode != theme.AppearanceBlack {
		mark = fg
	}
	row.TextColor(fg)

	if entry.Shortcut != nil {
		row.KeyShortcuts(entry.Shortcut.Modifiers, entry.Shortcut.Key)
	}
	if desc := itemAccessibleDescription(c, entry); desc != "" {
		row.Description(desc)
	}

	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	row.Children(func() {
		showLeadingBox := (!isSwitch && leadSlot) || (isSwitch && entry.Icon != nil)
		if showLeadingBox {
			renderSlot := func() {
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
			if entry.IconBadge != nil && badge.BadgeVisible(*entry.IconBadge) && entry.Icon != nil {
				bo := *entry.IconBadge
				bo.Size = badge.BadgeSmall
				bo.Decorative = true
				bo.Disabled = bo.Disabled || disabled
				bo.ReduceMotion = bo.ReduceMotion || reduced
				if bo.CutoutColor.A == 0 && !bo.NoCutout {
					bo.CutoutColor = cutout
				}
				c.Key("icon-badge")
				badge.BadgeBox(c, bo, renderSlot)
			} else {
				c.Key("lead-slot")
				renderSlot()
			}
		}

		ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
				lbl := ui.Text(c, entry.Label).MinWidth(0).Shrink(1).SingleLine()
				if isSwitch {
					lbl.FontWeight(500)
				}
			})
			if entry.Description != "" {
				ui.Text(c, entry.Description).FontSize(theme.FontCaption).TextColor(secondary).LineHeight(1.35).AccessHidden(true)
			}
		})

		if entry.Icon == nil && entry.IconBadge != nil && badge.BadgeVisible(*entry.IconBadge) {
			bo := *entry.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			bo.ReduceMotion = bo.ReduceMotion || reduced
			c.Key("icon-badge-fallback")
			badge.Badge(c, bo)
		}
		if value := entry.filterValue(); value != "" {
			filterCounter(c, value)
		} else if entry.Badge != nil && badge.BadgeVisible(*entry.Badge) {
			bo := *entry.Badge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.NoCutout = true
			bo.Disabled = bo.Disabled || disabled
			bo.ReduceMotion = bo.ReduceMotion || reduced
			c.Key("trailing-badge")
			badge.Badge(c, bo)
		}
		if isToggle && *entry.Checked && entry.Icon != nil {
			c.Key("toggle-check")
			ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).TextColor(mark).AccessHidden(true)
		}
		if !hasSubmenu && !isToggle && !isSwitch && selected != nil && *selected {
			c.Key("radio-check")
			ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		}
		if entry.Shortcut != nil && entry.Shortcut.Hint != "" {
			ui.Text(c, entry.Shortcut.Hint).FontSize(theme.FontCaption).TextColor(secondary).Shrink(0).SingleLine().AccessHidden(true)
		}
		if isSwitch {
			c.Key("menu-switch-track")
			renderCompactSwitchTrack(c, row, *entry.Checked, button.Small, disabled, reduced)
		} else if hasSubmenu {
			chev := icons.ChevronRight()
			if c.Direction() == ui.RightToLeft {
				chev = icons.ChevronLeft()
			}
			ui.Icon(c, chev).Size(theme.IconSmall, theme.IconSmall).Shrink(0).AccessHidden(true)
		}
	})

	if hasSubmenu {
		parts.Submenu(row, func(subPanel ui.Element) {
			subW := min(measureChildMenuWidth(c, entry.Children, o), max(0, winW-24))
			maxH := o.MenuMaxHeight
			if maxH <= 0 {
				maxH = 360
			}
			menu.StyleMenuPanel(c, subPanel, o.Appearance).
				AttachEdgeMargin(12).
				MaxHeight(min(maxH, max(float32(0), winH-24))).
				Width(subW).MinWidth(min(120, subW)).MaxWidth(subW)
			subPanel.AttachTo(row, ui.AnchorTopEnd, ui.AnchorTopEnd).MarginStart(subW)
			buildCascadingMenuGroups(c, parts, entry.Children, winW, winH, o, guard)
		})
		return
	}

	row.OnClick(func() {
		if disabled || (guard != nil && !guard()) {
			return
		}
		if entry.Checked != nil {
			*entry.Checked = !*entry.Checked
		}
		invokeItemCallbacks(entry, o)
	})
}

func buildCascadingMenuGroups(c *ui.Context, parts ui.MenuParts, groups []menu.MenuGroup, winW, winH float32, o Options, guard func() bool) {
	shown := false
	for _, grp := range groups {
		if len(grp.Items) == 0 {
			continue
		}
		c.Key(grp.ID)
		box := ui.Column(c).FillWidth().MinWidth(0)
		if grp.Label != "" {
			box.Role(ui.RoleGroup).Label(grp.Label)
		}
		box.Children(func() {
			if shown {
				ui.Box(c).Height(1).Margin(4, 6).Background(theme.TokensFor(c.Theme()).Border.Hairline).Role(ui.RoleSeparator)
			}
			shown = true
			if grp.Label != "" {
				ui.Text(c, grp.Label).Padding(6, 10).FontSize(theme.FontCaption).TextColor(theme.TokensFor(c.Theme()).Text.Muted)
			}
			for _, me := range grp.Items {
				c.Key(me.ID)
				converted := Item{
					ID:          me.ID,
					Label:       me.Label,
					Description: me.Description,
					Icon:        me.Icon,
					IconBadge:   me.IconBadge,
					Badge:       me.Badge,
					Shortcut:    me.Shortcut,
					Disabled:    me.Disabled || (len(me.Children) == 0 && me.Checked == nil && o.OnAction == nil),
					Danger:      me.Danger,
					KeepOpen:    me.KeepOpen,
					Checked:     me.Checked,
					Children:    me.Children,
				}
				renderOverflowEntry(c, parts, converted, me.Selected, true, winW, winH, o, guard)
			}
		})
	}
}

// measureChildMenuWidth shares a content budget between inline dropdowns and
// overflow cascades. The menu renderer always reserves a leading glyph slot.
func measureChildMenuWidth(c *ui.Context, groups []menu.MenuGroup, o Options) float32 {
	if o.MenuWidth > 0 {
		return o.MenuWidth
	}
	t := c.Theme()
	measure := func(text, font string, size float32) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: text, Font: font, Size: size})
		return float32(math.Ceil(float64(w)))
	}
	prefixW := float32(0)
	for _, g := range groups {
		for _, e := range g.Items {
			prefixW = max(prefixW, measure(e.Prefix, "monospace", theme.FontCaption))
		}
	}
	width := float32(160)
	for _, g := range groups {
		width = max(width, 28+measure(g.Label, t.Font, theme.FontCaption))
		for _, e := range g.Items {
			textW := measure(e.Label, t.Font, t.FontSize) + 4
			if e.Prefix != "" {
				textW += prefixW + theme.SpaceInline
			}
			textW = max(textW, min(210, measure(e.Description, t.Font, theme.FontCaption)))
			rowW := 28 + theme.IconDefault + theme.SpaceInline + textW
			if e.Shortcut != nil && e.Shortcut.Hint != "" {
				rowW += theme.SpaceInline + measure(e.Shortcut.Hint, t.Font, theme.FontCaption)
			}
			if len(e.Children) > 0 || e.TrailingIcon != nil {
				rowW += theme.SpaceInline + theme.IconSmall
			}
			if e.Badge != nil {
				rowW += theme.SpaceInline + measureSmallBadgeWidth(c, *e.Badge)
			}
			if e.Icon == nil && e.IconBadge != nil {
				rowW += theme.SpaceInline + measureSmallBadgeWidth(c, *e.IconBadge)
			}
			width = max(width, rowW)
		}
	}
	return min(width, 300)
}
