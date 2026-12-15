package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

type projectMoreBadge struct {
	label string
	count int
	color style.Color
}

func cloneSidebarNodes(nodes []sidebar.SidebarNode) []sidebar.SidebarNode {
	if nodes == nil {
		return nil
	}
	out := make([]sidebar.SidebarNode, len(nodes))
	copy(out, nodes)
	return out
}

func sidebarNodesContainID(nodes []sidebar.SidebarNode, id string) bool {
	for _, n := range nodes {
		if n.ID == id {
			return true
		}
	}
	return false
}

// Project nodes retain the complete list; only this presentation is limited.
// The selected conversation consumes one of the same five visible seats.
func (d *projectNavigationForm) projectNavigationWindow(locale string, unreadColor style.Color) ([]sidebar.SidebarNode, map[string]projectMoreBadge) {
	display := cloneSidebarNodes(d.Nodes)
	moreBadges := make(map[string]projectMoreBadge)
	for i := range display {
		project := &display[i]
		projectID := project.ID
		if project.Open == nil {
			project.Open = &d.Nodes[i].Expanded
		}
		project.Icon = sidebarFolderIcon(*project.Open)
		all := d.ShowAll[projectID]
		children := project.Children
		count := len(children)
		if !all && count > 5 {
			count = 5
		}
		project.Children = cloneSidebarNodes(children[:count])
		if len(children) <= 5 {
			continue
		}
		label, icon := projectNavigationText(locale, "less"), icons.ChevronUp()
		if !all {
			for _, n := range children[5:] {
				if n.ID == d.Selected {
					project.Children[4] = n
					break
				}
			}
			label = galleryText(locale, "projectNavigationmore", map[string]any{"count": len(children) - 5})
			icon = icons.ChevronDown()
		}
		unread := 0
		if !all {
			for _, n := range children {
				if sidebarNodesContainID(project.Children, n.ID) {
					continue
				}
				observation := d.Observations[n.ID]
				if status.SessionHasUnread(observation.Tone, observation.Unread) {
					unread++
				}
			}
		}
		more := sidebar.SidebarNode{ID: "project-more:" + projectID, Label: label, Icon: icon,
			OnActivate: func() { d.ShowAll[projectID] = !d.ShowAll[projectID]; d.changed.Notify() },
		}
		moreBadges[more.ID] = projectMoreBadge{label: label}
		if unread > 0 {
			moreBadges[more.ID] = projectMoreBadge{count: unread, color: unreadColor, label: label + " · " + galleryText(locale, "projectNavigationhiddenUnread", map[string]any{"count": unread})}
		}
		project.Children = append(project.Children, more)
	}
	return display, moreBadges
}
