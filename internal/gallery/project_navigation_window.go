package gallery

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

// Project nodes retain the complete list; only this presentation is limited.
// The selected conversation consumes one of the same five visible seats.
func (d *projectNavigationForm) projectNavigationWindow(c *ui.Context) ([]sidebar.SidebarNode, map[string]badge.BadgeOptions) {
	display := slices.Clone(d.Nodes)
	moreBadges := make(map[string]badge.BadgeOptions)
	for i := range display {
		project := &display[i]
		projectID := project.ID
		if project.Open == nil {
			project.Open = &d.Nodes[i].Expanded
		}
		project.Icon = icons.Folder()
		if *project.Open {
			project.Icon = icons.FolderOpen()
		}
		all := d.ShowAll[projectID]
		children := project.Children
		count := len(children)
		if !all && count > 5 {
			count = 5
		}
		project.Children = slices.Clone(children[:count])
		if len(children) <= 5 {
			continue
		}
		label, icon := projectNavigationText(c.Locale(), "less"), icons.ChevronUp()
		if !all {
			for _, n := range children[5:] {
				if n.ID == d.Selected {
					project.Children[4] = n
					break
				}
			}
			label = galleryText(c.Locale(), "projectNavigationmore", map[string]any{"count": len(children) - 5})
			icon = icons.ChevronDown()
		}
		unread := 0
		if !all {
			for _, n := range children {
				if slices.ContainsFunc(project.Children, func(shown sidebar.SidebarNode) bool { return shown.ID == n.ID }) {
					continue
				}
				observation := d.Observations[n.ID]
				if status.SessionHasUnread(observation.Tone, observation.Unread) {
					unread++
				}
			}
		}
		more := sidebar.SidebarNode{ID: "project-more:" + projectID, Label: label, Icon: icon,
			OnActivate: func() { d.ShowAll[projectID] = !d.ShowAll[projectID] },
		}
		if unread > 0 {
			moreBadges[more.ID] = badge.BadgeOptions{Size: badge.BadgeSmall, Count: unread, Color: status.SessionUnreadColor(c.Theme()), Label: label + " · " + galleryText(c.Locale(), "projectNavigationhiddenUnread", map[string]any{"count": unread})}
		}
		project.Children = append(project.Children, more)
	}
	return display, moreBadges
}
