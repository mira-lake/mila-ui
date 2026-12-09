package sidebar

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type workspaceViewMenuMountKey struct{}

func closeWorkspaceViewMenu(open *bool) { *open = false }

type workspaceSearchFocusState struct {
	wasOpen        bool
	restoreTrigger bool
}

// WorkspaceDisplayControls selects which optional view-menu display switches
// and visibility toggles are offered by [WorkspaceSectionBar]. All enabled
// controls read and update [WorkspacePrefs].
type WorkspaceDisplayControls struct {
	Worktrees       bool
	WorktreeGuides  bool
	WorktreeNodes   bool
	WorkerBadges    bool
	RuntimeTag      bool
	HoverCard       bool
	RevealHighlight bool
}

func (dc WorkspaceDisplayControls) displayProps(prefs WorkspacePrefs) (total, visible int) {
	check := func(enabled, shown bool) {
		if !enabled {
			return
		}
		total++
		if shown {
			visible++
		}
	}
	check(dc.WorktreeGuides, prefs.ShowWorktreeGuides())
	check(dc.WorktreeNodes, prefs.ShowWorktreeNodes())
	check(dc.WorkerBadges, prefs.ShowWorkerBadges())
	check(dc.RuntimeTag, prefs.ShowRuntimeTag())
	check(dc.HoverCard, prefs.HoverEnabled())
	return total, visible
}

func (dc WorkspaceDisplayControls) showAllDisplayProps(prefs *WorkspacePrefs) {
	if dc.WorktreeGuides {
		prefs.HideWorktreeGuides = false
	}
	if dc.WorktreeNodes {
		prefs.HideWorktreeNodes = false
	}
	if dc.WorkerBadges {
		prefs.HideWorkerBadges = false
	}
	if dc.RuntimeTag {
		prefs.HideRuntimeTag = false
	}
	if dc.HoverCard {
		prefs.DisableHoverCard = false
	}
}

func (dc WorkspaceDisplayControls) isModified(prefs WorkspacePrefs) bool {
	if dc.Worktrees && !prefs.ShowWorktrees() {
		return true
	}
	if dc.RevealHighlight && !prefs.RevealHighlight() {
		return true
	}
	total, visible := dc.displayProps(prefs)
	return total > 0 && visible < total
}

// WorkspaceSectionBarOptions configures [WorkspaceSectionBar], the reusable
// section header, inline quick-search row, composable view/filter menu, and
// active-filter banner placed above a [WorkspaceTree].
type WorkspaceSectionBarOptions struct {
	// Title overrides the localized section title ("Projects", or "Priority"
	// while Prefs.AttentionOnly is true).
	Title string
	// AttentionCount optionally supplies a precomputed attention count when
	// Prefs.AttentionOnly is true, avoiding a second scan of projects. Nil falls
	// back to computing [AttentionCount](projects) on demand; non-nil uses the
	// explicit value (0 or negative omits the numeric suffix).
	AttentionCount *int
	// HideSearchButton omits the inline search toggle button when an outer
	// header row already exposes a search trigger wired to state.SearchOpen.
	HideSearchButton bool
	// HideBottomBorder omits the bottom hairline divider below the bar.
	HideBottomBorder bool
	// Padding insets the bar (top, right, bottom, left). Zero value uses
	// theme.SpaceTight on all sides.
	Padding [4]float32
	// Prefs binds persistent sort, filter, visibility, display, and section
	// collapse preferences. Leave nil to fall back to state's internal copy.
	Prefs *WorkspacePrefs
	// OnPrefsChange reports a cloned snapshot whenever any user action in
	// WorkspaceSectionBar mutates Prefs.
	OnPrefsChange func(WorkspacePrefs)
	// DisplayControls selects which optional view-menu display switches and
	// visibility toggles are offered.
	DisplayControls WorkspaceDisplayControls
	// Collapsible turns the section title into a full-row collapsible section
	// toggle reading and mutating Prefs.SectionCollapsed. When expanded, a
	// subtle trailing chevron appears while hovering or focusing the header row;
	// when collapsed, the trailing chevron and optional item count remain visible.
	Collapsible bool
	// CollapsedCount optionally overrides the quiet item count shown beside the
	// trailing chevron while Prefs.SectionCollapsed is true. Nil derives
	// len(projects) (omitted when 0); non-nil renders non-negative values
	// (including 0) verbatim and suppresses the count when negative.
	CollapsedCount *int
	// ManageLabel optionally overrides the accessible label and tooltip for the
	// hover-revealed management action button when OnManage is non-nil.
	ManageLabel string
	// ReduceMotion forwards motion reduction to toolbar buttons and menus.
	ReduceMotion bool

	OnManage       func()
	OnNewProject   func()
	OnNewSession   func()
	OnExpandAll    func()
	OnMarkAllRead  func()
	OnOpenSettings func()
	OnViewReset    func()
	OnClearFilters func()
	// OnSearchDismissed runs when the user closes the inline search row via
	// Escape so callers hosting an external search trigger can restore focus.
	OnSearchDismissed func()
}

