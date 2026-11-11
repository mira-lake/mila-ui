package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// SidebarNode is caller-owned data for one destination, collapsible tree branch
// or section heading. IDs must be nonempty and unique across the sidebar.
//
// A nil Children slice defines a selectable destination leaf. A non-nil Children
// slice (including an empty slice) defines a branch or section heading.
//
// Disclosure state belongs to the caller:
//   - If Fixed is true, a branch stays open and cannot be collapsed.
//   - Otherwise, if Open is non-nil, disclosure reads and mutates *Open (useful
//     when projecting filtered views over separate saved disclosure flags).
//   - Otherwise, disclosure reads and mutates Expanded on the retained slice.
//
// Section styles a branch as a weighted section heading with group breathing
// room and a trailing disclosure chevron; non-section branches render as tree
// folders with a leading directional chevron. Badge and Status are host-supplied
// facts, never inferred counts or task outcomes.
type SidebarNode struct {
	ID, Label, Badge, Status string
	Icon                     *ui.SVG
	Section, Fixed           bool
	Disabled, Danger         bool
	Expanded                 bool
	Open                     *bool
	Children                 []SidebarNode
}

// SidebarOptions separates destinations, disclosure and object actions.
//
// SelectedID highlights the active leaf destination; OnSelect requests navigation
// to a leaf's original ID. By default, moving keyboard focus across tree items
// does not navigate, and Enter, Space or pointer click activates a leaf. Setting
// SelectOnFocus also selects enabled leaves when keyboard focus moves within the
// tree (as in catalog or mailbox sidebars).
//
// Accordion closes sibling collapsible branches when a user opens a branch. It
// does not rewrite host-supplied initial open states or collapse nested branches.
//
// Header and Footer build fixed regions outside the bounded middle scroller.
// Scroll optionally tracks the middle scroller's position. Slots build immediate
// UI only; Trailing can attach Menu or ObjectMenu to the current-build row,
// keyed to its original ID.
type SidebarOptions struct {
	Label, SelectedID   string
	Disabled, Accordion bool
	SelectOnFocus       bool
	Scroll              *ui.ScrollState
	OnSelect            func(string)
	Header, Footer      func(*ui.Context)
	Trailing            func(*ui.Context, string, ui.Element)
}

func initSidebarFocusID() string { return "" }

