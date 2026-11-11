package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// NavigationNode is caller-owned data for one destination or branch. IDs are
// nonempty and unique across the tree. A nil Children is a destination; a nonnil
// slice is a branch, including an empty project. Keep the slice and Expanded
// with the original window; do not recreate its open state in each view.
// Badge and Status are supplied facts, not inferred counts or task outcomes.
type NavigationNode struct {
	ID, Label, Badge, Status   string
	Icon                       *ui.SVG
	Disabled, Danger, Expanded bool
	Children                   []NavigationNode
}

// NavigationMenuOptions separates destinations, disclosure and object actions.
// OnSelect requests the original destination ID; focus alone never selects.
// Accordion closes only siblings when a user opens a branch. It does not rewrite
// host-supplied initial open states or collapse independent nested branches.
// Slots build immediate UI only. Trailing can attach the existing Menu or
// ContextMenu to the supplied current-build row, keyed to its original ID.
type NavigationMenuOptions struct {
	Label, SelectedID   string
	Disabled, Accordion bool
	OnSelect            func(string)
	Header, Footer      func(*ui.Context)
	Trailing            func(*ui.Context, string, ui.Element)
}

// NavigationMenu composes a native TreeBase with a bounded native scroll pane.
// Header and Footer remain outside the scroller. Set the returned pane's height
// (or grow it within a bounded parent). Rows retain full-width backgrounds while
// content indents. Native arrows move focus/disclose; Enter/Space activate.
// It builds visible expanded rows, not a virtual history or a router.
func NavigationMenu(c *ui.Context, nodes []NavigationNode, o NavigationMenuOptions) ui.Element {
	t := c.Theme()
	return ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceMicro).Disabled(o.Disabled).Children(func() {
		if o.Header != nil {
			c.Key("header")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Header(c) })
		}
		c.Key("scroll")
		ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Children(func() {
			tree := ui.TreeBase(c)
			tree.Root.Label(o.Label).FillWidth().MinWidth(0).Gap(SpaceMicro).Children(func() {
				var build func([]NavigationNode)
				build = func(siblings []NavigationNode) {
					for i := range siblings {
						n := &siblings[i]
						branch := n.Children != nil
						before := n.Expanded
						var open *bool
						if branch {
							open = &n.Expanded
						}
						c.Key(n.ID)
						part := tree.Item(open)
						if branch && !before && n.Expanded && o.Accordion {
							closeNavigationPeers(siblings, n.ID)
						}
						selected := !branch && n.ID == o.SelectedID
						row := StyleNavigationRow(c, part.Row, part.Depth(), selected).Disabled(n.Disabled)
						label := n.Label
						if n.Badge != "" {
							label += " · " + n.Badge
						}
						if n.Status != "" {
							label += " · " + n.Status
						}
						row.Label(label).Tooltip(n.Label)
						if n.Danger {
							row.TextColor(t.Danger)
						}
						row.OnClick(func() {
							if branch {
								n.Expanded = !n.Expanded
								if n.Expanded && o.Accordion {
									closeNavigationPeers(siblings, n.ID)
								}
							} else if n.ID != o.SelectedID && o.OnSelect != nil {
								o.OnSelect(n.ID)
							}
						})
						row.Children(func() {
							ui.Box(c).Size(14, 14).Shrink(0).AccessHidden(true).Children(func() {
								if branch {
									glyph := icons.ChevronRight()
									if c.Direction() == ui.RightToLeft {
										glyph = icons.ChevronLeft()
									}
									if n.Expanded {
										glyph = icons.ChevronDown()
									}
									ui.Icon(c, glyph).Size(14, 14).TextColor(t.TextMuted)
								}
							})
							if n.Icon != nil {
								ui.Icon(c, n.Icon).Size(IconDefault, IconDefault).Shrink(0).AccessHidden(true)
							}
							ui.Text(c, n.Label).Grow(1).MinWidth(0).SingleLine()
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
						part.Group(func() { build(n.Children) }).Gap(SpaceMicro).Disabled(n.Disabled)
					}
				}
				build(nodes)
			})
		})
		if o.Footer != nil {
			c.Key("footer")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() { o.Footer(c) })
		}
	})
}

func closeNavigationPeers(nodes []NavigationNode, id string) {
	for i := range nodes {
		if nodes[i].ID != id {
			nodes[i].Expanded = false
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
