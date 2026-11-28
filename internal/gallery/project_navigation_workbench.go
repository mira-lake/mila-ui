package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/filter"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func renderNavWorkbenchTopBar(c *ui.Context, d *navWorkbenchDemo, appearance *theme.Appearance, openSettings func()) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	filterCount := len(d.FilterConditions)

	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).
		Padding(theme.SpaceTight, theme.SpaceTight, theme.SpaceTight).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Hairline).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Height(28).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, navWorkbenchCopy(locale, "TopBarTitle")).
				FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Secondary).SingleLine()

			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
				searchVariant := button.Quiet
				if d.SearchOpen || strings.TrimSpace(d.SearchQuery) != "" {
					searchVariant = button.Neutral
				}
				c.Key("wb-top-search")
				button.Button(c, navWorkbenchCopy(locale, "TopSearchAction"), button.Options{
					Icon:  icons.Search(),
					Style: button.Style{Variant: searchVariant, Size: button.Small, IconOnly: true, ReduceMotion: d.Reduced},
				}).Tooltip(navWorkbenchCopy(locale, "TopSearchAction")).OnClick(func() {
					d.SearchOpen = !d.SearchOpen
					if !d.SearchOpen {
						d.SearchQuery = ""
					}
				})

				filterVariant := button.Quiet
				if d.FilterOpen || filterCount > 0 {
					filterVariant = button.Neutral
				}
				filterLabel := navWorkbenchCopy(locale, "TopFilterAction")
				if filterCount > 0 {
					filterLabel = fmt.Sprintf("%s (%d)", filterLabel, filterCount)
				}
				c.Key("wb-top-filter")
				button.Button(c, filterLabel, button.Options{
					Icon:  icons.ListFilter(),
					Style: button.Style{Variant: filterVariant, Size: button.Small, IconOnly: true, ReduceMotion: d.Reduced},
				}).Tooltip(filterLabel).OnClick(func() {
					d.FilterOpen = !d.FilterOpen
				})

				settingsVariant := button.Quiet
				if d.SettingsPopoverOpen {
					settingsVariant = button.Neutral
				}
				c.Key("wb-top-settings")
				settingsBtn := button.Button(c, navWorkbenchCopy(locale, "TopDisplayAction"), button.Options{
					Icon:  icons.SlidersHorizontal(),
					Style: button.Style{Variant: settingsVariant, Size: button.Small, IconOnly: true, ReduceMotion: d.Reduced},
				}).Tooltip(navWorkbenchCopy(locale, "TopDisplayAction")).
					HasPopup(ui.PopupDialog).Expanded(d.SettingsPopoverOpen).
					OnClick(func() { d.SettingsPopoverOpen = !d.SettingsPopoverOpen })

				c.Key("wb-top-settings-popover")
				surface.Popover(c, settingsBtn, &d.SettingsPopoverOpen, func() {
					renderNavQuickDisplayPopover(c, d, openSettings)
				}, appearance).Role(ui.RoleDialog).Label(navWorkbenchCopy(locale, "TopDisplayAction"))

				c.Key("wb-top-new-project")
				button.Button(c, navWorkbenchCopy(locale, "TopNewProjectAction"), button.Options{
					Icon:  icons.FolderPlus(),
					Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: d.Reduced},
				}).Tooltip(navWorkbenchCopy(locale, "TopNewProjectAction")).OnClick(func() {
					d.createProject(locale)
				})

				c.Key("wb-top-new-session")
				button.Button(c, navWorkbenchCopy(locale, "TopNewSessionAction"), button.Options{
					Icon:  icons.MessageSquarePlus(),
					Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: d.Reduced},
				}).Tooltip(navWorkbenchCopy(locale, "TopNewSessionAction")).OnClick(func() {
					pID, wID := d.targetProjectAndWorktree()
					d.createSessionInTarget(locale, pID, wID)
				})
			})
		})

		if d.SearchOpen {
			ui.Row(c.Key("wb-search-row")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
				c.Key("wb-search-input")
				input.Input(c, &d.SearchQuery, input.Options{
					Label:       navWorkbenchCopy(locale, "TopSearchAction"),
					Placeholder: navWorkbenchCopy(locale, "TopSearchPlaceholder"),
					Icon:        icons.Search(),
					Size:        button.Small,
				}).FillWidth()
				if d.SearchQuery != "" {
					c.Key("wb-search-clear")
					button.Button(c, navWorkbenchCopy(locale, "TopClearFilter"), button.Options{
						Icon:  icons.X(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: d.Reduced},
					}).OnClick(func() { d.SearchQuery = "" })
				}
			})
		}

		if d.FilterOpen || filterCount > 0 {
			c.Key("wb-filter-editor")
			filter.Editor(c, &d.FilterState, d.FilterConditions, workbenchFilterFields(locale), filter.Options{
				Scope:    "workspace-tree",
				Revision: d.FilterRevision,
				Stacked:  true,
				OnChange: func(next []filter.Condition) {
					d.FilterConditions = next
				},
			})
		}
	})
}

