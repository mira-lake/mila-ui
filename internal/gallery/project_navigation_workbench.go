package gallery

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// The toolbar and both settings panes share the same negative preferences.
func (d *navWorkbenchDemo) showSwitch(hide *bool, o toggle.SwitchOptions, disabled func() bool) {
	on := ui.NewSignal(!*hide)
	ui.Watch(func() bool { d.Filter.Track(); return !*hide }, func(v, _ bool) { on.Set(v) })
	galleryWithReduced(d.Reduced, func() {
		sw := toggle.Switch(on, o).OnChange(func() { *hide = !on.Peek(); d.Filter.Invalidate() })
		if disabled != nil {
			sw.Disabled(disabled)
		}
	})
}

func (d *navWorkbenchDemo) worktreesHidden() bool { d.Filter.Track(); return !d.Prefs.ShowWorktrees() }
func (d *navWorkbenchDemo) runtimeHidden() bool   { d.Filter.Track(); return !d.Prefs.ShowRuntimeTag() }
func (d *navWorkbenchDemo) hoverDisabled() bool   { d.Filter.Track(); return !d.Prefs.HoverEnabled() }

func (d *navWorkbenchDemo) watchArchives() {
	ui.Watch(func() bool {
		d.Filter.Track()
		for id := range d.Archived {
			if st := d.Archives[id]; st.Phase() != button.UndoSucceeded || st.Settled() {
				return true
			}
		}
		return false
	}, func(ready, _ bool) {
		if ready {
			d.pruneSettledArchives()
			d.structureChanged()
		}
	})
}

