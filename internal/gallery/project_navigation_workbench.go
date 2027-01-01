package gallery

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/ui/undobutton"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

// The toolbar and both settings panes share the same negative preferences.
func (d *navWorkbenchDemo) showSwitch(hide *bool, o toggle.SwitchOptions, disabled func() bool) {
	d.showSwitchEdit(hide, o, disabled, nil)
}

func (d *navWorkbenchDemo) showSwitchEdit(hide *bool, o toggle.SwitchOptions, disabled func() bool, onEdit func()) {
	on := ui.NewSignal(!*hide)
	ui.Watch(func() bool { d.Filter.Track(); return !*hide }, func(v, _ bool) { on.Set(v) })
	galleryWithReduced(d.Reduced, func() {
		sw := toggle.Switch(on, o).OnChange(func() {
			*hide = !on.Peek()
			d.Filter.Invalidate()
			if onEdit != nil {
				onEdit()
			}
		})
		if disabled != nil {
			sw.Disabled(disabled)
		}
	})
}

func (d *navWorkbenchDemo) jumpSimulationActive() bool {
	return d.JumpEnabled.Get() && d.JumpSimulated.Get()
}

func (d *navWorkbenchDemo) peekEnabled() bool {
	return d.WorktreePeekEnabled.Get() && !d.worktreesHidden()
}

func (d *navWorkbenchDemo) peekSimulationActive() bool {
	return d.peekEnabled() && d.WorktreePeekSimulated.Get()
}

func (d *navWorkbenchDemo) worktreesHidden() bool { d.Filter.Track(); return !d.Prefs.ShowWorktrees() }
func (d *navWorkbenchDemo) runtimeHidden() bool   { d.Filter.Track(); return !d.Prefs.ShowRuntimeTag() }
func (d *navWorkbenchDemo) hoverDisabled() bool {
	d.Filter.Track()
	return !d.Prefs.HoverEnabled()
}

