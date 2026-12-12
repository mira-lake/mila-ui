package workbench

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// The shell supplies its current chrome fill at mount. Follow subsequent
// appearance edits in place while preserving a custom surface override.
func navSurface(bg style.Color) style.Attr {
	tok := theme.TokensOf()
	if bg != split.ChromeSurface(*tok.Peek()) {
		return style.Background(bg)
	}
	return style.Background(func() style.Color { return split.ChromeSurface(*tok.Get()) })
}

func (s *State) renderNavSidebar(locale string, bg style.Color, reduced bool, host Host) {
	d := &s.nav
	s.ensurePalette()
	list := ui.NewMemo(func() *navListing {
		s.observeWorkspace()
		l := d.listing()
		l.jumpDisabled = s.uiPrefs.sidebarJumpDisabled
		l.peekDisabled = s.uiPrefs.sidebarWorktreePeekDisabled
		return l
	})
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), navSurface(bg)).
		Label(wbText(locale, "左侧栏", "Navigation Sidebar")).
		Children(func() {
			s.renderSidebarTopRow(locale, list, reduced, host)
			d.renderSidebarBotSection(locale, reduced)
			d.renderProjectsHeader(list, sidebar.WorkspaceSectionBarOptions{
				ReduceMotion: reduced,
				OnManage: func() {
					s.openProjectsManager(locale)
					s.workspaceChanged()
				},
				OnNewProject: func() {
					s.openNewProjectDialog(locale)
					s.workspaceChanged()
				},
				OnNewSession: func() {
					s.openNewSession(locale, "", "")
					s.workspaceChanged()
				},
			}, s.workspaceChanged)
			d.renderWorkspaceTree(list, s.navTreeActions(locale, list, reduced), s.workspaceChanged)
			s.renderSidebarArchivedRow(locale)
		})
}

func (s *State) showNavSelection() {
	s.showArchived = false
	s.leaveProjectsManager()
	s.closeNewSession()
}

func (s *State) navTreeActions(locale string, list ui.Reader[*navListing], reduced bool) sidebar.WorkspaceTreeOptions {
	selectWorktree := func(pid, id string) {
		e := list.Peek().entries[id]
		if s.closed || e.disabled() || e.wt == nil || e.project.ID != pid {
			return
		}
		s.nav.selectID(id)
		s.showNavSelection()
		s.workspaceChanged()
	}
	newSession := func(id string) {
		e := list.Peek().entries[id]
		if s.closed || e.disabled() {
			return
		}
		wtID := ""
		if e.wt != nil {
			wtID = e.wt.ID
		}
		s.openNewSession(locale, e.project.ID, wtID)
		s.workspaceChanged()
	}
	return sidebar.WorkspaceTreeOptions{
		Label:            wbText(locale, "项目与会话", "Projects and sessions"),
		ReduceMotion:     reduced,
		OnSelectWorktree: selectWorktree,
		OnSelectSession: func(pid, wtID, id string) {
			e := list.Peek().entries[id]
			if s.closed || e.disabled() || e.session == nil || e.project.ID != pid || e.worktreeID() != wtID {
				return
			}
			// Reselecting the same row returns to its anchor tab.
			s.nav.selectID(id)
			s.nav.markSessionRead(id)
			s.showNavSelection()
			s.workspaceChanged()
		},
		OnProjectTail: func(project sidebar.WorkspaceProject, row ui.Element) {
			id := project.ID
			label := wbText(locale, "新建会话", "New session")
			action := sidebar.RowAction(row, label, icons.MessageSquarePlus()).Key("proj-new").Label(func() string {
				if p := list.Get().entries[id].project; p != nil {
					return label + " · " + p.Label
				}
				return label
			})
			navClick(action, func() { newSession(id) })
		},
		OnWorktreeTail: func(project sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
			pid, id := project.ID, wt.ID
			label := func(text string) func() string {
				return func() string {
					if w := list.Get().entries[id].wt; w != nil {
						return text + " · " + w.Branch
					}
					return text
				}
			}
			open := wbText(locale, "打开现场", "Open workspace")
			openAction := sidebar.RowAction(row, open, icons.AppWindow()).Key("wt-open").Label(label(open))
			navClick(openAction, func() { selectWorktree(pid, id) })
			create := wbText(locale, "新建会话", "New session")
			createAction := sidebar.RowAction(row, create, icons.MessageSquarePlus()).Key("wt-new").Label(label(create))
			navClick(createAction, func() { newSession(id) })
		},
		OnWorktreeRow: func(p sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
			pid, id := p.ID, wt.ID
			s.nav.worktreeRow(row, list, pid, id, reduced, func(action sidebar.WorktreeMenuActionID) {
				if s.closed {
					return
				}
				switch action {
				case sidebar.WorktreeActionNewSession:
					s.openNewSession(locale, pid, id)
					s.workspaceChanged()
					return
				case sidebar.WorktreeActionOpenWorkspace:
					s.showNavSelection()
				}
				if removed, sessIDs := s.nav.handleWorktreeAction(locale, pid, id, action); removed {
					s.retireB1Worktree(id, sessIDs)
					s.syncRemovedWorktree(pid, id)
				}
				if action != sidebar.WorktreeActionCopyPath {
					s.workspaceChanged()
				}
			})
		},
		OnSessionRow: func(p sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
			wtID := ""
			if wt != nil {
				wtID = wt.ID
			}
			pid := p.ID
			s.nav.sessionRow(row, list, pid, wtID, sess.ID, reduced, func(current sidebar.WorkspaceSession, action sidebar.SessionMenuActionID) {
				if s.closed {
					return
				}
				if action == sidebar.SessionActionOpen {
					s.showNavSelection()
				}
				if s.nav.handleSessionAction(locale, pid, wtID, current, action) {
					s.retireB1Session(current.ID)
				}
				s.workspaceChanged()
			})
		},
	}
}

