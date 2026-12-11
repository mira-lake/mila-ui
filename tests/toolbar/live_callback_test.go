package toolbar_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toolbar"
)

func TestToolbarInlineSubmenuCyclicSearchTerminatesAndPreservesDAG(t *testing.T) {
	t.Run("cyclic-after-cloned-ancestor", func(t *testing.T) {
		rootFlag := false
		var actions []string

		// Child cyclic layer has ONLY plain leaves + a back-edge to itself.
		// Because root group contains a checkable sibling, the ancestor level is cloned.
		cyclicGroups := []menu.MenuGroup{{
			ID: "cycle-group",
			Items: []menu.Entry{
				{ID: "core", Label: "Core item"},
				{ID: "loop", Label: "Loop back"},
			},
		}}
		cyclicGroups[0].Items[1].Children = cyclicGroups

		children := []menu.MenuGroup{{
			ID: "root",
			Items: []menu.Entry{
				{ID: "pin", Label: "Pin root", Checked: &rootFlag, KeepOpen: true},
				{ID: "filter", Label: "Filter", SearchPlaceholder: "Search...", Children: cyclicGroups},
			},
		}}

		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				toolbar.Toolbar(c, nil, []toolbar.Group{{
					ID:    "main",
					Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}},
				}}, toolbar.Options{
					Width:        260,
					ReduceMotion: true,
					OnAction:     func(id string) { actions = append(actions, id) },
				})
			})
		}, 640, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

		mustClick(t, tt, "View")
		filterRow := mustAccess(t, tt, ui.RoleMenuItem, "Filter").Bounds
		tt.Move(filterRow.X+filterRow.W/2, filterRow.Y+filterRow.H/2)
		tt.Advance(250 * time.Millisecond)
		tt.Type("core")
		coreRow := mustAccess(t, tt, ui.RoleMenuItem, "Core item").Bounds
		tt.ClickAt(coreRow.X+coreRow.W/2, coreRow.Y+coreRow.H/2)
		if !slices.Equal(actions, []string{"core"}) {
			t.Fatalf("cyclic search activation = %v, want [core]", actions)
		}
	})

	t.Run("shared-acyclic-dag-preserves-both-entries", func(t *testing.T) {
		rootFlag := false
		var actions []string

		sharedLeafGroup := []menu.MenuGroup{{
			ID:    "shared",
			Items: []menu.Entry{{ID: "shared-cmd", Label: "Shared leaf"}},
		}}
		children := []menu.MenuGroup{{
			ID: "root",
			Items: []menu.Entry{
				{ID: "pin", Label: "Pin root", Checked: &rootFlag, KeepOpen: true},
				{
					ID:                "filter",
					Label:             "Filter",
					SearchPlaceholder: "Search...",
					Children: []menu.MenuGroup{{
						ID: "branches",
						Items: []menu.Entry{
							{ID: "alpha", Label: "Alpha", Children: sharedLeafGroup},
							{ID: "beta", Label: "Beta", Children: sharedLeafGroup},
						},
					}},
				},
			},
		}}

		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(16).Children(func() {
				toolbar.Toolbar(c, nil, []toolbar.Group{{
					ID:    "main",
					Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}},
				}}, toolbar.Options{
					Width:        260,
					ReduceMotion: true,
					OnAction:     func(id string) { actions = append(actions, id) },
				})
			})
		}, 640, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

		mustClick(t, tt, "View")
		filterRow := mustAccess(t, tt, ui.RoleMenuItem, "Filter").Bounds
		tt.Move(filterRow.X+filterRow.W/2, filterRow.Y+filterRow.H/2)
		tt.Advance(250 * time.Millisecond)
		tt.Type("shared")

		matches := 0
		var second ui.Rect
		for _, a := range tt.AccessAll() {
			if a.Role == ui.RoleMenuItem && a.Name == "Shared leaf" {
				matches++
				second = a.Bounds
			}
		}
		if matches != 2 {
			t.Fatalf("shared acyclic DAG search matches = %d, want 2", matches)
		}
		tt.ClickAt(second.X+second.W/2, second.Y+second.H/2)
		if !slices.Equal(actions, []string{"shared-cmd"}) {
			t.Fatalf("DAG second entry dispatch = %v, want [shared-cmd]", actions)
		}
	})
}