func sectionStripPassThrough(float32, float32, ui.Rect) bool { return false }

// WorkspaceSectionBar renders the reusable project/priority section header,
// optional inline search input, composable view/filter dropdown menu, and
// active-filter summary strip for a [WorkspaceTree]. Passing a nil state emits
// a hidden zero-size placeholder and returns an empty element.
func WorkspaceSectionBar(c *ui.Context, state *WorkspaceFilterState, projects []WorkspaceProject, o WorkspaceSectionBarOptions) ui.Element {
	if state == nil {
		ui.Box(c).Absolute().Size(0, 0).Hidden(true).IgnoreInput(true).AccessHidden(true)
		return ui.Element{}
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	notifyPrefs := func() {
		if o.OnPrefsChange != nil {
			o.OnPrefsChange(prefs.Clone())
		}
	}

	tok := theme.TokensOf(c)
	activeFilters := prefs.ActiveViewFilterCount(projects)

	pad := o.Padding
	if pad == ([4]float32{}) {
		pad = [4]float32{theme.SpaceTight, theme.SpaceTight, theme.SpaceTight, theme.SpaceTight}
	}

	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).
		Padding(pad[0], pad[1], pad[2], pad[3])
	if !o.HideBottomBorder {
		root.BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Hairline)
	}
	focusState := ui.Local(root, "ws-search-focus", func() workspaceSearchFocusState {
		return workspaceSearchFocusState{}
	})

	title := strings.TrimSpace(o.Title)
	if title == "" {
		if prefs.AttentionOnly {
			var n int
			if o.AttentionCount != nil {
				n = *o.AttentionCount
			} else {
				n = AttentionCount(projects)
			}
			if n > 0 {
				title = i18n.Text(c, "workspaceNavPriorityCount", map[string]any{"count": n})
			} else {
				title = i18n.Text(c, "workspaceNavPriority", nil)
			}
		} else {
			title = i18n.Text(c, "workspaceNavProjects", nil)
		}
	}

	rtl := c.Direction() == ui.RightToLeft
	reduced := motion.Reduced(c, o.ReduceMotion)
	isBlack := tok.Mode == theme.AppearanceBlack

	root.Children(func() {
		searchTrigger := renderWorkspaceSectionHeader(c, state, prefs, projects, title, activeFilters, tok, o, notifyPrefs, rtl, reduced, isBlack)
		renderWorkspaceSearchStrip(c, state, focusState, searchTrigger, o)
		if activeFilters > 0 {
			renderWorkspaceFilterSummary(c, state, prefs, activeFilters, tok, o, notifyPrefs)
		}
	})
	return root
}

