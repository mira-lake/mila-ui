package picker_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"testing"
)

func TestMultiSelectRepeatedKeyboardAndTagIdentity(t *testing.T) {
	for _, search := range []bool{false, true} {
		ids := []string{"query"}
		query := ""
		changes := 0
		tt := ui.NewTester(func(c *ui.Context) {
			o := picker.SelectOptions{Label: "Choice", OnChange: func() { changes++ }}
			if search {
				o.Query = &query
			}
			picker.MultiSelect(c, &ids, []picker.SelectOption{{ID: "query", Label: "Query"}, {ID: "locked", Label: "Locked", Disabled: true}, {ID: "b", Label: "Beta"}}, picker.MultiSelectOptions{SelectOptions: o, Removable: true})
		}, 320, 400)
		pickerClickRole(t, tt, ui.RoleComboBox, "Choice")
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if len(ids) != 0 || changes != 1 {
			t.Fatalf("search=%v ids=%v changes=%d", search, ids, changes)
		}
		// Enter keeps keyboard highlight on the toggled item rather than resetting.
		tt.Key(0, ui.KeyEnter)
		if len(ids) != 1 || ids[0] != "query" || changes != 2 {
			t.Fatalf("repeat search=%v ids=%v changes=%d", search, ids, changes)
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if len(ids) != 2 || ids[1] != "b" || changes != 3 {
			t.Fatalf("disabled candidate was not skipped: ids=%v changes=%d", ids, changes)
		}
		tt.Key(0, ui.KeyEscape)
		a, _ := tt.AccessByRole(ui.RoleComboBox, "Choice")
		if a.Expanded {
			t.Fatal("Escape left popup open")
		}
	}
}
