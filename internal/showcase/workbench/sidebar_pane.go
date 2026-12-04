package workbench

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/badge"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) railBackground(tok theme.Tokens) ui.Color {
	switch tok.Mode {
	case theme.AppearanceBlack:
		return tok.Surface.Canvas
	case theme.AppearanceDark:
		return tok.Surface.Inset
	default:
		return tok.Surface.Subtle
	}
}

func (s *State) renderRail(c *ui.Context, locale string, compact, reduced bool) {
	tok := theme.TokensOf(c)
	quiet := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}
	sess := s.activeSession()
	activeWorkers := 0
	if sess != nil {
		for _, wk := range sess.Workers {
			if !wk.Paused && wk.Tone == status.SessionRunning {
				activeWorkers++
			}
		}
	}

	ui.Column(c).Fill().Padding(10, 6, 12, 6).Gap(8).AlignItems(ui.Center).
		Background(s.railBackground(tok)).Children(func() {
		// Workspace toggle
		c.Key("rail-nav")
		navBtn := button.IconButton(c, wbText(locale, "工作区", "Workspaces"), icons.PanelLeft(), quiet)
		if !s.navClosed {
			navBtn.Background(tok.Brand.Surface).TextColor(tok.Brand.Primary)
		}
		navBtn.Tooltip(wbText(locale, "工作区列表 (⌘/Ctrl+B)", "Workspaces (⌘/Ctrl+B)")).OnClick(func() {
			if compact {
				s.narrowPane = split.WorkbenchNavigation
			} else {
				s.navClosed = !s.navClosed
			}
		})

		if compact {
			c.Key("rail-conv")
			convBtn := button.IconButton(c, wbText(locale, "对话", "Conversation"), icons.Bot(), quiet)
			if s.narrowPane == split.WorkbenchConversation {
				convBtn.Background(tok.Brand.Surface).TextColor(tok.Brand.Primary)
			}
			convBtn.OnClick(func() { s.narrowPane = split.WorkbenchConversation })
		}

		// Worker chain floating panel toggle with live count badge.
		c.Key("rail-workers-box")
		badge.BadgeBox(c, badge.Options{
			Count: activeWorkers,
			Tone:  badge.BadgeAccent,
			Size:  badge.BadgeSmall,
		}, func() {
			c.Key("rail-workers")
			wkBtn := button.IconButton(c, wbText(locale, "工作链浮层", "Worker Chain"), icons.Layers(), quiet)
			if !s.cardsClosed {
				wkBtn.Background(tok.Brand.Surface).TextColor(tok.Brand.Primary)
			}
			wkBtn.Tooltip(wbText(locale, "活跃子代理工作链", "Active worker chain")).OnClick(func() {
				s.cardsClosed = !s.cardsClosed
				if compact {
					s.narrowPane = split.WorkbenchConversation
				}
			})
		})

		// Notification Center bell.
		c.Key("rail-notifications")
		notificationcenter.Center(c, &s.notifState, notificationcenter.Options{
			ReduceMotion: reduced,
			OnIntent: func(intent notificationcenter.Intent) {
				s.applyNotificationIntent(intent)
			},
			OnAction: func(id string) {
				s.handleNotificationAction(id)
			},
		})

		// Bottom subscription quota pools rail (fills remaining rail height and anchors pools to bottom).
		pools := s.quotaPoolsFor(locale)
		c.Key("rail-quotas")
		quotapool.Rail(c, &s.quotaRailState, pools, quotapool.RailOptions{
			Width:               40,
			PoolSize:            34,
			Gap:                 8,
			AlignBottom:         true,
			DisplayMode:         s.quotaMode,
			ReduceMotion:        reduced,
			Label:               wbText(locale, "配额池", "Quota Pools"),
			OnDisplayModeChange: func(m quotapool.DisplayMode) { s.quotaMode = m },
			OnRefresh: func(p quotapool.Pool) {
				s.quotaSyncSeq++
				for i := range s.cachedQuotaPools {
					if s.cachedQuotaPools[i].ID == p.ID {
						s.cachedQuotaPools[i].Updated = wbText(locale, "刚刚刷新", "Refreshed just now")
					}
				}
			},
		}).Grow(1).MinHeight(0)
	})
}

