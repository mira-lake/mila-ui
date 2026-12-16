package picker_test

import (
	"bytes"
	"context"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestEmptySelectionWhileChoicesPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ready := make(chan struct{})
		ids := ui.NewSignalFunc([]string(nil), slices.Equal)
		h := testkit.New(t, func() {
			options := ui.NewAsync(nil, func(ctx context.Context, _ int) ([]picker.SelectOption, error) {
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-ready:
					return []picker.SelectOption{{ID: "a", Label: "Alpha"}}, nil
				}
			})
			picker.MultiSelect(ids, options, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{
				Label: prop.Str("Choices"), Placeholder: prop.Str("Choose"),
			}})
		})
		if got := h.MustAccessByRole(ui.RoleComboBox, "Choices").Placeholder; got != "Choose" {
			t.Errorf("empty picker placeholder while loading = %q", got)
		}
		ids.Set([]string{"a"})
		close(ready)
		synctest.Wait()
		h.Frame()
		if got := h.MustAccessByRole(ui.RoleComboBox, "Choices").Description; got != "Alpha" {
			t.Errorf("selection after loading = %q", got)
		}
	})
}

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
			choicesSig := ui.NewSignalFunc(choices, nil)
			ids := ui.NewSignalFunc([]string{"z", "saved", "a", "blank", "absent", "locked", "p", "q", "r"}, slices.Equal)
			missing := ui.NewSignalFunc(map[string]string{"saved": "Archived", "blank": "Obsolete", "absent": ""}, nil)
			query := ui.NewSignal("")
			changes := 0
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				picker.MultiSelect(ids, choicesSig, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:         prop.Str("Choices"),
						Placeholder:   prop.Str("Choose items"),
						Query:         query,
						PopupSearch:   tc.popup,
						MissingLabels: missing.Get,
						OnChange:      func() { changes++ },
					},
					Removable: tc.removable,
				}).Disabled(disabled)
			}, testkit.WithSize(960, 240))
			h.SetLocale("en")
			h.Frame()

			role := ui.RoleComboBox
			if tc.popup {
				role = ui.RolePopUpButton
			}
			check := func(want ...string) {
				t.Helper()
				node := h.MustAccessByRole(role, "Choices")
				summary := node.Description
				if tc.popup {
					summary = node.Value
				}
				if summary != strings.Join(want, ", ") {
					t.Fatalf("accessible summary = %q, want labels %q", summary, want)
				}
				if tc.removable {
					var labels []string
					for _, a := range h.AccessAll() {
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
					placeholder = h.HasText("Choose items")
				}
				if placeholder != (len(want) == 0) {
					t.Errorf("placeholder visible = %t for labels %q", placeholder, want)
				}
			}

			check("Zinc", "Archived", "First", "", "absent", "Locked", "Pine", "Quartz", "Reed")
			if tc.removable {
				checkDuplicateIconEdits(t, h.Tester, choicesSig, choices, 0, 1)
			}
			curIDs := slices.Clone(ids.Peek())
			curIDs[0], curIDs[2] = curIDs[2], curIDs[0]
			curIDs[6] = "extra"
			ids.Set(curIDs)
			choices[0], choices[1] = choices[1], choices[0]
			choices[7].Label = "Zinc alloy"
			choices[5].ID = "absent"
			choicesSig.Set(choices)
			m2 := maps.Clone(missing.Peek())
			m2["saved"] = "Renamed"
			missing.Set(m2)
			h.Frame()
			check("Second", "Renamed", "Zinc alloy", "", "Quartz", "Locked", "Extra", "q", "Reed")

			if tc.removable {
				disabled.Set(true)
				h.Frame()
				for _, a := range h.AccessAll() {
					if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Remove ") {
						t.Fatalf("unexpected trigger removal action %q", a.Name)
					}
				}
				pickerClickRole(t, h.Tester, role, "Choices")
				if changes != 0 || ids.Peek()[0] != "a" {
					t.Fatalf("disabled trigger interaction changed ids=%q, callbacks=%d", ids.Peek(), changes)
				}
				disabled.Set(false)
				h.Frame()
				pickerClickRole(t, h.Tester, role, "Choices")
				if tc.popup {
					pickerClickRole(t, h.Tester, ui.RoleListItem, "Second")
					h.Key(0, ui.KeyEscape)
				} else {
					h.Key(0, ui.KeyDown)
					h.Key(0, ui.KeyEnter)
					h.Key(0, ui.KeyEscape)
				}
				if want := []string{"saved", "z", "blank", "absent", "locked", "extra", "q", "r"}; !slices.Equal(ids.Peek(), want) || changes != 1 {
					t.Fatalf("popup toggle returned ids=%q, callbacks=%d", ids.Peek(), changes)
				}
				check("Renamed", "Zinc alloy", "", "Quartz", "Locked", "Extra", "q", "Reed")
			}
			ids.Set([]string{"blank"})
			h.Frame()
			check("")
			ids.Set(nil)
			h.Frame()
			check()
		})
	}
}

