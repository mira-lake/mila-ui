package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (v *navView) mount(id string) {
	initial := v.model.Peek().items[id]
	last := initial
	item := func() navItem {
		it, ok := v.model.Get().items[id]
		if !ok {
			exiting := last
			exiting.guide = -1
			return exiting
		}
		last = it
		return it
	}
	margins := s.Dynamic(func() s.Attr { it := item(); return s.Margin(it.top, 0, it.bottom, 0) })
	if initial.node().Heading {
		// Keep partition labels as direct text rows. A nested container
		// would defer layout of offscreen labels until accessibility reads them.
		withDivider := func() bool { return item().divider }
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
	var motionAttr s.Attr
	if v.o.Accordion {
		motionAttr = accordionRowMotion(func() bool { return v.o.AnimateChanges && !v.reduced.Get() })
	} else {
		motionAttr = rowMotion(func() bool { return v.o.AnimateChanges && !v.reduced.Get() })
	}
	layout := s.Of(margins, motionAttr)
	if initial.node().Children != nil && !initial.node().Fixed {
		// Let the native disclosure own the expandable accessibility action.
		// Its descendants remain siblings in the keyed projection, so changing
		// disclosure policy never detaches a focused destination.
		open := ui.NewSet[string]()
		readers.WatchBool(func() bool { return item().open }, func(on, _ bool) { open.Set(id, on) })
		readers.WatchBool(func() bool { return open.Has(id) }, func(on, _ bool) {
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
		tree := ui.TreeBase(readers.Fixed([]string{id}), func(key string) string { return key }, func(string) []string { return []string{} }, func(_ string, r ui.TreeRow) {
			row := r.Element().Focusable().FocusRing(false).DimDisabled(false).Style(s.Direction(s.Horizontal))
			// Native focus reveal stops at the disclosure's one-row virtual
			// tree. Continue through it to the surrounding navigation pane.
			row.OnFocus(func(focused bool) {
				if focused && row.FocusVisible() {
					row.ScrollIntoView(ui.ScrollIntoViewOptions{})
				}
			})
			v.mountRow(id, row, item, s.Attr{})
		})
		tree.Expanded(open)
		rowH := float32(34)
		if v.o.TreeGuides {
			rowH = v.o.GuideRowHeight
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
	type navPosKey struct {
		level, posInSet, setSize int
	}
	var curPos, prevPos navPosKey
	readers.Watch(func() bool {
		it := item()
		curPos = navPosKey{it.depth + 1, it.posInSet, it.setSize}
		return curPos == prevPos
	}, func() {
		prevPos = curPos
		if !row.Valid() {
			return
		}
		row.Level(curPos.level)
		row.PositionInSet(curPos.posInSet, curPos.setSize)
	})
	hover, press := ui.NewSignal(false).OwnedWrite(), ui.NewSignal(false).OwnedWrite()
	row.OnHover(hover.Set)
	mount.ObservePress(row, press.Set)
	row.OnKey(func(k ui.KeyEvent) bool { return v.navigate(id, k) })
	v.bindActivation(row, id, false)
	row.Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Start), layout, s.Dynamic(func() s.Attr {
		it, t := item(), v.tokens.Get()
		h, pad, start, gap := float32(34), float32(12), 12+it.indent, float32(navrow.Gap)
		if v.o.TreeGuides {
			h = v.o.GuideRowHeight
			pad = 16
			start = it.indent
			gap = connectedRowGap
		}
		if it.node().command() {
			h = 32
		}
		return s.Of(s.Height(h), s.Padding(0, pad), s.PaddingStart(start), s.Gap(gap), s.Radius(t.Radius.Control), s.Background(s.Transparent))
	}))
	v.paintRow(r, item, hover, press)
	row.Children(func() {
		c := ui.Current()
		v.mountSidebarRowLeading(item, hover, press)
		var curFont sidebarRowFont
		var hasFont bool
		fontVer := readers.VersionMemo(func() bool {
			it, t := item(), *v.tokens.Get()
			next := resolveSidebarRowFont(it, v.o, t)
			if !hasFont || next != curFont {
				curFont = next
				hasFont = true
				return true
			}
			return false
		})
		readFont := func() sidebarRowFont { fontVer.Get(); return curFont }
		title := ui.Text(func() string { return item().node().Label }).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"), s.Dynamic(func() s.Attr {
			f := readFont()
			it, t := item(), *v.tokens.Get()
			n := it.node()
			rowDis := it.disabled || v.disReader.Get()
			col := resolveSidebarRowColor(n, it.depth, it.section, n.Children != nil, it.selected, it.active, hover.Get(), rowDis, t.Traits.StrokeElevation, v.o, t)
			return s.Of(s.FontSize(f.size), s.FontWeight(s.Weight(f.weight)), s.TextColor(col))
		})).IgnoreInput(true)
		size := title.Size()
		type shapedTextKey struct {
			label  string
			uiFont string
			font   sidebarRowFont
		}
		var curShape shapedTextKey
		var hasShape bool
		shapeVer := readers.VersionMemo(func() bool {
			next := shapedTextKey{
				label:  item().node().Label,
				uiFont: v.tokens.Get().Typography.UIFont,
				font:   readFont(),
			}
			if !hasShape || next != curShape {
				curShape = next
				hasShape = true
				return true
			}
			return false
		})
		shapedWidth := ui.NewMemo(func() float32 {
			shapeVer.Get()
			return ui.ShapeText(curShape.label, s.Of(s.Font(curShape.uiFont), s.FontSize(curShape.font.size), s.FontWeight(s.Weight(curShape.font.weight))), 0).Width
		})
		titleTip := func() string {
			if size.Get().Width < shapedWidth.Get() {
				shapeVer.Get()
				return curShape.label
			}
			return ""
		}
		// A visible native tip can lose its text while the pointer stays still.
		ui.TooltipBase(row, titleTip, func(tip ui.Element) {
			empty := func() bool { return titleTip() == "" }
			tip.Hidden(empty).IgnoreInput(empty).AccessHidden(empty)
		})
		v.mountNavigationBadges(item)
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
		ui.Show(func() bool {
			it := item()
			n := it.node()
			return !v.o.TreeGuides && !it.section && n.Children != nil && !it.open && it.active && !it.selected
		}, func() {
			ui.Box().Style(
				s.Size(6, 6),
				s.Radius(theme.RadiusPill),
				s.NoShrink(true),
				s.Background(func() s.Color {
					it, tok := item(), v.tokens.Get()
					if it.disabled || v.disReader.Get() {
						return tok.Disabled.Icon
					}
					return tok.Selection.Mark
				}),
			).IgnoreInput(true).AccessHidden(true)
		})
		ui.Show(func() bool { n := item().node(); return n.Children != nil && !n.Fixed && !v.o.HideDisclosure }, func() {
			chevronAnim := motion.DisclosureTurn()
			if v.o.Accordion {
				chevronAnim = motion.DisclosureReveal()
			}
			icon := func() {
				chevronWith(func() bool { return item().open }, func() bool { return !v.o.AnimateChanges || v.reduced.Get() }, v.rtl, theme.IconSmall, chevronAnim, func() s.Color {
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
				v.bindActivation(b, id, true)
				b.Children(icon)
			}, icon)
		})
	})
	if v.o.TreeGuides {
		v.animateGuides(r, item)
	}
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

func sidebarRowIconColor(
	n *SidebarNode,
	depth int,
	topSection, branch, selected, activeBranch, hovered, rowDisabled bool,
	o Options,
	tok theme.Tokens,
) s.Color {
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
	return iconColor
}

func (v *navView) mountSidebarRowLeading(item func() navItem, hover, press *ui.Signal[bool]) {
	ui.Show(func() bool { return item().section }, func() {
		ui.Box().Style(s.Width(sectionMarkWidth), s.NoShrink(true), s.Dynamic(func() s.Attr {
			it, tok := item(), *v.tokens.Get()
			n := it.node()
			rowDis := it.disabled || v.disReader.Get()
			selectedID := v.model.Get().selectedID
			activeSection := !n.Fixed && it.open && (it.selected || it.active || selectedID == "")
			barColor := tok.Text.Muted
			if activeSection {
				barColor = tok.Brand.Primary
			}
			height := float32(14)
			barRadius := float32(1.5)
			if tok.Traits.StrokeElevation && it.selected && !v.o.TreeGuides {
				barColor, height, barRadius = tok.Selection.Mark, 18, 0
			}
			if rowDis {
				barColor = tok.Disabled.Icon
			}
			return s.Of(s.Height(height), s.Radius(barRadius), s.Background(barColor))
		})).IgnoreInput(true).AccessHidden(true)
	})

	mountIcon := func() {
		ui.Icon(func() *ui.SVG { return item().node().Icon }).Style(
			s.Width(theme.IconDefault),
			s.Height(theme.IconDefault),
			s.NoShrink(true),
			s.TextColor(func() s.Color {
				it, tok := item(), *v.tokens.Get()
				n := it.node()
				rowDis := it.disabled || v.disReader.Get()
				return sidebarRowIconColor(n, it.depth, it.section, n.Children != nil, it.selected, it.active, hover.Get(), rowDis, v.o, tok)
			}),
		).IgnoreInput(true).AccessHidden(true)
	}

	ui.Show(func() bool { return item().node().Icon != nil }, func() {
		ui.Show(func() bool { return item().node().IconBadge != nil }, func() {
			mountSmallBadge(func() *badge.Item { return item().node().IconBadge }, func(bo badge.Item) {
				rowDis := func() bool { return item().disabled || v.disReader.Get() }
				badge.WithCutoutColor(func() s.Color {
					it, tok := item(), *v.tokens.Get()
					rowFill := navrow.Fill(tok, it.selected, hover.Get(), press.Get())
					return theme.Composite(rowFill, tok.Surface.Canvas)
				}, func() {
					badge.Box(bo.Count, sidebarBadgeOptions(bo), mountIcon).Disabled(rowDis).IgnoreInput(true)
				})
			})
		}, mountIcon)
	})

	ui.Show(func() bool {
		it := item()
		n := it.node()
		return n.Icon == nil && n.Children == nil && (v.o.TreeGuides || it.leafIcon)
	}, func() {
		ui.Box().Style(s.Width(theme.IconDefault), s.Height(theme.IconDefault), s.NoShrink(true)).IgnoreInput(true).AccessHidden(true)
	})
}

type sidebarRowFont struct {
	size   float32
	weight int
}

func resolveSidebarRowFont(it navItem, o Options, tok theme.Tokens) sidebarRowFont {
	n := it.node()
	branch := n.Children != nil
	fontSize := float32(tok.Typography.Body)
	fontWeight := 400
	switch {
	case it.section:
		fontWeight = 600
	case it.selected:
		fontWeight = 500
	case branch:
		fontWeight = 500
	}
	if o.TreeGuides && branch && it.depth == 0 {
		fontSize, fontWeight = tok.Typography.Subheading-1, 600
	}
	if n.command() {
		fontSize = tok.Typography.Caption
	}
	return sidebarRowFont{size: fontSize, weight: fontWeight}
}

func resolveSidebarRowColor(
	n *SidebarNode,
	depth int,
	topSection, branch, selected, activeBranch, hovered, rowDisabled, black bool,
	o Options,
	tok theme.Tokens,
) s.Color {
	textColor := tok.Text.Muted
	if o.TreeGuides {
		textColor = tok.Text.Secondary
	}
	switch {
	case topSection:
		textColor = tok.Text.Primary
		if n.Fixed {
			textColor = tok.Text.Muted
		}
	case selected:
		textColor = tok.Action.InlineText
		if o.NeutralSelection || black {
			textColor = tok.Selection.Text
		}
	case branch:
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
	return textColor
}
