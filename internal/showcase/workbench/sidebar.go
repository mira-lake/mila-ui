package workbench

import (
	"fmt"
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) renderNavSidebar(c *ui.Context, locale string, bg ui.Color, reduced bool, host Host) {
	d := &s.nav
	baseProjects := d.visibleProjects()
	projects, filtering := d.filter.FilterProjects(baseProjects, d.prefs)
	attnCount := sidebar.AttentionCount(baseProjects)

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(bg).
		Label(wbText(locale, "左侧栏", "Navigation Sidebar")).
		Children(func() {
			// Row 1 (36 DIP): Brand entry aligned with right-wing header + Attention bell + Quick search.
			s.renderSidebarTopRow(c, locale, attnCount, reduced, host)

			// Collapsible Bot placeholder section above Projects.
			s.renderSidebarBotSection(c, locale, reduced)

			// Body: Shared collapsible WorkspaceSectionBar (stable identity across collapse) + WorkspaceTree.
			c.Key("wb-nav-projects-header")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() {
				sidebar.WorkspaceSectionBar(c, &d.filter, baseProjects, sidebar.WorkspaceSectionBarOptions{
					AttentionCount:    attnCount,
					AttentionCountSet: true,
					HideSearchButton:  true,
					HideBottomBorder:  true,
					Padding:           [4]float32{theme.SpaceMicro, theme.SpaceTight, theme.SpaceHairline, theme.SpaceTight},
					Prefs:             &d.prefs,
					OnPrefsChange:     d.applyPrefsChange,
					Collapsible:       true,
					CollapsedCount:    len(projects),
					CollapsedCountSet: true,
					DisplayControls: sidebar.WorkspaceDisplayControls{
						Worktrees:       true,
						WorktreeGuides:  true,
						WorktreeNodes:   true,
						WorkerBadges:    true,
						RuntimeTag:      true,
						HoverCard:       true,
						RevealHighlight: true,
					},
					ReduceMotion: reduced,
					OnManage: func() {
						s.openProjectsManager(locale)
					},
					OnNewProject: func() {
						s.openNewProjectDialog(locale)
					},
					OnNewSession: func() {
						s.openNewSession(locale, "", "")
					},
					OnExpandAll:   func() { d.expandAllWorktrees() },
					OnMarkAllRead: func() { d.markAllSessionsRead() },
				})
			})

			if d.prefs.SectionCollapsed {
				ui.Box(c).FillWidth().Grow(1).MinHeight(0)
			} else {
				var footerFn func(*ui.Context)
				if filtering && len(projects) == 0 {
					footerFn = func(c *ui.Context) {
						sidebar.WorkspaceEmptyFilterFooter(c, &d.filter, sidebar.WorkspaceEmptyFilterOptions{
							Prefs:         &d.prefs,
							OnPrefsChange: d.applyPrefsChange,
							ReduceMotion:  reduced,
						})
					}
				}

				c.Key("wb-nav-tree")
				sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
					Label:              wbText(locale, "项目与会话", "Projects and sessions"),
					SelectedID:         d.selectedID,
					ShowWorktrees:      d.prefs.ShowWorktrees(),
					RuntimeTagMode:     d.runtimeTagMode(),
					HideWorkerBadges:   !d.prefs.ShowWorkerBadges(),
					HideWorktreeGuides: !d.prefs.ShowWorktreeGuides(),
					HideWorktreeNodes:  !d.prefs.ShowWorktreeNodes(),
					Jump:               sidebar.WorkspaceJumpOptions{Enabled: true, Modifier: ui.Alt},
					WorktreePeek:       sidebar.WorkspaceWorktreePeekOptions{Enabled: true, Modifier: ui.Alt | ui.Shift},
					AnimateChanges:     true,
					DisableReorder:     filtering,
					ReduceMotion:       reduced,
					Scroll:             &d.scroll,
					RevealID:           d.revealID,
					RevealSeq:          d.revealSeq,
					RevealHighlight:    d.prefs.RevealHighlight(),
					Footer:             footerFn,
					OnProjectToggle:    d.handleProjectToggle,
					OnWorktreeToggle:   d.handleWorktreeToggle,
					// FilterProjects preserves project and worktree slice order;
					// only sessions are auto-sorted under Name/Status.
					OnReorderProject: func(projectID string, toIndex int) {
						d.reorderVisibleProject(projects, projectID, toIndex)
					},
					OnReorderWorktree: func(projectID, worktreeID string, toIndex int) {
						d.reorderWorktree(projectID, worktreeID, toIndex)
					},
					OnReorderSession: func(projectID, worktreeID, sessionID string, toIndex int) {
						d.reorderSessionFromView(projects, projectID, worktreeID, sessionID, toIndex)
					},
					OnSelectWorktree: func(_, wtID string) {
						d.selectID(wtID)
						s.showArchived = false
						s.leaveProjectsManager()
						s.closeNewSession()
					},
					OnSelectSession: func(_, _, sessID string) {
						d.selectID(sessID)
						d.markSessionRead(sessID)
						s.showArchived = false
						s.leaveProjectsManager()
						s.closeNewSession()
					},
					OnProjectTail: func(c *ui.Context, project sidebar.WorkspaceProject, row ui.Element) {
						c.Key("proj-new")
						label := wbText(locale, "新建会话", "New session")
						sidebar.RowAction(c, row, label, icons.MessageSquarePlus()).
							Label(label + " · " + project.Label).
							OnClick(func() {
								s.openNewSession(locale, project.ID, "")
							})
					},
					OnWorktreeTail: func(c *ui.Context, project sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
						c.Key("wt-open")
						openLabel := wbText(locale, "打开现场", "Open workspace")
						sidebar.RowAction(c, row, openLabel, icons.AppWindow()).
							Label(openLabel + " · " + wt.Branch).
							OnClick(func() {
								s.showArchived = false
								s.leaveProjectsManager()
								s.closeNewSession()
								d.selectID(wt.ID)
							})

						c.Key("wt-new")
						newLabel := wbText(locale, "新建会话", "New session")
						sidebar.RowAction(c, row, newLabel, icons.MessageSquarePlus()).
							Label(newLabel + " · " + wt.Branch).
							OnClick(func() {
								s.openNewSession(locale, project.ID, wt.ID)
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
						hoverEnabled := d.prefs.HoverEnabled()
						activeHover := hoverEnabled && !menuOpen && (d.hoverScope.ActiveID() == wt.ID || hoveredOrFocused)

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
							Disabled:     !hoverEnabled || menuOpen,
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
								switch action {
								case sidebar.WorktreeActionNewSession:
									s.openNewSession(locale, proj.ID, origWT.ID)
									return
								case sidebar.WorktreeActionOpenWorkspace:
									s.showArchived = false
									s.leaveProjectsManager()
									s.closeNewSession()
								}
								if removed, sessIDs := d.handleWorktreeAction(c, locale, proj.ID, origWT.ID, action); removed {
									s.retireB1Worktree(origWT.ID, sessIDs)
									s.syncRemovedWorktree(proj.ID, origWT.ID)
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
						hoverEnabled := d.prefs.HoverEnabled()
						hoverOpts := sidebar.SessionHoverCardOptions{
							ID:             sess.ID,
							Scope:          &d.hoverScope,
							Placement:      sidebar.HoverPlacementEndStart,
							OpenDelay:      hovercard.SlowOpenDelay,
							WarmDelay:      hovercard.SlowWarmDelay,
							Disabled:       !hoverEnabled || menuOpen,
							ReduceMotion:   reduced,
							ProgramIcon:    sess.ProviderIcon,
							Title:          sess.Title,
							Runtime:        sess.Runtime,
							Status:         sess.Status,
							WorktreeBranch: branch,
							ActiveWorkers:  sess.ActiveWorkers,
						}
						if hoverEnabled && !menuOpen && (d.hoverScope.ActiveID() == sess.ID || hoveredOrFocused) {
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
								if action == sidebar.SessionActionOpen {
									s.showArchived = false
									s.leaveProjectsManager()
									s.closeNewSession()
								}
								if d.handleSessionAction(locale, proj.ID, wtID, sess, action) {
									s.retireB1Session(sess.ID)
								}
							},
						}, row)
					},
				}).Grow(1).MinHeight(0)
			}

			// Bottom archived sessions entry aligned with the rail bottom utility band.
			s.renderSidebarArchivedRow(c, locale)
		})
}

