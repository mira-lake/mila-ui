package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SidebarNode is caller-owned data for one destination, collapsible tree branch
// or top-level section partition. IDs must be nonempty and unique across the
// sidebar.
//
// A nil Children slice defines a destination leaf, or a command with OnActivate.
// A non-nil Children
// slice (including an empty slice) defines a branch or section header.
//
// Disclosure state belongs to the caller:
//   - If Fixed is true, a branch stays open and cannot be collapsed.
//   - Otherwise, if Open is non-nil, disclosure reads and mutates *Open (useful
//     when projecting filtered views over separate saved disclosure flags).
//   - Otherwise, disclosure reads and mutates Expanded on the retained slice.
//
// Setting Section on a top-level branch renders an elevated chapter header with
// a brand marker bar and group breathing room; nested branches and leaves share
// the exact same single row and progressive-indent pipeline. Badge and Status
// are host-supplied facts, never inferred counts or task outcomes.
type SidebarNode struct {
	ID, Label, Badge, Status string
	Icon                     *ui.SVG
	// IconColor overrides icon ink when nontransparent; danger retains priority.
	// The zero value follows the row's normal theme and selection colors.
	IconColor                ui.Color
	IconBadge, TrailingBadge *badge.BadgeOptions
	Section, Fixed           bool
	// Selectable allows a branch node to also act as a navigable destination
	// via OnSelect. Its chevron and tree arrow keys control disclosure.
	Selectable       bool
	Disabled, Danger bool
	Expanded         bool
	Open             *bool
	Children         []SidebarNode
	// OnActivate turns a leaf into a row-local command instead of a destination.
	// Commands never change selection or activate merely from keyboard focus.
	OnActivate func()
}

// SidebarOptions separates destinations, disclosure and object actions.
//
// SelectedID highlights the active destination; OnSelect requests navigation
// to its original ID. By default, moving keyboard focus across tree items
// does not navigate, and Enter, Space or pointer click activates a leaf. Setting
// SelectOnFocus also selects enabled leaves when keyboard focus moves within the
// tree (as in catalog or settings sidebars).
//
// Accordion closes sibling collapsible branches when a user opens a branch. It
// does not rewrite host-supplied initial open states or collapse nested branches.
//
// Header and Footer build fixed regions outside the bounded middle scroller.
// Scroll optionally tracks the middle scroller's position. Slots build immediate
// UI only; Trailing can attach Menu or ActionMenu to the current-build row,
// keyed to its original ID.
type SidebarOptions struct {
	// TreeGuides draws rectilinear parent/child paths with 40-DIP indentation.
	// It changes presentation only; selection never forces a branch open.
	TreeGuides bool
	// GuideRowHeight sets the height of connected navigation rows and scales
	// the space between groups. Values below 32 keep the default 32 DIP.
	GuideRowHeight float32
	// AnimateChanges enables finite native row and disclosure transitions.
	// Exiting content is inert; system ReduceMotion makes changes immediate.
	AnimateChanges bool
	// NeutralSelection uses normal foreground ink for the selected title and
	// icon, retaining selected weight, native semantics and focus treatment.
	NeutralSelection bool
	// SeparateBranchDisclosure sends each selectable branch activation to
	// OnSelect, including the current branch. Only its chevron and tree
	// arrow keys change disclosure.
	SeparateBranchDisclosure bool
	// HideDisclosure omits the chevron while preserving the configured
	// row activation and native tree keyboard navigation. The trailing slot
	// remains available.
	HideDisclosure      bool
	Label, SelectedID   string
	Disabled, Accordion bool
	SelectOnFocus       bool
	// ContentPadding insets the scrollable tree (top, right, bottom, left) inside
	// the full-bleed scroll pane so the right-edge scrollbar never overlaps rows.
	// Leave zero for the default inset. TreeGuides keeps at least 10 DIP at
	// the leading edge for group markers.
	ContentPadding [4]float32
	Scroll         *ui.ScrollState
	OnSelect       func(string)
	Header, Footer func(*ui.Context)
	Trailing       func(*ui.Context, string, ui.Element)
}

func initSidebarFocusID() string { return "" }

func sidebarNodeOpen(n *SidebarNode) *bool {
	if n.Open != nil {
		return n.Open
	}
	return &n.Expanded
}

func (n *SidebarNode) isDestination() bool {
	if n.Children != nil {
		return n.Selectable
	}
	return n.OnActivate == nil
}

