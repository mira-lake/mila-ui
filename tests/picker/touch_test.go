package picker_test

import (
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestTreeMultiSelectTouchScroll(t *testing.T) {
	var state picker.TreeSelectState
	sel := ui.NewSignalFunc([]string{"0", "1", "2"}, slices.Equal)
	changes := 0

	longDesc := strings.Repeat("Long wrapping description explaining this parent branch in detail. ", 5)
	nodes := []picker.TreeSelectNode{
		{
			ID:          "parent",
			Label:       "Parent",
			Description: longDesc,
			Children: []picker.TreeSelectNode{
				{ID: "0", Label: "Leaf 0", Selectable: true},
				{ID: "1", Label: "Leaf 1", Selectable: true},
				{ID: "2", Label: "Leaf 2", Selectable: true},
			},
		},
		{ID: "after-0", Label: "After 0", Selectable: true},
		{ID: "after-1", Label: "After 1", Selectable: true},
		{ID: "after-2", Label: "After 2", Selectable: true},
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
			picker.TreeMultiSelect(sel, &state, nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{
					Label:    prop.Str("Items"),
					OnChange: func() { changes++ },
				},
				Cascade: true,
			})
		})
	}, testkit.WithSize(232, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	trig := h.MustAccessByRole(ui.RolePopUpButton, "Items")
	h.ClickRect(trig.Bounds)
	h.Frame()

	tap := swipeOption(t, h, ui.RoleTreeItem, "Parent")
	for i, want := range [][]string{{"0", "1", "2"}, {}, {"0", "1", "2"}} {
		if i > 0 {
			tap()
		}
		if changes != i || !slices.Equal(sel.Peek(), want) {
			t.Fatalf("after swipe and %d taps: selected=%v changes=%d", i, sel.Peek(), changes)
		}
	}
}

func TestSearchSelectTouchScroll(t *testing.T) {
	choices := []picker.SearchOption{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}, {ID: "d", Label: "Delta"}}
	var selected []string
	h := testkit.New(t, func() {
		picker.SearchSelect(ui.NewSignal(""), "", choices, picker.SearchOptions{
			Label: prop.Str("Search"),
			Detail: func() map[string]string {
				return map[string]string{"a": strings.Repeat("Long wrapping description for this choice. ", 9)}
			},
			OnSelect: func(id string) { selected = append(selected, id) },
		})
	}, testkit.WithSize(232, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
	h.Frame()
	tap := swipeOption(t, h, ui.RoleListItem, "Alpha")
	if len(selected) != 0 {
		t.Fatalf("swipe selected %v", selected)
	}
	tap()
	if !slices.Equal(selected, []string{"a"}) {
		t.Fatalf("selected %v", selected)
	}
}

func swipeOption(t *testing.T, h *testkit.Harness, role ui.AccessRole, label string) func() {
	t.Helper()
	row := func() ui.AccessInfo { return h.MustAccessByRole(role, label) }
	before := row()
	if before.Bounds.H <= before.Bounds.W {
		t.Fatalf("need a tall row, got %+v", before.Bounds)
	}
	p := before.Bounds.Center()
	h.FingerDown(p)
	for range 4 {
		p.Y -= 13
		h.FingerMove(p)
	}
	h.FingerUp(p)
	// A wrapped row can fill the viewport throughout the pan.
	if after, ok := h.AccessByRole(role, label); !ok || after.UnclippedBounds.Y >= before.UnclippedBounds.Y-10 {
		t.Fatalf("swipe: before=%+v after=%+v", before.UnclippedBounds, after.UnclippedBounds)
	}
	for i := 0; i < 180 && h.FingersMoving(); i++ {
		h.Frame()
	}
	return func() {
		p := row().Bounds.Center()
		h.FingerDown(p)
		h.FingerUp(p)
	}
}