func TestToolbarInlineSubmenuClonedGroupRevalidatesLiveAncestorsAndLeaves(t *testing.T) {
	for _, tc := range []struct {
		name     string
		target   string
		role     ui.Role
		nested   bool
		mutation string
		wantID   string
		wantFlag bool
	}{
		{"check/disable", "Toggle Alpha", ui.RoleMenuItemCheckBox, false, "disable-alpha", "", false},
		{"check/clear-ptr", "Toggle Alpha", ui.RoleMenuItemCheckBox, false, "clear-checked", "", false},
		{"check/to-submenu", "Toggle Alpha", ui.RoleMenuItemCheckBox, false, "to-submenu", "", false},
		{"check/swap", "Toggle Alpha", ui.RoleMenuItemCheckBox, false, "swap-root", "alpha", true},
		{"plain-in-cloned-group/disable", "Plain Beta", ui.RoleMenuItem, false, "disable-beta", "", false},
		{"sibling-group-plain/clear-items", "Sibling Cmd", ui.RoleMenuItem, false, "clear-sibling-items", "", false},
		{"nested/disable-ancestor-in-cloned-group", "Nested Toggle", ui.RoleMenuItemCheckBox, true, "disable-parent", "", false},
		{"nested/clear-ancestor-children", "Nested Toggle", ui.RoleMenuItemCheckBox, true, "clear-parent-children", "", false},
		{"nested/state-close", "Nested Toggle", ui.RoleMenuItemCheckBox, true, "state-close", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state toolbar.State
			alphaChecked, nestedChecked := false, false
			var actions []string
			children := []menu.MenuGroup{
				{
					ID: "root",
					Items: []menu.Entry{
						{ID: "alpha", Label: "Toggle Alpha", Checked: &alphaChecked, KeepOpen: true},
						{ID: "beta", Label: "Plain Beta"},
						{
							ID:    "parent",
							Label: "Parent",
							Children: []menu.MenuGroup{{
								ID: "nested-group",
								Items: []menu.Entry{
									{ID: "nested", Label: "Nested Toggle", Checked: &nestedChecked, KeepOpen: true},
								},
							}},
						},
					},
				},
				{
					ID: "sibling-group",
					Items: []menu.Entry{
						{ID: "sib-cmd", Label: "Sibling Cmd"},
					},
				},
			}
			mutateNow := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(16).Children(func() {
					toolbar.Toolbar(c, &state, []toolbar.Group{{
						ID:    "main",
						Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}},
					}}, toolbar.Options{
						Width:        260,
						ReduceMotion: true,
						OnAction:     func(id string) { actions = append(actions, id) },
					})
				})
				if mutateNow {
					mutateNow = false
					items := children[0].Items
					switch tc.mutation {
					case "disable-alpha":
						items[0].Disabled = true
					case "clear-checked":
						items[0].Checked = nil
					case "to-submenu":
						items[0].Children = []menu.MenuGroup{{ID: "sub", Items: []menu.Entry{{ID: "x", Label: "X"}}}}
					case "swap-root":
						items[0], items[1] = items[1], items[0]
					case "disable-beta":
						items[1].Disabled = true
					case "clear-sibling-items":
						children[1].Items = nil
					case "disable-parent":
						items[2].Disabled = true
					case "clear-parent-children":
						items[2].Children = nil
					case "state-close":
						state.Close()
					}
				}
			}, 640, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			mustClick(t, tt, "View")
			if tc.nested {
				parent := mustAccess(t, tt, ui.RoleMenuItem, "Parent").Bounds
				tt.Move(parent.X+parent.W/2, parent.Y+parent.H/2)
				tt.Advance(250 * time.Millisecond)
			}
			row := mustAccess(t, tt, tc.role, tc.target).Bounds
			x, y := row.X+row.W/2, row.Y+row.H/2
			tt.Press(x, y)
			mutateNow = true
			tt.Release(x, y)

			if tc.wantID != "" {
				if alphaChecked != tc.wantFlag || !slices.Equal(actions, []string{tc.wantID}) {
					t.Fatalf("got alpha=%v actions=%v, want %v [%s]", alphaChecked, actions, tc.wantFlag, tc.wantID)
				}
			} else if alphaChecked || nestedChecked || len(actions) != 0 {
				t.Fatalf("%s bypassed live re-validation: alpha=%v nested=%v actions=%v", tc.mutation, alphaChecked, nestedChecked, actions)
			}
		})
	}
}

