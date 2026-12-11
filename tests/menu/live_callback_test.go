package menu_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestDropdownMenuDeferredActivationValidatesLiveEntries(t *testing.T) {
	for _, trigger := range []string{"click", "enter"} {
		for _, mutation := range []string{"swap", "delete", "disable", "to-submenu"} {
			t.Run(trigger+"/"+mutation, func(t *testing.T) {
				open := false
				alphaChecked, betaChecked := false, false
				var actions []string
				groups := []menu.MenuGroup{{
					ID: "ops",
					Items: []menu.Entry{
						{ID: "alpha", Label: "Alpha", Checked: &alphaChecked, KeepOpen: true},
						{ID: "beta", Label: "Beta", Checked: &betaChecked, KeepOpen: true},
					},
				}}
				mutateNow := false
				mutate := func() {
					switch mutation {
					case "swap":
						groups[0].Items[0], groups[0].Items[1] = groups[0].Items[1], groups[0].Items[0]
					case "delete":
						groups[0].Items[0] = menu.Entry{ID: "gamma", Label: "Gamma"}
					case "disable":
						groups[0].Items[0].Disabled = true
					case "to-submenu":
						groups[0].Items[0].Children = []menu.MenuGroup{{ID: "sub", Items: []menu.Entry{{ID: "leaf", Label: "Leaf"}}}}
					}
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(false))
					ui.Column(c).Fill().Padding(20).Children(func() {
						menu.DropdownMenu(c, &open, groups, menu.Options{
							Label:        "Actions",
							ReduceMotion: true,
							OnAction:     func(id string) { actions = append(actions, id) },
						})
					})
					if mutateNow {
						mutateNow = false
						mutate()
					}
				}, 420, 320)

				menuClick(t, tt, "Actions")
				row := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Alpha").Bounds
				x, y := row.X+row.W/2, row.Y+row.H/2

				if trigger == "click" {
					tt.Press(x, y)
					mutateNow = true
					tt.Release(x, y)
				} else {
					tt.Key(0, ui.KeyHome)
					mutateNow = true
					tt.Key(0, ui.KeyEnter)
				}

				switch mutation {
				case "swap":
					if !alphaChecked || betaChecked || !slices.Equal(actions, []string{"alpha"}) {
						t.Fatalf("swap activated wrong entry: alpha=%v beta=%v actions=%v", alphaChecked, betaChecked, actions)
					}
				case "delete", "disable", "to-submenu":
					if alphaChecked || betaChecked || len(actions) != 0 {
						t.Fatalf("%s invoked stale entry: alpha=%v beta=%v actions=%v", mutation, alphaChecked, betaChecked, actions)
					}
				}
			})
		}
	}
}

func TestDropdownMenuDuplicateAndEmptyIDsStayDistinct(t *testing.T) {
	open := false
	c1, c2, c3, c4 := false, false, false, false
	var calls []string
	groups := []menu.MenuGroup{{
		ID: "",
		Items: []menu.Entry{
			{ID: "", Label: "Blank One", Checked: &c1, KeepOpen: true},
			{ID: "", Label: "Blank Two", Checked: &c2, KeepOpen: true},
			{ID: "dup", Label: "Dup One", Checked: &c3, KeepOpen: true},
			{ID: "dup", Label: "Dup Two", Checked: &c4, KeepOpen: true},
		},
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			menu.DropdownMenu(c, &open, groups, menu.Options{
				Label:        "Items",
				ReduceMotion: true,
				OnAction:     func(id string) { calls = append(calls, id) },
			})
		})
	}, 420, 320)

	menuClick(t, tt, "Items")
	menuClick(t, tt, "Blank Two")
	menuClick(t, tt, "Dup Two")
	if c1 || !c2 || c3 || !c4 {
		t.Fatalf("duplicate/empty ID clicks hit wrong occurrences: c1=%v c2=%v c3=%v c4=%v", c1, c2, c3, c4)
	}
	if !slices.Equal(calls, []string{"", "dup"}) {
		t.Fatalf("calls = %v, want [\"\" \"dup\"]", calls)
	}
}