func sidebarContainsDestination(items []SidebarNode, target string) bool {
	if target == "" {
		return false
	}
	for i := range items {
		n := &items[i]
		if n.ID == target {
			return n.isDestination()
		}
		if sidebarContainsDestination(n.Children, target) {
			return true
		}
	}
	return false
}

// Sidebar composes one native TreeBase inside a bounded native scroll pane,
// keeping optional Header and Footer slots outside the scroller. Set the
// returned pane's height (or grow it within a bounded parent). Every row flows
// through one unified row and progressive-indent pipeline while acting as a
// single Tab stop.
func Sidebar(c *ui.Context, nodes []SidebarNode, o SidebarOptions) ui.Element {
	t := c.Theme()
	p := theme.Colors(t.Dark)
	black := theme.ModeOf(t) == theme.AppearanceBlack

	pad := o.ContentPadding
	if pad == ([4]float32{}) {
		pad = [4]float32{theme.SpaceControl, theme.SpaceControl, theme.SpaceControl, theme.SpaceControl}
		if o.TreeGuides {
			pad = [4]float32{20, 16, 20, 16}
		}
	}
	if o.TreeGuides {
		leading := 3
		if c.Direction() == ui.RightToLeft {
			leading = 1
		}
		pad[leading] = max(guideLeadingPadding, pad[leading])
	}

	guideRowHeight := max(32, o.GuideRowHeight)
	var pendingSelect string
	root := ui.Column(c).FillWidth().MinWidth(0).Disabled(o.Disabled)
	root.Children(func() {
		if o.Header != nil {
			c.Key("header")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Header(c) })
		}
		c.Key("scroll")
		scroller := ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).
			Padding(pad[0], pad[1], pad[2], pad[3]).
			ScrollbarInsets(4, 0, 4, 0)
		if o.Scroll != nil {
			scroller.TrackScroll(o.Scroll)
		}
		scroller.Children(func() {
			tree := ui.TreeBase(c)
			var lastFocused *string
			if o.SelectOnFocus {
				lastFocused = ui.Local(tree.Root, "focus", initSidebarFocusID)
			}
			var currentFocused string
			focusVisible, focusedLeaf, focusedDisabled := false, false, false
			rowCount := 0

			rowGap := float32(2)
			if o.TreeGuides {
				rowGap = 0
			}
			tree.Root.Label(o.Label).FillWidth().MinWidth(0).Gap(rowGap).Children(func() {
				var guideRows []guideRow
				var handles *[]*ui.Handle
				if o.TreeGuides {
					handles = ui.Local(c.Root(), guideHandlePoolKey(root.ID()), func() []*ui.Handle { return nil })
				}
				var build func([]SidebarNode, int, float32, bool, int)
				build = func(siblings []SidebarNode, depth int, indent float32, parentDisabled bool, parentGuide int) {
					siblingHasLeafIcon := false
					for i := range siblings {
						if siblings[i].Children == nil && siblings[i].Icon != nil {
							siblingHasLeafIcon = true
							break
						}
					}

					for i := range siblings {
						n := &siblings[i]
						branch := n.Children != nil
						command := !branch && n.OnActivate != nil
						collapsible := branch && !n.Fixed
						topSection := branch && n.Section && depth == 0
						rowDisabled := parentDisabled || n.Disabled
						above := rowCount > 0
						rowCount++

						var open *bool
						before := false
						if collapsible {
							open = sidebarNodeOpen(n)
							before = *open
						}

						c.Key(n.ID)
						var part ui.TreeItemParts
						var row ui.Element
						if rowDisabled {
							// TreeBase includes every Item in its arrow-key order,
							// even though disabled items cannot handle the next key.
							row = ui.Row(c).Role(ui.RoleTreeItem).Shrink(0).IgnoreInput(true).
								Expanded(collapsible && *open)
						} else {
							part = tree.Item(open)
							row = part.Row
						}
						if collapsible && !before && *open && o.Accordion {
							closeSidebarPeers(siblings, n.ID)
						}

						selected := n.ID == o.SelectedID && n.isDestination()
						activeBranch := branch && !selected && (!topSection || o.TreeGuides) && sidebarContainsDestination(n.Children, o.SelectedID)
						row.Level(depth + 1).Disabled(rowDisabled).Selected(selected)
						if !o.TreeGuides {
							row = styleNavigationRow(c, row, indent, selected, topSection).Padding(0, 12).PaddingStart(12 + indent)
						}
						if o.Trailing != nil {
							row.Label(n.Label)
						}

						if topSection {
							if above {
								row.Margin(12, 0, 2, 0)
							}
							if n.Fixed {
								row.Background(ui.Transparent)
							}
						} else {
							if branch && n.Section && above && !o.TreeGuides {
								row.Margin(8, 0, 0, 0)
							}
							if n.Fixed {
								row.Background(ui.Transparent)
							}
						}
						guideIndex := -1
						connectedFill := ui.Transparent
						if o.TreeGuides {
							interactive := !rowDisabled && (collapsible || !branch || n.Selectable)
							connectedFill = styleConnectedRow(c, row, depth, guideRowHeight, interactive)
							if depth == 0 && above {
								row.Margin(20+guideRowHeight-32, 0, 0, 0)
							}
							guideIndex = len(guideRows)
							if guideIndex == len(*handles) {
								*handles = append(*handles, new(ui.Handle))
							}
							handle := (*handles)[guideIndex]
							row.Bind(handle)
							current := selected || activeBranch
							trunkInset := guideTrunkTextInset
							if n.Icon != nil {
								trunkInset = guideTrunkIconInset
								if topSection {
									trunkInset += sectionMarkWidth + connectedRowGap
								}
							}
							guide := guideRow{handle: handle, depth: depth, trunkInset: trunkInset, group: branch && depth == 0, current: current}
							if parentGuide >= 0 && !command {
								parent := &guideRows[parentGuide]
								parent.children = append(parent.children, guideIndex)
								target := float32(0)
								if current {
									target = 1
									parent.target = guideTarget{childID: n.ID, stop: float32(len(parent.children))}
								}
								guide.elbow = row.AnimateTo("guide-elbow", target, guideAnimation)
							}
							guideRows = append(guideRows, guide)
						}
						if command {
							row.Height(32)
						}
						if o.AnimateChanges {
							row.Transition(sidebarChangeTransition)
						}

						iconSummary := ""
						if n.IconBadge != nil {
							iconSummary = badge.AccessibleSummary(c, *n.IconBadge)
						}
						trailSummary := ""
						if n.TrailingBadge != nil {
							trailSummary = badge.AccessibleSummary(c, *n.TrailingBadge)
						}
						if iconSummary != "" || trailSummary != "" || n.Badge != "" || n.Status != "" {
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
							row.Label(label)
						}

						chevronToggled := false
						if command {
							row.OnClick(n.OnActivate)
						} else if collapsible || !branch || n.Selectable {
							row.OnClick(func() {
								if chevronToggled {
									return
								}
								if n.Selectable && o.SeparateBranchDisclosure {
									if o.OnSelect != nil {
										o.OnSelect(n.ID)
									}
								} else if n.Selectable {
									if n.ID != o.SelectedID {
										if collapsible && !*open {
											*open = true
											if o.Accordion {
												closeSidebarPeers(siblings, n.ID)
											}
										}
										if o.OnSelect != nil {
											o.OnSelect(n.ID)
										}
									} else if collapsible {
										*open = !*open
										if *open && o.Accordion {
											closeSidebarPeers(siblings, n.ID)
										}
									}
								} else if collapsible {
									*open = !*open
									if *open && o.Accordion {
										closeSidebarPeers(siblings, n.ID)
									}
								} else if n.ID != o.SelectedID && o.OnSelect != nil {
									o.OnSelect(n.ID)
								}
							})
						}

						if o.SelectOnFocus && row.Focused() {
							currentFocused = n.ID
							focusVisible = row.FocusVisible()
							focusedLeaf = !branch && !command
							focusedDisabled = rowDisabled
						}

						hovered := row.Hovered() && !rowDisabled
						row.Children(func() {
							if topSection {
								barColor := p.Brand
								height := float32(14)
								barRadius := float32(1.5)
								if black && selected && !o.TreeGuides {
									barColor, height, barRadius = t.Text, 18, 0
								} else if n.Fixed {
									barColor = p.Muted
								}
								if rowDisabled {
									barColor = barColor.Alpha(.42)
								}
								ui.Box(c).Size(sectionMarkWidth, height).Radius(barRadius).Shrink(0).Background(barColor).AccessHidden(true)
							}

							if n.Icon != nil {
								iconColor := t.TextMuted
								switch {
								case n.Danger:
									iconColor = t.Danger
								case selected:
									iconColor = theme.EmphasisColor(c, t.Accent)
									if !o.TreeGuides && !black {
										iconColor = iconColor.Mix(t.Text, .35)
									}
									if o.NeutralSelection || black {
										iconColor = t.Text
									}
								case topSection || activeBranch || hovered:
									iconColor = t.Text
								case branch || depth == 0:
									iconColor = p.Secondary
								}
								if n.IconColor.A > 0 && !n.Danger {
									iconColor = n.IconColor
								}
								if rowDisabled {
									iconColor = iconColor.Alpha(.42)
								}
								if n.IconBadge != nil {
									bo := *n.IconBadge
									bo.Size = badge.BadgeSmall
									bo.Decorative = true
									bo.Disabled = bo.Disabled || rowDisabled
									if bo.CutoutColor.A == 0 && !bo.NoCutout {
										bo.CutoutColor = sidebarRowCutout(t, n.Fixed, selected, hovered)
										if o.TreeGuides {
											bo.CutoutColor = t.Background.Mix(connectedFill.Alpha(1), float32(connectedFill.A)/255)
										}
									}
									c.Key("icon-badge")
									badge.BadgeBox(c, bo, func() {
										ui.Icon(c, n.Icon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).TextColor(iconColor).AccessHidden(true)
									})
								} else {
									ui.Icon(c, n.Icon).Size(theme.IconDefault, theme.IconDefault).Shrink(0).TextColor(iconColor).AccessHidden(true)
								}
							} else if !branch && (o.TreeGuides || siblingHasLeafIcon) {
								ui.Box(c).Size(theme.IconDefault, theme.IconDefault).Shrink(0).AccessHidden(true)
							}

							fontSize := float32(theme.FontBody)
							fontWeight := 400
							textColor := t.TextMuted
							if o.TreeGuides {
								textColor = p.Secondary
							}
							switch {
							case topSection:
								fontSize = theme.FontBody
								fontWeight = 600
								textColor = t.Text
								if n.Fixed {
									textColor = p.Muted
								}
							case selected:
								fontWeight = 500
								textColor = theme.EmphasisColor(c, t.Accent)
								if !o.TreeGuides && !black {
									// Move the fill accent toward readable text ink on the tinted row.
									textColor = textColor.Mix(t.Text, .42)
								}
								if o.NeutralSelection || black {
									textColor = t.Text
								}
							case branch:
								fontWeight = 500
								textColor = p.Secondary
								if n.Fixed {
									textColor = p.Muted
								} else if activeBranch || hovered {
									textColor = t.Text
								}
							case depth == 0:
								textColor = p.Secondary
								if hovered {
									textColor = t.Text
								}
							default:
								if hovered {
									textColor = t.Text
								}
							}
							if o.TreeGuides && branch && depth == 0 {
								fontSize, fontWeight = 15, 600
								textColor = t.Text
							}
							if o.TreeGuides && hovered && !selected {
								textColor = t.Text
							}
							if n.Danger {
								textColor = t.Danger
							}
							if rowDisabled {
								textColor = textColor.Alpha(.42)
							}
							if command {
								fontSize = theme.FontCaption
							}

							title := ui.Text(c, n.Label).FontSize(fontSize).FontWeight(fontWeight).TextColor(textColor).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
							if row.LayoutBounds().W > 0 {
								measured := ui.Local(row, "title-measurement", func() sidebarTitleMeasurement { return sidebarTitleMeasurement{} })
								if measured.label != n.Label || measured.font != t.Font || measured.size != fontSize || measured.weight != fontWeight {
									width, _ := c.MeasureText(0, ui.Span{Text: n.Label, Font: t.Font, Size: fontSize, Weight: fontWeight})
									*measured = sidebarTitleMeasurement{label: n.Label, font: t.Font, size: fontSize, weight: fontWeight, width: width}
								}
								if measured.width > title.LayoutBounds().W {
									row.Tooltip(n.Label)
								}
							}

							if n.Icon == nil && n.IconBadge != nil {
								bo := *n.IconBadge
								bo.Size = badge.BadgeSmall
								bo.Decorative = true
								bo.NoCutout = true
								bo.Disabled = bo.Disabled || rowDisabled
								c.Key("icon-badge-fallback")
								badge.Badge(c, bo)
							}
							if n.TrailingBadge != nil {
								bo := *n.TrailingBadge
								bo.Size = badge.BadgeSmall
								bo.Decorative = true
								bo.NoCutout = true
								bo.Disabled = bo.Disabled || rowDisabled
								c.Key("trailing-badge")
								badge.Badge(c, bo)
							}
							if n.Badge != "" {
								badgeColor := t.TextMuted
								if selected {
									badgeColor = p.Secondary
								}
								if rowDisabled {
									badgeColor = badgeColor.Alpha(.42)
								}
								ui.Text(c, n.Badge).FontSize(11.5).FontFeatures("tnum").TextColor(badgeColor).Shrink(0).AccessHidden(true)
							}
							if n.Status != "" {
								statusText := theme.EmphasisColor(c, t.Accent).Mix(t.Text, .25)
								statusBg := t.Accent.Alpha(.12)
								if black {
									statusText = p.Secondary
									statusBg = t.Background
								}
								if rowDisabled {
									statusText = statusText.Alpha(.42)
								}
								chip := ui.Box(c).Height(18).Padding(0, 6).Radius(4).Shrink(0).Center().Background(statusBg).AccessHidden(true)
								if black {
									chip.Border(1, t.Border.Alpha(.75))
								}
								chip.Children(func() {
									ui.Text(c, n.Status).FontSize(11).FontWeight(500).TextColor(statusText).SingleLine().AccessHidden(true)
								})
							}
							if o.Trailing != nil {
								o.Trailing(c, n.ID, row)
							}
							if collapsible && !o.HideDisclosure {
								target := float32(0)
								if *open {
									target = 1
								}
								progress := row.AnimateTo("sidebar-disclosure", target, ui.Smooth)
								angle := -90 * (1 - progress)
								if c.Direction() == ui.RightToLeft {
									angle = -angle
								}
								chevronColor := t.TextMuted
								if topSection || hovered || row.FocusVisible() {
									chevronColor = p.Secondary
								}
								if rowDisabled {
									chevronColor = chevronColor.Alpha(.42)
								}
								if n.Selectable {
									c.Key("disclosure")
									ui.Box(c).Size(24, 24).Margin(0, -4, 0, -2).Shrink(0).Center().Radius(t.Radius).AccessHidden(true).OnClick(func() {
										chevronToggled = true
										*open = !*open
										if *open && o.Accordion {
											closeSidebarPeers(siblings, n.ID)
										}
									}).Children(func() {
										ui.Icon(c, icons.ChevronDown()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Rotate(angle).TextColor(chevronColor).AccessHidden(true)
									})
								} else {
									ui.Icon(c, icons.ChevronDown()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Rotate(angle).TextColor(chevronColor).AccessHidden(true)
								}
							}
						})

						var childIndent float32
						if o.TreeGuides {
							childIndent = indent + connectedIndent
						} else {
							titleStart := indent
							if topSection {
								titleStart += 3 + sidebarRowGap
							}
							if n.Icon != nil {
								titleStart += theme.IconDefault + sidebarRowGap
							}
							childLeafIcon := false
							for j := range n.Children {
								if n.Children[j].Children == nil && n.Children[j].Icon != nil {
									childLeafIcon = true
									break
								}
							}
							allChildIcons := len(n.Children) > 0
							for j := range n.Children {
								hasSlot := n.Children[j].Icon != nil || (n.Children[j].Children == nil && childLeafIcon)
								if !hasSlot {
									allChildIcons = false
									break
								}
							}
							if allChildIcons {
								childIndent = max(indent+14, titleStart)
							} else {
								childIndent = max(indent+14, titleStart+12)
							}
						}
						var group ui.Element
						if collapsible && !rowDisabled {
							group = part.Group(func() { build(n.Children, depth+1, childIndent, false, guideIndex) })
						} else if (collapsible && *open) || (branch && n.Fixed && len(n.Children) > 0) {
							// Match TreeItemParts.Group's key so the child rows keep
							// their identity when the host changes disclosure policy.
							c.Key(row.ID())
							group = ui.Column(c).Shrink(0).Disabled(n.Disabled)
							if n.Fixed {
								group.FillWidth().MinWidth(0)
							}
							group.Children(func() {
								build(n.Children, depth+1, childIndent, rowDisabled, guideIndex)
							})
						}
						if group.Valid() {
							group.Gap(rowGap)
							if o.TreeGuides {
								group.Margin(6, 0, 6, 0)
							}
							if o.AnimateChanges && collapsible {
								group.Transition(sidebarChangeTransition)
							}
						}
						if guideIndex >= 0 {
							guide := &guideRows[guideIndex]
							if branch {
								guide.trunk = animateGuideTrunk(row, guide.target)
							}
							if (branch && depth > 0) || (!branch && depth == 0) {
								target := float32(0)
								if (selected && depth == 0) || (activeBranch && collapsible && !*open) {
									target = 1
								}
								guide.marker = row.AnimateTo("guide-marker", target, guideAnimation)
							}
						}
					}
				}
				build(nodes, 0, 0, o.Disabled, -1)
				if o.TreeGuides {
					drawTreeGuides(c, tree.Root, guideRows)
				}

				if lastFocused != nil {
					prev := *lastFocused
					*lastFocused = currentFocused
					if prev != "" && currentFocused != "" && currentFocused != prev && focusVisible && focusedLeaf && !focusedDisabled && currentFocused != o.SelectedID && o.OnSelect != nil {
						pendingSelect = currentFocused
					}
				}
			})
		})
		if o.Footer != nil {
			c.Key("footer")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Footer(c) })
		}
	})
	if pendingSelect != "" && o.OnSelect != nil {
		chosen := pendingSelect
		root.SetChanged().OnChange(func() { o.OnSelect(chosen) })
	}
	return root
}