func TestToolbarInlineSubmenuGroupHeaderActionEnforcesEpochAndLiveSource(t *testing.T) {
	for _, tc := range []struct {
		name      string
		nested    bool
		mutation  string
		wantOld   int
		wantFresh int
	}{
		{"root/state-close", false, "state-close", 0, 0},
		{"root/clear-onaction", false, "clear-onaction", 0, 0},
		{"root/clear-action-label", false, "clear-action-label", 0, 0},
		{"root/replace-onaction", false, "replace-onaction", 0, 1},
		{"nested/disable-ancestor", true, "disable-ancestor", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state toolbar.State
			flag := false
			oldCalls, freshCalls := 0, 0
			nestedGroup := []menu.MenuGroup{{
				ID:          "sub-props",
				Label:       "Sub Props",
				ActionLabel: "Sub Reset",
				OnAction:    func() { oldCalls++ },
				Items:       []menu.Entry{{ID: "sub-leaf", Label: "Sub Leaf"}},
			}}
			children := []menu.MenuGroup{{
				ID:          "props",
				Label:       "Properties",
				ActionLabel: "Reset",
				OnAction:    func() { oldCalls++ },
				Items: []menu.Entry{
					{ID: "opt", Label: "Option", Checked: &flag, KeepOpen: true},
					{ID: "more", Label: "More", Children: nestedGroup},
				},
			}}
			mutateNow := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(16).Children(func() {
					toolbar.Toolbar(c, &state, []toolbar.Group{{
						ID:    "main",
						Items: []toolbar.Item{{ID: "view", Label: "View", Children: children}},
					}}, toolbar.Options{
						Width:        260,
						ReduceMotion: true,
						OnAction:     func(string) {},
					})
				})
				if mutateNow {
					mutateNow = false
					switch tc.mutation {
					case "state-close":
						state.Close()
					case "clear-onaction":
						children[0].OnAction = nil
					case "clear-action-label":
						children[0].ActionLabel = ""
					case "replace-onaction":
						children[0].OnAction = func() { freshCalls++ }
					case "disable-ancestor":
						children[0].Items[1].Disabled = true
					}
				}
			}, 640, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			mustClick(t, tt, "View")
			targetName := "Reset"
			if tc.nested {
				more := mustAccess(t, tt, ui.RoleMenuItem, "More").Bounds
				tt.Move(more.X+more.W/2, more.Y+more.H/2)
				tt.Advance(250 * time.Millisecond)
				targetName = "Sub Reset"
			}
			btn := mustAccess(t, tt, ui.RoleMenuItem, targetName).Bounds
			x, y := btn.X+btn.W/2, btn.Y+btn.H/2
			tt.Press(x, y)
			mutateNow = true
			tt.Release(x, y)

			if oldCalls != tc.wantOld || freshCalls != tc.wantFresh {
				t.Fatalf("%s: oldCalls=%d freshCalls=%d, want (%d, %d)", tc.mutation, oldCalls, freshCalls, tc.wantOld, tc.wantFresh)
			}
		})
	}
}

