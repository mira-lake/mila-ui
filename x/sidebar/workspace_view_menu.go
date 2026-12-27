package sidebar

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func isWorkspaceViewModified(prefs WorkspacePrefs, activeFilters, hiddenProjects int, controls WorkspaceDisplayControls) bool {
	return sidebarcore.DisplayControls(controls).IsViewModified(sidebarcore.Prefs(prefs), activeFilters, hiddenProjects)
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

// Only OnAction changes preferences. Menu entries expose a read-only snapshot.
func viewFlag(on bool) ui.Reader[bool] {
	if on {
		return readers.FlagOf(prop.True)
	}
	return readers.FlagOf(prop.False)
}

func viewToggle(id, label string, icon *ui.SVG, checked bool, control menu.MenuControl, disabled bool) menu.Entry {
	return menu.Entry{
		ID:       id,
		Label:    label,
		Icon:     icon,
		Checked:  viewFlag(checked),
		Control:  control,
		Disabled: disabled,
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
	viewItems := []menu.Entry{
		workspaceSortMenuEntry(cur),
		workspaceFilterMenuEntry(cur),
	}
	hiddenProjects := cur.HiddenProjectCount(projects)
	if entry, ok := workspaceProjectsMenuEntry(prefs, projects, hiddenProjects, notifyPrefs); ok {
		viewItems = append(viewItems, entry)
	}
	if entry, ok := workspaceVisibilityMenuEntry(prefs, cur, o.DisplayControls, notifyPrefs); ok {
		viewItems = append(viewItems, entry)
	}
	viewItems = appendWorkspaceDisplaySwitches(viewItems, cur, o.DisplayControls)

	var resetLabel string
	var onReset func()
	if isWorkspaceViewModified(cur, activeFilters, hiddenProjects, o.DisplayControls) {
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

	groups := []menu.MenuGroup{{
		ID:          "view-props",
		Label:       i18n.Text("workspaceNavGroupView", nil),
		ActionLabel: resetLabel,
		OnAction:    onReset,
		Items:       viewItems,
	}}
	if actions := workspaceViewActionItems(projects, o); len(actions) > 0 {
		groups = append(groups, menu.MenuGroup{
			ID:    "view-actions",
			Label: i18n.Text("workspaceNavGroupActions", nil),
			Items: actions,
		})
	}
	return groups
}

func workspaceSortMenuEntry(cur WorkspacePrefs) menu.Entry {
	mode := cur.EffectiveSort()
	sortRecent := mode == WorkspaceSortRecent || mode == WorkspaceSortManual
	sortName := mode == WorkspaceSortName
	sortStatus := mode == WorkspaceSortStatus
	return menu.Entry{
		ID:     "sort",
		Label:  i18n.Text("workspaceNavSort", nil),
		Icon:   icons.ArrowUpDown(),
		Value:  workspaceSortLabel(mode),
		Active: !sortRecent,
		Children: []menu.MenuGroup{{
			ID: "sort-choices",
			Items: []menu.Entry{
				{ID: "sort-recent", Label: i18n.Text("workspaceNavSortRecent", nil), Icon: icons.Clock(), Selected: viewFlag(sortRecent), Active: sortRecent, KeepOpen: true},
				{ID: "sort-name", Label: i18n.Text("workspaceNavSortName", nil), Icon: icons.ArrowUpDown(), Selected: viewFlag(sortName), Active: sortName, KeepOpen: true},
				{ID: "sort-status", Label: i18n.Text("workspaceNavSortStatus", nil), Icon: icons.CircleDot(), Selected: viewFlag(sortStatus), Active: sortStatus, KeepOpen: true},
			},
		}},
	}
}

func workspaceFilterMenuEntry(cur WorkspacePrefs) menu.Entry {
	facetCount := cur.ActiveFacetCount()
	facetValue := ""
	if facetCount > 0 {
		facetValue = strconv.Itoa(facetCount)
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

	return menu.Entry{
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
							viewToggle("f-st-run", i18n.Text("workspaceNavStatusRunning", nil), nil, stRun, menu.ControlCheckbox, false),
							viewToggle("f-st-wait", i18n.Text("workspaceNavStatusWaiting", nil), nil, stWait, menu.ControlCheckbox, false),
							viewToggle("f-st-idle", i18n.Text("workspaceNavStatusIdle", nil), nil, stIdle, menu.ControlCheckbox, false),
							viewToggle("f-st-hib", i18n.Text("workspaceNavStatusHibernated", nil), nil, stHib, menu.ControlCheckbox, false),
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
							viewToggle("f-rt-agent", "Agent", nil, rtAgent, menu.ControlCheckbox, false),
							viewToggle("f-rt-cli", "CLI", nil, rtCLI, menu.ControlCheckbox, false),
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
							viewToggle("f-unread-yes", i18n.Text("workspaceNavUnreadYes", nil), nil, unreadYes, menu.ControlCheckbox, false),
							viewToggle("f-unread-no", i18n.Text("workspaceNavUnreadNo", nil), nil, unreadNo, menu.ControlCheckbox, false),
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
							viewToggle("f-workers-yes", i18n.Text("workspaceNavWorkersActive", nil), nil, workersYes, menu.ControlCheckbox, false),
							viewToggle("f-workers-no", i18n.Text("workspaceNavWorkersNone", nil), nil, workersNo, menu.ControlCheckbox, false),
						},
					}},
				},
			},
		}},
	}
}

