package gallery

import (
	"strings"

	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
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
							ProviderIcon: brands.Gemini(), Runtime: session.RuntimeAgent, ActiveWorkers: 1,
							Status: sidebar.SessionStatus{Tone: session.Idle, Unread: true},
						},
					},
				},
				{
					ID: "wb-wt-mila-nav", Branch: "feat/session-nav", Node: "desk", Primary: false, Expanded: true, ActiveShells: 1,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-routing", Title: navWorkbenchCopy(locale, "SessRouting"),
							ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent, ActiveWorkers: 3,
							Status: sidebar.SessionStatus{Tone: session.Running, Unread: true, QueuePaused: true},
						},
						{
							ID: "wb-sess-cli", Title: navWorkbenchCopy(locale, "SessCLI"),
							ProviderIcon: brands.Claude(), Runtime: session.RuntimeCLI,
							Status: sidebar.SessionStatus{Tone: session.Hibernated},
						},
					},
				},
				{
					ID: "wb-wt-mila-clip", Branch: "fix/scroll-clip", Node: "east2", Primary: false, Expanded: false,
					Sessions: []sidebar.WorkspaceSession{
						{
							ID: "wb-sess-clip", Title: navWorkbenchCopy(locale, "SessClip"),
							ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: session.Running},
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
							ProviderIcon: brands.Claude(), Runtime: session.RuntimeAgent,
							Status: sidebar.SessionStatus{Tone: session.Idle},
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
					ProviderIcon: brands.Gemini(), Runtime: session.RuntimeAgent,
					Status: sidebar.SessionStatus{Tone: session.Waiting},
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

func initialWorkbenchSessionMeta(locale string) map[string]*navWorkbenchSessionMeta {
	return map[string]*navWorkbenchSessionMeta{
		"wb-sess-audit": {
			Program: "Gemini", FamilyWorkers: 2,
			Values: map[string]string{
				"node": "west1", "worktree": "main", "git": "+38 / -12 · 2 files",
				"model": "Gemini 2.5 Pro", "activity": "6m ago", "context": "34% · 68k / 200k",
			},
			Workers: []sidebar.SessionHoverWorker{
				{ID: "a1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: session.RuntimeExec, Tone: session.Running, Detail: "1m 10s"},
			},
		},
		"wb-sess-routing": {
			Program: "Codex", FamilyWorkers: 12,
			Values: map[string]string{
				"node": "desk", "worktree": "feat/session-nav", "git": "+184 / -42 · 4 files",
				"queue": navHoverCopy(locale, "QueuePausedDetail"), "model": "Sol · medium",
				"activity": navHoverCopy(locale, "ActivityActive"), "context": "68% · 136k / 200k",
				"plan": navHoverCopy(locale, "PlanProgress"),
			},
			Workers: []sidebar.SessionHoverWorker{
				{ID: "w1", Title: navHoverCopy(locale, "WorkerReview"), Runtime: session.RuntimeExec, Tone: session.Running, Detail: "2m 14s"},
				{ID: "w2", Title: navHoverCopy(locale, "WorkerTests"), Runtime: session.RuntimeExec, Tone: session.Running, Detail: "48s"},
				{ID: "w3", Title: navHoverCopy(locale, "WorkerDiff"), Runtime: session.RuntimeAgent, Tone: session.Waiting, Detail: "5m 02s"},
			},
		},
		"wb-sess-cli": {
			Program: "Claude",
			Values: map[string]string{
				"node": "desk", "worktree": "feat/session-nav", "git": "+184 / -42 · 4 files",
				"model": "Claude Code", "activity": "24m ago", "context": "19% · 38k / 200k",
			},
		},
		"wb-sess-clip": {
			Program: "Codex",
			Values: map[string]string{
				"node": "east2", "worktree": "fix/scroll-clip", "git": "+24 / -8 · 1 file",
				"model": "Sol · high", "activity": "3m ago", "context": "41% · 82k / 200k",
			},
		},
		"wb-sess-guide": {
			Program: "Claude",
			Values: map[string]string{
				"node": "west1", "worktree": "main", "git": navWorkbenchCopy(locale, "HoverCleanTree"),
				"model": "Claude Sonnet", "activity": "1h ago", "context": "22% · 44k / 200k",
			},
		},
		"wb-sess-checklist": {
			Program: "Gemini",
			Values: map[string]string{
				"node": "desk", "activity": "4m ago", "model": "Gemini 2.5 Pro",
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
	program := "Codex"
	switch sess.ProviderIcon {
	case brands.Claude():
		program = "Claude"
	case brands.Gemini():
		program = "Gemini"
	}
	m := &navWorkbenchSessionMeta{Program: program, Values: vals}
	d.SessionMeta[sess.ID] = m
	return m
}