func renderNavWorkbenchPane(d *navWorkbenchDemo, openSettings func(), compact bool) {
	c := ui.Current()
	locale := c.Locale()
	d.init(locale)
	d.watchArchives()
	ui.OnCleanup(d.HoverScope.Close)
	paneW, paneH := float32(340), float32(512)
	if compact {
		paneW, paneH = 290, 176
	}
	type filteredTree struct {
		projects []sidebar.WorkspaceProject
		empty    bool
	}
	filtered := ui.NewMemo(func() *filteredTree {
		d.Filter.Track()
		projects, filtering := d.Filter.FilterProjects(d.Projects, d.Prefs)
		return &filteredTree{projects, filtering && len(projects) == 0}
	})
	index := ui.NewMemo(d.navObjects)
	// Re-read fields on content changes even when the pointers stay the same.
	objects := ui.NewMemoFunc(func() *navObjects {
		d.Filter.Track()
		return index.Get()
	}, nil)
	var headerFn func()
	if !compact {
		headerFn = func() {
			// The toolbar takes the complete project slice at mount. Keep its
			// search editor and menu alive across session edits and filter changes.
			mount.KeyedInt(func() int { d.Filter.Track(); return len(d.Projects) }, func(int) {
				sidebar.WorkspaceSectionBar(&d.Filter, d.Projects, sidebar.WorkspaceSectionBarOptions{
					Prefs: &d.Prefs,
					DisplayControls: sidebar.WorkspaceDisplayControls{
						Worktrees:      true,
						WorktreeGuides: true,
						WorktreeNodes:  true,
						WorkerBadges:   true,
						RuntimeTag:     true,
						HoverCard:      true,
					},
					OnNewProject: func() { d.createProject(locale) },
					OnNewSession: func() {
						pID, wID := d.targetProjectAndWorktree()
						d.createSessionInTarget(locale, pID, wID)
					},
					OnExpandAll:    func() { d.Filter.ViewMenuOpen = false; d.expandAllWorktrees(locale) },
					OnMarkAllRead:  func() { d.Filter.ViewMenuOpen = false; d.markAllSessionsRead(locale) },
					OnOpenSettings: openSettings,
					OnViewReset:    func() { d.LastEvent.Set(navWorkbenchCopy(locale, "EventViewReset")) },
				})
			})
		}
	}
	var footerFn func()
	if !compact {
		footerFn = func() {
			ui.Show(func() bool { return filtered.Get().empty }, func() {
				sidebar.WorkspaceEmptyFilterFooter(&d.Filter, sidebar.WorkspaceEmptyFilterOptions{Prefs: &d.Prefs})
			})
		}
	}
	type treeConfig struct {
		showWorktrees      bool
		runtimeTagMode     sidebar.RuntimeTagMode
		hideWorkerBadges   bool
		badgeTint          theme.Tint
		dotSemantics       status.SessionDotSemantics
		dotSaturation      status.SessionDotSaturation
		hideWorktreeGuides bool
		hideWorktreeNodes  bool
		jumpMod            ui.Modifiers
		peekMod            ui.Modifiers
		scroll             *ui.ScrollState
	}
	readTreeConfig := func() treeConfig {
		d.Filter.Track()
		return treeConfig{
			showWorktrees:      d.Prefs.ShowWorktrees(),
			runtimeTagMode:     d.runtimeTagMode(),
			hideWorkerBadges:   !d.Prefs.ShowWorkerBadges(),
			badgeTint:          d.BadgeTintEdit.PreviewTint(d.BadgeTint.Get()),
			dotSemantics:       d.dotSemantics(),
			dotSaturation:      d.dotSaturation(),
			hideWorktreeGuides: !d.Prefs.ShowWorktreeGuides(),
			hideWorktreeNodes:  !d.Prefs.ShowWorktreeNodes(),
			jumpMod:            d.jumpModifier(),
			peekMod:            d.worktreePeekModifier(),
			scroll:             d.Scroll,
		}
	}
	mountTree := func() {
		ui.DynamicOn(readTreeConfig, func(cfg treeConfig) {
			pane := sidebar.WorkspaceTree(&d.Workspace, func() []sidebar.WorkspaceProject { return filtered.Get().projects }, sidebar.WorkspaceTreeOptions{
				Label:               prop.Str(navWorkbenchCopy(locale, "Name")),
				SelectedID:          func() string { d.Filter.Track(); return d.SelectedID },
				ShowWorktrees:       cfg.showWorktrees,
				RuntimeTagMode:      cfg.runtimeTagMode,
				HideWorkerBadges:    cfg.hideWorkerBadges,
				BadgeTint:           cfg.badgeTint,
				StatusDotSemantics:  cfg.dotSemantics,
				StatusDotSaturation: cfg.dotSaturation,
				HideWorktreeGuides:  cfg.hideWorktreeGuides,
				HideWorktreeNodes:   cfg.hideWorktreeNodes,
				Jump: sidebar.WorkspaceJumpOptions{
					Enabled:     func() bool { return !compact && d.JumpEnabled.Get() },
					Modifier:    cfg.jumpMod,
					ForceActive: func() bool { return !compact && d.JumpSimulated.Get() },
				},
				WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
					Enabled:     func() bool { return !compact && d.WorktreePeekEnabled.Get() },
					Modifier:    cfg.peekMod,
					ForceActive: func() bool { return !compact && d.WorktreePeekSimulated.Get() },
				},
				AnimateChanges: true,
				Scroll:         d.Scroll,
				Header:         headerFn,
				Footer:         footerFn,
				OnSelectWorktree: func(_, wtID string) {
					d.SelectedID = wtID
					d.Filter.Invalidate()
					d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedWorktree"), wtID))
				},
				OnSelectSession: func(_, _, sID string) {
					d.SelectedID = sID
					d.markSessionRead(sID)
					d.Filter.Invalidate()
					d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedSession"), sID))
				},
				OnProjectTail: func(project sidebar.WorkspaceProject, row ui.Element) {
					if compact {
						return
					}
					label := projectNavigationText(locale, "new")
					id := project.ID
					action := sidebar.RowAction(row, label, icons.MessageSquarePlus()).Label(label + " · " + project.Label)
					mount.BindGuardedClick(action, func() bool {
						for i := range d.Projects {
							if d.Projects[i].ID == id {
								return !d.Projects[i].Disabled
							}
						}
						return false
					}, func() { d.createSessionInTarget(locale, id, "") })
				},
				OnWorktreeTail: func(project sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
					if compact {
						return
					}
					pid, wid := project.ID, wt.ID
					openLabel := navWorkbenchCopy(locale, "OpenWorktreeAction")
					newLabel := projectNavigationText(locale, "new")
					// Tree items are read as a single node, including their inline actions.
					row.Description(project.Label + " · " + openLabel + " · " + newLabel)
					// Both actions share the same row and hover region.
					hot := ui.NewSignal(false)

					actions := ui.Row().Style(style.Gap(theme.SpaceHairline), style.Align(style.Center), style.NoShrink(true))
					over := ui.NewSignal(false)
					actions.OnHover(over.Set).Children(func() {
						active := func() bool { return hot.Get() || over.Get() }
						action := func(label string, icon *ui.SVG, invoke func(*sidebar.WorkspaceWorktree)) {
							b := button.IconButton(label+" · "+wt.Branch, icon, button.Style{Variant: button.Quiet, Size: button.Small})
							b.Label(label + " · " + project.Label + " · " + wt.Branch)
							sidebar.StyleRowAction(row, b, active)
							mount.BindGuardedClick(b, func() bool {
								w := objects.Peek().worktrees[wid]
								return w != nil && !w.Disabled
							}, func() {
								if w := objects.Peek().worktrees[wid]; w != nil && !w.Disabled {
									invoke(w)
								}
							})
						}
						action(openLabel, icons.AppWindow(), func(w *sidebar.WorkspaceWorktree) {
							d.SelectedID = wid
							d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventOpenedWorktree"), w.Branch))
							d.Filter.Invalidate()
						})
						action(newLabel, icons.MessageSquarePlus(), func(*sidebar.WorkspaceWorktree) { d.createSessionInTarget(locale, pid, wid) })
					})
					row.Children(func() {
						ui.Box().Style(style.Position(style.Absolute), style.Insets(0), style.ZIndex(-1)).AccessHidden(true).OnHover(hot.Set)
					})
				},
				OnSessionTail: func(_ sidebar.WorkspaceProject, _ *sidebar.WorkspaceWorktree, sess sidebar.WorkspaceSession, row ui.Element) bool {
					if compact {
						return false
					}
					id := sess.ID
					st := d.Archives[id]
					if st == nil {
						st = new(button.UndoButtonState)
						d.Archives[id] = st
					}
					title := func() string {
						if s := objects.Get().sessions[id]; s != nil {
							return s.Title
						}
						return ""
					}
					hover := ui.NewSignal(false)
					ui.Box().Style(projectTailStyle()).OnHover(hover.Set).Children(func() {
						archive := button.UndoButton(st, func() string { return projectNavigationText(locale, "archive") + " · " + title() }, button.UndoButtonOptions{
							Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: icons.Archive,
							UndoLabel:    func() string { return projectNavigationText(locale, "undo") + " · " + title() },
							SuccessLabel: func() string { return projectNavigationText(locale, "archived") + " · " + title() },
							OnCommit: func(ticket uint64) {
								s := objects.Peek().sessions[id]
								if d.Archives[id] != st || s == nil || s.Exiting || !st.Complete(ticket, nil) {
									return
								}
								d.Archived[id] = true
								s.Exiting = true
								d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(locale, "EventRemovedSession"), s.Title))
								if d.SelectedID == id {
									d.selectFallback()
								}
								d.Filter.Invalidate()
							},
						})
						sidebar.StyleRowAction(row, archive, func() bool { return st.Phase() != button.UndoIdle || hover.Get() }).Style(style.Position(style.Absolute), style.Insets(0))
					})
					return false
				},
				SessionTailActive: func(_, _, id string) bool { return d.Archives[id].Phase() != button.UndoIdle },
				OnWorktreeRow: func(p sidebar.WorkspaceProject, w sidebar.WorkspaceWorktree, row ui.Element) {
					if !compact {
						d.worktreeOverlays(row, objects, p.ID, w.ID, locale)
					}
				},
				OnSessionRow: func(p sidebar.WorkspaceProject, w *sidebar.WorkspaceWorktree, s sidebar.WorkspaceSession, row ui.Element) {
					if compact || s.Exiting {
						return
					}
					wid := ""
					if w != nil {
						wid = w.ID
					}
					d.sessionOverlays(row, objects, p.ID, wid, s.ID, locale)
				},
			})
			pane.Style(style.Width(paneW), style.MaxWidth(style.Percent(100)), style.Height(paneH), theme.Style(func(t *theme.Tokens) style.Attr {
				bg := style.Palette.Background
				if t.Mode == theme.AppearanceBlack {
					bg = t.Surface.Canvas
				}
				return style.Of(style.Background(bg), style.Radius(t.Radius.Panel), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Subtle))
			}))
		})
	}
	if compact {
		galleryReduced(true, mountTree)
	} else {
		galleryWithReduced(d.Reduced, mountTree)
	}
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
	liveTint := d.BadgeTintEdit.PreviewTint(d.BadgeTint.Get())
	dotSem := d.dotSemantics()
	dotSat := d.dotSaturation()
	key := navWorkbenchCodeKey{
		d.Prefs.ShowWorktrees(), d.Prefs.ShowWorktreeGuides(), d.Prefs.ShowWorktreeNodes(), d.Prefs.ShowWorkerBadges(), liveTint, mode,
		dotSem, dotSat, d.Prefs.HoverEnabled(), d.JumpEnabled.Get(), d.JumpModifier.Get(),
		d.WorktreePeekEnabled.Get(), d.WorktreePeekModifier.Get(), d.Reduced.Get(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	modeExpr := "sidebar.RuntimeTagHover"
	switch mode {
	case sidebar.RuntimeTagAlways:
		modeExpr = "sidebar.RuntimeTagAlways"
	case sidebar.RuntimeTagHidden:
		modeExpr = "sidebar.RuntimeTagHidden"
	}
	tintLine := fmt.Sprintf("        BadgeTint: %s,", formatTintCodeExpr(liveTint))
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
	jumpExpr := fmt.Sprintf("sidebar.WorkspaceJumpOptions{Enabled: prop.Flag(%t)}", d.JumpEnabled.Get())
	switch d.JumpModifier.Get() {
	case "ctrl":
		jumpExpr = fmt.Sprintf("sidebar.WorkspaceJumpOptions{Enabled: prop.Flag(%t), Modifier: ui.Ctrl}", d.JumpEnabled.Get())
	case "ctrl-alt":
		jumpExpr = fmt.Sprintf("sidebar.WorkspaceJumpOptions{Enabled: prop.Flag(%t), Modifier: ui.Ctrl | ui.Alt}", d.JumpEnabled.Get())
	}
	wtPeekExpr := fmt.Sprintf("sidebar.WorkspaceWorktreePeekOptions{Enabled: prop.Flag(%t)}", d.WorktreePeekEnabled.Get())
	if d.WorktreePeekModifier.Get() == "ctrl-shift" {
		wtPeekExpr = fmt.Sprintf("sidebar.WorkspaceWorktreePeekOptions{Enabled: prop.Flag(%t), Modifier: ui.Ctrl | ui.Shift}", d.WorktreePeekEnabled.Get())
	}
	body := fmt.Sprintf(`model.Prefs.DisableHoverCard = %t
if model.Scroll == nil { model.Scroll = ui.NewScrollState() }
sidebar.WorkspaceTree(&model.Workspace, func() []sidebar.WorkspaceProject {
    model.Filter.Track()
    return visibleProjects()
}, sidebar.WorkspaceTreeOptions{
    Label:               prop.Str("Workspace Navigation"),
    SelectedID:          func() string { model.Filter.Track(); return model.SelectedID },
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
    Scroll:              model.Scroll,
    Header:              renderSidebarTopBar, // quick search + composable view/filter menu
    OnSelectSession: func(_, _, id string) {
        model.SelectedID = id
        model.Filter.Invalidate()
    },
    OnSelectWorktree: func(_, id string) {
        model.SelectedID = id
        model.Filter.Invalidate()
    },
    OnWorktreeRow:       attachWorktreeHoverAndMenu,
    OnSessionRow:        attachSessionHoverAndMenu,
}).Style(style.Width(340), style.Height(512))`,
		!key.hoverEnabled, d.Prefs.ShowWorktrees(), !d.Prefs.ShowWorktreeGuides(), !d.Prefs.ShowWorktreeNodes(), modeExpr, !d.Prefs.ShowWorkerBadges(),
		tintLine, dotSemExpr, dotSatExpr, jumpExpr, wtPeekExpr)
	if d.Reduced.Get() {
		return d.code.store(key, "theme.WithReducedMotion(ui.NewSignal(true), func() {\n"+body+"\n})")
	}
	return d.code.store(key, body)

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
	openFullSettings := func() { s.openNavCatalogCode("ProjectNavigation-05") }
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: navWorkbenchCopy(s.locale, "UsageTitle"),
			Preview: func(_ float32) {
				c := ui.Current()
				locale := c.Locale()
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
					renderNavWorkbenchPane(d, openFullSettings, false)
					ui.Text(navWorkbenchCopy(locale, "Hint")).Style(navCaption(), style.TextColor(style.Palette.TextMuted))
				})
			},
			SettingsTitle: navWorkbenchCopy(s.locale, "DebugControlsTitle"),
			Settings: func() {
				renderNavWorkbenchSideControls(d, openFullSettings)
			},
			Feedback: func() { navEventFeedback(d.LastEvent) },
		}},
		BuildCode: func() string { return navWorkbenchSource(d) },
	}
}

