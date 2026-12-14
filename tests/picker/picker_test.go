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

func pickerChoices() []picker.SelectOption {
	return []picker.SelectOption{
		{ID: "a", Label: "Same", Group: "Group A"},
		{ID: "locked", Label: "Locked", Group: "Group A", Disabled: true},
		{ID: "b", Label: "Same", Group: "Group B"},
		{ID: "c", Label: "Gamma", Group: "Group B", Description: "A detailed choice"},
	}
}

func pickerClickRole(t *testing.T, tt *ui.Tester, role ui.AccessRole, name string) {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing role %v %q", role, name)
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W/2, Y: a.Bounds.Y + a.Bounds.H/2})
}

func TestSelectNativeSingleGroupsAndClear(t *testing.T) {
	selected := ui.NewSignal("a")
	disabled := ui.NewSignal(false)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			picker.Select(selected, pickerChoices(), picker.SelectOptions{
				Label:     prop.Str("Choice"),
				Clearable: true,
				OnChange:  func() { changes++ },
			}).Disabled(disabled)
			ui.Button("Next")
		})
	}, testkit.WithSize(320, 400))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "b" || changes != 1 {
		t.Fatalf("skip disabled/duplicate labels selected=%s changes=%d", selected.Peek(), changes)
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEscape)
	if selected.Peek() != "b" || changes != 1 {
		t.Fatal("highlight/cancel committed")
	}

	h.MustClick("清空选择")
	if selected.Peek() != "" || changes != 2 {
		t.Fatalf("clear %q %d", selected.Peek(), changes)
	}

	disabled.Set(true)
	h.Frame()
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if selected.Peek() != "" || changes != 2 {
		t.Fatal("disabled changed value")
	}
}

func TestSelectSearchDraftAndMultiConfirmation(t *testing.T) {
	for _, multi := range []bool{false, true} {
		single := ui.NewSignal("a")
		ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
		query := ui.NewSignal("")
		changes := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				o := picker.SelectOptions{
					Label:     prop.Str("Choice"),
					Query:     query,
					Clearable: true,
					OnChange:  func() { changes++ },
				}
				if multi {
					picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o, Removable: true})
				} else {
					picker.Select(single, pickerChoices(), o)
				}
			})
		}, testkit.WithSize(320, 440))

		pickerClickRole(t, h.Tester, ui.RoleGroup, "Choice")
		h.Type("Gamma")
		if single.Peek() != "a" || !slices.Equal(ids.Peek(), []string{"a"}) || changes != 0 {
			t.Fatal("typing chose a value")
		}
		h.Key(0, ui.KeyEscape)
		if query.Peek() != "" || single.Peek() != "a" || !slices.Equal(ids.Peek(), []string{"a"}) || changes != 0 {
			t.Fatalf("multi=%v: dismiss query=%q single=%q ids=%v changes=%d", multi, query.Peek(), single.Peek(), ids.Peek(), changes)
		}
		h.Type("Gamma")
		h.Key(0, ui.KeyEnter)
		if multi {
			if !slices.Equal(ids.Peek(), []string{"a", "c"}) || changes != 1 {
				t.Fatalf("multi %+v changes=%d", ids.Peek(), changes)
			}
			if a, _ := h.AccessByRole(ui.RoleComboBox, "Choice"); !a.Expanded {
				t.Fatal("multi closed after choice")
			}
			if _, hasSingleRemove := h.AccessByRole(ui.RoleButton, "移除 Same"); hasSingleRemove {
				t.Fatal("trigger tag unexpectedly exposed per-chip remove button")
			}
			h.Key(0, ui.KeyEscape)
			h.MustClick("清空选择")
			if len(ids.Peek()) != 0 || changes != 2 {
				t.Fatalf("clear ids=%v changes=%d", ids.Peek(), changes)
			}
		} else if single.Peek() != "c" || changes != 1 {
			t.Fatalf("single=%s changes=%d", single.Peek(), changes)
		}
	}
}