func checkDuplicateIconEdits(t *testing.T, tt *ui.Tester, sig *ui.Signal[[]picker.SelectOption], choices []picker.SelectOption, firstIdx, laterIdx int) {
	t.Helper()
	before := bytes.Clone(tt.Image().Pix)
	choices[laterIdx].Icon = icons.X()
	sig.Set(choices)
	tt.Frame()
	if !bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("later duplicate changed the selected icon")
	}
	choices[firstIdx].Icon = choices[laterIdx].Icon
	sig.Set(choices)
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("changing the first matching icon did not repaint the selection")
	}
}

func TestSearchableSelectSelectedIcon(t *testing.T) {
	for _, tc := range []struct {
		name  string
		popup bool
		role  ui.AccessRole
	}{
		{"inline", false, ui.RoleComboBox},
		{"popup", true, ui.RolePopUpButton},
	} {
		t.Run(tc.name, func(t *testing.T) {
			choices := ui.NewSignalFunc([]picker.SelectOption(nil), nil)
			selected := ui.NewSignal("")
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				picker.Select(selected, choices, picker.SelectOptions{
					Label:       prop.Str("Choice"),
					Query:       query,
					PopupSearch: tc.popup,
					Placeholder: prop.Str("Choose an item"),
				})
			}, testkit.WithSize(320, 100))
			h.Frame()
			empty := bytes.Clone(h.Image().Pix)
			list := []picker.SelectOption{{ID: "a", Label: "First", Icon: icons.Check()}, {ID: "a", Label: "Later"}}
			choices.Set(list)
			selected.Set("a")
			h.Frame()
			node := h.MustAccessByRole(tc.role, "Choice")
			summary := node.Description
			if tc.popup {
				summary = node.Value
			}
			if summary != "First" {
				t.Fatalf("accessible selection = %q, want First", summary)
			}
			checkDuplicateIconEdits(t, h.Tester, choices, list, 0, 1)
			selected.Set("")
			h.Frame()
			if !bytes.Equal(empty, h.Image().Pix) {
				t.Fatal("clearing the selection did not restore the empty field")
			}
		})
	}
}

func TestMultiSelectPopupSearchKeepsFullSelectionDuringFiltering(t *testing.T) {
	list := []picker.SelectOption{{ID: "x", Label: "First"}, {ID: "x", Label: "Other"}, {ID: "y", Label: "Locked", Disabled: true}}
	choices := ui.NewSignalFunc(list, nil)
	ids := ui.NewSignalFunc([]string{"y", "x", "absent"}, slices.Equal)
	query := ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, choices, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{
			Label:             prop.Str("Choices"),
			Query:             query,
			PopupSearch:       true,
			SearchPlaceholder: prop.Str("Filter choices"),
		}})
	}, testkit.WithSize(400, 320))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
	h.Type("Locked")
	row, ok := h.AccessByRole(ui.RoleListItem, "Locked")
	if !ok || !row.Disabled || !row.Selected {
		t.Fatalf("filtered option = %+v", row)
	}
	h.Key(0, ui.KeyEnter)
	list[0].Label = "Current"
	choices.Set(list)
	h.Frame()
	node, ok := h.AccessByRole(ui.RolePopUpButton, "Choices")
	if !ok || !node.Expanded || node.Value != "Locked, Current, absent" || query.Peek() != "Locked" {
		t.Fatalf("filtered trigger = %+v, query=%q", node, query.Peek())
	}
	h.Key(0, ui.KeyEscape)
	if query.Peek() != "" || !slices.Equal(ids.Peek(), []string{"y", "x", "absent"}) {
		t.Fatalf("dismissal returned query=%q, ids=%q", query.Peek(), ids.Peek())
	}
}

