package picker_test

import (
	"image/color"
	"slices"
	"strconv"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSelectionMotionTracesAndReverses(t *testing.T) {
	for _, tc := range []struct {
		name  string
		popup bool
		mode  theme.AppearanceMode
	}{
		{"inline", false, theme.AppearanceLight},
		{"popup", true, theme.AppearanceDark},
		{"black", false, theme.AppearanceBlack},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ids := ui.NewSignalFunc([]string{"b"}, slices.Equal)
			choices := []picker.SelectOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}
			reduced := ui.NewSignal(false)
			role := ui.RoleComboBox
			h := testkit.New(t, func() {
				o := picker.SelectOptions{Label: prop.Str("Tags")}
				if tc.popup {
					role = ui.RolePopUpButton
					o.Query, o.PopupSearch = ui.NewSignal(""), true
				}
				theme.WithReducedMotion(reduced, func() {
					ui.Column().Style(s.Width(280)).Children(func() {
						picker.MultiSelect(ids, choices, picker.MultiSelectOptions{SelectOptions: o})
					})
				})
			}, testkit.WithMode(tc.mode), testkit.WithSize(300, 300))
			patch := func(label string) []color.RGBA {
				row := h.MustAccessByRole(ui.RoleListItem, label).Bounds
				return pickerPatch(h, ui.Point{X: row.X + 20, Y: row.Y + row.H/2}, 5)
			}
			toggle := func() { pickerClickRole(t, h.Tester, ui.RoleListItem, "Alpha") }
			pickerClickRole(t, h.Tester, role, "Tags")
			full := patch("Beta")
			h.SettleMotion(240 * time.Millisecond)
			if !slices.Equal(full, patch("Beta")) {
				t.Fatal("existing check replayed on open")
			}
			toggle()
			first := patch("Alpha")
			if !slices.Equal(ids.Peek(), []string{"b", "a"}) || !h.Animating() {
				t.Fatal("toggle must commit before the stroke finishes")
			}
			h.AssertBudget("check stroke", pickerPaintBudget, func() { h.SettleFrames(2) })
			mid := patch("Alpha")
			if slices.Equal(mid, first) || slices.Equal(mid, full) {
				t.Fatal("check did not extend through an intermediate stroke")
			}
			for i, p := range mid {
				if i%10 < 5 && p != full[i] {
					t.Fatal("left leg moved while the right leg was being drawn")
				}
			}
			toggle()
			reverse := patch("Alpha")
			if slices.Equal(reverse, full) || !h.Animating() {
				t.Fatal("partial check jumped to full length on reversal")
			}
			toggle()
			h.SettleMotion(240 * time.Millisecond)
			if !slices.Equal(full, patch("Alpha")) {
				t.Fatal("reversal did not settle to the initial check shape")
			}
			toggle()
			reduced.Set(true)
			h.Frame()
			if h.Animating() {
				t.Fatal("local reduced motion did not stop retraction")
			}
			toggle()
			if h.Animating() || !slices.Equal(full, patch("Alpha")) {
				t.Fatal("reduced toggle did not immediately render the full glyph")
			}
			if !tc.popup {
				pickerIdle(t, h)
			}
		})
	}
}

func TestSelectionMotionOnlyRunsOnVisibleStableRows(t *testing.T) {
	rows := make([]picker.SelectOption, 128)
	for i := range rows {
		id := strconv.Itoa(i)
		rows[i] = picker.SelectOption{ID: id, Label: "Option " + id}
	}
	choices := ui.NewSignalFunc(rows, nil)
	ids := ui.NewSignalFunc([]string(nil), slices.Equal)
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, choices, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Label: prop.Str("Tags")}})
	}, testkit.WithAlwaysShowScrollbars(), testkit.WithSize(320, 230))
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Tags")
	h.SettleMotion(240 * time.Millisecond)
	if !h.MustAccessByRole(ui.RoleListItem, "Option 127").Offscreen {
		t.Fatal("last row is visible")
	}
	ids.Set([]string{"127"})
	h.Frame()
	if h.Animating() {
		t.Fatal("offscreen row started an animation")
	}
	ids.Set([]string{"1"})
	h.Frame()
	if !h.Animating() {
		t.Fatal("visible row did not start an animation")
	}
	replacement := slices.Clone(rows)
	replacement[1].Label = "Replacement"
	choices.Set(replacement)
	h.Frame()
	if !h.MustAccessByRole(ui.RoleListItem, "Replacement").Selected {
		t.Fatal("source replacement lost the selected ID")
	}
	pickerIdle(t, h)
	pickerClickRole(t, h.Tester, ui.RoleListItem, "Replacement")
	h.Scroll(h.MustAccessByRole(ui.RoleListItem, "Replacement").Bounds.Center(), 0, 240)
	h.SettleFrames(2)
	if !h.MustAccessByRole(ui.RoleListItem, "Replacement").Offscreen {
		t.Fatal("expected the moving row to scroll away")
	}
	pickerIdle(t, h)
}