func TestSearchableSelectClearsQueryOnDismiss(t *testing.T) {
	for _, mode := range []string{"escape", "outside", "arrow", "tab"} {
		t.Run(mode, func(t *testing.T) {
			ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
			query := ui.NewSignal("")
			changes := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
					ui.Button("Outside")
					picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{
							Label:     prop.Str("Choice"),
							Query:     query,
							Clearable: true,
							OnChange:  func() { changes++ },
						},
					})
				})
			}, testkit.WithSize(440, 400))

			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
			h.Type("no-match")
			if query.Peek() != "no-match" || !h.HasText("没有匹配项") {
				t.Fatalf("search did not filter the open list: %q", query.Peek())
			}
			switch mode {
			case "escape":
				h.Key(0, ui.KeyEscape)
			case "tab":
				h.Key(0, ui.KeyTab)
			case "outside":
				h.MustClick("Outside")
			case "arrow":
				h.MustClick("展开或收起选项")
			}
			field, _ := h.AccessByRole(ui.RoleComboBox, "Choice")
			if field.Expanded || query.Peek() != "" || !h.HasText("Same") || !slices.Equal(ids.Peek(), []string{"a"}) || changes != 0 {
				t.Fatalf("dismiss expanded=%v query=%q ids=%v changes=%d", field.Expanded, query.Peek(), ids.Peek(), changes)
			}
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
			if !h.HasText("Gamma") || h.HasText("没有匹配项") {
				t.Fatal("reopened popup did not show the full list")
			}
		})
	}
}

func TestSelectRetainsUnknownAndUnavailableSelections(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"missing", "locked"}, slices.Equal)
	query := ui.NewSignal("")
	loading := ui.NewSignal(true)
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, pickerChoices(), picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{
				Label:         prop.Str("Choice"),
				Query:         query,
				Loading:       loading.Get,
				MissingLabels: func() map[string]string { return map[string]string{"missing": "Original name"} },
			},
			Removable: true,
		})
	}, testkit.WithSize(320, 400))

	if !h.HasText("Original name") {
		t.Fatal("lost out-of-catalog label")
	}
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(ids.Peek(), []string{"missing", "locked"}) {
		t.Fatal("loading changed selection")
	}
	loading.Set(false)
	h.Frame()
	h.Key(0, ui.KeyEscape)
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
	h.Type("no-match")
	if !h.HasText("没有匹配项") {
		t.Fatal("missing empty status")
	}
	h.Key(0, ui.KeyEnter)
	h.Key(0, ui.KeyEscape)
	if !slices.Equal(ids.Peek(), []string{"missing", "locked"}) {
		t.Fatal("unmatched query created/replaced a value")
	}
}

func TestSelectClearAndSearchShareValueAnchor(t *testing.T) {
	var anchors []float32
	for _, search := range []bool{false, true} {
		selected := ui.NewSignal("openai")
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
				o := picker.SelectOptions{Label: prop.Str("Choice"), Clearable: true}
				if search {
					o.Query = query
				}
				picker.Select(selected, []picker.SelectOption{{ID: "openai", Label: "OpenAI"}}, o)
			})
		}, testkit.WithSize(520, 120))
		text := h.MustFind("OpenAI")
		anchors = append(anchors, text.X)
		clearBtn := h.MustFind("清空选择")
		arrow := h.MustFind("展开或收起选项")
		if arrow.X <= clearBtn.X {
			t.Fatalf("search=%v: clear=%v arrow=%v", search, clearBtn, arrow)
		}
		h.MustClick("清空选择")
		if selected.Peek() != "" {
			t.Fatal("clear did not clear original value")
		}
	}
	if anchors[0] != anchors[1] {
		t.Fatalf("value starts differ: %v", anchors)
	}
}

func TestSelectRejectsStaleKeyboardConfirmation(t *testing.T) {
	for _, replacement := range []string{"removed", "disabled", "loading", "error"} {
		t.Run(replacement, func(t *testing.T) {
			selected := ui.NewSignal("a")
			changes := 0
			choices := pickerChoices()
			loading := ui.NewSignal(false)
			errText := ui.NewSignal("")
			h := testkit.New(t, func() {
				picker.Select(selected, func() []picker.SelectOption { return choices }, picker.SelectOptions{
					Label:    prop.Str("Choice"),
					Loading:  loading.Get,
					Error:    errText.Get,
					OnChange: func() { changes++ },
				})
			}, testkit.WithSize(320, 400))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Key(0, ui.KeyDown) // Highlight b, skipping the disabled row.
			switch replacement {
			case "removed":
				choices = choices[:2]
			case "disabled":
				choices[2].Disabled = true
			case "loading":
				loading.Set(true)
			case "error":
				errText.Set("Unavailable")
			}
			h.Key(0, ui.KeyEnter)
			if selected.Peek() != "a" || changes != 0 {
				t.Fatalf("stale confirmation selected %q (%d callbacks)", selected.Peek(), changes)
			}

			choices = pickerChoices()
			loading.Set(false)
			errText.Set("")
			h.Frame()
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Key(0, ui.KeyDown)
			choices[0], choices[2] = choices[2], choices[0]
			h.Key(0, ui.KeyEnter)
			if selected.Peek() != "b" || changes != 1 {
				t.Fatalf("current candidate selected %q (%d callbacks), want b once", selected.Peek(), changes)
			}
		})
	}
}
