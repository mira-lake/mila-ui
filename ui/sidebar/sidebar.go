package sidebar

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	IconBadge, TrailingBadge *badge.Options
	Section, Fixed           bool
	// Heading renders only a non-interactive partition label. It skips child
	// rows, icons, badges, status, activation, and trailing slots. If rows
	// precede it, Heading adds a 1-DIP divider. It reduces the next top-level
	// section's top margin from 12 to 2 DIP.
	Heading bool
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

// Options separates destinations, disclosure and object actions.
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
// UI only; Trailing receives the build context, original node ID and current row
// element. It can attach Menu or ActionMenu to that row,
// keyed to its original ID.
type Options struct {
	// TreeGuides draws rectilinear parent/child paths with 40-DIP indentation.
	// It changes presentation only; selection never forces a branch open.
	TreeGuides bool
	// GuideRowHeight sets the height of connected navigation rows and scales
	// the space between groups. Values below 32 keep the default 32 DIP.
	GuideRowHeight float32
	// AnimateChanges enables finite native row and disclosure transitions.
	// Exiting content is inert; ReduceMotion or system preferences make changes immediate.
	AnimateChanges bool
	// ReduceMotion disables animated row, guide, and disclosure transitions,
	// converging with the system ReduceMotion preference.
	ReduceMotion bool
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
	// RevealSelected scrolls only the sidebar's own scroller to keep the
	// selected destination row comfortably visible when SelectedID changes,
	// when RevealEpoch advances, or when the sidebar mounts with an off-screen
	// selection. Rows already inside the viewport stay still, ancestor scroll
	// containers are never moved, and manual scrolling immediately takes
	// precedence.
	RevealSelected bool
	// RevealEpoch lets a host request a fresh reveal for the current SelectedID
	// (for example when a route transition keeps the same SelectedID) without
	// disturbing manual scrolling on ordinary redraws.
	RevealEpoch uint64
	// ContentPadding insets the scrollable tree (top, right, bottom, left) inside
	// the full-bleed scroll pane so the right-edge scrollbar never overlaps rows.
	// Leave zero for the default inset. TreeGuides keeps at least 10 DIP at
	// the leading edge for group markers.
	ContentPadding [4]float32
	Scroll         *ui.ScrollState
	OnSelect       func(string)
	// OnToggle reports user-initiated branch disclosure changes from clicks,
	// disclosure chevrons, or tree arrow keys.
	OnToggle       func(id string, open bool)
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
	if n.Heading {
		return false
	}
	if n.Children != nil {
		return n.Selectable
	}
	return n.OnActivate == nil
}

// selectedAncestors records the branch at each depth on the way back from a
// match. A missing ID returns nil. A matching non-destination returns an
// empty, non-nil path. Only paths deeper than scratch need an allocation.
func selectedAncestors(branch *SidebarNode, target string, depth int, scratch []*SidebarNode) []*SidebarNode {
	for i := range branch.Children {
		child := &branch.Children[i]
		var path []*SidebarNode
		switch {
		case child.ID == target:
			if !child.isDestination() {
				return []*SidebarNode{}
			}
			if depth < len(scratch) {
				path = scratch[:depth+1]
			} else {
				path = make([]*SidebarNode, depth+1)
			}
		case len(child.Children) > 0:
			path = selectedAncestors(child, target, depth+1, scratch)
		}
		if path != nil {
			if len(path) > 0 {
				path[depth] = branch
			}
			return path
		}
	}
	return nil
}

