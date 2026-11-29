package picker_test

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func TestMultiSelectLabelsFollowHostEdits(t *testing.T) {
	for _, tc := range []struct {
		name             string
		popup, removable bool
	}{
		{name: "summary"}, {name: "tags", removable: true},
		{name: "popup-summary", popup: true}, {name: "popup-tags", popup: true, removable: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			choices := []picker.SelectOption{
				{ID: "a", Label: "First", Icon: icons.Check()}, {ID: "a", Label: "Second"},
				{ID: "blank"}, {ID: "locked", Label: "Locked", Disabled: true},
				{ID: "p", Label: "Pine"}, {ID: "q", Label: "Quartz"}, {ID: "r", Label: "Reed"},
				{ID: "z", Label: "Zinc"}, {ID: "extra", Label: "Extra"},
			}
			ids := []string{"z", "saved", "a", "blank", "absent", "locked", "p", "q", "r"}
			missing := map[string]string{"saved": "Archived", "blank": "Obsolete", "absent": ""}
			query, changes := "", 0
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label: "Choices", Placeholder: "Choose items", Query: &query, PopupSearch: tc.popup,
						MissingLabels: missing, Disabled: disabled, OnChange: func() { changes++ },
					},
					Removable: tc.removable,
				})
			}, 960, 240)
			tt.SetLocale("en")
			tt.Frame()

			role := ui.RoleComboBox
			if tc.popup {
				role = ui.RolePopUpButton
			}
			check := func(want ...string) {
				t.Helper()
				node, ok := tt.AccessByRole(role, "Choices")
				if !ok {
					t.Fatal("missing Choices trigger")
				}
				summary := node.Description
				if tc.popup {
					summary = node.Value
				}
				if summary != strings.Join(want, ", ") {
					t.Fatalf("accessible summary = %q, want labels %q", summary, want)
				}
				if tc.removable {
					var labels []string
					for _, a := range tt.AccessAll() {
						if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Remove ") {
							t.Errorf("trigger chip unexpectedly exposed per-chip remove button %q", a.Name)
						}
						if a.Role == ui.RoleText && a.Name != "Choose items" {
							labels = append(labels, a.Name)
						}
					}
					var wantVisible []string
					for _, w := range want {
						if w != "" {
							wantVisible = append(wantVisible, w)
						}
					}
					if !slices.Equal(labels, wantVisible) {
						t.Errorf("chip labels = %q, want %q", labels, wantVisible)
					}
				}
				placeholder := node.Placeholder == "Choose items"
				if tc.popup {
					placeholder = tt.HasText("Choose items")
				}
				if placeholder != (len(want) == 0) {
					t.Errorf("placeholder visible = %t for labels %q", placeholder, want)
				}
			}

			check("Zinc", "Archived", "First", "", "absent", "Locked", "Pine", "Quartz", "Reed")
			if tc.removable {
				checkDuplicateIconEdits(t, tt, &choices[0], &choices[1])
			}
			ids[0], ids[2] = ids[2], ids[0]
			ids[6] = "extra"
			choices[0], choices[1] = choices[1], choices[0]
			choices[7].Label = "Zinc alloy"
			choices[5].ID = "absent"
			missing["saved"] = "Renamed"
			tt.Frame()
			check("Second", "Renamed", "Zinc alloy", "", "Quartz", "Locked", "Extra", "q", "Reed")

			if tc.removable {
				disabled = true
				tt.Frame()
				for _, a := range tt.AccessAll() {
					if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Remove ") {
						t.Fatalf("unexpected trigger removal action %q", a.Name)
					}
				}
				pickerClickRole(t, tt, role, "Choices")
				if changes != 0 || ids[0] != "a" {
					t.Fatalf("disabled trigger interaction changed ids=%q, callbacks=%d", ids, changes)
				}
				disabled = false
				tt.Frame()
				// Deselecting an item happens inside the popup rather than via per-chip trigger buttons.
				pickerClickRole(t, tt, role, "Choices")
				if tc.popup {
					pickerClickRole(t, tt, ui.RoleOption, "Second")
					tt.Key(0, ui.KeyEscape)
				} else {
					tt.Key(0, ui.KeyDown)
					tt.Key(0, ui.KeyEnter)
					tt.Key(0, ui.KeyEscape)
				}
				if want := []string{"saved", "z", "blank", "absent", "locked", "extra", "q", "r"}; !slices.Equal(ids, want) || changes != 1 {
					t.Fatalf("popup toggle returned ids=%q, callbacks=%d", ids, changes)
				}
				check("Renamed", "Zinc alloy", "", "Quartz", "Locked", "Extra", "q", "Reed")
			}
			ids = []string{"blank"}
			tt.Frame()
			check("")
			ids = nil
			tt.Frame()
			check()
		})
	}
}

