package menu_test

import (
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDropdownMenuDeferredActivationValidatesLiveEntries(t *testing.T) {
	for _, trigger := range []string{"click", "enter"} {
		for _, mutation := range []string{"swap", "delete", "disable", "to-submenu"} {
			t.Run(trigger+"/"+mutation, func(t *testing.T) {
				open := ui.NewSignal(false)
				alphaChecked, betaChecked := ui.NewSignal(false), ui.NewSignal(false)
				var actions []string
				groups := []menu.MenuGroup{{
					ID: "ops",
					Items: []menu.Entry{
						{ID: "alpha", Label: "Alpha", Checked: alphaChecked, KeepOpen: true},
						{ID: "beta", Label: "Beta", Checked: betaChecked, KeepOpen: true},
					},
				}}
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
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
						menu.DropdownMenu(open, groups, menu.Options{
							Label:    prop.Str("Actions"),
							OnAction: func(id string) { actions = append(actions, id) },
						})
					})
				}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
				tt := h.Tester

				menuClick(t, tt, "Actions")
				row := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Alpha").Bounds
				pt := ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2}

				if trigger == "click" {
					tt.Press(pt, 0)
					mutate()
					tt.Release(pt)
				} else {
					tt.Key(0, ui.KeyHome)
					mutate()
					tt.Key(0, ui.KeyEnter)
				}

				switch mutation {
				case "swap":
					if !alphaChecked.Peek() || betaChecked.Peek() || !slices.Equal(actions, []string{"alpha"}) {
						t.Fatalf("swap activated wrong entry: alpha=%v beta=%v actions=%v", alphaChecked.Peek(), betaChecked.Peek(), actions)
					}
				case "delete", "disable", "to-submenu":
					if alphaChecked.Peek() || betaChecked.Peek() || len(actions) != 0 {
						t.Fatalf("%s invoked stale entry: alpha=%v beta=%v actions=%v", mutation, alphaChecked.Peek(), betaChecked.Peek(), actions)
					}
				}
			})
		}
	}
}

func TestDropdownMenuDuplicateAndEmptyIDsStayDistinct(t *testing.T) {
	open := ui.NewSignal(false)
	c1, c2, c3, c4 := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(false)
	var calls []string
	groups := []menu.MenuGroup{{
		ID: "",
		Items: []menu.Entry{
			{ID: "", Label: "Blank One", Checked: c1, KeepOpen: true},
			{ID: "", Label: "Blank Two", Checked: c2, KeepOpen: true},
			{ID: "dup", Label: "Dup One", Checked: c3, KeepOpen: true},
			{ID: "dup", Label: "Dup Two", Checked: c4, KeepOpen: true},
		},
	}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{
				Label:    prop.Str("Items"),
				OnAction: func(id string) { calls = append(calls, id) },
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester

	menuClick(t, tt, "Items")
	menuClick(t, tt, "Blank Two")
	menuClick(t, tt, "Dup Two")
	if c1.Peek() || !c2.Peek() || c3.Peek() || !c4.Peek() {
		t.Fatalf("duplicate/empty ID clicks hit wrong occurrences: c1=%v c2=%v c3=%v c4=%v", c1.Peek(), c2.Peek(), c3.Peek(), c4.Peek())
	}
	if !slices.Equal(calls, []string{"", "dup"}) {
		t.Fatalf("calls = %v, want [\"\" \"dup\"]", calls)
	}
}

func TestDropdownMenuPromotedSearchLeafValidatesLiveAncestors(t *testing.T) {
	for _, mutation := range []string{"swap-leaf", "disable-ancestor", "disable-leaf"} {
		t.Run(mutation, func(t *testing.T) {
			open := ui.NewSignal(true)
			coreFlag, extraFlag := ui.NewSignal(true), ui.NewSignal(true)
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
									{ID: "ws-core", Label: "core-sdk", Checked: coreFlag, Control: menu.ControlCheckbox},
									{ID: "ws-extra", Label: "core-extra", Checked: extraFlag, Control: menu.ControlCheckbox},
								},
							}},
						}},
					}},
				}},
			}}
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					menu.DropdownMenu(open, groups, menu.Options{
						Label:    prop.Str("Options"),
						Width:    260,
						OnAction: func(id string) { actions = append(actions, id) },
					})
				})
			}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()

			filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter").Bounds
			tt.MoveTo(ui.Point{X: filterRow.X + filterRow.W/2, Y: filterRow.Y + filterRow.H/2})
			tt.Advance(250 * time.Millisecond)
			tt.Type("core")

			coreRow := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "core-sdk").Bounds
			pt := ui.Point{X: coreRow.X + coreRow.W/2, Y: coreRow.Y + coreRow.H/2}
			tt.Press(pt, 0)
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
			tt.Release(pt)

			if mutation == "swap-leaf" {
				if coreFlag.Peek() || !extraFlag.Peek() || !slices.Equal(actions, []string{"ws-core"}) {
					t.Fatalf("swap-leaf mutated wrong checkbox: core=%v extra=%v actions=%v", coreFlag.Peek(), extraFlag.Peek(), actions)
				}
			} else {
				if !coreFlag.Peek() || !extraFlag.Peek() || len(actions) != 0 {
					t.Fatalf("%s allowed stale promoted leaf toggle: core=%v extra=%v actions=%v", mutation, coreFlag.Peek(), extraFlag.Peek(), actions)
				}
			}
		})
	}
}

