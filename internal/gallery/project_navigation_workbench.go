package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderNavWorkbenchPane(c *ui.Context, d *navWorkbenchDemo, openSettings func(), compact bool) {
	locale := c.Locale()
	d.init(locale)
	d.pruneSettledArchives()
	tok := theme.TokensFor(c.Theme())
	paneW, paneH := float32(340), float32(512)
	if compact {
		paneW, paneH = 290, 176
	}
	projects, filtering := d.visibleProjects()
	badgeTint := d.BadgeTintEdit.PreviewTint(d.BadgeTint)

	var headerFn func(*ui.Context)
	if !compact {
		headerFn = func(c *ui.Context) {
			renderNavWorkbenchTopBar(c, d, openSettings)
		}
	}
	var footerFn func(*ui.Context)
	if !compact && filtering && len(projects) == 0 {
		footerFn = func(c *ui.Context) {
			ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceGroup).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
				ui.Text(c, navWorkbenchCopy(locale, "EmptyFilterMessage")).
					FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Secondary)
				c.Key("wb-empty-clear")
				button.Button(c, navWorkbenchCopy(locale, "TopClearFilter"), button.Options{
					Icon:  icons.RotateCcw(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
				}).OnClick(func() { d.clearFilters() })
			})
		}
	}

	pane := sidebar.WorkspaceTree(c, projects, sidebar.WorkspaceTreeOptions{
		Label:               navWorkbenchCopy(locale, "Name"),
		SelectedID:          d.SelectedID,
		ShowWorktrees:       d.ShowWorktrees,
		RuntimeTagMode:      d.runtimeTagMode(),
		HideWorkerBadges:    !d.ShowWorkerBadges,
		BadgeTint:           badgeTint,
		StatusDotSemantics:  d.dotSemantics(),
		StatusDotSaturation: d.dotSaturation(),
		HideWorktreeGuides:  !d.ShowWorktreeGuides,
		HideWorktreeNodes:   !d.ShowWorktreeNodes,
		Jump: sidebar.WorkspaceJumpOptions{
			Enabled:     !compact && d.JumpEnabled,
			Modifier:    d.jumpModifier(),
			ForceActive: !compact && d.JumpSimulated,
		},
		WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
			Enabled:     !compact && d.WorktreePeekEnabled,
			Modifier:    d.worktreePeekModifier(),
			ForceActive: !compact && d.WorktreePeekSimulated,
		},
		AnimateChanges: true,
		ReduceMotion:   d.Reduced || compact,
		Scroll:         &d.Scroll,
		RevealID:       d.RevealID,
		RevealSeq:      d.RevealSeq,
		Header:         headerFn,
		Footer:         footerFn,
		OnSelectWorktree: func(_, wtID string) {
			d.SelectedID = wtID
			d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedWorktree"), wtID)
		},
		OnSelectSession: func(_, _, sID string) {
			d.SelectedID = sID
			d.markSessionRead(sID)
			d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedSession"), sID)
		},
		OnProjectTail: func(c *ui.Context, project sidebar.WorkspaceProject, row ui.Element) {
			if compact {
				return
			}
			c.Key("proj-new")
			label := projectNavigationText(locale, "new")
			sidebar.RowAction(c, row, label, icons.MessageSquarePlus()).
				Label(label + " · " + project.Label).
				OnClick(func() { d.createSessionInTarget(locale, project.ID, "") })
		},
		OnWorktreeTail: func(c *ui.Context, project sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
			if compact {
				return
			}
			c.Key("wt-open")
			openLabel := navWorkbenchCopy(locale, "OpenWorktreeAction")
			sidebar.RowAction(c, row, openLabel, icons.AppWindow()).
				Label(openLabel + " · " + wt.Branch).
				OnClick(func() {
					d.SelectedID = wt.ID
					d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedWorktree"), wt.Branch)
				})
			c.Key("wt-new")
			newLabel := projectNavigationText(locale, "new")
			sidebar.RowAction(c, row, newLabel, icons.MessageSquarePlus()).
				Label(newLabel + " · " + wt.Branch).
				OnClick(func() { d.createSessionInTarget(locale, project.ID, wt.ID) })
		},
		OnSessionTail: func(c *ui.Context, _ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
			if compact {
				return false
			}
			st := d.Archives[sess.ID]
			if st == nil {
				st = new(button.UndoButtonState)
				d.Archives[sess.ID] = st
			}
			primary := projectNavigationText(locale, "archive")
			c.Key("archive-action")
			archive := button.UndoButton(c, st, primary, button.UndoButtonOptions{
				Style:        button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
				Icon:         icons.Archive(),
				UndoLabel:    projectNavigationText(locale, "undo") + " · " + sess.Title,
				SuccessLabel: projectNavigationText(locale, "archived") + " · " + sess.Title,
				OnCommit: func(ticket uint64) {
					if st.Complete(ticket, nil) {
						d.Archived[sess.ID] = true
						d.LastEvent = fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), sess.Title)
						if d.SelectedID == sess.ID {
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
			if compact {
				return
			}
			origWT := d.findWorktreeByID(wt.ID)
			if origWT == nil {
				origWT = &wt
			}
			menuState := d.worktreeMenuState(origWT.ID)
			menuOpen := menuState.Open || menuState.ContextOpen
			hoveredOrFocused := row.Hovered() || row.FocusVisible() || row.FocusWithin()

			hoverOpts := sidebar.WorktreeHoverCardOptions{
				ID:           origWT.ID,
				Scope:        &d.HoverScope,
				Placement:    sidebar.HoverPlacementEndStart,
				OpenDelay:    hovercard.SlowOpenDelay,
				WarmDelay:    d.hoverWarmDelay(),
				Disabled:     !d.HoverEnabled || menuOpen,
				ReduceMotion: d.Reduced,

				Branch: origWT.Branch,
			}
			if d.HoverEnabled && !menuOpen && (d.HoverScope.ActiveID() == origWT.ID || hoveredOrFocused) {
				meta := d.ensureWorktreeMeta(*origWT)
				hoverOpts.SyncSummary = fmt.Sprintf("↑%d · ↓%d · %s", meta.Ahead, meta.Behind, meta.BaseRef)
				hoverOpts.ChangeSummary = navWorkbenchCopy(locale, "HoverCleanTree")
				if meta.DirtyFiles > 0 {
					hoverOpts.ChangeSummary = fmt.Sprintf("%d %s", meta.DirtyFiles, navWorkbenchCopy(locale, "HoverDirtySuffix"))
				}
				hoverOpts.Clean = meta.DirtyFiles == 0
				hoverOpts.SessionCount = len(origWT.Sessions)
				hoverOpts.RunningCount = workbenchWorktreeRunningCount(*origWT)
				hoverOpts.ActiveShells = meta.ActiveShellNames
				hoverOpts.Node = meta.Node
				hoverOpts.Path = meta.Path
			}
			c.Key("wt-hover:" + origWT.ID)
			sidebar.WorktreeHoverCard(c, row, hoverOpts)

			c.Key("wt-ctx-menu:" + origWT.ID)
			if !menuOpen && !hoveredOrFocused {
				menu.ActionMenu(c, menuState, menu.ActionMenuOptions{
					ObjectID:    origWT.ID,
					ContextOnly: true,
				}, row)
				return
			}
			meta := d.ensureWorktreeMeta(*origWT)
			sidebar.WorktreeActionMenu(c, menuState, sidebar.WorktreeMenuOptions{
				ObjectID:         origWT.ID,
				Branch:           origWT.Branch,
				BaseBranch:       meta.BaseRef,
				Primary:          origWT.Primary,
				Ahead:            meta.Ahead,
				Behind:           meta.Behind,
				DirtyFiles:       meta.DirtyFiles,
				UnmergedCommits:  meta.UnmergedCommits,
				RunningSessions:  workbenchWorktreeRunningCount(*origWT),
				HasRemote:        meta.HasRemote,
				HasUpstream:      meta.HasUpstream,
				PullRequestLabel: meta.PRURL,
				Locked:           meta.Locked,
				ContextOnly:      true,

				OnAction: func(_ string, action sidebar.WorktreeMenuActionID) {
					d.handleWorktreeAction(locale, proj.ID, *origWT, action)
				},
			}, row)
		},
		OnSessionRow: func(c *ui.Context, proj sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
			if compact || sess.Exiting {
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
				ID:           sess.ID,
				Scope:        &d.HoverScope,
				Placement:    sidebar.HoverPlacementEndStart,
				OpenDelay:    hovercard.SlowOpenDelay,
				WarmDelay:    d.hoverWarmDelay(),
				Disabled:     !d.HoverEnabled || menuOpen,
				ReduceMotion: d.Reduced,

				ProgramIcon:    sess.ProviderIcon,
				Title:          sess.Title,
				Runtime:        sess.Runtime,
				Status:         sess.Status,
				WorktreeBranch: branch,
				ActiveWorkers:  sess.ActiveWorkers,
				OnOpenFamily: func() {
					d.LastEvent = fmt.Sprintf("%s · %s", navHoverCopy(locale, "FamilyOpenedPrefix"), sess.Title)
				},
			}
			hoverOpts.Status.Semantics = d.dotSemantics()
			hoverOpts.Status.Saturation = d.dotSaturation()
			if d.HoverEnabled && !menuOpen && (d.HoverScope.ActiveID() == sess.ID || hoveredOrFocused) {
				meta := d.ensureSessionMeta(sess, wt)
				hoverOpts.Program = meta.Program
				hoverOpts.Fields = d.buildHoverFields(locale, meta.Values)
				hoverOpts.Workers = meta.Workers
				hoverOpts.FamilyWorkers = meta.FamilyWorkers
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
			hibLabel := navWorkbenchCopy(locale, "SessionMenuHibernate")
			hibIcon := icons.Moon()
			if sess.Status.Tone == status.SessionHibernated {
				hibLabel = navWorkbenchCopy(locale, "SessionMenuResume")
				hibIcon = icons.Play()
			}
			actions := []menu.ActionItem{
				{ID: "open", Label: navWorkbenchCopy(locale, "SessionMenuOpen"), Section: 0, LeadingIcon: icons.AppWindow(), Invoke: func(string) {
					d.handleSessionAction(locale, proj.ID, wtID, sess, "open")
				}},
				{ID: "fork", Label: navWorkbenchCopy(locale, "SessionMenuFork"), Command: "/fork", Section: 0, LeadingIcon: icons.GitFork(), Invoke: func(string) {
					d.handleSessionAction(locale, proj.ID, wtID, sess, "fork")
				}},
				{ID: "hibernate", Label: hibLabel, Section: 1, LeadingIcon: hibIcon, Invoke: func(string) {
					d.handleSessionAction(locale, proj.ID, wtID, sess, "hibernate")
				}},
				{ID: "mark-read", Label: navWorkbenchCopy(locale, "SessionMenuMarkRead"), Section: 1, LeadingIcon: icons.Check(), Disabled: !status.SessionHasUnread(sess.Status.Tone, sess.Status.Unread), Invoke: func(string) {
					d.handleSessionAction(locale, proj.ID, wtID, sess, "mark-read")
				}},
				{ID: "archive", Label: projectNavigationText(locale, "archive"), Command: "/archive", Section: 2, LeadingIcon: icons.Archive(), Invoke: func(string) {
					d.handleSessionAction(locale, proj.ID, wtID, sess, "archive")
				}},
				{ID: "delete", Label: menuCopy(locale, "HoldDelete"), Command: "/delete", Section: 2, Danger: true, HoldDuration: sidebar.DefaultWorktreeRemoveHoldDuration, LeadingIcon: icons.Trash2(), Invoke: func(string) {
					d.handleSessionAction(locale, proj.ID, wtID, sess, "delete")
				}},
			}
			menu.ActionMenu(c, menuState, menu.ActionMenuOptions{
				ObjectID:    sess.ID,
				Title:       sess.Title,
				Detail:      status.SessionStatusText(c, sess.Status.Tone),
				HeaderIcon:  sess.ProviderIcon,
				ContextOnly: true,

				Actions: actions,
			}, row)
		},
	}).Width(paneW).MaxWidthPercent(100).Height(paneH)
	paneBG := tok.Surface.Canvas
	if tok.Mode != theme.AppearanceBlack {
		paneBG = c.Theme().Background
	}
	pane.Background(paneBG).Radius(theme.TokensOf(c).Radius.Panel).Border(theme.BorderWidthBase, tok.Border.Subtle)
}

func navSortOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "recent", Label: navWorkbenchCopy(locale, "SortRecent")},
		{ID: "name", Label: navWorkbenchCopy(locale, "SortName")},
		{ID: "status", Label: navWorkbenchCopy(locale, "SortStatus")},
	}
}

func navDotSemanticsOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "full", Label: navWorkbenchCopy(locale, "DotSemFull")},
		{ID: "focused", Label: navWorkbenchCopy(locale, "DotSemFocused")},
	}
}

func navDotSaturationOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "standard", Label: navWorkbenchCopy(locale, "DotSatStandard")},
		{ID: "soft", Label: navWorkbenchCopy(locale, "DotSatSoft")},
		{ID: "mono", Label: navWorkbenchCopy(locale, "DotSatMono")},
	}
}

func navWorkbenchSource(d *navWorkbenchDemo) string {
	mode := d.runtimeTagMode()
	liveTint := d.BadgeTintEdit.PreviewTint(d.BadgeTint)
	dotSem := d.dotSemantics()
	dotSat := d.dotSaturation()
	key := navWorkbenchCodeKey{
		d.ShowWorktrees, d.ShowWorktreeGuides, d.ShowWorktreeNodes, d.ShowWorkerBadges, liveTint, mode,
		dotSem, dotSat, d.HoverEnabled, d.JumpEnabled, d.JumpModifier,
		d.WorktreePeekEnabled, d.WorktreePeekModifier, d.Reduced,
	}
	return d.code.get(key, func() string {
		modeExpr := "sidebar.RuntimeTagHover"
		switch mode {
		case sidebar.RuntimeTagAlways:
			modeExpr = "sidebar.RuntimeTagAlways"
		case sidebar.RuntimeTagHidden:
			modeExpr = "sidebar.RuntimeTagHidden"
		}
		tintLine := fmt.Sprintf("    BadgeTint: %s,", formatTintCodeExpr(liveTint))
		dotSemExpr := "status.SessionDotFull"
		if dotSem == status.SessionDotFocused {
			dotSemExpr = "status.SessionDotFocused"
		}
		dotSatExpr := "status.SessionDotStandard"
		switch dotSat {
		case status.SessionDotSoft:
			dotSatExpr = "status.SessionDotSoft"
		case status.SessionDotMonochrome:
			dotSatExpr = "status.SessionDotMonochrome"
		}
		jumpExpr := fmt.Sprintf("sidebar.WorkspaceJumpOptions{Enabled: %t}", d.JumpEnabled)
		switch d.JumpModifier {
		case "ctrl":
			jumpExpr = fmt.Sprintf("sidebar.WorkspaceJumpOptions{Enabled: %t, Modifier: ui.Ctrl}", d.JumpEnabled)
		case "ctrl-alt":
			jumpExpr = fmt.Sprintf("sidebar.WorkspaceJumpOptions{Enabled: %t, Modifier: ui.Ctrl | ui.Alt}", d.JumpEnabled)
		}
		wtPeekExpr := fmt.Sprintf("sidebar.WorkspaceWorktreePeekOptions{Enabled: %t}", d.WorktreePeekEnabled)
		if d.WorktreePeekModifier == "ctrl-shift" {
			wtPeekExpr = fmt.Sprintf("sidebar.WorkspaceWorktreePeekOptions{Enabled: %t, Modifier: ui.Ctrl | ui.Shift}", d.WorktreePeekEnabled)
		}
		return fmt.Sprintf(`sidebar.WorkspaceTree(c, visibleProjects, sidebar.WorkspaceTreeOptions{
    Label:               "Workspace Navigation",
    SelectedID:          model.SelectedID,
    ShowWorktrees:       %t,
    HideWorktreeGuides:  %t,
    HideWorktreeNodes:   %t,
    RuntimeTagMode:      %s,
    HideWorkerBadges:    %t,
%s
    StatusDotSemantics:  %s,
    StatusDotSaturation: %s,
    Jump:                %s,
    WorktreePeek:        %s,
    AnimateChanges:      true,
    ReduceMotion:        %t,
    Scroll:              &model.Scroll,
    Header:              renderSidebarTopBar, // quick search + composable view/filter menu
    OnWorktreeRow:       attachWorktreeHoverAndMenu,
    OnSessionRow:        attachSessionHoverAndMenu,
}).Width(340).Height(512)`,
			d.ShowWorktrees, !d.ShowWorktreeGuides, !d.ShowWorktreeNodes, modeExpr, !d.ShowWorkerBadges,
			tintLine, dotSemExpr, dotSatExpr, jumpExpr, wtPeekExpr, d.Reduced)
	})
}