func TestDropdownMenuPromotedSearchLeafValidatesLiveAncestors(t *testing.T) {
	for _, mutation := range []string{"swap-leaf", "disable-ancestor", "disable-leaf"} {
		t.Run(mutation, func(t *testing.T) {
			open := true
			coreFlag, extraFlag := true, true
			var actions []string
			groups := []menu.MenuGroup{{
				ID: "root",
				Items: []menu.Entry{{
					ID:                "filter",
					Label:             "Filter",
					SearchPlaceholder: "Search...",
					Children: []menu.MenuGroup{{
						ID: "facets",
						Items: []menu.Entry{{
							ID:    "ws",
							Label: "Workspace",
							Children: []menu.MenuGroup{{
								ID: "ws-opts",
								Items: []menu.Entry{
									{ID: "ws-core", Label: "core-sdk", Checked: &coreFlag, Control: menu.MenuControlCheckbox},
									{ID: "ws-extra", Label: "core-extra", Checked: &extraFlag, Control: menu.MenuControlCheckbox},
								},
							}},
						}},
					}},
				}},
			}}
			mutateNow := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Box(c).Fill().Padding(16).Children(func() {
					menu.DropdownMenu(c, &open, groups, menu.Options{
						Label:        "Options",
						Width:        260,
						ReduceMotion: true,
						OnAction:     func(id string) { actions = append(actions, id) },
					})
				})
				if mutateNow {
					mutateNow = false
					ws := &groups[0].Items[0].Children[0].Items[0]
					switch mutation {
					case "swap-leaf":
						items := ws.Children[0].Items
						items[0], items[1] = items[1], items[0]
					case "disable-ancestor":
						ws.Disabled = true
					case "disable-leaf":
						ws.Children[0].Items[0].Disabled = true
					}
				}
			}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()

			filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter").Bounds
			tt.Move(filterRow.X+filterRow.W/2, filterRow.Y+filterRow.H/2)
			tt.Advance(250 * time.Millisecond)
			tt.Type("core")

			coreRow := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "core-sdk").Bounds
			x, y := coreRow.X+coreRow.W/2, coreRow.Y+coreRow.H/2
			tt.Press(x, y)
			mutateNow = true
			tt.Release(x, y)

			if mutation == "swap-leaf" {
				if coreFlag || !extraFlag || !slices.Equal(actions, []string{"ws-core"}) {
					t.Fatalf("swap-leaf mutated wrong checkbox: core=%v extra=%v actions=%v", coreFlag, extraFlag, actions)
				}
			} else {
				if !coreFlag || !extraFlag || len(actions) != 0 {
					t.Fatalf("%s allowed stale promoted leaf toggle: core=%v extra=%v actions=%v", mutation, coreFlag, extraFlag, actions)
				}
			}
		})
	}
}

func TestDropdownMenuGroupHeaderAndFooterValidateLiveState(t *testing.T) {
	open := false
	groupCalls := 0
	var footerCalls []string
	groups := []menu.MenuGroup{{
		ID:          "props",
		Label:       "Properties",
		ActionLabel: "Reset",
		OnAction:    func() { groupCalls++ },
		Items:       []menu.Entry{{ID: "a", Label: "Alpha"}},
	}}
	footer := []menu.MenuFooterAction{
		{ID: "first", Label: "First"},
		{ID: "second", Label: "Second"},
	}
	mutateGroup, mutateFooter := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Box(c).Fill().Padding(16).Children(func() {
			menu.DropdownMenu(c, &open, groups, menu.Options{
				Label:        "Options",
				Width:        260,
				ReduceMotion: true,
				Footer:       footer,
				OnAction:     func(id string) { footerCalls = append(footerCalls, id) },
			})
		})
		if mutateGroup {
			mutateGroup = false
			groups[0].OnAction = nil
		}
		if mutateFooter {
			mutateFooter = false
			footer[0].Disabled = true
		}
	}, 420, 320)

	menuClick(t, tt, "Options")
	reset := menuAccess(t, tt, ui.RoleMenuItem, "Reset").Bounds
	tt.Press(reset.X+reset.W/2, reset.Y+reset.H/2)
	mutateGroup = true
	tt.Release(reset.X+reset.W/2, reset.Y+reset.H/2)
	if groupCalls != 0 {
		t.Fatalf("cleared group header action still fired (%d times)", groupCalls)
	}

	first := menuAccess(t, tt, ui.RoleMenuItem, "First").Bounds
	tt.Press(first.X+first.W/2, first.Y+first.H/2)
	mutateFooter = true
	tt.Release(first.X+first.W/2, first.Y+first.H/2)
	if len(footerCalls) != 0 {
		t.Fatalf("disabled footer action still fired: %v", footerCalls)
	}
}

