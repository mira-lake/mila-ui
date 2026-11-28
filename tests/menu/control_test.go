package menu_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestControlMenuSwitchCheckboxVisibilityGroupActionAndOneShot(t *testing.T) {
	open := false
	compact := false
	showSub := true
	hideHibernated := false
	filterAgent := true
	filterAsk := true
	visStatus := true
	visAgent := false
	sortBy := "created"
	resetCount := 0
	showAllCount := 0
	actions := []string{}

	view := func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		sortCreated := sortBy == "created"
		sortUpdated := sortBy == "updated"
		groups := []menu.MenuGroup{
			{
				ID:          "props",
				Label:       "Properties",
				ActionLabel: "Reset",
				OnAction: func() {
					resetCount++
					compact = false
					showSub = true
					hideHibernated = false
					sortBy = "created"
				},
				Items: []menu.Entry{
					{
						ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: "Created", Active: sortBy != "updated",
						Children: []menu.MenuGroup{{
							ID: "sort-opts",
							Items: []menu.Entry{
								{ID: "sort-updated", Label: "Last updated", Icon: icons.Clock(), Selected: &sortUpdated, KeepOpen: true},
								{ID: "sort-created", Label: "Recently created", Icon: icons.Clock(), Selected: &sortCreated, KeepOpen: true},
							},
						}},
					},
					{
						ID: "filter", Label: "Filter", Icon: icons.ListFilter(), SearchPlaceholder: "Search filters...",
						Children: []menu.MenuGroup{{
							ID:    "filter-fields",
							Label: "Filters",
							Items: []menu.Entry{
								{
									ID: "filter-type", Label: "Session type", Icon: icons.MessageSquare(),
									Children: []menu.MenuGroup{{
										ID:    "type-opts",
										Label: "Session type",
										Items: []menu.Entry{
											{ID: "type-agent", Label: "Agent", Checked: &filterAgent, Control: menu.MenuControlCheckbox},
											{ID: "type-ask", Label: "Ask", Checked: &filterAsk, Control: menu.MenuControlCheckbox},
										},
									}},
								},
								{ID: "filter-status", Label: "Status", Icon: icons.CircleDot(), Children: []menu.MenuGroup{{
									ID:    "status-opts",
									Items: []menu.Entry{{ID: "st-run", Label: "Running", Checked: &filterAgent, Control: menu.MenuControlCheckbox}},
								}}},
							},
						}},
					},
					{
						ID: "visibility", Label: "Display properties", Icon: icons.Eye(), Value: "1", Active: !visAgent,
						Children: []menu.MenuGroup{{
							ID:          "vis-group",
							Label:       "Properties",
							ActionLabel: "Show all",
							OnAction: func() {
								showAllCount++
								visStatus, visAgent = true, true
							},
							Items: []menu.Entry{
								{ID: "vis-status", Label: "Status", Icon: icons.CircleDot(), Checked: &visStatus, Control: menu.MenuControlVisibility},
								{ID: "vis-agent", Label: "Agent", Icon: icons.Network(), Checked: &visAgent, Control: menu.MenuControlVisibility},
							},
						}},
					},
					{ID: "compact", Label: "Compact view", Icon: icons.Minimize2(), Checked: &compact, Control: menu.MenuControlSwitch},
					{ID: "sub", Label: "Show subtasks", Icon: icons.GitBranch(), Checked: &showSub, Control: menu.MenuControlSwitch},
					{ID: "hide-hib", Label: "Hide hibernated", Icon: icons.Moon(), Checked: &hideHibernated, Control: menu.MenuControlSwitch},
				},
			},
			{
				ID:    "ops",
				Label: "Actions",
				Items: []menu.Entry{
					{ID: "new-folder", Label: "New folder", Icon: icons.FolderPlus()},
				},
			},
		}
		ui.Column(c).Fill().Padding(20).Children(func() {
			c.Key("control-menu")
			menu.DropdownMenu(c, &open, groups, menu.Options{
				Label: "View options", Width: 264, MaxHeight: 480,
				OnAction: func(id string) {
					actions = append(actions, id)
					switch id {
					case "sort-updated":
						sortBy = "updated"
					case "sort-created":
						sortBy = "created"
					}
				},
			})
		})
	}

	tt := ui.NewTesterWith(view, 900, 620, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")

	// Open menu and toggle inline switches without closing the menu.
	menuClick(t, tt, "View options")
	if !open {
		t.Fatal("menu did not open")
	}
	menuClick(t, tt, "Compact view")
	menuClick(t, tt, "Hide hibernated")
	if !open || !compact || !hideHibernated {
		t.Fatalf("inline switches did not toggle while keeping menu open: open=%v compact=%v hideHib=%v", open, compact, hideHibernated)
	}

	// Group header Reset action fires and keeps menu open.
	menuClick(t, tt, "Reset")
	if !open || resetCount != 1 || compact || hideHibernated {
		t.Fatalf("group header Reset failed or closed menu: open=%v count=%d compact=%v", open, resetCount, compact)
	}

	// Visibility submenu: hover/open Display properties, toggle eye row without closing, then click Show all.
	visRow := menuAccess(t, tt, ui.RoleMenuItem, "Display properties")
	tt.Move(visRow.Bounds.X+visRow.Bounds.W/2, visRow.Bounds.Y+visRow.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	menuClick(t, tt, "Status")
	if !open || visStatus {
		t.Fatalf("visibility eye row did not toggle while keeping menu open: open=%v visStatus=%v", open, visStatus)
	}
	menuClick(t, tt, "Show all")
	if !open || showAllCount != 1 || !visStatus || !visAgent {
		t.Fatalf("Show all header action failed: open=%v count=%d status=%v agent=%v", open, showAllCount, visStatus, visAgent)
	}

	// 3-level Filter submenu with live search and multi-select checkboxes.
	filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter")
	tt.Move(filterRow.Bounds.X+filterRow.Bounds.W/2, filterRow.Bounds.Y+filterRow.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Session type") || !tt.HasText("Status") {
		t.Fatal("Filter submenu did not open with searchable items")
	}
	// Hover Session type -> 3rd-level checkbox submenu.
	typeRow := menuAccess(t, tt, ui.RoleMenuItem, "Session type")
	tt.Move(typeRow.Bounds.X+typeRow.Bounds.W/2, typeRow.Bounds.Y+typeRow.Bounds.H/2)
	tt.Advance(250 * time.Millisecond)
	menuClick(t, tt, "Ask")
	if !open || filterAsk || !filterAgent {
		t.Fatalf("3rd-level checkbox did not toggle independently while keeping menu open: open=%v ask=%v agent=%v", open, filterAsk, filterAgent)
	}

	// One-shot action closes the menu immediately.
	menuClick(t, tt, "New folder")
	if open {
		t.Fatal("one-shot action did not close the control menu")
	}
	if len(actions) == 0 || actions[len(actions)-1] != "new-folder" {
		t.Fatalf("one-shot action not recorded: %v", actions)
	}
}

func TestControlMenuActiveAndVisibilityAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			open := true
			swOn, swOff := true, false
			visOn, visOff := true, false
			cbOn, cbOff := true, false
			render := func(active bool) []byte {
				tt := ui.NewTesterWith(func(c *ui.Context) {
					c.SetTheme(app.Theme)
					groups := []menu.MenuGroup{{
						ID: "g", Label: "Properties", ActionLabel: "Reset", OnAction: func() {},
						Items: []menu.Entry{
							{ID: "sort", Label: "Sort", Icon: icons.ArrowUpDown(), Value: "Created", Active: active},
							{ID: "sw-on", Label: "Switch on", Icon: icons.GitBranch(), Checked: &swOn, Control: menu.MenuControlSwitch},
							{ID: "sw-off", Label: "Switch off", Icon: icons.Moon(), Checked: &swOff, Control: menu.MenuControlSwitch},
							{ID: "vis-on", Label: "Visible prop", Icon: icons.Eye(), Checked: &visOn, Control: menu.MenuControlVisibility},
							{ID: "vis-off", Label: "Hidden prop", Icon: icons.Eye(), Checked: &visOff, Control: menu.MenuControlVisibility},
							{ID: "cb-on", Label: "Checked", Checked: &cbOn, Control: menu.MenuControlCheckbox},
							{ID: "cb-off", Label: "Unchecked", Checked: &cbOff, Control: menu.MenuControlCheckbox},
						},
					}}
					ui.Box(c).Fill().Padding(16).Children(func() {
						menu.DropdownMenu(c, &open, groups, menu.Options{Label: "Options", Width: 264, Appearance: app, OnAction: func(string) {}})
					})
				}, 360, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
				tt.SetLocale("en")
				return append([]byte(nil), tt.Image().Pix...)
			}
			resting := render(false)
			active := render(true)
			if bytes.Equal(resting, active) {
				t.Fatalf("%s: Active=true entry rendered identically to resting entry", mode)
			}
		})
	}
}
