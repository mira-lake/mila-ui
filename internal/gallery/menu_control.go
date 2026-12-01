package gallery

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const controlMenuID = "menu-control"

type controlMenuItem struct {
	ID         string
	TitleKey   string
	Workspace  string
	Kind       string // "agent" | "ask" | "cli"
	Source     string // "local" | "remote"
	Tone       status.SessionTone
	UpdatedMin int
	CreatedSeq int
	HasPR      bool
	Subtasks   int
}

type controlMenuDemo struct {
	Open bool

	// Exclusive radio selections (Sort & Group)
	SortBy  string // "created" | "updated" | "name"
	GroupBy string // "workspace" | "status" | "none"

	// Multi-select checkbox filters (3-level cascading Filter submenu)
	TypeAgent   bool
	TypeAsk     bool
	TypeCLI     bool
	StatRunning bool
	StatWaiting bool
	StatIdle    bool
	StatHib     bool
	SrcLocal    bool
	SrcRemote   bool

	// Visibility eye toggles (Display properties & Workspace eyes)
	ShowUpdated   bool
	ShowStatus    bool
	ShowAgentKind bool
	ShowPR        bool
	ShowSubBadge  bool
	WsMilaUI      bool
	WsDocsSite    bool
	WsCoreSDK     bool

	// Direct inline switch toggles
	CompactView    bool
	ShowSubtasks   bool
	HideHibernated bool

	LastEvent   string
	initialized bool
	code        exampleCodeCache[controlMenuCodeKey]
}

type controlMenuCodeKey struct {
	sortBy, groupBy         string
	compact, subtasks, hide bool
	hiddenProps             int
	activeFilters           int
}

type controlMenuFamily struct{ Form, Module, Preview controlMenuDemo }

func controlMenuCopy(locale, key string) string {
	return galleryText(locale, "menuControl"+key)
}

func (d *controlMenuDemo) init() {
	if d.initialized {
		return
	}
	d.reset()
	d.initialized = true
}

func (d *controlMenuDemo) reset() {
	d.SortBy = "created"
	d.GroupBy = "workspace"
	d.TypeAgent, d.TypeAsk, d.TypeCLI = true, true, true
	d.StatRunning, d.StatWaiting, d.StatIdle, d.StatHib = true, true, true, true
	d.SrcLocal, d.SrcRemote = true, true
	d.ShowUpdated, d.ShowStatus, d.ShowAgentKind, d.ShowPR, d.ShowSubBadge = true, true, false, true, true
	d.WsMilaUI, d.WsDocsSite, d.WsCoreSDK = true, true, true
	d.CompactView = false
	d.ShowSubtasks = true
	d.HideHibernated = false
}

func (d *controlMenuDemo) hiddenPropCount() int {
	n := 0
	for _, vis := range []bool{d.ShowUpdated, d.ShowStatus, d.ShowAgentKind, d.ShowPR, d.ShowSubBadge} {
		if !vis {
			n++
		}
	}
	return n
}

func (d *controlMenuDemo) visiblePropCount() int {
	return 5 - d.hiddenPropCount()
}

func (d *controlMenuDemo) activeFilterCount() int {
	n := 0
	if !d.TypeAgent || !d.TypeAsk || !d.TypeCLI {
		n++
	}
	if !d.StatRunning || !d.StatWaiting || !d.StatIdle || !d.StatHib {
		n++
	}
	if !d.SrcLocal || !d.SrcRemote {
		n++
	}
	if !d.WsMilaUI || !d.WsDocsSite || !d.WsCoreSDK {
		n++
	}
	return n
}

func (d *controlMenuDemo) isModified() bool {
	return d.SortBy != "created" || d.GroupBy != "workspace" ||
		d.activeFilterCount() > 0 || d.hiddenPropCount() != 1 || d.ShowAgentKind ||
		d.CompactView || !d.ShowSubtasks || d.HideHibernated
}