func (s *State) renderSidebarArchivedRow(locale string) {
	tok := theme.TokensOf()
	selected := func() bool {
		s.observeWorkspace()
		return s.showArchived
	}
	count := ui.NewMemo(func() string {
		s.observeWorkspace()
		if n := s.nav.archivedCount(); n > 0 {
			return strconv.Itoa(n)
		}
		return ""
	})
	sidebar.Footer(sidebar.FooterOptions{
		Height: shellFooterHeight,
		Content: func() {
			sidebar.ActionRow(wbText(locale, "已归档", "Archived"), icons.Archive(), sidebar.ActionRowOptions{
				SelectedFunc: selected,
				Height:       28,
				Trailing: func() {
					ui.Show(func() bool { return count.Get() != "" }, func() {
						ui.Text(count).Style(style.FontSize(func() float32 { return tok.Get().Typography.Caption }),
							style.FontFeatures("tnum"), style.SingleLine(true), style.NoShrink(true), style.TextColor(func() style.Color {
								if selected() {
									return tok.Get().Selection.Text
								}
								return tok.Get().Text.Muted
							})).AccessHidden(true)
					})
				},
				OnClick: func() {
					s.showArchived = !s.showArchived
					if s.showArchived {
						s.leaveProjectsManager()
						s.closeNewSession()
						s.dismissB1Transient()
					}
					s.workspaceChanged()
				},
			}).Key("wb-nav-archived").Value(count)
		},
	}).Key("wb-nav-footer")
}

func (s *State) renderSidebarTopRow(locale string, list ui.Reader[*navListing], reduced bool, host Host) {
	tok := theme.TokensOf()
	count := ui.NewMemo(func() int { return list.Get().attention })
	sidebar.Header(sidebar.HeaderOptions{
		Height: shellHeaderHeight,
		Leading: func() {
			brand := button.Button("MilaCode", button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Compact, ReduceMotion: reduced},
				Content: func() {
					ui.Text("MilaCode").Style(style.FontSize(func() float32 { return tok.Get().Typography.Body }),
						style.FontWeight(700), style.TextColor(func() style.Color { return tok.Get().Text.Primary }),
						style.SingleLine(true)).AccessHidden(true)
				},
			}).Key("wb-brand-logo")
			if host.OnExit != nil {
				brand.Tooltip(wbText(locale, "返回 Mila UI 展厅", "Back to Mila UI gallery"))
				navClick(brand, host.OnExit)
			}
		},
		Trailing: func() {
			label := wbText(locale, "待关注", "Priority")
			notificationcenter.BellButton(notificationcenter.BellButtonOptions{
				CountFunc: count.Get,
				ActiveFunc: func() bool {
					list.Get()
					return s.nav.prefs.AttentionOnly
				},
				Label: label,
				TooltipFunc: func() string {
					if n := count.Get(); n > 0 {
						return fmt.Sprintf("%s (%d)", label, n)
					}
					return label
				},
				Size:         button.Small,
				Variant:      button.Quiet,
				ReduceMotion: reduced,
				OnClick: func() {
					s.nav.toggleAttention()
					s.workspaceChanged()
				},
			}).Key("wb-nav-attention")

			search := button.IconButton(wbText(locale, "搜索", "Search"), icons.Search(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				SelectedFunc: s.palette.Open.Get,
				ReduceMotion: reduced,
			}).Key("wb-nav-search").Tooltip(wbText(locale, "搜索 (Ctrl+K)", "Search (Ctrl+K)"))
			navClick(search, s.openCommandPalette)
		},
	}).Key("wb-nav-header")
}
