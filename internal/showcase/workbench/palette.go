package workbench

import (
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/sidebar"
)

const (
	wbScopeAll       = ""
	wbScopeSessions  = "sessions"
	wbScopeActions   = "actions"
	wbScopeWorktrees = "worktrees"
)

func (s *State) openCommandPalette() {
	s.palette.Query = ""
	s.palette.Scope = wbScopeAll
	s.palette.Open = true
}

func (s *State) renderCommandPalette(c *ui.Context, locale string) {
	var items []commandpalette.Item
	if s.palette.Open {
		items = s.buildPaletteItems(locale)
	}
	scopes := []commandpalette.Scope{
		{ID: wbScopeAll, Label: wbText(locale, "全部", "All")},
		{ID: wbScopeSessions, Label: wbText(locale, "会话", "Sessions")},
		{ID: wbScopeActions, Label: wbText(locale, "操作", "Actions")},
		{ID: wbScopeWorktrees, Label: wbText(locale, "Worktree", "Worktrees")},
	}
	c.Key("wb-command-palette")
	commandpalette.Palette(c, &s.palette, items, commandpalette.Options{
		Title:       wbText(locale, "搜索工作台", "Search workspace"),
		Placeholder: wbText(locale, "搜索会话、操作或 Worktree…", "Search sessions, actions, or Worktrees…"),
		Scopes:      scopes,
		OnChoose: func(id string) {
			s.handlePaletteChoice(locale, id)
		},
	})
}

