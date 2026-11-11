package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/icons"
)

// SidebarEntry is a navigation destination with a stable caller-owned identity.
// Icon is optional and decorative; Label remains the accessible name.
type SidebarEntry struct {
	ID, Label string
	Icon      *ui.SVG
}

// SidebarGroup owns no state. Open belongs to the caller; nil keeps it open.
type SidebarGroup struct {
	ID, Label string
	Open      *bool
	// Icon decorates this heading only; it does not add icons to its leaves.
	Icon    *ui.SVG
	Entries []SidebarEntry
	// Groups nests further nonselectable sections below this group's entries.
	// Keep group IDs stable and sibling IDs unique. The host owns every Open.
	Groups []SidebarGroup
}

// SidebarOptions separates navigation data from the host's routing action.
// Entry IDs must be unique across Items and Groups. Select runs only on a new
// native choice; rendering, expanding a group and choosing the same item do not
// dispatch it. The caller keeps selected and each group's Open value alive.
type SidebarOptions struct {
	Label  string
	Items  []SidebarEntry
	Groups []SidebarGroup
	Select func(string)
}

// Sidebar composes native MyGo disclosure rows and sidebar items with a relaxed
// navigation rhythm. MyGo owns scrolling, selection, pointer/keyboard focus and
// disclosure arrows. If any entry has an icon, all entries reserve its column.
// The returned element accepts the caller's width, height and scroll tracking;
// do not retain it.
func Sidebar(c *ui.Context, selected *string, o SidebarOptions) ui.Element {
	t := c.Theme()
	icons := false
	for _, entry := range o.Items {
		icons = icons || entry.Icon != nil
	}
	var scanIcons func([]SidebarGroup)
	scanIcons = func(groups []SidebarGroup) {
		for _, group := range groups {
			for _, entry := range group.Entries {
				icons = icons || entry.Icon != nil
			}
			scanIcons(group.Groups)
		}
	}
	scanIcons(o.Groups)
	item := func(entry SidebarEntry, level int, indent float32) {
		c.Key(entry.ID)
		row := StyleNavigationRow(c, ui.SidebarItem(c, entry.ID, nil, entry.Label), 0, *selected == entry.ID).
			FontSize(FontBody).Level(level).Tooltip(entry.Label)
		start := indent + 8
		if level > 1 {
			start += 8
		}
		color := t.TextMuted
		if *selected == entry.ID {
			color = t.Accent
			if t.Dark {
				color = t.Focus
			}
			row.Background(t.Accent.Alpha(.14)).TextColor(color)
		}
		if icons {
			row.PaddingStart(start + IconDefault + 10)
		} else {
			row.PaddingStart(start)
		}
		if entry.Icon != nil {
			// Paint only the decorative glyph; native SidebarItem retains its
			// hit region, accessible name and keyboard focus-ring renderer.
			rtl := c.Direction() == ui.RightToLeft
			row.Draw(func(p *ui.Painter, r ui.Rect) {
				x := r.X + start
				if rtl {
					x = r.X + r.W - start - IconDefault
				}
				p.Icon(entry.Icon, ui.Rect{X: x, Y: r.Y + (r.H-IconDefault)/2, W: IconDefault, H: IconDefault}, color)
			})
		}
	}
	var sections func([]SidebarGroup, int, float32)
	sections = func(groups []SidebarGroup, depth int, ancestorIndent float32) {
		for _, group := range groups {
			c.Key(group.ID)
			// Scope heading typography to the section: top-level text is 16,
			// nested text is 15, while item sets 14.
			sectionTheme := *t
			sectionTheme.FontSize = 17
			sectionTheme.TextMuted = t.Text
			margin, indent := float32(SpaceSection), ancestorIndent
			if depth > 0 {
				sectionTheme.FontSize = 16
				margin, indent = 12, indent+8
			}
			ui.Themed(c, &sectionTheme).FillWidth().MinWidth(0).Shrink(0).Background(ui.Transparent).Children(func() {
				bodyIndent := indent
				if group.Icon != nil {
					bodyIndent += IconDefault + 8
				}
				body := func() {
					for _, entry := range group.Entries {
						item(entry, depth+2, bodyIndent)
					}
					sections(group.Groups, depth+1, bodyIndent)
				}
				sidebarSection(c, group, depth, margin, indent, body)
			})
		}
	}
	root := ui.Sidebar(c, selected, func() {
		for _, entry := range o.Items {
			item(entry, 1, 0)
		}
		sections(o.Groups, 0, 0)
	}).Label(o.Label).Background(t.Background).MinWidth(0).Padding(20, 12).Gap(SpaceMicro)
	if o.Select != nil {
		root.OnChange(func() { o.Select(*selected) })
	}
	return root
}

// Native disclosure owns input and binding; this only composes heading content.
// The trigger is not an additional Tab stop in the sidebar's native list.
func sidebarSection(c *ui.Context, group SidebarGroup, depth int, margin, indent float32, body func()) {
	t := c.Theme()
	disclosure := ui.TreeBase(c)
	disclosure.Root.Role(ui.RoleNone).TabStop(false).FocusGroup(0).FillWidth().MinWidth(0).Gap(SpaceMicro).Margin(margin, 0, 0).Children(func() {
		var header ui.Element
		progress := float32(1)
		if group.Open != nil {
			// TreeItem owns expandable metadata and native AccessExpand/Collapse;
			// setting Expanded on CollapsibleBase alone does not provide either.
			p := disclosure.Item(group.Open)
			header = p.Row.TabStop(false)
			header.OnClick(func() { *group.Open = !*group.Open })
			target := float32(0)
			if *group.Open {
				target = 1
			}
			progress = header.AnimateTo("sidebar-disclosure", target, ui.Smooth)
		} else {
			header = ui.Row(c)
		}
		header.FillWidth().MinWidth(0).Height(40).Shrink(0).AlignItems(ui.Center).Padding(0, 8).PaddingStart(8 + indent).Gap(8).
			Radius(t.Radius).Role(ui.RoleTreeItem).Level(depth + 1).Tooltip(group.Label)
		if header.Hovered() && group.Open != nil {
			header.Background(t.SurfaceHover)
		}
		header.Children(func() {
			if group.Icon != nil {
				ui.Icon(c, group.Icon).Size(IconDefault, IconDefault).TextColor(t.TextMuted).AccessHidden(true)
			}
			ui.Text(c, group.Label).FontSize(t.FontSize - 1).FontWeight(600).TextColor(t.Text).Grow(1).MinWidth(0).SingleLine()
			if group.Open != nil {
				angle := -90 * (1 - progress)
				if c.Direction() == ui.RightToLeft {
					angle = -angle
				}
				arrow := ui.Icon(c, icons.ChevronDown()).Size(12, 12).Rotate(angle).TextColor(t.TextMuted).AccessHidden(true)
				if !header.Hovered() {
					arrow.Opacity(0)
				}
			}
		})
		if group.Open == nil || *group.Open {
			ui.Column(c).FillWidth().MinWidth(0).Gap(SpaceMicro).Children(body)
		}
	})
}
