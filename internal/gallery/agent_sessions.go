package gallery

import (
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

func newAgentSessionProjects() []sidebar.SessionProject {
	return []sidebar.SessionProject{
		{ID: "project-workbench", Directory: "/workspace/studio-app", Expanded: true, Sessions: []sidebar.SessionItem{
			{ID: "agent-main", Icon: brands.OpenAI(), Tone: status.SessionAgents, Expanded: true, Children: []sidebar.SessionItem{
				{ID: "agent-design", Icon: brands.Claude(), Tone: status.SessionRunning, Expanded: true, Children: []sidebar.SessionItem{
					{ID: "agent-layout", Icon: brands.OpenAI(), Tone: status.SessionRunning},
					{ID: "agent-keyboard", Icon: brands.Claude(), Tone: status.SessionWaiting},
				}},
				{ID: "agent-runtime", Icon: brands.OpenAI(), Tone: status.SessionRunning},
				{ID: "agent-review", Icon: brands.Claude(), Tone: status.SessionUnread, Unread: true},
				{ID: "agent-docs", Icon: brands.Kimi(), Tone: status.SessionIdle},
			}},
			{ID: "agent-history", Icon: brands.Claude(), Tone: status.SessionIdle, Children: []sidebar.SessionItem{
				{ID: "agent-regression", Icon: brands.OpenAI(), Tone: status.SessionIdle},
			}},
		}},
		{ID: "project-backup", Directory: "/workspace/backup-service", Expanded: true, Sessions: []sidebar.SessionItem{
			{ID: "backup-copy", Icon: brands.OpenAI(), Tone: status.SessionIdle},
		}},
	}
}