func (d *navWorkbenchDemo) spotlightButtons(locale string, caption bool) {
	jumpDisabled := inverted(d.JumpEnabled)
	peekDisabled := func() bool { return !d.WorktreePeekEnabled.Get() || d.worktreesHidden() }
	for _, item := range []struct {
		label         string
		icon          *ui.SVG
		disabled      func() bool
		active, other *ui.Signal[bool]
	}{
		{"ActSimulateJump", icons.Hash(), jumpDisabled, d.JumpSimulated, d.WorktreePeekSimulated},
		{"ActSimulateWorktreePeek", icons.Eye(), peekDisabled, d.WorktreePeekSimulated, d.JumpSimulated},
	} {
		item := item
		ui.DynamicOn(func() button.Variant {
			if item.active.Get() && !item.disabled() {
				return button.Primary
			}
			return button.Neutral
		}, func(v button.Variant) {
			b := button.Button(navWorkbenchCopy(locale, item.label), button.Options{
				Style: button.Style{Variant: v, Size: button.Small}, Icon: func() *ui.SVG { return item.icon },
			}).Disabled(item.disabled).OnClick(func() {
				item.active.Set(!item.active.Peek())
				if item.active.Peek() {
					item.other.Set(false)
				}
			})
			if caption {
				b.Style(navCaption())
			}
		})
	}
}

