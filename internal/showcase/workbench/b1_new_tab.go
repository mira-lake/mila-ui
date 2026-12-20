package workbench

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func (s *State) resolveB1TabWorkspaceContext(ctx b1ViewContext) (node, dir, branch string) {
	branch = ctx.branch
	node = ctx.node
	if ctx.worktreeID != "" {
		if m := s.nav.worktreeMeta[ctx.parentKey()]; m != nil && m.path != "" {
			dir = m.path
		}
	}
	if node == "" && ctx.projectID != "" {
		if proj, ok := findProjectRecord(s.projectRecords, ctx.projectID); ok {
			if primary, ok := proj.primaryBinding(); ok && primary.NodeID != "" {
				node = primary.NodeID
				if dir == "" {
					dir = primary.Path
				}
			} else if proj.PinnedNodeID != "" {
				node = proj.PinnedNodeID
			}
		}
	}
	if dir == "" && ctx.projectLabel != "" {
		dir = "~/workspaces/" + ctx.projectLabel
	}
	return node, dir, branch
}

func formatB1ShellTabLabel(branch string, seq int) string {
	base := "Shell"
	if branch != "" {
		base = "Shell · " + branch
	}
	if seq > 1 {
		return fmt.Sprintf("%s #%d", base, seq)
	}
	return base
}

func (s *State) adjustWorktreeActiveShells(key navParentKey, delta int) {
	if s == nil || key.worktreeID == "" || delta == 0 {
		return
	}
	if wt := s.nav.findWorktree(key); wt != nil {
		wt.ActiveShells = max(0, wt.ActiveShells+delta)
	}
	if s.nav.worktreeMeta == nil {
		return
	}
	meta := s.nav.worktreeMeta[key]
	if meta == nil {
		return
	}
	if delta > 0 {
		for range delta {
			meta.activeShells = append(meta.activeShells, "zsh")
		}
		return
	}
	remove := -delta
	if remove >= len(meta.activeShells) {
		meta.activeShells = nil
		return
	}
	meta.activeShells = meta.activeShells[:len(meta.activeShells)-remove]
}

func (s *State) launchB1ShellTab(locale string, ctx b1ViewContext, tab *b1Tab) {
	if tab == nil || tab.kind != b1TabNew || !s.isActiveB1Tab(ctx.key, tab) {
		return
	}
	node, dir, branch := s.resolveB1TabWorkspaceContext(ctx)
	tab.kind = b1TabShell
	tab.cliViewport = false
	tab.shellParent = ctx.parentKey()
	tab.shellNode = node
	tab.shellDir = dir
	tab.shellBranch = branch
	tab.label = formatB1ShellTabLabel(branch, tab.localSeq)
	tab.cli = newCLISessionState(locale, "shell", "Shell", "zsh", icons.Terminal(), "", node, dir, branch, "")
	s.adjustWorktreeActiveShells(tab.shellParent, +1)
	s.workspaceChanged()
}

func (s *State) discardB1NewTab(ctx b1ViewContext, tab *b1Tab) {
	if tab == nil || tab.kind != b1TabNew {
		return
	}
	bk := s.b1.sessions[tab.ownerSessionID]
	if bk == nil {
		return
	}
	idx := -1
	for i, child := range bk.children {
		if child == tab {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	tab.close()
	copy(bk.children[idx:], bk.children[idx+1:])
	bk.children[len(bk.children)-1] = nil
	bk.children = bk.children[:len(bk.children)-1]
	if s.b1.viewActiveTab[ctx.key] == tab.id {
		if bk.anchor != nil {
			s.b1.viewActiveTab[ctx.key] = bk.anchor.id
		} else {
			s.b1.viewActiveTab[ctx.key] = ""
		}
	}
	ownerViewKey := "session:" + bk.sessionID
	if ownerViewKey != ctx.key && s.b1.viewActiveTab[ownerViewKey] == tab.id && bk.anchor != nil {
		s.b1.viewActiveTab[ownerViewKey] = bk.anchor.id
	}
}

func (s *State) launchNewSessionFromB1Tab(locale string, ctx b1ViewContext, tab *b1Tab) {
	if tab == nil || tab.kind != b1TabNew || !s.isActiveB1Tab(ctx.key, tab) {
		return
	}
	s.discardB1NewTab(ctx, tab)
	s.openNewSession(locale, ctx.projectID, ctx.worktreeID)
}

func (s *State) b1NewTabActions(locale string, ctx b1ViewContext, tab *b1Tab) []b1NewTabAction {
	return []b1NewTabAction{
		{
			ID:          "shell",
			Title:       wbText(locale, "Shell 终端", "Shell terminal"),
			Description: wbText(locale, "在当前 Workspace 目录直接运行命令", "Run commands in the current workspace directory"),
			Icon:        icons.Terminal(),
			OnLaunch: func() {
				if current := s.resolveActiveB1View(); current.key == ctx.key {
					s.launchB1ShellTab(locale, current, tab)
				}
			},
		},
		{
			ID:          "session",
			Title:       wbText(locale, "新建会话", "New session"),
			Description: wbText(locale, "在当前 Workspace 发起新的独立会话", "Start a new session in the current workspace"),
			Icon:        icons.MessageSquarePlus(),
			OnLaunch: func() {
				if current := s.resolveActiveB1View(); current.key == ctx.key {
					s.launchNewSessionFromB1Tab(locale, current, tab)
				}
			},
		},
	}
}

func (s *State) renderB1NewTabPage(locale string, ctx b1ViewContext, tab *b1Tab, reduced bool) {
	line := ui.NewMemo(func() string {
		s.observeWorkspace()
		current := s.resolveActiveB1View()
		node, _, branch := s.resolveB1TabWorkspaceContext(current)
		var parts []string
		for _, part := range []string{node, current.projectLabel, branch} {
			if part != "" {
				parts = append(parts, part)
			}
		}
		return strings.Join(parts, " · ")
	})
	renderNewTabPage(wbText(locale, "新标签页", "New tab"), line, s.b1NewTabActions(locale, ctx, tab), reduced)
}

func (s *State) renderB1ShellTab(locale string, tab *b1Tab, reduced bool) {
	if tab != nil {
		renderCLISessionViewport(&tab.cli, locale, reduced)
	}
}
