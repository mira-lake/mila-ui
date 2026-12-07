package picker_test

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPickerSearchMatchHighlightAcrossAppearances(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha Model", Description: "Fast response", Meta: "128K"},
		{ID: "zh", Label: "中文搜索模型", Description: "支持多语言高亮", Meta: "256K"},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			selected := ""
			query := ""
			tt := ui.NewTester(func(c *ui.Context) {
				theme.Adopt(c, app)
				ui.Column(c).Fill().Background(app.Tokens().Surface.Canvas).Padding(20).Children(func() {
					picker.Select(c, &selected, choices, picker.SelectOptions{
						Label:       "Model",
						Query:       &query,
						PopupSearch: true,
					})
				})
			}, 360, 320)

			pickerClickRole(t, tt, ui.RolePopUpButton, "Model")
			// ASCII case-folded substring match.
			tt.Type("MODEL")
			if _, ok := tt.AccessByRole(ui.RoleOption, "Alpha Model"); !ok {
				t.Fatalf("mode=%s ASCII case-folded query did not match Alpha Model", mode)
			}
			// CJK substring match.
			tt.Key(ui.Ctrl, ui.KeyA)
			tt.Type("搜索")
			if _, ok := tt.AccessByRole(ui.RoleOption, "中文搜索模型"); !ok {
				t.Fatalf("mode=%s CJK query did not match 中文搜索模型", mode)
			}
			if _, ok := tt.AccessByRole(ui.RoleOption, "Alpha Model"); ok {
				t.Fatalf("mode=%s CJK query unexpectedly matched Alpha Model", mode)
			}
		})
	}
}

func TestMultiSelectEnterPreservesHighlightIndex(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "first", Label: "First"},
		{ID: "second", Label: "Second"},
		{ID: "third", Label: "Third"},
	}
	for _, tc := range []struct {
		name        string
		withQuery   bool
		popupSearch bool
	}{
		{"read-only-multi", false, false},
		{"inline-search-multi", true, false},
		{"popup-search-multi", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ids []string
			query := ""
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				o := picker.SelectOptions{Label: "Tags", PopupSearch: tc.popupSearch}
				if tc.withQuery {
					o.Query = &query
				}
				ui.Column(c).Fill().Padding(20).Children(func() {
					picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{SelectOptions: o})
				})
			}, 360, 320)

			if tc.popupSearch {
				pickerClickRole(t, tt, ui.RolePopUpButton, "Tags")
				// PopupSearch highlights index 0 initially; one Down moves to index 1 ("second").
				tt.Key(0, ui.KeyDown)
			} else {
				pickerClickRole(t, tt, ui.RoleComboBox, "Tags")
				// ComboboxBase starts with no highlight; two Downs reach index 1 ("second").
				tt.Key(0, ui.KeyDown)
				tt.Key(0, ui.KeyDown)
			}
			tt.Key(0, ui.KeyEnter)
			if !slices.Equal(ids, []string{"second"}) {
				t.Fatalf("%s first Enter gave ids=%v, want [second]", tc.name, ids)
			}
			// Pressing Enter a second time must toggle "second" back off (not reset to "first").
			tt.Key(0, ui.KeyEnter)
			if len(ids) != 0 {
				t.Fatalf("%s second Enter gave ids=%v, want [] (highlight reset to index 0)", tc.name, ids)
			}
		})
	}
}

