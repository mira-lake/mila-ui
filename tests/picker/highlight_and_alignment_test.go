package picker_test

import (
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPickerSearchMatchHighlightAcrossAppearances(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "alpha", Label: "Alpha Model", Description: "Fast response", Meta: "128K"},
		{ID: "zh", Label: "中文搜索模型", Description: "支持多语言高亮", Meta: "256K"},
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			selected := ui.NewSignal("")
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().
					Style(s.Dynamic(func() s.Attr {
						return s.Of(s.Size(s.Fill, s.Fill), s.Background(theme.TokensOf().Get().Surface.Canvas), s.Padding(20))
					})).
					Children(func() {
						picker.Select(selected, choices, picker.SelectOptions{
							Label:       prop.Str("Model"),
							Query:       query,
							PopupSearch: true,
						})
					})
			}, testkit.WithSize(360, 320), testkit.WithMode(mode))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Model")
			h.Type("MODEL")
			if _, ok := h.AccessByRole(ui.RoleListItem, "Alpha Model"); !ok {
				t.Fatalf("mode=%s ASCII case-folded query did not match Alpha Model", mode)
			}
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("搜索")
			if _, ok := h.AccessByRole(ui.RoleListItem, "中文搜索模型"); !ok {
				t.Fatalf("mode=%s CJK query did not match 中文搜索模型", mode)
			}
			if _, ok := h.AccessByRole(ui.RoleListItem, "Alpha Model"); ok {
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
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			query := ui.NewSignal("")
			h := testkit.New(t, func() {
				o := picker.SelectOptions{Label: prop.Str("Tags"), PopupSearch: tc.popupSearch}
				if tc.withQuery {
					o.Query = query
				}
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
					picker.MultiSelect(ids, choices, picker.MultiSelectOptions{SelectOptions: o})
				})
			}, testkit.WithSize(360, 320))

			if tc.popupSearch {
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tags")
				h.Key(0, ui.KeyDown)
			} else {
				pickerClickRole(t, h.Tester, ui.RoleComboBox, "Tags")
				h.Key(0, ui.KeyDown)
				h.Key(0, ui.KeyDown)
			}
			h.Key(0, ui.KeyEnter)
			if !slices.Equal(ids.Peek(), []string{"second"}) {
				t.Fatalf("%s first Enter gave ids=%v, want [second]", tc.name, ids.Peek())
			}
			h.Key(0, ui.KeyEnter)
			if len(ids.Peek()) != 0 {
				t.Fatalf("%s second Enter gave ids=%v, want [] (highlight reset to index 0)", tc.name, ids.Peek())
			}
		})
	}
}

