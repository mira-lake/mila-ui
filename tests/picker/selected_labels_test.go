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

func TestMultiSelectPopupRemovesUnavailableAndDisabledSelections(t *testing.T) {
	for _, tc := range []struct {
		name  string
		popup bool
		role  ui.Role
	}{
		{"inline", false, ui.RoleComboBox},
		{"popup-search", true, ui.RolePopUpButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			choices := []picker.SelectOption{
				{ID: "a", Label: "Alpha"},
				{ID: "locked", Label: "Locked", Disabled: true},
				{ID: "b", Label: "Beta"},
			}
			ids := []string{"a", "missing", "locked"}
			other := []string{"missing", "b"}
			active := &ids
			query := ""
			changes := 0
			disabled := false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(320).Disabled(disabled).Children(func() {
					picker.MultiSelect(c, active, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:         "Choices",
							Query:         &query,
							PopupSearch:   tc.popup,
							Clearable:     false,
							MissingLabels: map[string]string{"missing": "Archived"},
							OnChange:      func() { changes++ },
						},
						Removable: true,
					})
				})
			}, 400, 420)
			tt.SetLocale("en")
			tt.Frame()

			// Closed trigger exposes no per-chip remove buttons and no clear button.
			for _, a := range tt.AccessAll() {
				if a.Role == ui.RoleButton && (strings.HasPrefix(a.Name, "Remove ") || a.Name == "Clear selection") {
					t.Fatalf("closed trigger exposed unexpected button %q", a.Name)
				}
			}

			pickerClickRole(t, tt, tc.role, "Choices")
			// Filtering options must not hide unavailable selected removal controls.
			tt.Type("Alpha")
			if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Alpha"); ok {
				t.Fatal("enabled catalog option should be toggled from its option row, not unavailable chip strip")
			}
			removeMissing, ok := tt.AccessByRole(ui.RoleButton, "Remove Archived")
			if !ok || removeMissing.Offscreen {
				t.Fatalf("missing remove button for out-of-catalog ID: %+v", removeMissing)
			}
			removeLocked, ok := tt.AccessByRole(ui.RoleButton, "Remove Locked")
			if !ok || removeLocked.Offscreen {
				t.Fatalf("missing remove button for disabled ID: %+v", removeLocked)
			}

			// Rebinding the target slice between press and release must not mutate the new binding.
			mx, my := removeMissing.Bounds.X+removeMissing.Bounds.W/2, removeMissing.Bounds.Y+removeMissing.Bounds.H/2
			tt.Press(mx, my)
			active = &other
			tt.Release(mx, my)
			if !slices.Equal(ids, []string{"a", "missing", "locked"}) || !slices.Equal(other, []string{"missing", "b"}) || changes != 0 {
				t.Fatalf("late release after rebind mutated selections: ids=%v other=%v changes=%d", ids, other, changes)
			}
			active = &ids
			tt.Frame()

			// Disabling an ancestor mid-press must reject late release.
			removeMissing, _ = tt.AccessByRole(ui.RoleButton, "Remove Archived")
			mx, my = removeMissing.Bounds.X+removeMissing.Bounds.W/2, removeMissing.Bounds.Y+removeMissing.Bounds.H/2
			tt.Press(mx, my)
			disabled = true
			tt.Release(mx, my)
			if !slices.Equal(ids, []string{"a", "missing", "locked"}) || changes != 0 {
				t.Fatalf("late release while disabled mutated ids=%v changes=%d", ids, changes)
			}
			disabled = false
			tt.Frame()

			// Re-open after disabled dismissal and remove missing via pointer click.
			pickerClickRole(t, tt, tc.role, "Choices")
			pickerClickRole(t, tt, ui.RoleButton, "Remove Archived")
			if !slices.Equal(ids, []string{"a", "locked"}) || changes != 1 {
				t.Fatalf("after removing missing: ids=%v changes=%d", ids, changes)
			}
			if node, _ := tt.AccessByRole(tc.role, "Choices"); !node.Expanded {
				t.Fatal("removing unavailable ID closed popup")
			}

			// Remove disabled ID via keyboard focus + Enter.
			focusedRemove := false
			for range 6 {
				tt.Key(0, ui.KeyTab)
				if btn, ok := tt.AccessByRole(ui.RoleButton, "Remove Locked"); ok && btn.Focused {
					focusedRemove = true
					break
				}
			}
			if !focusedRemove {
				t.Fatal("Remove Locked button was not reachable via keyboard Tab")
			}
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(ids, []string{"a"}) || changes != 2 {
				t.Fatalf("after keyboard removing disabled ID: ids=%v changes=%d", ids, changes)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Locked"); ok {
				t.Fatal("removed disabled chip remained rendered")
			}
		})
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