func TestDropdownMenuGroupHeaderAndFooterValidateLiveState(t *testing.T) {
	open := ui.NewSignal(false)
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
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
			menu.DropdownMenu(open, groups, menu.Options{
				Label:    prop.Str("Options"),
				Width:    260,
				Footer:   func() []menu.MenuFooterAction { return footer },
				OnAction: func(id string) { footerCalls = append(footerCalls, id) },
			})
		})
	}, testkit.WithSize(420, 320), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt := h.Tester

	menuClick(t, tt, "Options")
	reset := menuAccess(t, tt, ui.RoleMenuItem, "Reset").Bounds
	resetPt := ui.Point{X: reset.X + reset.W/2, Y: reset.Y + reset.H/2}
	tt.Press(resetPt, 0)
	groups[0].ActionLabel = "Show all"
	tt.Release(resetPt)
	if groupCalls != 0 {
		t.Fatal("renamed command received old press")
	}
	groups[0].ActionLabel = "Reset"
	tt.Press(resetPt, 0)
	groups[0].OnAction = nil
	tt.Release(resetPt)
	if groupCalls != 0 {
		t.Fatalf("cleared group header action still fired (%d times)", groupCalls)
	}

	first := menuAccess(t, tt, ui.RoleMenuItem, "First").Bounds
	firstPt := ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}
	tt.Press(firstPt, 0)
	footer[0].Disabled = true
	tt.Release(firstPt)
	if len(footerCalls) != 0 {
		t.Fatalf("disabled footer action still fired: %v", footerCalls)
	}
}

