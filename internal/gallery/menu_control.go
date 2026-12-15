package gallery

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	Open *ui.Signal[bool]

	// Exclusive radio selections (Sort & Group)
	SortBy  *ui.Signal[string] // "created" | "updated" | "name"
	GroupBy *ui.Signal[string] // "workspace" | "status" | "none"

	// Multi-select checkbox filters (3-level cascading Filter submenu)
	TypeAgent   *ui.Signal[bool]
	TypeAsk     *ui.Signal[bool]
	TypeCLI     *ui.Signal[bool]
	StatRunning *ui.Signal[bool]
	StatWaiting *ui.Signal[bool]
	StatIdle    *ui.Signal[bool]
	StatHib     *ui.Signal[bool]
	SrcLocal    *ui.Signal[bool]
	SrcRemote   *ui.Signal[bool]

	// Visibility eye toggles (Display properties & Workspace eyes)
	ShowUpdated   *ui.Signal[bool]
	ShowStatus    *ui.Signal[bool]
	ShowAgentKind *ui.Signal[bool]
	ShowPR        *ui.Signal[bool]
	ShowSubBadge  *ui.Signal[bool]
	WsMilaUI      *ui.Signal[bool]
	WsDocsSite    *ui.Signal[bool]
	WsCoreSDK     *ui.Signal[bool]

	// Direct inline switch toggles
	CompactView    *ui.Signal[bool]
	ShowSubtasks   *ui.Signal[bool]
	HideHibernated *ui.Signal[bool]
	LastEvent      *ui.Signal[string]
	initialized    bool
	code           exampleCodeCache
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
	d.Open = ui.NewSignal(false)
	d.LastEvent = ui.NewSignal("")
	d.SortBy, d.GroupBy = ui.NewSignal("created"), ui.NewSignal("workspace")
	d.TypeAgent, d.TypeAsk, d.TypeCLI = ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	d.StatRunning, d.StatWaiting, d.StatIdle, d.StatHib = ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	d.SrcLocal, d.SrcRemote = ui.NewSignal(true), ui.NewSignal(true)
	d.ShowUpdated, d.ShowStatus, d.ShowAgentKind = ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(false)
	d.ShowPR, d.ShowSubBadge = ui.NewSignal(true), ui.NewSignal(true)
	d.WsMilaUI, d.WsDocsSite, d.WsCoreSDK = ui.NewSignal(true), ui.NewSignal(true), ui.NewSignal(true)
	d.CompactView, d.ShowSubtasks, d.HideHibernated = ui.NewSignal(false), ui.NewSignal(true), ui.NewSignal(false)
	d.initialized = true
}

func (d *controlMenuDemo) reset() {
	d.SortBy.Set("created")
	d.GroupBy.Set("workspace")
	for _, flag := range []*ui.Signal[bool]{
		d.TypeAgent, d.TypeAsk, d.TypeCLI, d.StatRunning, d.StatWaiting, d.StatIdle, d.StatHib, d.SrcLocal, d.SrcRemote,
		d.ShowUpdated, d.ShowStatus, d.ShowPR, d.ShowSubBadge, d.WsMilaUI, d.WsDocsSite, d.WsCoreSDK, d.ShowSubtasks,
	} {
		flag.Set(true)
	}
	d.ShowAgentKind.Set(false)
	d.CompactView.Set(false)
	d.HideHibernated.Set(false)
}