func (s *State) quotaPoolsFor(locale string) []quotapool.Pool {
	if s.cachedQuotaLoc != locale || len(s.cachedQuotaPools) == 0 {
		s.cachedQuotaPools = buildQuotaPools(locale)
		s.cachedQuotaLoc = locale
	}
	return s.cachedQuotaPools
}

func (s *State) applyNotificationIntent(intent notificationcenter.Intent) {
	idSet := make(map[string]bool, len(intent.IDs))
	for _, id := range intent.IDs {
		idSet[id] = true
	}
	next := make([]notificationcenter.Item, 0, len(s.notifItems))
	for _, item := range s.notifItems {
		if idSet[item.ID] {
			if intent.Remove {
				s.notifDismissed[item.ID] = true
				continue
			}
			item.Read = intent.Read
		}
		next = append(next, item)
	}
	s.notifItems = next
	_ = s.notifState.SetItems(next)
}

func (s *State) handleNotificationAction(id string) {
	s.notifState.Open = false
	for i := range s.notifItems {
		if s.notifItems[i].ID == id {
			s.notifItems[i].Read = true
		}
	}
	_ = s.notifState.SetItems(s.notifItems)
	switch id {
	case "notif-approval":
		s.openSession("sess-bench-approval")
	case "notif-diff":
		s.openSession("sess-stream-sse")
		s.openDiffFile("diff-parser")
	case "notif-retry-err":
		s.openSession("sess-reconnect-err")
	}
}

func (s *State) filteredProjects() []sidebar.WorkspaceProject {
	q := strings.ToLower(strings.TrimSpace(s.sidebarFilter))
	if q == "" {
		return s.projects
	}
	if s.cachedFilterQuery == q && s.cachedFilterVer == s.treeVersion && s.cachedFiltered != nil {
		return s.cachedFiltered
	}
	out := make([]sidebar.WorkspaceProject, 0, len(s.projects))
	for _, p := range s.projects {
		projectHit := strings.Contains(strings.ToLower(p.Label), q)
		cp := p
		cp.Worktrees = nil
		cp.Sessions = nil
		for _, wt := range p.Worktrees {
			wtHit := projectHit || strings.Contains(strings.ToLower(wt.Branch), q) || strings.Contains(strings.ToLower(wt.Node), q)
			cwt := wt
			cwt.Sessions = nil
			for _, sess := range wt.Sessions {
				if wtHit || strings.Contains(strings.ToLower(sess.Title), q) {
					cwt.Sessions = append(cwt.Sessions, sess)
				}
			}
			if len(cwt.Sessions) > 0 {
				cp.Worktrees = append(cp.Worktrees, cwt)
			}
		}
		for _, sess := range p.Sessions {
			if projectHit || strings.Contains(strings.ToLower(sess.Title), q) {
				cp.Sessions = append(cp.Sessions, sess)
			}
		}
		if len(cp.Worktrees) > 0 || len(cp.Sessions) > 0 {
			out = append(out, cp)
		}
	}
	s.cachedFilterQuery = q
	s.cachedFilterVer = s.treeVersion
	s.cachedFiltered = out
	return out
}