func closeSidebarPeers(nodes []SidebarNode, keepID string) {
	for i := range nodes {
		peer := &nodes[i]
		if peer.ID == keepID || peer.Children == nil || peer.Fixed {
			continue
		}
		*sidebarNodeOpen(peer) = false
	}
}

type sidebarTitleMeasurement struct {
	label, font string
	size        float32
	weight      int
	width       float32
}

const sidebarRowGap = 8

// StyleNavigationRow gives sidebar destinations and tree rows a shared 34-DIP
// full-width hit/hover/selection geometry. Apply before adding row content.
func StyleNavigationRow(c *ui.Context, row ui.Element, depth int, selected bool) ui.Element {
	return styleNavigationRow(c, row, 16*float32(depth), selected, false)
}

func styleNavigationRow(c *ui.Context, row ui.Element, indent float32, selected, hasChapterMark bool) ui.Element {
	t := c.Theme()
	interactive := !row.IsDisabled()
	row.FillWidth().MinWidth(0).Height(34).Shrink(0).AlignItems(ui.Center).Padding(0, 8).PaddingStart(8 + indent).Gap(sidebarRowGap).Radius(t.Radius).Selected(selected)
	if theme.ModeOf(t) == theme.AppearanceBlack {
		row.Background(ui.Transparent)
		if selected {
			row.TextColor(t.Text)
		}
		styleBlackNavigationRow(c, row, t.Radius, indent, interactive, selected && !hasChapterMark)
		return row
	}
	if selected {
		fill := t.Accent.Alpha(.11)
		if interactive && row.Hovered() {
			fill = t.Accent.Alpha(.15)
		}
		row.Background(fill).TextColor(theme.EmphasisColor(c, t.Accent))
	} else if interactive && row.Hovered() {
		row.Background(t.SurfaceHover.Alpha(.72))
	}
	if row.FocusVisible() {
		row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, t.Focus, t.Radius, 1) })
	}
	return row
}

func styleBlackNavigationRow(c *ui.Context, row ui.Element, radius, indent float32, interactive, selected bool) {
	t := c.Theme()
	if selected {
		rtl := c.Direction() == ui.RightToLeft
		row.Draw(func(p *ui.Painter, r ui.Rect) {
			x := r.X + 3 + indent
			if rtl {
				x = r.X + r.W - 5 - indent
			}
			p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-14)/2, W: 2, H: 14}, t.Text, 0)
		})
	}
	var edge ui.Color
	switch {
	case row.FocusVisible() || (interactive && row.Pressed()):
		edge = t.Text
	case interactive && row.Hovered():
		edge = t.TextMuted
	default:
		return
	}
	row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, edge, radius, 1) })
}

func sidebarRowCutout(t *ui.Theme, fixed, selected, hovered bool) ui.Color {
	switch {
	case theme.ModeOf(t) == theme.AppearanceBlack:
		return t.Background
	case selected:
		return t.Background.Mix(t.Accent, .11)
	case hovered && !fixed:
		return t.Background.Mix(t.SurfaceHover, .72)
	default:
		return t.Background
	}
}