func controlMenuSampleItems() []controlMenuItem {
	return []controlMenuItem{
		{ID: "c1", TitleKey: "Item1", Workspace: "mila-ui", Kind: "agent", Source: "local", Tone: status.SessionRunning, UpdatedMin: 2, CreatedSeq: 6, HasPR: true, Subtasks: 3},
		{ID: "c2", TitleKey: "Item2", Workspace: "mila-ui", Kind: "cli", Source: "local", Tone: status.SessionHibernated, UpdatedMin: 45, CreatedSeq: 5, HasPR: false, Subtasks: 0},
		{ID: "c3", TitleKey: "Item3", Workspace: "mila-ui", Kind: "ask", Source: "remote", Tone: status.SessionWaiting, UpdatedMin: 8, CreatedSeq: 4, HasPR: true, Subtasks: 1},
		{ID: "c4", TitleKey: "Item4", Workspace: "docs-site", Kind: "agent", Source: "local", Tone: status.SessionIdle, UpdatedMin: 18, CreatedSeq: 3, HasPR: false, Subtasks: 0},
		{ID: "c5", TitleKey: "Item5", Workspace: "core-sdk", Kind: "agent", Source: "remote", Tone: status.SessionRunning, UpdatedMin: 5, CreatedSeq: 2, HasPR: true, Subtasks: 2},
		{ID: "c6", TitleKey: "Item6", Workspace: "core-sdk", Kind: "cli", Source: "remote", Tone: status.SessionHibernated, UpdatedMin: 90, CreatedSeq: 1, HasPR: false, Subtasks: 0},
	}
}

func (d *controlMenuDemo) filteredItems(locale string) []controlMenuItem {
	all := controlMenuSampleItems()
	out := make([]controlMenuItem, 0, len(all))
	for _, it := range all {
		if d.HideHibernated && it.Tone == status.SessionHibernated {
			continue
		}
		switch it.Kind {
		case "agent":
			if !d.TypeAgent {
				continue
			}
		case "ask":
			if !d.TypeAsk {
				continue
			}
		case "cli":
			if !d.TypeCLI {
				continue
			}
		}
		switch it.Tone {
		case status.SessionRunning:
			if !d.StatRunning {
				continue
			}
		case status.SessionWaiting:
			if !d.StatWaiting {
				continue
			}
		case status.SessionIdle:
			if !d.StatIdle {
				continue
			}
		case status.SessionHibernated:
			if !d.StatHib {
				continue
			}
		}
		if it.Source == "local" && !d.SrcLocal {
			continue
		}
		if it.Source == "remote" && !d.SrcRemote {
			continue
		}
		switch it.Workspace {
		case "mila-ui":
			if !d.WsMilaUI {
				continue
			}
		case "docs-site":
			if !d.WsDocsSite {
				continue
			}
		case "core-sdk":
			if !d.WsCoreSDK {
				continue
			}
		}
		out = append(out, it)
	}
	slices.SortStableFunc(out, func(a, b controlMenuItem) int {
		switch d.SortBy {
		case "updated":
			return cmp.Compare(a.UpdatedMin, b.UpdatedMin)
		case "name":
			return cmp.Compare(strings.ToLower(controlMenuCopy(locale, a.TitleKey)), strings.ToLower(controlMenuCopy(locale, b.TitleKey)))
		default:
			return cmp.Compare(b.CreatedSeq, a.CreatedSeq)
		}
	})
	return out
}

func (d *controlMenuDemo) sortLabel(locale string) string {
	switch d.SortBy {
	case "updated":
		return controlMenuCopy(locale, "SortUpdated")
	case "name":
		return controlMenuCopy(locale, "SortName")
	default:
		return controlMenuCopy(locale, "SortCreated")
	}
}