func (s *State) renderWorkspaceSidebar(c *ui.Context, locale string, reduced bool) {
	railBg := s.railBackground(theme.TokensOf(c))
	projects := s.filteredProjects()
	selectedSessionID := s.activeSessionID()
	quiet := button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}

	c.Key("wb-workspace-tree")
	sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
		Label:             wbText(locale, "项目与会话工作区", "Workspace Sessions"),
		SelectedID:        selectedSessionID,
		ShowWorktrees:     s.showWorktrees,
		HideWorktreeNodes: s.hideWorktreeNode,
		HideWorkerBadges:  s.hideWorkerBadges,
		ReduceMotion:      reduced,
		Scroll:            &s.sidebarScroll,
		Header: func(c *ui.Context) {
			tok := theme.TokensOf(c)
			ui.Column(c).FillWidth().Padding(10, 10, 6, 10).Gap(8).Children(func() {
				ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Text(c, wbText(locale, "工作区", "Workspaces")).FontSize(tok.Typography.Caption).
						FontWeight(600).TextColor(tok.Text.Tertiary).Grow(1).SingleLine()

					// View display options menu.
					showNodes := !s.hideWorktreeNode
					showWorkers := !s.hideWorkerBadges
					c.Key("wb-tree-view-menu")
					menu.DropdownMenu(c, &s.viewMenuOpen, []menu.MenuGroup{
						{
							ID:    "tree-display",
							Label: wbText(locale, "列表视图", "Tree Display"),
							Items: []menu.Entry{
								{
									ID:      "view-worktrees",
									Label:   wbText(locale, "按工作树分组", "Group by worktree"),
									Control: menu.MenuControlSwitch,
									Checked: &s.showWorktrees,
								},
								{
									ID:      "view-nodes",
									Label:   wbText(locale, "显示主机节点标签", "Show host node tags"),
									Control: menu.MenuControlSwitch,
									Checked: &showNodes,
								},
								{
									ID:      "view-workers",
									Label:   wbText(locale, "显示子代理角标", "Show worker badges"),
									Control: menu.MenuControlSwitch,
									Checked: &showWorkers,
								},
							},
						},
					}, menu.Options{
						Label: wbText(locale, "视图设置", "View options"),
						Trigger: button.Options{
							Icon:  icons.Sliders(),
							Style: quiet,
						},
						OnAction: func(id string) {
							switch id {
							case "view-nodes":
								s.hideWorktreeNode = !showNodes
							case "view-workers":
								s.hideWorkerBadges = !showWorkers
							}
						},
					})

					c.Key("wb-new-session")
					button.IconButton(c, wbText(locale, "新建会话", "New session"), icons.Plus(), quiet).
						Tooltip(wbText(locale, "在当前工作树新建会话", "New session in active worktree")).
						OnClick(func() {
							sess := s.activeSession()
							pid, wtid := "proj-atlas", "wt-atlas-main"
							if sess != nil {
								pid, wtid = sess.ProjectID, sess.WorktreeID
							}
							s.createNewSession(locale, pid, wtid)
						})
				})

				// Compact session filter input.
				c.Key("wb-sidebar-filter")
				frame := input.StyleInput(c, ui.Row(c)).FillWidth().Height(28).Padding(0, 6, 0, 8).Gap(6).AlignItems(ui.Center)
				frame.Children(func() {
					ui.Icon(c, icons.Search()).Size(13, 13).TextColor(tok.Text.Tertiary)
					ui.TextInputBase(c, &s.sidebarFilter).Grow(1).MinWidth(0).Height(24).
						FontSize(tok.Typography.Caption).FocusRing(false).
						Label(wbText(locale, "筛选工作区会话", "Filter sessions")).
						Placeholder(wbText(locale, "筛选项目、分支或会话…", "Filter projects or sessions…"))
					if s.sidebarFilter != "" {
						c.Key("wb-sidebar-filter-clear")
						button.IconButton(c, wbText(locale, "清除筛选", "Clear filter"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}).
							Size(20, 20).Padding(0).BorderWidth(0).OnClick(func() { s.sidebarFilter = "" })
					}
				})
			})
		},
		Footer: func(c *ui.Context) {
			if s.worktreeNote == "" {
				return
			}
			tok := theme.TokensOf(c)
			ui.Row(c).FillWidth().Padding(6, 10).Gap(6).AlignItems(ui.Center).
				BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
				ui.Text(c, s.worktreeNote).FontSize(tok.Typography.Micro).TextColor(tok.Text.Tertiary).
					Grow(1).SingleLine().Ellipsis("…")
				c.Key("wb-wt-note-dismiss")
				button.IconButton(c, wbText(locale, "关闭提示", "Dismiss"), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: true}).
					Size(18, 18).Padding(0).BorderWidth(0).OnClick(func() { s.worktreeNote = "" })
			})
		},
		OnSelectSession: func(_, _, sessionID string) {
			s.openSession(sessionID)
			s.narrowPane = split.WorkbenchConversation
		},
		OnProjectTail: func(c *ui.Context, project sidebar.WorkspaceProject, row ui.Element) {
			c.Key("new:" + project.ID)
			act := sidebar.RowAction(c, row, wbText(locale, "新建会话", "New session"), icons.Plus())
			act.OnClick(func() {
				wtid := ""
				if len(project.Worktrees) > 0 {
					wtid = project.Worktrees[0].ID
				}
				s.createNewSession(locale, project.ID, wtid)
			})
		},
		OnWorktreeTail: func(c *ui.Context, project sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
			c.Key("wt-new:" + wt.ID)
			act := sidebar.RowAction(c, row, wbText(locale, "在分支新建会话", "New session in branch"), icons.Plus())
			act.OnClick(func() { s.createNewSession(locale, project.ID, wt.ID) })
		},
		OnWorktreeRow: func(c *ui.Context, _ sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
			meta, ok := s.worktrees[wt.ID]
			if !ok {
				return
			}
			running := 0
			for _, sess := range wt.Sessions {
				if sess.Status.Tone == status.SessionRunning {
					running++
				}
			}
			c.Key("wt-hover:" + wt.ID)
			sidebar.WorktreeHoverCard(c, row, sidebar.WorktreeHoverCardOptions{
				ID:            "wt:" + wt.ID,
				Scope:         s.hoverScope,
				ReduceMotion:  reduced,
				Branch:        meta.Branch,
				SyncSummary:   wbText(locale, meta.SyncSummaryZh, meta.SyncSummaryEn),
				ChangeSummary: wbText(locale, meta.ChangeSummaryZh, meta.ChangeSummaryEn),
				Clean:         meta.DirtyFiles == 0,
				SessionCount:  len(wt.Sessions),
				RunningCount:  running,
				ActiveShells:  meta.ActiveShells,
				Node:          meta.Node,
				Path:          meta.Path,
			})

			menuState := s.worktreeMenus[wt.ID]
			if menuState == nil {
				menuState = &menu.ActionMenuState{}
				s.worktreeMenus[wt.ID] = menuState
			}
			c.Key("wt-menu:" + wt.ID)
			sidebar.WorktreeActionMenu(c, menuState, sidebar.WorktreeMenuOptions{
				ObjectID:         wt.ID,
				Branch:           meta.Branch,
				BaseBranch:       meta.BaseBranch,
				Primary:          meta.Primary,
				DirtyFiles:       meta.DirtyFiles,
				UnmergedCommits:  meta.UnmergedCommits,
				RunningSessions:  running,
				HasRemote:        meta.HasRemote,
				HasUpstream:      meta.HasUpstream,
				PullRequestLabel: meta.PRLabel,
				ContextOnly:      true,
				OnAction: func(_ string, action sidebar.WorktreeMenuActionID) {
					s.worktreeNote = fmt.Sprintf("%s · %s", meta.Branch, action)
				},
			}, row)
		},
		OnSessionRow: func(c *ui.Context, _ sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
			meta, ok := s.sessions[sess.ID]
			if !ok {
				return
			}
			workers := make([]sidebar.SessionHoverWorker, 0, len(meta.Workers))
			for _, wk := range meta.Workers {
				workers = append(workers, sidebar.SessionHoverWorker{
					ID:      wk.ID,
					Title:   wk.Name,
					Runtime: status.RuntimeAgent,
					Tone:    wk.Tone,
					Detail:  wbText(locale, wk.SummaryZh, wk.SummaryEn),
				})
			}
			branch := meta.Branch
			if wt != nil && wt.Branch != "" {
				branch = wt.Branch
			}
			c.Key("sess-hover:" + sess.ID)
			sidebar.SessionHoverCard(c, row, sidebar.SessionHoverCardOptions{
				ID:             "sess:" + sess.ID,
				Scope:          s.hoverScope,
				ReduceMotion:   reduced,
				Program:        meta.ProviderName,
				ProgramIcon:    meta.ProviderIcon,
				Title:          sess.Title,
				Runtime:        meta.Runtime,
				Status:         sess.Status,
				StatusSummary:  wbText(locale, meta.WorkingStatusZ, meta.WorkingStatusE),
				WorktreeBranch: branch,
				Fields: []sidebar.SessionHoverField{
					{Label: wbText(locale, "模型", "Model"), Value: meta.ModelLabel},
					{Label: wbText(locale, "上下文", "Context"), Value: fmt.Sprintf("%s (%dK)", meta.ContextPct, meta.TokensUsed/1000)},
					{Label: wbText(locale, "节点", "Node"), Value: meta.Node},
				},
				Workers:         workers,
				ActiveWorkers:   sess.ActiveWorkers,
				FamilyWorkers:   len(meta.Workers),
				OpenFamilyLabel: wbText(locale, "打开工作链浮层", "Open worker chain"),
				OnOpenFamily: func() {
					s.openSession(sess.ID)
					s.cardsClosed = false
				},
			})
		},
	}).FillHeight().Background(railBg)
}
