package gallery

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderNavWorkbenchTopBar(c *ui.Context, d *navWorkbenchDemo, openSettings func()) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	activeFilters := d.activeViewFilterCount()

	ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceTight).
		Padding(theme.SpaceTight, theme.SpaceTight, theme.SpaceTight).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(tok.Border.Hairline).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).Height(28).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(theme.SpaceMicro).Children(func() {
			ui.Text(c, navWorkbenchCopy(locale, "TopBarTitle")).
				FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(tok.Text.Secondary).SingleLine()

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

				viewVariant := button.Quiet
				if d.ViewMenuOpen || activeFilters > 0 || d.isViewMenuModified() {
					viewVariant = button.Neutral
				}
				viewLabel := controlMenuCopy(locale, "TriggerLabel")
				viewTooltip := viewLabel
				if activeFilters > 0 {
					viewTooltip = fmt.Sprintf("%s (%d)", viewLabel, activeFilters)
				}
				c.Key("wb-top-view-menu")
				trigger := menu.DropdownMenu(c, &d.ViewMenuOpen, d.viewMenuGroups(locale, openSettings), menu.Options{
					Label:     viewLabel,
					Placement: menu.MenuBelowStart,
					Width:     264,
					MaxHeight: 520,
					Trigger: button.Options{
						Icon:  icons.ListFilter(),
						Style: button.Style{Variant: viewVariant, Size: button.Small, IconOnly: true, ReduceMotion: d.Reduced},
					},

					OnAction: func(id string) {
						d.handleViewMenuAction(locale, id, openSettings)
					},
				})
				trigger.Tooltip(viewTooltip)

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

		if activeFilters > 0 {
			summary := fmt.Sprintf("%s · %d %s",
				navWorkbenchCopy(locale, "ActiveFilterPrefix"),
				activeFilters,
				navWorkbenchCopy(locale, "ActiveFilterSuffix"),
			)
			bar := ui.Row(c.Key("wb-active-filter-bar")).FillWidth().MinWidth(0).
				Padding(2, 8).Radius(theme.TokensOf(c).Radius.Small).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(6).
				Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
			bar.Children(func() {
				ui.Row(c).Grow(1).MinWidth(0).AlignItems(ui.Center).Gap(5).Children(func() {
					ui.Icon(c, icons.ListFilter()).Size(12, 12).Shrink(0).TextColor(tok.Status.Info.Text).AccessHidden(true)
					ui.Text(c, summary).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…")
				})
				c.Key("wb-active-filter-clear")
				clearBtn := ui.ButtonBase(c).Height(20).Padding(0, 4).Radius(theme.TokensOf(c).Radius.Small).
					Shrink(0).AlignItems(ui.Center).Cursor(ui.CursorPointer).
					Label(navWorkbenchCopy(locale, "TopClearFilter"))
				tok.ConfigureFocusRing(clearBtn, false)
				ink := tok.Status.Info.Text
				if clearBtn.Hovered() || clearBtn.Pressed() {
					clearBtn.Background(tok.Selection.Surface)
					ink = tok.Selection.Text
				}
				clearBtn.OnClick(func() { d.clearFilters() }).Children(func() {
					ui.Text(c, navWorkbenchCopy(locale, "TopClearFilter")).FontSize(theme.TokensOf(c).Typography.Micro).FontWeight(500).
						TextColor(ink).SingleLine().AccessHidden(true)
				})
			})
		}
	})
}