func TestDropdownMenuSubmenuLeafAndHeaderValidateLiveAncestors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		target   string
		role     ui.Role
		mutation string
	}{
		{"leaf/disable-parent", "Sub Leaf", ui.RoleMenuItemCheckBox, "disable-parent"},
		{"leaf/replace-parent-children", "Sub Leaf", ui.RoleMenuItemCheckBox, "replace-children"},
		{"leaf/clear-parent-children", "Sub Leaf", ui.RoleMenuItemCheckBox, "clear-children"},
		{"group-header/disable-parent", "Sub Reset", ui.RoleMenuItem, "disable-parent"},
		{"group-header/replace-parent-children", "Sub Reset", ui.RoleMenuItem, "replace-children"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := true
			leafChecked := false
			headerCalls := 0
			var actions []string
			groups := []menu.MenuGroup{{
				ID: "root",
				Items: []menu.Entry{{
					ID:    "parent",
					Label: "Parent",
					Children: []menu.MenuGroup{{
						ID:          "sub-group",
						Label:       "Sub Group",
						ActionLabel: "Sub Reset",
						OnAction:    func() { headerCalls++ },
						Items: []menu.Entry{
							{ID: "sub-leaf", Label: "Sub Leaf", Checked: &leafChecked, Control: menu.MenuControlCheckbox},
						},
					}},
				}},
			}}
			mutateNow := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Box(c).Fill().Padding(16).Children(func() {
					menu.DropdownMenu(c, &open, groups, menu.Options{
						Label:        "Options",
						Width:        240,
						ReduceMotion: true,
						OnAction:     func(id string) { actions = append(actions, id) },
					})
				})
				if mutateNow {
					mutateNow = false
					parent := &groups[0].Items[0]
					switch tc.mutation {
					case "disable-parent":
						parent.Disabled = true
					case "replace-children":
						// Parent keeps its ID while its Children slice is replaced.
						parent.Children = []menu.MenuGroup{{
							ID:    "replacement-group",
							Items: []menu.Entry{{ID: "replacement", Label: "Replacement"}},
						}}
					case "clear-children":
						parent.Children = nil
					}
				}
			}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			tt.Frame()

			parentRow := menuAccess(t, tt, ui.RoleMenuItem, "Parent").Bounds
			tt.Move(parentRow.X+parentRow.W/2, parentRow.Y+parentRow.H/2)
			tt.Advance(250 * time.Millisecond)

			targetBounds := menuAccess(t, tt, tc.role, tc.target).Bounds
			x, y := targetBounds.X+targetBounds.W/2, targetBounds.Y+targetBounds.H/2
			tt.Press(x, y)
			mutateNow = true
			tt.Release(x, y)

			if leafChecked || headerCalls != 0 || len(actions) != 0 {
				t.Fatalf("%s bypassed parent validation: leafChecked=%v headerCalls=%d actions=%v", tc.name, leafChecked, headerCalls, actions)
			}
		})
	}
}

func TestProjectedSubmenuSearchGrandchildValidatesIntermediateAncestors(t *testing.T) {
	for _, mutation := range []string{
		"none",
		"disable-root-filter",
		"disable-cloud",
		"disable-region",
		"clear-region-children",
		"replace-region-children",
	} {
		t.Run(mutation, func(t *testing.T) {
			regionChecked := false
			var actions []string
			children := []menu.MenuGroup{{
				ID: "root",
				Items: []menu.Entry{{
					ID:                "filter",
					Label:             "Filter",
					SearchPlaceholder: "Search...",
					Children: []menu.MenuGroup{{
						ID: "clouds",
						Items: []menu.Entry{{
							ID:    "cloud",
							Label: "Cloud",
							Children: []menu.MenuGroup{{
								ID: "regions",
								Items: []menu.Entry{{
									ID:    "region",
									Label: "Region",
									Children: []menu.MenuGroup{{
										ID: "zones",
										Items: []menu.Entry{
											{ID: "us-west-2", Label: "us-west-2", Checked: &regionChecked, Control: menu.MenuControlCheckbox},
										},
									}},
								}},
							}},
						}},
					}},
				}},
			}}
			mutateNow := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(16).Children(func() {
					toolbar.Toolbar(c, nil, []toolbar.Group{{
						Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}},
					}}, toolbar.Options{
						Width:        260,
						ReduceMotion: true,
						OnAction:     func(id string) { actions = append(actions, id) },
					})
				})
				if mutateNow {
					mutateNow = false
					filter := &children[0].Items[0]
					cloud := &filter.Children[0].Items[0]
					region := &cloud.Children[0].Items[0]
					switch mutation {
					case "disable-root-filter":
						filter.Disabled = true
					case "disable-cloud":
						cloud.Disabled = true
					case "disable-region":
						region.Disabled = true
					case "clear-region-children":
						region.Children = nil
					case "replace-region-children":
						region.Children = []menu.MenuGroup{{
							ID:    "other-zones",
							Items: []menu.Entry{{ID: "eu-north-1", Label: "eu-north-1"}},
						}}
					}
				}
			}, 720, 480, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			menuClick(t, tt, "View")
			filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter").Bounds
			tt.Move(filterRow.X+filterRow.W/2, filterRow.Y+filterRow.H/2)
			tt.Advance(250 * time.Millisecond)
			tt.Type("us-west")

			leafBounds := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "us-west-2").Bounds
			x, y := leafBounds.X+leafBounds.W/2, leafBounds.Y+leafBounds.H/2
			tt.Press(x, y)
			if mutation != "none" {
				mutateNow = true
			}
			tt.Release(x, y)

			if mutation == "none" {
				if !regionChecked || !slices.Equal(actions, []string{"us-west-2"}) {
					t.Fatalf("unmutated projected grandchild did not dispatch: checked=%v actions=%v", regionChecked, actions)
				}
			} else if regionChecked || len(actions) != 0 {
				t.Fatalf("%s bypassed intermediate ancestor check on projected grandchild: checked=%v actions=%v", mutation, regionChecked, actions)
			}
		})
	}
}

