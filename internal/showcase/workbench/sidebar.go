package workbench

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) renderNavSidebar(c *ui.Context, locale string, bg ui.Color, reduced bool, host Host) {
	d := &s.nav
	projects, filtering := d.filter.FilterProjects(d.projects, d.showWorktrees)
	attnCount := sidebar.AttentionCount(d.projects)

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(bg).
		Label(wbText(locale, "左侧栏", "Navigation Sidebar")).
		Children(func() {
			// Row 1 (36 DIP): Brand entry aligned with right-wing header + Attention bell + Quick search.
			s.renderSidebarTopRow(c, locale, attnCount, reduced, host)

			// Row 2: Direct "New session" row aligned on the 16-DIP optical left edge.
			s.renderSidebarNewSessionRow(c, locale)

			// Body: Shared WorkspaceSectionBar (without duplicate search button) + full WorkspaceTree.
			headerFn := func(c *ui.Context) {
				sidebar.WorkspaceSectionBar(c, &d.filter, d.projects, sidebar.WorkspaceSectionBarOptions{
					AttentionCount:    attnCount,
					AttentionCountSet: true,
					HideSearchButton:  true,
					HideBottomBorder:  true,
					Padding:           [4]float32{theme.SpaceMicro, theme.SpaceTight, theme.SpaceHairline, theme.SpaceTight},
					Display: sidebar.WorkspaceDisplayPrefs{
						ShowWorktrees:      &d.showWorktrees,
						ShowWorktreeGuides: &d.showWorktreeGuides,
						ShowWorktreeNodes:  &d.showWorktreeNodes,
						ShowWorkerBadges:   &d.showWorkerBadges,
						ShowRuntimeTag:     &d.showRuntimeTag,
						HoverEnabled:       &d.hoverEnabled,
						RevealHighlight:    &d.revealHighlight,
					},
					ReduceMotion: reduced,
					OnNewProject: func() {
						d.createProject(locale)
					},
					OnNewSession: func() {
						d.createSessionInActiveTarget(locale)
					},
					OnExpandAll:   func() { d.expandAllWorktrees() },
					OnMarkAllRead: func() { d.markAllSessionsRead() },
				})
			}

			var footerFn func(*ui.Context)
			if filtering && len(projects) == 0 {
				footerFn = func(c *ui.Context) {
					sidebar.WorkspaceEmptyFilterFooter(c, &d.filter, sidebar.WorkspaceEmptyFilterOptions{
						ReduceMotion: reduced,
					})
				}
			}

			c.Key("wb-nav-tree")
			sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
				Label:              wbText(locale, "项目与会话", "Projects and sessions"),
				SelectedID:         d.selectedID,
				ShowWorktrees:      d.showWorktrees,
				RuntimeTagMode:     d.runtimeTagMode(),
				HideWorkerBadges:   !d.showWorkerBadges,
				HideWorktreeGuides: !d.showWorktreeGuides,
				HideWorktreeNodes:  !d.showWorktreeNodes,
				Jump:               sidebar.WorkspaceJumpOptions{Enabled: true, Modifier: ui.Alt},
				WorktreePeek:       sidebar.WorkspaceWorktreePeekOptions{Enabled: true, Modifier: ui.Alt | ui.Shift},
				AnimateChanges:     true,
				ReduceMotion:       reduced,
				Scroll:             &d.scroll,
				RevealID:           d.revealID,
				RevealSeq:          d.revealSeq,
				RevealHighlight:    d.revealHighlight,
				Header:             headerFn,
				Footer:             footerFn,
				OnSelectWorktree: func(_, wtID string) {
					d.selectID(wtID)
					s.showArchived = false
				},
				OnSelectSession: func(_, _, sessID string) {
					d.selectID(sessID)
					d.markSessionRead(sessID)
					s.showArchived = false
				},
				OnProjectTail: func(c *ui.Context, project sidebar.WorkspaceProject, row ui.Element) {
					c.Key("proj-new")
					label := wbText(locale, "新建会话", "New session")
					sidebar.RowAction(c, row, label, icons.MessageSquarePlus()).
						Label(label + " · " + project.Label).
						OnClick(func() {
							s.showArchived = false
							d.filter.AttentionOnly = false
							d.createSessionInTarget(locale, project.ID, "")
						})
				},
				OnWorktreeTail: func(c *ui.Context, project sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
					c.Key("wt-open")
					openLabel := wbText(locale, "打开现场", "Open workspace")
					sidebar.RowAction(c, row, openLabel, icons.AppWindow()).
						Label(openLabel + " · " + wt.Branch).
						OnClick(func() {
							s.showArchived = false
							d.selectID(wt.ID)
						})

					c.Key("wt-new")
					newLabel := wbText(locale, "新建会话", "New session")
					sidebar.RowAction(c, row, newLabel, icons.MessageSquarePlus()).
						Label(newLabel + " · " + wt.Branch).
						OnClick(func() {
							s.showArchived = false
							d.filter.AttentionOnly = false
							d.createSessionInTarget(locale, project.ID, wt.ID)
						})
				},
				OnSessionTail: func(c *ui.Context, _ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
					st := d.archives[sess.ID]
					if st == nil {
						st = new(button.UndoButtonState)
						d.archives[sess.ID] = st
					}
					primary := wbText(locale, "归档", "Archive")
					c.Key("archive-action")
					archive := button.UndoButton(c, st, primary, button.UndoButtonOptions{
						Style:        button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: reduced},
						Icon:         icons.Archive(),
						UndoLabel:    wbText(locale, "撤销", "Undo") + " · " + sess.Title,
						SuccessLabel: wbText(locale, "已归档", "Archived") + " · " + sess.Title,
						OnCommit: func(ticket uint64) {
							if st.Complete(ticket, nil) {
								d.archived[sess.ID] = true
								if d.selectedID == sess.ID {
									d.selectFallback()
								}
							}
						},
					})
					if st.Phase() == button.UndoIdle {
						archive.Label(primary + " · " + sess.Title)
					}
					active := st.Phase() != button.UndoIdle
					el := sidebar.StyleRowAction(row, archive, active)
					el.Absolute().Top(0).Left(0).Right(0).Bottom(0)
					if st.Settled() {
						c.After(1)
					}
					return active
				},
				OnWorktreeRow: func(c *ui.Context, proj sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
					menuState := d.worktreeMenuState(wt.ID)
					menuOpen := menuState.Open || menuState.ContextOpen
					hoveredOrFocused := row.Hovered() || row.FocusVisible() || row.FocusWithin()
					activeHover := d.hoverEnabled && !menuOpen && (d.hoverScope.ActiveID() == wt.ID || hoveredOrFocused)

					var origWT *sidebar.WorkspaceWorktree
					if activeHover || menuOpen || hoveredOrFocused {
						origWT = d.findWorktreeByID(wt.ID)
						if origWT == nil {
							origWT = &wt
						}
					}

					hoverOpts := sidebar.WorktreeHoverCardOptions{
						ID:           wt.ID,
						Scope:        &d.hoverScope,
						Placement:    sidebar.HoverPlacementEndStart,
						OpenDelay:    hovercard.SlowOpenDelay,
						WarmDelay:    hovercard.SlowWarmDelay,
						Disabled:     !d.hoverEnabled || menuOpen,
						ReduceMotion: reduced,
						Branch:       wt.Branch,
					}
					if activeHover && origWT != nil {
						meta := d.ensureWorktreeMeta(*origWT)
						hoverOpts.SyncSummary = fmt.Sprintf("↑%d · ↓%d · %s", meta.ahead, meta.behind, meta.baseRef)
						hoverOpts.ChangeSummary = wbText(locale, "干净", "Clean")
						if meta.dirtyFiles > 0 {
							hoverOpts.ChangeSummary = fmt.Sprintf(wbText(locale, "%d 处未提交改动", "%d uncommitted"), meta.dirtyFiles)
						}
						hoverOpts.Clean = meta.dirtyFiles == 0
						hoverOpts.SessionCount = len(origWT.Sessions)
						hoverOpts.RunningCount = worktreeRunningCount(*origWT)
						hoverOpts.ActiveShells = meta.activeShells
						hoverOpts.Node = meta.node
						hoverOpts.Path = meta.path
					}
					c.Key("wt-hover:" + wt.ID)
					sidebar.WorktreeHoverCard(c, row, hoverOpts)

					c.Key("wt-ctx-menu:" + wt.ID)
					if !menuOpen && !hoveredOrFocused {
						menu.ActionMenu(c, menuState, menu.ActionMenuOptions{
							ObjectID:    wt.ID,
							ContextOnly: true,
						}, row)
						return
					}
					meta := d.ensureWorktreeMeta(*origWT)
					wtOpts := sidebar.WorktreeMenuOptions{
						ObjectID:         origWT.ID,
						Branch:           origWT.Branch,
						BaseBranch:       meta.baseRef,
						Primary:          origWT.Primary,
						Ahead:            meta.ahead,
						Behind:           meta.behind,
						DirtyFiles:       meta.dirtyFiles,
						UnmergedCommits:  meta.unmergedCommits,
						RunningSessions:  worktreeRunningCount(*origWT),
						HasRemote:        meta.hasRemote,
						HasUpstream:      meta.hasUpstream,
						PullRequestLabel: meta.prURL,
						Locked:           meta.locked,
						ContextOnly:      true,
						OnAction: func(_ string, action sidebar.WorktreeMenuActionID) {
							if removed, sessIDs := d.handleWorktreeAction(c, locale, proj.ID, origWT.ID, action); removed {
								s.retireB1Worktree(origWT.ID, sessIDs)
							}
						},
					}
					items := sidebar.WorktreeMenuItems(c, wtOpts)
					unavailableReason := wbText(locale, "暂未开放", "Unavailable in this view")
					for i := range items {
						switch sidebar.WorktreeMenuActionID(items[i].ID) {
						case sidebar.WorktreeActionViewDiff,
							sidebar.WorktreeActionOpenTerminal,
							sidebar.WorktreeActionPullRequest,
							sidebar.WorktreeActionAskAI,
							sidebar.WorktreeActionRenameBranch:
							if !items[i].Disabled {
								items[i].Disabled = true
								items[i].Reason = unavailableReason
							}
						}
					}
					menu.ActionMenu(c, menuState, menu.ActionMenuOptions{
						ObjectID:    origWT.ID,
						Title:       origWT.Branch,
						Detail:      sidebar.WorktreeMenuHeaderDetail(c, wtOpts),
						HeaderIcon:  icons.GitBranch(),
						ContextOnly: true,
						Actions:     items,
					}, row)
				},
				OnSessionRow: func(c *ui.Context, proj sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
					if sess.Exiting {
						return
					}
					menuState := d.sessionMenuState(sess.ID)
					menuOpen := menuState.Open || menuState.ContextOpen
					hoveredOrFocused := row.Hovered() || row.FocusVisible() || row.FocusWithin()
					wtID, branch := "", ""
					if wt != nil {
						wtID, branch = wt.ID, wt.Branch
					}
					hoverOpts := sidebar.SessionHoverCardOptions{
						ID:             sess.ID,
						Scope:          &d.hoverScope,
						Placement:      sidebar.HoverPlacementEndStart,
						OpenDelay:      hovercard.SlowOpenDelay,
						WarmDelay:      hovercard.SlowWarmDelay,
						Disabled:       !d.hoverEnabled || menuOpen,
						ReduceMotion:   reduced,
						ProgramIcon:    sess.ProviderIcon,
						Title:          sess.Title,
						Runtime:        sess.Runtime,
						Status:         sess.Status,
						WorktreeBranch: branch,
						ActiveWorkers:  sess.ActiveWorkers,
					}
					if d.hoverEnabled && !menuOpen && (d.hoverScope.ActiveID() == sess.ID || hoveredOrFocused) {
						meta := d.ensureSessionMeta(locale, sess, wt)
						hoverOpts.Program = meta.program
						hoverOpts.Fields = meta.fields
						hoverOpts.Workers = meta.workers
						hoverOpts.FamilyWorkers = meta.familyWorkers
					}
					c.Key("sess-hover:" + sess.ID)
					sidebar.SessionHoverCard(c, row, hoverOpts)

					c.Key("sess-ctx-menu:" + sess.ID)
					if !menuOpen && !hoveredOrFocused {
						menu.ActionMenu(c, menuState, menu.ActionMenuOptions{
							ObjectID:    sess.ID,
							ContextOnly: true,
						}, row)
						return
					}
					sidebar.SessionActionMenu(c, menuState, sidebar.SessionMenuOptions{
						ObjectID:    sess.ID,
						Title:       sess.Title,
						HeaderIcon:  sess.ProviderIcon,
						Tone:        sess.Status.Tone,
						Unread:      sess.Status.Unread,
						ContextOnly: true,
						OnAction: func(_ string, action sidebar.SessionMenuActionID) {
							if d.handleSessionAction(locale, proj.ID, wtID, sess, action) {
								s.retireB1Session(sess.ID)
							}
						},
					}, row)
				},
			}).Grow(1).MinHeight(0)

			// Bottom archived sessions entry aligned with the rail bottom utility band.
			s.renderSidebarArchivedRow(c, locale)
		})
}