func TestToolbarOverflowCascadedSubmenuValidatesLiveAncestorsAndDuplicateIDs(t *testing.T) {
	t.Run("duplicate and empty IDs stay distinct", func(t *testing.T) {
		var c1, c2, c3, c4 bool
		var actions []string
		children := []menu.MenuGroup{
			{
				ID: "",
				Items: []menu.Entry{
					{ID: "", Label: "Blank One", Checked: &c1, KeepOpen: true},
					{ID: "", Label: "Blank Two", Checked: &c2, KeepOpen: true},
				},
			},
			{
				ID: "",
				Items: []menu.Entry{
					{ID: "dup", Label: "Dup One", Checked: &c3, KeepOpen: true},
					{ID: "dup", Label: "Dup Two", Checked: &c4, KeepOpen: true},
				},
			},
		}
		tt := ui.NewTesterWith(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			toolbar.Toolbar(c, nil, []toolbar.Group{{
				Items: []toolbar.Item{{ID: "target", Label: "Target options", Children: children}},
			}}, toolbar.Options{
				Width:        40,
				MoreLabel:    "More",
				ReduceMotion: true,
				OnAction:     func(id string) { actions = append(actions, id) },
			})
		}, 640, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Key(0, ui.KeyRight)
		mustClick(t, tt, "Blank Two")
		mustClick(t, tt, "Dup Two")
		if c1 || !c2 || c3 || !c4 {
			t.Fatalf("duplicate/empty cascaded submenu bindings wrong: c1=%v c2=%v c3=%v c4=%v", c1, c2, c3, c4)
		}
		// Baseline contract: collapsed submenu toggles empty-ID checkables without reporting empty string to OnAction.
		if !slices.Equal(actions, []string{"dup"}) {
			t.Fatalf("actions = %q, want [\"dup\"]", actions)
		}
	})

	for _, mutation := range []string{"swap-leaf", "disable-ancestor", "clear-ancestor-children", "disable-leaf", "to-submenu", "state-close"} {
		t.Run("live/"+mutation, func(t *testing.T) {
			var state toolbar.State
			leafA, leafB := false, false
			var actions []string
			children := []menu.MenuGroup{{
				ID: "lvl1",
				Items: []menu.Entry{{
					ID:    "branch",
					Label: "Branch",
					Children: []menu.MenuGroup{{
						ID: "lvl2",
						Items: []menu.Entry{
							{ID: "leaf-a", Label: "Leaf A", Checked: &leafA, KeepOpen: true},
							{ID: "leaf-b", Label: "Leaf B", Checked: &leafB, KeepOpen: true},
						},
					}},
				}},
			}}
			mutateNow := false
			tt := ui.NewTesterWith(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				toolbar.Toolbar(c, &state, []toolbar.Group{{
					Items: []toolbar.Item{{ID: "target", Label: "Target options", Children: children}},
				}}, toolbar.Options{
					Width:        40,
					MoreLabel:    "More",
					ReduceMotion: true,
					OnAction:     func(id string) { actions = append(actions, id) },
				})
				if mutateNow {
					mutateNow = false
					branch := &children[0].Items[0]
					switch mutation {
					case "swap-leaf":
						its := branch.Children[0].Items
						its[0], its[1] = its[1], its[0]
					case "disable-ancestor":
						branch.Disabled = true
					case "clear-ancestor-children":
						branch.Children = nil
					case "disable-leaf":
						branch.Children[0].Items[0].Disabled = true
					case "to-submenu":
						branch.Children[0].Items[0].Children = []menu.MenuGroup{{ID: "sub", Items: []menu.Entry{{ID: "deep", Label: "Deep"}}}}
					case "state-close":
						state.Close()
					}
				}
			}, 720, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})

			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Key(0, ui.KeyRight)
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyRight)

			row := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Leaf A").Bounds
			x, y := row.X+row.W/2, row.Y+row.H/2
			tt.Press(x, y)
			mutateNow = true
			tt.Release(x, y)

			if mutation == "swap-leaf" {
				if !leafA || leafB || !slices.Equal(actions, []string{"leaf-a"}) {
					t.Fatalf("swap-leaf mutated wrong entry: leafA=%v leafB=%v actions=%v", leafA, leafB, actions)
				}
			} else if leafA || leafB || len(actions) != 0 {
				t.Fatalf("%s bypassed cascaded submenu live check: leafA=%v leafB=%v actions=%v", mutation, leafA, leafB, actions)
			}
		})
	}
}

func TestToolbarOverflowRootStateCloseBlocksPendingDispatch(t *testing.T) {
	var state toolbar.State
	checked := false
	clicks := 0
	var actions []string
	closeNow := false
	tt := ui.NewTester(func(c *ui.Context) {
		toolbar.Toolbar(c, &state, []toolbar.Group{{
			Items: []toolbar.Item{{
				ID: "sync", Label: "Sync workspace", Checked: &checked, KeepOpen: true,
				OnClick: func() { clicks++ },
			}},
		}}, toolbar.Options{
			Width:        36,
			MoreLabel:    "More",
			ReduceMotion: true,
			OnAction:     func(id string) { actions = append(actions, id) },
		})
		if closeNow {
			closeNow = false
			state.Close()
		}
	}, 420, 260)

	mustClick(t, tt, "More")
	row := mustAccess(t, tt, ui.RoleMenuItemCheckBox, "Sync workspace").Bounds
	x, y := row.X+row.W/2, row.Y+row.H/2
	tt.Press(x, y)
	closeNow = true
	tt.Release(x, y)
	if checked || clicks != 0 || len(actions) != 0 || state.MoreOpen {
		t.Fatalf("State.Close did not block pending overflow click: checked=%v clicks=%d actions=%v open=%v", checked, clicks, actions, state.MoreOpen)
	}
}

