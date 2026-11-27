package picker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func TestPickerHostDisableDismissesOpenPopup(t *testing.T) {
	for _, mode := range []string{"flat", "combo", "tree", "multi", "search"} {
		t.Run(mode, func(t *testing.T) {
			var tree picker.TreeSelectState
			tree.SetExpanded("group", true)
			var value, query string
			var ids []string
			var disabled bool
			role, candidate := ui.RolePopUpButton, "Gamma"
			if mode == "tree" || mode == "multi" {
				candidate = "Alpha"
			} else if mode == "combo" || mode == "search" {
				role = ui.RoleComboBox
			}
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(280).Disabled(disabled).Children(func() {
					switch mode {
					case "flat":
						picker.Select(c, &value, pickerChoices(), picker.SelectOptions{Label: "Choice"})
					case "combo":
						picker.Select(c, &value, pickerChoices(), picker.SelectOptions{Label: "Choice", Query: &query})
					case "tree":
						picker.TreeSelect(c, &value, &tree, treeChoices(), picker.TreeSelectOptions{Label: "Choice"})
					case "multi":
						picker.TreeMultiSelect(c, &ids, &tree, treeChoices(), picker.TreeMultiSelectOptions{
							TreeSelectOptions: picker.TreeSelectOptions{Label: "Choice"},
						})
					case "search":
						_, id, ok := picker.SearchSelect(c, &query, value, []picker.SearchOption{{ID: "c", Label: "Gamma"}}, picker.SearchOptions{Label: "Choice"})
						if ok {
							value = id
						}
					}
				})
			}, 320, 400)
			pickerClickRole(t, tt, role, "Choice")
			optionRole := ui.RoleOption
			switch mode {
			case "tree", "multi":
				optionRole = ui.RoleTreeItem
			case "search":
				optionRole = ui.RoleListItem
			}
			row, ok := tt.AccessByRole(optionRole, candidate)
			if !ok || row.Offscreen {
				t.Fatalf("missing open candidate %q: %+v", candidate, row)
			}
			disabled = true
			tt.Frame()
			if _, open := tt.AccessByRole(optionRole, candidate); open {
				t.Fatal("disabled host left candidates mounted")
			}
			tt.ClickAt(row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2)
			if value != "" || len(ids) > 0 {
				t.Fatalf("disabled host popup accepted selection: %q, %v", value, ids)
			}
		})
	}
}

func TestPickerScopeDismissal(t *testing.T) {
	for _, cause := range []string{"window", "route", "scroll", "late-disable"} {
		t.Run(cause, func(t *testing.T) { testPickerScopeDismissal(t, cause) })
	}
}

