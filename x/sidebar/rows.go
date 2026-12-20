package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *navView) mount(id string) {
	initial := v.model.Peek().items[id]
	item := func() navItem {
		it, ok := v.model.Get().items[id]
		if !ok {
			return navItem{siblings: []SidebarNode{{ID: id}}, disabled: true, guide: -1}
		}
		return it
	}
	margins := s.Dynamic(func() s.Attr { it := item(); return s.Margin(it.top, 0, it.bottom, 0) })
	if initial.node().Heading {
		// Keep partition labels as direct text rows. A nested container
		// would defer layout of offscreen labels until accessibility reads them.
		withDivider := func() bool { return item().top == 12 }
		ui.Show(withDivider, func() {
			divider.Divider(divider.Options{Hairline: true, Decorative: true}).Style(s.Dynamic(func() s.Attr {
				gap := float32(8)
				if !v.o.TreeGuides {
					gap -= 2 // the list already spaces adjacent rows
				}
				return s.Margin(item().top, 12, gap, 12)
			}))
		})
		ui.Text(func() string { return item().node().Label }).Style(
			s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Dynamic(func() s.Attr {
				it := item()
				if withDivider() {
					return s.Margin(0, 0, it.bottom, 0)
				}
				return s.Margin(it.top, 0, it.bottom, 0)
			}),
			paintutil.CaptionSize(v.tokens), s.FontWeight(600),
			paintutil.TertiaryText(v.tokens), s.Padding(2, 12), s.SingleLine(true), s.Ellipsis("…"))
		return
	}
	// Animate the sibling that moves in the list. The disclosure row stays
	// at the same position inside its tree even when the group moves.
	layout := s.Of(margins, rowMotion(func() bool { return v.o.AnimateChanges && !v.reduced.Get() }))
	if initial.node().Children != nil && !initial.node().Fixed {
		// Let the native disclosure own the expandable accessibility action.
		// Its descendants remain siblings in the keyed projection, so changing
		// disclosure policy never detaches a focused destination.
		open := ui.NewSet[string]()
		ui.Watch(func() bool { return item().open }, func(on, _ bool) { open.Set(id, on) })
		ui.Watch(func() bool { return open.Has(id) }, func(on, _ bool) {
			it, ok := v.model.Peek().items[id]
			if !ok || it.open == on {
				return
			}
			if it.disabled || v.disabledSync() {
				open.Set(id, it.open)
				return
			}
			v.toggle(it, on)
		})
		tree := ui.TreeBase([]string{id}, func(key string) string { return key }, func(string) []string { return []string{} }, func(_ string, r ui.TreeRow) {
			row := r.Element().Focusable().FocusRing(false).DimDisabled(false).Style(s.Direction(s.Horizontal))
			v.mountRow(id, row, item, s.Attr{})
		})
		tree.Expanded(open)
		rowH := float32(34)
		if v.o.TreeGuides {
			rowH = max(guideRowBaseHeight, v.o.GuideRowHeight)
		}
		tree.Element.Role(ui.RoleGroup).TabStop(false).Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), layout, s.Height(rowH))
		return
	}
	row := ui.ButtonBase().Role(ui.RoleTreeItem).Key(id).FocusRing(false).DimDisabled(false)
	v.mountRow(id, row, item, layout)
}