func (s *State) renderSidebarArchivedRow(c *ui.Context, locale string) {
	count := s.nav.archivedCount()
	c.Key("wb-nav-footer")
	sidebar.Footer(c, sidebar.FooterOptions{
		Height: shellFooterHeight,
		Content: func(c *ui.Context) {
			c.Key("wb-nav-archived")
			sidebar.ActionRow(c, wbText(locale, "已归档", "Archived"), icons.Archive(), sidebar.ActionRowOptions{
				Selected:  s.showArchived,
				Height:    28,
				Count:     count,
				ShowCount: count > 0,
				OnClick: func() {
					s.showArchived = !s.showArchived
					if s.showArchived {
						s.leaveProjectsManager()
						s.closeNewSession()
						s.dismissB1Transient()
					}
				},
			})
		},
	})
}

func (s *State) renderSidebarTopRow(c *ui.Context, locale string, attnCount int, reduced bool, host Host) {
	tok := theme.TokensOf(c)
	d := &s.nav
	bodySize := tok.Typography.Body
	primaryInk := tok.Text.Primary

	c.Key("wb-nav-header")
	sidebar.Header(c, sidebar.HeaderOptions{
		Height: shellHeaderHeight,
		Leading: func(c *ui.Context) {
			brandBtn := button.Button(c.Key("wb-brand-logo"), "MilaCode", button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Compact,
					ReduceMotion: reduced,
				},
				Content: func() {
					ui.Text(c, "MilaCode").
						FontSize(bodySize).FontWeight(700).
						TextColor(primaryInk).SingleLine().AccessHidden(true)
				},
			})
			if host.OnExit != nil {
				brandBtn.Tooltip(wbText(locale, "返回 Mila UI 展厅", "Back to Mila UI gallery")).
					OnClick(host.OnExit)
			}
		},
		Trailing: func(c *ui.Context) {
			// Attention / Priority animated bell toggle with rolling numeric badge.
			attnActive := d.prefs.AttentionOnly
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
					d.prefs.AttentionOnly = !d.prefs.AttentionOnly
					if d.prefs.AttentionOnly {
						d.prefs.SectionCollapsed = false
					}
					d.notifyPrefsChange()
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
		},
	})
}