func TestActionMenuDeferredClickAndHoldValidateLiveActions(t *testing.T) {
	for _, mutation := range []string{"swap", "delete", "disable", "nil-callback", "to-hold", "out-of-section"} {
		t.Run("click/"+mutation, func(t *testing.T) {
			var state menu.ActionMenuState
			var calls []string
			actions := []menu.ActionItem{
				{ID: "rename", Label: "Rename", Section: 0, OnInvoke: func(obj string) { calls = append(calls, "rename:"+obj) }},
				{ID: "pin", Label: "Pin", Section: 0, OnInvoke: func(obj string) { calls = append(calls, "pin:"+obj) }},
			}
			mutateNow := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				menu.ActionMenu(c, &state, menu.ActionMenuOptions{
					ObjectID:     "row-7",
					TriggerLabel: "Actions",
					ReduceMotion: true,
					Actions:      actions,
				}, ui.Element{})
				if mutateNow {
					mutateNow = false
					switch mutation {
					case "swap":
						actions[0], actions[1] = actions[1], actions[0]
					case "delete":
						actions[0] = menu.ActionItem{ID: "other", Label: "Other", Section: 0, OnInvoke: func(obj string) { calls = append(calls, "other:"+obj) }}
					case "disable":
						actions[0].Disabled = true
					case "nil-callback":
						actions[0].OnInvoke = nil
					case "to-hold":
						actions[0].HoldDuration = time.Second
					case "out-of-section":
						actions[0].Section = 4
					}
				}
			}, 420, 300)

			menuClick(t, tt, "Actions")
			row := menuAccess(t, tt, ui.RoleMenuItem, "Rename").Bounds
			x, y := row.X+row.W/2, row.Y+row.H/2
			tt.Press(x, y)
			mutateNow = true
			tt.Release(x, y)

			if mutation == "swap" {
				if !slices.Equal(calls, []string{"rename:row-7"}) {
					t.Fatalf("swap invoked wrong action: %v", calls)
				}
			} else if len(calls) != 0 {
				t.Fatalf("%s invoked stale action: %v", mutation, calls)
			}
		})
	}

	t.Run("hold/swap-preserves-identity-and-disable-blocks", func(t *testing.T) {
		var state menu.ActionMenuState
		var calls []string
		actions := []menu.ActionItem{
			{ID: "purge", Label: "Purge", Danger: true, HoldDuration: 500 * time.Millisecond, OnInvoke: func(obj string) { calls = append(calls, "purge:"+obj) }},
			{ID: "keep", Label: "Keep", HoldDuration: 500 * time.Millisecond, OnInvoke: func(obj string) { calls = append(calls, "keep:"+obj) }},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			menu.ActionMenu(c, &state, menu.ActionMenuOptions{
				ObjectID:     "row-9",
				TriggerLabel: "Actions",
				ReduceMotion: true,
				Actions:      actions,
			}, ui.Element{})
		}, 420, 300)

		menuClick(t, tt, "Actions")
		tt.Key(0, ui.KeyHome)
		tt.KeyDown(ui.KeySpace)
		tt.Advance(250 * time.Millisecond)
		// Swap items mid-hold: stable key keeps gesture attached to "purge", not index 0.
		actions[0], actions[1] = actions[1], actions[0]
		tt.Advance(300 * time.Millisecond)
		tt.KeyUp(ui.KeySpace)
		if !slices.Equal(calls, []string{"purge:row-9"}) {
			t.Fatalf("mid-hold swap invoked wrong action: %v", calls)
		}

		// Reopen and disable before hold matures: must not invoke.
		calls = nil
		menuClick(t, tt, "Actions")
		tt.Key(0, ui.KeyHome) // highlights "keep" now at index 0
		tt.KeyDown(ui.KeySpace)
		tt.Advance(250 * time.Millisecond)
		actions[0].Disabled = true
		tt.Advance(350 * time.Millisecond)
		tt.KeyUp(ui.KeySpace)
		if len(calls) != 0 {
			t.Fatalf("disabled hold item still fired: %v", calls)
		}
	})
}