func TestPopupSearchChipTracksEmptyIDWhileOpen(t *testing.T) {
	choices := []picker.SelectOption{{ID: "", Label: "Raw"}, {ID: "a", Label: "Alpha"}}
	ids := ui.NewSignalFunc([]string{"", "a"}, slices.Equal)
	missing := ui.NewSignalFunc(map[string]string{"": "Saved"}, maps.Equal)
	query := ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{
				Label: prop.Str("Choices"), Query: query, PopupSearch: true, MissingLabels: missing.Get,
			},
			Removable: true,
		})
	}, testkit.WithSize(400, 360))
	h.SetLocale("en")
	h.Frame()
	pickerClickRole(t, h.Tester, ui.RoleText, "Raw")
	if node := h.MustAccessByRole(ui.RolePopUpButton, "Choices"); !node.Expanded || node.Value != "Saved, Alpha" || h.HasText("Raw") {
		t.Fatalf("opening via chip left stale selection: %+v", node)
	}
	missing.Set(map[string]string{"": "Renamed"})
	h.Frame()
	h.MustAccessByRole(ui.RoleButton, "Remove Renamed")
	if h.HasText("Saved") {
		t.Fatal("chip kept the previous fallback label")
	}
	h.Key(0, ui.KeyEscape)
	h.MustAccessByRole(ui.RoleText, "Raw")
}

