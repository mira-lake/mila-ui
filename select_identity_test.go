package mila_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
)

func TestMultiSelectRepeatedKeyboardAndTagIdentity(t *testing.T) {
	for _, search := range []bool{false, true} {
		ids := []string{"query"}
		query := ""
		changes := 0
		tt := ui.NewTester(func(c *ui.Context) {
			o := mila.SelectOptions{Label: "Choice", OnChange: func() { changes++ }}
			if search {
				o.Query = &query
			}
			mila.MultiSelect(c, &ids, []mila.SelectOption{{ID: "query", Label: "Query"}, {ID: "locked", Label: "Locked", Disabled: true}, {ID: "b", Label: "Beta"}}, mila.MultiSelectOptions{SelectOptions: o, Removable: true})
		}, 320, 400)
		pickerClickRole(t, tt, ui.RoleComboBox, "Choice")
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if len(ids) != 0 || changes != 1 {
			t.Fatalf("search=%v ids=%v changes=%d", search, ids, changes)
		}
		tt.Key(0, ui.KeyDown)
		tt.Key(0, ui.KeyEnter)
		if len(ids) != 1 || ids[0] != "query" || changes != 2 {
			t.Fatalf("repeat search=%v ids=%v changes=%d", search, ids, changes)
		}
		tt.Key(0, ui.KeyDown)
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