func (s *State) renderSidebarArchivedRow(c *ui.Context, locale string) {
	tok := theme.TokensOf(c)
	count := s.nav.archivedCount()
	hairline := tok.Mode != theme.AppearanceLight
	ui.Column(c).FillWidth().Shrink(0).Children(func() {
		divider.Divider(c, divider.Options{Hairline: hairline})
		ui.Row(c).FillWidth().Height(shellFooterHeight).Shrink(0).Padding(0, theme.SpaceTight).AlignItems(ui.Center).Children(func() {
			c.Key("wb-nav-archived")
			var trailing func(*ui.Context)
			if count > 0 {
				trailing = func(c *ui.Context) {
					ink := tok.Text.Muted
					if s.showArchived {
						ink = tok.Selection.Text
					}
					ui.Text(c, fmt.Sprintf("%d", count)).
						FontSize(tok.Typography.Caption).FontFeatures("tnum").
						TextColor(ink).SingleLine().Shrink(0).AccessHidden(true)
				}
			}
			sidebar.ActionRow(c, wbText(locale, "已归档", "Archived"), icons.Archive(), sidebar.ActionRowOptions{
				Selected: s.showArchived,
				Trailing: trailing,
				OnClick: func() {
					s.showArchived = !s.showArchived
				},
			})
		})
	})
}