func (d *controlMenuDemo) hiddenPropCount() int {
	n := 0
	for _, vis := range []bool{d.ShowUpdated.Get(), d.ShowStatus.Get(), d.ShowAgentKind.Get(), d.ShowPR.Get(), d.ShowSubBadge.Get()} {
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
	if !d.TypeAgent.Get() || !d.TypeAsk.Get() || !d.TypeCLI.Get() {
		n++
	}
	if !d.StatRunning.Get() || !d.StatWaiting.Get() || !d.StatIdle.Get() || !d.StatHib.Get() {
		n++
	}
	if !d.SrcLocal.Get() || !d.SrcRemote.Get() {
		n++
	}
	if !d.WsMilaUI.Get() || !d.WsDocsSite.Get() || !d.WsCoreSDK.Get() {
		n++
	}
	return n
}

func (d *controlMenuDemo) isModified() bool {
	return d.SortBy.Get() != "created" || d.GroupBy.Get() != "workspace" ||
		d.activeFilterCount() > 0 || d.hiddenPropCount() != 1 || d.ShowAgentKind.Get() ||
		d.CompactView.Get() || !d.ShowSubtasks.Get() || d.HideHibernated.Get()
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
		if d.HideHibernated.Get() && it.Tone == status.SessionHibernated {
			continue
		}
		switch it.Kind {
		case "agent":
			if !d.TypeAgent.Get() {
				continue
			}
		case "ask":
			if !d.TypeAsk.Get() {
				continue
			}
		case "cli":
			if !d.TypeCLI.Get() {
				continue
			}
		}
		switch it.Tone {
		case status.SessionRunning:
			if !d.StatRunning.Get() {
				continue
			}
		case status.SessionWaiting:
			if !d.StatWaiting.Get() {
				continue
			}
		case status.SessionIdle:
			if !d.StatIdle.Get() {
				continue
			}
		case status.SessionHibernated:
			if !d.StatHib.Get() {
				continue
			}
		}
		if it.Source == "local" && !d.SrcLocal.Get() {
			continue
		}
		if it.Source == "remote" && !d.SrcRemote.Get() {
			continue
		}
		switch it.Workspace {
		case "mila-ui":
			if !d.WsMilaUI.Get() {
				continue
			}
		case "docs-site":
			if !d.WsDocsSite.Get() {
				continue
			}
		case "core-sdk":
			if !d.WsCoreSDK.Get() {
				continue
			}
		}
		out = append(out, it)
	}
	sortBy := d.SortBy.Get()
	sort.SliceStable(out, func(i, j int) bool {
		switch sortBy {
		case "updated":
			return out[i].UpdatedMin < out[j].UpdatedMin
		case "name":
			return strings.ToLower(controlMenuCopy(locale, out[i].TitleKey)) < strings.ToLower(controlMenuCopy(locale, out[j].TitleKey))
		default:
			return out[i].CreatedSeq > out[j].CreatedSeq
		}
	})
	return out
}

func controlMenuItemsEqual(a, b []controlMenuItem) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func (d *controlMenuDemo) sortLabel(locale string) string {
	switch d.SortBy.Get() {
	case "updated":
		return controlMenuCopy(locale, "SortUpdated")
	case "name":
		return controlMenuCopy(locale, "SortName")
	default:
		return controlMenuCopy(locale, "SortCreated")
	}
}

func (d *controlMenuDemo) groupLabel(locale string) string {
	switch d.GroupBy.Get() {
	case "status":
		return controlMenuCopy(locale, "GroupStatus")
	case "none":
		return controlMenuCopy(locale, "GroupNone")
	default:
		return controlMenuCopy(locale, "GroupWorkspace")
	}
}