func renderNavWorkbenchSideControls(d *navWorkbenchDemo, openFullSettings func()) {
	c := ui.Current()
	locale := c.Locale()

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
			ui.Text(navWorkbenchCopy(locale, "LabTitle")).Style(navCaption(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight)).Children(func() {

				d.spotlightButtons(locale, false)
				button.Button(navWorkbenchCopy(locale, "ActNewSession"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.MessageSquarePlus,
				}).OnClick(func() {
					pID, wID := d.targetProjectAndWorktree()
					d.createSessionInTarget(locale, pID, wID)
				})
				button.Button(navWorkbenchCopy(locale, "ActNewWorktreeSession"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.GitBranch,
				}).OnClick(func() { d.createWorktreeWithSession(locale) })
				button.Button(navWorkbenchCopy(locale, "ActBatchThree"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.Layers,
				}).OnClick(func() { d.createBatchThree(locale) })
				button.Button(navWorkbenchCopy(locale, "ActToggleHibernate"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.Moon,
				}).OnClick(func() { d.toggleHibernateSelected(locale) })
				button.Button(navWorkbenchCopy(locale, "ActRemoveSession"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
					Icon:  icons.Archive,
				}).OnClick(func() { d.removeSelectedSession(locale) })
				button.Button(navWorkbenchCopy(locale, "ActRemoveWorktree"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
					Icon:  icons.Trash,
				}).OnClick(func() { d.removeSelectedWorktree(locale) })
				button.Button(holdCopy(locale, "Reset"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
					Icon:  icons.RotateCcw,
				}).OnClick(func() { d.reset(locale) })
			})
		})

		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceControl, 0, 0, 0), style.Gap(theme.SpaceControl), paintutil.BorderHairline(theme.TokensOf()), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(navWorkbenchCopy(locale, "QuickTogglesTitle")).
					Style(navCaption(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
				if openFullSettings != nil {
					button.Button(navWorkbenchCopy(locale, "OpenFullSettings"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
						Icon:  icons.SlidersHorizontal,
					}).OnClick(openFullSettings)
				}
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "ShowWorktreesToggle")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				d.showSwitch(&d.Prefs.HideWorktrees, toggle.SwitchOptions{Label: prop.Str(label)}, nil)
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.PaddingStart(theme.SpaceControl), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "ShowWorktreeNodesToggle")
				textColor := theme.Color(func(t *theme.Tokens) style.Color {
					if d.worktreesHidden() {
						return t.Disabled.Text
					}
					return style.Palette.Text
				})
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(textColor), style.SingleLine(true)).AccessHidden(true)
				d.showSwitch(&d.Prefs.HideWorktreeNodes, toggle.SwitchOptions{
					Label: prop.Str(label),
				}, d.worktreesHidden)
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "ShowWorkerBadgesToggle")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				d.showSwitch(&d.Prefs.HideWorkerBadges, toggle.SwitchOptions{Label: prop.Str(label)}, nil)
			})
			settings.TintRow(&d.BadgeTintEdit, d.BadgeTint, settings.TintRowOptions{
				Title: prop.Str(navWorkbenchCopy(locale, "BadgeTintLabel")),
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "ShowRuntimeTagToggle")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				d.showSwitch(&d.Prefs.HideRuntimeTag, toggle.SwitchOptions{Label: prop.Str(label)}, nil)
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.PaddingStart(theme.SpaceControl), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "AlwaysShowRuntimeToggle")
				textColor := theme.Color(func(t *theme.Tokens) style.Color {
					if d.runtimeHidden() {
						return t.Disabled.Text
					}
					return style.Palette.Text
				})
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(textColor), style.SingleLine(true)).AccessHidden(true)
				galleryWithReduced(d.Reduced, func() {
					toggle.Switch(d.AlwaysShowRuntimeTag, toggle.SwitchOptions{
						Label: prop.Str(label),
					}).Disabled(d.runtimeHidden)
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "DotSemanticsLabel")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				ui.Box().Style(style.Width(188), style.NoShrink(true)).Children(func() {
					segmented.Segmented(d.DotSemantics, navDotSemanticsOptions(locale), segmented.Options{
						Label: prop.Str(label), Size: button.Small, Block: true,
					})
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "DotSaturationLabel")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				ui.Box().Style(style.Width(220), style.NoShrink(true)).Children(func() {
					segmented.Segmented(d.DotSaturation, navDotSaturationOptions(locale), segmented.Options{
						Label: prop.Str(label), Size: button.Small, Block: true,
					})
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "JumpEnabledToggle")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				galleryWithReduced(d.Reduced, func() {
					toggle.Switch(d.JumpEnabled, toggle.SwitchOptions{Label: prop.Str(label)})
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := navWorkbenchCopy(locale, "WorktreePeekEnabledToggle")
				textColor := theme.Color(func(t *theme.Tokens) style.Color {
					if d.worktreesHidden() {
						return t.Disabled.Text
					}
					return style.Palette.Text
				})
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(textColor), style.SingleLine(true)).AccessHidden(true)
				galleryWithReduced(d.Reduced, func() {
					toggle.Switch(d.WorktreePeekEnabled, toggle.SwitchOptions{
						Label: prop.Str(label),
					}).Disabled(d.worktreesHidden)
				})
			})

			checkbox.Checkbox(d.Reduced, checkbox.Options{Label: prop.Str(navHoverCopy(locale, "Reduced"))})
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
		sections:    func(s *State) documentDetail { return s.projectNavigationWorkbenchSections() },
	}
}
