package mila

import "github.com/egoist/mygo/ui"

// SidebarEntry is a navigation destination with a stable caller-owned identity.
type SidebarEntry struct {
	ID, Label string
	Icon      *ui.SVG
}

// SidebarGroup owns no state. Open belongs to the caller; nil keeps it open.
type SidebarGroup struct {
	ID, Label string
	Open      *bool
	Entries   []SidebarEntry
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

// Sidebar composes native MyGo sidebar sections and items. MyGo owns scrolling,
// selection, pointer/keyboard focus and disclosure arrows. The returned element
// accepts the caller's width, height and scroll tracking; do not retain it.
func Sidebar(c *ui.Context, selected *string, o SidebarOptions) ui.Element {
	item := func(entry SidebarEntry) {
		c.Key(entry.ID)
		ui.SidebarItem(c, entry.ID, entry.Icon, entry.Label)
	}
	root := ui.Sidebar(c, selected, func() {
		for _, entry := range o.Items {
			item(entry)
		}
		for _, group := range o.Groups {
			c.Key(group.ID)
			ui.SidebarSection(c, group.Label, group.Open, func() {
				for _, entry := range group.Entries {
					item(entry)
				}
			})
		}
	}).Label(o.Label).Background(c.Theme().Background).MinWidth(0)
	if o.Select != nil {
		root.OnChange(func() { o.Select(*selected) })
	}
	return root
}