func TestDropdownMenuSubmenuLeafAndHeaderValidateLiveAncestors(t *testing.T) {
	for _, tc := range []struct {
		name     string
		target   string
		role     ui.AccessRole
		mutation string
	}{
		{"leaf/disable-parent", "Sub Leaf", ui.RoleMenuItemCheckBox, "disable-parent"},
		{"leaf/replace-parent-children", "Sub Leaf", ui.RoleMenuItemCheckBox, "replace-children"},
		{"leaf/clear-parent-children", "Sub Leaf", ui.RoleMenuItemCheckBox, "clear-children"},
		{"group-header/disable-parent", "Sub Reset", ui.RoleMenuItem, "disable-parent"},
		{"group-header/replace-parent-children", "Sub Reset", ui.RoleMenuItem, "replace-children"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(true)
			leafChecked := ui.NewSignal(false)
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
							{ID: "sub-leaf", Label: "Sub Leaf", Checked: leafChecked, Control: menu.ControlCheckbox},
						},
					}},
				}},
			}}
			h := testkit.New(t, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					menu.DropdownMenu(open, groups, menu.Options{
						Label:    prop.Str("Options"),
						Width:    240,
						OnAction: func(id string) { actions = append(actions, id) },
					})
				})
			}, testkit.WithSize(720, 420), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester
			tt.Frame()

			parentRow := menuAccess(t, tt, ui.RoleMenuItem, "Parent").Bounds
			tt.MoveTo(ui.Point{X: parentRow.X + parentRow.W/2, Y: parentRow.Y + parentRow.H/2})
			tt.Advance(250 * time.Millisecond)

			targetBounds := menuAccess(t, tt, tc.role, tc.target).Bounds
			pt := ui.Point{X: targetBounds.X + targetBounds.W/2, Y: targetBounds.Y + targetBounds.H/2}
			tt.Press(pt, 0)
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
			tt.Release(pt)

			if leafChecked.Peek() || headerCalls != 0 || len(actions) != 0 {
				t.Fatalf("%s bypassed parent validation: leafChecked=%v headerCalls=%d actions=%v", tc.name, leafChecked.Peek(), headerCalls, actions)
			}
		})
	}
}

func TestSubmenuSearchGrandchildValidatesIntermediateAncestors(t *testing.T) {
	for _, mutation := range []string{
		"none",
		"disable-root-filter",
		"disable-cloud",
		"disable-region",
		"clear-region-children",
		"replace-region-children",
	} {
		t.Run(mutation, func(t *testing.T) {
			open := ui.NewSignal(false)
			regionChecked := ui.NewSignal(false)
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
											{ID: "us-west-2", Label: "us-west-2", Checked: regionChecked, Control: menu.ControlCheckbox},
										},
									}},
								}},
							}},
						}},
					}},
				}},
			}}

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
					menu.DropdownMenu(open, children, menu.Options{
						Label:    prop.Str("View"),
						Width:    260,
						OnAction: func(id string) { actions = append(actions, id) },
					})
				})
			}, testkit.WithSize(720, 480), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester

			menuClick(t, tt, "View")
			filterRow := menuAccess(t, tt, ui.RoleMenuItem, "Filter").Bounds
			tt.MoveTo(ui.Point{X: filterRow.X + filterRow.W/2, Y: filterRow.Y + filterRow.H/2})
			tt.Advance(250 * time.Millisecond)
			tt.Type("us-west")

			leafBounds := menuAccess(t, tt, ui.RoleMenuItemCheckBox, "us-west-2").Bounds
			pt := ui.Point{X: leafBounds.X + leafBounds.W/2, Y: leafBounds.Y + leafBounds.H/2}
			tt.Press(pt, 0)
			if mutation != "none" {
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
			tt.Release(pt)

			if mutation == "none" {
				if !regionChecked.Peek() || !slices.Equal(actions, []string{"us-west-2"}) {
					t.Fatalf("unmutated projected grandchild did not dispatch: checked=%v actions=%v", regionChecked.Peek(), actions)
				}
			} else if regionChecked.Peek() || len(actions) != 0 {
				t.Fatalf("%s bypassed intermediate ancestor check on projected grandchild: checked=%v actions=%v", mutation, regionChecked.Peek(), actions)
			}
		})
	}
}