func testPickerScopeDismissal(t *testing.T, cause string) {
	for _, mode := range []string{"flat", "combo", "multi", "readonly-multi", "popup", "popup-multi", "tree", "tree-multi", "search"} {
		t.Run(mode, func(t *testing.T) {
			var value, query string
			var ids []string
			var tree picker.TreeSelectState
			var unavailable bool
			var scroll ui.ScrollState
			escapes := 0
			tree.SetExpanded("group", true)
			role, optionRole, label := ui.RolePopUpButton, ui.RoleOption, "Gamma"
			tt := ui.NewTester(func(c *ui.Context) {
				c.OnWindowShortcut(0, ui.KeyEscape, func() { escapes++ })
				route := ui.Scroll(c).Size(280, 180).TrackScroll(&scroll).Hidden(unavailable && cause == "route")
				route.Children(func() {
					o := picker.SelectOptions{Label: "Choice"}
					switch mode {
					case "flat":
						picker.Select(c, &value, pickerChoices(), o)
					case "combo", "multi", "readonly-multi":
						role = ui.RoleComboBox
						if mode != "readonly-multi" {
							o.Query = &query
						}
						if mode == "combo" {
							picker.Select(c, &value, pickerChoices(), o)
						} else {
							picker.MultiSelect(c, &ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
						}
					case "popup", "popup-multi":
						o.Query, o.PopupSearch = &query, true
						if mode == "popup" {
							picker.Select(c, &value, pickerChoices(), o)
						} else {
							picker.MultiSelect(c, &ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
						}
					case "tree", "tree-multi":
						optionRole, label = ui.RoleTreeItem, "Alpha"
						treeOptions := picker.TreeSelectOptions{Label: "Choice"}
						if mode == "tree" {
							picker.TreeSelect(c, &value, &tree, treeChoices(), treeOptions)
						} else {
							picker.TreeMultiSelect(c, &ids, &tree, treeChoices(), picker.TreeMultiSelectOptions{TreeSelectOptions: treeOptions})
						}
					case "search":
						role, optionRole = ui.RoleComboBox, ui.RoleListItem
						_, id, ok := picker.SearchSelect(c, &query, value, []picker.SearchOption{{ID: "c", Label: "Gamma"}}, picker.SearchOptions{Label: "Choice"})
						if ok {
							value = id
						}
					}
					ui.Box(c).Height(600).Shrink(0)
				})
				route.Disabled(unavailable && cause == "late-disable")
			}, 320, 400)
			pickerClickRole(t, tt, role, "Choice")
			if _, ok := tt.AccessByRole(optionRole, label); !ok {
				t.Fatalf("popup did not open: %v", tt.Texts())
			}
			if role == ui.RoleComboBox && mode != "readonly-multi" || mode == "popup" || mode == "popup-multi" {
				tt.Type("Gam")
			}
			switch cause {
			case "window":
				tt.SetWindowHidden(true)
				tt.SetWindowHidden(false)
			case "scroll":
				scroll.Y = 300
			default:
				unavailable = true
			}
			tt.Frame()
			if _, ok := tt.AccessByRole(optionRole, label); ok {
				t.Fatal("popup survived its anchor becoming unavailable")
			}
			if cause == "scroll" {
				if anchor, ok := tt.AccessByRole(role, "Choice"); !ok || !anchor.Offscreen {
					t.Fatal("anchor did not scroll out of view")
				}
			}
			if editing, _ := tt.TextInputActive(); editing && cause != "window" {
				t.Fatal("retired picker retained text focus")
			}
			tt.Key(0, ui.KeyEscape)
			if escapes != 1 {
				t.Fatal("retired picker did not release Escape to the window")
			}
			wantQuery := ""
			if mode == "search" {
				wantQuery = "Gam"
			}
			if value != "" || len(ids) != 0 || query != wantQuery {
				t.Fatalf("after hide value=%q IDs=%v query=%q, want query %q", value, ids, query, wantQuery)
			}
			unavailable, scroll.Y = false, 0
			tt.Frame()
			if _, open := tt.AccessByRole(optionRole, label); open {
				t.Fatal("restoring the anchor reopened the popup")
			}
			pickerClickRole(t, tt, role, "Choice")
			if _, ok := tt.AccessByRole(optionRole, label); !ok {
				t.Fatal("picker could not reopen after window hide")
			}
		})
	}
}

func TestWavePickerInvalidIDs(t *testing.T) {
	for _, mode := range []string{"flat", "combo", "multi", "popup", "popup-multi", "tree", "tree-multi", "search"} {
		t.Run(mode, func(t *testing.T) {
			defer func() {
				if failure := recover(); failure != nil {
					t.Errorf("invalid catalog panicked: %v", failure)
				}
			}()
			options := []picker.SelectOption{
				{Label: "Missing ID"},
				{ID: "a", Label: "Available"},
				{ID: "a", Label: "Conflicting ID"},
			}
			nodes := []picker.TreeSelectNode{
				{Label: "Missing ID", Selectable: true},
				{ID: "a", Label: "Available", Selectable: true},
				{ID: "a", Label: "Conflicting ID", Selectable: true},
			}
			search := []picker.SearchOption{
				{Label: "Missing ID"},
				{ID: "a", Label: "Available"},
				{ID: "a", Label: "Conflicting ID"},
			}
			var tree picker.TreeSelectState
			var value, query string
			var values []string
			role := ui.RolePopUpButton
			tt := ui.NewTester(func(c *ui.Context) {
				o := picker.SelectOptions{Label: "Choice"}
				switch mode {
				case "popup", "popup-multi":
					o.Query, o.PopupSearch = &query, true
				case "combo", "multi", "search":
					o.Query = &query
					role = ui.RoleComboBox
				}
				switch mode {
				case "flat", "combo", "popup":
					picker.Select(c, &value, options, o)
				case "multi", "popup-multi":
					picker.MultiSelect(c, &values, options, picker.MultiSelectOptions{SelectOptions: o})
				case "tree":
					picker.TreeSelect(c, &value, &tree, nodes, picker.TreeSelectOptions{Label: "Choice"})
				case "tree-multi":
					picker.TreeMultiSelect(c, &values, &tree, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: "Choice"}})
				case "search":
					if _, id, ok := picker.SearchSelect(c, &query, value, search, picker.SearchOptions{Label: "Choice"}); ok {
						value = id
					}
				}
			}, 320, 400)
			pickerClickRole(t, tt, role, "Choice")
			if tt.HasText("Missing ID") || tt.HasText("Conflicting ID") || !tt.HasText("Available") {
				t.Fatalf("unexpected choices: %v", tt.Texts())
			}
			if err := tt.Click("Available"); err != nil {
				t.Fatal(err)
			}
			if mode == "multi" || mode == "popup-multi" || mode == "tree-multi" {
				if len(values) != 1 || values[0] != "a" {
					t.Fatalf("selected values = %v, want [a]", values)
				}
			} else if value != "a" {
				t.Fatalf("selected value = %q, want a", value)
			}
		})
	}
}

func TestWavePickerTreeRetiresStatusPopup(t *testing.T) {
	for _, swap := range []bool{false, true} {
		name := "unmount"
		if swap {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			var first, second picker.TreeSelectState
			first.SetExpanded("group", true)
			state := &first
			value := "alpha"
			loading := true
			tt := ui.NewTester(func(c *ui.Context) {
				if state != nil {
					c.Key("tree")
					picker.TreeSelect(c, &value, state, treeChoices(), picker.TreeSelectOptions{Label: "Choice", Loading: loading})
				}
			}, 320, 400)
			pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
			trigger, _ := tt.AccessByRole(ui.RolePopUpButton, "Choice")
			if !trigger.Expanded {
				t.Fatal("status popup never opened")
			}
			state = nil
			if swap {
				state = &second
			}
			tt.Frame()
			state, loading = &first, false
			tt.Frame()
			trigger, _ = tt.AccessByRole(ui.RolePopUpButton, "Choice")
			if trigger.Expanded {
				t.Fatal("retired popup reopened when its owner returned")
			}
			if !first.Expanded("group") || value != "alpha" {
				t.Fatalf("retirement lost expansion or selection: value=%q", value)
			}
		})
	}
}