func TestMultiSelectPopupRemovesUnavailableAndDisabledSelections(t *testing.T) {
	for _, tc := range []struct {
		name  string
		popup bool
		role  ui.AccessRole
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
			ids := ui.NewSignalFunc([]string{"a", "missing", "locked"}, slices.Equal)
			query := ui.NewSignal("")
			changes := 0
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(320)).Disabled(disabled).Children(func() {
					picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:         prop.Str("Choices"),
							Query:         query,
							PopupSearch:   tc.popup,
							Clearable:     false,
							MissingLabels: func() map[string]string { return map[string]string{"missing": "Archived"} },
							OnChange:      func() { changes++ },
						},
						Removable: true,
					})
				})
			}, testkit.WithSize(400, 420))
			h.SetLocale("en")
			h.Frame()

			for _, a := range h.AccessAll() {
				if a.Role == ui.RoleButton && (strings.HasPrefix(a.Name, "Remove ") || a.Name == "Clear selection") {
					t.Fatalf("closed trigger exposed unexpected button %q", a.Name)
				}
			}

			pickerClickRole(t, h.Tester, tc.role, "Choices")
			h.Type("Alpha")
			if _, ok := h.AccessByRole(ui.RoleButton, "Remove Alpha"); ok {
				t.Fatal("enabled catalog option should be toggled from its option row, not unavailable chip strip")
			}
			removeMissing := h.MustAccessByRole(ui.RoleButton, "Remove Archived")
			if removeMissing.Offscreen {
				t.Fatalf("missing remove button for out-of-catalog ID: %+v", removeMissing)
			}
			removeLocked := h.MustAccessByRole(ui.RoleButton, "Remove Locked")
			if removeLocked.Offscreen {
				t.Fatalf("missing remove button for disabled ID: %+v", removeLocked)
			}

			// Disabling an ancestor mid-press must reject late release.
			mp := ui.Point{X: removeMissing.Bounds.X + removeMissing.Bounds.W/2, Y: removeMissing.Bounds.Y + removeMissing.Bounds.H/2}
			h.Press(mp, 0)
			disabled.Set(true)
			h.Release(mp)
			h.Frame()
			if !slices.Equal(ids.Peek(), []string{"a", "missing", "locked"}) || changes != 0 {
				t.Fatalf("late release while disabled mutated ids=%v changes=%d", ids.Peek(), changes)
			}
			disabled.Set(false)
			h.Frame()

			pickerClickRole(t, h.Tester, tc.role, "Choices")
			pickerClickRole(t, h.Tester, ui.RoleButton, "Remove Archived")
			if !slices.Equal(ids.Peek(), []string{"a", "locked"}) || changes != 1 {
				t.Fatalf("after removing missing: ids=%v changes=%d", ids.Peek(), changes)
			}
			if node, _ := h.AccessByRole(tc.role, "Choices"); !node.Expanded {
				t.Fatal("removing unavailable ID closed popup")
			}

			focusedRemove := false
			for range 6 {
				h.Key(0, ui.KeyTab)
				if btn, ok := h.AccessByRole(ui.RoleButton, "Remove Locked"); ok && btn.Focused {
					focusedRemove = true
					break
				}
			}
			if !focusedRemove {
				t.Fatal("Remove Locked button was not reachable via keyboard Tab")
			}
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(ids.Peek(), []string{"a"}) || changes != 2 {
				t.Fatalf("after keyboard removing disabled ID: ids=%v changes=%d", ids.Peek(), changes)
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Remove Locked"); ok {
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
	base := slices.Repeat([]string{"I", "a", "missing"}, 100)
	ids := ui.NewSignalFunc(base, slices.Equal)
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{Label: prop.Str("Choices")},
		})
	}, testkit.WithSize(360, 120))
	for _, count := range []int{100, 8, 1, 100} {
		ids.Set(base[:3*count])
		h.Frame()
		a := h.MustAccessByRole(ui.RoleComboBox, "Choices")
		want := strings.Join(slices.Repeat([]string{"I", "First A", "missing"}, count), ", ")
		if a.Description != want {
			t.Fatalf("%d IDs: accessible summary = %q, want %q", len(ids.Peek()), a.Description, want)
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
			idsSlice, names := make([]string, count), make([]string, count)
			for i := range idsSlice {
				choice := choices[len(choices)-1-i]
				idsSlice[i], names[i] = choice.ID, choice.Label
			}
			ids := ui.NewSignalFunc(idsSlice, slices.Equal)
			h := testkit.New(b, func() {
				picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{Label: prop.Str("Choices")},
				})
			}, testkit.WithSize(640, 240))
			h.Frame()
			if node, ok := h.AccessByRole(ui.RoleComboBox, "Choices"); !ok || node.Description != strings.Join(names, ", ") {
				b.Fatal("missing ordered selection summary")
			}
			b.ReportAllocs()
			for b.Loop() {
				h.Frame()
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
		{"len-8", []string{"m2", "c1", "d1", "m2", "c2", "ghost", "d1", "c3"}},
		{"len-9", []string{"m2", "c1", "d1", "m2", "c2", "ghost", "d1", "c3", "m1"}},
		{"len-12", []string{"ghost", "c9", "d2", "m1", "c9", "d1", "ghost", "m2", "d2", "c4", "c5", "m1"}},
		{"shrink-9-dropped", []string{"c1", "c2", "c3", "c4", "c5", "c6", "c7", "c8", "d2"}},
		{"shrink-8", []string{"c1", "d1", "c2", "m1", "c3", "c4", "c5", "c6"}},
	}

	for _, mode := range []struct {
		name  string
		popup bool
		role  ui.AccessRole
	}{
		{"inline", false, ui.RoleComboBox},
		{"popup-search", true, ui.RolePopUpButton},
	} {
		t.Run(mode.name, func(t *testing.T) {
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:         prop.Str("Choices"),
						Query:         query,
						PopupSearch:   mode.popup,
						MissingLabels: func() map[string]string { return missing },
					},
				})
			}, testkit.WithSize(480, 560))
			h.SetLocale("en")
			pickerClickRole(t, h.Tester, mode.role, "Choices")

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					ids.Set(slices.Clone(tc.ids))
					h.Frame()

					for _, choice := range choices {
						row := h.MustAccessByRole(ui.RoleListItem, choice.Label)
						wantSel := slices.Contains(ids.Peek(), choice.ID)
						if row.Selected != wantSel {
							t.Fatalf("option %q selected=%t, want %t (ids=%v)", choice.ID, row.Selected, wantSel, ids.Peek())
						}
					}

					var gotRemove []string
					for _, a := range h.AccessAll() {
						if a.Role == ui.RoleButton && strings.HasPrefix(a.Name, "Remove ") {
							gotRemove = append(gotRemove, a.Name)
						}
					}
					wantRemove := oracleUnavailable(ids.Peek())
					if !slices.Equal(gotRemove, wantRemove) {
						t.Fatalf("unavailable chips = %q, want %q", gotRemove, wantRemove)
					}
				})
			}
		})
	}
}

func benchmarkMultiSelectChoices(n int) []picker.SelectOption {
	choices := make([]picker.SelectOption, n)
	for i := range choices {
		id := strconv.Itoa(i)
		choices[i] = picker.SelectOption{ID: id, Label: "Option " + id, Disabled: i%64 == 0}
	}
	return choices
}

func benchmarkMultiSelectIDs(choices []picker.SelectOption, count int) []string {
	const missingPairs = 8
	idsSlice := make([]string, 0, count)
	for i := range count - 2*missingPairs {
		idsSlice = append(idsSlice, choices[len(choices)-1-i].ID)
	}
	for i := range missingPairs {
		m := "missing-" + strconv.Itoa(i)
		idsSlice = append(idsSlice, m, m)
	}
	return idsSlice
}