func (d *navWorkbenchDemo) watchArchives() {
	if d.archiveWatchers > 0 {
		return
	}
	d.archiveWatchers++
	ui.OnCleanup(func() { d.archiveWatchers-- })
	ui.Watch(func() bool {
		d.Filter.Track()
		for id := range d.Archived {
			if st := d.Archives[id]; st.Phase() != undobutton.Succeeded || st.Settled() {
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

type navWorkbenchPaneOptions struct {
	openSettings      func()
	compact           bool
	revealAfterSearch bool
	fillWidth         bool
	height            func() float32
	flexGrow          bool
	minHeight         float32
	extraJumpActive   func() bool
	extraPeekActive   func() bool
	bindTreePointer   func(ui.Element)
}

func renderNavWorkbenchPane(d *navWorkbenchDemo, openSettings func(), compact bool) {
	renderNavWorkbenchPaneWith(d, navWorkbenchPaneOptions{
		openSettings:      openSettings,
		compact:           compact,
		revealAfterSearch: !compact,
	})
}

func (d *navWorkbenchDemo) ensureInit() {
	if !d.initialized {
		d.init("zh-Hans")
	}
}

func (d *navWorkbenchDemo) searching() bool {
	return strings.TrimSpace(d.Filter.SearchQuery) != ""
}

// Facets and attention mode use temporary disclosure just like search.
// Reveal once the tree is bound to persistent disclosure again.
func (d *navWorkbenchDemo) watchSearchChoice() {
	type filters struct{ searching, temporary bool }
	ui.Watch(func() filters {
		d.Filter.Track()
		return filters{d.searching(), d.Prefs.AttentionOnly || d.Prefs.ActiveFacetCount() != 0}
	}, func(f, _ filters) {
		if f.searching {
			if d.search == nil {
				d.search = &navWorkbenchSearch{initialID: d.SelectedID}
			}
			return
		}
		search := d.search
		if search == nil {
			return
		}
		if search.choiceID != "" && search.choiceID != search.initialID && search.choiceID == d.SelectedID {
			if f.temporary {
				return
			}
			d.reveal(search.choiceID)
		}
		d.search = nil
	})
}

func renderNavWorkbenchPaneWith(d *navWorkbenchDemo, opts navWorkbenchPaneOptions) {
	c := ui.Current()
	compact := opts.compact
	openSettings := opts.openSettings
	d.ensureInit()
	d.watchArchives()
	ui.OnCleanup(d.HoverScope.Dismiss)
	paneW, paneH := float32(340), float32(512)
	if compact {
		paneW, paneH = 290, 176
	}
	localeMemo := ui.NewMemo(func() string {
		locale := c.Locale()
		d.init(locale)
		return locale
	})
	type filteredTree struct {
		projects []sidebar.WorkspaceProject
		empty    bool
	}
	filtered := ui.NewMemo(func() *filteredTree {
		_ = localeMemo.Get()
		d.Filter.Track()
		projects, filtering := d.Filter.FilterProjects(d.Projects, d.Prefs)
		return &filteredTree{projects, filtering && len(projects) == 0}
	})
	if opts.revealAfterSearch {
		d.watchSearchChoice()
	}
	index := ui.NewMemo(func() *navObjects {
		_ = localeMemo.Get()
		return d.navObjects()
	})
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
					OnNewProject: func() { d.createProject(c.Locale()) },
					OnNewSession: func() {
						pID, wID := d.targetProjectAndWorktree()
						d.createSessionInTarget(c.Locale(), pID, wID)
					},
					OnExpandAll:    func() { d.Filter.ViewMenuOpen = false; d.expandAllWorktrees(c.Locale()) },
					OnMarkAllRead:  func() { d.Filter.ViewMenuOpen = false; d.markAllSessionsRead(c.Locale()) },
					OnOpenSettings: openSettings,
					OnViewReset:    func() { d.LastEvent.Set(navWorkbenchCopy(c.Locale(), "EventViewReset")) },
				})
			})
			ui.Show(func() bool { return filtered.Get().empty }, func() {
				sidebar.WorkspaceEmptyFilterFooter(&d.Filter, sidebar.WorkspaceEmptyFilterOptions{
					Prefs:    &d.Prefs,
					Projects: func() []sidebar.WorkspaceProject { return d.Projects },
				})
			})
		}
	}
	type treeConfig struct {
		showWorktrees      bool
		runtimeTagMode     sidebar.RuntimeTagMode
		hideWorkerBadges   bool
		badgeTint          theme.Tint
		dotSemantics       session.DotSemantics
		dotSaturation      session.DotSaturation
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
				Label:               liveText(navWorkbenchCopy, "Name"),
				SelectedID:          func() string { d.Filter.Track(); return d.SelectedID },
				Filter:              &d.Filter,
				ShowWorktrees:       cfg.showWorktrees,
				RuntimeTagMode:      cfg.runtimeTagMode,
				HideWorkerBadges:    cfg.hideWorkerBadges,
				BadgeTint:           cfg.badgeTint,
				StatusDotSemantics:  cfg.dotSemantics,
				StatusDotSaturation: cfg.dotSaturation,
				HideWorktreeGuides:  cfg.hideWorktreeGuides,
				HideWorktreeNodes:   cfg.hideWorktreeNodes,
				Jump: sidebar.WorkspaceJumpOptions{
					Enabled:  func() bool { return !compact && d.JumpEnabled.Get() },
					Modifier: cfg.jumpMod,
					ForceActive: func() bool {
						if compact {
							return false
						}
						return d.jumpSimulationActive() || (opts.extraJumpActive != nil && opts.extraJumpActive())
					},
				},
				WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
					Enabled:  func() bool { return !compact && d.WorktreePeekEnabled.Get() },
					Modifier: cfg.peekMod,
					ForceActive: func() bool {
						if compact {
							return false
						}
						return d.peekSimulationActive() || (opts.extraPeekActive != nil && opts.extraPeekActive())
					},
				},
				AnimateChanges: true,
				Scroll:         d.Scroll,
				Header:         headerFn,
				OnSelectWorktree: func(_, wtID string) {
					d.setSelection(wtID)
					d.Filter.Invalidate()
					d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(c.Locale(), "EventOpenedWorktree"), wtID))
				},
				OnSelectSession: func(_, _, sID string) {
					d.openSession(sID)
					d.Filter.Invalidate()
					d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(c.Locale(), "EventOpenedSession"), sID))
				},
				OnProjectTail: func(project sidebar.WorkspaceProject, row ui.Element) {
					if compact {
						return
					}
					label := liveText(projectNavigationText, "new")
					id := project.ID
					action := sidebar.RowAction(row, label, icons.MessageSquarePlus()).Label(func() string { return label() + " · " + project.Label })
					mount.BindGuardedClick(action, func() bool {
						for i := range d.Projects {
							if d.Projects[i].ID == id {
								return !d.Projects[i].Disabled
							}
						}
						return false
					}, func() { d.createSessionInTarget(c.Locale(), id, "") })
				},
				OnWorktreeTail: func(project sidebar.WorkspaceProject, wt sidebar.WorkspaceWorktree, row ui.Element) {
					if compact {
						return
					}
					pid, wid := project.ID, wt.ID
					openLabel := liveText(navWorkbenchCopy, "OpenWorktreeAction")
					newLabel := liveText(projectNavigationText, "new")
					// Tree items are read as a single node, including their inline actions.
					row.Description(func() string { return project.Label + " · " + openLabel() + " · " + newLabel() })
					// Both actions share the same row and hover region.
					hot := ui.NewSignal(false)

					actions := ui.Row().Style(style.Gap(theme.SpaceHairline), style.Align(style.Center), style.NoShrink(true))
					over := ui.NewSignal(false)
					actions.OnHover(over.Set).Children(func() {
						active := func() bool { return hot.Get() || over.Get() }
						action := func(label func() string, icon *ui.SVG, invoke func(*sidebar.WorkspaceWorktree)) {
							b := button.IconButton(func() string { return label() + " · " + wt.Branch }, icon, button.Style{Variant: button.Quiet, Size: button.Small})
							b.Label(func() string { return label() + " · " + project.Label + " · " + wt.Branch })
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
							d.setSelection(wid)
							d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(c.Locale(), "EventOpenedWorktree"), w.Branch))
							d.Filter.Invalidate()
						})
						action(newLabel, icons.MessageSquarePlus(), func(*sidebar.WorkspaceWorktree) { d.createSessionInTarget(c.Locale(), pid, wid) })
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
						st = new(undobutton.State)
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
						archive := undobutton.Button(st, func() string { return projectNavigationText(c.Locale(), "archive") + " · " + title() }, undobutton.Options{
							Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}, Icon: icons.Archive,
							UndoLabel:    func() string { return projectNavigationText(c.Locale(), "undo") + " · " + title() },
							SuccessLabel: func() string { return projectNavigationText(c.Locale(), "archived") + " · " + title() },
							OnCommit: func(ticket uint64) {
								s := d.findSessionByID(id)
								if d.Archives[id] != st || s == nil || s.Exiting || !st.Complete(ticket, nil) {
									return
								}
								d.Archived[id] = true
								s.Exiting = true
								loc := d.locale
								if loc == "" {
									loc = "zh-Hans"
								}
								d.LastEvent.Set(fmt.Sprintf("%s · %s", navWorkbenchCopy(loc, "EventRemovedSession"), s.Title))
								if d.SelectedID == id {
									d.selectFallback()
								}
								d.Filter.Invalidate()
							},
						})
						sidebar.StyleRowAction(row, archive, func() bool { return st.Phase() != undobutton.Idle || hover.Get() }).Style(style.Position(style.Absolute), style.Insets(0))
					})
					return false
				},
				SessionTailActive: func(_, _, id string) bool { return d.Archives[id].Phase() != undobutton.Idle },
				OnWorktreeRow: func(p sidebar.WorkspaceProject, w sidebar.WorkspaceWorktree, row ui.Element) {
					if !compact {
						d.worktreeOverlays(row, objects, p.ID, w.ID)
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
					d.sessionOverlays(row, objects, p.ID, wid, s.ID)
				},
			})
			paneAttrs := []style.Attr{
				style.MaxWidth(style.Percent(100)),
				theme.Style(func(t *theme.Tokens) style.Attr {
					bg := style.Palette.Background
					if t.Mode == theme.AppearanceBlack {
						bg = t.Surface.Canvas
					}
					return style.Of(style.Background(bg), style.Radius(t.Radius.Panel), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(t.Border.Subtle))
				}),
			}
			if opts.fillWidth {
				paneAttrs = append(paneAttrs, style.Width(style.Fill), style.MinWidth(0))
			} else {
				paneAttrs = append(paneAttrs, style.Width(paneW))
			}
			switch {
			case opts.flexGrow:
				paneAttrs = append(paneAttrs, style.Grow(1), style.MinHeight(opts.minHeight))
			case opts.height != nil:
				paneAttrs = append(paneAttrs, style.Height(opts.height))
			default:
				paneAttrs = append(paneAttrs, style.Height(paneH))
			}
			pane.Style(paneAttrs...)
			if opts.bindTreePointer != nil {
				opts.bindTreePointer(pane)
			}
		})
	}
	wrapAttrs := []style.Attr{style.MaxWidth(style.Percent(100))}
	if opts.fillWidth {
		wrapAttrs = append(wrapAttrs, style.Width(style.Fill), style.MinWidth(0))
	}
	if opts.flexGrow {
		wrapAttrs = append(wrapAttrs, style.Grow(1), style.MinHeight(opts.minHeight))
	}
	if compact {
		galleryReduced(true, mountTree, wrapAttrs...)
	} else {
		galleryWithReduced(d.Reduced, mountTree, wrapAttrs...)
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
		{ID: "minimal", Label: navWorkbenchCopy(locale, "DotSemMinimal")},
	}
}

func navDotSaturationOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "standard", Label: navWorkbenchCopy(locale, "DotSatStandard")},
		{ID: "soft", Label: navWorkbenchCopy(locale, "DotSatSoft")},
		{ID: "mono", Label: navWorkbenchCopy(locale, "DotSatMono")},
	}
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
	openFullSettings := func() { s.openNavCatalogCode("WorkspaceTree-02") }
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: navWorkbenchCopy(s.locale, "UsageTitle"),
			Preview: func(_ float32) {
				c := ui.Current()
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
					renderNavWorkbenchPane(d, openFullSettings, false)
					ui.Text(func() string {
						return galleryText(c.Locale(), "projectNavWorkbenchHint", map[string]any{
							"jump": d.jumpModifierLabel(),
							"peek": d.worktreePeekModifierLabel(),
						})
					}).Style(navCaption(), style.TextColor(style.Palette.TextMuted), style.TextAlign(style.Center))
				})
			},
			SettingsTitle: navWorkbenchCopy(s.locale, "DebugControlsTitle"),
			Settings: func() {
				renderNavWorkbenchSideControls(d, openFullSettings)
			},
			Feedback: func() { navEventFeedback(d.LastEvent) },
		}},
		Code: compiledExample("WorkspaceTree-01"),
	}
}