// Sidebar composes one native TreeBase inside a bounded native scroll pane,
// keeping optional Header and Footer slots outside the scroller. Set the
// returned pane's height (or grow it within a bounded parent). Every row flows
// through one unified row and progressive-indent pipeline while acting as a
// single Tab stop.
func Sidebar(c *ui.Context, nodes []SidebarNode, o Options) ui.Element {
	t := c.Theme()
	tok := theme.TokensOf(c)
	black := tok.Mode == theme.AppearanceBlack
	reduced := motion.Reduced(c, o.ReduceMotion)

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
	type sidebarToggle struct {
		id   string
		open bool
	}
	var pendingToggles []sidebarToggle
	recordToggle := func(id string, open bool) {
		if o.OnToggle != nil {
			pendingToggles = append(pendingToggles, sidebarToggle{id: id, open: open})
		}
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Clip().Disabled(o.Disabled)
	root.Children(func() {
		if o.Header != nil {
			c.Key("header")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Header(c) })
		}
		var reveal *sidebarReveal
		scrollState := o.Scroll
		var committedScrollY float32
		if o.RevealSelected {
			reveal = ui.Local(root, "reveal", func() sidebarReveal {
				return sidebarReveal{pool: handlepool.For(c)}
			})
			scrollState = reveal.scroller(o.Scroll)
			committedScrollY = scrollState.Y
			reveal.prepare(c, o.SelectedID, o.RevealEpoch, scrollState, committedScrollY, reduced)
		}
		c.Key("scroll")
		scroller := ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).
			Padding(pad[0], pad[1], pad[2], pad[3]).
			ScrollbarInsets(4, 0, 4, 0)
		if scrollState != nil {
			scroller.TrackScroll(scrollState)
		}
		selectedRendered := false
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
				var children []int
				var handles *guideHandles
				if o.TreeGuides {
					handles = ui.Local(root, "guide-handles", func() guideHandles {
						return guideHandles{pool: handlepool.For(c)}
					})
					guideRows = make([]guideRow, 0, handles.lastRows)
					children = make([]int, 0, handles.lastRows)
				}
				var scratch [32]*SidebarNode
				var ancestors []*SidebarNode
				var chevronToggledRow *SidebarNode
				var build func([]SidebarNode, int, float32, bool, int, bool)
				build = func(siblings []SidebarNode, depth int, indent float32, parentDisabled bool, parentGuide int, mayContainSelection bool) {
					if parentGuide >= 0 {
						parent := &guideRows[parentGuide]
						parent.childStart, parent.childEnd = len(children), len(children)
						children = append(children, make([]int, len(siblings))...)
					}
					siblingHasLeafIcon := !o.TreeGuides && sidebarHasLeafIcon(siblings)
					afterHeading := false

					for i := range siblings {
						n := &siblings[i]
						if n.Heading {
							above := rowCount > 0
							rowCount++
							afterHeading = true
							c.Key(n.ID)
							heading := ui.Column(c).FillWidth().MinWidth(0).Shrink(0)
							if above {
								heading.Margin(12, 0, 2, 0)
							} else {
								heading.Margin(4, 0, 2, 0)
							}
							heading.Children(func() {
								if above {
									divider.Divider(c, divider.Options{Hairline: true, Decorative: true}).Margin(0, 12, 8, 12)
								}
								ui.Text(c, n.Label).
									FontSize(tok.Typography.Caption).
									FontWeight(600).
									TextColor(tok.Text.Tertiary).
									Padding(2, 12, 2, 12).
									SingleLine().
									Ellipsis("…")
							})
							continue
						}
						branch := n.Children != nil
						command := !branch && n.OnActivate != nil
						collapsible := branch && !n.Fixed
						selectable := branch && n.Selectable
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
						if collapsible && *open != before {
							recordToggle(n.ID, *open)
							if *open {
								setSidebarOpen(siblings, i, true, o.Accordion, recordToggle)
							}
						}

						matchesID := n.ID == o.SelectedID
						selected := matchesID && n.isDestination()
						plainSection := topSection && !o.TreeGuides
						activeBranch := false
						if matchesID {
							// All ancestors precede this row in tree order.
							ancestors = []*SidebarNode{}
						} else if mayContainSelection && branch && !plainSection {
							if ancestors == nil {
								ancestors = selectedAncestors(n, o.SelectedID, depth, scratch[:])
							}
							activeBranch = depth < len(ancestors) && ancestors[depth] == n
						}
						row.Level(depth + 1).Disabled(rowDisabled).Selected(selected)
						if reveal != nil && selected && !selectedRendered {
							row.Bind(reveal.targetHandle())
							selectedRendered = true
						}
						rowFill := ui.Transparent
						if !o.TreeGuides {
							rowFill = styleNavigationRow(row, indent, selected, tok)
							row.Padding(0, 12).PaddingStart(12 + indent)
						}
						if o.Trailing != nil {
							row.Label(n.Label)
						}

						if topSection && above {
							if afterHeading {
								row.Margin(2, 0, 2, 0)
							} else {
								row.Margin(12, 0, 2, 0)
							}
						} else if branch && n.Section && above && !o.TreeGuides {
							row.Margin(8, 0, 0, 0)
						}
						afterHeading = false
						if n.Fixed {
							row.Background(ui.Transparent)
							rowFill = ui.Transparent
						}
						guideIndex := -1
						if o.TreeGuides {
							interactive := !rowDisabled && (collapsible || !branch || selectable)
							rowFill = styleConnectedRow(c, row, depth, guideRowHeight, interactive, selected, tok)
							if depth == 0 && above {
								row.Margin(20+guideRowHeight-32, 0, 0, 0)
							}
							guideIndex = len(guideRows)
							handle := handles.slot(c, guideIndex)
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
								children[parent.childEnd] = guideIndex
								parent.childEnd++
								target := float32(0)
								if current {
									target = 1
									parent.target = guideTarget{childID: n.ID, stop: float32(parent.childEnd - parent.childStart)}
								}
								if reduced {
									row.Jump("guide-elbow", target)
								}
								guide.elbow = row.AnimateTo("guide-elbow", target, guideAnimation)
							}
							guideRows = append(guideRows, guide)
						}
						if command {
							row.Height(32)
						}
						if !reduced && o.AnimateChanges {
							row.Transition(sidebarChangeTransition)
						}

						if label := sidebarRowAccessibleLabel(c, n); label != "" {
							row.Label(label)
						}
						bindSidebarRowClick(row, siblings, i, n, open, branch, command, collapsible, selectable, selected, o, &chevronToggledRow)

						if o.SelectOnFocus && row.Focused() {
							currentFocused = n.ID
							focusVisible = row.FocusVisible()
							focusedLeaf = !branch && !command
							focusedDisabled = rowDisabled
						}

						hovered := row.Hovered() && !rowDisabled
						row.Children(func() {
							renderSidebarRowLeading(c, n, depth, topSection, branch, selected, activeBranch, hovered, rowDisabled, black, siblingHasLeafIcon, o, tok, rowFill)
							fontSize, fontWeight, textColor := resolveSidebarRowTypography(n, depth, topSection, branch, command, selected, activeBranch, hovered, rowDisabled, black, o, tok)
							title := ui.Text(c, n.Label).FontSize(fontSize).FontWeight(fontWeight).TextColor(textColor).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
							applySidebarTitleTooltip(c, row, title, n.Label, t.Font, fontSize, fontWeight)
							renderNavigationBadges(c, n, &tok, selected, rowDisabled, black)
							if o.Trailing != nil {
								o.Trailing(c, n.ID, row)
							}
							if collapsible && !o.HideDisclosure {
								renderSidebarDisclosure(c, row, siblings, i, open, topSection, selectable, hovered, rowDisabled, reduced, o, tok, &chevronToggledRow)
							}
						})

						var group ui.Element
						if (collapsible && !rowDisabled) || (collapsible && *open) || (branch && n.Fixed && len(n.Children) > 0) {
							buildChildren := func() {
								childIndent := indent + connectedIndent
								if !o.TreeGuides {
									childIndent = plainSidebarChildIndent(n, indent, topSection)
								}
								// A plain section defers the search to its visible children.
								build(n.Children, depth+1, childIndent, rowDisabled, guideIndex, activeBranch || (plainSection && mayContainSelection))
							}
							if collapsible && !rowDisabled {
								group = part.Group(buildChildren)
							} else {
								// Match TreeItemParts.Group's key so the child rows keep
								// their identity when the host changes disclosure policy.
								c.Key(row.ID())
								group = ui.Column(c).Shrink(0).FillWidth().MinWidth(0).Disabled(rowDisabled)
								group.Children(buildChildren)
							}
						}
						if group.Valid() {
							group.Gap(rowGap)
							if o.TreeGuides {
								group.Margin(6, 0, 6, 0)
							}
							if !reduced && o.AnimateChanges && collapsible {
								group.Transition(sidebarChangeTransition)
							}
						}
						if guideIndex >= 0 {
							guide := &guideRows[guideIndex]
							if branch {
								guide.trunk = animateGuideTrunk(c, row, guide.target, reduced)
							}
							if (branch && depth > 0) || (!branch && depth == 0) {
								target := float32(0)
								if (selected && depth == 0) || (activeBranch && collapsible && !*open) {
									target = 1
								}
								if reduced {
									row.Jump("guide-marker", target)
								}
								guide.marker = row.AnimateTo("guide-marker", target, guideAnimation)
							}
						}
					}
				}
				build(nodes, 0, 0, o.Disabled, -1, o.SelectedID != "")
				if o.TreeGuides {
					handles.lastRows = len(guideRows)
					drawTreeGuides(c, tree.Root, guideRows, children, tok)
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
		if reveal != nil {
			reveal.finish(c, o.SelectedID, selectedRendered, scrollState, committedScrollY, reduced)
		}
		if o.Footer != nil {
			c.Key("footer")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Footer(c) })
		}
	})
	for _, toggle := range pendingToggles {
		o.OnToggle(toggle.id, toggle.open)
	}
	if pendingSelect != "" && o.OnSelect != nil {
		chosen := pendingSelect
		root.SetChanged().OnChange(func() { o.OnSelect(chosen) })
	}
	return root
}