func wbSectionPassThrough(float32, float32, ui.Rect) bool { return false }

// renderSidebarBotSection renders an intentional workbench-only placeholder
// section for previewing overall sidebar layout while the Bot navigation model
// and workflows remain unsettled.
//
// Special-case boundary: this inline implementation is deliberately not
// extracted as a public ui/sidebar component yet and must NOT be copied as a
// template for other workbench sections. General sections and controls should
// compose or extend shared public ui/* components (such as
// sidebar.WorkspaceSectionBar) instead of writing one-off inline layouts.
func (s *State) renderSidebarBotSection(c *ui.Context, locale string, reduced bool) {
	d := &s.nav
	tok := theme.TokensOf(c)
	secondaryInk := tok.Text.Secondary
	primaryInk := tok.Text.Primary
	mutedInk := tok.Text.Muted
	faintInk := tok.Text.Faint
	captionSize := tok.Typography.Caption
	isBlack := tok.Mode == theme.AppearanceBlack
	ghostHover := tok.Action.GhostHover
	ghostBorderHover := tok.Action.GhostBorderHover
	controlRadius := tok.Radius.Control
	rtl := c.Direction() == ui.RightToLeft
	reducedMotion := motion.Reduced(c, reduced)

	collapsed := d.botsCollapsed
	targetAngle := float32(0)
	if collapsed {
		targetAngle = -90
		if rtl {
			targetAngle = 90
		}
	}

	c.Key("wb-nav-bots")
	ui.Column(c).FillWidth().MinWidth(0).Shrink(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
			Padding(theme.SpaceMicro, theme.SpaceTight, theme.SpaceHairline, theme.SpaceTight).Children(func() {
			var head ui.Element
			var chevSlot ui.Element
			rowBox := ui.Grid(c.Key("wb-bot-header")).Columns(1).FillWidth().MinWidth(0).Height(30).Radius(controlRadius)
			rowHovered := rowBox.Hovered()

			rowBox.Children(func() {
				c.Key("wb-bot-collapse")
				head = button.Button(c, "Bot", button.Options{
					Style: button.Style{
						Variant:      button.Quiet,
						Size:         button.Small,
						ReduceMotion: reduced,
					},
					Content: func() {},
				}).ColumnStart(1).RowStart(1).FillWidth().Height(30).Padding(0).
					Expanded(!collapsed).OnClick(func() {
					d.botsCollapsed = !d.botsCollapsed
				})
				if rowHovered && !head.Hovered() {
					if isBlack {
						rowBox.Border(theme.BorderWidthBase, ghostBorderHover)
					} else {
						rowBox.Background(ghostHover)
					}
				}

				headKeyFocused := head.Valid() && head.FocusVisible()
				titleInk := secondaryInk
				if rowHovered || headKeyFocused {
					titleInk = primaryInk
				}
				chevInk := faintInk
				if rowHovered || headKeyFocused {
					chevInk = mutedInk
				}

				face := ui.Row(c.Key("wb-bot-content")).ColumnStart(1).RowStart(1).
					FillWidth().MinWidth(0).Height(30).
					PaddingStart(theme.SpaceTight).PaddingEnd(1).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.SpaceMicro).
					HitTest(wbSectionPassThrough)

				face.Children(func() {
					ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(theme.SpaceMicro).
						HitTest(wbSectionPassThrough).Children(func() {
						ui.Text(c, "Bot").
							FontSize(captionSize).FontWeight(600).
							TextColor(titleInk).SingleLine().Ellipsis("…").
							IgnoreInput(true).AccessHidden(true)

						chevSlot = ui.Box(c.Key("wb-bot-chev")).Size(theme.IconMicro, theme.IconMicro).Shrink(0).Center().IgnoreInput(true).AccessHidden(true)
						chevSlot.Children(func() {
							angle := targetAngle
							if !reducedMotion {
								angle = chevSlot.AnimateTo("wb-bot-chev-angle", targetAngle, ui.Animation{Duration: theme.DurationNormal})
							}
							ui.Icon(c, icons.ChevronDown()).Size(theme.IconMicro, theme.IconMicro).Rotate(angle).TextColor(chevInk).IgnoreInput(true).AccessHidden(true)
						})
						if !collapsed && !rowHovered && !headKeyFocused {
							chevSlot.Opacity(0)
						}
						if collapsed && len(d.bots) > 0 {
							ui.Text(c, strconv.Itoa(len(d.bots))).
								FontSize(captionSize).FontFeatures("tnum").
								TextColor(chevInk).SingleLine().Shrink(0).IgnoreInput(true).AccessHidden(true)
						}

						manageLabel := wbText(locale, "管理 Bot", "Manage bots")
						c.Key("wb-bot-manage")
						manageBtn := button.IconButton(c, manageLabel, icons.ArrowUpRight(), button.Style{
							Variant:      button.Quiet,
							Size:         button.Compact,
							ReduceMotion: reduced,
						}).Tooltip(manageLabel).OnClick(func() {})
						applyMutedSectionButtonInk(manageBtn, faintInk, primaryInk)
						visible := rowHovered || headKeyFocused || manageBtn.Focused() || manageBtn.FocusVisible()
						if visible && chevSlot.Valid() {
							chevSlot.Opacity(1)
						}
						manageBtn.IgnoreInput(!visible)
						if !visible {
							manageBtn.Opacity(0)
						}
						if head.Valid() && head.Focused() && manageBtn.Valid() && !manageBtn.IsDisabled() {
							head.OnShortcut(0, ui.KeyTab, func() { manageBtn.IgnoreInput(false).Focus() })
						}
						if head.Valid() && manageBtn.Valid() {
							manageBtn.OnShortcut(ui.Shift, ui.KeyTab, func() { head.Focus() })
						}
					})

					ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).
						HitTest(wbSectionPassThrough).Children(func() {
						newBotLabel := wbText(locale, "新建 Bot", "New bot")
						c.Key("wb-bot-new")
						newBotBtn := button.IconButton(c, newBotLabel, icons.Plus(), button.Style{
							Variant:      button.Quiet,
							Size:         button.Small,
							ReduceMotion: reduced,
						}).Tooltip(newBotLabel).OnClick(func() {
							d.createBot()
						})
						applyMutedSectionButtonInk(newBotBtn, faintInk, primaryInk)
					})
				})
			})
		})

		if !collapsed {
			c.Key("wb-bot-list")
			ui.Column(c).FillWidth().MinWidth(0).Shrink(0).
				Padding(theme.SpaceTight, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight).
				Gap(theme.SpaceHairline).Children(func() {
				for i, name := range d.bots {
					c.Key(fmt.Sprintf("wb-bot-%d", i+1))
					sidebar.ActionRow(c, name, icons.Bot(), sidebar.ActionRowOptions{
						Height: 30,
					})
				}
			})
		}
	})
}

func applyMutedSectionButtonInk(b ui.Element, mutedInk, activeInk ui.Color) {
	if !b.Valid() || b.IsDisabled() {
		return
	}
	if b.Hovered() || b.Pressed() || b.FocusVisible() {
		b.TextColor(activeInk)
		return
	}
	b.TextColor(mutedInk)
}
