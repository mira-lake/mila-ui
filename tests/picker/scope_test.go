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