func TestTreeSelectionMotionCascadeAndReduced(t *testing.T) {
	ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	nodes := ui.NewSignalFunc(treeChoices(), nil)
	reduced := ui.NewSignal(false)
	var state picker.TreeSelectState
	state.SetExpanded("group", true)
	h := testkit.New(t, func() {
		theme.WithReducedMotion(reduced, func() {
			picker.TreeMultiSelect(ids, &state, nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Tree")}, Cascade: true,
			})
		})
	}, testkit.WithSize(360, 420), testkit.WithMode(theme.AppearanceBlack))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
	patch := func() []color.RGBA {
		row := h.MustAccessByRole(ui.RoleTreeItem, "Category").Bounds
		return pickerPatch(h, ui.Point{X: row.X + 54, Y: row.Y + row.H/2}, 6)
	}
	mixed := patch()
	h.SettleMotion(240 * time.Millisecond)
	if !slices.Equal(mixed, patch()) {
		t.Fatal("mixed state replayed on open")
	}
	multiTreeCheckbox(t, h.Tester, "Category")
	if !slices.Equal(ids.Peek(), []string{"a", "b", "c"}) || !h.Animating() {
		t.Fatalf("missing cascade or motion, ids=%v", ids.Peek())
	}
	h.Frame()
	h.AssertBudget("cascade", pickerPaintBudget, func() { h.SettleFrames(2) })
	mid := patch()
	reduced.Set(true)
	h.SettleFrames(2)
	full := patch()
	if slices.Equal(mid, mixed) || slices.Equal(mid, full) || slices.Equal(full, mixed) {
		t.Fatal("mixed-to-checked stroke missing")
	}
	pickerIdle(t, h)
	multiTreeCheckbox(t, h.Tester, "Alpha")
	if !h.MustAccessByRole(ui.RoleTreeItem, "Category").Mixed || !slices.Equal(mixed, patch()) {
		t.Fatal("reduced motion did not restore a mixed mark immediately")
	}
	pickerIdle(t, h)
	reduced.Set(false)
	h.Frame()
	replacement := treeChoices()
	replacement[0].Children = replacement[0].Children[1:]
	nodes.Set(replacement)
	h.Frame()
	if !h.MustAccessByRole(ui.RoleTreeItem, "Category").Selected || !slices.Equal(full, patch()) {
		t.Fatalf("changed subtree did not immediately show the full check (animating=%t)", h.Animating())
	}
	pickerIdle(t, h)
	multiTreeCheckbox(t, h.Tester, "Category")
	if !h.Animating() || len(ids.Peek()) != 0 {
		t.Fatal("replacement blocked a subsequent toggle")
	}
	h.Key(0, ui.KeyEscape)
	h.SettleMotion(240 * time.Millisecond)
	pickerIdle(t, h)
}

func TestTreeSelectionMotionWorkFollowsViewport(t *testing.T) {
	children := make([]picker.TreeSelectNode, 128)
	for i := range children {
		id := strconv.Itoa(i)
		children[i] = picker.TreeSelectNode{ID: id, Label: "Item " + id, Selectable: true}
	}
	nodes := []picker.TreeSelectNode{{ID: "group", Label: "Category", Children: children}}
	ids := ui.NewSignalFunc([]string(nil), slices.Equal)
	state := &picker.TreeSelectState{}
	state.SetExpanded("group", true)
	h := testkit.New(t, func() {
		picker.TreeMultiSelect(ids, state, nodes, picker.TreeMultiSelectOptions{
			TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Tree")}, Cascade: true,
		})
	}, testkit.WithSize(360, 420))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
	h.SettleMotion(240 * time.Millisecond)
	// The selected tags occupy the old checkbox position. Use the
	// keyboard so no tag tooltip is being timed under the pointer.
	h.Key(0, ui.KeyHome)
	h.Key(0, ui.KeySpace)
	if len(ids.Peek()) != len(children) || !h.Animating() {
		t.Fatal("missing bulk selection or visible motion")
	}
	h.SettleFrames(2)
	budget := pickerPaintBudget
	budget.Bindings = testkit.AtMost(32)
	delta := h.AssertBudget("bulk check stroke", budget, h.Frame)
	t.Logf("cascade of %d: %+v", len(children), delta)
	h.SettleMotion(time.Second)
	pickerIdle(t, h)
}