func TestToolbarInlinePressToReleaseMutationsRevalidateLiveItems(t *testing.T) {
	for _, mutation := range []string{"disable", "busy", "remove", "to-submenu", "swap-callback"} {
		t.Run(mutation, func(t *testing.T) {
			var state toolbar.State
			var calls []string
			items := []toolbar.Item{
				{ID: "run", Label: "Run", Icon: icons.Play(), ShowLabel: true, OnClick: func() { calls = append(calls, "old-run") }},
				{ID: "save", Label: "Save", Icon: icons.Save(), ShowLabel: true, OnClick: func() { calls = append(calls, "save") }},
			}
			tt := ui.NewTester(func(c *ui.Context) {
				toolbar.Toolbar(c, &state, []toolbar.Group{{ID: "ops", Items: items}}, toolbar.Options{
					Width:        320,
					ReduceMotion: true,
					OnAction:     func(id string) { calls = append(calls, "act:"+id) },
				})
			}, 400, 160)

			btn := mustAccess(t, tt, ui.RoleButton, "Run").Bounds
			x, y := btn.X+btn.W/2, btn.Y+btn.H/2
			tt.Press(x, y)
			switch mutation {
			case "disable":
				items[0].Disabled = true
			case "busy":
				items[0].Busy = true
			case "remove":
				items = items[1:]
			case "to-submenu":
				items[0].Children = []menu.MenuGroup{{ID: "m", Items: []menu.Entry{{ID: "x", Label: "X"}}}}
			case "swap-callback":
				items[0].OnClick = func() { calls = append(calls, "live-run") }
			}
			tt.Release(x, y)

			if mutation == "swap-callback" {
				if !slices.Equal(calls, []string{"live-run", "act:run"}) {
					t.Fatalf("swap-callback calls = %v, want [live-run act:run]", calls)
				}
			} else if len(calls) != 0 {
				t.Fatalf("%s invoked stale inline callback: %v", mutation, calls)
			}
		})
	}
}

func TestToolbarNonFiniteOptionsGracefulFallback(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	for _, tc := range []struct {
		name string
		opts toolbar.Options
	}{
		{"NaN", toolbar.Options{Width: nan, FontSize: nan, MenuWidth: nan, MenuMaxHeight: nan, MoreLabel: "More", ReduceMotion: true}},
		{"PosInf", toolbar.Options{Width: posInf, FontSize: posInf, MenuWidth: posInf, MenuMaxHeight: posInf, MoreLabel: "More", ReduceMotion: true}},
		{"NegInf", toolbar.Options{Width: negInf, FontSize: negInf, MenuWidth: negInf, MenuMaxHeight: negInf, MoreLabel: "More", ReduceMotion: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var actions []string
			opts := tc.opts
			opts.OnAction = func(id string) { actions = append(actions, id) }
			narrow := false
			tt := ui.NewTester(func(c *ui.Context) {
				if narrow {
					ui.Column(c).Width(48).Children(func() {
						toolbar.Toolbar(c, nil, []toolbar.Group{{
							ID: "g",
							Items: []toolbar.Item{
								{ID: "run", Label: "Run command", Icon: icons.Play(), ShowLabel: true},
							},
						}}, opts)
					})
					return
				}
				toolbar.Toolbar(c, nil, []toolbar.Group{{
					ID: "g",
					Items: []toolbar.Item{
						{ID: "run", Label: "Run", Icon: icons.Play(), ShowLabel: true},
						{ID: "sub", Label: "More options", Children: []menu.MenuGroup{{ID: "c", Items: []menu.Entry{{ID: "leaf", Label: "Leaf"}}}}},
					},
				}}, opts)
			}, 420, 260)
			if tt.FramePending() {
				t.Fatal("non-finite options left pending animation frame")
			}
			// Verify inline button + inline submenu popup geometry & activation.
			mustClick(t, tt, "Run")
			mustClick(t, tt, "More options")
			subPanel := mustAccess(t, tt, ui.RoleMenu, "More options").Bounds
			if subPanel.W <= 0 || subPanel.H <= 0 || subPanel.W > 420 || subPanel.H > 260 {
				t.Fatalf("inline submenu panel bounds invalid: %+v", subPanel)
			}
			mustClick(t, tt, "Leaf")

			// Verify overflow More popup geometry & activation under non-finite MenuWidth/MenuMaxHeight.
			narrow = true
			tt.Frame()
			tt.Frame()
			mustClick(t, tt, "More")
			ovfPanel := mustAccess(t, tt, ui.RoleMenu, "More").Bounds
			if ovfPanel.W <= 0 || ovfPanel.H <= 0 || ovfPanel.W > 420 || ovfPanel.H > 260 {
				t.Fatalf("overflow panel bounds invalid: %+v", ovfPanel)
			}
			mustClick(t, tt, "Run command")

			if !slices.Equal(actions, []string{"run", "leaf", "run"}) {
				t.Fatalf("actions = %v, want [run leaf run]", actions)
			}
		})
	}
}