func (s *State) renderSidebarTopRow(c *ui.Context, locale string, attnCount int, reduced bool, host Host) {
	tok := theme.TokensOf(c)
	d := &s.nav

	ui.Row(c).FillWidth().Height(shellHeaderHeight).Shrink(0).
		Padding(0, theme.SpaceTight).
		AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
		brandBtn := button.Button(c.Key("wb-brand-logo"), "MilaCode", button.Options{
			Style: button.Style{
				Variant:      button.Quiet,
				Size:         button.Compact,
				ReduceMotion: reduced,
			},
			Content: func() {
				ui.Text(c, "MilaCode").
					FontSize(tok.Typography.Body).FontWeight(700).
					TextColor(tok.Text.Primary).SingleLine().AccessHidden(true)
			},
		})
		if host.OnExit != nil {
			brandBtn.Tooltip(wbText(locale, "返回 Mila UI 展厅", "Back to Mila UI gallery")).
				OnClick(host.OnExit)
		}

		// Open titlebar space remains draggable for native desktop windows.
		ui.Box(c).Grow(1).MinWidth(0).FillHeight().DragWindow()

		ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
			// Attention / Priority animated bell toggle with rolling numeric badge.
			attnActive := d.filter.AttentionOnly
			attnLabel := wbText(locale, "待关注", "Priority")
			attnTooltip := attnLabel
			if attnCount > 0 {
				attnTooltip = fmt.Sprintf("%s (%d)", attnLabel, attnCount)
			}
			c.Key("wb-nav-attention")
			notificationcenter.BellButton(c, notificationcenter.BellButtonOptions{
				Count:        attnCount,
				Active:       attnActive,
				Label:        attnLabel,
				Tooltip:      attnTooltip,
				Size:         button.Small,
				Variant:      button.Quiet,
				ReduceMotion: reduced,
				OnClick: func() {
					d.filter.AttentionOnly = !d.filter.AttentionOnly
				},
			})

			// Global search & command palette trigger (Cmd/Ctrl+K).
			searchLabel := wbText(locale, "搜索", "Search")
			c.Key("wb-nav-search")
			button.IconButton(c, searchLabel, icons.Search(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				Selected:     s.palette.Open,
				ReduceMotion: reduced,
			}).Tooltip(wbText(locale, "搜索 (Ctrl+K)", "Search (Ctrl+K)")).OnClick(func() {
				s.openCommandPalette()
			})
		})
	})
}

func (s *State) renderSidebarNewSessionRow(c *ui.Context, locale string) {
	d := &s.nav
	ui.Box(c).FillWidth().Shrink(0).Padding(theme.SpaceHairline, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight).Children(func() {
		c.Key("wb-nav-new-session")
		sidebar.ActionRow(c, wbText(locale, "新会话", "New session"), icons.SquarePen(), sidebar.ActionRowOptions{
			OnClick: func() {
				s.showArchived = false
				d.filter.AttentionOnly = false
				d.createSessionInActiveTarget(locale)
			},
		})
	})
}