func renderNavQuickDisplayPopover(c *ui.Context, d *navWorkbenchDemo, openSettings func()) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
		ui.Text(c, navWorkbenchCopy(locale, "QuickPopoverTitle")).
			FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Primary)

		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			label := navWorkbenchCopy(locale, "SortLabel")
			ui.Text(c, label).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary)
			c.Key("quick-sort-seg")
			segmented.Segmented(c, &d.SortMode, navSortOptions(locale), segmented.Options{
				Label: label,
				Size:  button.Small,
				Block: true,
			})
		})

		popSwitch := func(key, label string, val *bool) {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, label).FontSize(theme.FontLabel).TextColor(tok.Text.Primary).SingleLine().AccessHidden(true)
				c.Key(key)
				toggle.Switch(c, val, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
			})
		}
		popSwitch("quick-wt", navWorkbenchCopy(locale, "QuickShowWorktrees"), &d.ShowWorktrees)
		popSwitch("quick-workers", navWorkbenchCopy(locale, "QuickShowWorkers"), &d.ShowWorkerBadges)
		popSwitch("quick-hover", navWorkbenchCopy(locale, "QuickShowHover"), &d.HoverEnabled)

		if openSettings != nil {
			ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)
			c.Key("quick-open-full-settings")
			button.Button(c, navWorkbenchCopy(locale, "OpenFullSettings"), button.Options{
				Icon:  icons.ExternalLink(),
				Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
			}).FillWidth().Justify(ui.Start).OnClick(func() {
				d.SettingsPopoverOpen = false
				openSettings()
			})
		}
	})
}

