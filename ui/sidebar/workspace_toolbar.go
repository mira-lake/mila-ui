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
	"github.com/mira-lake/mila-ui/ui/theme"
)

type workspaceViewMenuMountKey struct{}

func closeWorkspaceViewMenu(open *bool) { *open = false }

type workspaceSearchFocusState struct {
	wasOpen        bool
	restoreTrigger bool
}

// WorkspaceDisplayPrefs binds optional display toggles controlled from the
// composable view menu in [WorkspaceSectionBar]. Leave any pointer nil to omit
// that toggle from the menu.
type WorkspaceDisplayPrefs struct {
	ShowWorktrees      *bool
	ShowWorktreeGuides *bool
	ShowWorktreeNodes  *bool
	ShowWorkerBadges   *bool
	ShowRuntimeTag     *bool
	HoverEnabled       *bool
	// RevealHighlight optionally binds a top-level View Options switch toggling
	// one-shot reveal sweep highlights ("Link reveal highlight"). Leave nil to
	// omit the menu entry. When non-nil, its default for modified detection and
	// reset-to-defaults is true (matching ShowWorktrees and visibility toggles),
	// and it is not counted in the Visibility submenu badge.
	RevealHighlight *bool
}

func (p WorkspaceDisplayPrefs) showWorktrees() bool {
	return p.ShowWorktrees == nil || *p.ShowWorktrees
}

func (p WorkspaceDisplayPrefs) displayProps() (total, visible int) {
	for _, ptr := range []*bool{p.ShowWorktreeGuides, p.ShowWorktreeNodes, p.ShowWorkerBadges, p.ShowRuntimeTag, p.HoverEnabled} {
		if ptr == nil {
			continue
		}
		total++
		if *ptr {
			visible++
		}
	}
	return total, visible
}

func (p WorkspaceDisplayPrefs) showAllDisplayProps() {
	for _, ptr := range []*bool{p.ShowWorktreeGuides, p.ShowWorktreeNodes, p.ShowWorkerBadges, p.ShowRuntimeTag, p.HoverEnabled} {
		if ptr != nil {
			*ptr = true
		}
	}
}

func (p WorkspaceDisplayPrefs) isModified() bool {
	if p.ShowWorktrees != nil && !*p.ShowWorktrees {
		return true
	}
	if p.RevealHighlight != nil && !*p.RevealHighlight {
		return true
	}
	total, visible := p.displayProps()
	return total > 0 && visible < total
}

