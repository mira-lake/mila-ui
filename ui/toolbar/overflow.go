package toolbar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/toolbarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func badgeSeverityRank(bo *badge.Options) int {
	if bo == nil {
		return 0
	}
	var p toolbarcore.Presence
	switch bo.Presence {
	case badge.PresenceOnline:
		p = toolbarcore.PresenceOnline
	case badge.PresenceBusy:
		p = toolbarcore.PresenceBusy
	case badge.PresenceDegraded:
		p = toolbarcore.PresenceDegraded
	case badge.PresenceOffline:
		p = toolbarcore.PresenceOffline
	case badge.PresenceError:
		p = toolbarcore.PresenceError
	}
	var t toolbarcore.BadgeTone
	switch bo.Tone {
	case badge.BadgeBrand:
		t = toolbarcore.ToneBrand
	case badge.BadgeAccent:
		t = toolbarcore.ToneAccent
	case badge.BadgeSuccess:
		t = toolbarcore.ToneSuccess
	case badge.BadgeWarning:
		t = toolbarcore.ToneWarning
	case badge.BadgeDanger:
		t = toolbarcore.ToneDanger
	}
	return toolbarcore.BadgeSeverityRank(badge.BadgeVisible(*bo), p, t)
}

func summarizeOverflowBadge(groups []Group, layout *toolbarcore.Layout, o Options) (badge.Options, bool) {
	if o.MoreBadge != nil && badge.BadgeVisible(*o.MoreBadge) {
		bo := *o.MoreBadge
		bo.Size = badge.BadgeSmall
		return bo, true
	}
	gi, ii, useIcon, ok := toolbarcore.SelectOverflowSummaryBadge(layout, o.OverflowSummary != OverflowSummaryNone, o.Disabled,
		func(groupIdx, itemIdx int) (int, int, bool) {
			it := &groups[groupIdx].Items[itemIdx]
			if itemMeta(*it).Unavailable() {
				return 0, 0, false
			}
			return badgeSeverityRank(it.IconBadge), badgeSeverityRank(it.Badge), true
		},
	)
	if !ok {
		return badge.Options{}, false
	}
	it := &groups[gi].Items[ii]
	chosen := it.Badge
	if useIcon {
		chosen = it.IconBadge
	}
	return badge.Options{Dot: true, Tone: chosen.Tone, Presence: chosen.Presence, Color: chosen.Color, Size: badge.BadgeSmall}, true
}

func renderMoreTrigger(c *ui.Context, open *bool, groups []Group, layout *toolbarcore.Layout, width float32, o Options) ui.MenuParts {
	tok := theme.TokensOf(c)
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
		Variant: button.Quiet, Size: o.Size, IconOnly: true, Disabled: o.Disabled, ReduceMotion: o.ReduceMotion,
	}).Width(width).MinWidth(0).Shrink(0).Label(moreLabel).Tooltip(moreLabel)
	tok.ConfigureFocusRing(trig, false).FocusRingOffset(1)

	cutout := tok.Surface.Canvas
	if o.Chrome {
		cutout = tok.Surface.Base
	}
	if tok.Traits.StrokeElevation {
		styleBlackToolbarAction(tok, trig, parts.Open())
		cutout = tok.Surface.Canvas
	} else if !trig.IsDisabled() {
		if parts.Open() || trig.Pressed() {
			trig.Background(tok.Surface.Pressed)
			cutout = theme.Composite(tok.Surface.Pressed, cutout)
		} else if trig.Hovered() {
			trig.Background(tok.Surface.Hover)
			cutout = theme.Composite(tok.Surface.Hover, cutout)
		}
	}

	summaryBadge, hasSummary := summarizeOverflowBadge(groups, layout, o)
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
			summaryBadge = compactBadge(summaryBadge, trig.IsDisabled(), motion.Reduced(c, o.ReduceMotion), &cutout)
			c.Key("more-summary-badge")
			badge.BadgeBox(c, summaryBadge, renderIcon)
		} else {
			c.Key("more-icon")
			renderIcon()
		}
	})
	return parts
}

func groupUsesLeadingSlot(groups []Group, layout *toolbarcore.Layout, gi int) bool {
	items := groups[gi].Items
	return toolbarcore.GroupUsesLeadingSlot(layout, gi, func(ii int) bool { return itemMeta(items[ii]).UsesLeadingSlot() })
}

