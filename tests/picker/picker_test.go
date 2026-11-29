package picker_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"slices"
	"testing"
)

func pickerChoices() []picker.SelectOption {
	return []picker.SelectOption{
		{ID: "a", Label: "Same", Group: "Group A"}, {ID: "locked", Label: "Locked", Group: "Group A", Disabled: true},
		{ID: "b", Label: "Same", Group: "Group B"}, {ID: "c", Label: "Gamma", Group: "Group B", Description: "A detailed choice"},
	}
}
func pickerClickRole(t *testing.T, tt *ui.Tester, role ui.Role, name string) {
	t.Helper()
	a, ok := tt.AccessByRole(role, name)
	if !ok {
		t.Fatalf("missing role %v %q", role, name)
	}
	tt.ClickAt(a.Bounds.X+a.Bounds.W/2, a.Bounds.Y+a.Bounds.H/2)
}
func TestSelectNativeSingleGroupsAndClear(t *testing.T) {
	selected := "a"
	disabled := false
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(280).Children(func() {
			c.Key("select")
			picker.Select(c, &selected, pickerChoices(), picker.SelectOptions{Label: "Choice", Clearable: true, Disabled: disabled, OnChange: func() { changes++ }})
			ui.Button(c, "Next")
		})
	}, 320, 400)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "b" || changes != 1 {
		t.Fatalf("skip disabled/duplicate labels selected=%s changes=%d", selected, changes)
	}
	pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEscape)
	if selected != "b" || changes != 1 {
		t.Fatal("highlight/cancel committed")
	}
	if err := tt.Click("清空选择"); err != nil {
		t.Fatal(err)
	}
	if selected != "" || changes != 2 {
		t.Fatalf("clear %q %d", selected, changes)
	}
	disabled = true
	tt.Frame()
	pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if selected != "" || changes != 2 {
		t.Fatal("disabled changed value")
	}
}
func TestSelectSearchDraftAndMultiConfirmation(t *testing.T) {
	for _, multi := range []bool{false, true} {
		single := "a"
		ids := []string{"a"}
		query := ""
		changes := 0
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Width(280).Children(func() {
				c.Key("select")
				o := picker.SelectOptions{Label: "Choice", Query: &query, Clearable: true, OnChange: func() { changes++ }}
				var field ui.Element
				if multi {
					field = picker.MultiSelect(c, &ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: o, Removable: true})
				} else {
					field = picker.Select(c, &single, pickerChoices(), o)
				}
				_ = field
			})
		}, 320, 440)
		pickerClickRole(t, tt, ui.RoleGroup, "Choice")
		tt.Type("Gamma")
		if single != "a" || !slices.Equal(ids, []string{"a"}) || changes != 0 {
			t.Fatal("typing chose a value")
		}
		tt.Key(0, ui.KeyEscape)
		if query != "" || single != "a" || !slices.Equal(ids, []string{"a"}) || changes != 0 {
			t.Fatalf("multi=%v: dismiss query=%q single=%q ids=%v changes=%d", multi, query, single, ids, changes)
		}
		tt.Type("Gamma")
		tt.Key(0, ui.KeyEnter)
		if multi {
			if !slices.Equal(ids, []string{"a", "c"}) || changes != 1 {
				t.Fatalf("multi %+v changes%d", ids, changes)
			}
			if a, _ := tt.AccessByRole(ui.RoleComboBox, "Choice"); !a.Expanded {
				t.Fatal("multi closed after choice")
			}
			if _, hasSingleRemove := tt.AccessByRole(ui.RoleButton, "移除 Same"); hasSingleRemove {
				t.Fatal("trigger tag unexpectedly exposed per-chip remove button")
			}
			tt.Key(0, ui.KeyEscape)
			if err := tt.Click("清空选择"); err != nil {
				t.Fatal(err)
			}
			if len(ids) != 0 || changes != 2 {
				t.Fatalf("clear ids=%v changes=%d", ids, changes)
			}
		} else if single != "c" || changes != 1 {
			t.Fatalf("single=%s changes=%d", single, changes)
		}
	}
}
func TestSearchableSelectClearsQueryOnDismiss(t *testing.T) {
	for _, mode := range []string{"escape", "outside", "arrow", "tab"} {
		t.Run(mode, func(t *testing.T) {
			ids := []string{"a"}
			query := ""
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(12).Children(func() {
					ui.Button(c, "Outside")
					picker.MultiSelect(c, &ids, pickerChoices(), picker.MultiSelectOptions{
						SelectOptions: picker.SelectOptions{Label: "Choice", Query: &query, Clearable: true, OnChange: func() { changes++ }},
					})
				})
			}, 440, 400)
			pickerClickRole(t, tt, ui.RoleComboBox, "Choice")
			tt.Type("no-match")
			if query != "no-match" || !tt.HasText("没有匹配项") {
				t.Fatalf("search did not filter the open list: %q", query)
			}
			switch mode {
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "tab":
				tt.Key(0, ui.KeyTab)
			case "outside":
				if err := tt.Click("Outside"); err != nil {
					t.Fatal(err)
				}
			case "arrow":
				if err := tt.Click("展开或收起选项"); err != nil {
					t.Fatal(err)
				}
			}
			field, _ := tt.AccessByRole(ui.RoleComboBox, "Choice")
			if field.Expanded || query != "" || !tt.HasText("Same") || !slices.Equal(ids, []string{"a"}) || changes != 0 {
				t.Fatalf("dismiss expanded=%v query=%q ids=%v changes=%d", field.Expanded, query, ids, changes)
			}
			pickerClickRole(t, tt, ui.RoleComboBox, "Choice")
			if !tt.HasText("Gamma") || tt.HasText("没有匹配项") {
				t.Fatal("reopened popup did not show the full list")
			}
		})
	}
}