// WorkspaceSectionBarOptions configures [WorkspaceSectionBar], the reusable
// section header, inline quick-search row, composable view/filter menu, and
// active-filter banner placed above a [WorkspaceTree].
type WorkspaceSectionBarOptions struct {
	// Title overrides the localized section title ("Projects", or "Priority"
	// while state.AttentionOnly is true).
	Title string
	// AttentionCount optionally supplies a precomputed attention count when
	// state.AttentionOnly is true, avoiding a second scan of projects. Negative
	// values (or zero when omitted and AttentionCountSet is false) fall back to
	// computing [AttentionCount](projects) on demand.
	AttentionCount int
	// AttentionCountSet reports whether AttentionCount is already computed by
	// the caller.
	AttentionCountSet bool
	// HideSearchButton omits the inline search toggle button when an outer
	// header row already exposes a search trigger wired to state.SearchOpen.
	HideSearchButton bool
	// HideBottomBorder omits the bottom hairline divider below the bar.
	HideBottomBorder bool
	// Padding insets the bar (top, right, bottom, left). Zero value uses
	// theme.SpaceTight on all sides.
	Padding [4]float32
	// Display binds optional view-menu display switches and visibility items.
	Display WorkspaceDisplayPrefs
	// Collapsed optionally turns the section title into a collapsible section
	// toggle reading and mutating *Collapsed. When expanded, a subtle trailing
	// chevron appears while hovering or focusing the header row; when collapsed,
	// the trailing chevron and optional item count remain visible.
	Collapsed *bool
	// CollapsedCount optionally overrides the quiet item count shown beside the
	// trailing chevron while Collapsed is true. When CollapsedCountSet is false,
	// zero defaults to len(projects) and negative values suppress the count. When
	// CollapsedCountSet is true, non-negative values (including 0) render verbatim
	// and negative values suppress the count.
	CollapsedCount int
	// CollapsedCountSet reports whether CollapsedCount was explicitly computed by
	// the caller (for example an active filter yielding 0 visible items).
	CollapsedCountSet bool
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
// active-filter summary strip for a [WorkspaceTree].
func WorkspaceSectionBar(c *ui.Context, state *WorkspaceFilterState, projects []WorkspaceProject, o WorkspaceSectionBarOptions) ui.Element {
	if state == nil {
		return ui.Box(c)
	}
	state.EnsureInit()
	tok := theme.TokensOf(c)
	showWT := o.Display.showWorktrees()
	activeFilters := state.ActiveViewFilterCount(projects, showWT)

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
		if state.AttentionOnly {
			n := o.AttentionCount
			if !o.AttentionCountSet {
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

	var searchTrigger ui.Element
	faintInk := tok.Text.Faint
	mutedInk := tok.Text.Muted
	secondaryInk := tok.Text.Secondary
	primaryInk := tok.Text.Primary
	captionSize := tok.Typography.Caption
	rtl := c.Direction() == ui.RightToLeft
	reduced := motion.Reduced(c, o.ReduceMotion)
	isBlack := tok.Mode == theme.AppearanceBlack
	selBorder := tok.Selection.Border
	ghostHover := tok.Action.GhostHover
	ghostBorderHover := tok.Action.GhostBorderHover
	controlRadius := tok.Radius.Control
	insetBg := tok.Surface.Inset
	hairlineCol := tok.Border.Hairline
	smallRadius := tok.Radius.Small
	infoText := tok.Status.Info.Text
	microSize := tok.Typography.Micro

	root.Children(func() {
		collapsible := o.Collapsed != nil
		var head ui.Element
		var chevSlot ui.Element
		rowBox := ui.Grid(c.Key("ws-bar-header")).Columns(1).FillWidth().MinWidth(0).Height(30).Radius(controlRadius)
		rowHovered := rowBox.Hovered()

		rowBox.Children(func() {
			if collapsible {
				collapsed := *o.Collapsed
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
					*o.Collapsed = !*o.Collapsed
				})
				if rowHovered && !head.Hovered() {
					if isBlack {
						rowBox.Border(theme.BorderWidthBase, ghostBorderHover)
					} else {
						rowBox.Background(ghostHover)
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
			titleInk := secondaryInk
			if collapsible && (rowHovered || headKeyFocused) {
				titleInk = primaryInk
			}
			chevInk := faintInk
			if rowHovered || headKeyFocused {
				chevInk = mutedInk
			}

			face.Children(func() {
				leftGroup := ui.Row(c).MinWidth(0).Shrink(1).AlignItems(ui.Center).Gap(theme.SpaceMicro)
				if collapsible {
					leftGroup.HitTest(sectionStripPassThrough)
				}
				leftGroup.Children(func() {
					titleEl := ui.Text(c, title).
						FontSize(captionSize).FontWeight(600).
						TextColor(titleInk).SingleLine().Ellipsis("…")
					if collapsible {
						titleEl.IgnoreInput(true).AccessHidden(true)
					}

					if collapsible {
						collapsed := *o.Collapsed
						count := o.CollapsedCount
						showCount := false
						if o.CollapsedCountSet {
							showCount = count >= 0
						} else {
							if count == 0 {
								count = len(projects)
							}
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
								FontSize(captionSize).FontFeatures("tnum").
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
						dimQuietSectionButton(manageBtn, faintInk, primaryInk, false)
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
						dimQuietSectionButton(searchTrigger, faintInk, primaryInk, searchActive)
					}

					viewModified := isWorkspaceViewModified(state, activeFilters, o.Display)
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
								m.Trigger.Border(theme.BorderWidthBase, selBorder)
							}
							dimQuietSectionButton(m.Trigger, faintInk, primaryInk, viewActive || m.Open())
							m.Trigger.Tooltip(viewTooltip)
							if m.Open() {
								menu.BuildPopup(c, m, workspaceViewMenuGroups(c, state, projects, activeFilters, o), menu.Options{
									Label:     viewLabel,
									Placement: menu.MenuBelowStart,
									Width:     264,
									MaxHeight: 520,
									Trigger:   triggerOpts,
									OnAction: func(id string) {
										handleWorkspaceViewMenuAction(state, id, o)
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
						dimQuietSectionButton(newProjBtn, faintInk, primaryInk, false)
					}

					if o.OnNewSession != nil {
						newSessLabel := i18n.Text(c, "workspaceNavNewSession", nil)
						c.Key("ws-bar-new-session")
						newSessBtn := button.Button(c, newSessLabel, button.Options{
							Icon:  icons.MessageSquarePlus(),
							Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
						}).Tooltip(newSessLabel).OnClick(o.OnNewSession)
						dimQuietSectionButton(newSessBtn, faintInk, primaryInk, false)
					}
				})
			})
		})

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
				editor := input.Input(c, &state.SearchQuery, input.Options{
					Label:       i18n.Text(c, "workspaceNavSearch", nil),
					Placeholder: i18n.Text(c, "workspaceNavSearchPlaceholder", nil),
					Icon:        icons.Search(),
					Size:        button.Small,
				}).FillWidth()
				if !focusState.wasOpen {
					editor.Focus()
				}
				if state.SearchQuery != "" {
					clearLabel := i18n.Text(c, "workspaceNavClearFilter", nil)
					c.Key("ws-bar-search-clear")
					button.Button(c, clearLabel, button.Options{
						Icon:  icons.X(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true, ReduceMotion: o.ReduceMotion},
					}).Tooltip(clearLabel).OnClick(func() { state.SearchQuery = "" })
				}
			})
		} else if focusState.restoreTrigger {
			focusState.restoreTrigger = false
			if searchTrigger.Valid() {
				searchTrigger.Focus()
			}
		}
		focusState.wasOpen = state.SearchOpen

		if activeFilters > 0 {
			summary := i18n.Text(c, "workspaceNavActiveFilter", map[string]any{"count": activeFilters})
			bar := ui.Row(c.Key("ws-bar-active-filter")).FillWidth().MinWidth(0).
				Padding(theme.SpaceHairline, theme.SpaceTight).Radius(smallRadius).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.SpaceInline).
				Background(insetBg).Border(theme.BorderWidthBase, hairlineCol)
			bar.Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, icons.ListFilter()).Size(12, 12).Shrink(0).TextColor(infoText).AccessHidden(true)
					ui.Text(c, summary).FontSize(microSize).TextColor(secondaryInk).SingleLine().Ellipsis("…")
				})
				clearLabel := i18n.Text(c, "workspaceNavClearFilter", nil)
				c.Key("ws-bar-active-filter-clear")
				button.Button(c, clearLabel, button.Options{
					Style: button.Style{Variant: button.Quiet, Size: button.Mini, ReduceMotion: o.ReduceMotion},
				}).Padding(0, theme.SpaceMicro).FontSize(microSize).OnClick(func() {
					state.ClearFilters()
					if o.OnClearFilters != nil {
						o.OnClearFilters()
					}
				})
			})
		}
	})
	return root
}