func navWorkbenchTintReadout(locale string, tint theme.Tint) string {
	n := int(math.Round(float64(tint.Percent(theme.DefaultTintAmount))))
	if n <= 0 {
		return navWorkbenchCopy(locale, "BadgeTintMono")
	}
	switch {
	case n < 50:
		return fmt.Sprintf("%s %d%%", galleryText(locale, "callIconIntensitySoft"), n)
	case n < 85:
		return fmt.Sprintf("%s %d%%", galleryText(locale, "callIconIntensityStandard"), n)
	default:
		return fmt.Sprintf("%s %d%%", galleryText(locale, "callIconIntensityVivid"), n)
	}
}

func (s *State) openNavCatalogCode(code string) {
	if s.ThreadInfoNavigate != nil {
		s.ThreadInfoNavigate(code)
	}
}

func (s *State) projectNavigationWorkbenchSections() documentDetail {
	d := &s.NavWorkbench.Form
	if s.Browser.ModuleStageOnly {
		d = &s.NavWorkbench.Module
	}
	locale := s.locale
	d.init(locale)
	var feedback func(*ui.Context)
	if d.LastEvent != "" {
		feedback = func(c *ui.Context) {
			ui.Text(c, d.LastEvent).FontSize(theme.TokensOf(c).Typography.Caption).
				TextColor(theme.TokensFor(c.Theme()).Text.Secondary).Role(ui.RoleStatus)
		}
	}
	openFullSettings := func() { s.openNavCatalogCode("ProjectNavigation-05") }
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: navWorkbenchCopy(s.locale, "UsageTitle"),
			Preview: func(c *ui.Context, _ float32) {
				locale := c.Locale()
				ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
					renderNavWorkbenchPane(c, d, openFullSettings, false)
					ui.Text(c, navWorkbenchCopy(locale, "Hint")).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted)
				})
			},
			SettingsTitle: navWorkbenchCopy(s.locale, "DebugControlsTitle"),
			Settings: func(c *ui.Context) {
				renderNavWorkbenchSideControls(c, d, openFullSettings)
			},
			Feedback: feedback,
		}},
		Code: navWorkbenchSource(d),
	}
}

