package gallery

import (
	"strings"

	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
)

func (d *navWorkbenchDemo) seedData(locale string) {
	d.Projects = initialWorkbenchProjects(locale)
	d.WorktreeMeta = initialWorkbenchWorktreeMeta()
	d.SessionMeta = initialWorkbenchSessionMeta(locale)
	d.SelectedID = "wb-sess-routing"
}

func initialWorkbenchProjects(locale string) []sidebar.WorkspaceProject {
	return []sidebar.WorkspaceProject{
		{
			ID: "wb-proj-mila", Label: "mila-ui", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wb-wt-mila-main", Branch: "main", Node: "west1", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-audit", Title: navWorkbenchCopy(locale, "SessAudit"),
							ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent, ActiveWorkers: 1,
							Status: status.SessionStatusOptions{Tone: status.SessionIdle, Unread: true},
						},
					},
				},
				{
					ID: "wb-wt-mila-nav", Branch: "feat/session-nav", Node: "desk", Primary: false, Expanded: true, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-routing", Title: navWorkbenchCopy(locale, "SessRouting"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent, ActiveWorkers: 3,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning, Unread: true, QueuePaused: true},
						},
						{
							ID: "wb-sess-cli", Title: navWorkbenchCopy(locale, "SessCLI"),
							ProviderIcon: brands.Claude(), Runtime: status.RuntimeCLI,
							Status: status.SessionStatusOptions{Tone: status.SessionHibernated},
						},
					},
				},
				{
					ID: "wb-wt-mila-clip", Branch: "fix/scroll-clip", Node: "east2", Primary: false, Expanded: false,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-clip", Title: navWorkbenchCopy(locale, "SessClip"),
							ProviderIcon: brands.OpenAI(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionRunning},
						},
					},
				},
				{
					ID: "wb-wt-mila-empty", Branch: "chore/sandbox", Node: "west1", Primary: false, Expanded: false,
				},
			},
		},
		{
			ID: "wb-proj-docs", Label: "docs-site", Expanded: true,
			Worktrees: []sidebar.WorkspaceWorktree{
				{
					ID: "wb-wt-docs-main", Branch: "main", Node: "west1", Primary: true, Expanded: true,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-guide", Title: navWorkbenchCopy(locale, "SessGuide"),
							ProviderIcon: brands.Claude(), Runtime: status.RuntimeAgent,
							Status: status.SessionStatusOptions{Tone: status.SessionIdle},
						},
					},
				},
			},
		},
		{
			ID: "wb-proj-notes", Label: navWorkbenchCopy(locale, "ProjNotes"), Expanded: true,
			Sessions: []sidebar.WorkspaceSession{
				{
					ID: "wb-sess-checklist", Title: navWorkbenchCopy(locale, "SessChecklist"),
					ProviderIcon: brands.Gemini(), Runtime: status.RuntimeAgent,
					Status: status.SessionStatusOptions{Tone: status.SessionWaiting},
				},
			},
		},
	}
}

func initialWorkbenchWorktreeMeta() map[string]*navWorkbenchWorktreeMeta {
	return map[string]*navWorkbenchWorktreeMeta{
		"wb-wt-mila-main": {
			BaseRef: "origin/main", Ahead: 1, HasRemote: true, HasUpstream: true,
			Node: "west1", Path: "/srv/workspaces/mila-ui",
		},
		"wb-wt-mila-nav": {
			BaseRef: "main", Ahead: 3, Behind: 1, DirtyFiles: 4, UnmergedCommits: 3,
			HasRemote: true, HasUpstream: true,
			Node: "desk", Path: "/srv/worktrees/mila-ui/session-nav",
			ActiveShellNames: []string{"zsh"}, PRURL: "PR #142",
		},
		"wb-wt-mila-clip": {
			BaseRef: "main", Ahead: 2, UnmergedCommits: 2, HasRemote: true, HasUpstream: false,
			Node: "east2", Path: "/srv/worktrees/mila-ui/scroll-clip",
		},
		"wb-wt-mila-empty": {
			BaseRef: "main", HasRemote: true, HasUpstream: true,
			Node: "west1", Path: "/srv/worktrees/mila-ui/sandbox",
		},
		"wb-wt-docs-main": {
			BaseRef: "origin/main", HasRemote: true, HasUpstream: true,
			Node: "west1", Path: "/srv/workspaces/docs-site",
		},
	}
}

func navWorkbenchMinutesAgo(locale string, minutes int) string {
	return galleryText(locale, "projectNavWorkbenchActivityMinutesAgo", map[string]any{"count": minutes})
}

func navWorkbenchHoursAgo(locale string, hours int) string {
	return galleryText(locale, "projectNavWorkbenchActivityHoursAgo", map[string]any{"count": hours})
}