func TestPickerIconlessAndTreeMultiLabelAlignment(t *testing.T) {
	t.Run("select-iconless-row-reserves-icon-column", func(t *testing.T) {
		selected := ui.NewSignal("with-icon")
		choices := []picker.SelectOption{
			{ID: "with-icon", Label: "With Icon", Icon: icons.Folder()},
			{ID: "no-icon", Label: "No Icon"},
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
				picker.Select(selected, choices, picker.SelectOptions{Label: prop.Str("Items")})
			})
		}, testkit.WithSize(360, 320))
		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Items")
		a, okA := h.AccessByRole(ui.RoleListItem, "With Icon")
		b, okB := h.AccessByRole(ui.RoleListItem, "No Icon")
		if !okA || !okB {
			t.Fatalf("missing options: okA=%t okB=%t", okA, okB)
		}
		if math.Abs(float64(a.Bounds.X-b.Bounds.X)) > 0.5 {
			t.Fatalf("row X mismatch: with-icon=%.1f no-icon=%.1f", a.Bounds.X, b.Bounds.X)
		}
	})

	t.Run("tree-multi-non-cascade-aligns-branch-and-leaf", func(t *testing.T) {
		selected := ui.NewSignalFunc([]string(nil), slices.Equal)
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
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
				picker.TreeMultiSelect(selected, &state, nodes, picker.TreeMultiSelectOptions{
					TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Scope")},
				})
			})
		}, testkit.WithSize(360, 320))
		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Scope")
		h.Frame()
		branch, okBranch := h.AccessByRole(ui.RoleTreeItem, "Resources")
		leaf, okLeaf := h.AccessByRole(ui.RoleTreeItem, "Shared Workspace")
		if !okBranch || !okLeaf {
			t.Fatalf("missing tree items: branch=%t leaf=%t", okBranch, okLeaf)
		}
		if math.Abs(float64(branch.Bounds.X-leaf.Bounds.X)) > 0.5 {
			t.Fatalf("branch X=%.1f != leaf X=%.1f", branch.Bounds.X, leaf.Bounds.X)
		}
		img := h.Image()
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
	ids := ui.NewSignalFunc([]string(nil), slices.Equal)
	query := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
				SelectOptions: picker.SelectOptions{
					Label: prop.Str("Tags"),
					Query: query,
				},
			})
		})
	}, testkit.WithSize(360, 320))

	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Tags")
	h.Type("sec")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(ids.Peek(), []string{"second"}) || query.Peek() != "" {
		t.Fatalf("after first filtered Enter: ids=%v query=%q, want [second] \"\"", ids.Peek(), query.Peek())
	}

	h.Key(0, ui.KeyEnter)
	if len(ids.Peek()) != 0 || query.Peek() != "" {
		t.Fatalf("after second Enter: ids=%v query=%q, want [] \"\"", ids.Peek(), query.Peek())
	}

	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(ids.Peek(), []string{"third"}) {
		t.Fatalf("after Down+Enter from restored highlight: ids=%v, want [third]", ids.Peek())
	}
}

func TestPickerAdversarialOptionKeys(t *testing.T) {
	h := fnv.New64a()
	_, _ = h.Write([]byte("bad\x00id"))
	hashLookalike := fmt.Sprintf("h-%016x", h.Sum64())

	selected := ui.NewSignal("")
	query := ui.NewSignal("")
	choices := []picker.SelectOption{
		{ID: "editor", Label: "Editor Choice"},
		{ID: "bad\x00id", Label: "Control ID"},
		{ID: hashLookalike, Label: "Hash Lookalike"},
		{ID: strings.Repeat("x", 80), Label: "Long ID"},
	}
	kit := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(20)).Children(func() {
			picker.Select(selected, choices, picker.SelectOptions{Label: prop.Str("Safe"), Query: query, PopupSearch: true})
		})
	}, testkit.WithSize(360, 320))
	pickerClickRole(t, kit.Tester, ui.RolePopUpButton, "Safe")
	kit.MustClick("Hash Lookalike")
	if selected.Peek() != hashLookalike {
		t.Fatalf("selected = %q, want %q", selected.Peek(), hashLookalike)
	}
}

func TestInlineHighlightTracksQueryWithinSameRows(t *testing.T) {
	for _, kind := range []string{"Select", "MultiSelect", "SearchSelect"} {
		t.Run(kind, func(t *testing.T) {
			f := newComboSubmitTest(t, kind)
			rowInk := func() uint64 {
				f.SettleMotion(time.Second)
				r := f.MustAccessByRole(ui.RoleListItem, "Beta").Bounds
				img := f.Image()
				h := fnv.New64a()
				for y := int(r.Y) + 4; y < int(r.Y+r.H)-4; y++ {
					start := img.PixOffset(int(r.X)+4, y)
					end := img.PixOffset(int(r.X+r.W)-4, y)
					h.Write(img.Pix[start:end])
				}
				return h.Sum64()
			}
			f.Type("B")
			before := rowInk()
			f.Type("e")
			after := rowInk()
			f.Key(0, ui.KeyBackspace)
			if restored := rowInk(); after == before || restored != before {
				t.Fatalf("highlight for B, Be and B: %x, %x, %x", before, after, restored)
			}
		})
	}
}