func TestPickerIconlessAndTreeMultiLabelAlignment(t *testing.T) {
	t.Run("select-iconless-row-reserves-icon-column", func(t *testing.T) {
		selected := "with-icon"
		choices := []picker.SelectOption{
			{ID: "with-icon", Label: "With Icon", Icon: icons.Folder()},
			{ID: "no-icon", Label: "No Icon"},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(20).Children(func() {
				picker.Select(c, &selected, choices, picker.SelectOptions{Label: "Items"})
			})
		}, 360, 320)
		pickerClickRole(t, tt, ui.RolePopUpButton, "Items")
		a, okA := tt.AccessByRole(ui.RoleOption, "With Icon")
		b, okB := tt.AccessByRole(ui.RoleOption, "No Icon")
		if !okA || !okB {
			t.Fatalf("missing options: okA=%t okB=%t", okA, okB)
		}
		// Verify both rows share the same left edge and width.
		if math.Abs(float64(a.Bounds.X-b.Bounds.X)) > 0.5 {
			t.Fatalf("row X mismatch: with-icon=%.1f no-icon=%.1f", a.Bounds.X, b.Bounds.X)
		}
	})

	t.Run("tree-multi-non-cascade-aligns-branch-and-leaf", func(t *testing.T) {
		var selected []string
		var state picker.TreeSelectState
		nodes := []picker.TreeSelectNode{
			{
				ID:    "resources",
				Label: "Resources",
				Children: []picker.TreeSelectNode{
					{ID: "docs", Label: "Docs", Selectable: true},
				},
			},
			{ID: "shared", Label: "Shared Workspace", Selectable: true},
		}
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			ui.Column(c).Fill().Padding(20).Children(func() {
				picker.TreeMultiSelect(c, &selected, &state, nodes, picker.TreeMultiSelectOptions{
					TreeSelectOptions: picker.TreeSelectOptions{Label: "Scope"},
				})
			})
		}, 360, 320)
		pickerClickRole(t, tt, ui.RolePopUpButton, "Scope")
		tt.Frame()
		branch, okBranch := tt.AccessByRole(ui.RoleTreeItem, "Resources")
		leaf, okLeaf := tt.AccessByRole(ui.RoleTreeItem, "Shared Workspace")
		if !okBranch || !okLeaf {
			t.Fatalf("missing tree items: branch=%t leaf=%t", okBranch, okLeaf)
		}
		if math.Abs(float64(branch.Bounds.X-leaf.Bounds.X)) > 0.5 {
			t.Fatalf("branch X=%.1f != leaf X=%.1f", branch.Bounds.X, leaf.Bounds.X)
		}
		// Measure the label ink start X (after the 12px padding + 20px leading slot + 12px gap = 44px)
		// on both rows to verify depth-0 branch and depth-0 leaf labels start on the same column.
		img := tt.Image()
		bg := img.RGBAAt(int(leaf.Bounds.X+leaf.Bounds.W-6), int(leaf.Bounds.Y+leaf.Bounds.H/2))
		firstInkX := func(r ui.Rect, startOffset int) int {
			y0, y1 := int(r.Y+8), int(r.Y+r.H-8)
			for x := int(r.X) + startOffset; x < int(r.X+r.W-10); x++ {
				for y := y0; y < y1; y++ {
					if img.RGBAAt(x, y) != bg {
						return x
					}
				}
			}
			return -1
		}
		// Start scanning past the 20px leading slot (12px pad + 20px icon/checkbox + 4px margin = 36px).
		branchLabelX := firstInkX(branch.Bounds, 36)
		leafLabelX := firstInkX(leaf.Bounds, 36)
		if branchLabelX < 0 || leafLabelX < 0 || math.Abs(float64(branchLabelX-leafLabelX)) > 2 {
			t.Fatalf("depth-0 branch label X=%d misaligned with depth-0 leaf label X=%d", branchLabelX, leafLabelX)
		}
	})
}

func TestFilteredInlineMultiSelectTwoEntersToggleSameOption(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "first", Label: "First"},
		{ID: "second", Label: "Second"},
		{ID: "third", Label: "Third"},
	}
	var ids []string
	query := ""
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label: "Tags",
					Query: &query,
				},
			})
		})
	}, 360, 320)

	pickerClickRole(t, tt, ui.RoleComboBox, "Tags")
	tt.Type("sec")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(ids, []string{"second"}) || query != "" {
		t.Fatalf("after first filtered Enter: ids=%v query=%q, want [second] \"\"", ids, query)
	}

	// Second Enter must toggle the same confirmed option ("second") off rather than selecting index 0 ("first").
	tt.Key(0, ui.KeyEnter)
	if len(ids) != 0 || query != "" {
		t.Fatalf("after second Enter: ids=%v query=%q, want [] \"\"", ids, query)
	}

	// Arrow Down from restored highlight ("second") must advance to "third", not "first".
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(ids, []string{"third"}) {
		t.Fatalf("after Down+Enter from restored highlight: ids=%v, want [third]", ids)
	}
}

func TestPickerAdversarialOptionKeys(t *testing.T) {
	h := fnv.New64a()
	_, _ = h.Write([]byte("bad\x00id"))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())

	selected := ""
	query := ""
	choices := []picker.SelectOption{
		{ID: "editor", Label: "Editor Choice"},
		{ID: "bad\x00id", Label: "Control ID"},
		{ID: hashLookalike, Label: "Hash Lookalike"},
		{ID: strings.Repeat("x", 80), Label: "Long ID"},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			picker.Select(c, &selected, choices, picker.SelectOptions{Label: "Safe", Query: &query, PopupSearch: true})
		})
	}, 360, 320)
	pickerClickRole(t, tt, ui.RolePopUpButton, "Safe")
	if err := tt.Click("Hash Lookalike"); err != nil {
		t.Fatalf("click hash-lookalike sibling option: %v", err)
	}
	if selected != hashLookalike {
		t.Fatalf("selected = %q, want %q", selected, hashLookalike)
	}
}