func sidebarRowAccessibleLabel(c *ui.Context, n *SidebarNode) string {
	iconSummary := ""
	if n.IconBadge != nil {
		iconSummary = badge.AccessibleSummary(c, *n.IconBadge)
	}
	trailSummary := ""
	if n.TrailingBadge != nil {
		trailSummary = badge.AccessibleSummary(c, *n.TrailingBadge)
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

func bindSidebarRowClick(
	row ui.Element,
	siblings []SidebarNode,
	index int,
	n *SidebarNode,
	open *bool,
	branch, command, collapsible, selectable, selected bool,
	o Options,
	chevronToggledRow **SidebarNode,
) {
	if command {
		row.OnClick(n.OnActivate)
		return
	}
	if !collapsible && branch && !selectable {
		return
	}
	separateDisclosure, onSelect, accordion, onToggle := o.SeparateBranchDisclosure, o.OnSelect, o.Accordion, o.OnToggle
	row.OnClick(func() {
		switch {
		case *chevronToggledRow == n:
			*chevronToggledRow = nil
			return
		case selectable && separateDisclosure:
			if onSelect != nil {
				onSelect(n.ID)
			}
		case collapsible && (!selectable || selected):
			setSidebarOpen(siblings, index, !*open, accordion, onToggle)
		case !selected:
			if collapsible && !*open {
				setSidebarOpen(siblings, index, true, accordion, onToggle)
			}
			if onSelect != nil {
				onSelect(n.ID)
			}
		}
	})
}

func renderSidebarRowLeading(
	c *ui.Context,
	n *SidebarNode,
	depth int,
	topSection, branch, selected, activeBranch, hovered, rowDisabled, black, siblingHasLeafIcon bool,
	o Options,
	tok theme.Tokens,
	rowFill ui.Color,
) {
	if topSection {
		barColor := tok.Brand.Primary
		height := float32(14)
		barRadius := float32(1.5)
		if black && selected && !o.TreeGuides {
			barColor, height, barRadius = tok.Selection.Mark, 18, 0
		} else if n.Fixed {
			barColor = tok.Text.Muted
		}
		if rowDisabled {
			barColor = tok.Disabled.Icon
		}
		ui.Box(c).Size(sectionMarkWidth, height).Radius(barRadius).Shrink(0).Background(barColor).AccessHidden(true)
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
		if n.IconColor.A > 0 && !n.Danger {
			iconColor = n.IconColor
		}
		if rowDisabled {
			iconColor = tok.Disabled.Icon
		}
		if n.IconBadge != nil {
			bo := *n.IconBadge
			bo.Size = badge.BadgeSmall
			bo.Decorative = true
			bo.Disabled = bo.Disabled || rowDisabled
			if bo.CutoutColor.A == 0 && !bo.NoCutout {
				bo.CutoutColor = theme.Composite(rowFill, tok.Surface.Canvas)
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
}

func resolveSidebarRowTypography(
	n *SidebarNode,
	depth int,
	topSection, branch, command, selected, activeBranch, hovered, rowDisabled, black bool,
	o Options,
	tok theme.Tokens,
) (fontSize float32, fontWeight int, textColor ui.Color) {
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

func applySidebarTitleTooltip(c *ui.Context, row, title ui.Element, label, font string, fontSize float32, fontWeight int) {
	if row.LayoutBounds().W <= 0 {
		return
	}
	measured := ui.Local(row, "title-measurement", func() sidebarTitleMeasurement { return sidebarTitleMeasurement{} })
	if measured.label != label || measured.font != font || measured.size != fontSize || measured.weight != fontWeight {
		width, _ := c.MeasureText(0, ui.Span{Text: label, Font: font, Size: fontSize, Weight: fontWeight})
		*measured = sidebarTitleMeasurement{label: label, font: font, size: fontSize, weight: fontWeight, width: width}
	}
	if measured.width > title.LayoutBounds().W {
		row.Tooltip(label)
	}
}

func renderSidebarDisclosure(
	c *ui.Context,
	row ui.Element,
	siblings []SidebarNode,
	index int,
	open *bool,
	topSection, selectable, hovered, rowDisabled, reduced bool,
	o Options,
	tok theme.Tokens,
	chevronToggledRow **SidebarNode,
) {
	target := float32(0)
	if *open {
		target = 1
	}
	if reduced {
		row.Jump("sidebar-disclosure", target)
	}
	progress := row.AnimateTo("sidebar-disclosure", target, ui.Smooth)
	angle := -90 * (1 - progress)
	if c.Direction() == ui.RightToLeft {
		angle = -angle
	}
	chevronColor := tok.Text.Muted
	if topSection || hovered || row.FocusVisible() {
		chevronColor = tok.Text.Secondary
	}
	if rowDisabled {
		chevronColor = tok.Disabled.Icon
	}
	if selectable {
		c.Key("disclosure")
		ui.Box(c).Size(24, 24).Margin(0, -4, 0, -2).Shrink(0).Center().Radius(tok.Radius.Control).AccessHidden(true).OnClick(func() {
			*chevronToggledRow = &siblings[index]
			setSidebarOpen(siblings, index, !*open, o.Accordion, o.OnToggle)
		}).Children(func() {
			ui.Icon(c, icons.ChevronDown()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Rotate(angle).TextColor(chevronColor).AccessHidden(true)
		})
	} else {
		ui.Icon(c, icons.ChevronDown()).Size(theme.IconSmall, theme.IconSmall).Shrink(0).Rotate(angle).TextColor(chevronColor).AccessHidden(true)
	}
}

func sidebarHasLeafIcon(nodes []SidebarNode) bool {
	for i := range nodes {
		if n := &nodes[i]; n.Children == nil && n.Icon != nil {
			return true
		}
	}
	return false
}

func plainSidebarChildIndent(n *SidebarNode, indent float32, topSection bool) float32 {
	titleStart := indent
	if topSection {
		titleStart += sectionMarkWidth + sidebarRowGap
	}
	if n.Icon != nil {
		titleStart += theme.IconDefault + sidebarRowGap
	}
	childLeafIcon := sidebarHasLeafIcon(n.Children)
	for i := range n.Children {
		child := &n.Children[i]
		if child.Icon == nil && (child.Children != nil || !childLeafIcon) {
			return max(indent+14, titleStart+12)
		}
	}
	return max(indent+14, titleStart)
}

func setSidebarOpen(nodes []SidebarNode, index int, open, accordion bool, onToggle func(string, bool)) {
	ptr := sidebarNodeOpen(&nodes[index])
	changed := *ptr != open
	*ptr = open
	var closedPeers []string
	if open && accordion {
		for i := range nodes {
			peer := &nodes[i]
			if i == index || peer.Children == nil || peer.Fixed {
				continue
			}
			peerOpen := sidebarNodeOpen(peer)
			if *peerOpen {
				*peerOpen = false
				if onToggle != nil {
					closedPeers = append(closedPeers, peer.ID)
				}
			}
		}
	}
	// Dispatch after every disclosure pointer settles so callbacks observe the
	// final Accordion state consistently across pointer and keyboard paths.
	if onToggle == nil {
		return
	}
	if changed {
		onToggle(nodes[index].ID, open)
	}
	for _, peerID := range closedPeers {
		onToggle(peerID, false)
	}
}