func (d *controlMenuDemo) groups(locale string) []menu.MenuGroup {
	sortCreated := d.SortBy.Get() == "created"
	sortUpdated := d.SortBy.Get() == "updated"
	sortName := d.SortBy.Get() == "name"
	grpWorkspace := d.GroupBy.Get() == "workspace"
	grpStatus := d.GroupBy.Get() == "status"
	grpNone := d.GroupBy.Get() == "none"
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
			d.LastEvent.Set(controlMenuCopy(locale, "EventReset"))
		}
	}
	showAllLabel := ""
	var onShowAll func()
	if d.hiddenPropCount() > 0 {
		showAllLabel = controlMenuCopy(locale, "ShowAll")
		onShowAll = func() {
			for _, flag := range []*ui.Signal[bool]{d.ShowUpdated, d.ShowStatus, d.ShowAgentKind, d.ShowPR, d.ShowSubBadge} {
				flag.Set(true)
			}
			d.LastEvent.Set(controlMenuCopy(locale, "EventShowAll"))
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
							{ID: "sort-updated", Label: controlMenuCopy(locale, "SortUpdated"), Icon: icons.Clock(), Selected: ui.NewSignal(sortUpdated), Active: sortUpdated, KeepOpen: true},
							{ID: "sort-created", Label: controlMenuCopy(locale, "SortCreated"), Icon: icons.Clock(), Selected: ui.NewSignal(sortCreated), Active: sortCreated, KeepOpen: true},
							{ID: "sort-name", Label: controlMenuCopy(locale, "SortName"), Icon: icons.ArrowUpDown(), Selected: ui.NewSignal(sortName), Active: sortName, KeepOpen: true},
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
								Active: !d.TypeAgent.Get() || !d.TypeAsk.Get() || !d.TypeCLI.Get(),
								Children: []menu.MenuGroup{{
									ID:    "facet-type-opts",
									Label: controlMenuCopy(locale, "FacetType"),
									Items: []menu.Entry{
										{ID: "f-type-agent", Label: controlMenuCopy(locale, "KindAgent"), Checked: d.TypeAgent, Control: menu.MenuControlCheckbox},
										{ID: "f-type-ask", Label: controlMenuCopy(locale, "KindAsk"), Checked: d.TypeAsk, Control: menu.MenuControlCheckbox},
										{ID: "f-type-cli", Label: controlMenuCopy(locale, "KindCLI"), Checked: d.TypeCLI, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-status",
								Label:  controlMenuCopy(locale, "FacetStatus"),
								Icon:   icons.CircleDot(),
								Active: !d.StatRunning.Get() || !d.StatWaiting.Get() || !d.StatIdle.Get() || !d.StatHib.Get(),
								Children: []menu.MenuGroup{{
									ID:    "facet-status-opts",
									Label: controlMenuCopy(locale, "FacetStatus"),
									Items: []menu.Entry{
										{ID: "f-st-run", Label: navWorkbenchCopy(locale, "FilterStatusRunning"), Checked: d.StatRunning, Control: menu.MenuControlCheckbox},
										{ID: "f-st-wait", Label: navWorkbenchCopy(locale, "FilterStatusWaiting"), Checked: d.StatWaiting, Control: menu.MenuControlCheckbox},
										{ID: "f-st-idle", Label: navWorkbenchCopy(locale, "FilterStatusIdle"), Checked: d.StatIdle, Control: menu.MenuControlCheckbox},
										{ID: "f-st-hib", Label: navWorkbenchCopy(locale, "FilterStatusHibernated"), Checked: d.StatHib, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-source",
								Label:  controlMenuCopy(locale, "FacetSource"),
								Icon:   icons.Globe(),
								Active: !d.SrcLocal.Get() || !d.SrcRemote.Get(),
								Children: []menu.MenuGroup{{
									ID:    "facet-source-opts",
									Label: controlMenuCopy(locale, "FacetSource"),
									Items: []menu.Entry{
										{ID: "f-src-local", Label: controlMenuCopy(locale, "SourceLocal"), Checked: d.SrcLocal, Control: menu.MenuControlCheckbox},
										{ID: "f-src-remote", Label: controlMenuCopy(locale, "SourceRemote"), Checked: d.SrcRemote, Control: menu.MenuControlCheckbox},
									},
								}},
							},
							{
								ID:     "facet-workspace",
								Label:  controlMenuCopy(locale, "GroupWorkspace"),
								Icon:   icons.Folder(),
								Active: !d.WsMilaUI.Get() || !d.WsDocsSite.Get() || !d.WsCoreSDK.Get(),
								Children: []menu.MenuGroup{{
									ID:    "facet-workspace-opts",
									Label: controlMenuCopy(locale, "GroupWorkspace"),
									Items: []menu.Entry{
										{ID: "f-ws-mila", Label: "mila-ui", Checked: d.WsMilaUI, Control: menu.MenuControlCheckbox},
										{ID: "f-ws-docs", Label: "docs-site", Checked: d.WsDocsSite, Control: menu.MenuControlCheckbox},
										{ID: "f-ws-core", Label: "core-sdk", Checked: d.WsCoreSDK, Control: menu.MenuControlCheckbox},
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
										{ID: "grp-workspace", Label: controlMenuCopy(locale, "GroupWorkspace"), Icon: icons.Folder(), Selected: ui.NewSignal(grpWorkspace), Active: grpWorkspace, KeepOpen: true},
										{ID: "grp-status", Label: controlMenuCopy(locale, "GroupStatus"), Icon: icons.CircleDot(), Selected: ui.NewSignal(grpStatus), Active: grpStatus, KeepOpen: true},
										{ID: "grp-none", Label: controlMenuCopy(locale, "GroupNone"), Icon: icons.List(), Selected: ui.NewSignal(grpNone), Active: grpNone, KeepOpen: true},
									},
								}},
							}},
						},
						{
							ID: "group-workspaces",
							Items: []menu.Entry{
								{ID: "ws-mila", Label: "mila-ui", Icon: icons.Folder(), Checked: d.WsMilaUI, Control: menu.MenuControlVisibility},
								{ID: "ws-docs", Label: "docs-site", Icon: icons.Folder(), Checked: d.WsDocsSite, Control: menu.MenuControlVisibility},
								{ID: "ws-core", Label: "core-sdk", Icon: icons.Folder(), Checked: d.WsCoreSDK, Control: menu.MenuControlVisibility},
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
							{ID: "vis-updated", Label: controlMenuCopy(locale, "PropUpdated"), Icon: icons.Clock(), Checked: d.ShowUpdated, Control: menu.MenuControlVisibility},
							{ID: "vis-status", Label: controlMenuCopy(locale, "PropStatus"), Icon: icons.CircleDot(), Checked: d.ShowStatus, Control: menu.MenuControlVisibility},
							{ID: "vis-kind", Label: controlMenuCopy(locale, "PropKind"), Icon: icons.Network(), Checked: d.ShowAgentKind, Control: menu.MenuControlVisibility},
							{ID: "vis-pr", Label: controlMenuCopy(locale, "PropPR"), Icon: icons.GitPullRequest(), Checked: d.ShowPR, Control: menu.MenuControlVisibility},
							{ID: "vis-sub", Label: controlMenuCopy(locale, "PropSubtasks"), Icon: icons.GitBranch(), Checked: d.ShowSubBadge, Control: menu.MenuControlVisibility},
						},
					}},
				},
				{ID: "sw-compact", Label: controlMenuCopy(locale, "CompactView"), Icon: icons.Minimize2(), Checked: d.CompactView, Control: menu.MenuControlSwitch},
				{ID: "sw-subtasks", Label: controlMenuCopy(locale, "ShowSubtasks"), Icon: icons.GitBranch(), Checked: d.ShowSubtasks, Control: menu.MenuControlSwitch},
				{ID: "sw-hide-hib", Label: controlMenuCopy(locale, "HideHibernated"), Icon: icons.Moon(), Checked: d.HideHibernated, Control: menu.MenuControlSwitch},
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
		d.SortBy.Set("created")
	case "sort-updated":
		d.SortBy.Set("updated")
	case "sort-name":
		d.SortBy.Set("name")
	case "grp-workspace":
		d.GroupBy.Set("workspace")
	case "grp-status":
		d.GroupBy.Set("status")
	case "grp-none":
		d.GroupBy.Set("none")
	case "act-new-folder":
		d.LastEvent.Set(controlMenuCopy(locale, "EventNewFolder"))
	case "act-view-all":
		d.reset()
		d.LastEvent.Set(controlMenuCopy(locale, "EventViewAll"))
	case "act-mark-done":
		d.LastEvent.Set(controlMenuCopy(locale, "EventMarkDone"))
	}
}

func renderControlMenu(d *controlMenuDemo, compact bool) {
	c := ui.Current()
	locale := c.Locale()
	d.init()
	trigger := func() {
		maxHeight := float32(480)
		if compact {
			maxHeight = 460
		}
		menu.DropdownMenu(d.Open, func() []menu.MenuGroup { return d.groups(locale) }, menu.Options{
			Label: prop.Str(controlMenuCopy(locale, "TriggerLabel")), Width: 264, MaxHeight: maxHeight,
			Trigger:  button.Options{Icon: icons.SlidersHorizontal, Style: button.Style{Variant: button.Neutral, Size: button.Small}},
			OnAction: func(id string) { d.handleAction(locale, id) },
		})
	}
	if compact {
		ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(trigger)
		return
	}
	var curItems []controlMenuItem
	var hasItems bool
	itemsVer := memoVersion(func() bool {
		next := d.filteredItems(locale)
		if !hasItems || !controlMenuItemsEqual(curItems, next) {
			curItems, hasItems = next, true
			return true
		}
		return false
	})
	items := func() []controlMenuItem { itemsVer.Get(); return curItems }
	tok := theme.TokensOf()
	muted := paintutil.MutedText(tok)
	caption := paintutil.CaptionSize(tok)
	micro := paintutil.MicroSize(tok)
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(480), style.Gap(theme.SpaceTight)).Children(func() {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
			ui.Row().Style(style.Align(style.Center), style.Gap(theme.SpaceTight)).Children(func() {
				trigger()
				ui.Show(d.isModified, func() {
					button.Button(controlMenuCopy(locale, "Reset"), button.Options{Icon: icons.RotateCcw, Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(d.reset)
				})
			})
			total := len(controlMenuSampleItems())
			ui.Text(func() string { return fmt.Sprintf("%d / %d", len(items()), total) }).Style(caption, style.FontFeatures("tnum"), muted)
		})
		panel := ui.Column().Key("live-list").Style(style.Width(style.Fill), style.MinWidth(0), style.Padding(8), style.Gap(4), style.BorderWidth(theme.BorderWidthBase), theme.Style(func(t *theme.Tokens) style.Attr {
			return style.Of(style.Radius(t.Radius.Panel), style.Background(t.Surface.Base), style.BorderColor(t.Border.Subtle))
		}))
		panel.Children(func() {
			ui.Show(func() bool { return len(items()) == 0 }, func() {
				ui.Text(controlMenuCopy(locale, "EmptyList")).Style(style.Padding(16, 12), caption, muted)
			})
			type listRow struct {
				controlMenuItem
				heading string
			}
			rows := make(map[string]listRow)
			ui.For(func() []string {
				list := items()
				keys := make([]string, len(list))
				clear(rows)
				last, group := "", d.GroupBy.Get()
				for i, item := range list {
					heading := ""
					switch group {
					case "workspace":
						heading = item.Workspace
					case "status":
						heading = status.SessionStatusText(item.Tone)
					}
					if heading == last {
						heading = ""
					} else {
						last = heading
					}
					key := item.ID + "/" + heading
					keys[i], rows[key] = key, listRow{item, heading}
				}
				return keys
			}, stringKey, func(key string) {
				it := rows[key]
				if it.heading != "" {
					ui.Text(it.heading).Style(style.Padding(4, 6, 2), micro, style.FontWeight(600), muted)
				}
				height := func() float32 {
					if d.CompactView.Get() {
						return 26
					}
					return 34
				}
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(height), style.Padding(0, 8), style.Gap(8), paintutil.ControlRadius(theme.TokensOf()), style.Align(style.Center)).Children(func() {
					ui.Text(controlMenuCopy(locale, it.TitleKey)).Style(style.Grow(1), style.MinWidth(0), paintutil.PrimaryLabel(tok), style.SingleLine(true), style.Ellipsis("…"))
					ui.Show(d.ShowAgentKind, func() {
						ui.Text(strings.ToUpper(it.Kind)).Style(micro, paintutil.TertiaryText(tok), style.SingleLine(true))
					})
					if it.HasPR {
						ui.Show(d.ShowPR, func() {
							ui.Icon(icons.GitPullRequest()).Style(style.Size(12), style.TextColor(func() style.Color { return tok.Get().Status.Info.Text })).AccessHidden(true)
						})
					}
					if it.Subtasks > 0 {
						ui.Show(func() bool { return d.ShowSubtasks.Get() && d.ShowSubBadge.Get() }, func() {
							status.SessionWorkerBadge(it.Subtasks, status.SessionWorkerBadgeOptions{Tint: func() theme.Tint { return theme.TintPercent(60) }})
						})
					}
					ui.Show(d.ShowUpdated, func() {
						ui.Textf("%dm", it.UpdatedMin).Style(micro, style.FontFeatures("tnum"), muted, style.SingleLine(true))
					})
					ui.Show(d.ShowStatus, func() {
						galleryWithReduced(prop.True, func() {
							tone := it.Tone
							status.SessionStatusDot(func() status.SessionTone { return tone }, status.SessionStatusOptions{})
						})
					})
				})
			})
		})
	})
}

func (d *controlMenuDemo) source() string {
	d.init()
	key := controlMenuCodeKey{
		d.SortBy.Get(), d.GroupBy.Get(), d.CompactView.Get(), d.ShowSubtasks.Get(), d.HideHibernated.Get(),
		d.hiddenPropCount(), d.activeFilterCount(),
	}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, fmt.Sprintf(`// model.Open and the checkbox values in prefs are boolean signals.
groups := []menu.MenuGroup{
    {
        ID: "properties", Label: "Properties",
        ActionLabel: "Reset", OnAction: resetViewPrefs,
        Items: []menu.Entry{
            {ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: %q, Active: true, Children: sortSubmenu},
            {ID: "filter", Label: "Filter", Icon: icons.ListFilter(), SearchPlaceholder: "Search filters...", Children: filterSubmenu},
            {ID: "visibility", Label: "Display properties", Icon: icons.Eye(), Value: "%d", Children: eyeToggleSubmenu},
            {ID: "compact", Label: "Compact view", Icon: icons.Minimize2(), Checked: prefs.Compact, Control: menu.MenuControlSwitch},
            {ID: "hide-hib", Label: "Hide hibernated", Icon: icons.Moon(), Checked: prefs.HideHibernated, Control: menu.MenuControlSwitch},
        },
    },
    {
        ID: "actions", Label: "Actions",
        Items: []menu.Entry{
            {ID: "new-folder", Label: "New folder", Icon: icons.FolderPlus()},
        },
    },
}
menu.DropdownMenu(model.Open, groups, menu.Options{
    Label: prop.Str("View options"), Width: 264, MaxHeight: 480, OnAction: handleAction,
})`, d.SortBy.Get(), d.visiblePropCount()))
}

func (s *State) controlMenuSections() documentDetail {
	d := &s.ControlMenus.Form
	if s.Browser.ModuleStageOnly {
		d = &s.ControlMenus.Module
	}
	d.init()
	feedback := func() {
		ui.Show(textDiffers(d.LastEvent, ""), func() {
			ui.Text(d.LastEvent).Style(theme.Style(func(t *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
			})).Role(ui.RoleStatus)
		})
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: controlMenuCopy(s.locale, "UsageTitle"),
			Preview: func(_ float32) {
				renderControlMenu(d, false)
			},
			Feedback: feedback,
		}},
		BuildCode: d.source,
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
		Topic:            "menu", Guide: "menu",
		sourceFile:  "menu_control.go",
		Measure:     MeasureReading,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.controlMenuSections() },
	}
}
