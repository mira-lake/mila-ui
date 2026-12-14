package picker_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMultiSelectRepeatedKeyboardAndTagIdentity(t *testing.T) {
	for _, search := range []bool{false, true} {
		ids := ui.NewSignalFunc([]string{"query"}, slices.Equal)
		query := ui.NewSignal("")
		changes := 0
		h := testkit.New(t, func() {
			o := picker.SelectOptions{Label: prop.Str("Choice"), OnChange: func() { changes++ }}
			if search {
				o.Query = query
			}
			picker.MultiSelect(ids, []picker.SelectOption{
				{ID: "query", Label: "Query"},
				{ID: "locked", Label: "Locked", Disabled: true},
				{ID: "b", Label: "Beta"},
			}, picker.MultiSelectOptions{SelectOptions: o, Removable: true})
		}, testkit.WithSize(320, 400))

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyEnter)
		if len(ids.Peek()) != 0 || changes != 1 {
			t.Fatalf("search=%v ids=%v changes=%d", search, ids.Peek(), changes)
		}
		h.Key(0, ui.KeyEnter)
		if len(ids.Peek()) != 1 || ids.Peek()[0] != "query" || changes != 2 {
			t.Fatalf("repeat search=%v ids=%v changes=%d", search, ids.Peek(), changes)
		}
		h.Key(0, ui.KeyDown)
		h.Key(0, ui.KeyEnter)
		if len(ids.Peek()) != 2 || ids.Peek()[1] != "b" || changes != 3 {
			t.Fatalf("disabled candidate was not skipped: ids=%v changes=%d", ids.Peek(), changes)
		}
		h.Key(0, ui.KeyEscape)
		a, _ := h.AccessByRole(ui.RoleComboBox, "Choice")
		if a.Expanded {
			t.Fatal("Escape left popup open")
		}
	}
}