func checkDuplicateIconEdits(t *testing.T, tt *ui.Tester, first, later *picker.SelectOption) {
	t.Helper()
	before := bytes.Clone(tt.Image().Pix)
	later.Icon = icons.X()
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("later duplicate changed the selected icon")
	}
	first.Icon = later.Icon
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("changing the first matching icon did not repaint the selection")
	}
}

func TestSearchableSelectSelectedIcon(t *testing.T) {
	for _, tc := range []struct {
		name  string
		popup bool
		role  ui.Role
	}{
		{"inline", false, ui.RoleComboBox},
		{"popup", true, ui.RolePopUpButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var choices []picker.SelectOption
			selected, query := "", ""
			tt := ui.NewTester(func(c *ui.Context) {
				picker.Select(c, &selected, choices, picker.SelectOptions{
					Label: "Choice", Query: &query, PopupSearch: tc.popup, Placeholder: "Choose an item",
				})
			}, 320, 100)
			tt.Frame()
			empty := bytes.Clone(tt.Image().Pix)
			choices = []picker.SelectOption{{ID: "a", Label: "First", Icon: icons.Check()}, {ID: "a", Label: "Later"}}
			selected = "a"
			tt.Frame()
			node, ok := tt.AccessByRole(tc.role, "Choice")
			summary := node.Description
			if tc.popup {
				summary = node.Value
			}
			if !ok || summary != "First" {
				t.Fatalf("accessible selection = %q, want First", summary)
			}
			checkDuplicateIconEdits(t, tt, &choices[0], &choices[1])
			selected = ""
			tt.Frame()
			if !bytes.Equal(empty, tt.Image().Pix) {
				t.Fatal("clearing the selection did not restore the empty field")
			}
		})
	}
}

func TestMultiSelectPopupSearchKeepsFullSelectionDuringFiltering(t *testing.T) {
	choices := []picker.SelectOption{{ID: "x", Label: "First"}, {ID: "x", Label: "Other"}, {ID: "y", Label: "Locked", Disabled: true}}
	ids, query := []string{"y", "x", "absent"}, ""
	tt := ui.NewTester(func(c *ui.Context) {
		picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{
			Label: "Choices", Query: &query, PopupSearch: true, SearchPlaceholder: "Filter choices",
		}})
	}, 400, 320)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Choices")
	tt.Type("Locked")
	row, ok := tt.AccessByRole(ui.RoleOption, "Locked")
	if !ok || !row.Disabled || !row.Selected {
		t.Fatalf("filtered option = %+v", row)
	}
	tt.Key(0, ui.KeyEnter)
	choices[0].Label = "Current"
	tt.Frame()
	node, ok := tt.AccessByRole(ui.RolePopUpButton, "Choices")
	if !ok || !node.Expanded || node.Value != "Locked, Current, absent" || query != "Locked" {
		t.Fatalf("filtered trigger = %+v, query=%q", node, query)
	}
	tt.Key(0, ui.KeyEscape)
	if query != "" || !slices.Equal(ids, []string{"y", "x", "absent"}) {
		t.Fatalf("dismissal returned query=%q, ids=%q", query, ids)
	}
}

func TestMultiSelectSummaryPreservesRepeatedValues(t *testing.T) {
	choices := []picker.SelectOption{{ID: "a", Label: "First A"}, {ID: "a", Label: "Later A"}}
	for _, name := range []string{"B", "C", "D", "E", "F", "G", "H", "I"} {
		choices = append(choices, picker.SelectOption{ID: name, Label: name})
	}
	ids := slices.Repeat([]string{"I", "a", "missing"}, 100)
	tt := ui.NewTester(func(c *ui.Context) {
		picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{Label: "Choices"},
		})
	}, 360, 120)
	for _, count := range []int{100, 8, 1, 100} {
		ids = ids[:3*count]
		tt.Frame()
		a, ok := tt.AccessByRole(ui.RoleComboBox, "Choices")
		want := strings.Join(slices.Repeat([]string{"I", "First A", "missing"}, count), ", ")
		if !ok || a.Description != want {
			t.Fatalf("%d IDs: accessible summary = %q, want %q", len(ids), a.Description, want)
		}
	}
}

func BenchmarkMultiSelectTailSelection(b *testing.B) {
	choices := make([]picker.SelectOption, 4096)
	for i := range choices {
		id := strconv.Itoa(i)
		choices[i] = picker.SelectOption{ID: id, Label: "Item " + id}
	}
	for _, count := range []int{2, 128, 256, 257} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			ids, names := make([]string, count), make([]string, count)
			for i := range ids {
				choice := choices[len(choices)-1-i]
				ids[i], names[i] = choice.ID, choice.Label
			}
			tt := ui.NewTester(func(c *ui.Context) {
				picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{Label: "Choices"},
				})
			}, 640, 240)
			tt.Frame()
			if node, ok := tt.AccessByRole(ui.RoleComboBox, "Choices"); !ok || node.Description != strings.Join(names, ", ") {
				b.Fatal("missing ordered selection summary")
			}
			b.ReportAllocs()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}