func (d *navWorkbenchDemo) viewMenuGroups(locale string, openSettings func()) []menu.MenuGroup {
	sortRecent := d.SortMode == "" || d.SortMode == "recent"
	sortName := d.SortMode == "name"
	sortStatus := d.SortMode == "status"

	facetCount := d.activeFacetCount()
	facetValue := ""
	if facetCount > 0 {
		facetValue = strconv.Itoa(facetCount)
	}

	totalProjects := len(d.Projects)
	hiddenProjects := d.hiddenProjectCount()
	visibleProjects := totalProjects - hiddenProjects
	projValue := strconv.Itoa(totalProjects)
	if hiddenProjects > 0 {
		projValue = fmt.Sprintf("%d/%d", visibleProjects, totalProjects)
	}
	var showAllProjLabel string
	var onShowAllProj func()
	if hiddenProjects > 0 {
		showAllProjLabel = controlMenuCopy(locale, "ShowAll")
		onShowAllProj = func() { d.showAllProjects() }
	}
	projectItems := make([]menu.Entry, 0, len(d.Projects))
	for _, p := range d.Projects {
		projectItems = append(projectItems, menu.Entry{
			ID:      "proj-vis:" + p.ID,
			Label:   p.Label,
			Icon:    icons.Folder(),
			Checked: d.projectVisiblePtr(p.ID),
			Control: menu.MenuControlVisibility,
		})
	}

	visProps := d.visibleDisplayPropCount()
	var showAllPropLabel string
	var onShowAllProps func()
	if visProps < 5 {
		showAllPropLabel = controlMenuCopy(locale, "ShowAll")
		onShowAllProps = func() { d.showAllDisplayProps() }
	}

	var resetLabel string
	var onReset func()
	if d.isViewMenuModified() {
		resetLabel = controlMenuCopy(locale, "Reset")
		onReset = func() { d.resetViewMenu(locale) }
	}

	actionItems := []menu.Entry{
		{ID: "act-expand-all", Label: navWorkbenchCopy(locale, "ViewExpandAll"), Icon: icons.ChevronsUpDown()},
		{ID: "act-mark-all-read", Label: controlMenuCopy(locale, "ActMarkDone"), Icon: icons.Check(), Disabled: !d.hasUnreadSessions()},
	}
	if openSettings != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:    "act-open-settings",
			Label: navWorkbenchCopy(locale, "ViewOpenSettings"),
			Icon:  icons.SlidersHorizontal(),
		})
	}

	return []menu.MenuGroup{
		{
			ID:          "view-props",
			Label:       controlMenuCopy(locale, "GroupProps"),
			ActionLabel: resetLabel,
			OnAction:    onReset,
			Items: []menu.Entry{
				{
					ID:     "sort",
					Label:  controlMenuCopy(locale, "Sort"),
					Icon:   icons.ArrowUpDown(),
					Value:  d.sortLabel(locale),
					Active: !sortRecent,
					Children: []menu.MenuGroup{{
						ID: "sort-choices",
						Items: []menu.Entry{
							{ID: "sort-recent", Label: navWorkbenchCopy(locale, "SortRecent"), Icon: icons.Clock(), Selected: &sortRecent, Active: sortRecent, KeepOpen: true},
							{ID: "sort-name", Label: navWorkbenchCopy(locale, "SortName"), Icon: icons.ArrowUpDown(), Selected: &sortName, Active: sortName, KeepOpen: true},
							{ID: "sort-status", Label: navWorkbenchCopy(locale, "SortStatus"), Icon: icons.CircleDot(), Selected: &sortStatus, Active: sortStatus, KeepOpen: true},
						},
					}},
				},
				{
					ID:                "filter",
					Label:             controlMenuCopy(locale, "Filter"),
					Icon:              icons.ListFilter(),
					Value:             facetValue,
					Active:            facetCount > 0,
					SearchPlaceholder: controlMenuCopy(locale, "FilterSearch"),
					Children: []menu.MenuGroup{{
						ID:    "filter-facets",
						Label: controlMenuCopy(locale, "Filter"),
						Items: []menu.Entry{
							{
								ID:     "facet-status",
								Label:  filterCopy(locale, "filterDemoRunStatus"),
								Icon:   icons.CircleDot(),
								Active: !d.FilterStatRunning || !d.FilterStatWaiting || !d.FilterStatIdle || !d.FilterStatHibernated,
								Children: []menu.MenuGroup{{
									ID:    "facet-status-opts",
									Label: filterCopy(locale, "filterDemoRunStatus"),
									Items: []menu.Entry{
										{ID: "f-st-run", Label: navWorkbenchCopy(locale, "FilterStatusRunning"), Checked: &d.FilterStatRunning, Control: menu.MenuControlCheckbox},
										{ID: "f-st-wait", Label: navWorkbenchCopy(locale, "FilterStatusWaiting"), Checked: &d.FilterStatWaiting, Control: menu.MenuControlCheckbox},
										{ID: "f-st-idle", Label: navWorkbenchCopy(locale, "FilterStatusIdle"), Checked: &d.FilterStatIdle, Control: menu.MenuControlCheckbox},
										{ID: "f-st-hib", Label: navWorkbenchCopy(locale, "FilterStatusHibernated"), Checked: &d.FilterStatHibernated, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-runtime",
								Label:  navWorkbenchCopy(locale, "FilterRuntime"),
								Icon:   icons.Terminal(),
								Active: !d.FilterTypeAgent || !d.FilterTypeCLI,
								Children: []menu.MenuGroup{{
									ID:    "facet-runtime-opts",
									Label: navWorkbenchCopy(locale, "FilterRuntime"),
									Items: []menu.Entry{
										{ID: "f-rt-agent", Label: "Agent", Checked: &d.FilterTypeAgent, Control: menu.MenuControlCheckbox},
										{ID: "f-rt-cli", Label: "CLI", Checked: &d.FilterTypeCLI, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-unread",
								Label:  navWorkbenchCopy(locale, "FilterUnread"),
								Icon:   icons.Mail(),
								Active: !d.FilterUnreadYes || !d.FilterUnreadNo,
								Children: []menu.MenuGroup{{
									ID:    "facet-unread-opts",
									Label: navWorkbenchCopy(locale, "FilterUnread"),
									Items: []menu.Entry{
										{ID: "f-unread-yes", Label: navWorkbenchCopy(locale, "FilterUnreadYes"), Checked: &d.FilterUnreadYes, Control: menu.MenuControlCheckbox},
										{ID: "f-unread-no", Label: navWorkbenchCopy(locale, "FilterUnreadNo"), Checked: &d.FilterUnreadNo, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-workers",
								Label:  navWorkbenchCopy(locale, "FilterWorkers"),
								Icon:   icons.Network(),
								Active: !d.FilterWorkersYes || !d.FilterWorkersNo,
								Children: []menu.MenuGroup{{
									ID:    "facet-workers-opts",
									Label: navWorkbenchCopy(locale, "FilterWorkers"),
									Items: []menu.Entry{
										{ID: "f-workers-yes", Label: navWorkbenchCopy(locale, "FilterWorkersActive"), Checked: &d.FilterWorkersYes, Control: menu.MenuControlCheckbox},
										{ID: "f-workers-no", Label: navWorkbenchCopy(locale, "FilterWorkersNone"), Checked: &d.FilterWorkersNo, Control: menu.MenuControlCheckbox},
									},
								}},
							},
						},
					}},
				},
				{
					ID:     "projects",
					Label:  navWorkbenchCopy(locale, "ViewProjects"),
					Icon:   icons.Folder(),
					Value:  projValue,
					Active: hiddenProjects > 0,
					Children: []menu.MenuGroup{{
						ID:          "projects-list",
						Label:       navWorkbenchCopy(locale, "TopBarTitle"),
						ActionLabel: showAllProjLabel,
						OnAction:    onShowAllProj,
						Items:       projectItems,
					}},
				},
				{
					ID:     "visibility",
					Label:  controlMenuCopy(locale, "Visibility"),
					Icon:   icons.Eye(),
					Value:  strconv.Itoa(visProps),
					Active: visProps < 5,
					Children: []menu.MenuGroup{{
						ID:          "vis-props",
						Label:       controlMenuCopy(locale, "GroupProps"),
						ActionLabel: showAllPropLabel,
						OnAction:    onShowAllProps,
						Items: []menu.Entry{
							{ID: "vis-guides", Label: navWorkbenchCopy(locale, "ViewGuides"), Icon: icons.ListTree(), Checked: &d.ShowWorktreeGuides, Control: menu.MenuControlVisibility, Disabled: !d.ShowWorktrees},
							{ID: "vis-nodes", Label: navWorkbenchCopy(locale, "ViewNodes"), Icon: icons.Server(), Checked: &d.ShowWorktreeNodes, Control: menu.MenuControlVisibility, Disabled: !d.ShowWorktrees},
							{ID: "vis-workers", Label: navWorkbenchCopy(locale, "QuickShowWorkers"), Icon: icons.Network(), Checked: &d.ShowWorkerBadges, Control: menu.MenuControlVisibility},
							{ID: "vis-runtime", Label: navWorkbenchCopy(locale, "ViewRuntimeTag"), Icon: icons.Terminal(), Checked: &d.ShowRuntimeTag, Control: menu.MenuControlVisibility},
							{ID: "vis-hover", Label: navWorkbenchCopy(locale, "QuickShowHover"), Icon: icons.PanelTop(), Checked: &d.HoverEnabled, Control: menu.MenuControlVisibility},
						},
					}},
				},
				{ID: "sw-worktrees", Label: navWorkbenchCopy(locale, "QuickShowWorktrees"), Icon: icons.GitBranch(), Checked: &d.ShowWorktrees, Control: menu.MenuControlSwitch},
				{ID: "sw-hide-hib", Label: controlMenuCopy(locale, "HideHibernated"), Icon: icons.Moon(), Checked: &d.HideHibernated, Control: menu.MenuControlSwitch},
				{ID: "sw-hide-empty", Label: navWorkbenchCopy(locale, "ViewHideEmpty"), Icon: icons.FolderOpen(), Checked: &d.HideEmptyWorktrees, Control: menu.MenuControlSwitch, Disabled: !d.ShowWorktrees},
			},
		},
		{
			ID:    "view-actions",
			Label: controlMenuCopy(locale, "GroupActions"),
			Items: actionItems,
		},
	}
}

func (d *navWorkbenchDemo) handleViewMenuAction(locale, id string, openSettings func()) {
	switch id {
	case "sort-recent":
		d.SortMode = "recent"
	case "sort-name":
		d.SortMode = "name"
	case "sort-status":
		d.SortMode = "status"
	case "act-expand-all":
		d.expandAllWorktrees(locale)
	case "act-mark-all-read":
		d.markAllSessionsRead(locale)
	case "act-open-settings":
		if openSettings != nil {
			openSettings()
		}
	}
}