func forMultiSelectBenchModes(b *testing.B, counts []int, fn func(b *testing.B, popup bool, count int)) {
	b.Helper()
	for _, popup := range []bool{false, true} {
		mode := "inline"
		if popup {
			mode = "popup-search"
		}
		for _, count := range counts {
			b.Run(mode+"/"+strconv.Itoa(count), func(b *testing.B) {
				fn(b, popup, count)
			})
		}
	}
}

func mountMultiSelectBench(b *testing.B, choices []picker.SelectOption, initialIDs []string, popup bool) (*testkit.Harness, *ui.Signal[[]string], ui.Point, ui.AccessRole) {
	b.Helper()
	role := ui.RoleComboBox
	if popup {
		role = ui.RolePopUpButton
	}
	ids := ui.NewSignalFunc(initialIDs, slices.Equal)
	query := ui.NewSignal("")
	h := testkit.New(b, func() {
		picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{
				Label:       prop.Str("Choices"),
				Query:       query,
				PopupSearch: popup,
			},
		})
	}, testkit.WithSize(640, 480))
	node := h.MustAccessByRole(role, "Choices")
	return h, ids, node.Bounds.Center(), role
}

func multiSelectSummary(h *testkit.Harness, role ui.AccessRole, popup bool) string {
	node := h.MustAccessByRole(role, "Choices")
	if popup {
		return node.Value
	}
	return node.Description
}

func runAlternatingBench(b *testing.B, apply func(alt bool), check func(alt bool)) {
	b.Helper()
	check(false)
	apply(true)
	check(true)
	apply(false)
	check(false)

	b.ReportAllocs()
	for i := 0; b.Loop(); i++ {
		apply(i&1 == 0)
	}
	check(b.N&1 == 1)
}

// BenchmarkMultiSelectOpenPopupSelection measures steady-state warm frames while
// the MultiSelect popup stays open with a fixed selection.
func BenchmarkMultiSelectOpenPopupSelection(b *testing.B) {
	choices := benchmarkMultiSelectChoices(512)
	forMultiSelectBenchModes(b, []int{128, 256, 257}, func(b *testing.B, popup bool, count int) {
		idsSlice := benchmarkMultiSelectIDs(choices, count)
		h, _, triggerPt, _ := mountMultiSelectBench(b, choices, idsSlice, popup)
		h.ClickAt(triggerPt)
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleList, ""); !ok {
			b.Fatal("popup listbox did not open")
		}
		b.ReportAllocs()
		for b.Loop() {
			h.Frame()
		}
	})
}

// BenchmarkMultiSelectOpenPopupSelectionChange times alternating live selection
// updates (ids.Set + h.Frame) while the popup stays open. Swapping Option 511
// <-> Option 1 exercises selection lookup, unavailable chips, summary, and
// visible row state without requiring off-screen rows to stay mounted.
func BenchmarkMultiSelectOpenPopupSelectionChange(b *testing.B) {
	choices := benchmarkMultiSelectChoices(512)
	forMultiSelectBenchModes(b, []int{128, 256, 257}, func(b *testing.B, popup bool, count int) {
		idsA := benchmarkMultiSelectIDs(choices, count)
		idsB := slices.Clone(idsA)
		idsB[0] = choices[1].ID
		if len(idsA) != count || len(idsB) != count || slices.Equal(idsA, idsB) {
			b.Fatalf("expected distinct %d-ID selection sets", count)
		}

		h, ids, triggerPt, role := mountMultiSelectBench(b, choices, idsA, popup)
		h.ClickAt(triggerPt)
		h.Frame()

		runAlternatingBench(b, func(alt bool) {
			if alt {
				ids.Set(idsB)
			} else {
				ids.Set(idsA)
			}
			h.Frame()
		}, func(alt bool) {
			if _, ok := h.AccessByRole(ui.RoleList, ""); !ok {
				b.Fatalf("popup listbox closed (alt=%t)", alt)
			}
			cur := ids.Peek()
			if slices.Contains(cur, "1") != alt || slices.Contains(cur, "511") == alt {
				b.Fatalf("selection model mismatch (alt=%t): has1=%t has511=%t", alt, slices.Contains(cur, "1"), slices.Contains(cur, "511"))
			}
			// Check top visible row and trigger summary rather than tail rows so
			// future popup virtualization remains compatible with this benchmark.
			if got := h.MustAccessByRole(ui.RoleListItem, "Option 1").Selected; got != alt {
				b.Fatalf("visible Option 1 selected=%t, want %t", got, alt)
			}
			wantPrefix := "Option 511, "
			if alt {
				wantPrefix = "Option 1, "
			}
			if summary := multiSelectSummary(h, role, popup); !strings.HasPrefix(summary, wantPrefix) {
				b.Fatalf("summary=%q, want prefix %q", summary, wantPrefix)
			}
		})
	})
}