func renderNavWorkbenchPane(c *ui.Context, d *navWorkbenchDemo, appearance *theme.Appearance, openSettings func(), compact bool) {
	locale := c.Locale()
	d.init(locale)
	d.pruneSettledArchives()
	tok := theme.TokensFor(c.Theme())
	paneW, paneH := float32(340), float32(512)
	if compact {
		paneW, paneH = 290, 176
	}
	projects, filtering := d.visibleProjects()
	monochromeBadges := d.BadgeTint <= 0
	badgeTint := float32(d.BadgeTint / 100)

	var headerFn func(*ui.Context)
	if !compact {
		headerFn = func(c *ui.Context) {
			renderNavWorkbenchTopBar(c, d, appearance, openSettings)
		}
	}
	var footerFn func(*ui.Context)
	if !compact && filtering && len(projects) == 0 {
		footerFn = func(c *ui.Context) {
			ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceGroup).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
				ui.Text(c, navWorkbenchCopy(locale, "EmptyFilterMessage")).
					FontSize(theme.FontCaption).TextColor(tok.Text.Secondary)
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
		BadgeTintIntensity:  badgeTint,
		MonochromeBadges:    monochromeBadges,
		StatusDotSemantics:  d.dotSemantics(),
		StatusDotSaturation: d.dotSaturation(),
		HideWorktreeGuides:  !d.ShowWorktreeGuides,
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
			meta := d.ensureWorktreeMeta(wt)
			menuState := d.worktreeMenuState(wt.ID)
			running := workbenchWorktreeRunningCount(wt)
			menuOpen := menuState.Open || menuState.ContextOpen

			syncSummary := fmt.Sprintf("↑%d · ↓%d · %s", meta.Ahead, meta.Behind, meta.BaseRef)
			changeSummary := navWorkbenchCopy(locale, "HoverCleanTree")
			if meta.DirtyFiles > 0 {
				changeSummary = fmt.Sprintf("%d %s", meta.DirtyFiles, navWorkbenchCopy(locale, "HoverDirtySuffix"))
			}
			c.Key("wt-hover:" + wt.ID)
			sidebar.WorktreeHoverCard(c, row, sidebar.WorktreeHoverCardOptions{
				ID:            wt.ID,
				Scope:         &d.HoverScope,
				Placement:     sidebar.HoverPlacementEndStart,
				OpenDelay:     hovercard.SlowOpenDelay,
				WarmDelay:     d.hoverWarmDelay(),
				Disabled:      !d.HoverEnabled || menuOpen,
				ReduceMotion:  d.Reduced,
				Appearance:    appearance,
				Branch:        wt.Branch,
				SyncSummary:   syncSummary,
				ChangeSummary: changeSummary,
				Clean:         meta.DirtyFiles == 0,
				SessionCount:  len(wt.Sessions),
				RunningCount:  running,
				ActiveShells:  meta.ActiveShellNames,
				Node:          meta.Node,
				Path:          meta.Path,
			})

			c.Key("wt-ctx-menu:" + wt.ID)
			sidebar.WorktreeActionMenu(c, menuState, sidebar.WorktreeMenuOptions{
				ObjectID:        wt.ID,
				Branch:          wt.Branch,
				BaseBranch:      meta.BaseRef,
				Primary:         wt.Primary,
				Ahead:           meta.Ahead,
				Behind:          meta.Behind,
				DirtyFiles:      meta.DirtyFiles,
				RunningSessions: running,
				HasRemote:        meta.HasRemote,
				HasUpstream:      meta.HasUpstream,
				PullRequestLabel: meta.PRURL,
				Locked:           meta.Locked,
				ContextOnly:     true,
				Appearance:      appearance,
				OnAction: func(_ string, action sidebar.WorktreeMenuActionID) {
					d.handleWorktreeAction(locale, proj.ID, wt, action)
				},
			}, row)
		},
		OnSessionRow: func(c *ui.Context, proj sidebar.WorkspaceProject, wt *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) {
			if compact || sess.Exiting {
				return
			}
			meta := d.ensureSessionMeta(sess, wt)
			menuState := d.sessionMenuState(sess.ID)
			menuOpen := menuState.Open || menuState.ContextOpen
			wtID, branch := "", ""
			if wt != nil {
				wtID, branch = wt.ID, wt.Branch
			}
			c.Key("sess-hover:" + sess.ID)
			sidebar.SessionHoverCard(c, row, sidebar.SessionHoverCardOptions{
				ID:             sess.ID,
				Scope:          &d.HoverScope,
				Placement:      sidebar.HoverPlacementEndStart,
				OpenDelay:      hovercard.SlowOpenDelay,
				WarmDelay:      d.hoverWarmDelay(),
				Disabled:       !d.HoverEnabled || menuOpen,
				ReduceMotion:   d.Reduced,
				Appearance:     appearance,
				Program:        meta.Program,
				ProgramIcon:    sess.ProviderIcon,
				Title:          sess.Title,
				Runtime:        sess.Runtime,
				Status:         sess.Status,
				WorktreeBranch: branch,
				Fields:         d.buildHoverFields(locale, meta.Values),
				Workers:        meta.Workers,
				ActiveWorkers:  sess.ActiveWorkers,
				FamilyWorkers:  meta.FamilyWorkers,
				OnOpenFamily: func() {
					d.LastEvent = fmt.Sprintf("%s · %s", navHoverCopy(locale, "FamilyOpenedPrefix"), sess.Title)
				},
			})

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
			c.Key("sess-ctx-menu:" + sess.ID)
			menu.ActionMenu(c, menuState, menu.ActionMenuOptions{
				ObjectID:    sess.ID,
				Title:       sess.Title,
				Detail:      status.SessionStatusText(c, sess.Status.Tone),
				HeaderIcon:  sess.ProviderIcon,
				ContextOnly: true,
				Appearance:  appearance,
				Actions:     actions,
			}, row)
		},
	}).Width(paneW).MaxWidthPercent(100).Height(paneH)
	paneBG := tok.Surface.Canvas
	if tok.Mode != theme.AppearanceBlack {
		paneBG = c.Theme().Background
	}
	pane.Background(paneBG).Radius(theme.RadiusPanel).Border(theme.BorderWidthBase, tok.Border.Subtle)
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
	tintPct := int(d.BadgeTint + 0.5)
	dotSem := d.dotSemantics()
	dotSat := d.dotSaturation()
	key := navWorkbenchCodeKey{
		d.ShowWorktrees, d.ShowWorktreeGuides, d.ShowWorkerBadges, tintPct, mode,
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
		tintLine := fmt.Sprintf("    BadgeTintIntensity:  %.2f,", float32(tintPct)/100)
		if tintPct <= 0 {
			tintLine = "    MonochromeBadges:    true,"
		}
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
		return fmt.Sprintf(`sidebar.WorkspaceTree(c, visibleProjects, sidebar.WorkspaceTreeOptions{
    Label:               "Workspace Navigation",
    SelectedID:          model.SelectedID,
    ShowWorktrees:       %t,
    HideWorktreeGuides:  %t,
    RuntimeTagMode:      %s,
    HideWorkerBadges:    %t,
%s
    StatusDotSemantics:  %s,
    StatusDotSaturation: %s,
    Jump:                sidebar.WorkspaceJumpOptions{Enabled: %t},
    WorktreePeek:        sidebar.WorkspaceWorktreePeekOptions{Enabled: %t},
    AnimateChanges:      true,
    ReduceMotion:        %t,
    Scroll:              &model.Scroll,
    Header:              renderSidebarTopBar, // search, filter.Editor, display popover
    OnWorktreeRow:       attachWorktreeHoverAndMenu,
    OnSessionRow:        attachSessionHoverAndMenu,
}).Width(340).Height(512)`,
			d.ShowWorktrees, !d.ShowWorktreeGuides, modeExpr, !d.ShowWorkerBadges,
			tintLine, dotSemExpr, dotSatExpr, d.JumpEnabled, d.WorktreePeekEnabled, d.Reduced)
	})
}

