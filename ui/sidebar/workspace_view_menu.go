package sidebar

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
)

func boolPtr(v bool) *bool { return &v }

func isWorkspaceViewModified(prefs WorkspacePrefs, activeFilters int, controls WorkspaceDisplayControls) bool {
	return (prefs.Sort == WorkspaceSortName || prefs.Sort == WorkspaceSortStatus) ||
		activeFilters > 0 ||
		controls.isModified(prefs)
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

func workspaceViewMenuGroups(
	c *ui.Context,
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
		showAllProjLabel = i18n.Text(c, "workspaceNavShowAll", nil)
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
			Checked: boolPtr(cur.IsProjectVisible(p.ID)),
			Control: menu.MenuControlVisibility,
		})
	}

	showWT := cur.ShowWorktrees()
	var resetLabel string
	var onReset func()
	if isWorkspaceViewModified(cur, activeFilters, o.DisplayControls) {
		resetLabel = i18n.Text(c, "workspaceNavReset", nil)
		onReset = func() {
			prefs.Sort = ""
			if o.DisplayControls.Worktrees {
				prefs.HideWorktrees = false
			}
			if o.DisplayControls.RevealHighlight {
				prefs.DisableReveal = false
			}
			o.DisplayControls.showAllDisplayProps(prefs)
			prefs.HideHibernated = false
			prefs.HideEmptyWorktrees = false
			prefs.ExcludedStatuses = nil
			prefs.ExcludedRuntimes = nil
			prefs.UnreadFilter = WorkspaceUnreadAll
			prefs.WorkersFilter = WorkspaceWorkersAll
			prefs.HiddenProjects = nil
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
			Label:  i18n.Text(c, "workspaceNavSort", nil),
			Icon:   icons.ArrowUpDown(),
			Value:  workspaceSortLabel(c, cur.Sort),
			Active: !sortRecent,
			Children: []menu.MenuGroup{{
				ID: "sort-choices",
				Items: []menu.Entry{
					{ID: "sort-recent", Label: i18n.Text(c, "workspaceNavSortRecent", nil), Icon: icons.Clock(), Selected: boolPtr(sortRecent), Active: sortRecent, KeepOpen: true},
					{ID: "sort-name", Label: i18n.Text(c, "workspaceNavSortName", nil), Icon: icons.ArrowUpDown(), Selected: boolPtr(sortName), Active: sortName, KeepOpen: true},
					{ID: "sort-status", Label: i18n.Text(c, "workspaceNavSortStatus", nil), Icon: icons.CircleDot(), Selected: boolPtr(sortStatus), Active: sortStatus, KeepOpen: true},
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
						Active: !stRun || !stWait || !stIdle || !stHib,
						Children: []menu.MenuGroup{{
							ID:    "facet-status-opts",
							Label: i18n.Text(c, "workspaceNavFacetStatus", nil),
							Items: []menu.Entry{
								{ID: "f-st-run", Label: i18n.Text(c, "workspaceNavStatusRunning", nil), Checked: boolPtr(stRun), Control: menu.MenuControlCheckbox},
								{ID: "f-st-wait", Label: i18n.Text(c, "workspaceNavStatusWaiting", nil), Checked: boolPtr(stWait), Control: menu.MenuControlCheckbox},
								{ID: "f-st-idle", Label: i18n.Text(c, "workspaceNavStatusIdle", nil), Checked: boolPtr(stIdle), Control: menu.MenuControlCheckbox},
								{ID: "f-st-hib", Label: i18n.Text(c, "workspaceNavStatusHibernated", nil), Checked: boolPtr(stHib), Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-runtime",
						Label:  i18n.Text(c, "workspaceNavFacetRuntime", nil),
						Icon:   icons.Terminal(),
						Active: !rtAgent || !rtCLI,
						Children: []menu.MenuGroup{{
							ID:    "facet-runtime-opts",
							Label: i18n.Text(c, "workspaceNavFacetRuntime", nil),
							Items: []menu.Entry{
								{ID: "f-rt-agent", Label: "Agent", Checked: boolPtr(rtAgent), Control: menu.MenuControlCheckbox},
								{ID: "f-rt-cli", Label: "CLI", Checked: boolPtr(rtCLI), Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-unread",
						Label:  i18n.Text(c, "workspaceNavFacetUnread", nil),
						Icon:   icons.Mail(),
						Active: !unreadYes || !unreadNo,
						Children: []menu.MenuGroup{{
							ID:    "facet-unread-opts",
							Label: i18n.Text(c, "workspaceNavFacetUnread", nil),
							Items: []menu.Entry{
								{ID: "f-unread-yes", Label: i18n.Text(c, "workspaceNavUnreadYes", nil), Checked: boolPtr(unreadYes), Control: menu.MenuControlCheckbox},
								{ID: "f-unread-no", Label: i18n.Text(c, "workspaceNavUnreadNo", nil), Checked: boolPtr(unreadNo), Control: menu.MenuControlCheckbox},
							},
						}},
					},
					{
						ID:     "facet-workers",
						Label:  i18n.Text(c, "workspaceNavFacetWorkers", nil),
						Icon:   icons.Network(),
						Active: !workersYes || !workersNo,
						Children: []menu.MenuGroup{{
							ID:    "facet-workers-opts",
							Label: i18n.Text(c, "workspaceNavFacetWorkers", nil),
							Items: []menu.Entry{
								{ID: "f-workers-yes", Label: i18n.Text(c, "workspaceNavWorkersActive", nil), Checked: boolPtr(workersYes), Control: menu.MenuControlCheckbox},
								{ID: "f-workers-no", Label: i18n.Text(c, "workspaceNavWorkersNone", nil), Checked: boolPtr(workersNo), Control: menu.MenuControlCheckbox},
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

	if totalProps, visProps := o.DisplayControls.displayProps(cur); totalProps > 0 {
		var showAllPropLabel string
		var onShowAllProps func()
		if visProps < totalProps {
			showAllPropLabel = i18n.Text(c, "workspaceNavShowAll", nil)
			onShowAllProps = func() {
				o.DisplayControls.showAllDisplayProps(prefs)
				notifyPrefs()
			}
		}
		var visItems []menu.Entry
		if o.DisplayControls.WorktreeGuides {
			visItems = append(visItems, menu.Entry{ID: "vis-guides", Label: i18n.Text(c, "workspaceNavVisGuides", nil), Icon: icons.ListTree(), Checked: boolPtr(cur.ShowWorktreeGuides()), Control: menu.MenuControlVisibility, Disabled: !showWT})
		}
		if o.DisplayControls.WorktreeNodes {
			visItems = append(visItems, menu.Entry{ID: "vis-nodes", Label: i18n.Text(c, "workspaceNavVisNodes", nil), Icon: icons.Server(), Checked: boolPtr(cur.ShowWorktreeNodes()), Control: menu.MenuControlVisibility, Disabled: !showWT})
		}
		if o.DisplayControls.WorkerBadges {
			visItems = append(visItems, menu.Entry{ID: "vis-workers", Label: i18n.Text(c, "workspaceNavVisWorkers", nil), Icon: icons.Network(), Checked: boolPtr(cur.ShowWorkerBadges()), Control: menu.MenuControlVisibility})
		}
		if o.DisplayControls.RuntimeTag {
			visItems = append(visItems, menu.Entry{ID: "vis-runtime", Label: i18n.Text(c, "workspaceNavVisRuntime", nil), Icon: icons.Terminal(), Checked: boolPtr(cur.ShowRuntimeTag()), Control: menu.MenuControlVisibility})
		}
		if o.DisplayControls.HoverCard {
			visItems = append(visItems, menu.Entry{ID: "vis-hover", Label: i18n.Text(c, "workspaceNavVisHover", nil), Icon: icons.PanelTop(), Checked: boolPtr(cur.HoverEnabled()), Control: menu.MenuControlVisibility})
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

	if o.DisplayControls.Worktrees {
		viewItems = append(viewItems, menu.Entry{
			ID:      "sw-worktrees",
			Label:   i18n.Text(c, "workspaceNavShowWorktrees", nil),
			Icon:    icons.GitBranch(),
			Checked: boolPtr(cur.ShowWorktrees()),
			Control: menu.MenuControlSwitch,
		})
	}
	viewItems = append(viewItems,
		menu.Entry{
			ID:      "sw-hide-hib",
			Label:   i18n.Text(c, "workspaceNavHideHibernated", nil),
			Icon:    icons.Moon(),
			Checked: boolPtr(cur.HideHibernated),
			Control: menu.MenuControlSwitch,
		},
		menu.Entry{
			ID:       "sw-hide-empty",
			Label:    i18n.Text(c, "workspaceNavHideEmpty", nil),
			Icon:     icons.FolderOpen(),
			Checked:  boolPtr(cur.HideEmptyWorktrees),
			Control:  menu.MenuControlSwitch,
			Disabled: !showWT,
		},
	)
	if o.DisplayControls.RevealHighlight {
		viewItems = append(viewItems, menu.Entry{
			ID:      "sw-reveal-highlight",
			Label:   i18n.Text(c, "workspaceNavRevealHighlight", nil),
			Icon:    icons.Sparkles(),
			Checked: boolPtr(cur.RevealHighlight()),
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

func handleWorkspaceViewMenuAction(prefs *WorkspacePrefs, id string, o WorkspaceSectionBarOptions, notifyPrefs func()) {
	changed := false
	switch id {
	case "sort-recent":
		if prefs.Sort != "" && prefs.Sort != WorkspaceSortRecent {
			prefs.Sort = ""
			changed = true
		}
	case "sort-name":
		if prefs.Sort != WorkspaceSortName {
			prefs.Sort = WorkspaceSortName
			changed = true
		}
	case "sort-status":
		if prefs.Sort != WorkspaceSortStatus {
			prefs.Sort = WorkspaceSortStatus
			changed = true
		}
	case "f-st-run":
		prefs.SetStatusIncluded(WorkspaceStatusRunning, !prefs.IsStatusIncluded(WorkspaceStatusRunning))
		changed = true
	case "f-st-wait":
		prefs.SetStatusIncluded(WorkspaceStatusWaiting, !prefs.IsStatusIncluded(WorkspaceStatusWaiting))
		changed = true
	case "f-st-idle":
		prefs.SetStatusIncluded(WorkspaceStatusIdle, !prefs.IsStatusIncluded(WorkspaceStatusIdle))
		changed = true
	case "f-st-hib":
		prefs.SetStatusIncluded(WorkspaceStatusHibernated, !prefs.IsStatusIncluded(WorkspaceStatusHibernated))
		changed = true
	case "f-rt-agent":
		prefs.SetRuntimeIncluded(WorkspaceRuntimeAgent, !prefs.IsRuntimeIncluded(WorkspaceRuntimeAgent))
		changed = true
	case "f-rt-cli":
		prefs.SetRuntimeIncluded(WorkspaceRuntimeCLI, !prefs.IsRuntimeIncluded(WorkspaceRuntimeCLI))
		changed = true
	case "f-unread-yes":
		if workspaceUnreadMode(prefs.UnreadFilter) == WorkspaceUnreadAll {
			prefs.UnreadFilter = WorkspaceReadOnly
		} else {
			prefs.UnreadFilter = WorkspaceUnreadAll
		}
		changed = true
	case "f-unread-no":
		if workspaceUnreadMode(prefs.UnreadFilter) == WorkspaceUnreadAll {
			prefs.UnreadFilter = WorkspaceUnreadOnly
		} else {
			prefs.UnreadFilter = WorkspaceUnreadAll
		}
		changed = true
	case "f-workers-yes":
		if workspaceWorkersMode(prefs.WorkersFilter) == WorkspaceWorkersAll {
			prefs.WorkersFilter = WorkspaceWorkersWithout
		} else {
			prefs.WorkersFilter = WorkspaceWorkersAll
		}
		changed = true
	case "f-workers-no":
		if workspaceWorkersMode(prefs.WorkersFilter) == WorkspaceWorkersAll {
			prefs.WorkersFilter = WorkspaceWorkersWith
		} else {
			prefs.WorkersFilter = WorkspaceWorkersAll
		}
		changed = true
	case "vis-guides":
		prefs.HideWorktreeGuides = !prefs.HideWorktreeGuides
		changed = true
	case "vis-nodes":
		prefs.HideWorktreeNodes = !prefs.HideWorktreeNodes
		changed = true
	case "vis-workers":
		prefs.HideWorkerBadges = !prefs.HideWorkerBadges
		changed = true
	case "vis-runtime":
		prefs.HideRuntimeTag = !prefs.HideRuntimeTag
		changed = true
	case "vis-hover":
		prefs.DisableHoverCard = !prefs.DisableHoverCard
		changed = true
	case "sw-worktrees":
		prefs.HideWorktrees = !prefs.HideWorktrees
		changed = true
	case "sw-hide-hib":
		prefs.HideHibernated = !prefs.HideHibernated
		changed = true
	case "sw-hide-empty":
		prefs.HideEmptyWorktrees = !prefs.HideEmptyWorktrees
		changed = true
	case "sw-reveal-highlight":
		prefs.DisableReveal = !prefs.DisableReveal
		changed = true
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
	default:
		if projID, ok := strings.CutPrefix(id, "proj-vis:"); ok {
			prefs.SetProjectVisible(projID, !prefs.IsProjectVisible(projID))
			changed = true
		}
	}
	if changed {
		notifyPrefs()
	}
}
