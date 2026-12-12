package sidebar

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func isWorkspaceViewModified(prefs WorkspacePrefs, activeFilters int, controls WorkspaceDisplayControls) bool {
	return sidebarcore.DisplayControls(controls).IsViewModified(sidebarcore.Prefs(prefs), activeFilters)
}

func workspaceSortLabel(mode string) string {
	switch mode {
	case WorkspaceSortName:
		return i18n.Text("workspaceNavSortName", nil)
	case WorkspaceSortStatus:
		return i18n.Text("workspaceNavSortStatus", nil)
	default:
		return i18n.Text("workspaceNavSortRecent", nil)
	}
}

func workspaceViewMenuGroups(
	state *WorkspaceFilterState,
	prefs *WorkspacePrefs,
	projects []WorkspaceProject,
	activeFilters int,
	o WorkspaceSectionBarOptions,
	notifyPrefs func(),
) []menu.MenuGroup {
	cur := *prefs
	sortRecent := cur.Sort == "" || cur.Sort == WorkspaceSortRecent || cur.Sort == WorkspaceSortManual
	sortName := cur.Sort == WorkspaceSortName
	sortStatus := cur.Sort == WorkspaceSortStatus

	facetCount := cur.ActiveFacetCount()
	facetValue := ""
	if facetCount > 0 {
		facetValue = strconv.Itoa(facetCount)
	}

	totalProjects := len(projects)
	hiddenProjects := cur.HiddenProjectCount(projects)
	visibleProjects := totalProjects - hiddenProjects
	projValue := strconv.Itoa(totalProjects)
	if hiddenProjects > 0 {
		projValue = strconv.Itoa(visibleProjects) + "/" + strconv.Itoa(totalProjects)
	}
	var showAllProjLabel string
	var onShowAllProj func()
	if hiddenProjects > 0 {
		showAllProjLabel = i18n.Text("workspaceNavShowAll", nil)
		onShowAllProj = func() {
			prefs.ShowAllProjects(projects)
			notifyPrefs()
		}
	}
	projectItems := make([]menu.Entry, 0, len(projects))
	for _, p := range projects {
		projectItems = append(projectItems, menu.Entry{
			ID:      "proj-vis:" + p.ID,
			Label:   p.Label,
			Icon:    icons.Folder(),
			Checked: ui.NewSignal(cur.IsProjectVisible(p.ID)),
			Control: menu.MenuControlVisibility,
		})
	}

	showWT := cur.ShowWorktrees()
	var resetLabel string
	var onReset func()
	if isWorkspaceViewModified(cur, activeFilters, o.DisplayControls) {
		resetLabel = i18n.Text("workspaceNavReset", nil)
		onReset = func() {
			sidebarcore.DisplayControls(o.DisplayControls).ResetControlledView((*sidebarcore.Prefs)(prefs))
			state.clearOverrides()
			notifyPrefs()
			if o.OnViewReset != nil {
				o.OnViewReset()
			}
		}
	}

	stRun := cur.IsStatusIncluded(WorkspaceStatusRunning)
	stWait := cur.IsStatusIncluded(WorkspaceStatusWaiting)
	stIdle := cur.IsStatusIncluded(WorkspaceStatusIdle)
	stHib := cur.IsStatusIncluded(WorkspaceStatusHibernated)
	rtAgent := cur.IsRuntimeIncluded(WorkspaceRuntimeAgent)
	rtCLI := cur.IsRuntimeIncluded(WorkspaceRuntimeCLI)
	unreadYes := cur.UnreadFilter != WorkspaceReadOnly
	unreadNo := cur.UnreadFilter != WorkspaceUnreadOnly
	workersYes := cur.WorkersFilter != WorkspaceWorkersWithout
	workersNo := cur.WorkersFilter != WorkspaceWorkersWith

	viewItems := []menu.Entry{
		{
			ID:     "sort",
			Label:  i18n.Text("workspaceNavSort", nil),
			Icon:   icons.ArrowUpDown(),
			Value:  workspaceSortLabel(cur.Sort),
			Active: !sortRecent,
			Children: []menu.MenuGroup{{
				ID: "sort-choices",
				Items: []menu.Entry{
					{ID: "sort-recent", Label: i18n.Text("workspaceNavSortRecent", nil), Icon: icons.Clock(), Selected: ui.NewSignal(sortRecent), Active: sortRecent, KeepOpen: true},
					{ID: "sort-name", Label: i18n.Text("workspaceNavSortName", nil), Icon: icons.ArrowUpDown(), Selected: ui.NewSignal(sortName), Active: sortName, KeepOpen: true},
					{ID: "sort-status", Label: i18n.Text("workspaceNavSortStatus", nil), Icon: icons.CircleDot(), Selected: ui.NewSignal(sortStatus), Active: sortStatus, KeepOpen: true},
				},
			}},
		},
		{
			ID:                "filter",
			Label:             i18n.Text("workspaceNavFilter", nil),
			Icon:              icons.ListFilter(),
			Value:             facetValue,
			Active:            facetCount > 0,
			SearchPlaceholder: i18n.Text("workspaceNavFilterSearch", nil),
			Children: []menu.MenuGroup{{
				ID:    "filter-facets",
				Label: i18n.Text("workspaceNavFilter", nil),
				Items: []menu.Entry{
					{
						ID:     "facet-status",
						Label:  i18n.Text("workspaceNavFacetStatus", nil),
						Icon:   icons.CircleDot(),
						Active: !stRun || !stWait || !stIdle || !stHib,
						Children: []menu.MenuGroup{{
							ID:    "facet-status-opts",
							Label: i18n.Text("workspaceNavFacetStatus", nil),
							Items: []menu.Entry{
								{ID: "f-st-run", Label: i18n.Text("workspaceNavStatusRunning", nil), Checked: ui.NewSignal(stRun), Control: menu.MenuControlCheckbox},
								{ID: "f-st-wait", Label: i18n.Text("workspaceNavStatusWaiting", nil), Checked: ui.NewSignal(stWait), Control: menu.MenuControlCheckbox},
								{ID: "f-st-idle", Label: i18n.Text("workspaceNavStatusIdle", nil), Checked: ui.NewSignal(stIdle), Control: menu.MenuControlCheckbox},
								{ID: "f-st-hib", Label: i18n.Text("workspaceNavStatusHibernated", nil), Checked: ui.NewSignal(stHib), Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-runtime",
						Label:  i18n.Text("workspaceNavFacetRuntime", nil),
						Icon:   icons.Terminal(),
						Active: !rtAgent || !rtCLI,
						Children: []menu.MenuGroup{{
							ID:    "facet-runtime-opts",
							Label: i18n.Text("workspaceNavFacetRuntime", nil),
							Items: []menu.Entry{
								{ID: "f-rt-agent", Label: "Agent", Checked: ui.NewSignal(rtAgent), Control: menu.MenuControlCheckbox},
								{ID: "f-rt-cli", Label: "CLI", Checked: ui.NewSignal(rtCLI), Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-unread",
						Label:  i18n.Text("workspaceNavFacetUnread", nil),
						Icon:   icons.Mail(),
						Active: !unreadYes || !unreadNo,
						Children: []menu.MenuGroup{{
							ID:    "facet-unread-opts",
							Label: i18n.Text("workspaceNavFacetUnread", nil),
							Items: []menu.Entry{
								{ID: "f-unread-yes", Label: i18n.Text("workspaceNavUnreadYes", nil), Checked: ui.NewSignal(unreadYes), Control: menu.MenuControlCheckbox},
								{ID: "f-unread-no", Label: i18n.Text("workspaceNavUnreadNo", nil), Checked: ui.NewSignal(unreadNo), Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-workers",
						Label:  i18n.Text("workspaceNavFacetWorkers", nil),
						Icon:   icons.Network(),
						Active: !workersYes || !workersNo,
						Children: []menu.MenuGroup{{
							ID:    "facet-workers-opts",
							Label: i18n.Text("workspaceNavFacetWorkers", nil),
							Items: []menu.Entry{
								{ID: "f-workers-yes", Label: i18n.Text("workspaceNavWorkersActive", nil), Checked: ui.NewSignal(workersYes), Control: menu.MenuControlCheckbox},
								{ID: "f-workers-no", Label: i18n.Text("workspaceNavWorkersNone", nil), Checked: ui.NewSignal(workersNo), Control: menu.MenuControlCheckbox},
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
			Label:  i18n.Text("workspaceNavProjectsVis", nil),
			Icon:   icons.Folder(),
			Value:  projValue,
			Active: hiddenProjects > 0,
			Children: []menu.MenuGroup{{
				ID:          "projects-list",
				Label:       i18n.Text("workspaceNavProjects", nil),
				ActionLabel: showAllProjLabel,
				OnAction:    onShowAllProj,
				Items:       projectItems,
			}},
		})
	}

	if totalProps, visProps := o.DisplayControls.displayProps(cur); totalProps > 0 {
		var showAllPropLabel string
		var onShowAllProps func()
		if visProps < totalProps {
			showAllPropLabel = i18n.Text("workspaceNavShowAll", nil)
			onShowAllProps = func() {
				o.DisplayControls.showAllDisplayProps(prefs)
				notifyPrefs()
			}
		}
		var visItems []menu.Entry
		if o.DisplayControls.WorktreeGuides {
			visItems = append(visItems, menu.Entry{ID: "vis-guides", Label: i18n.Text("workspaceNavVisGuides", nil), Icon: icons.ListTree(), Checked: ui.NewSignal(cur.ShowWorktreeGuides()), Control: menu.MenuControlVisibility, Disabled: !showWT})
		}
		if o.DisplayControls.WorktreeNodes {
			visItems = append(visItems, menu.Entry{ID: "vis-nodes", Label: i18n.Text("workspaceNavVisNodes", nil), Icon: icons.Server(), Checked: ui.NewSignal(cur.ShowWorktreeNodes()), Control: menu.MenuControlVisibility, Disabled: !showWT})
		}
		if o.DisplayControls.WorkerBadges {
			visItems = append(visItems, menu.Entry{ID: "vis-workers", Label: i18n.Text("workspaceNavVisWorkers", nil), Icon: icons.Network(), Checked: ui.NewSignal(cur.ShowWorkerBadges()), Control: menu.MenuControlVisibility})
		}
		if o.DisplayControls.RuntimeTag {
			visItems = append(visItems, menu.Entry{ID: "vis-runtime", Label: i18n.Text("workspaceNavVisRuntime", nil), Icon: icons.Terminal(), Checked: ui.NewSignal(cur.ShowRuntimeTag()), Control: menu.MenuControlVisibility})
		}
		if o.DisplayControls.HoverCard {
			visItems = append(visItems, menu.Entry{ID: "vis-hover", Label: i18n.Text("workspaceNavVisHover", nil), Icon: icons.PanelTop(), Checked: ui.NewSignal(cur.HoverEnabled()), Control: menu.MenuControlVisibility})
		}
		viewItems = append(viewItems, menu.Entry{
			ID:     "visibility",
			Label:  i18n.Text("workspaceNavVisibility", nil),
			Icon:   icons.Eye(),
			Value:  strconv.Itoa(visProps),
			Active: visProps < totalProps,
			Children: []menu.MenuGroup{{
				ID:          "vis-props",
				Label:       i18n.Text("workspaceNavGroupView", nil),
				ActionLabel: showAllPropLabel,
				OnAction:    onShowAllProps,
				Items:       visItems,
			}},
		})
	}

	if o.DisplayControls.Worktrees {
		viewItems = append(viewItems, menu.Entry{
			ID:      "sw-worktrees",
			Label:   i18n.Text("workspaceNavShowWorktrees", nil),
			Icon:    icons.GitBranch(),
			Checked: ui.NewSignal(cur.ShowWorktrees()),
			Control: menu.MenuControlSwitch,
		})
	}
	viewItems = append(viewItems,
		menu.Entry{
			ID:      "sw-hide-hib",
			Label:   i18n.Text("workspaceNavHideHibernated", nil),
			Icon:    icons.Moon(),
			Checked: ui.NewSignal(cur.HideHibernated),
			Control: menu.MenuControlSwitch,
		},
		menu.Entry{
			ID:       "sw-hide-empty",
			Label:    i18n.Text("workspaceNavHideEmpty", nil),
			Icon:     icons.FolderOpen(),
			Checked:  ui.NewSignal(cur.HideEmptyWorktrees),
			Control:  menu.MenuControlSwitch,
			Disabled: !showWT,
		},
	)
	if o.DisplayControls.RevealHighlight {
		viewItems = append(viewItems, menu.Entry{
			ID:      "sw-reveal-highlight",
			Label:   i18n.Text("workspaceNavRevealHighlight", nil),
			Icon:    icons.Sparkles(),
			Checked: ui.NewSignal(cur.RevealHighlight()),
			Control: menu.MenuControlSwitch,
		})
	}

	groups := []menu.MenuGroup{{
		ID:          "view-props",
		Label:       i18n.Text("workspaceNavGroupView", nil),
		ActionLabel: resetLabel,
		OnAction:    onReset,
		Items:       viewItems,
	}}

	var actionItems []menu.Entry
	if o.OnExpandAll != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:    "act-expand-all",
			Label: i18n.Text("workspaceNavExpandAll", nil),
			Icon:  icons.ChevronsUpDown(),
		})
	}
	if o.OnMarkAllRead != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:       "act-mark-all-read",
			Label:    i18n.Text("workspaceNavMarkAllRead", nil),
			Icon:     icons.Check(),
			Disabled: !HasUnreadSessions(projects),
		})
	}
	if o.OnOpenSettings != nil {
		actionItems = append(actionItems, menu.Entry{
			ID:    "act-open-settings",
			Label: i18n.Text("workspaceNavOpenSettings", nil),
			Icon:  icons.SlidersHorizontal(),
		})
	}
	if len(actionItems) > 0 {
		groups = append(groups, menu.MenuGroup{
			ID:    "view-actions",
			Label: i18n.Text("workspaceNavGroupActions", nil),
			Items: actionItems,
		})
	}
	return groups
}

func handleWorkspaceViewMenuAction(prefs *WorkspacePrefs, id string, o WorkspaceSectionBarOptions, notifyPrefs func()) {
	changed, hostAction := sidebarcore.ApplyViewMenuAction((*sidebarcore.Prefs)(prefs), id)
	switch hostAction {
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
	if changed {
		notifyPrefs()
	}
}