func measureOverflowPanelWidth(c *ui.Context, groups []Group, layout *toolbarcore.Layout, o Options) float32 {
	winW, _ := c.Size()
	var calc toolbarcore.OverflowWidthCalc
	if width, ok := calc.ResolveExplicit(o.MenuWidth, winW); ok {
		return width
	}

	t := c.Theme()
	tok := theme.TokensOf(c)
	for gi := range layout.GroupCount() {
		span := layout.Group(gi)
		if span.Folded == 0 {
			continue
		}
		leadSlot, items := groupUsesLeadingSlot(groups, layout, gi), groups[gi].Items
		for ii := range span.Count {
			if layout.Item(span.Start + ii).Kept {
				continue
			}
			it := &items[ii]
			meta := itemMeta(*it)
			lw, _ := c.MeasureText(0, ui.Span{Text: it.Label, Font: t.Font, Size: o.FontSize, Weight: 500})
			var descW, trailingW, fallbackW, shortcutW float32
			if it.Description != "" {
				descW, _ = c.MeasureText(0, ui.Span{Text: it.Description, Font: t.Font, Size: tok.Typography.Caption})
			}
			hasTrailing := it.Badge != nil && badge.BadgeVisible(*it.Badge)
			if hasTrailing {
				trailingW = measureTrailingBadge(c, *it, *it.Badge)
			}
			hasFallback := it.Icon == nil && it.IconBadge != nil && badge.BadgeVisible(*it.IconBadge)
			if hasFallback {
				fallbackW = measureSmallBadgeWidth(c, *it.IconBadge)
			}
			hasShortcut := it.Shortcut != nil && it.Shortcut.Hint != ""
			if hasShortcut {
				shortcutW, _ = c.MeasureText(0, ui.Span{Text: it.Shortcut.Hint, Font: t.Font, Size: tok.Typography.Caption})
			}
			calc.AddRow(toolbarcore.OverflowRowMetrics{
				IsSwitch: meta.IsSwitch(), HasIcon: meta.HasIcon, LeadSlot: leadSlot, HasDescription: it.Description != "",
				HasTrailingBadge: hasTrailing, HasFallbackIconBadge: hasFallback, HasShortcutHint: hasShortcut,
				HasSubmenu: meta.HasSubmenu(), HasCheckedIcon: it.Checked != nil && *it.Checked && it.Icon != nil,
				IconDefault: theme.IconDefault, IconSmall: theme.IconSmall, SpaceInline: theme.SpaceInline,
				MeasuredLabelW: lw, MeasuredDescW: descW, TrailingBadgeW: trailingW, FallbackIconBadgeW: fallbackW, MeasuredShortcutW: shortcutW,
			})
		}
	}
	return calc.Finish(winW)
}

func buildOverflowPopup(c *ui.Context, parts ui.MenuParts, groups []Group, core *toolbarcore.State, o Options, guard func() bool) bool {
	moreLabel := o.MoreLabel
	if moreLabel == "" {
		moreLabel = i18n.Text(c, "toolbarMore", nil)
	}
	m := overflowMenu{tokens: theme.TokensOf(c), options: o, available: guard}
	return parts.Popup(func(panel ui.Element) {
		layout := &core.Layout
		panelW := measureOverflowPanelWidth(c, groups, layout, o)
		panel.AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		m.stylePanel(c, panel, panelW, toolbarcore.OverflowPanelFallbackMinWidth).Label(moreLabel)

		core.OverflowGroups.Reset()
		core.OverflowItems.Reset()
		defer core.OverflowGroups.Reset()
		defer core.OverflowItems.Reset()

		var sepTracker toolbarcore.GroupSeparatorTracker
		for gi := range layout.GroupCount() {
			span := layout.Group(gi)
			show, sep, _ := sepTracker.Next(span.Folded > 0)
			if !show {
				continue
			}
			grp := &groups[gi]
			c.Key(toolbarcore.EncodeScopedKey("ovf-grp", core.OverflowGroups.Next(grp.ID)))
			grpBox := ui.Column(c).FillWidth().MinWidth(0)
			if grp.Label != "" {
				grpBox.Role(ui.RoleGroup).Label(grp.Label)
			}
			leadSlot := groupUsesLeadingSlot(groups, layout, gi)

			grpBox.Children(func() {
				m.groupHeading(c, grp.Label, sep)
				for ii := range span.Count {
					if layout.Item(span.Start + ii).Kept {
						continue
					}
					entry := &grp.Items[ii]
					c.Key(toolbarcore.EncodeScopedKey("ovf-item", core.OverflowItems.Next(entry.ID)))
					// Bind this row's input to the entry as built. The host can
					// reuse its item slice before OnClick runs.
					m.row(c, parts, foldedEntry(*entry), leadSlot, 0, nil, toolbarcore.MenuPath{})
				}
			})
		}
	}).Valid()
}

type overflowMenu struct {
	tokens    theme.Tokens
	options   Options
	available func() bool
}

func (m *overflowMenu) stylePanel(c *ui.Context, panel ui.Element, width, minWidth float32) ui.Element {
	_, h := c.Size()
	return menu.StyleMenuPanel(c, panel).FontSize(m.options.FontSize).AttachEdgeMargin(12).
		MaxHeight(toolbarcore.PopupMaxHeight(m.options.MenuMaxHeight, h)).Width(width).MinWidth(min(minWidth, width)).MaxWidth(width)
}

func (m *overflowMenu) groupHeading(c *ui.Context, label string, separator bool) {
	if separator {
		divider.Divider(c, divider.Options{Hairline: true}).Margin(4, 6)
	}
	if label != "" {
		ui.Text(c, label).Padding(6, 10).FontSize(m.tokens.Typography.Caption).TextColor(m.tokens.Text.Muted)
	}
}