func renderWorkspaceSectionHeader(
	c *ui.Context,
	state *WorkspaceFilterState,
	prefs *WorkspacePrefs,
	projects []WorkspaceProject,
	title string,
	activeFilters int,
	tok theme.Tokens,
	o WorkspaceSectionBarOptions,
	notifyPrefs func(),
	rtl, reduced, isBlack bool,
) ui.Element {
	var searchTrigger ui.Element
	collapsible := o.Collapsible
	var head ui.Element
	var chevSlot ui.Element
	rowBox := ui.Grid(c.Key("ws-bar-header")).Columns(1).FillWidth().MinWidth(0).Height(30).Radius(tok.Radius.Control)
	rowHovered := rowBox.Hovered()

	rowBox.Children(func() {
		if collapsible {
			collapsed := prefs.SectionCollapsed
			c.Key("ws-bar-collapse")
			head = button.Button(c, title, button.Options{
				Style: button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: o.ReduceMotion,
				},
				Content: func() {},
			}).ColumnStart(1).RowStart(1).FillWidth().Height(30).Padding(0).
				Expanded(!collapsed).OnClick(func() {
				prefs.SectionCollapsed = !prefs.SectionCollapsed
				notifyPrefs()
			})
			if rowHovered && !head.Hovered() {
				if isBlack {
					rowBox.Border(theme.BorderWidthBase, tok.Action.GhostBorderHover)
				} else {
					rowBox.Background(tok.Action.GhostHover)
				}
			}
		}

		face := ui.Row(c.Key("ws-bar-content")).ColumnStart(1).RowStart(1).
			FillWidth().MinWidth(0).Height(30).
			PaddingStart(theme.SpaceTight).PaddingEnd(1).
			AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.SpaceMicro)
		if collapsible {
			face.HitTest(sectionStripPassThrough)
		}

		headKeyFocused := head.Valid() && head.FocusVisible()
		titleInk := tok.Text.Secondary
		if collapsible && (rowHovered || headKeyFocused) {
			titleInk = tok.Text.Primary
		}
		chevInk := tok.Text.Faint
		if rowHovered || headKeyFocused {
			chevInk = tok.Text.Muted
		}

		face.Children(func() {
			leftGroup := ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(theme.SpaceMicro)
			if collapsible {
				leftGroup.HitTest(sectionStripPassThrough)
			}
			leftGroup.Children(func() {
				titleEl := ui.Text(c, title).
					FontSize(tok.Typography.Caption).FontWeight(600).
					TextColor(titleInk).SingleLine().Ellipsis("…")
				if collapsible {
					titleEl.IgnoreInput(true).AccessHidden(true)
				}

				if collapsible {
					collapsed := prefs.SectionCollapsed
					var count int
					showCount := false
					if o.CollapsedCount != nil {
						count = *o.CollapsedCount
						showCount = count >= 0
					} else {
						count = len(projects)
						showCount = count > 0
					}
					targetAngle := float32(0)
					if collapsed {
						targetAngle = -90
						if rtl {
							targetAngle = 90
						}
					}
					chevSlot = ui.Box(c.Key("ws-bar-chev")).Size(theme.IconMicro, theme.IconMicro).Shrink(0).Center().IgnoreInput(true).AccessHidden(true)
					chevSlot.Children(func() {
						angle := targetAngle
						if !reduced {
							angle = chevSlot.AnimateTo("ws-bar-chev-angle", targetAngle, ui.Animation{Duration: theme.DurationNormal})
						}
						ui.Icon(c, icons.ChevronDown()).Size(theme.IconMicro, theme.IconMicro).Rotate(angle).TextColor(chevInk).IgnoreInput(true).AccessHidden(true)
					})
					if !collapsed && !rowHovered && !headKeyFocused {
						chevSlot.Opacity(0)
					}
					if collapsed && showCount {
						ui.Text(c, strconv.Itoa(count)).
							FontSize(tok.Typography.Caption).FontFeatures("tnum").
							TextColor(chevInk).SingleLine().Shrink(0).IgnoreInput(true).AccessHidden(true)
					}
				}

				if o.OnManage != nil {
					manageLabel := strings.TrimSpace(o.ManageLabel)
					if manageLabel == "" {
						manageLabel = i18n.Text(c, "workspaceNavManageProjects", nil)
					}
					c.Key("ws-bar-manage")
					manageBtn := button.IconButton(c, manageLabel, icons.ArrowUpRight(), button.Style{
						Variant:      button.Quiet,
						Size:         button.Compact,
						ReduceMotion: o.ReduceMotion,
					}).Tooltip(manageLabel).OnClick(o.OnManage)
					dimQuietSectionButton(manageBtn, tok.Text.Faint, tok.Text.Primary, false)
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
				}
			})

			actionsGroup := ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(theme.SpaceHairline)
			if collapsible {
				actionsGroup.HitTest(sectionStripPassThrough)
			}
			actionsGroup.Children(func() {
				if !o.HideSearchButton {
					searchActive := state.SearchOpen || strings.TrimSpace(state.SearchQuery) != ""
					searchVariant := button.Quiet
					if searchActive {
						searchVariant = button.Neutral
					}
					searchLabel := i18n.Text(c, "workspaceNavSearch", nil)
					c.Key("ws-bar-search")
					searchTrigger = button.Button(c, searchLabel, button.Options{
						Icon:  icons.Search(),
						Style: button.Style{Variant: searchVariant, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
					}).Tooltip(searchLabel).OnClick(func() {
						state.SearchOpen = !state.SearchOpen
						if !state.SearchOpen {
							state.SearchQuery = ""
						}
					})
					dimQuietSectionButton(searchTrigger, tok.Text.Faint, tok.Text.Primary, searchActive)
				}

				viewModified := isWorkspaceViewModified(*prefs, activeFilters, o.DisplayControls)
				viewActive := state.ViewMenuOpen || activeFilters > 0 || viewModified
				viewVariant := button.Quiet
				if viewActive {
					viewVariant = button.Neutral
				}
				viewLabel := i18n.Text(c, "workspaceNavViewMenu", nil)
				viewTooltip := viewLabel
				if activeFilters > 0 {
					viewTooltip = i18n.Text(c, "workspaceNavViewMenuCount", map[string]any{"count": activeFilters})
				}
				c.Key("ws-bar-view-menu")
				menuHost := ui.Row(c).MinWidth(0).AlignItems(ui.Center).Disabled(c.WindowHidden())
				mount.Bind(c, menuHost, workspaceViewMenuMountKey{}, &state.ViewMenuOpen, closeWorkspaceViewMenu)
				menuHost.Children(func() {
					anchor := ui.Box(c.Key("ws-view-menu-anchor")).MinWidth(0)
					if c.WindowHidden() || anchor.IsDisabled() {
						state.ViewMenuOpen = false
					}
					anchor.Children(func() {
						triggerOpts := button.Options{
							Icon:  icons.ListFilter(),
							Style: button.Style{Variant: viewVariant, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
						}
						m := button.MenuButton(c, &state.ViewMenuOpen, viewLabel, triggerOpts)
						if isBlack && m.Open() {
							m.Trigger.Border(theme.BorderWidthBase, tok.Selection.Border)
						}
						dimQuietSectionButton(m.Trigger, tok.Text.Faint, tok.Text.Primary, viewActive || m.Open())
						m.Trigger.Tooltip(viewTooltip)
						if m.Open() {
							menu.BuildPopup(c, m, workspaceViewMenuGroups(c, state, prefs, projects, activeFilters, o, notifyPrefs), menu.Options{
								Label:     viewLabel,
								Placement: menu.MenuBelowStart,
								Width:     264,
								MaxHeight: 520,
								Trigger:   triggerOpts,
								OnAction: func(id string) {
									handleWorkspaceViewMenuAction(prefs, id, o, notifyPrefs)
								},
							}, true)
						}
					})
				})

				if o.OnNewProject != nil {
					newProjLabel := i18n.Text(c, "workspaceNavNewProject", nil)
					c.Key("ws-bar-new-project")
					newProjBtn := button.Button(c, newProjLabel, button.Options{
						Icon:  icons.FolderPlus(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
					}).Tooltip(newProjLabel).OnClick(o.OnNewProject)
					dimQuietSectionButton(newProjBtn, tok.Text.Faint, tok.Text.Primary, false)
				}

				if o.OnNewSession != nil {
					newSessLabel := i18n.Text(c, "workspaceNavNewSession", nil)
					c.Key("ws-bar-new-session")
					newSessBtn := button.Button(c, newSessLabel, button.Options{
						Icon:  icons.MessageSquarePlus(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
					}).Tooltip(newSessLabel).OnClick(o.OnNewSession)
					dimQuietSectionButton(newSessBtn, tok.Text.Faint, tok.Text.Primary, false)
				}
			})
		})
	})
	return searchTrigger
}

func renderWorkspaceSearchStrip(
	c *ui.Context,
	state *WorkspaceFilterState,
	focusState *workspaceSearchFocusState,
	searchTrigger ui.Element,
	o WorkspaceSectionBarOptions,
) {
	if state.SearchOpen {
		searchRow := ui.Row(c.Key("ws-bar-search-row")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro)
		searchRow.OnShortcut(0, ui.KeyEscape, func() {
			state.SearchQuery = ""
			state.SearchOpen = false
			focusState.restoreTrigger = true
			if o.OnSearchDismissed != nil {
				o.OnSearchDismissed()
			}
		})
		searchRow.Children(func() {
			c.Key("ws-bar-search-input")
			editor := input.SearchInput(c, &state.SearchQuery, input.SearchOptions{
				Label:              i18n.Text(c, "workspaceNavSearch", nil),
				Placeholder:        i18n.Text(c, "workspaceNavSearchPlaceholder", nil),
				ClearLabel:         i18n.Text(c, "workspaceNavClearFilter", nil),
				Size:               button.Small,
				DisableEscapeClear: true,
				ReduceMotion:       o.ReduceMotion,
			})
			if !focusState.wasOpen {
				editor.Focus()
			}
		})
	} else if focusState.restoreTrigger {
		focusState.restoreTrigger = false
		if searchTrigger.Valid() {
			searchTrigger.Focus()
		}
	}
	focusState.wasOpen = state.SearchOpen
}

func renderWorkspaceFilterSummary(
	c *ui.Context,
	state *WorkspaceFilterState,
	prefs *WorkspacePrefs,
	activeFilters int,
	tok theme.Tokens,
	o WorkspaceSectionBarOptions,
	notifyPrefs func(),
) {
	summary := i18n.Text(c, "workspaceNavActiveFilter", map[string]any{"count": activeFilters})
	clearLabel := i18n.Text(c, "workspaceNavClearFilter", nil)
	surface.Banner(c.Key("ws-bar-active-filter"), surface.BannerOptions{
		Tone:       surface.BannerNeutral,
		Icon:       icons.ListFilter(),
		Borderless: true,
		Message:    summary,
		Actions: func() {
			ui.Spacer(c).MinWidth(0)
			c.Key("ws-bar-active-filter-clear")
			button.Button(c, clearLabel, button.Options{
				Style: button.Style{Variant: button.Quiet, Size: button.Mini, ReduceMotion: o.ReduceMotion},
			}).Padding(0, theme.SpaceMicro).FontSize(tok.Typography.Micro).OnClick(func() {
				state.ClearSearch()
				prefs.ClearFilters()
				notifyPrefs()
				if o.OnClearFilters != nil {
					o.OnClearFilters()
				}
			})
		},
	}).FillWidth().Padding(theme.SpaceHairline, theme.SpaceTight).Radius(tok.Radius.Small).
		Gap(theme.SpaceInline).Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
}

// WorkspaceEmptyFilterOptions configures [WorkspaceEmptyFilterFooter].
type WorkspaceEmptyFilterOptions struct {
	// Prefs binds persistent filter preferences cleared by the footer action.
	// Leave nil to fall back to state's internal copy.
	Prefs *WorkspacePrefs
	// OnPrefsChange reports a cloned snapshot when the footer clears filters or
	// exits AttentionOnly.
	OnPrefsChange func(WorkspacePrefs)
	ReduceMotion  bool
	OnClear       func()
}

// WorkspaceEmptyFilterFooter renders the centered empty state shown when active
// search, priority/attention filtering, or view facets hide every session in a
// [WorkspaceTree]. Passing a nil state emits a hidden zero-size placeholder and
// returns an empty element.
func WorkspaceEmptyFilterFooter(c *ui.Context, state *WorkspaceFilterState, o WorkspaceEmptyFilterOptions) ui.Element {
	if state == nil {
		ui.Box(c).Absolute().Size(0, 0).Hidden(true).IgnoreInput(true).AccessHidden(true)
		return ui.Element{}
	}
	prefs := o.Prefs
	if prefs == nil {
		prefs = &state.fallbackPrefs
	}
	tok := theme.TokensOf(c)
	pureAttention := prefs.AttentionOnly &&
		strings.TrimSpace(state.SearchQuery) == "" &&
		prefs.ActiveFacetCount() == 0 &&
		!prefs.HideHibernated &&
		!prefs.HideEmptyWorktrees &&
		!prefs.hasAnyHiddenProject()

	msg := i18n.Text(c, "workspaceNavEmptyFilter", nil)
	btnLabel := i18n.Text(c, "workspaceNavClearFilter", nil)
	if pureAttention {
		msg = i18n.Text(c, "workspaceNavEmptyAttention", nil)
		btnLabel = i18n.Text(c, "workspaceNavShowAllProjects", nil)
	}

	return ui.Column(c).FillWidth().MinWidth(0).Padding(theme.SpaceGroup).Gap(theme.SpaceTight).AlignItems(ui.Center).Children(func() {
		ui.Text(c, msg).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary)
		c.Key("ws-empty-clear")
		button.Button(c, btnLabel, button.Options{
			Icon:  icons.RotateCcw(),
			Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: o.ReduceMotion},
		}).OnClick(func() {
			if pureAttention {
				prefs.AttentionOnly = false
			} else {
				state.ClearSearch()
				prefs.ClearFilters()
			}
			if o.OnPrefsChange != nil {
				o.OnPrefsChange(prefs.Clone())
			}
			if o.OnClear != nil {
				o.OnClear()
			}
		})
	})
}

func dimQuietSectionButton(b ui.Element, mutedInk, activeInk ui.Color, active bool) {
	if !b.Valid() || active || b.IsDisabled() {
		return
	}
	if b.Hovered() || b.Pressed() || b.FocusVisible() {
		b.TextColor(activeInk)
		return
	}
	b.TextColor(mutedInk)
}
