package picker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPickerHostDisableDismissesOpenPopup(t *testing.T) {
	for _, mode := range []string{"flat", "combo", "tree", "multi", "search"} {
		t.Run(mode, func(t *testing.T) {
			var tree picker.TreeSelectState
			tree.SetExpanded("group", true)
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			disabled := ui.NewSignal(false)
			role, candidate := ui.RolePopUpButton, "Gamma"
			if mode == "tree" || mode == "multi" {
				candidate = "Alpha"
			} else if mode == "combo" || mode == "search" {
				role = ui.RoleComboBox
			}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280)).Disabled(disabled).Children(func() {
					switch mode {
					case "flat":
						picker.Select(value, pickerChoices(), picker.SelectOptions{Label: prop.Str("Choice")})
					case "combo":
						picker.Select(value, pickerChoices(), picker.SelectOptions{Label: prop.Str("Choice"), Query: query})
					case "tree":
						picker.TreeSelect(value, &tree, treeChoices(), picker.TreeSelectOptions{Label: prop.Str("Choice")})
					case "multi":
						picker.TreeMultiSelect(ids, &tree, treeChoices(), picker.TreeMultiSelectOptions{
							TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choice")},
						})
					case "search":
						picker.SearchSelect(query, value, []picker.SearchOption{{ID: "c", Label: "Gamma"}}, picker.SearchOptions{
							Label:    prop.Str("Choice"),
							OnSelect: func(id string) { value.Set(id) },
						})
					}
				})
			}, testkit.WithSize(320, 400))

			pickerClickRole(t, h.Tester, role, "Choice")
			optionRole := ui.RoleListItem
			if mode == "tree" || mode == "multi" {
				optionRole = ui.RoleTreeItem
			}
			row, ok := h.AccessByRole(optionRole, candidate)
			if !ok || row.Offscreen {
				t.Fatalf("missing open candidate %q: %+v", candidate, row)
			}
			disabled.Set(true)
			h.Frame()
			h.Frame()
			if _, open := h.AccessByRole(optionRole, candidate); open {
				t.Fatal("disabled host left candidates mounted")
			}
			h.ClickAt(ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2})
			if value.Peek() != "" || len(ids.Peek()) > 0 {
				t.Fatalf("disabled host popup accepted selection: %q, %v", value.Peek(), ids.Peek())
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
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			var tree picker.TreeSelectState
			unavailable := ui.NewSignal(false)
			scroll := ui.NewScrollState()
			var routeEl ui.Element
			escapes := 0
			tree.SetExpanded("group", true)
			role, optionRole, label := ui.RolePopUpButton, ui.RoleListItem, "Gamma"
			h := testkit.New(t, func() {
				ui.Shortcut(0, ui.KeyEscape, func() { escapes++ })
				route := ui.ScrollView().Style(s.Size(280, 180)).TrackScroll(scroll)
				routeEl = route
				if cause == "route" {
					route.Hidden(unavailable)
				}
				if cause == "late-disable" {
					route.Disabled(unavailable)
				}
				route.Children(func() {
					o := picker.SelectOptions{Label: prop.Str("Choice")}
					switch mode {
					case "flat":
						picker.Select(value, pickerChoices(), o)
					case "combo", "multi", "readonly-multi":
						role = ui.RoleComboBox
						if mode != "readonly-multi" {
							o.Query = query
						}
						if mode == "combo" {
							picker.Select(value, pickerChoices(), o)
						} else {
							picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
						}
					case "popup", "popup-multi":
						o.Query, o.PopupSearch = query, true
						if mode == "popup" {
							picker.Select(value, pickerChoices(), o)
						} else {
							picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o})
						}
					case "tree", "tree-multi":
						optionRole, label = ui.RoleTreeItem, "Alpha"
						treeOptions := picker.TreeSelectOptions{Label: prop.Str("Choice")}
						if mode == "tree" {
							picker.TreeSelect(value, &tree, treeChoices(), treeOptions)
						} else {
							picker.TreeMultiSelect(ids, &tree, treeChoices(), picker.TreeMultiSelectOptions{TreeSelectOptions: treeOptions})
						}
					case "search":
						role = ui.RoleComboBox
						picker.SearchSelect(query, value, []picker.SearchOption{{ID: "c", Label: "Gamma"}}, picker.SearchOptions{
							Label:    prop.Str("Choice"),
							OnSelect: func(id string) { value.Set(id) },
						})
					}
					ui.Box().Style(s.Height(600), s.NoShrink(true))
				})
			}, testkit.WithSize(320, 400))

			pickerClickRole(t, h.Tester, role, "Choice")
			if _, ok := h.AccessByRole(optionRole, label); !ok {
				t.Fatalf("popup did not open: %v", h.Texts())
			}
			if role == ui.RoleComboBox && mode != "readonly-multi" || mode == "popup" || mode == "popup-multi" {
				h.Type("Gam")
			}
			switch cause {
			case "window":
				h.SetWindowHidden(true)
				h.Frame()
				h.SetWindowHidden(false)
			case "scroll":
				routeEl.ScrollTo(0, 300)
			default:
				unavailable.Set(true)
			}
			h.Frame()
			h.Frame()
			if _, ok := h.AccessByRole(optionRole, label); ok {
				t.Fatal("popup survived its anchor becoming unavailable")
			}
			if cause == "scroll" {
				if anchor, ok := h.AccessByRole(role, "Choice"); !ok || !anchor.Offscreen {
					t.Fatal("anchor did not scroll out of view")
				}
			}
			if editing, _ := h.TextInputActive(); editing && cause != "window" {
				t.Fatal("retired picker retained text focus")
			}
			h.Key(0, ui.KeyEscape)
			if escapes != 1 {
				t.Fatalf("retired picker did not release Escape to the window: escapes=%d", escapes)
			}
			wantQuery := ""
			if mode == "search" {
				wantQuery = "Gam"
			}
			if value.Peek() != "" || len(ids.Peek()) != 0 || query.Peek() != wantQuery {
				t.Fatalf("after hide value=%q IDs=%v query=%q, want query %q", value.Peek(), ids.Peek(), query.Peek(), wantQuery)
			}
			unavailable.Set(false)
			if cause == "scroll" {
				routeEl.ScrollTo(0, 0)
			}
			h.Frame()
			h.Frame()
			if _, open := h.AccessByRole(optionRole, label); open {
				t.Fatal("restoring the anchor reopened the popup")
			}
			pickerClickRole(t, h.Tester, role, "Choice")
			if _, ok := h.AccessByRole(optionRole, label); !ok {
				t.Fatal("picker could not reopen after recovery")
			}
		})
	}
}