func navWorkbenchTintReadout(locale string, pct float64) string {
	n := int(pct + 0.5)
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

func (s *State) projectNavigationWorkbenchSections() []documentSection {
	d := &s.NavWorkbench.Form
	if s.Browser.ModuleStageOnly {
		d = &s.NavWorkbench.Module
	}
	return []documentSection{
		{ID: "usage", Title: navWorkbenchCopy(s.locale, "UsageTitle"), Body: func(c *ui.Context, width float32) {
			locale := c.Locale()
			d.init(locale)
			var feedback func()
			if d.LastEvent != "" {
				feedback = func() {
					ui.Text(c, d.LastEvent).FontSize(theme.FontCaption).
						TextColor(theme.TokensFor(c.Theme()).Text.Secondary).Role(ui.RoleStatus)
				}
			}
			openFullSettings := func() { s.openNavCatalogCode("ProjectNavigation-05") }
			s.documentExample(c, documentExampleOptions{
				ID:    projectNavigationWorkbenchID,
				Label: navWorkbenchCopy(locale, "UsageTitle"),
				Code:  navWorkbenchSource(d),
				Preview: func() {
					ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
						renderNavWorkbenchPane(c, d, s.Appearance, openFullSettings, false)
						ui.Text(c, navWorkbenchCopy(locale, "Hint")).FontSize(theme.FontCaption).TextColor(c.Theme().TextMuted)
					})
				},
				Settings: func() {
					renderNavWorkbenchSideControls(c, d, openFullSettings)
				},
				Feedback: feedback,
			})
		}},
		{ID: "contract", Title: navWorkbenchCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, width float32) {
			ui.Text(c, navWorkbenchCopy(c.Locale(), "Contract")).FontSize(theme.FontBody).LineHeight(1.7)
		}},
	}
}