func initialWorkbenchSessionMeta(locale string) map[string]*navWorkbenchSessionMeta {
	return map[string]*navWorkbenchSessionMeta{
		"wb-sess-audit": {
			Program: "Gemini", FamilyWorkers: 2,
			Values: map[string]string{
				"node": "west1", "worktree": "main", "git": navHoverGitSummary(locale, 38, 12, 2),
				"model": "Gemini 2.5 Pro", "activity": navWorkbenchMinutesAgo(locale, 6), "context": "34% · 68k / 200k",
			},
			Workers: []sidebar.SessionHoverWorker{
				{ID: "a1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "1m 10s"},
			},
		},
		"wb-sess-routing": {
			Program: "Codex", FamilyWorkers: 12,
			Values: map[string]string{
				"node": "desk", "worktree": "feat/session-nav", "git": navHoverGitSummary(locale, 184, 42, 4),
				"queue": navHoverCopy(locale, "QueuePausedDetail"), "model": "Sol · medium",
				"activity": navHoverCopy(locale, "ActivityActive"), "context": "68% · 136k / 200k",
				"plan": navHoverCopy(locale, "PlanProgress"),
			},
			Workers: []sidebar.SessionHoverWorker{
				{ID: "w1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "2m 14s"},
				{ID: "w2", Title: navHoverCopy(locale, "WorkerTests"), Runtime: status.RuntimeExec, Tone: status.SessionRunning, Detail: "48s"},
				{ID: "w3", Title: navHoverCopy(locale, "WorkerDiff"), Runtime: status.RuntimeAgent, Tone: status.SessionWaiting, Detail: "5m 02s"},
			},
		},
		"wb-sess-cli": {
			Program: "Claude",
			Values: map[string]string{
				"node": "desk", "worktree": "feat/session-nav", "git": navHoverGitSummary(locale, 184, 42, 4),
				"model": "Claude Code", "activity": navWorkbenchMinutesAgo(locale, 24), "context": "19% · 38k / 200k",
			},
		},
		"wb-sess-clip": {
			Program: "Codex",
			Values: map[string]string{
				"node": "east2", "worktree": "fix/scroll-clip", "git": navHoverGitSummary(locale, 24, 8, 1),
				"model": "Sol · high", "activity": navWorkbenchMinutesAgo(locale, 3), "context": "41% · 82k / 200k",
			},
		},
		"wb-sess-guide": {
			Program: "Claude",
			Values: map[string]string{
				"node": "west1", "worktree": "main", "git": navWorkbenchCopy(locale, "HoverCleanTree"),
				"model": "Claude Sonnet", "activity": navWorkbenchHoursAgo(locale, 1), "context": "22% · 44k / 200k",
			},
		},
		"wb-sess-checklist": {
			Program: "Gemini",
			Values: map[string]string{
				"node": "desk", "activity": navWorkbenchMinutesAgo(locale, 4), "model": "Gemini 2.5 Pro",
				"plan": navHoverCopy(locale, "PlanProgress"),
			},
		},
	}
}

func (d *navWorkbenchDemo) relabelBuiltins(locale string) {
	titles := map[string]string{
		"wb-sess-audit":     navWorkbenchCopy(locale, "SessAudit"),
		"wb-sess-routing":   navWorkbenchCopy(locale, "SessRouting"),
		"wb-sess-cli":       navWorkbenchCopy(locale, "SessCLI"),
		"wb-sess-clip":      navWorkbenchCopy(locale, "SessClip"),
		"wb-sess-guide":     navWorkbenchCopy(locale, "SessGuide"),
		"wb-sess-checklist": navWorkbenchCopy(locale, "SessChecklist"),
	}
	for pi := range d.Projects {
		p := &d.Projects[pi]
		if p.ID == "wb-proj-notes" {
			p.Label = navWorkbenchCopy(locale, "ProjNotes")
		}
		for si := range p.Sessions {
			if title, ok := titles[p.Sessions[si].ID]; ok {
				p.Sessions[si].Title = title
			}
		}
		for wi := range p.Worktrees {
			for si := range p.Worktrees[wi].Sessions {
				if title, ok := titles[p.Worktrees[wi].Sessions[si].ID]; ok {
					p.Worktrees[wi].Sessions[si].Title = title
				}
			}
		}
	}
	freshMeta := initialWorkbenchSessionMeta(locale)
	for id, m := range freshMeta {
		if existing := d.SessionMeta[id]; existing != nil {
			existing.Values = m.Values
			existing.Workers = m.Workers
		}
	}
}

func (d *navWorkbenchDemo) ensureWorktreeMeta(wt sidebar.WorkspaceWorktree) *navWorkbenchWorktreeMeta {
	if d.WorktreeMeta == nil {
		d.WorktreeMeta = make(map[string]*navWorkbenchWorktreeMeta)
	}
	if m := d.WorktreeMeta[wt.ID]; m != nil {
		return m
	}
	base := "main"
	if wt.Primary {
		base = "origin/main"
	}
	node := wt.Node
	if node == "" {
		node = "west1"
	}
	m := &navWorkbenchWorktreeMeta{
		BaseRef: base, HasRemote: true, HasUpstream: wt.Primary,
		Node: node, Path: "/srv/worktrees/mila-ui/" + strings.ReplaceAll(wt.Branch, "/", "-"),
	}
	d.WorktreeMeta[wt.ID] = m
	return m
}

func (d *navWorkbenchDemo) ensureSessionMeta(sess sidebar.WorkspaceSession, wt *sidebar.WorkspaceWorktree) *navWorkbenchSessionMeta {
	if d.SessionMeta == nil {
		d.SessionMeta = make(map[string]*navWorkbenchSessionMeta)
	}
	if m := d.SessionMeta[sess.ID]; m != nil {
		return m
	}
	node := "west1"
	if wt != nil && wt.Node != "" {
		node = wt.Node
	}
	vals := map[string]string{"node": node}
	if wt != nil && wt.Branch != "" {
		vals["worktree"] = wt.Branch
	}
	m := &navWorkbenchSessionMeta{Program: "Codex", Values: vals}
	d.SessionMeta[sess.ID] = m
	return m
}