func (d *controlMenuDemo) groupLabel(locale string) string {
	switch d.GroupBy {
	case "status":
		return controlMenuCopy(locale, "GroupStatus")
	case "none":
		return controlMenuCopy(locale, "GroupNone")
	default:
		return controlMenuCopy(locale, "GroupWorkspace")
	}
}

func (d *controlMenuDemo) groups(locale string) []menu.MenuGroup {
	sortCreated := d.SortBy == "created"
	sortUpdated := d.SortBy == "updated"
	sortName := d.SortBy == "name"

	grpWorkspace := d.GroupBy == "workspace"
	grpStatus := d.GroupBy == "status"
	grpNone := d.GroupBy == "none"

	filterCount := d.activeFilterCount()
	filterValue := ""
	if filterCount > 0 {
		filterValue = strconv.Itoa(filterCount)
	}

	resetLabel := ""
	var onReset func()
	if d.isModified() {
		resetLabel = controlMenuCopy(locale, "Reset")
		onReset = func() {
			d.reset()
			d.LastEvent = controlMenuCopy(locale, "EventReset")
		}
	}

	showAllLabel := ""
	var onShowAll func()
	if d.hiddenPropCount() > 0 {
		showAllLabel = controlMenuCopy(locale, "ShowAll")
		onShowAll = func() {
			d.ShowUpdated, d.ShowStatus, d.ShowAgentKind, d.ShowPR, d.ShowSubBadge = true, true, true, true, true
			d.LastEvent = controlMenuCopy(locale, "EventShowAll")
		}
	}

	return []menu.MenuGroup{
		{
			ID:          "properties",
			Label:       controlMenuCopy(locale, "GroupProps"),
			ActionLabel: resetLabel,
			OnAction:    onReset,
			Items: []menu.Entry{
				{
					ID:     "sort",
					Label:  controlMenuCopy(locale, "Sort"),
					Icon:   icons.ArrowUpDown(),
					Value:  d.sortLabel(locale),
					Active: true,
					Children: []menu.MenuGroup{{
						ID: "sort-choices",
						Items: []menu.Entry{
							{ID: "sort-updated", Label: controlMenuCopy(locale, "SortUpdated"), Icon: icons.Clock(), Selected: &sortUpdated, Active: sortUpdated, KeepOpen: true},
							{ID: "sort-created", Label: controlMenuCopy(locale, "SortCreated"), Icon: icons.Clock(), Selected: &sortCreated, Active: sortCreated, KeepOpen: true},
							{ID: "sort-name", Label: controlMenuCopy(locale, "SortName"), Icon: icons.ArrowUpDown(), Selected: &sortName, Active: sortName, KeepOpen: true},
						},
					}},
				},
				{
					ID:                "filter",
					Label:             controlMenuCopy(locale, "Filter"),
					Icon:              icons.ListFilter(),
					Value:             filterValue,
					Active:            filterCount > 0,
					SearchPlaceholder: controlMenuCopy(locale, "FilterSearch"),
					Children: []menu.MenuGroup{{
						ID:    "filter-facets",
						Label: controlMenuCopy(locale, "Filter"),
						Items: []menu.Entry{
							{
								ID:     "facet-type",
								Label:  controlMenuCopy(locale, "FacetType"),
								Icon:   icons.MessageSquare(),
								Active: !d.TypeAgent || !d.TypeAsk || !d.TypeCLI,
								Children: []menu.MenuGroup{{
									ID:    "facet-type-opts",
									Label: controlMenuCopy(locale, "FacetType"),
									Items: []menu.Entry{
										{ID: "f-type-agent", Label: controlMenuCopy(locale, "KindAgent"), Checked: &d.TypeAgent, Control: menu.MenuControlCheckbox},
										{ID: "f-type-ask", Label: controlMenuCopy(locale, "KindAsk"), Checked: &d.TypeAsk, Control: menu.MenuControlCheckbox},
										{ID: "f-type-cli", Label: controlMenuCopy(locale, "KindCLI"), Checked: &d.TypeCLI, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-status",
								Label:  controlMenuCopy(locale, "FacetStatus"),
								Icon:   icons.CircleDot(),
								Active: !d.StatRunning || !d.StatWaiting || !d.StatIdle || !d.StatHib,
								Children: []menu.MenuGroup{{
									ID:    "facet-status-opts",
									Label: controlMenuCopy(locale, "FacetStatus"),
									Items: []menu.Entry{
										{ID: "f-st-run", Label: navWorkbenchCopy(locale, "FilterStatusRunning"), Checked: &d.StatRunning, Control: menu.MenuControlCheckbox},
										{ID: "f-st-wait", Label: navWorkbenchCopy(locale, "FilterStatusWaiting"), Checked: &d.StatWaiting, Control: menu.MenuControlCheckbox},
										{ID: "f-st-idle", Label: navWorkbenchCopy(locale, "FilterStatusIdle"), Checked: &d.StatIdle, Control: menu.MenuControlCheckbox},
										{ID: "f-st-hib", Label: navWorkbenchCopy(locale, "FilterStatusHibernated"), Checked: &d.StatHib, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-source",
								Label:  controlMenuCopy(locale, "FacetSource"),
								Icon:   icons.Globe(),
								Active: !d.SrcLocal || !d.SrcRemote,
								Children: []menu.MenuGroup{{
									ID:    "facet-source-opts",
									Label: controlMenuCopy(locale, "FacetSource"),
									Items: []menu.Entry{
										{ID: "f-src-local", Label: controlMenuCopy(locale, "SourceLocal"), Checked: &d.SrcLocal, Control: menu.MenuControlCheckbox},
										{ID: "f-src-remote", Label: controlMenuCopy(locale, "SourceRemote"), Checked: &d.SrcRemote, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-workspace",
								Label:  controlMenuCopy(locale, "GroupWorkspace"),
								Icon:   icons.Folder(),
								Active: !d.WsMilaUI || !d.WsDocsSite || !d.WsCoreSDK,
								Children: []menu.MenuGroup{{
									ID:    "facet-workspace-opts",
									Label: controlMenuCopy(locale, "GroupWorkspace"),
									Items: []menu.Entry{
										{ID: "f-ws-mila", Label: "mila-ui", Checked: &d.WsMilaUI, Control: menu.MenuControlCheckbox},
										{ID: "f-ws-docs", Label: "docs-site", Checked: &d.WsDocsSite, Control: menu.MenuControlCheckbox},
										{ID: "f-ws-core", Label: "core-sdk", Checked: &d.WsCoreSDK, Control: menu.MenuControlCheckbox},
									},
								}},
							},
						},
					}},
				},
				{
					ID:     "group",
					Label:  controlMenuCopy(locale, "Group"),
					Icon:   icons.LayoutGrid(),
					Value:  d.groupLabel(locale),
					Active: true,
					Children: []menu.MenuGroup{
						{
							ID: "group-by-root",
							Items: []menu.Entry{{
								ID:     "group-by",
								Label:  controlMenuCopy(locale, "GroupBy"),
								Value:  d.groupLabel(locale),
								Active: true,
								Children: []menu.MenuGroup{{
									ID: "group-by-opts",
									Items: []menu.Entry{
										{ID: "grp-workspace", Label: controlMenuCopy(locale, "GroupWorkspace"), Icon: icons.Folder(), Selected: &grpWorkspace, Active: grpWorkspace, KeepOpen: true},
										{ID: "grp-status", Label: controlMenuCopy(locale, "GroupStatus"), Icon: icons.CircleDot(), Selected: &grpStatus, Active: grpStatus, KeepOpen: true},
										{ID: "grp-none", Label: controlMenuCopy(locale, "GroupNone"), Icon: icons.List(), Selected: &grpNone, Active: grpNone, KeepOpen: true},
									},
								}},
							}},
						},
						{
							ID: "group-workspaces",
							Items: []menu.Entry{
								{ID: "ws-mila", Label: "mila-ui", Icon: icons.Folder(), Checked: &d.WsMilaUI, Control: menu.MenuControlVisibility},
								{ID: "ws-docs", Label: "docs-site", Icon: icons.Folder(), Checked: &d.WsDocsSite, Control: menu.MenuControlVisibility},
								{ID: "ws-core", Label: "core-sdk", Icon: icons.Folder(), Checked: &d.WsCoreSDK, Control: menu.MenuControlVisibility},
							},
						},
					},
				},
				{
					ID:     "visibility",
					Label:  controlMenuCopy(locale, "Visibility"),
					Icon:   icons.Eye(),
					Value:  strconv.Itoa(d.visiblePropCount()),
					Active: d.hiddenPropCount() > 0,
					Children: []menu.MenuGroup{{
						ID:          "vis-props",
						Label:       controlMenuCopy(locale, "GroupProps"),
						ActionLabel: showAllLabel,
						OnAction:    onShowAll,
						Items: []menu.Entry{
							{ID: "vis-updated", Label: controlMenuCopy(locale, "PropUpdated"), Icon: icons.Clock(), Checked: &d.ShowUpdated, Control: menu.MenuControlVisibility},
							{ID: "vis-status", Label: controlMenuCopy(locale, "PropStatus"), Icon: icons.CircleDot(), Checked: &d.ShowStatus, Control: menu.MenuControlVisibility},
							{ID: "vis-kind", Label: controlMenuCopy(locale, "PropKind"), Icon: icons.Network(), Checked: &d.ShowAgentKind, Control: menu.MenuControlVisibility},
							{ID: "vis-pr", Label: controlMenuCopy(locale, "PropPR"), Icon: icons.GitPullRequest(), Checked: &d.ShowPR, Control: menu.MenuControlVisibility},
							{ID: "vis-sub", Label: controlMenuCopy(locale, "PropSubtasks"), Icon: icons.GitBranch(), Checked: &d.ShowSubBadge, Control: menu.MenuControlVisibility},
						},
					}},
				},
				{ID: "sw-compact", Label: controlMenuCopy(locale, "CompactView"), Icon: icons.Minimize2(), Checked: &d.CompactView, Control: menu.MenuControlSwitch},
				{ID: "sw-subtasks", Label: controlMenuCopy(locale, "ShowSubtasks"), Icon: icons.GitBranch(), Checked: &d.ShowSubtasks, Control: menu.MenuControlSwitch},
				{ID: "sw-hide-hib", Label: controlMenuCopy(locale, "HideHibernated"), Icon: icons.Moon(), Checked: &d.HideHibernated, Control: menu.MenuControlSwitch},
			},
		},
		{
			ID:    "actions",
			Label: controlMenuCopy(locale, "GroupActions"),
			Items: []menu.Entry{
				{ID: "act-new-folder", Label: controlMenuCopy(locale, "ActNewFolder"), Icon: icons.FolderPlus()},
				{ID: "act-view-all", Label: controlMenuCopy(locale, "ActViewAll"), Icon: icons.List()},
				{ID: "act-mark-done", Label: controlMenuCopy(locale, "ActMarkDone"), Icon: icons.Check()},
			},
		},
	}
}

func (d *controlMenuDemo) handleAction(locale, id string) {
	switch id {
	case "sort-created":
		d.SortBy = "created"
	case "sort-updated":
		d.SortBy = "updated"
	case "sort-name":
		d.SortBy = "name"
	case "grp-workspace":
		d.GroupBy = "workspace"
	case "grp-status":
		d.GroupBy = "status"
	case "grp-none":
		d.GroupBy = "none"
	case "act-new-folder":
		d.LastEvent = controlMenuCopy(locale, "EventNewFolder")
	case "act-view-all":
		d.reset()
		d.LastEvent = controlMenuCopy(locale, "EventViewAll")
	case "act-mark-done":
		d.LastEvent = controlMenuCopy(locale, "EventMarkDone")
	}
}

func renderControlMenu(c *ui.Context, d *controlMenuDemo, compact bool) {
	locale := c.Locale()
	d.init()
	tok := theme.TokensFor(c.Theme())
	items := d.filteredItems(locale)

	if compact {
		ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			c.Key("ctrl-menu-preview")
			menu.DropdownMenu(c, &d.Open, d.groups(locale), menu.Options{
				Label:     controlMenuCopy(locale, "TriggerLabel"),
				Width:     264,
				MaxHeight: 460,

				Trigger: button.Options{
					Icon:  icons.SlidersHorizontal(),
					Style: button.Style{Variant: button.Neutral, Size: button.Small},
				},
				OnAction: func(id string) { d.handleAction(locale, id) },
			})
		})
		return
	}

	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(480).Gap(theme.SpaceTight).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
				c.Key("ctrl-menu-trigger")
				menu.DropdownMenu(c, &d.Open, d.groups(locale), menu.Options{
					Label:     controlMenuCopy(locale, "TriggerLabel"),
					Width:     264,
					MaxHeight: 480,

					Trigger: button.Options{
						Icon:  icons.SlidersHorizontal(),
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					},
					OnAction: func(id string) { d.handleAction(locale, id) },
				})
				if d.isModified() {
					c.Key("ctrl-menu-quick-reset")
					button.Button(c, controlMenuCopy(locale, "Reset"), button.Options{
						Icon:  icons.RotateCcw(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).OnClick(func() { d.reset() })
				}
			})
			ui.Text(c, fmt.Sprintf("%d / %d", len(items), len(controlMenuSampleItems()))).
				FontSize(theme.TokensOf(c).Typography.Caption).FontFeatures("tnum").TextColor(tok.Text.Muted)
		})

		// Live synchronized compact result list reacting immediately while the menu stays open.
		panel := ui.Column(c.Key("live-list")).FillWidth().MinWidth(0).Padding(8).Gap(4).
			Radius(theme.TokensOf(c).Radius.Panel).Background(tok.Surface.Base).Border(theme.BorderWidthBase, tok.Border.Subtle)
		panel.Children(func() {
			if len(items) == 0 {
				ui.Text(c, controlMenuCopy(locale, "EmptyList")).
					Padding(16, 12).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted)
				return
			}
			rowH := float32(34)
			if d.CompactView {
				rowH = 26
			}
			lastGroup := ""
			for _, it := range items {
				groupHeading := ""
				switch d.GroupBy {
				case "workspace":
					groupHeading = it.Workspace
				case "status":
					groupHeading = status.SessionStatusText(c, it.Tone)
				}
				if groupHeading != "" && groupHeading != lastGroup {
					lastGroup = groupHeading
					ui.Text(c, groupHeading).Padding(4, 6, 2).
						FontSize(theme.TokensOf(c).Typography.Micro).FontWeight(600).TextColor(tok.Text.Muted)
				}
				c.Key(it.ID)
				ui.Row(c).FillWidth().MinWidth(0).Height(rowH).Padding(0, 8).Gap(8).
					Radius(theme.TokensOf(c).Radius.Control).AlignItems(ui.Center).Children(func() {
					ui.Text(c, controlMenuCopy(locale, it.TitleKey)).
						Grow(1).MinWidth(0).FontSize(theme.TokensOf(c).Typography.Label).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
					if d.ShowAgentKind {
						kindLabel := strings.ToUpper(it.Kind)
						ui.Text(c, kindLabel).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(tok.Text.Tertiary).SingleLine()
					}
					if d.ShowPR && it.HasPR {
						ui.Icon(c, icons.GitPullRequest()).Size(12, 12).TextColor(tok.Status.Info.Text).AccessHidden(true)
					}
					if d.ShowSubtasks && d.ShowSubBadge && it.Subtasks > 0 {
						status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: it.Subtasks, Tint: theme.TintPercent(60)})
					}
					if d.ShowUpdated {
						ui.Text(c, fmt.Sprintf("%dm", it.UpdatedMin)).
							FontSize(theme.TokensOf(c).Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Muted).SingleLine()
					}
					if d.ShowStatus {
						status.SessionStatusDot(c, status.SessionStatusOptions{Tone: it.Tone, ReduceMotion: true})
					}
				})
			}
		})
	})
}

func (d *controlMenuDemo) source() string {
	d.init()
	key := controlMenuCodeKey{
		d.SortBy, d.GroupBy, d.CompactView, d.ShowSubtasks, d.HideHibernated,
		d.hiddenPropCount(), d.activeFilterCount(),
	}
	return d.code.get(key, func() string {
		return fmt.Sprintf(`groups := []menu.MenuGroup{
    {
        ID: "properties", Label: "Properties",
        ActionLabel: "Reset", OnAction: resetViewPrefs,
        Items: []menu.Entry{
            {ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: %q, Active: true, Children: sortSubmenu},
            {ID: "filter", Label: "Filter", Icon: icons.ListFilter(), SearchPlaceholder: "Search filters...", Children: filterSubmenu},
            {ID: "visibility", Label: "Display properties", Icon: icons.Eye(), Value: "%d", Children: eyeToggleSubmenu},
            {ID: "compact", Label: "Compact view", Icon: icons.Minimize2(), Checked: &prefs.Compact, Control: menu.MenuControlSwitch},
            {ID: "hide-hib", Label: "Hide hibernated", Icon: icons.Moon(), Checked: &prefs.HideHibernated, Control: menu.MenuControlSwitch},
        },
    },
    {
        ID: "actions", Label: "Actions",
        Items: []menu.Entry{
            {ID: "new-folder", Label: "New folder", Icon: icons.FolderPlus()},
        },
    },
}
menu.DropdownMenu(c, &model.Open, groups, menu.Options{
    Label: "View options", Width: 264, MaxHeight: 480, OnAction: handleAction,
})`, d.SortBy, d.visiblePropCount())
	})
}

func (s *State) controlMenuSections() []documentSection {
	d := &s.ControlMenus.Form
	if s.Browser.ModuleStageOnly {
		d = &s.ControlMenus.Module
	}
	return []documentSection{
		{ID: "usage", Title: controlMenuCopy(s.locale, "UsageTitle"), Body: func(c *ui.Context, _ float32) {
			locale := c.Locale()
			d.init()
			var feedback func()
			if d.LastEvent != "" {
				feedback = func() {
					ui.Text(c, d.LastEvent).FontSize(theme.TokensOf(c).Typography.Caption).
						TextColor(theme.TokensFor(c.Theme()).Text.Secondary).Role(ui.RoleStatus)
				}
			}
			s.documentExample(c, documentExampleOptions{
				ID:    controlMenuID,
				Label: controlMenuCopy(locale, "UsageTitle"),
				Code:  d.source(),
				Preview: func() {
					renderControlMenu(c, d, false)
				},
				Feedback: feedback,
			})
		}},
		{ID: "contract", Title: controlMenuCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, controlMenuCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func controlMenuCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            799,
		ID:               controlMenuID,
		Name:             controlMenuCopy("zh-Hans", "Title"),
		ShortName:        controlMenuCopy("zh-Hans", "Title"),
		Purpose:          controlMenuCopy("zh-Hans", "Purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "菜单",
		Category:         "基础与动作",
		Topic:            "menu",
		sourceFile:       "menu_control.go",
		Measure:          MeasureReading,
		LivePreview:      true,
		frame:            scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.controlMenuSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(theme.SpaceControl).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
		sections: func(s *State) []documentSection { return s.controlMenuSections() },
	}
}