func renderNavWorkbenchSideControls(c *ui.Context, d *navWorkbenchDemo, openFullSettings func()) {
	locale := c.Locale()
	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceControl).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			label := navWorkbenchCopy(locale, "ShowWorktreesToggle")
			ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
			c.Key("wb-show-worktrees")
			toggle.Switch(c, &d.ShowWorktrees, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
		})
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			label := navWorkbenchCopy(locale, "ShowWorkerBadgesToggle")
			ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
			c.Key("wb-show-worker-badges")
			toggle.Switch(c, &d.ShowWorkerBadges, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
		})
		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
			label := navWorkbenchCopy(locale, "BadgeTintLabel")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
				ui.Text(c, navWorkbenchTintReadout(locale, d.BadgeTint)).FontSize(theme.FontCaption).
					TextColor(theme.TokensFor(c.Theme()).Text.Secondary).SingleLine().AccessHidden(true)
			})
			c.Key("wb-badge-tint")
			slider.Slider(c, &d.BadgeTint, 0, 100, slider.Options{Label: label, Step: 5})
		})
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			label := navWorkbenchCopy(locale, "ShowRuntimeTagToggle")
			ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
			c.Key("wb-show-runtime-tag")
			toggle.Switch(c, &d.ShowRuntimeTag, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
		})
		ui.Row(c).FillWidth().MinWidth(0).PaddingStart(theme.SpaceControl).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			label := navWorkbenchCopy(locale, "AlwaysShowRuntimeToggle")
			textColor := c.Theme().Text
			if !d.ShowRuntimeTag {
				textColor = theme.TokensFor(c.Theme()).Disabled.Text
			}
			ui.Text(c, label).FontSize(theme.FontLabel).TextColor(textColor).SingleLine().AccessHidden(true)
			c.Key("wb-always-runtime-tag")
			toggle.Switch(c, &d.AlwaysShowRuntimeTag, toggle.SwitchOptions{
				Label:        label,
				Disabled:     !d.ShowRuntimeTag,
				ReduceMotion: d.Reduced,
			})
		})
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			label := navWorkbenchCopy(locale, "DotSemanticsLabel")
			ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
			ui.Box(c).Width(188).Shrink(0).Children(func() {
				c.Key("wb-dot-sem")
				segmented.Segmented(c, &d.DotSemantics, navDotSemanticsOptions(locale), segmented.Options{
					Label: label, Size: button.Small, Block: true,
				})
			})
		})
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			label := navWorkbenchCopy(locale, "DotSaturationLabel")
			ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
			ui.Box(c).Width(220).Shrink(0).Children(func() {
				c.Key("wb-dot-sat")
				segmented.Segmented(c, &d.DotSaturation, navDotSaturationOptions(locale), segmented.Options{
					Label: label, Size: button.Small, Block: true,
				})
			})
		})
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			label := navWorkbenchCopy(locale, "JumpEnabledToggle")
			ui.Text(c, label).FontSize(theme.FontLabel).TextColor(c.Theme().Text).SingleLine().AccessHidden(true)
			c.Key("wb-jump-enabled")
			toggle.Switch(c, &d.JumpEnabled, toggle.SwitchOptions{Label: label, ReduceMotion: d.Reduced})
		})
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			label := navWorkbenchCopy(locale, "WorktreePeekEnabledToggle")
			textColor := c.Theme().Text
			if !d.ShowWorktrees {
				textColor = theme.TokensFor(c.Theme()).Disabled.Text
			}
			ui.Text(c, label).FontSize(theme.FontLabel).TextColor(textColor).SingleLine().AccessHidden(true)
			c.Key("wb-wt-peek-enabled")
			toggle.Switch(c, &d.WorktreePeekEnabled, toggle.SwitchOptions{
				Label:        label,
				Disabled:     !d.ShowWorktrees,
				ReduceMotion: d.Reduced,
			})
		})
		c.Key("wb-reduced")
		checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: navHoverCopy(locale, "Reduced")})

		ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
			ui.Text(c, navWorkbenchCopy(locale, "LabTitle")).FontSize(theme.FontCaption).FontWeight(600).TextColor(c.Theme().TextMuted)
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

		if openFullSettings != nil {
			ui.Row(c).FillWidth().Justify(ui.Start).Children(func() {
				c.Key("lab-open-settings-overview")
				button.Button(c, navWorkbenchCopy(locale, "OpenFullSettings"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
					Icon:  icons.SlidersHorizontal(),
				}).OnClick(openFullSettings)
			})
		}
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
		Topic:            "project-navigation-workbench",
		sourceFile:       "project_navigation_workbench.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.projectNavigationWorkbenchSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.projectNavigationWorkbenchSections() },
	}
}