// Sidebar composes one native TreeBase inside a bounded native scroll pane,
// keeping optional Header and Footer slots outside the scroller. Set the
// returned pane's height (or grow it within a bounded parent). Rows retain
// full-width hit and highlight backgrounds while content indents progressively.
// The entire tree is a single Tab stop.
func Sidebar(c *ui.Context, nodes []SidebarNode, o SidebarOptions) ui.Element {
	t := c.Theme()
	hasTreeBranches, hasSections, hasLeafIcons := false, false, false
	var scan func([]SidebarNode)
	scan = func(items []SidebarNode) {
		for i := range items {
			n := &items[i]
			if n.Children != nil {
				if n.Section {
					hasSections = true
				} else {
					hasTreeBranches = true
				}
				scan(n.Children)
			} else if n.Icon != nil {
				hasLeafIcons = true
			}
		}
	}
	scan(nodes)

	var pendingSelect string
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceMicro).Disabled(o.Disabled)
	root.Children(func() {
		if o.Header != nil {
			c.Key("header")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Header(c) })
		}
		c.Key("scroll")
		scroller := ui.Scroll(c).FillWidth().Grow(1).MinHeight(0)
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

			tree.Root.Label(o.Label).FillWidth().MinWidth(0).Gap(SpaceMicro).Children(func() {
				var build func([]SidebarNode, int, float32, bool)
				build = func(siblings []SidebarNode, depth int, textIndent float32, parentDisabled bool) {
					for i := range siblings {
						n := &siblings[i]
						branch := n.Children != nil
						collapsible := branch && !n.Fixed
						rowDisabled := parentDisabled || n.Disabled
						above := rowCount > 0
						rowCount++

						var open *bool
						before := false
						if collapsible {
							open = n.Open
							if open == nil {
								open = &n.Expanded
							}
							before = *open
						}

						c.Key(n.ID)
						part := tree.Item(open)
						if collapsible && !before && *open && o.Accordion {
							closeSidebarPeers(siblings, n.ID)
						}

						selected := !branch && n.ID == o.SelectedID
						row := StyleNavigationRow(c, part.Row, depth, selected).Level(depth + 1).Disabled(n.Disabled)
						if n.Fixed {
							// Fixed section headings are non-interactive structural rows.
							row.Background(ui.Transparent)
						}

						sectionIndent := textIndent
						childIndent := textIndent
						if branch && n.Section {
							if above {
								margin := float32(SpaceSection)
								if depth > 0 {
									margin = 12
								}
								row.Margin(margin, 0, 0)
							}
							if depth > 0 {
								sectionIndent = textIndent + 8
							}
							row.PaddingStart(8 + sectionIndent)
							childIndent = sectionIndent
							if n.Icon != nil {
								childIndent += IconDefault + 8
							}
						} else if !hasTreeBranches && hasSections {
							start := float32(8)
							if depth > 0 {
								start = 8 + textIndent + 8
							}
							row.PaddingStart(start)
						}

						if n.Badge != "" || n.Status != "" {
							label := n.Label
							if n.Badge != "" {
								label += " · " + n.Badge
							}
							if n.Status != "" {
								label += " · " + n.Status
							}
							row.Label(label)
						}
						row.Tooltip(n.Label)

						leafMuted := !branch && hasSections && !hasTreeBranches && !selected && !n.Danger
						if n.Danger {
							row.TextColor(t.Danger)
						} else if leafMuted {
							row.TextColor(t.TextMuted)
						}

						if collapsible || !branch {
							row.OnClick(func() {
								if collapsible {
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
							focusedLeaf = !branch
							focusedDisabled = rowDisabled
						}

						row.Children(func() {
							if branch && n.Section {
								if n.Icon != nil {
									ui.Icon(c, n.Icon).Size(IconDefault, IconDefault).Shrink(0).TextColor(t.TextMuted).AccessHidden(true)
								}
								fontSize := float32(16)
								if depth > 0 {
									fontSize = 15
								}
								textColor := t.Text
								if n.Danger {
									textColor = t.Danger
								}
								ui.Text(c, n.Label).FontSize(fontSize).FontWeight(600).TextColor(textColor).Grow(1).MinWidth(0).SingleLine()
								if n.Badge != "" {
									ui.Text(c, n.Badge).FontSize(FontCaption).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
								}
								if n.Status != "" {
									ui.Text(c, n.Status).FontSize(FontCaption).TextColor(t.TextMuted).Shrink(0).SingleLine().AccessHidden(true)
								}
								if o.Trailing != nil {
									o.Trailing(c, n.ID, row)
								}
								if collapsible {
									target := float32(0)
									if *open {
										target = 1
									}
									progress := row.AnimateTo("sidebar-disclosure", target, ui.Smooth)
									angle := -90 * (1 - progress)
									if c.Direction() == ui.RightToLeft {
										angle = -angle
									}
									arrow := ui.Icon(c, icons.ChevronDown()).Size(12, 12).Shrink(0).Rotate(angle).TextColor(t.TextMuted).AccessHidden(true)
									if !row.Hovered() && !row.FocusVisible() {
										arrow.Opacity(0)
									}
								}
								return
							}

							if hasTreeBranches {
								ui.Box(c).Size(14, 14).Shrink(0).AccessHidden(true).Children(func() {
									if collapsible {
										glyph := icons.ChevronRight()
										if c.Direction() == ui.RightToLeft {
											glyph = icons.ChevronLeft()
										}
										if *open {
											glyph = icons.ChevronDown()
										}
										ui.Icon(c, glyph).Size(14, 14).TextColor(t.TextMuted)
									}
								})
								if n.Icon != nil {
									ui.Icon(c, n.Icon).Size(IconDefault, IconDefault).Shrink(0).AccessHidden(true)
								}
							} else if hasLeafIcons {
								iconColor := t.TextMuted
								if selected {
									iconColor = emphasisColor(c, t.Accent)
								} else if n.Danger {
									iconColor = t.Danger
								}
								ui.Box(c).Size(IconDefault, IconDefault).Shrink(0).AccessHidden(true).Children(func() {
									if n.Icon != nil {
										ui.Icon(c, n.Icon).Size(IconDefault, IconDefault).TextColor(iconColor)
									}
								})
							} else if n.Icon != nil {
								ui.Icon(c, n.Icon).Size(IconDefault, IconDefault).Shrink(0).AccessHidden(true)
							}

							ui.Text(c, n.Label).FontSize(FontBody).Grow(1).MinWidth(0).SingleLine()
							if n.Badge != "" {
								ui.Text(c, n.Badge).FontSize(FontCaption).TextColor(t.TextMuted).Shrink(0).AccessHidden(true)
							}
							if n.Status != "" {
								ui.Text(c, n.Status).FontSize(FontCaption).TextColor(t.TextMuted).Shrink(0).SingleLine().AccessHidden(true)
							}
							if o.Trailing != nil {
								o.Trailing(c, n.ID, row)
							}
						})

						if collapsible {
							part.Group(func() { build(n.Children, depth+1, childIndent, rowDisabled) }).Gap(SpaceMicro).Disabled(n.Disabled)
						} else if branch && n.Fixed && len(n.Children) > 0 {
							c.Key(n.ID + ":fixed")
							ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Gap(SpaceMicro).Disabled(n.Disabled).Children(func() {
								build(n.Children, depth+1, childIndent, rowDisabled)
							})
						}
					}
				}
				build(nodes, 0, 0, o.Disabled)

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
		if peer.Open != nil {
			*peer.Open = false
		} else {
			peer.Expanded = false
		}
	}
}

// StyleNavigationRow gives sidebar destinations and richer native tree rows the
// same 40-DIP rhythm and quiet selection. Apply before adding row content.
func StyleNavigationRow(c *ui.Context, row ui.Element, depth int, selected bool) ui.Element {
	t := c.Theme()
	row.FillWidth().MinWidth(0).Height(40).Shrink(0).AlignItems(ui.Center).Padding(0, 8).PaddingStart(8 + 16*float32(depth)).Gap(8).Radius(t.Radius).Selected(selected)
	if selected {
		row.Background(t.Accent.Alpha(.14)).TextColor(emphasisColor(c, t.Accent))
	} else if row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	if row.FocusVisible() {
		row.DrawOver(func(p *ui.Painter, r ui.Rect) { p.Stroke(r, t.Focus, t.Radius, 1) })
	}
	return row
}