// BenchmarkMultiSelectPopupOpen times opening a 512-option popup from the
// closed state; closing via Escape and open/close assertions run outside timing.
func BenchmarkMultiSelectPopupOpen(b *testing.B) {
	choices := benchmarkMultiSelectChoices(512)
	forMultiSelectBenchModes(b, []int{512}, func(b *testing.B, popup bool, _ int) {
		h, _, triggerPt, _ := mountMultiSelectBench(b, choices, benchmarkMultiSelectIDs(choices, 128), popup)
		checkOpen := func(want bool) {
			b.Helper()
			if _, ok := h.AccessByRole(ui.RoleList, ""); ok != want {
				b.Fatalf("popup open=%t, want %t", ok, want)
			}
		}

		checkOpen(false)
		for range 2 {
			h.ClickAt(triggerPt)
			checkOpen(true)
			if _, ok := h.AccessByRole(ui.RoleListItem, "Option 0"); !ok {
				b.Fatal("popup did not mount first visible option row")
			}
			h.Key(0, ui.KeyEscape)
			checkOpen(false)
		}

		b.ReportAllocs()
		for b.Loop() {
			h.ClickAt(triggerPt)
			b.StopTimer()
			checkOpen(true)
			h.Key(0, ui.KeyEscape)
			checkOpen(false)
			b.StartTimer()
		}
	})
}

func benchmarkSharedTreePair(parents, sharedLeaves int, shareAcrossParents bool) ([]picker.TreeSelectNode, []picker.TreeSelectNode) {
	leaves := make([]picker.TreeSelectNode, sharedLeaves)
	for i := range leaves {
		id := "leaf-" + strconv.Itoa(i)
		leaves[i] = picker.TreeSelectNode{ID: id, Label: "Leaf " + strconv.Itoa(i), Selectable: true}
	}
	makeRoots := func(firstLabel string) []picker.TreeSelectNode {
		roots := make([]picker.TreeSelectNode, parents)
		for i := range roots {
			label := "Branch " + strconv.Itoa(i)
			if i == 0 {
				label = firstLabel
			}
			var children []picker.TreeSelectNode
			if i == 0 || shareAcrossParents {
				children = leaves
			}
			roots[i] = picker.TreeSelectNode{ID: "p-" + strconv.Itoa(i), Label: label, Selectable: true, Children: children}
		}
		return roots
	}
	return makeRoots("Branch 0 A"), makeRoots("Branch 0 B")
}

// BenchmarkTreeSelectSharedSubtreeUpdate times live tree snapshot updates with
// the popup closed to isolate cloneTreeNodes in ui/picker/reactive.go.
// unique-control and shared-subtree share the same unique node count and cloned
// output tree; differing root-0 labels short-circuit equality and label lookup.
func BenchmarkTreeSelectSharedSubtreeUpdate(b *testing.B) {
	for _, tc := range []struct {
		name         string
		parents      int
		sharedLeaves int
		share        bool
	}{
		{name: "unique-control/128x256", parents: 128, sharedLeaves: 256, share: false},
		{name: "shared-subtree/128x256", parents: 128, sharedLeaves: 256, share: true},
		{name: "shared-subtree/256x256", parents: 256, sharedLeaves: 256, share: true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			nodesA, nodesB := benchmarkSharedTreePair(tc.parents, tc.sharedLeaves, tc.share)
			selected := ui.NewSignal("p-0")
			nodesSig := ui.NewSignalFunc(nodesA, nil)
			var state picker.TreeSelectState
			h := testkit.New(b, func() {
				picker.TreeSelect(selected, &state, nodesSig, picker.TreeSelectOptions{Label: prop.Str("Tree")})
			}, testkit.WithSize(420, 240))

			runAlternatingBench(b, func(alt bool) {
				if alt {
					nodesSig.Set(nodesB)
				} else {
					nodesSig.Set(nodesA)
				}
				h.Frame()
			}, func(alt bool) {
				want := "Branch 0 A"
				if alt {
					want = "Branch 0 B"
				}
				if got := h.MustAccessByRole(ui.RolePopUpButton, "Tree").Value; got != want {
					b.Fatalf("trigger value=%q, want %q", got, want)
				}
			})
		})
	}
}
