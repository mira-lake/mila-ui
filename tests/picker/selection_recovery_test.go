package picker_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSelectRestoreAfterLoading(t *testing.T) {
	for _, kind := range []string{"plain", "popup", "search"} {
		t.Run(kind, func(t *testing.T) {
			value, query := ui.NewSignal("a"), ui.NewSignal("")
			loading := ui.NewSignal(kind == "popup")
			opts := []picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
			choices := ui.NewSignalFunc(opts, nil)
			if kind == "popup" {
				choices.Set(nil)
			}
			h := testkit.New(t, func() {
				o := picker.SelectOptions{Label: prop.Str("Choice"), Loading: loading.Get}
				if kind == "search" {
					picker.SearchSelect(query, value, []picker.SearchOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, picker.SearchOptions{Label: o.Label, Loading: loading.Get, OnSelect: value.Set})
					return
				}
				if kind == "popup" {
					o.Query = query
					o.PopupSearch = true
				}
				picker.Select(value, choices, o)
			}, testkit.WithSize(420, 400), testkit.WithReduceMotion(true))
			if kind == "search" {
				pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
				h.Type("a")
				h.Key(0, ui.KeyDown)
			} else {
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			}
			if kind == "popup" {
				loading.Set(false)
				h.Frame()
				value.Set("b")
				choices.Set(opts)
			} else {
				h.Key(0, ui.KeyDown)
				h.Frame()
				if kind == "search" {
					assertFocusedOption(t, h, "Beta")
				} else if !h.Focused("Beta") {
					t.Fatal("expected Beta before loading")
				}
				loading.Set(true)
				h.SettleFrames(2)
				loading.Set(false)
			}
			h.SettleFrames(3)
			h.Key(0, ui.KeyEnter)
			if value.Peek() != "b" {
				t.Fatalf("Enter chose %q, want Beta", value.Peek())
			}
		})
	}
}

func TestTreeClearReturnsFocus(t *testing.T) {
	value := ui.NewSignal("a")
	h := testkit.New(t, func() {
		picker.TreeSelect(value, &picker.TreeSelectState{}, []picker.TreeSelectNode{{ID: "a", Label: "Alpha", Selectable: true}}, picker.TreeSelectOptions{Label: prop.Str("Choice"), Clearable: true})
	})
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Clear selection") {
		t.Fatal("clear did not receive focus")
	}
	h.Key(0, ui.KeyEnter)
	if value.Peek() != "" || !h.Focused("Choice") {
		t.Fatalf("value=%q trigger focused=%t", value.Peek(), h.Focused("Choice"))
	}
}

func TestTreeReloadPreservesRemoveFocus(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"missing"}, slices.Equal)
	nodes := ui.NewSignalFunc([]picker.TreeSelectNode{{ID: "a", Label: "Alpha", Selectable: true}, {ID: "b", Label: "Beta", Selectable: true}}, nil)
	h := testkit.New(t, func() {
		picker.TreeMultiSelect(ids, &picker.TreeSelectState{}, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices")}})
	}, testkit.WithSize(400, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	h.Frame()
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Remove missing") {
		t.Fatal("missing tag focus")
	}
	nodes.Set([]picker.TreeSelectNode{{ID: "b", Label: "Beta", Selectable: true}})
	h.SettleFrames(3)
	h.Key(0, ui.KeyEnter)
	if len(ids.Peek()) != 0 {
		t.Fatalf("Enter changed selection to %v instead of removing missing", ids.Peek())
	}
}

func TestPopupSearchOpensWithoutEnabledRows(t *testing.T) {
	for _, empty := range []bool{true, false} {
		value := ui.NewSignal("a")
		choices := ui.NewSignalFunc([]picker.SelectOption(nil), nil)
		if !empty {
			choices.Set([]picker.SelectOption{{ID: "a", Label: "Alpha", Disabled: true}})
		}
		h := testkit.New(t, func() {
			picker.Select(value, choices, picker.SelectOptions{Label: prop.Str("Choice"), Query: ui.NewSignal(""), PopupSearch: true})
		}, testkit.WithReduceMotion(true))
		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
		value.Set("b")
		choices.Set([]picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}})
		h.SettleFrames(2)
		h.Key(0, ui.KeyEnter)
		if value.Peek() != "b" {
			t.Errorf("empty=%t: selected %q, want b", empty, value.Peek())
		}
	}
}

func TestSearchEditDuringStatusChange(t *testing.T) {
	query, selected := ui.NewSignal(""), ui.NewSignal("")
	loading, errText := ui.NewSignal(false), ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.SearchSelect(query, selected, []picker.SearchOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, picker.SearchOptions{Label: prop.Str("Choice"), Loading: loading.Get, Error: errText.Get, OnSelect: selected.Set})
	}, testkit.WithReduceMotion(true))
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
	h.Type("a")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyDown)
	assertFocusedOption(t, h, "Beta")
	loading.Set(true)
	h.Frame()
	h.Key(0, ui.KeyBackspace)
	if query.Peek() != "" {
		t.Fatalf("query=%q", query.Peek())
	}
	errText.Set("Failed")
	loading.Set(false)
	h.Frame()
	errText.Set("")
	h.SettleFrames(3)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "a" {
		t.Fatalf("selected=%q, want a", selected.Peek())
	}
}

func TestInlineMissingHighlightAfterLoading(t *testing.T) {
	loading := ui.NewSignal(false)
	nodes := ui.NewSignalFunc(itemChoices(80, false, false), nil)
	h, _, _ := mountMultiWindow(t, nodes, nil, multiTestModes[0], 360, 300, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Loading: loading.Get}})
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
	h.Type("Item")
	for range 18 {
		h.Key(0, ui.KeyDown)
	}
	h.SettleFrames(3)
	if !h.MustAccessByRole(ui.RoleListItem, "Item 000").Offscreen {
		t.Fatal("first row still visible")
	}
	loading.Set(true)
	h.Frame()
	choices := itemChoices(80, false, false)
	for i := 15; i <= 20; i++ {
		choices[i].Disabled = true
	}
	nodes.Set(choices)
	loading.Set(false)
	h.SettleFrames(4)
	if h.MustAccessByRole(ui.RoleListItem, "Item 000").Offscreen {
		t.Error("first enabled row not revealed")
	}
}