func (v *navView) mountRow(id string, row ui.Element, item func() navItem, layout s.Attr) {
	r := &navRow{el: row}
	v.rows[id] = r
	ui.OnCleanup(func() {
		if v.rows[id] == r {
			delete(v.rows, id)
		}
	})
	row.Checked(func() bool { return item().selected }).Disabled(func() bool { return item().disabled })
	ui.Watch(func() int { return item().depth + 1 }, func(level, _ int) { row.Level(level) })
	hover, press := ui.NewSignal(false).OwnedWrite(), ui.NewSignal(false).OwnedWrite()
	row.OnHover(hover.Set)
	mount.ObservePress(row, press.Set)
	row.OnKey(func(k ui.KeyEvent) bool { return v.navigate(id, k) })
	rowBlocked := mount.GuardSelfRelease(row)
	row.OnClick(func() {
		if rowBlocked() {
			return
		}
		v.activate(id, false)
	})
	row.Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start), layout, s.Dynamic(func() s.Attr {
		it, t := item(), v.tokens.Get()
		h, pad, start, gap := float32(34), float32(12), 12+it.indent, float32(navrow.Gap)
		if v.o.TreeGuides {
			h = max(guideRowBaseHeight, v.o.GuideRowHeight)
			pad = 16
			start = it.indent
			gap = connectedRowGap
		}
		if it.node().OnActivate != nil && it.node().Children == nil {
			h = 32
		}
		return s.Of(s.Height(h), s.Padding(0, pad), s.PaddingStart(start), s.Gap(gap), s.Radius(t.Radius.Control), s.Background(s.Transparent))
	}))
	v.paintRow(r, item, hover, press)
	row.Children(func() {
		c := ui.Current()
		ui.Dynamic(func() {
			it, t := item(), *v.tokens.Get()
			n := it.node()
			rowDis := it.disabled || v.disReader.Get()
			selectedID := v.model.Get().selectedID
			renderSidebarRowLeading(n, it.depth, it.section, n.Children != nil, it.open, it.selected, it.active, hover.Get(), rowDis, t.Traits.StrokeElevation, it.leafIcon, v.o, selectedID, t, navrow.Fill(t, it.selected, hover.Get(), press.Get()))
		})
		typography := func() (float32, int, s.Color) {
			it, t := item(), *v.tokens.Get()
			n := it.node()
			rowDis := it.disabled || v.disReader.Get()
			return resolveSidebarRowTypography(n, it.depth, it.section, n.Children != nil, n.OnActivate != nil, it.selected, it.active, hover.Get(), rowDis, t.Traits.StrokeElevation, v.o, t)
		}
		title := ui.Text(func() string { return item().node().Label }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Dynamic(func() s.Attr {
			size, weight, col := typography()
			return s.Of(s.FontSize(size), s.FontWeight(s.Weight(weight)), s.TextColor(col))
		}))
		size := title.Size()
		row.Tooltip(func() string {
			label := item().node().Label
			fs, fw, _ := typography()
			if size.Get().Width < ui.ShapeText(label, s.Of(s.Font(v.tokens.Get().Typography.UIFont), s.FontSize(fs), s.FontWeight(s.Weight(fw))), 0).Width {
				return label
			}
			return ""
		})
		ui.Dynamic(func() {
			it, t := item(), v.tokens.Get()
			renderNavigationBadges(it.node(), t, it.selected, it.disabled || v.disReader.Get(), t.Traits.StrokeElevation)
		})
		if v.o.Trailing != nil {
			overlay.ShareRowHover(row, hover)
			row.Label(func() string {
				n := item().node()
				if label := sidebarRowAccessibleLabel(c, n); label != "" {
					return label
				}
				return n.Label
			})
			v.o.Trailing(id, row)
		} else {
			row.Label(func() string { return sidebarRowAccessibleLabel(c, item().node()) })
		}
		ui.Show(func() bool { n := item().node(); return n.Children != nil && !n.Fixed && !v.o.HideDisclosure }, func() {
			icon := func() {
				chevron(func() bool { return item().open }, v.reduced, theme.IconSmall, func() s.Color {
					it, t := item(), v.tokens.Get()
					if it.disabled || v.disReader.Get() {
						return t.Disabled.Icon
					}
					if it.section || hover.Get() || row.FocusVisible() {
						return t.Text.Secondary
					}
					return t.Text.Muted
				})
			}
			ui.Show(func() bool { return item().node().Selectable }, func() {
				b := ui.Box().Style(s.Width(disclosureButtonSize), s.Height(disclosureButtonSize), s.Margin(0, disclosureButtonMarginRight, 0, disclosureButtonMarginLeft), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true)
				mount.BindGuardedClick(b, nil, func() { v.activate(id, true) })
				b.Children(icon)
			}, icon)
		})
	})
	v.animateGuides(r, item)
}

func sidebarRowAccessibleLabel(c *ui.Context, n *SidebarNode) string {
	iconSummary := ""
	if n.IconBadge != nil {
		b := *n.IconBadge
		iconSummary = i18n.BadgeAccessibleSummaryIn(c, badge.Visible(b), b.Label, badge.DisplayText(b), uint8(b.Presence), b.Dot)
	}
	trailSummary := ""
	if n.TrailingBadge != nil {
		b := *n.TrailingBadge
		trailSummary = i18n.BadgeAccessibleSummaryIn(c, badge.Visible(b), b.Label, badge.DisplayText(b), uint8(b.Presence), b.Dot)
	}
	if iconSummary == "" && trailSummary == "" && n.Badge == "" && n.Status == "" {
		return ""
	}
	label := n.Label
	if iconSummary != "" && iconSummary != n.Badge {
		label += " · " + iconSummary
	}
	if trailSummary != "" && trailSummary != iconSummary && trailSummary != n.Badge {
		label += " · " + trailSummary
	}
	if n.Badge != "" {
		label += " · " + n.Badge
	}
	if n.Status != "" {
		label += " · " + n.Status
	}
	return label
}