func (d *navWorkbenchDemo) spotlightButtons(caption bool) {
	c := ui.Current()
	jumpDisabled := inverted(d.JumpEnabled)
	peekDisabled := func() bool { return !d.peekEnabled() }
	for _, item := range []struct {
		key           string
		mod           func() string
		icon          *ui.SVG
		disabled      func() bool
		active, other *ui.Signal[bool]
	}{
		{"projectNavWorkbenchActSimulateJump", d.jumpModifierLabel, icons.Hash(), jumpDisabled, d.JumpSimulated, d.WorktreePeekSimulated},
		{"projectNavWorkbenchActSimulateWorktreePeek", d.worktreePeekModifierLabel, icons.Eye(), peekDisabled, d.WorktreePeekSimulated, d.JumpSimulated},
	} {
		item := item
		label := func() string {
			return galleryText(c.Locale(), item.key, map[string]any{"mod": item.mod()})
		}
		ui.DynamicOn(func() button.Variant {
			if item.active.Get() && !item.disabled() {
				return button.Primary
			}
			return button.Neutral
		}, func(v button.Variant) {
			b := button.Button(label, button.Options{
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
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl)).Children(func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceTight)).Children(func() {
			ui.Text(liveText(navWorkbenchCopy, "LabTitle")).Style(navCaption(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(theme.SpaceTight)).Children(func() {

				d.spotlightButtons(false)
				button.Button(liveText(navWorkbenchCopy, "ActNewSession"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.MessageSquarePlus,
				}).OnClick(func() {
					pID, wID := d.targetProjectAndWorktree()
					d.createSessionInTarget(c.Locale(), pID, wID)
				})
				button.Button(liveText(navWorkbenchCopy, "ActNewWorktreeSession"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.GitBranch,
				}).OnClick(func() { d.createWorktreeWithSession(c.Locale()) })
				button.Button(liveText(navWorkbenchCopy, "ActBatchThree"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.Layers,
				}).OnClick(func() { d.createBatchThree(c.Locale()) })
				button.Button(liveText(navWorkbenchCopy, "ActToggleHibernate"), button.Options{
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
					Icon:  icons.Moon,
				}).OnClick(func() { d.toggleHibernateSelected(c.Locale()) })
				button.Button(liveText(navWorkbenchCopy, "ActRemoveSession"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
					Icon:  icons.Archive,
				}).OnClick(func() { d.removeSelectedSession(c.Locale()) })
				button.Button(liveText(navWorkbenchCopy, "ActRemoveWorktree"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
					Icon:  icons.Trash,
				}).OnClick(func() { d.removeSelectedWorktree(c.Locale()) })
				button.Button(liveText(navSettingsCopy, "Reset"), button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Small},
					Icon:  icons.RotateCcw,
				}).OnClick(func() { d.reset(c.Locale()) })
			})
		})

		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(theme.SpaceControl, 0, 0, 0), style.Gap(theme.SpaceControl), paintutil.BorderHairline(theme.TokensOf()), style.BorderWidth(1, 0, 0, 0)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(liveText(navWorkbenchCopy, "QuickTogglesTitle")).
					Style(navCaption(), style.FontWeight(600), style.TextColor(style.Palette.TextMuted))
				if openFullSettings != nil {
					button.Button(liveText(navWorkbenchCopy, "OpenFullSettings"), button.Options{
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
						Icon:  icons.SlidersHorizontal,
					}).OnClick(openFullSettings)
				}
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "ShowWorktreesToggle")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				d.showSwitch(&d.Prefs.HideWorktrees, toggle.SwitchOptions{Label: label}, nil)
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.PaddingStart(theme.SpaceControl), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "ShowWorktreeNodesToggle")
				textColor := theme.Color(func(t *theme.Tokens) style.Color {
					if d.worktreesHidden() {
						return t.Disabled.Text
					}
					return style.Palette.Text
				})
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(textColor), style.SingleLine(true)).AccessHidden(true)
				d.showSwitch(&d.Prefs.HideWorktreeNodes, toggle.SwitchOptions{
					Label: label,
				}, d.worktreesHidden)
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "ShowWorkerBadgesToggle")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				d.showSwitch(&d.Prefs.HideWorkerBadges, toggle.SwitchOptions{Label: label}, nil)
			})
			settings.TintRow(&d.BadgeTintEdit, d.BadgeTint, settings.TintRowOptions{
				Title: liveText(navWorkbenchCopy, "BadgeTintLabel"),
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "ShowRuntimeTagToggle")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				d.showSwitch(&d.Prefs.HideRuntimeTag, toggle.SwitchOptions{Label: label}, nil)
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.PaddingStart(theme.SpaceControl), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "AlwaysShowRuntimeToggle")
				textColor := theme.Color(func(t *theme.Tokens) style.Color {
					if d.runtimeHidden() {
						return t.Disabled.Text
					}
					return style.Palette.Text
				})
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(textColor), style.SingleLine(true)).AccessHidden(true)
				galleryWithReduced(d.Reduced, func() {
					toggle.Switch(d.AlwaysShowRuntimeTag, toggle.SwitchOptions{
						Label: label,
					}).Disabled(d.runtimeHidden)
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "DotSemanticsLabel")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				ui.Box().Style(style.Width(264), style.MaxWidth(style.Percent(100))).Children(func() {
					segmented.Segmented(d.DotSemantics, func() []segmented.SegmentOption { return navDotSemanticsOptions(c.Locale()) }, segmented.Options{
						Label: label, Size: button.Small, Block: true,
					})
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "DotSaturationLabel")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				ui.Box().Style(style.Width(264), style.MaxWidth(style.Percent(100))).Children(func() {
					segmented.Segmented(d.DotSaturation, func() []segmented.SegmentOption { return navDotSaturationOptions(c.Locale()) }, segmented.Options{
						Label: label, Size: button.Small, Block: true,
					})
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "JumpEnabledToggle")
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(style.Palette.Text), style.SingleLine(true)).AccessHidden(true)
				galleryWithReduced(d.Reduced, func() {
					toggle.Switch(d.JumpEnabled, toggle.SwitchOptions{Label: label})
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				label := liveText(navWorkbenchCopy, "WorktreePeekEnabledToggle")
				textColor := theme.Color(func(t *theme.Tokens) style.Color {
					if d.worktreesHidden() {
						return t.Disabled.Text
					}
					return style.Palette.Text
				})
				ui.Text(label).Style(paintutil.LabelSize(theme.TokensOf()), style.TextColor(textColor), style.SingleLine(true)).AccessHidden(true)
				galleryWithReduced(d.Reduced, func() {
					toggle.Switch(d.WorktreePeekEnabled, toggle.SwitchOptions{
						Label: label,
					}).Disabled(d.worktreesHidden)
				})
			})

			checkbox.Checkbox(d.Reduced, checkbox.Options{Label: liveText(navHoverCopy, "Reduced")})
		})
	})
}

func projectNavigationWorkbenchCatalogEntry() CatalogEntry {
	return CatalogEntry{
		key:              projectNavigationWorkbenchID,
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
