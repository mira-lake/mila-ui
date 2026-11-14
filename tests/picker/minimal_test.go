package picker_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMinimalSelectPreservesNativeBehaviorAndIdentity(t *testing.T) {
	for _, search := range []bool{false, true} {
		for _, width := range []int{160, 640} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("search=%v/width=%d/dark=%v", search, width, dark), func(t *testing.T) {
					selected, other, query := "a", "b", ""
					changes := 0
					variant := picker.SelectMinimal
					loading, failed, disabled := false, false, false
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						ui.Column(c).Fill().Padding(8).Gap(16).Children(func() {
							o := picker.SelectOptions{Label: "Channel", Variant: variant, Clearable: true, Loading: loading, Disabled: disabled, OnChange: func() { changes++ }}
							if search {
								o.Query = &query
							}
							if failed {
								o.Error = "Choices unavailable"
							}
							c.Key("first")
							picker.Select(c, &selected, []picker.SelectOption{
								{ID: "a", Label: "很长的中文名称 and an extended English selected label", Group: "Published"},
								{ID: "locked", Label: "Locked", Group: "Drafts", Disabled: true},
								{ID: "b", Label: "Beta", Group: "Drafts"},
							}, o)
							c.Key("second")
							picker.Select(c, &other, pickerChoices(), picker.SelectOptions{Label: "Other", Variant: picker.SelectMinimal})
						})
					}, width, 500)
					role := ui.RolePopUpButton
					if search {
						role = ui.RoleComboBox
					}
					node, ok := tt.AccessByRole(role, "Channel")
					if !ok || node.Bounds.X < 8 || node.Bounds.X+node.Bounds.W > float32(width-7) {
						t.Fatalf("minimal trigger escaped: %v", node.Bounds)
					}
					pickerClickRole(t, tt, role, "Channel")
					if search {
						tt.Type("Beta")
						// Appearance changes retain the editor, query and popup identity.
						variant = picker.SelectDefault
						tt.Frame()
						variant = picker.SelectMinimal
						tt.Frame()
						if query != "Beta" || changes != 0 || selected != "a" {
							t.Fatal("appearance reset editor or confirmed a value")
						}
					} else {
						tt.Key(0, ui.KeyDown)
					}
					tt.Key(0, ui.KeyEnter)
					if selected != "b" || other != "b" || changes != 1 {
						t.Fatalf("native confirmation/instance boundary failed: %q/%q/%d", selected, other, changes)
					}
					for _, unavailable := range []string{"loading", "error"} {
						loading, failed = unavailable == "loading", unavailable == "error"
						tt.Frame()
						pickerClickRole(t, tt, role, "Channel")
						if loading && !tt.HasText("正在读取选项…") {
							t.Fatalf("missing loading state: %v", tt.Texts())
						}
						if failed && !tt.HasText("Choices unavailable") {
							t.Fatal("missing failure")
						}
						tt.Key(0, ui.KeyDown)
						tt.Key(0, ui.KeyEnter)
						tt.Key(0, ui.KeyEscape)
						if selected != "b" || changes != 1 {
							t.Fatal("unavailable options changed value")
						}
					}
					loading, failed = false, false
					tt.Frame()
					if search {
						pickerClickRole(t, tt, role, "Channel")
						tt.Type("no result")
						if !tt.HasText("没有匹配项") {
							t.Fatal("missing empty state")
						}
						tt.Key(0, ui.KeyEscape)
					}
					if err := tt.Click("清空选择"); err != nil {
						t.Fatal(err)
					}
					if selected != "" || query != "" || changes != 2 || other != "b" {
						t.Fatal("clear crossed instance boundaries")
					}
					disabled = true
					tt.Frame()
					pickerClickRole(t, tt, role, "Channel")
					if n, _ := tt.AccessByRole(role, "Channel"); n.Expanded {
						t.Fatal("disabled popup opened")
					}
				})
			}
		}
	}
}

func TestMinimalMultiSelectRetainsRemovalAndSearch(t *testing.T) {
	ids, query := []string{"a", "missing"}, ""
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(220).Children(func() {
			picker.MultiSelect(c, &ids, pickerChoices(), picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{
				Label: "Choices", Variant: picker.SelectMinimal, Query: &query, Clearable: true,
				MissingLabels: map[string]string{"missing": "Original unavailable choice"}, OnChange: func() { changes++ },
			}, Removable: true})
		})
	}, 240, 500)
	if err := tt.Click("移除 Original unavailable choice"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(ids, []string{"a"}) || changes != 1 {
		t.Fatal("minimal removal lost original ID")
	}
	pickerClickRole(t, tt, ui.RoleComboBox, "Choices")
	tt.Type("Gamma")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(ids, []string{"a", "c"}) || changes != 2 {
		t.Fatal("minimal multiple confirmation failed")
	}
	if node, _ := tt.AccessByRole(ui.RoleComboBox, "Choices"); !node.Expanded {
		t.Fatal("minimal multiple confirmation closed popup")
	}
	tt.Key(0, ui.KeyEscape)
}