func TestActionMenuDeferredClickAndHoldValidateLiveActions(t *testing.T) {
	for _, mutation := range []string{"swap", "delete", "disable", "nil-callback", "to-hold", "remove-confirm", "out-of-section"} {
		t.Run("click/"+mutation, func(t *testing.T) {
			var state menu.ActionMenuState
			var calls []string
			actions := []menu.ActionItem{
				{ID: "rename", Label: "Rename", Section: 0, OnInvoke: func(obj string) { calls = append(calls, "rename:"+obj) }},
				{ID: "pin", Label: "Pin", Section: 0, OnInvoke: func(obj string) { calls = append(calls, "pin:"+obj) }},
			}
			if mutation == "remove-confirm" {
				actions[0].ConfirmLabel = "Confirm rename"
			}
			h := testkit.New(t, func() {
				menu.ActionMenu(&state, menu.ActionMenuOptions{
					ObjectID:     prop.Str("row-7"),
					TriggerLabel: prop.Str("Actions"),
					Actions:      func() []menu.ActionItem { return actions },
				}, ui.Element{})
			}, testkit.WithSize(420, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			tt := h.Tester

			menuClick(t, tt, "Actions")
			row := menuAccess(t, tt, ui.RoleMenuItem, "Rename").Bounds
			pt := ui.Point{X: row.X + row.W/2, Y: row.Y + row.H/2}
			tt.Press(pt, 0)
			switch mutation {
			case "swap":
				actions[0], actions[1] = actions[1], actions[0]
			case "delete":
				actions[0] = menu.ActionItem{ID: "other", Label: "Other", Section: 0, OnInvoke: func(obj string) { calls = append(calls, "other:"+obj) }}
			case "disable":
				actions[0].Disabled = true
			case "nil-callback":
				actions[0].OnInvoke = nil
			case "remove-confirm":
				actions[0].ConfirmLabel = ""
			case "to-hold":
				actions[0].HoldDuration = time.Second
			case "out-of-section":
				actions[0].Section = 4
			}
			tt.Release(pt)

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
		actions := ui.NewSignalFunc([]menu.ActionItem{
			{ID: "purge", Label: "Purge", Danger: true, HoldDuration: 500 * time.Millisecond, OnInvoke: func(obj string) { calls = append(calls, "purge:"+obj) }},
			{ID: "keep", Label: "Keep", HoldDuration: 500 * time.Millisecond, OnInvoke: func(obj string) { calls = append(calls, "keep:"+obj) }},
		}, nil)
		h := testkit.New(t, func() {
			menu.ActionMenu(&state, menu.ActionMenuOptions{
				ObjectID:     prop.Str("row-9"),
				TriggerLabel: prop.Str("Actions"),
				Actions:      actions.Get,
			}, ui.Element{})
		}, testkit.WithSize(420, 300), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt := h.Tester

		menuClick(t, tt, "Actions")
		tt.Key(0, ui.KeyHome)
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(250 * time.Millisecond)
		// Swap items mid-hold: stable key keeps gesture attached to "purge", not index 0.
		swapped := slices.Clone(actions.Peek())
		swapped[0], swapped[1] = swapped[1], swapped[0]
		actions.Set(swapped)
		tt.Advance(300 * time.Millisecond)
		tt.KeyRelease(0, ui.KeySpace)
		if !slices.Equal(calls, []string{"purge:row-9"}) {
			t.Fatalf("mid-hold swap invoked wrong action: %v", calls)
		}

		// Reopen and disable before hold matures: must not invoke.
		calls = nil
		menuClick(t, tt, "Actions")
		tt.Key(0, ui.KeyHome) // highlights "keep" now at index 0
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(250 * time.Millisecond)
		dis := slices.Clone(actions.Peek())
		dis[0].Disabled = true
		actions.Set(dis)
		tt.Advance(350 * time.Millisecond)
		tt.KeyRelease(0, ui.KeySpace)
		if len(calls) != 0 {
			t.Fatalf("disabled hold item still fired: %v", calls)
		}
	})
}

func TestDropdownMenuGroupMoveKeepsFocusedEntry(t *testing.T) {
	open := ui.NewSignal(false)
	groups := []menu.MenuGroup{
		{ID: "first", Label: "Primary", Items: []menu.Entry{{ID: "same", Label: "Copy"}}},
		{ID: "second", Items: []menu.Entry{{ID: "other", Label: "Copy"}}},
	}
	source := ui.NewSignalFunc(groups, nil)
	var called string
	tt := testkit.New(t, func() {
		menu.DropdownMenu(open, source, menu.Options{
			Label: prop.Str("Actions"), OnAction: func(id string) { called = id },
		})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true)).Tester

	menuClick(t, tt, "Actions")
	tt.Key(0, ui.KeyHome)
	menuAccess(t, tt, ui.RoleGroup, "Primary")
	groups[0], groups[1] = groups[1], groups[0]
	groups[1].Items[0].Label = "Copy link"
	groups[1].Label = ""
	source.Set(groups)
	tt.Frame()
	if !tt.Focused("Copy link") {
		t.Fatal("focus lost when the group moved")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Primary"); ok {
		t.Fatal("cleared group name still exposed")
	}
	tt.Key(0, ui.KeyEnter)
	if called != "same" {
		t.Fatalf("Enter invoked %q after group move", called)
	}
}

func TestDropdownMenuRoleChangesAndReadOnlyBinding(t *testing.T) {
	open := ui.NewSignal(true)
	value := ui.NewSignal(true)
	readOnly := ui.NewMemo(value.Get)
	entry := menu.Entry{ID: "\x002:dup", Label: "Choice", Selected: value, KeepOpen: true}
	groups := []menu.MenuGroup{{Items: []menu.Entry{entry}}}
	source := ui.NewSignalFunc(groups, nil)
	tt := testkit.New(t, func() {
		menu.DropdownMenu(open, source, menu.Options{Label: prop.Str("Actions")})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	if r := menuAccess(t, tt, ui.RoleMenuItemRadio, "Choice"); !r.Checked || !r.Disabled {
		t.Fatal("expected selected, disabled radio without a handler")
	}
	update := func(checked ui.Reader[bool], disabled bool) ui.AccessInfo {
		groups[0].Items[0].Checked = checked
		groups[0].Items[0].Disabled = disabled
		source.Set(groups)
		tt.Frame()
		return menuAccess(t, tt, ui.RoleMenuItemCheckBox, "Choice")
	}
	if r := update(readOnly, false); !r.Checked || !r.Disabled {
		t.Fatal("read-only checkbox became writable")
	}
	if r := update(value, false); !r.Checked || r.Disabled {
		t.Fatal("writable binding did not enable the same checkbox")
	}
	menuClick(t, tt, "Choice")
	if r := update(value, true); r.Checked || !r.Disabled || value.Peek() {
		t.Fatal("disabled checkbox did not retain the toggled value")
	}
}

func TestDropdownMenuFooterOccurrenceUpdates(t *testing.T) {
	actions := []menu.MenuFooterAction{
		{ID: "dup", Label: "First", Disabled: true},
		{ID: "dup", Label: "Second"},
		{ID: "\x002:dup", Label: "Third"},
	}
	source := ui.NewSignalFunc(actions, nil)
	var calls []string
	tt := testkit.New(t, func() {
		menu.DropdownMenu(ui.NewSignal(true), []menu.MenuGroup{{Items: []menu.Entry{{ID: "body", Label: "Body"}}}}, menu.Options{
			Label: prop.Str("Actions"), Footer: source.Get,
			OnAction: func(id string) { calls = append(calls, id) },
		})
	}, testkit.WithSize(500, 400), testkit.WithReduceMotion(true)).Tester
	tt.Frame()
	menuAccess(t, tt, ui.RoleMenuItem, "Second")
	actions[1].Label, actions[1].Disabled = "Updated", true
	source.Set(actions)
	tt.Frame()
	if !menuAccess(t, tt, ui.RoleMenuItem, "Updated").Disabled {
		t.Fatal("second occurrence remained enabled")
	}
	menuClick(t, tt, "Third")
	if !slices.Equal(calls, []string{"\x002:dup"}) {
		t.Fatalf("footer calls = %q", calls)
	}
}
