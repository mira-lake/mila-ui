package mila

import "github.com/egoist/mygo/ui"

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
	Entries   []SidebarEntry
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

// Sidebar composes native MyGo sidebar sections and items with a relaxed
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
	item := func(entry SidebarEntry, grouped bool) {
		c.Key(entry.ID)
		row := ui.SidebarItem(c, entry.ID, nil, entry.Label).
			Height(40).Padding(0, 8).FontSize(FontBody)
		start := float32(8)
		if grouped {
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
	var sections func([]SidebarGroup, int)
	sections = func(groups []SidebarGroup, depth int) {
		for _, group := range groups {
			c.Key(group.ID)
			// Pinned MyGo section labels use Theme.FontSize - 1. Scope that
			// theme to the section: its heading is 16, while item sets 14.
			sectionTheme := *t
			sectionTheme.FontSize = 17
			sectionTheme.TextMuted = t.Text
			margin, indent := float32(SpaceSection), float32(0)
			if depth > 0 {
				sectionTheme.FontSize = 16
				margin, indent = 12, 8
			}
			ui.Themed(c, &sectionTheme).FillWidth().MinWidth(0).Shrink(0).PaddingStart(indent).Background(ui.Transparent).Children(func() {
				ui.SidebarSection(c, group.Label, group.Open, func() {
					for _, entry := range group.Entries {
						item(entry, true)
					}
					sections(group.Groups, depth+1)
				}).Gap(SpaceMicro).Margin(margin, 0, 0)
			})
		}
	}
	root := ui.Sidebar(c, selected, func() {
		for _, entry := range o.Items {
			item(entry, false)
		}
		sections(o.Groups, 0)
	}).Label(o.Label).Background(t.Background).MinWidth(0).Padding(20, 12).Gap(SpaceMicro)
	if o.Select != nil {
		root.OnChange(func() { o.Select(*selected) })
	}
	return root
}