func renderSidebarRowLeading(
	n *SidebarNode,
	depth int,
	topSection, branch, expanded, selected, activeBranch, hovered, rowDisabled, black, siblingHasLeafIcon bool,
	o Options,
	selectedID string,
	tok theme.Tokens,
	rowFill s.Color,
) {
	if topSection {
		activeSection := !n.Fixed && expanded && (selected || activeBranch || selectedID == "")
		barColor := tok.Text.Muted
		if activeSection {
			barColor = tok.Brand.Primary
		}
		height := float32(14)
		barRadius := float32(1.5)
		if black && selected && !o.TreeGuides {
			barColor, height, barRadius = tok.Selection.Mark, 18, 0
		}
		if rowDisabled {
			barColor = tok.Disabled.Icon
		}
		ui.Box().Style(s.Width(sectionMarkWidth), s.Height(height), s.Radius(barRadius), s.NoShrink(true), s.Background(barColor)).AccessHidden(true)
	}

	if n.Icon != nil {
		iconColor := tok.Text.Muted
		switch {
		case n.Danger:
			iconColor = tok.Action.DangerText
		case selected:
			iconColor = tok.Selection.Mark
			if o.NeutralSelection {
				iconColor = tok.Text.Primary
			}
		case topSection || activeBranch || hovered:
			iconColor = tok.Text.Primary
		case branch || depth == 0:
			iconColor = tok.Text.Secondary
		}
		if n.IconColor.IsSet() && !n.Danger {
			iconColor = n.IconColor
		}
		if rowDisabled {
			iconColor = tok.Disabled.Icon
		}
		if n.IconBadge != nil {
			bo := *n.IconBadge
			bo.Size = badge.Small
			bo.Decorative = true
			if !bo.CutoutColor.IsSet() && !bo.NoCutout {
				bo.CutoutColor = theme.Composite(rowFill, tok.Surface.Canvas)
			}
			badge.Box(bo.Count, sidebarBadgeOptions(bo), func() {
				ui.Icon(n.Icon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(iconColor)).AccessHidden(true)
			}).Disabled(rowDisabled)
		} else {
			ui.Icon(n.Icon).Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true), s.TextColor(iconColor)).AccessHidden(true)
		}
	} else if !branch && (o.TreeGuides || siblingHasLeafIcon) {
		ui.Box().Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true)).AccessHidden(true)
	}
}

func resolveSidebarRowTypography(
	n *SidebarNode,
	depth int,
	topSection, branch, command, selected, activeBranch, hovered, rowDisabled, black bool,
	o Options,
	tok theme.Tokens,
) (fontSize float32, fontWeight int, textColor s.Color) {
	fontSize = float32(tok.Typography.Body)
	fontWeight = 400
	textColor = tok.Text.Muted
	if o.TreeGuides {
		textColor = tok.Text.Secondary
	}
	switch {
	case topSection:
		fontWeight = 600
		textColor = tok.Text.Primary
		if n.Fixed {
			textColor = tok.Text.Muted
		}
	case selected:
		fontWeight = 500
		textColor = tok.Action.InlineText
		if o.NeutralSelection || black {
			textColor = tok.Selection.Text
		}
	case branch:
		fontWeight = 500
		textColor = tok.Text.Secondary
		if n.Fixed {
			textColor = tok.Text.Muted
		} else if activeBranch || hovered {
			textColor = tok.Text.Primary
		}
	case depth == 0:
		textColor = tok.Text.Secondary
		if hovered {
			textColor = tok.Text.Primary
		}
	default:
		if hovered {
			textColor = tok.Text.Primary
		}
	}
	if o.TreeGuides && branch && depth == 0 {
		fontSize, fontWeight = tok.Typography.Subheading-1, 600
		textColor = tok.Text.Primary
	}
	if o.TreeGuides && hovered && !selected {
		textColor = tok.Text.Primary
	}
	if n.Danger {
		textColor = tok.Action.DangerText
	}
	if rowDisabled {
		textColor = tok.Disabled.Text
	}
	if command {
		fontSize = tok.Typography.Caption
	}
	return fontSize, fontWeight, textColor
}