func (m *overflowMenu) groups(c *ui.Context, parts ui.MenuParts, rootChildren, groups []menu.MenuGroup, pathPrefix toolbarcore.MenuPath, prefixWidth float32) {
	var grpTracker, itemTracker toolbarcore.OccurrenceTracker
	defer grpTracker.Reset()
	defer itemTracker.Reset()
	var sepTracker toolbarcore.GroupSeparatorTracker

	for gi := range groups {
		grp := &groups[gi]
		gKey := grpTracker.Next(grp.ID)
		show, sep, _ := sepTracker.Next(len(grp.Items) > 0)
		if !show {
			continue
		}
		c.Key(toolbarcore.EncodeScopedKey("ovf-sub-grp", gKey))
		box := ui.Column(c).FillWidth().MinWidth(0)
		if grp.Label != "" {
			box.Role(ui.RoleGroup).Label(grp.Label)
		}
		box.Children(func() {
			m.groupHeading(c, grp.Label, sep)
			itemTracker.Reset()
			for ei := range grp.Items {
				me := &grp.Items[ei]
				eKey := itemTracker.Next(me.ID)
				c.Key(toolbarcore.EncodeScopedKey("ovf-sub-item", eKey))
				entry := overflowEntry{Entry: *me}
				entry.Disabled = toolbarcore.MenuEntryDisabled(me.Disabled, len(me.Children) > 0, me.Checked != nil, m.options.OnAction != nil)
				entryPath := toolbarcore.AppendMenuPath(pathPrefix, toolbarcore.MenuPathStep{Group: gKey, Entry: eKey})
				m.row(c, parts, entry, true, prefixWidth, rootChildren, entryPath)
			}
		})
	}
}

func childMenuDimensions(c *ui.Context, groups []menu.MenuGroup, o Options, fontSize float32) (width, prefixW float32) {
	t := c.Theme()
	tok := theme.TokensOf(c)
	measure := func(text, font string, size float32, weight int) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: text, Font: font, Size: size, Weight: weight})
		return w
	}
	var calc toolbarcore.SubmenuWidthCalc
	for _, g := range groups {
		for _, e := range g.Items {
			if e.Prefix != "" {
				calc.ObservePrefix(measure(e.Prefix, tok.Typography.MonoFont, tok.Typography.Caption, 0))
			}
		}
	}
	if w, pw, ok := calc.ResolveExplicit(o.MenuWidth); ok {
		return w, pw
	}
	for _, g := range groups {
		var labelW, actionW float32
		if g.Label != "" {
			labelW = measure(g.Label, t.Font, tok.Typography.Caption, 0)
		}
		if g.ActionLabel != "" {
			actionW = measure(g.ActionLabel, t.Font, tok.Typography.Caption, 500)
		}
		calc.AddGroupHeader(g.Label != "", g.ActionLabel != "", labelW, actionW)

		for _, e := range g.Items {
			var descW, fallbackW, badgeW, valueW, shortcutW float32
			labelW := measure(e.Label, t.Font, fontSize, 600)
			if e.InlineDescription && e.Description != "" {
				descW = measure("  "+e.Description, t.Font, fontSize, 400)
			} else if e.Description != "" {
				descW = measure(e.Description, t.Font, tok.Typography.Caption, 400)
			}
			hasFallback := e.Icon == nil && e.Avatar == nil && e.IconBadge != nil
			if hasFallback {
				fallbackW = measureSmallBadgeWidth(c, *e.IconBadge)
			}
			if e.Badge != nil {
				badgeW = measureSmallBadgeWidth(c, *e.Badge)
			}
			if e.Value != "" {
				valueW = measure(e.Value, t.Font, tok.Typography.Caption, 0)
			}
			if e.Shortcut != nil && e.Shortcut.Hint != "" {
				shortcutW = measure(e.Shortcut.Hint, t.Font, tok.Typography.Caption, 0)
			}
			ctrl := toolbarcore.SubmenuControlDefault
			if e.Control == menu.MenuControlSwitch {
				ctrl = toolbarcore.SubmenuControlSwitch
			} else if e.Control == menu.MenuControlVisibility {
				ctrl = toolbarcore.SubmenuControlVisibility
			}
			calc.AddEntry(toolbarcore.SubmenuEntryMetrics{
				HasPrefix: e.Prefix != "", HasDescription: e.Description != "", InlineDescription: e.InlineDescription,
				HasAvatar: e.Avatar != nil, HasFallbackIconBadge: hasFallback, HasBadge: e.Badge != nil,
				HasValue: e.Value != "", HasShortcutHint: e.Shortcut != nil && e.Shortcut.Hint != "",
				HasChecked: e.Checked != nil, HasSelected: e.Selected != nil, HasChildren: len(e.Children) > 0,
				HasTrailingIcon: e.TrailingIcon != nil, Control: ctrl, IconDefault: theme.IconDefault, IconSmall: theme.IconSmall,
				MeasuredLabelW: labelW, MeasuredDescW: descW, FallbackIconBadgeW: fallbackW, BadgeW: badgeW,
				MeasuredValueW: valueW, MeasuredShortcutW: shortcutW,
			})
		}
	}
	return calc.Finish()
}