func renderNavWorkbenchSideControls(c *ui.Context, d *navWorkbenchDemo, openFullSettings func()) {
	locale := c.Locale()
	tok := theme.TokensOf(c)
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
			ui.Text(c, navWorkbenchCopy(locale, "LabTitle")).FontSize(tok.Typography.Caption).FontWeight(600).TextColor(c.Theme().TextMuted)
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(theme.SpaceTight).Children(func() {
				c.Key("lab-sim-jump")
				jumpVariant := button.Neutral
				if d.JumpSimulated && d.JumpEnabled {
					jumpVariant = button.Primary
				}
				button.Button(c, navWorkbenchCopy(locale, "ActSimulateJump"), button.Options{
					Style: button.Style{Variant: jumpVariant, Size: button.Small, Disabled: !d.JumpEnabled, ReduceMotion: d.Reduced},
					Icon:  icons.Hash(),
				}).OnClick(func() {
					d.JumpSimulated = !d.JumpSimulated
					if d.JumpSimulated {
						d.WorktreePeekSimulated = false
					}
				})
				c.Key("lab-sim-wt-peek")
				wtPeekVariant := button.Neutral
				if d.WorktreePeekSimulated && d.WorktreePeekEnabled && d.ShowWorktrees {
					wtPeekVariant = button.Primary
				}
				button.Button(c, navWorkbenchCopy(locale, "ActSimulateWorktreePeek"), button.Options{
					Style: button.Style{Variant: wtPeekVariant, Size: button.Small, Disabled: !d.WorktreePeekEnabled || !d.ShowWorktrees, ReduceMotion: d.Reduced},
					Icon:  icons.Eye(),
				}).OnClick(func() {
					d.WorktreePeekSimulated = !d.WorktreePeekSimulated
					if d.WorktreePeekSimulated {
						d.JumpSimulated = false
					}
				})
				c.Key("lab-new-session")
				button.Button(c, navWorkbenchCopy(locale, "ActNewSession"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
					Icon:  icons.MessageSquarePlus(),
				}).OnClick(func() {
					pID, wID := d.targetProjectAndWorktree()
					d.createSessionInTarget(locale, pID, wID)
				})
				c.Key("lab-new-wt-session")
				button.Button(c, navWorkbenchCopy(locale, "ActNewWorktreeSession"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
					Icon:  icons.GitBranch(),
				}).OnClick(func() { d.createWorktreeWithSession(locale) })
				c.Key("lab-batch-3")
				button.Button(c, navWorkbenchCopy(locale, "ActBatchThree"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
					Icon:  icons.Layers(),
				}).OnClick(func() { d.createBatchThree(locale) })
				c.Key("lab-hibernate")
				button.Button(c, navWorkbenchCopy(locale, "ActToggleHibernate"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: d.Reduced},
					Icon:  icons.Moon(),
				}).OnClick(func() { d.toggleHibernateSelected(locale) })
				c.Key("lab-remove-session")
				button.Button(c, navWorkbenchCopy(locale, "ActRemoveSession"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
					Icon:  icons.Archive(),
				}).OnClick(func() { d.removeSelectedSession(locale) })
				c.Key("lab-remove-wt")
				button.Button(c, navWorkbenchCopy(locale, "ActRemoveWorktree"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
					Icon:  icons.Trash(),
				}).OnClick(func() { d.removeSelectedWorktree(locale) })
				c.Key("lab-reset")
				button.Button(c, holdCopy(locale, "Reset"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
					Icon:  icons.RotateCcw(),
				}).OnClick(func() { d.reset(locale) })
			})
		})

		ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceControl, 0, 0, 0).Gap(theme.SpaceControl).
			BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, navWorkbenchCopy(locale, "QuickTogglesTitle")).
					FontSize(tok.Typography.Caption).FontWeight(600).TextColor(c.Theme().TextMuted)
				if openFullSettings != nil {
					c.Key("lab-open-settings-overview")
					button.Button(c, navWorkbenchCopy(locale, "OpenFullSettings"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
						Icon:  icons.SlidersHorizontal(),
					}).OnClick(openFullSettings)
				}
			})
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "ShowWorktreesToggle")
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
				c.Key("wb-show-worktrees")
				toggle.Switch(c, &d.ShowWorktrees, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
			})
			ui.Row(c).FillWidth().MinWidth(0).PaddingStart(theme.SpaceControl).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "ShowWorktreeNodesToggle")
				textColor := c.Theme().Text
				if !d.ShowWorktrees {
					textColor = theme.TokensFor(c.Theme()).Disabled.Text
				}
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(textColor).SingleLine().AccessHidden(true)
				c.Key("wb-show-worktree-nodes")
				toggle.Switch(c, &d.ShowWorktreeNodes, toggle.SwitchOptions{
					Label:        label,
					Disabled:     !d.ShowWorktrees,
					ReduceMotion: d.Reduced,
				})
			})
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "ShowWorkerBadgesToggle")
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
				c.Key("wb-show-worker-badges")
				toggle.Switch(c, &d.ShowWorkerBadges, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
			})
			settings.TintRow(c.Key("wb-badge-tint"), &d.BadgeTintEdit, &d.BadgeTint, settings.TintRowOptions{
				Title: navWorkbenchCopy(locale, "BadgeTintLabel"),
			})
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "ShowRuntimeTagToggle")
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
				c.Key("wb-show-runtime-tag")
				toggle.Switch(c, &d.ShowRuntimeTag, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
			})
			ui.Row(c).FillWidth().MinWidth(0).PaddingStart(theme.SpaceControl).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "AlwaysShowRuntimeToggle")
				textColor := c.Theme().Text
				if !d.ShowRuntimeTag {
					textColor = theme.TokensFor(c.Theme()).Disabled.Text
				}
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(textColor).SingleLine().AccessHidden(true)
				c.Key("wb-always-runtime-tag")
				toggle.Switch(c, &d.AlwaysShowRuntimeTag, toggle.SwitchOptions{
					Label:        label,
					Disabled:     !d.ShowRuntimeTag,
					ReduceMotion: d.Reduced,
				})
			})
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "DotSemanticsLabel")
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
				ui.Box(c).Width(188).Shrink(0).Children(func() {
					c.Key("wb-dot-sem")
					segmented.Segmented(c, &d.DotSemantics, navDotSemanticsOptions(locale), segmented.Options{
						Label: label, Size: button.Small, Block: true,
					})
				})
			})
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "DotSaturationLabel")
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
				ui.Box(c).Width(220).Shrink(0).Children(func() {
					c.Key("wb-dot-sat")
					segmented.Segmented(c, &d.DotSaturation, navDotSaturationOptions(locale), segmented.Options{
						Label: label, Size: button.Small, Block: true,
					})
				})
			})
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "JumpEnabledToggle")
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
				c.Key("wb-jump-enabled")
				toggle.Switch(c, &d.JumpEnabled, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
			})
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				label := navWorkbenchCopy(locale, "WorktreePeekEnabledToggle")
				textColor := c.Theme().Text
				if !d.ShowWorktrees {
					textColor = theme.TokensFor(c.Theme()).Disabled.Text
				}
				ui.Text(c, label).FontSize(tok.Typography.Label).TextColor(textColor).SingleLine().AccessHidden(true)
				c.Key("wb-wt-peek-enabled")
				toggle.Switch(c, &d.WorktreePeekEnabled, toggle.SwitchOptions{
					Label:        label,
					Disabled:     !d.ShowWorktrees,
					ReduceMotion: d.Reduced,
				})
			})
			c.Key("wb-reduced")
			checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: navHoverCopy(locale, "Reduced")})
		})
	})
}

func projectNavigationWorkbenchCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            796,
		ID:               projectNavigationWorkbenchID,
		Name:             navWorkbenchCopy("zh-Hans", "Name"),
		ShortName:        navWorkbenchCopy("zh-Hans", "Name"),
		Purpose:          navWorkbenchCopy("zh-Hans", "Description"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "项目与会话导航",
		Category:         "导航与菜单",
		Topic:            "project-navigation-workbench", Guide: "project-navigation",
		sourceFile:  "project_navigation_workbench.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.projectNavigationWorkbenchSections(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.projectNavigationWorkbenchSections() },
	}
}