func workspaceProjectsMenuEntry(prefs *WorkspacePrefs, projects []WorkspaceProject, hiddenProjects int, notifyPrefs func()) (menu.Entry, bool) {
	if len(projects) == 0 {
		return menu.Entry{}, false
	}
	totalProjects := len(projects)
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
		projectItems = append(projectItems, viewToggle("proj-vis:"+p.ID, p.Label, icons.Folder(), prefs.IsProjectVisible(p.ID), menu.ControlVisibility, p.ID == ""))
	}
	return menu.Entry{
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
	}, true
}

func workspaceVisibilityMenuEntry(prefs *WorkspacePrefs, cur WorkspacePrefs, controls WorkspaceDisplayControls, notifyPrefs func()) (menu.Entry, bool) {
	totalProps, visProps := controls.displayProps(cur)
	if totalProps == 0 {
		return menu.Entry{}, false
	}
	showWT := cur.ShowWorktrees()
	var showAllPropLabel string
	var onShowAllProps func()
	if visProps < totalProps {
		showAllPropLabel = i18n.Text("workspaceNavShowAll", nil)
		onShowAllProps = func() {
			controls.showAllDisplayProps(prefs)
			notifyPrefs()
		}
	}
	var visItems []menu.Entry
	if controls.WorktreeGuides {
		visItems = append(visItems, viewToggle("vis-guides", i18n.Text("workspaceNavVisGuides", nil), icons.ListTree(), cur.ShowWorktreeGuides(), menu.ControlVisibility, !showWT))
	}
	if controls.WorktreeNodes {
		visItems = append(visItems, viewToggle("vis-nodes", i18n.Text("workspaceNavVisNodes", nil), icons.Server(), cur.ShowWorktreeNodes(), menu.ControlVisibility, !showWT))
	}
	if controls.WorkerBadges {
		visItems = append(visItems, viewToggle("vis-workers", i18n.Text("workspaceNavVisWorkers", nil), icons.Network(), cur.ShowWorkerBadges(), menu.ControlVisibility, false))
	}
	if controls.RuntimeTag {
		visItems = append(visItems, viewToggle("vis-runtime", i18n.Text("workspaceNavVisRuntime", nil), icons.Terminal(), cur.ShowRuntimeTag(), menu.ControlVisibility, false))
	}
	if controls.HoverCard {
		visItems = append(visItems, viewToggle("vis-hover", i18n.Text("workspaceNavVisHover", nil), icons.PanelTop(), cur.HoverEnabled(), menu.ControlVisibility, false))
	}
	return menu.Entry{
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
	}, true
}

func appendWorkspaceDisplaySwitches(items []menu.Entry, cur WorkspacePrefs, controls WorkspaceDisplayControls) []menu.Entry {
	showWT := cur.ShowWorktrees()
	if controls.Worktrees {
		items = append(items, viewToggle("sw-worktrees", i18n.Text("workspaceNavShowWorktrees", nil), icons.GitBranch(), cur.ShowWorktrees(), menu.ControlSwitch, false))
	}
	items = append(items,
		viewToggle("sw-hide-hib", i18n.Text("workspaceNavHideHibernated", nil), icons.Moon(), cur.HideHibernated, menu.ControlSwitch, false),
		viewToggle("sw-hide-empty", i18n.Text("workspaceNavHideEmpty", nil), icons.FolderOpen(), cur.HideEmptyWorktrees, menu.ControlSwitch, !showWT),
	)
	if controls.RevealHighlight {
		items = append(items, viewToggle("sw-reveal-highlight", i18n.Text("workspaceNavRevealHighlight", nil), icons.Sparkles(), cur.RevealHighlight(), menu.ControlSwitch, false))
	}
	return items
}

func workspaceViewActionItems(projects []WorkspaceProject, o WorkspaceSectionBarOptions) []menu.Entry {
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
	return actionItems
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