func (s *State) buildPaletteItems(locale string) []commandpalette.Item {
	grpActions := wbText(locale, "快捷操作", "Actions")
	grpSessions := wbText(locale, "会话", "Sessions")
	grpWorktrees := wbText(locale, "Worktree", "Worktrees")

	items := []commandpalette.Item{
		{
			ID: "act:new-session", Label: wbText(locale, "新会话", "New session"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.SquarePen(),
			Shortcut: []string{"Ctrl", "N"}, Keywords: "new session chat create",
		},
		{
			ID: "act:new-project", Label: wbText(locale, "新建项目", "New project"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.FolderPlus(),
			Keywords: "new project folder workspace",
		},
		{
			ID: "act:manage-projects", Label: wbText(locale, "管理项目", "Manage projects"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.FolderGit2(),
			Keywords: "manage projects repositories folders nodes",
		},
		{
			ID: "act:toggle-attention", Label: wbText(locale, "切换待关注视图", "Toggle Priority view"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.Bell(),
			Keywords: "priority attention unread bell",
		},
		{
			ID: "act:open-archived", Label: wbText(locale, "查看已归档会话", "View archived sessions"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.Archive(),
			Keywords: "archived sessions restore history",
		},
		{
			ID: "act:toggle-nav", Label: wbText(locale, "切换左侧栏", "Toggle left sidebar"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.PanelLeft(),
			Shortcut: []string{"Ctrl", "B"}, Keywords: "sidebar navigation toggle",
		},
		{
			ID: "act:toggle-tool", Label: wbText(locale, "切换右侧面板", "Toggle right panel"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.PanelRight(),
			Shortcut: []string{"Ctrl", "J"}, Keywords: "panel inspector tool toggle",
		},
		{
			ID: "act:toggle-env-footer", Label: wbText(locale, "显示/隐藏底部环境条", "Show/Hide bottom environment bar"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.Terminal(),
			Keywords: "environment footer bar status node branch hide show toggle",
		},
		{
			ID: "act:open-settings", Label: wbText(locale, "打开设置", "Open settings"),
			Group: grpActions, Scope: wbScopeActions, Icon: icons.Settings(),
			Shortcut: []string{"Ctrl", ","}, Keywords: "settings preferences appearance interface keybindings",
		},
	}

	// Sessions across all projects and worktrees.
	for _, proj := range s.nav.projects {
		for _, wt := range proj.Worktrees {
			for _, sess := range wt.Sessions {
				if sess.Exiting {
					continue
				}
				icon := sess.ProviderIcon
				if icon == nil {
					icon = icons.MessageSquare()
				}
				meta := proj.Label
				if !wt.Primary && wt.Branch != "" {
					meta = proj.Label + " · " + wt.Branch
				}
				items = append(items, commandpalette.Item{
					ID:       "sess:" + sess.ID,
					Label:    sess.Title,
					Group:    grpSessions,
					Scope:    wbScopeSessions,
					Icon:     icon,
					Meta:     meta,
					Keywords: proj.Label + " " + wt.Branch + " " + wt.Node,
				})
			}
		}
		for _, sess := range proj.Sessions {
			if sess.Exiting {
				continue
			}
			icon := sess.ProviderIcon
			if icon == nil {
				icon = icons.MessageSquare()
			}
			items = append(items, commandpalette.Item{
				ID:       "sess:" + sess.ID,
				Label:    sess.Title,
				Group:    grpSessions,
				Scope:    wbScopeSessions,
				Icon:     icon,
				Meta:     proj.Label,
				Keywords: proj.Label,
			})
		}
	}

	// Worktrees across Git projects.
	for _, proj := range s.nav.projects {
		for _, wt := range proj.Worktrees {
			items = append(items, commandpalette.Item{
				ID:       "wt:" + wt.ID,
				Label:    wt.Branch,
				Group:    grpWorktrees,
				Scope:    wbScopeWorktrees,
				Icon:     icons.GitBranch(),
				Detail:   wt.Node,
				Meta:     proj.Label,
				Keywords: proj.Label + " " + wt.Node,
			})
		}
	}
	return items
}

func (s *State) handlePaletteChoice(locale, id string) {
	switch id {
	case "act:open-settings":
		s.openSettings()
	case "act:new-session":
		s.activeRailID = railIDWorkspace
		s.setNavClosed(false)
		s.openNewSession(locale, "", "")
	case "act:new-project":
		s.activeRailID = railIDWorkspace
		s.openNewProjectDialog(locale)
	case "act:manage-projects":
		s.activeRailID = railIDWorkspace
		s.openProjectsManager(locale)
	case "act:toggle-attention":
		s.activeRailID = railIDWorkspace
		s.setNavClosed(false)
		s.nav.prefs.AttentionOnly = !s.nav.prefs.AttentionOnly
		if s.nav.prefs.AttentionOnly {
			s.nav.prefs.SectionCollapsed = false
		}
		s.nav.notifyPrefsChange()
	case "act:open-archived":
		s.activeRailID = railIDWorkspace
		s.leaveProjectsManager()
		s.closeNewSession()
		s.showArchived = true
	case "act:toggle-nav":
		if s.activeRailID == railIDSettings {
			s.settings.navCollapsed = !s.settings.navCollapsed
		} else {
			s.setNavClosed(!s.layoutPrefs.NavigationClosed)
		}
	case "act:toggle-tool":
		if s.activeRailID == railIDSettings {
			s.settings.stageClosed = !s.settings.stageClosed
		} else {
			s.setToolClosed(!s.layoutPrefs.ToolClosed)
		}
	case "act:toggle-env-footer":
		s.hideSessionEnvFooter = !s.hideSessionEnvFooter
	default:
		if sessID, ok := strings.CutPrefix(id, "sess:"); ok {
			s.activeRailID = railIDWorkspace
			s.setNavClosed(false)
			s.showArchived = false
			s.leaveProjectsManager()
			s.closeNewSession()
			s.nav.jumpToSession(sessID)
			return
		}
		if wtID, ok := strings.CutPrefix(id, "wt:"); ok {
			s.activeRailID = railIDWorkspace
			s.setNavClosed(false)
			s.showArchived = false
			s.leaveProjectsManager()
			s.closeNewSession()
			s.nav.jumpToWorktree(wtID)
		}
	}
}

func (d *navState) jumpToSession(sessionID string) {
	for pi := range d.projects {
		p := &d.projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			for si := range w.Sessions {
				if w.Sessions[si].ID == sessionID {
					changed := d.prefs.SectionCollapsed
					d.prefs.SectionCollapsed = false
					if d.prefs.AttentionOnly && !sidebar.SessionNeedsAttention(w.Sessions[si]) {
						d.prefs.AttentionOnly = false
						changed = true
					}
					if changed {
						d.notifyPrefsChange()
					}
					p.Expanded = true
					w.Expanded = true
					w.Sessions[si].Status.Unread = false
					d.selectID(sessionID)
					d.reveal(sessionID)
					return
				}
			}
		}
		for si := range p.Sessions {
			if p.Sessions[si].ID == sessionID {
				changed := d.prefs.SectionCollapsed
				d.prefs.SectionCollapsed = false
				if d.prefs.AttentionOnly && !sidebar.SessionNeedsAttention(p.Sessions[si]) {
					d.prefs.AttentionOnly = false
					changed = true
				}
				if changed {
					d.notifyPrefsChange()
				}
				p.Expanded = true
				p.Sessions[si].Status.Unread = false
				d.selectID(sessionID)
				d.reveal(sessionID)
				return
			}
		}
	}
}

func (d *navState) jumpToWorktree(worktreeID string) {
	for pi := range d.projects {
		p := &d.projects[pi]
		for wi := range p.Worktrees {
			if p.Worktrees[wi].ID == worktreeID {
				d.clearCollapsedAndAttention()
				p.Expanded = true
				p.Worktrees[wi].Expanded = true
				d.selectID(worktreeID)
				d.reveal(worktreeID)
				return
			}
		}
	}
}
