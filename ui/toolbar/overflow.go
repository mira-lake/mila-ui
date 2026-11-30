package toolbar

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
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
			cutout = theme.Composite(tok.Surface.Pressed, cutout)
		} else if trig.Hovered() {
			trig.Background(tok.Surface.Hover)
			cutout = theme.Composite(tok.Surface.Hover, cutout)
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

func measureOverflowPanelWidth(c *ui.Context, layout toolbarLayout, o Options) float32 {
	winW, _ := c.Size()
	maxAllowed := max(float32(0), winW-24)
	if o.MenuWidth > 0 {
		return min(o.MenuWidth, maxAllowed)
	}

	t := c.Theme()
	tok := theme.TokensOf(c)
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
			lw, _ := c.MeasureText(0, ui.Span{Text: it.Label, Font: t.Font, Size: tok.Typography.Body, Weight: 500})
			textColW := float32(math.Ceil(float64(lw))) + 4
			if it.Description != "" {
				dw, _ := c.MeasureText(0, ui.Span{Text: it.Description, Font: t.Font, Size: tok.Typography.Caption})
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
				sw, _ := c.MeasureText(0, ui.Span{Text: it.Shortcut.Hint, Font: t.Font, Size: tok.Typography.Caption})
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
	m := overflowMenu{options: o, available: guard}
	if a := o.Appearance; a != nil && a.Theme == c.Theme() {
		m.tokens = theme.TokensForAppearance(a)
	} else {
		m.tokens = theme.TokensOf(c)
	}
	return parts.Popup(func(panel ui.Element) {
		panelW := measureOverflowPanelWidth(c, layout, o)
		panel.AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		m.stylePanel(c, panel, panelW, 140).Label(moreLabel)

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
				m.groupHeading(c, grp.Label, shownGroups > 0)
				shownGroups++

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
					m.row(c, parts, foldedEntry(*entry), leadSlot, 0)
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
	maxH := m.options.MenuMaxHeight
	if maxH <= 0 {
		maxH = 360
	}
	return menu.StyleMenuPanel(c, panel, m.options.Appearance).AttachEdgeMargin(12).
		MaxHeight(min(maxH, max(0, h-24))).Width(width).MinWidth(min(minWidth, width)).MaxWidth(width)
}

func (m *overflowMenu) groupHeading(c *ui.Context, label string, separator bool) {
	if separator {
		ui.Box(c).Height(1).Margin(4, 6).Background(m.tokens.Border.Hairline).Role(ui.RoleSeparator)
	}
	if label != "" {
		ui.Text(c, label).Padding(6, 10).FontSize(m.tokens.Typography.Caption).TextColor(m.tokens.Text.Muted)
	}
}

func (m *overflowMenu) groups(c *ui.Context, parts ui.MenuParts, groups []menu.MenuGroup, prefixWidth float32) {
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
			m.groupHeading(c, grp.Label, shown)
			shown = true
			for _, me := range grp.Items {
				c.Key(me.ID)
				entry := overflowEntry{Entry: me}
				entry.Disabled = me.Disabled || (len(me.Children) == 0 && me.Checked == nil && m.options.OnAction == nil)
				m.row(c, parts, entry, true, prefixWidth)
			}
		})
	}
}

// childMenuDimensions measures the panel and its aligned command prefixes.
func childMenuDimensions(c *ui.Context, groups []menu.MenuGroup, o Options) (width, prefixW float32) {
	t := c.Theme()
	tok := theme.TokensOf(c)
	measure := func(text, font string, size float32) float32 {
		w, _ := c.MeasureText(0, ui.Span{Text: text, Font: font, Size: size})
		return float32(math.Ceil(float64(w)))
	}
	for _, g := range groups {
		for _, e := range g.Items {
			if e.Prefix != "" {
				prefixW = max(prefixW, measure(e.Prefix, tok.Typography.MonoFont, tok.Typography.Caption))
			}
		}
	}
	if o.MenuWidth > 0 {
		return o.MenuWidth, prefixW
	}
	width = 160
	for _, g := range groups {
		if g.Label != "" {
			width = max(width, 28+measure(g.Label, t.Font, tok.Typography.Caption))
		}
		for _, e := range g.Items {
			textW := measure(e.Label, t.Font, tok.Typography.Body) + 4
			if e.Prefix != "" {
				textW += prefixW + theme.SpaceInline
			}
			if e.InlineDescription && e.Description != "" {
				textW += measure("  "+e.Description, t.Font, tok.Typography.Body)
			} else if e.Description != "" {
				textW = max(textW, min(210, measure(e.Description, t.Font, tok.Typography.Caption)))
			}
			leading := theme.IconDefault
			if e.Avatar != nil {
				leading = 28
			}
			rowW := 28 + leading + theme.SpaceInline + textW
			if e.Shortcut != nil && e.Shortcut.Hint != "" {
				rowW += theme.SpaceInline + measure(e.Shortcut.Hint, t.Font, tok.Typography.Caption)
			}
			if len(e.Children) > 0 || e.TrailingIcon != nil {
				rowW += theme.SpaceInline + theme.IconSmall
			}
			if e.Badge != nil {
				rowW += theme.SpaceInline + measureSmallBadgeWidth(c, *e.Badge)
			}
			if e.Icon == nil && e.Avatar == nil && e.IconBadge != nil {
				rowW += theme.SpaceInline + measureSmallBadgeWidth(c, *e.IconBadge)
			}
			width = max(width, rowW)
		}
	}
	return min(width, 300), prefixW
}