func TestPickerInvalidIDs(t *testing.T) {
	for _, mode := range []string{"flat", "combo", "multi", "popup", "popup-multi", "tree", "tree-multi", "search"} {
		t.Run(mode, func(t *testing.T) {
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
			value := ui.NewSignal("")
			query := ui.NewSignal("")
			values := ui.NewSignalFunc([]string(nil), slices.Equal)
			role := ui.RolePopUpButton
			h := testkit.New(t, func() {
				o := picker.SelectOptions{Label: prop.Str("Choice")}
				switch mode {
				case "popup", "popup-multi":
					o.Query, o.PopupSearch = query, true
				case "combo", "multi", "search":
					o.Query = query
					role = ui.RoleComboBox
				}
				switch mode {
				case "flat", "combo", "popup":
					picker.Select(value, options, o)
				case "multi", "popup-multi":
					picker.MultiSelect(values, options, picker.MultiSelectOptions{SelectOptions: o})
				case "tree":
					picker.TreeSelect(value, &tree, nodes, picker.TreeSelectOptions{Label: prop.Str("Choice")})
				case "tree-multi":
					picker.TreeMultiSelect(values, &tree, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choice")}})
				case "search":
					picker.SearchSelect(query, value, search, picker.SearchOptions{
						Label:    prop.Str("Choice"),
						OnSelect: func(id string) { value.Set(id) },
					})
				}
			}, testkit.WithSize(320, 400))

			pickerClickRole(t, h.Tester, role, "Choice")
			if h.HasText("Missing ID") || h.HasText("Conflicting ID") || !h.HasText("Available") {
				t.Fatalf("unexpected choices: %v", h.Texts())
			}
			h.MustClick("Available")
			if mode == "multi" || mode == "popup-multi" || mode == "tree-multi" {
				if len(values.Peek()) != 1 || values.Peek()[0] != "a" {
					t.Fatalf("selected values = %v, want [a]", values.Peek())
				}
			} else if value.Peek() != "a" {
				t.Fatalf("selected value = %q, want a", value.Peek())
			}
		})
	}
}

func TestPickerTreeRetiresStatusPopup(t *testing.T) {
	for _, swap := range []bool{false, true} {
		name := "unmount"
		if swap {
			name = "replace"
		}
		t.Run(name, func(t *testing.T) {
			var first, second picker.TreeSelectState
			first.SetExpanded("group", true)
			activeState := ui.NewSignal(&first)
			value := ui.NewSignal("alpha")
			loading := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.DynamicOn(activeState.Get, func(st *picker.TreeSelectState) {
					if st != nil {
						picker.TreeSelect(value, st, treeChoices(), picker.TreeSelectOptions{
							Label:   prop.Str("Choice"),
							Loading: loading.Get,
						})
					}
				})
			}, testkit.WithSize(320, 400))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			trigger := h.MustAccessByRole(ui.RolePopUpButton, "Choice")
			if !trigger.Expanded {
				t.Fatal("status popup never opened")
			}
			if swap {
				activeState.Set(&second)
			} else {
				activeState.Set(nil)
			}
			h.Frame()
			loading.Set(false)
			activeState.Set(&first)
			h.Frame()
			trigger = h.MustAccessByRole(ui.RolePopUpButton, "Choice")
			if trigger.Expanded {
				t.Fatal("retired popup reopened when its owner returned")
			}
			if !first.Expanded("group") || value.Peek() != "alpha" {
				t.Fatalf("retirement lost expansion or selection: value=%q", value.Peek())
			}
		})
	}
}
