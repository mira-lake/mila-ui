package workbench

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

const (
	wbScopeAll       = ""
	wbScopeSessions  = "sessions"
	wbScopeActions   = "actions"
	wbScopeWorktrees = "worktrees"
)

func (s *State) ensurePalette() {
	if s.palette.Open == nil {
		s.palette = *commandpalette.NewState()
	}
}

func (s *State) openCommandPalette() {
	if s.closed {
		return
	}
	s.ensurePalette()
	s.palette.Query.Set("")
	s.palette.Scope.Set(wbScopeAll)
	s.palette.Open.Set(true)
}

func (s *State) dismissCommandPalette() {
	if s.palette.Open != nil {
		s.palette.Open.Set(false)
	}
}

func (s *State) renderCommandPalette(locale string) {
	s.ensurePalette()
	s.nav.renderPalette(locale, &s.palette, s.observeWorkspace, func(id string) {
		s.handlePaletteChoice(locale, id)
	})
}

func (d *navState) renderPalette(locale string, palette *commandpalette.State, observe func(), choose func(string)) {
	// The palette filters these items itself. Typing and scope changes should
	// not walk the workspace or rebuild the catalog.
	items := ui.NewMemoFunc(func() *[]commandpalette.Item {
		observe()
		return new(d.buildPaletteItems(locale))
	}, func(left, right *[]commandpalette.Item) bool {
		a, b := *left, *right
		if len(a) != len(b) {
			return false
		}
		for i := range a {
			x, y := a[i], b[i]
			if x.ID != y.ID || x.Label != y.Label || x.Detail != y.Detail || x.Icon != y.Icon ||
				x.Keywords != y.Keywords || x.Meta != y.Meta || x.Disabled != y.Disabled {
				return false
			}
		}
		return true
	})
	scopes := []commandpalette.Scope{
		{ID: wbScopeAll, Label: wbText(locale, "全部", "All")},
		{ID: wbScopeSessions, Label: wbText(locale, "会话", "Sessions")},
		{ID: wbScopeActions, Label: wbText(locale, "操作", "Actions")},
		{ID: wbScopeWorktrees, Label: wbText(locale, "Worktree", "Worktrees")},
	}
	commandpalette.Palette(palette, func() []commandpalette.Item { return *items.Get() }, commandpalette.Options{
		Title:       wbProp(locale, "搜索工作台", "Search workspace"),
		Placeholder: wbProp(locale, "搜索会话、操作或 Worktree…", "Search sessions, actions, or Worktrees…"),
		Scopes:      func() []commandpalette.Scope { return scopes },
		OnChoose:    choose,
	}).Key("wb-command-palette")
}

func (d *navState) buildPaletteItems(locale string) []commandpalette.Item {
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
	for _, proj := range d.projects {
		add := func(sess sidebar.WorkspaceSession, meta, keywords string, disabled bool) {
			if sess.Exiting || d.archived[sess.ID] {
				return
			}
			icon := sess.ProviderIcon
			if icon == nil {
				icon = icons.MessageSquare()
			}
			items = append(items, commandpalette.Item{
				ID: "sess:" + sess.ID, Label: sess.Title, Group: grpSessions, Scope: wbScopeSessions,
				Icon: icon, Meta: meta, Keywords: keywords, Disabled: proj.Disabled || disabled || sess.Disabled,
			})
		}
		for _, wt := range proj.Worktrees {
			meta := proj.Label
			if !wt.Primary && wt.Branch != "" {
				meta += " · " + wt.Branch
			}
			keywords := proj.Label + " " + wt.Branch + " " + wt.Node
			for _, sess := range wt.Sessions {
				add(sess, meta, keywords, wt.Disabled)
			}
		}
		for _, sess := range proj.Sessions {
			add(sess, proj.Label, proj.Label, false)
		}
	}

	// Worktrees across Git projects.
	for _, proj := range d.projects {
		for _, wt := range proj.Worktrees {
			items = append(items, commandpalette.Item{
				ID:       (navParentKey{proj.ID, wt.ID}).worktreeViewKey(),
				Label:    wt.Branch,
				Group:    grpWorktrees,
				Scope:    wbScopeWorktrees,
				Icon:     icons.GitBranch(),
				Detail:   wt.Node,
				Disabled: proj.Disabled || wt.Disabled,
				Meta:     proj.Label,
				Keywords: proj.Label + " " + wt.Node,
			})
		}
	}
	return items
}

func (s *State) handlePaletteChoice(locale, id string) {
	if s.closed {
		return
	}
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
		s.nav.toggleAttention()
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
			if !s.nav.jumpToSession(sessID) {
				return
			}
		} else if strings.HasPrefix(id, "wt:") {
			if !s.nav.jumpToWorktree(id) {
				return
			}
		} else {
			return
		}
		s.activeRailID = railIDWorkspace
		s.setNavClosed(false)
		s.showArchived = false
		s.leaveProjectsManager()
		s.closeNewSession()
	}
	s.workspaceChanged()
}

func (d *navState) toggleAttention() {
	d.prefs.AttentionOnly = !d.prefs.AttentionOnly
	if d.prefs.AttentionOnly {
		d.prefs.SectionCollapsed = false
	}
	d.notifyPrefsChange()
}

func (d *navState) jumpToSession(sessionID string) bool {
	for pi := range d.projects {
		p := &d.projects[pi]
		if p.Disabled {
			continue
		}
		jump := func(sessions []sidebar.WorkspaceSession, wt *sidebar.WorkspaceWorktree) bool {
			for i := range sessions {
				sess := &sessions[i]
				if sess.ID != sessionID || sess.Disabled || sess.Exiting || d.archived[sessionID] {
					continue
				}
				changed := d.prefs.SectionCollapsed
				d.prefs.SectionCollapsed = false
				if d.prefs.AttentionOnly && !sidebar.SessionNeedsAttention(*sess) {
					d.prefs.AttentionOnly = false
					changed = true
				}
				expandNavParent(&p.Expanded, p.Open)
				if wt != nil {
					expandNavParent(&wt.Expanded, wt.Open)
				}
				sess.Status.Unread = false
				d.selectID(sessionID)
				d.reveal(sessionID)
				if changed {
					d.notifyPrefsChange()
				}
				return true
			}
			return false
		}
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			if !w.Disabled && jump(w.Sessions, w) {
				return true
			}
		}
		if jump(p.Sessions, nil) {
			return true
		}
	}
	return false
}

func (d *navState) jumpToWorktree(viewKey string) bool {
	project, id, ok := strings.Cut(strings.TrimPrefix(viewKey, "wt:"), "/")
	pid, err := url.PathUnescape(project)
	if !ok || err != nil {
		return false
	}
	key := navParentKey{pid, id}
	p := d.findProjectByID(pid)
	wt := d.findWorktree(key)
	if p == nil || p.Disabled || wt == nil || wt.Disabled {
		return false
	}
	expandNavParent(&p.Expanded, p.Open)
	expandNavParent(&wt.Expanded, wt.Open)
	d.selectWorktree(key)
	d.revealInProject(pid, id)
	d.clearCollapsedAndAttention()
	return true
}
