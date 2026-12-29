package picker_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSearchableMultiClearHint(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"a", "b", "missing"}, slices.Equal)
	choices := ui.NewSignalFunc([]picker.SelectOption{
		{ID: "a", Label: "Same"}, {ID: "b", Label: "Same", Disabled: true},
	}, nil)
	query := ui.NewSignal("")
	changes := 0
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, choices, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{
			Label: prop.Str("Items"), Query: query, Clearable: true, OnChange: func() { changes++ },
		}})
	}, testkit.WithSize(480, 420), testkit.WithReduceMotion(true))
	check := func(name, hint string) {
		t.Helper()
		h.Frame()
		if a := h.MustAccessByRole(ui.RoleButton, name); a.Description != hint {
			t.Fatalf("%q description = %q, want %q", name, a.Description, hint)
		}
	}
	h.SetLocale("en")
	h.MustClickRole(ui.RoleComboBox, "Items")
	h.Type("xyz")
	if !h.HasText("No matching options") {
		t.Fatal(h.Texts())
	}
	check("Clear selection", "Clear all 3 selected items")
	h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Clear selection").Bounds.Center())
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Clear all 3 selected items")
	choices.Set(nil)
	h.SetLocale("zh-Hans")
	check("清空选择", "清空已选的 3 项")
	h.MustAccessByRole(ui.RoleTooltip, "清空已选的 3 项")
	ids.Set([]string{"missing"})
	check("清空选择", "清空已选的 1 项")
	h.SetLocale("en")
	check("Clear selection", "Clear 1 selected item")
	if !h.Focused("Items") || query.Peek() != "xyz" || changes != 0 {
		t.Fatal("updates disturbed the active search")
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(0, ui.KeyBackspace)
	if query.Peek() != "" || !slices.Equal(ids.Peek(), []string{"missing"}) {
		t.Fatal("editing the query changed the selection")
	}
	h.Key(0, ui.KeyEscape)
	if !h.MustAccessByRole(ui.RoleComboBox, "Items").Expanded {
		t.Fatal("dismissing the tooltip closed the picker")
	}
	h.MoveTo(ui.Point{})
	h.Frame()
	if _, ok := h.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatal("hover tooltip remained after the pointer left")
	}
	h.Key(0, ui.KeyEscape)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Clear selection") {
		t.Fatal("Tab did not focus clear")
	}
	h.MustAccessByRole(ui.RoleTooltip, "Clear 1 selected item")
	ids.Set([]string{"a", "missing"})
	check("Clear selection", "Clear all 2 selected items")
	h.MustAccessByRole(ui.RoleTooltip, "Clear all 2 selected items")
	h.Key(0, ui.KeyEnter)
	if _, ok := h.AccessByRole(ui.RoleButton, "Clear selection"); ok || len(ids.Peek()) != 0 || changes != 1 {
		t.Fatalf("after clear: button=%v ids=%v changes=%d", ok, ids.Peek(), changes)
	}
}

func TestPopupMultiClearHintOnlyOnTrigger(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"claude", "kimi"}, slices.Equal)
	query := ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{
			Label: prop.Str("Items"), Query: query, PopupSearch: true, Clearable: true,
		}})
	}, testkit.WithSize(480, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	trigger := h.MustAccessByRole(ui.RoleButton, "Clear selection")
	if trigger.Description != "Clear all 2 selected items" {
		t.Fatalf("trigger clear = %+v", trigger)
	}
	h.MoveTo(trigger.Bounds.Center())
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Clear all 2 selected items")
	h.MoveTo(ui.Point{})
	h.MustClickRole(ui.RolePopUpButton, "Items")
	h.Type("xyz")
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleButton && a.Name == "Clear selection" && a.Description == "" {
			h.MoveTo(a.Bounds.Center())
			h.Advance(time.Second)
			h.MustAccessByRole(ui.RoleTooltip, "Clear selection")
			h.ClickAt(a.Bounds.Center())
			if query.Peek() != "" || !slices.Equal(ids.Peek(), []string{"claude", "kimi"}) {
				t.Fatalf("popup clear: query=%q ids=%v", query.Peek(), ids.Peek())
			}
			return
		}
	}
	t.Fatal("missing separate query clear action")
}

func TestClearHintWithoutSearchableMulti(t *testing.T) {
	for _, mode := range []string{"searchable single", "plain multi"} {
		t.Run(mode, func(t *testing.T) {
			ids := ui.NewSignalFunc([]string{"claude", "kimi"}, slices.Equal)
			id := ui.NewSignal("claude")
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				opts := picker.SelectOptions{Label: prop.Str("Items"), Clearable: true}
				if mode == "searchable single" {
					opts.Query = query
					picker.Select(id, providerChoices(), opts)
				} else {
					picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{SelectOptions: opts})
				}
			}, testkit.WithSize(480, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			btn := h.MustAccessByRole(ui.RoleButton, "Clear selection")
			if btn.Description != "" {
				t.Fatalf("unexpected count description: %q", btn.Description)
			}
			h.MoveTo(btn.Bounds.Center())
			h.Advance(time.Second)
			h.MustAccessByRole(ui.RoleTooltip, "Clear selection")
		})
	}
}

func TestSearchableMultiClearHintStaysStableOnReorder(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"claude", "kimi"}, slices.Equal)
	query := ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, providerChoices(), picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{
			Label: prop.Str("Items"), Query: query, Clearable: true,
		}})
	}, testkit.WithSize(480, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	button := h.MustAccessByRole(ui.RoleButton, "Clear selection")
	h.MoveTo(button.Bounds.Center())
	h.Advance(time.Second)
	for range 100 {
		next := slices.Clone(ids.Peek())
		slices.Reverse(next)
		ids.Set(next)
		h.Frame()
		h.MustAccessByRole(ui.RoleTooltip, "Clear all 2 selected items")
	}
	h.MoveTo(ui.Point{})
	h.Advance(time.Second)
	h.AssertClean()
	pickerIdle(t, h)
}