func TestMultiSelectPopupThresholdDuplicatesAndOrder(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "c1", Label: "One"},
		{ID: "c2", Label: "Two"},
		{ID: "c3", Label: "Three"},
		{ID: "c4", Label: "Four"},
		{ID: "c5", Label: "Five"},
		{ID: "c6", Label: "Six"},
		{ID: "c7", Label: "Seven"},
		{ID: "c8", Label: "Eight"},
		{ID: "c9", Label: "Nine"},
		{ID: "d1", Label: "Locked One", Disabled: true},
		{ID: "d2", Label: "Locked Two", Disabled: true},
	}
	missing := map[string]string{
		"m1": "Archived One",
		"m2": "Archived Two",
	}

	// Reference oracle for unavailable chip labels in first-seen order and selected rows.
	oracleUnavailable := func(ids []string) []string {
		var out []string
		var seen []string
		for _, id := range ids {
			if slices.Contains(seen, id) {
				continue
			}
			var found *picker.SelectOption
			for i := range choices {
				if choices[i].ID == id {
					found = &choices[i]
					break
				}
			}
			if found != nil && !found.Disabled {
				continue
			}
			seen = append(seen, id)
			switch {
			case found != nil:
				out = append(out, "Remove "+found.Label)
			case missing[id] != "":
				out = append(out, "Remove "+missing[id])
			default:
				out = append(out, "Remove "+id)
			}
		}
		return out
	}

	cases := []struct {
		name string
		ids  []string
	}{
		// 8 items: linear path with missing, disabled, and duplicate entries.
		{"len-8", []string{"m2", "c1", "d1", "m2", "c2", "ghost", "d1", "c3"}},
		// 9 items: crosses >8 map threshold; adds a second disabled and missing item + duplicate.
		{"len-9", []string{"m2", "c1", "d1", "m2", "c2", "ghost", "d1", "c3", "m1"}},
		// 12 items: repeated enabled/disabled/missing IDs in non-sorted order.
		{"len-12", []string{"ghost", "c9", "d2", "m1", "c9", "d1", "ghost", "m2", "d2", "c4", "c5", "m1"}},
		// Shrink back to 9 with c9 removed: verifies reused map clears stale IDs cleanly.
		{"shrink-9-dropped", []string{"c1", "c2", "c3", "c4", "c5", "c6", "c7", "c8", "d2"}},
		// Shrink back to 8: switches back to linear path with no stale selection.
		{"shrink-8", []string{"c1", "d1", "c2", "m1", "c3", "c4", "c5", "c6"}},
	}

	for _, mode := range []struct {
		name  string
		popup bool
		role  ui.Role
	}{
		{"inline", false, ui.RoleComboBox},
		{"popup-search", true, ui.RolePopUpButton},
	} {
		t.Run(mode.name, func(t *testing.T) {
			var ids []string
			query := ""
			tt := ui.NewTester(func(c *ui.Context) {
				picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:         "Choices",
						Query:         &query,
						PopupSearch:   mode.popup,
						MissingLabels: missing,
					},
				})
			}, 480, 560)
			tt.SetLocale("en")
			pickerClickRole(t, tt, mode.role, "Choices")

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					ids = slices.Clone(tc.ids)
					tt.Frame()

					// Check every option row's selected state against linear oracle.
					for _, choice := range choices {
						row, ok := tt.AccessByRole(ui.RoleOption, choice.Label)
						if !ok {
							t.Fatalf("missing option row %q", choice.Label)
						}
						wantSel := slices.Contains(ids, choice.ID)
						if row.Selected != wantSel {
							t.Fatalf("option %q selected=%t, want %t (ids=%v)", choice.ID, row.Selected, wantSel, ids)
						}
					}

					// Check unavailable remove chips appear deduplicated in exact ids order.
					var gotRemove []string
					for _, a := range tt.AccessAll() {
						if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Remove ") {
							gotRemove = append(gotRemove, a.Name)
						}
					}
					wantRemove := oracleUnavailable(ids)
					if !slices.Equal(gotRemove, wantRemove) {
						t.Fatalf("unavailable chips = %q, want %q", gotRemove, wantRemove)
					}
				})
			}
		})
	}
}

func BenchmarkMultiSelectOpenPopupSelection(b *testing.B) {
	choices := make([]picker.SelectOption, 512)
	for i := range choices {
		id := strconv.Itoa(i)
		choices[i] = picker.SelectOption{ID: id, Label: "Option " + id, Disabled: i%64 == 0}
	}
	for _, popup := range []bool{false, true} {
		mode := "inline"
		role := ui.RoleComboBox
		if popup {
			mode = "popup-search"
			role = ui.RolePopUpButton
		}
		for _, count := range []int{128, 256, 257} {
			b.Run(mode+"/"+strconv.Itoa(count), func(b *testing.B) {
				const missingPairs = 8
				ids := make([]string, 0, count)
				for i := range count - 2*missingPairs {
					ids = append(ids, choices[len(choices)-1-i].ID)
				}
				for i := range missingPairs {
					m := "missing-" + strconv.Itoa(i)
					ids = append(ids, m, m)
				}
				if len(ids) != count {
					b.Fatalf("len(ids) = %d, want %d", len(ids), count)
				}
				query := ""
				tt := ui.NewTester(func(c *ui.Context) {
					picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:       "Choices",
							Query:       &query,
							PopupSearch: popup,
						},
					})
				}, 640, 480)
				node, ok := tt.AccessByRole(role, "Choices")
				if !ok {
					b.Fatal("missing trigger")
				}
				tt.ClickAt(node.Bounds.X+node.Bounds.W/2, node.Bounds.Y+node.Bounds.H/2)
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleListBox, ""); !ok {
					b.Fatal("popup listbox did not open")
				}
				b.ReportAllocs()
				for b.Loop() {
					tt.Frame()
				}
			})
		}
	}
}