func TestSelectRetainsUnknownAndUnavailableSelections(t *testing.T) {
	ids := []string{"missing", "locked"}
	query := ""
	loading := true
	tt := ui.NewTester(func(c *ui.Context) {
		picker.MultiSelect(c, &ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Label: "Choice", Query: &query, Loading: loading, MissingLabels: map[string]string{"missing": "Original name"}}, Removable: true})
	}, 320, 400)
	if !tt.HasText("Original name") {
		t.Fatal("lost out-of-catalog label")
	}
	pickerClickRole(t, tt, ui.RoleComboBox, "Choice")
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(ids, []string{"missing", "locked"}) {
		t.Fatal("loading changed selection")
	}
	loading = false
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	pickerClickRole(t, tt, ui.RoleComboBox, "Choice")
	tt.Type("no-match")
	if !tt.HasText("没有匹配项") {
		t.Fatal("missing empty status")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if !slices.Equal(ids, []string{"missing", "locked"}) {
		t.Fatal("unmatched query created/replaced a value")
	}
}

func TestSelectClearAndSearchShareValueAnchor(t *testing.T) {
	var anchors []float32
	for _, search := range []bool{false, true} {
		selected, query := "openai", ""
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(12).Children(func() {
				o := picker.SelectOptions{Label: "Choice", Clearable: true}
				if search {
					o.Query = &query
				}
				picker.Select(c, &selected, []picker.SelectOption{{ID: "openai", Label: "OpenAI"}}, o)
			})
		}, 520, 120)
		text, ok := tt.Find("OpenAI")
		if !ok {
			t.Fatal("value missing")
		}
		anchors = append(anchors, text.X)
		clear, ok := tt.Find("清空选择")
		if !ok {
			t.Fatal("clear missing")
		}
		arrow, ok := tt.Find("展开或收起选项")
		if !ok || arrow.X <= clear.X {
			t.Fatalf("search=%v: clear=%v arrow=%v", search, clear, arrow)
		}
		if err := tt.Click("清空选择"); err != nil {
			t.Fatal(err)
		}
		if selected != "" {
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
			selected, changes := "a", 0
			choices := pickerChoices()
			options := picker.SelectOptions{Label: "Choice", OnChange: func() { changes++ }}
			tt := ui.NewTester(func(c *ui.Context) {
				picker.Select(c, &selected, choices, options)
			}, 320, 400)

			pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
			tt.Key(0, ui.KeyDown) // Highlight b, skipping the disabled row.
			// Replace host data before the same build that receives Enter.
			switch replacement {
			case "removed":
				choices = choices[:2]
			case "disabled":
				choices[2].Disabled = true
			case "loading":
				options.Loading = true
			case "error":
				options.Error = "Unavailable"
			}
			tt.Key(0, ui.KeyEnter)
			if selected != "a" || changes != 0 {
				t.Fatalf("stale confirmation selected %q (%d callbacks)", selected, changes)
			}

			choices = pickerChoices()
			options.Loading, options.Error = false, ""
			tt.Frame()
			pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
			tt.Key(0, ui.KeyDown)
			choices[0], choices[2] = choices[2], choices[0]
			tt.Key(0, ui.KeyEnter)
			if selected != "b" || changes != 1 {
				t.Fatalf("current candidate selected %q (%d callbacks), want b once", selected, changes)
			}
		})
	}
}