// WorkspaceEmptyFilterOptions configures [WorkspaceEmptyFilterFooter].
type WorkspaceEmptyFilterOptions struct {
	ReduceMotion bool
	OnClear      func()
}

// WorkspaceEmptyFilterFooter renders the centered empty state shown when active
// search, priority/attention filtering, or view facets hide every session in a
// [WorkspaceTree].
func WorkspaceEmptyFilterFooter(c *ui.Context, state *WorkspaceFilterState, o WorkspaceEmptyFilterOptions) ui.Element {
	if state == nil {
		return ui.Box(c)
	}
	tok := theme.TokensOf(c)
	pureAttention := state.AttentionOnly &&
		strings.TrimSpace(state.SearchQuery) == "" &&
		state.ActiveFacetCount() == 0 &&
		!state.HideHibernated &&
		!state.HideEmptyWorktrees &&
		!state.hasAnyHiddenProject()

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
				state.AttentionOnly = false
			} else {
				state.ClearFilters()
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

func isWorkspaceViewModified(state *WorkspaceFilterState, activeFilters int, display WorkspaceDisplayPrefs) bool {
	return (state.Sort != "" && state.Sort != WorkspaceSortRecent) ||
		activeFilters > 0 ||
		display.isModified()
}

func workspaceSortLabel(c *ui.Context, mode string) string {
	switch mode {
	case WorkspaceSortName:
		return i18n.Text(c, "workspaceNavSortName", nil)
	case WorkspaceSortStatus:
		return i18n.Text(c, "workspaceNavSortStatus", nil)
	default:
		return i18n.Text(c, "workspaceNavSortRecent", nil)
	}
}

func workspaceViewMenuGroups(c *ui.Context, state *WorkspaceFilterState, projects []WorkspaceProject, activeFilters int, o WorkspaceSectionBarOptions) []menu.MenuGroup {
	state.PruneProjectVisibility(projects)
	sortRecent := state.Sort == "" || state.Sort == WorkspaceSortRecent
	sortName := state.Sort == WorkspaceSortName
	sortStatus := state.Sort == WorkspaceSortStatus

	facetCount := state.ActiveFacetCount()
	facetValue := ""
	if facetCount > 0 {
		facetValue = strconv.Itoa(facetCount)
	}

	totalProjects := len(projects)
	hiddenProjects := state.HiddenProjectCount(projects)
	visibleProjects := totalProjects - hiddenProjects
	projValue := strconv.Itoa(totalProjects)
	if hiddenProjects > 0 {
		projValue = strconv.Itoa(visibleProjects) + "/" + strconv.Itoa(totalProjects)
	}
	var showAllProjLabel string
	var onShowAllProj func()
	if hiddenProjects > 0 {
		showAllProjLabel = i18n.Text(c, "workspaceNavShowAll", nil)
		onShowAllProj = func() { state.ShowAllProjects(projects) }
	}
	projectItems := make([]menu.Entry, 0, len(projects))
	for _, p := range projects {
		projectItems = append(projectItems, menu.Entry{
			ID:      "proj-vis:" + p.ID,
			Label:   p.Label,
			Icon:    icons.Folder(),
			Checked: state.ProjectVisiblePtr(p.ID),
			Control: menu.MenuControlVisibility,
		})
	}

	showWT := o.Display.showWorktrees()
	var resetLabel string
	var onReset func()
	if isWorkspaceViewModified(state, activeFilters, o.Display) {
		resetLabel = i18n.Text(c, "workspaceNavReset", nil)
		onReset = func() {
			state.Sort = WorkspaceSortRecent
			if o.Display.ShowWorktrees != nil {
				*o.Display.ShowWorktrees = true
			}
			if o.Display.RevealHighlight != nil {
				*o.Display.RevealHighlight = true
			}
			o.Display.showAllDisplayProps()
			state.ResetFacets()
			if o.OnViewReset != nil {
				o.OnViewReset()
			}
		}
	}

	viewItems := []menu.Entry{
		{
			ID:     "sort",
			Label:  i18n.Text(c, "workspaceNavSort", nil),
			Icon:   icons.ArrowUpDown(),
			Value:  workspaceSortLabel(c, state.Sort),
			Active: !sortRecent,
			Children: []menu.MenuGroup{{
				ID: "sort-choices",
				Items: []menu.Entry{
					{ID: "sort-recent", Label: i18n.Text(c, "workspaceNavSortRecent", nil), Icon: icons.Clock(), Selected: &sortRecent, Active: sortRecent, KeepOpen: true},
					{ID: "sort-name", Label: i18n.Text(c, "workspaceNavSortName", nil), Icon: icons.ArrowUpDown(), Selected: &sortName, Active: sortName, KeepOpen: true},
					{ID: "sort-status", Label: i18n.Text(c, "workspaceNavSortStatus", nil), Icon: icons.CircleDot(), Selected: &sortStatus, Active: sortStatus, KeepOpen: true},
				},
			}},
		},
		{
			ID:                "filter",
			Label:             i18n.Text(c, "workspaceNavFilter", nil),
			Icon:              icons.ListFilter(),
			Value:             facetValue,
			Active:            facetCount > 0,
			SearchPlaceholder: i18n.Text(c, "workspaceNavFilterSearch", nil),
			Children: []menu.MenuGroup{{
				ID:    "filter-facets",
				Label: i18n.Text(c, "workspaceNavFilter", nil),
				Items: []menu.Entry{
					{
						ID:     "facet-status",
						Label:  i18n.Text(c, "workspaceNavFacetStatus", nil),
						Icon:   icons.CircleDot(),
						Active: !state.FilterRunning || !state.FilterWaiting || !state.FilterIdle || !state.FilterHibernated,
						Children: []menu.MenuGroup{{
							ID:    "facet-status-opts",
							Label: i18n.Text(c, "workspaceNavFacetStatus", nil),
							Items: []menu.Entry{
								{ID: "f-st-run", Label: i18n.Text(c, "workspaceNavStatusRunning", nil), Checked: &state.FilterRunning, Control: menu.MenuControlCheckbox},
								{ID: "f-st-wait", Label: i18n.Text(c, "workspaceNavStatusWaiting", nil), Checked: &state.FilterWaiting, Control: menu.MenuControlCheckbox},
								{ID: "f-st-idle", Label: i18n.Text(c, "workspaceNavStatusIdle", nil), Checked: &state.FilterIdle, Control: menu.MenuControlCheckbox},
								{ID: "f-st-hib", Label: i18n.Text(c, "workspaceNavStatusHibernated", nil), Checked: &state.FilterHibernated, Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-runtime",
						Label:  i18n.Text(c, "workspaceNavFacetRuntime", nil),
						Icon:   icons.Terminal(),
						Active: !state.FilterAgent || !state.FilterCLI,
						Children: []menu.MenuGroup{{
							ID:    "facet-runtime-opts",
							Label: i18n.Text(c, "workspaceNavFacetRuntime", nil),
							Items: []menu.Entry{
								{ID: "f-rt-agent", Label: "Agent", Checked: &state.FilterAgent, Control: menu.MenuControlCheckbox},
								{ID: "f-rt-cli", Label: "CLI", Checked: &state.FilterCLI, Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-unread",
						Label:  i18n.Text(c, "workspaceNavFacetUnread", nil),
						Icon:   icons.Mail(),
						Active: !state.FilterUnreadYes || !state.FilterUnreadNo,
						Children: []menu.MenuGroup{{
							ID:    "facet-unread-opts",
							Label: i18n.Text(c, "workspaceNavFacetUnread", nil),
							Items: []menu.Entry{
								{ID: "f-unread-yes", Label: i18n.Text(c, "workspaceNavUnreadYes", nil), Checked: &state.FilterUnreadYes, Control: menu.MenuControlCheckbox},
								{ID: "f-unread-no", Label: i18n.Text(c, "workspaceNavUnreadNo", nil), Checked: &state.FilterUnreadNo, Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-workers",
						Label:  i18n.Text(c, "workspaceNavFacetWorkers", nil),
						Icon:   icons.Network(),
						Active: !state.FilterWorkersYes || !state.FilterWorkersNo,
						Children: []menu.MenuGroup{{
							ID:    "facet-workers-opts",
							Label: i18n.Text(c, "workspaceNavFacetWorkers", nil),
							Items: []menu.Entry{
								{ID: "f-workers-yes", Label: i18n.Text(c, "workspaceNavWorkersActive", nil), Checked: &state.FilterWorkersYes, Control: menu.MenuControlCheckbox},
								{ID: "f-workers-no", Label: i18n.Text(c, "workspaceNavWorkersNone", nil), Checked: &state.FilterWorkersNo, Control: menu.MenuControlCheckbox},
							},
						}},
					},
				},
			}},
		},
	}

	if len(projectItems) > 0 {
		viewItems = append(viewItems, menu.Entry{
			ID:     "projects",
			Label:  i18n.Text(c, "workspaceNavProjectsVis", nil),
			Icon:   icons.Folder(),
			Value:  projValue,
			Active: hiddenProjects > 0,
			Children: []menu.MenuGroup{{
				ID:          "projects-list",
				Label:       i18n.Text(c, "workspaceNavProjects", nil),
				ActionLabel: showAllProjLabel,
				OnAction:    onShowAllProj,
				Items:       projectItems,
			}},
		})
	}

	if totalProps, visProps := o.Display.displayProps(); totalProps > 0 {
		var showAllPropLabel string
		var onShowAllProps func()
		if visProps < totalProps {
			showAllPropLabel = i18n.Text(c, "workspaceNavShowAll", nil)
			onShowAllProps = o.Display.showAllDisplayProps
		}
		var visItems []menu.Entry
		if o.Display.ShowWorktreeGuides != nil {
			visItems = append(visItems, menu.Entry{ID: "vis-guides", Label: i18n.Text(c, "workspaceNavVisGuides", nil), Icon: icons.ListTree(), Checked: o.Display.ShowWorktreeGuides, Control: menu.MenuControlVisibility, Disabled: !showWT})
		}
		if o.Display.ShowWorktreeNodes != nil {
			visItems = append(visItems, menu.Entry{ID: "vis-nodes", Label: i18n.Text(c, "workspaceNavVisNodes", nil), Icon: icons.Server(), Checked: o.Display.ShowWorktreeNodes, Control: menu.MenuControlVisibility, Disabled: !showWT})
		}
		if o.Display.ShowWorkerBadges != nil {
			visItems = append(visItems, menu.Entry{ID: "vis-workers", Label: i18n.Text(c, "workspaceNavVisWorkers", nil), Icon: icons.Network(), Checked: o.Display.ShowWorkerBadges, Control: menu.MenuControlVisibility})
		}
		if o.Display.ShowRuntimeTag != nil {
			visItems = append(visItems, menu.Entry{ID: "vis-runtime", Label: i18n.Text(c, "workspaceNavVisRuntime", nil), Icon: icons.Terminal(), Checked: o.Display.ShowRuntimeTag, Control: menu.MenuControlVisibility})
		}
		if o.Display.HoverEnabled != nil {
			visItems = append(visItems, menu.Entry{ID: "vis-hover", Label: i18n.Text(c, "workspaceNavVisHover", nil), Icon: icons.PanelTop(), Checked: o.Display.HoverEnabled, Control: menu.MenuControlVisibility})
		}
		viewItems = append(viewItems, menu.Entry{
			ID:     "visibility",
			Label:  i18n.Text(c, "workspaceNavVisibility", nil),
			Icon:   icons.Eye(),
			Value:  strconv.Itoa(visProps),
			Active: visProps < totalProps,
			Children: []menu.MenuGroup{{
				ID:          "vis-props",
				Label:       i18n.Text(c, "workspaceNavGroupView", nil),
				ActionLabel: showAllPropLabel,
				OnAction:    onShowAllProps,
				Items:       visItems,
			}},
		})
	}

	if o.Display.ShowWorktrees != nil {
		viewItems = append(viewItems, menu.Entry{
			ID:      "sw-worktrees",
			Label:   i18n.Text(c, "workspaceNavShowWorktrees", nil),
			Icon:    icons.GitBranch(),
			Checked: o.Display.ShowWorktrees,
			Control: menu.MenuControlSwitch,
		})
	}
	viewItems = append(viewItems,
		menu.Entry{
			ID:      "sw-hide-hib",
			Label:   i18n.Text(c, "workspaceNavHideHibernated", nil),
			Icon:    icons.Moon(),
			Checked: &state.HideHibernated,
			Control: menu.MenuControlSwitch,
		},
		menu.Entry{
			ID:       "sw-hide-empty",
			Label:    i18n.Text(c, "workspaceNavHideEmpty", nil),
			Icon:     icons.FolderOpen(),
			Checked:  &state.HideEmptyWorktrees,
			Control:  menu.MenuControlSwitch,
			Disabled: !showWT,
		},
	)
	if o.Display.RevealHighlight != nil {
		viewItems = append(viewItems, menu.Entry{
			ID:      "sw-reveal-highlight",
			Label:   i18n.Text(c, "workspaceNavRevealHighlight", nil),
			Icon:    icons.Sparkles(),
			Checked: o.Display.RevealHighlight,
			Control: menu.MenuControlSwitch,
		})
	}

	groups := []menu.MenuGroup{{
		ID:          "view-props",
		Label:       i18n.Text(c, "workspaceNavGroupView", nil),
		ActionLabel: resetLabel,
		OnAction:    onReset,
		Items:       viewItems,
	}}

	var actionItems []menu.Entry
	if o.OnExpandAll != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:    "act-expand-all",
			Label: i18n.Text(c, "workspaceNavExpandAll", nil),
			Icon:  icons.ChevronsUpDown(),
		})
	}
	if o.OnMarkAllRead != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:       "act-mark-all-read",
			Label:    i18n.Text(c, "workspaceNavMarkAllRead", nil),
			Icon:     icons.Check(),
			Disabled: !HasUnreadSessions(projects),
		})
	}
	if o.OnOpenSettings != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:    "act-open-settings",
			Label: i18n.Text(c, "workspaceNavOpenSettings", nil),
			Icon:  icons.SlidersHorizontal(),
		})
	}
	if len(actionItems) > 0 {
		groups = append(groups, menu.MenuGroup{
			ID:    "view-actions",
			Label: i18n.Text(c, "workspaceNavGroupActions", nil),
			Items: actionItems,
		})
	}
	return groups
}

func handleWorkspaceViewMenuAction(state *WorkspaceFilterState, id string, o WorkspaceSectionBarOptions) {
	switch id {
	case "sort-recent":
		state.Sort = WorkspaceSortRecent
	case "sort-name":
		state.Sort = WorkspaceSortName
	case "sort-status":
		state.Sort = WorkspaceSortStatus
	case "act-expand-all":
		if o.OnExpandAll != nil {
			o.OnExpandAll()
		}
	case "act-mark-all-read":
		if o.OnMarkAllRead != nil {
			o.OnMarkAllRead()
		}
	case "act-open-settings":
		if o.OnOpenSettings != nil {
			o.OnOpenSettings()
		}
	}
}
