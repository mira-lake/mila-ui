package picker_test

import (
	"image"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type multiTreeFixture struct {
	state    picker.TreeSelectState
	ids      *ui.Signal[[]string]
	nodes    *ui.Signal[[]picker.TreeSelectNode]
	disabled *ui.Signal[bool]
	missing  *ui.Signal[map[string]string]
	changes  int
	onChange func()
	ctx      *ui.Context
	h        *testkit.Harness
}

func newMultiTree(t testing.TB, cascade bool) *multiTreeFixture {
	t.Helper()
	f := &multiTreeFixture{
		ids:      ui.NewSignalFunc([]string(nil), slices.Equal),
		nodes:    ui.NewSignalFunc(treeChoices(), nil),
		disabled: ui.NewSignal(false),
		missing:  ui.NewSignalFunc[map[string]string](nil, nil),
	}
	f.state.SetExpanded("group", true)
	f.state.SetExpanded("nested", true)
	f.h = testkit.New(t, func() {
		f.ctx = ui.Current()
		ui.Column().Style(s.Width(240)).Children(func() {
			picker.TreeMultiSelect(f.ids, &f.state, f.nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{
					Label:         prop.Str("Choices"),
					Clearable:     true,
					MissingLabels: f.missing.Get,
					OnChange: func() {
						if f.onChange != nil {
							f.onChange()
							return
						}
						f.changes++
					},
				},
				Cascade: cascade,
			}).Disabled(f.disabled)
			ui.Button("Next")
		})
	}, testkit.WithSize(320, 600))
	return f
}

func (f *multiTreeFixture) open(t *testing.T) {
	t.Helper()
	pickerClickRole(t, f.h.Tester, ui.RolePopUpButton, "Choices")
}

func (f *multiTreeFixture) want(t *testing.T, ids []string, changes int) {
	t.Helper()
	if !slices.Equal(f.ids.Peek(), ids) || f.changes != changes {
		t.Fatalf("ids=%v changes=%d; want %v / %d", f.ids.Peek(), f.changes, ids, changes)
	}
}

func multiTreeCheckbox(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTreeItem, label)
	if !ok {
		t.Fatal(label)
	}
	tt.ClickAt(ui.Point{X: a.Bounds.X + 12 + 16*float32(a.Level-1) + 20 + 14, Y: a.Bounds.Y + a.Bounds.H/2})
}

func TestTreeMultiToggleKeepsDisclosureTarget(t *testing.T) {
	for _, tc := range []struct {
		name    string
		cascade bool
		before  []string
		after   []string
	}{
		{"unwrap", true, []string{"last", "a"}, []string{"last"}},
		{"wrap", false, []string{"last"}, []string{"last", "a"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMultiTree(t, tc.cascade)
			f.state.SetExpanded("nested", false)
			nodes := treeChoices()
			nodes[1].Label = "A selected value that needs a full line"
			f.nodes.Set(nodes)
			f.ids.Set(tc.before)
			f.h.Frame()
			f.open(t)
			f.h.Key(0, ui.KeyHome)
			remove := f.h.MustAccessByRole(ui.RoleButton, "移除 "+nodes[1].Label).Bounds
			branch := f.h.MustAccessByRole(ui.RoleTreeItem, "Branch").Bounds
			arrow := ui.Point{X: branch.X + 12 + 16 + 10, Y: branch.Center().Y}
			multiTreeCheckbox(t, f.h.Tester, "Alpha")
			f.want(t, tc.after, 1)
			after := f.h.MustAccessByRole(ui.RoleTreeItem, "Branch").Bounds
			f.h.ClickAt(arrow)
			if !f.state.Expanded("nested") || after != branch {
				t.Fatalf("disclosure at %v missed: row moved from %v to %v, selection %v", arrow, branch, after, f.ids.Peek())
			}
			f.want(t, tc.after, 1)
			f.h.ClickAt(remove.Center())
			f.want(t, tc.after[1:], 2)
		})
	}
}

func TestTreeMultiToggleAtScrollEndKeepsFocus(t *testing.T) {
	f := newMultiTree(t, false)
	f.open(t)
	f.h.Key(0, ui.KeyEnd)
	before := f.h.MustAccessByRole(ui.RoleTreeItem, "Last").Bounds
	for i, want := range [][]string{{"last"}, nil, {"last"}} {
		f.h.Key(0, ui.KeySpace)
		f.want(t, want, i+1)
		row := f.h.MustAccessByRole(ui.RoleTreeItem, "Last")
		if !row.Focused || row.Offscreen || row.Bounds != before {
			t.Fatalf("last row moved or lost focus after toggle %d: was %v, got %+v", i, before, row)
		}
	}
}

func TestTreeMultiRemoveTagAboveKeepsScroll(t *testing.T) {
	var state picker.TreeSelectState
	state.SetExpanded("group", true)
	ids := ui.NewSignalFunc([]string{"a", "b", "c", "last"}, slices.Equal)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(220), s.Padding(260, 0, 0, 0)).Children(func() {
			picker.TreeMultiSelect(ids, &state, treeChoices(), picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices")},
			})
		})
	}, testkit.WithSize(320, 320))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
	h.Key(0, ui.KeyHome)
	h.Scroll(h.MustAccessByRole(ui.RoleTreeItem, "Alpha").Bounds.Center(), 0, 200)
	last := h.MustAccessByRole(ui.RoleTreeItem, "Last")
	if last.Offscreen || !h.MustAccessByRole(ui.RoleTreeItem, "Category").Offscreen {
		t.Fatal("expected to scroll away from the focused row")
	}
	pickerClickRole(t, h.Tester, ui.RoleButton, "移除 Alpha")
	h.Frame()
	if !slices.Equal(ids.Peek(), []string{"b", "c", "last"}) {
		t.Fatalf("selection after tag removal: %v", ids.Peek())
	}
	if got := h.MustAccessByRole(ui.RoleTreeItem, "Last"); got.Offscreen || got.Bounds != last.Bounds {
		t.Fatalf("tag removal moved last row from %v to %v", last.Bounds, got.Bounds)
	}
	branch := h.MustAccessByRole(ui.RoleTreeItem, "Branch").Bounds
	h.ClickAt(ui.Point{X: branch.X + 12 + 16 + 10, Y: branch.Center().Y})
	h.Frame()
	treeFocused(t, h.Tester, "Branch")
	if got := h.MustAccessByRole(ui.RoleTreeItem, "Branch"); !got.Expanded || got.Bounds != branch {
		t.Fatalf("expansion moved branch from %v to %v", branch, got.Bounds)
	}
	h.Key(0, ui.KeyDown)
	treeFocused(t, h.Tester, "Beta")
}

func TestTreeMultiEditFocusFollowsInput(t *testing.T) {
	f := newMultiTree(t, true)
	f.open(t)
	check := func(keyboard bool) {
		t.Helper()
		f.h.MoveTo(ui.Point{})
		treeFocused(t, f.h.Tester, "Alpha")
		r := f.h.MustAccessByRole(ui.RoleTreeItem, "Alpha").Bounds
		tok, img := f.h.Tokens().Peek(), f.h.Image()
		x := int(r.X + r.W - 20)
		ring := img.RGBAAt(x, int(r.Y)) == pickerPixel(tok.Focus.Ring)
		fill := img.RGBAAt(x, int(r.Center().Y)) == pickerPixel(tok.Surface.Hover)
		if ring != keyboard || fill != keyboard {
			t.Fatalf("keyboard=%v, ring=%v, highlight=%v", keyboard, ring, fill)
		}
	}
	f.h.Key(0, ui.KeyHome)
	multiTreeCheckbox(t, f.h.Tester, "Alpha")
	check(false)
	f.h.Key(0, ui.KeySpace)
	check(true)
	pickerClickRole(t, f.h.Tester, ui.RoleTreeItem, "Alpha")
	check(false)
	f.h.Key(0, ui.KeyEnter)
	check(true)
	f.h.Key(0, ui.KeyEscape)
	f.h.Key(0, ui.KeyEnter)
	check(true)
}

func TestTreeMultiRemeasuresTagBudget(t *testing.T) {
	f := newMultiTree(t, false)
	f.ids.Set([]string{"x"})
	f.h.Resize(580, 290)
	f.open(t)
	multiTreeCheckbox(t, f.h.Tester, "Alpha")
	f.missing.Set(map[string]string{"x": "A label needing the full line"})
	f.h.Frame()
	if f.h.MustAccessByRole(ui.RoleButton, "移除 Alpha").Offscreen {
		t.Error("longer missing label did not release the one-row limit")
	}
	f.h.Key(0, ui.KeyDown)
	f.ctx.SetZoom(2) // Change the available height without a layout before confirmation.
	f.h.Key(0, ui.KeySpace)
	f.want(t, []string{"x", "a", "nested"}, 2)
	if !f.h.MustAccessByRole(ui.RoleButton, "移除 Alpha").Offscreen {
		t.Error("previous two-row layout overrode the smaller viewport")
	}
}

func TestTreeMultiIndependentAndNativeCheckbox(t *testing.T) {
	f := newMultiTree(t, false)
	f.open(t)
	multiTreeCheckbox(t, f.h.Tester, "Alpha")
	f.want(t, []string{"a"}, 1)
	pickerClickRole(t, f.h.Tester, ui.RoleTreeItem, "Branch")
	f.want(t, []string{"a", "nested"}, 2)
	multiTreeCheckbox(t, f.h.Tester, "Beta")
	f.want(t, []string{"a", "nested", "b"}, 3)
	a := f.h.MustAccessByRole(ui.RolePopUpButton, "Choices")
	if !a.Expanded {
		t.Fatal("toggle dismissed")
	}
	pickerClickRole(t, f.h.Tester, ui.RoleTreeItem, "Category")
	f.want(t, []string{"a", "nested", "b"}, 3)
	if !f.state.Expanded("group") {
		t.Fatal("category row collapsed")
	}
	multiTreeCheckbox(t, f.h.Tester, "Alpha")
	f.want(t, []string{"nested", "b"}, 4)
}

func TestTreeMultiCascadeMixedAndPreservation(t *testing.T) {
	f := newMultiTree(t, true)
	ns := treeChoices()
	ns[0].Children = append(ns[0].Children, picker.TreeSelectNode{
		ID:       "additional",
		Label:    "Additional",
		Children: []picker.TreeSelectNode{{ID: "a", Label: "Other alpha", Selectable: true}},
	})
	f.nodes.Set(ns)
	f.ids.Set([]string{"unknown", "locked"})
	f.h.Frame()
	f.open(t)
	multiTreeCheckbox(t, f.h.Tester, "Category")
	f.want(t, []string{"unknown", "locked", "a", "b", "c"}, 1)
	multiTreeCheckbox(t, f.h.Tester, "Beta")
	f.want(t, []string{"unknown", "locked", "a", "c"}, 2)
	a := f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
	if !a.Mixed {
		t.Fatal("parent not mixed")
	}
	multiTreeCheckbox(t, f.h.Tester, "Category")
	f.want(t, []string{"unknown", "locked", "a", "c", "b"}, 3)
	multiTreeCheckbox(t, f.h.Tester, "Category")
	f.want(t, []string{"unknown", "locked"}, 4)

	f.h.Key(0, ui.KeyEscape)
	f.nodes.Set(nil)
	f.h.Frame()
	f.open(t)
	pickerClickRole(t, f.h.Tester, ui.RoleButton, "移除 unknown")
	f.want(t, []string{"locked"}, 5)
}

func TestTreeMultiNavigationFoldAndExternalUpdates(t *testing.T) {
	f := newMultiTree(t, true)
	f.open(t)
	f.h.Frame()
	f.h.Key(0, ui.KeyEnd)
	treeFocused(t, f.h.Tester, "Last")
	f.want(t, nil, 0)
	f.h.Key(0, ui.KeySpace)
	f.want(t, []string{"last"}, 1)
	f.h.Key(0, ui.KeyHome)
	f.h.Key(0, ui.KeyLeft)
	if f.state.Expanded("group") {
		t.Fatal("Left did not collapse")
	}
	f.want(t, []string{"last"}, 1)
	f.ids.Set([]string{"b", "absent"})
	f.h.Frame()
	f.want(t, []string{"b", "absent"}, 1)
	f.h.Key(0, ui.KeyEscape)
	f.open(t)
	pickerClickRole(t, f.h.Tester, ui.RoleButton, "移除 absent")
	f.want(t, []string{"b"}, 2)
	f.h.Key(0, ui.KeyEscape)
	if !f.h.Focused("Choices") {
		t.Fatal("Escape did not restore trigger")
	}
}

func TestTreeMultiDismissalDisabledAndIdle(t *testing.T) {
	f := newMultiTree(t, true)
	f.ids.Set([]string{"locked"})
	f.h.Frame()
	f.open(t)
	pickerClickRole(t, f.h.Tester, ui.RoleTreeItem, "Locked")
	f.want(t, []string{"locked"}, 0)
	a := f.h.MustAccessByRole(ui.RoleTreeItem, "Locked")
	if !a.Disabled || !(a.Checked || a.Selected) {
		t.Fatalf("disabled existing selection hidden: %+v", a)
	}
	f.h.Key(0, ui.KeyEscape)
	f.open(t)
	f.h.Frame()
	f.h.Key(0, ui.KeyHome)
	f.h.Key(0, ui.KeySpace)
	f.want(t, []string{"locked", "a", "b", "c"}, 1)
	f.h.Advance(time.Second)
	f.h.Advance(2 * time.Second)
	if f.h.FrameRequested() {
		t.Fatal("idle selection keeps requesting frames")
	}
	f.h.Key(0, ui.KeyTab)
	trigger := f.h.MustAccessByRole(ui.RolePopUpButton, "Choices")
	if trigger.Expanded {
		t.Fatal("Tab did not dismiss")
	}
	f.want(t, []string{"locked", "a", "b", "c"}, 1)
	f.disabled.Set(true)
	f.h.Frame()
	f.open(t)
	f.want(t, []string{"locked", "a", "b", "c"}, 1)
	f.disabled.Set(false)
	ns := treeChoices()
	ns[0].Children[1].Disabled = true
	f.nodes.Set(ns)
	f.h.Frame()
	f.open(t)
	pickerClickRole(t, f.h.Tester, ui.RoleTreeItem, "Category")
	f.want(t, []string{"locked", "b"}, 2)
	f.h.Key(0, ui.KeyEscape)
	pickerClickRole(t, f.h.Tester, ui.RoleButton, "清空选择")
	f.want(t, nil, 3)
}

func TestTreeMultiNarrowOverflowAndReorder(t *testing.T) {
	state := picker.TreeSelectState{}
	ids := ui.NewSignalFunc([]string{"a", "b", "missing"}, slices.Equal)
	nodes := treeChoices()
	nodes[0].Children[0].Label = "A very long selected resource name which must not grow the field"
	nodesSig := ui.NewSignalFunc(nodes, nil)
	state.SetExpanded("group", true)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(180)).Children(func() {
			picker.TreeMultiSelect(ids, &state, nodesSig, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Narrow"), Clearable: true, OnChange: func() { changes++ }},
			})
		})
	}, testkit.WithSize(220, 500))

	field := h.MustAccessByRole(ui.RoleGroup, "Narrow")
	if field.Bounds.H > 40 || field.Bounds.W > 180 {
		t.Fatalf("unbounded field: %v", field.Bounds)
	}
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Narrow")
	popup := h.MustAccessByRole(ui.RolePopup, "")
	if popup.Bounds.W > 180 {
		t.Fatal("popup overflow")
	}
	nodes[0].Children[0], nodes[0].Children[2] = nodes[0].Children[2], nodes[0].Children[0]
	nodesSig.Set(nodes)
	h.Frame()
	if !slices.Equal(ids.Peek(), []string{"a", "b", "missing"}) || changes != 0 {
		t.Fatal("reorder changed selection")
	}
	h.Key(0, ui.KeyEscape)
	pickerClickRole(t, h.Tester, ui.RoleButton, "清空选择")
	if len(ids.Peek()) != 0 || changes != 1 {
		t.Fatal("clear failed")
	}
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	h.Advance(time.Second)
	if h.FrameRequested() {
		t.Fatal("reduce motion left repaint pending")
	}
}

func TestTreeMultiSelectedTagsDoNotRunIntoTree(t *testing.T) {
	f := newMultiTree(t, true)
	f.ids.Set([]string{"a", "b", "c", "missing", "extra-one", "extra-two", "extra-three"})
	f.missing.Set(map[string]string{
		"missing":     "Missing item",
		"extra-one":   "Extra One",
		"extra-two":   "Extra Two",
		"extra-three": "Extra Three",
	})
	f.h.Frame()
	f.open(t)
	first := f.h.MustAccessByRole(ui.RoleButton, "移除 Alpha")
	second := f.h.MustAccessByRole(ui.RoleButton, "移除 Beta")
	if first.Offscreen || second.Offscreen {
		t.Fatal("compact wrapped tags should place first two items onscreen")
	}
	if first.Bounds.Y != second.Bounds.Y {
		t.Fatalf("compact short tags should wrap horizontally on the same row: first=%v second=%v", first.Bounds, second.Bounds)
	}
	category := f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
	if category.Bounds.Y < second.Bounds.Y+second.Bounds.H+8 {
		t.Fatalf("selected tags and tree have no separation: tag=%v tree=%v", second.Bounds, category.Bounds)
	}
	hidden := f.h.MustAccessByRole(ui.RoleButton, "移除 Extra Three")
	if !hidden.Offscreen {
		t.Fatal("overflow tag escaped selected viewport")
	}
	f.h.Scroll(ui.Point{X: first.Bounds.X, Y: first.Bounds.Y + 10}, 0, 120)
	last := f.h.MustAccessByRole(ui.RoleButton, "移除 Extra Three")
	if last.Offscreen {
		t.Fatal("last selected ID is unreachable")
	}
	after := f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
	if after.Bounds.Y != category.Bounds.Y {
		t.Fatal("tag scroll moved the tree")
	}
	pickerClickRole(t, f.h.Tester, ui.RoleButton, "移除 Extra Three")
	f.want(t, []string{"a", "b", "c", "missing", "extra-one", "extra-two"}, 1)
}

func TestTreeMultiTagLabelsFollowHostEdits(t *testing.T) {
	f := newMultiTree(t, false)
	f.state.SetExpanded("group", false)
	ns := treeChoices()
	ns[0].Disabled = true
	ns[0].Children[0].Label = "Beta"
	ns = append(ns, picker.TreeSelectNode{ID: "group", Children: []picker.TreeSelectNode{
		{ID: "unknown", Label: "Hidden duplicate branch"},
	}})
	f.nodes.Set(ns)
	f.ids.Set([]string{"b", "a", "missing", "unknown"})
	f.missing.Set(map[string]string{"b": "Saved Beta", "missing": "Saved"})
	f.h.Frame()
	f.open(t)

	wantTags := func(want ...string) {
		t.Helper()
		var got []string
		for _, a := range f.h.AccessAll() {
			if a.Role == ui.RoleText {
				got = append(got, a.Name)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("tag labels = %q, want %q", got, want)
		}
	}
	wantTags("Beta", "Beta", "Saved", "unknown")

	ns[0].Children[1].Children[0].ID = "replacement"
	ns[0].Children[0].Label = "Renamed"
	f.nodes.Set(ns)
	m := maps.Clone(f.missing.Peek())
	m["missing"] = "Revised"
	f.missing.Set(m)
	f.h.Frame()
	wantTags("Saved Beta", "Renamed", "Revised", "unknown")
	f.want(t, []string{"b", "a", "missing", "unknown"}, 0)

	pickerClickRole(t, f.h.Tester, ui.RoleButton, "移除 Renamed")
	f.want(t, []string{"b", "missing", "unknown"}, 1)
	wantTags("Saved Beta", "Revised", "unknown")
}

func TestTreeMultiHighlightedCheckboxKeepsVisibleBox(t *testing.T) {
	for _, ids := range [][]string{{"a"}, {"a", "b", "c"}} {
		f := newMultiTree(t, true)
		f.ids.Set(ids)
		f.h.Frame()
		f.open(t)
		row := f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
		f.h.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W - 8, Y: row.Bounds.Y + row.Bounds.H/2})
		img := f.h.Image()
		mark := img.At(int(row.Bounds.X+51), int(row.Bounds.Y+12))
		background := img.At(int(row.Bounds.X+row.Bounds.W-8), int(row.Bounds.Y+12))
		mr, mg, mb, _ := mark.RGBA()
		br, bg, bb, _ := background.RGBA()
		if mr == br && mg == bg && mb == bb {
			t.Fatalf("highlight swallowed checkbox box for %v", ids)
		}
	}
}

func TestTreeMultiTriggerOmitsPerChipRemoveAndClearPreservesIdentity(t *testing.T) {
	f := newMultiTree(t, false)
	f.open(t)
	multiTreeCheckbox(t, f.h.Tester, "Alpha")
	f.h.Key(0, ui.KeyEscape)
	if _, hasSingleRemove := f.h.AccessByRole(ui.RoleButton, "移除 Alpha"); hasSingleRemove {
		t.Fatal("closed tree multi trigger unexpectedly exposed per-chip remove button")
	}
	pickerClickRole(t, f.h.Tester, ui.RoleButton, "清空选择")
	f.want(t, nil, 2)
	if !f.h.Focused("Choices") {
		t.Fatal("clear did not return focus to retained trigger")
	}
	f.h.Key(0, ui.KeyDown)
	f.h.Frame()
	treeFocused(t, f.h.Tester, "Alpha")
	f.h.Key(0, ui.KeySpace)
	f.want(t, []string{"a"}, 3)
}

func TestTreeMultiCollapsedParentShowsSelectedDescendantCount(t *testing.T) {
	for _, cascade := range []bool{false, true} {
		name := "independent"
		if cascade {
			name = "cascade"
		}
		t.Run(name, func(t *testing.T) {
			f := newMultiTree(t, cascade)
			f.h.SetLocale("en")
			f.ids.Set([]string{"a", "b"})
			f.state.SetExpanded("group", true)
			f.state.SetExpanded("nested", false)
			f.h.Frame()
			f.open(t)

			cat := f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
			if cat.Description != "" {
				t.Fatalf("expanded Category should not show collapsed count: %+v", cat)
			}
			branch := f.h.MustAccessByRole(ui.RoleTreeItem, "Branch")
			if branch.Description != "1 item selected" {
				t.Fatalf("collapsed Branch description = %q, want %q", branch.Description, "1 item selected")
			}

			f.state.SetExpanded("group", false)
			f.h.Frame()
			cat = f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
			if cat.Description != "2 items selected" {
				t.Fatalf("collapsed Category description = %q, want %q", cat.Description, "2 items selected")
			}

			f.state.SetExpanded("group", true)
			f.h.Frame()
			cat = f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
			if cat.Description != "" {
				t.Fatalf("re-expanded Category kept collapsed count: %q", cat.Description)
			}

			pickerClickRole(t, f.h.Tester, ui.RoleButton, "Remove Beta")
			branch = f.h.MustAccessByRole(ui.RoleTreeItem, "Branch")
			if branch.Description != "" {
				t.Fatalf("collapsed Branch kept stale count after deselection: %q", branch.Description)
			}
		})
	}
}

func TestTreeMultiShortPopupKeepsFocusedRowsOnscreen(t *testing.T) {
	const height = 145
	var state picker.TreeSelectState
	state.SetExpanded("group", true)
	ids := ui.NewSignalFunc([]string{"a", "b", "missing"}, slices.Equal)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(180)).Children(func() {
			picker.TreeMultiSelect(ids, &state, treeChoices(), picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices"), Clearable: true, OnChange: func() { changes++ }},
			})
		})
	}, testkit.WithSize(220, height))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
	h.Frame()
	panel := h.MustAccessByRole(ui.RolePopup, "")
	if panel.Bounds.Y < 0 || panel.Bounds.Y+panel.Bounds.H > height {
		t.Fatalf("popup escaped viewport: %v", panel.Bounds)
	}
	assertFocusOnscreen := func(label string) {
		t.Helper()
		row, ok := h.AccessByRole(ui.RoleTreeItem, label)
		if !ok || !row.Focused || row.Offscreen ||
			row.Bounds.Y < panel.Bounds.Y || row.Bounds.Y+row.Bounds.H > panel.Bounds.Y+panel.Bounds.H {
			t.Fatalf("focused row %q is clipped: row=%+v panel=%v", label, row, panel.Bounds)
		}
	}
	assertFocusOnscreen("Alpha")
	lastBefore := h.MustAccessByRole(ui.RoleButton, "移除 missing")
	if !lastBefore.Offscreen {
		t.Fatal("short popup should cap wrapped tags to one complete row")
	}
	h.Scroll(ui.Point{X: panel.Bounds.X + 20, Y: panel.Bounds.Y + 15}, 0, 100)
	lastTag := h.MustAccessByRole(ui.RoleButton, "移除 missing")
	if lastTag.Offscreen {
		t.Fatal("overflow tag is unreachable")
	}
	assertFocusOnscreen("Alpha")

	h.Key(0, ui.KeyEnd)
	assertFocusOnscreen("Last")
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(ids.Peek(), []string{"a", "b", "missing", "last"}) || changes != 1 {
		t.Fatalf("ids=%v changes=%d", ids.Peek(), changes)
	}
}

func TestTreeMultiRemovalChecksAvailability(t *testing.T) {
	for _, action := range []string{"移除 Beta", "清空选择"} {
		t.Run(action, func(t *testing.T) {
			var state picker.TreeSelectState
			ids := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
			changes := 0
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(240)).Disabled(disabled).Children(func() {
					picker.TreeMultiSelect(ids, &state, treeChoices(), picker.TreeMultiSelectOptions{
						TreeSelectOptions: picker.TreeSelectOptions{
							Label:     prop.Str("Choices"),
							Clearable: true,
							OnChange:  func() { changes++ },
						},
					})
				})
			}, testkit.WithSize(320, 600))
			if action == "移除 Beta" {
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
			}
			control := h.MustAccessByRole(ui.RoleButton, action)
			b := control.Bounds
			p := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
			h.Press(p, 0)
			if action == "移除 Beta" {
				disabled.Set(true)
			} else {
				h.SetWindowHidden(true)
			}
			h.Release(p)
			if !slices.Equal(ids.Peek(), []string{"a", "b"}) || changes != 0 {
				t.Fatalf("disabled action changed selection to %v and called back %d times", ids.Peek(), changes)
			}
		})
	}
}

func TestTreeMultiWrappedTagHeightConvergesAndSupportsRTL(t *testing.T) {
	var state picker.TreeSelectState
	state.SetExpanded("group", true)
	nodes := []picker.TreeSelectNode{{ID: "group", Label: "Category"}}
	for i := range 12 {
		id := string(rune('a' + i))
		nodes[0].Children = append(nodes[0].Children, picker.TreeSelectNode{
			ID: id, Label: "Item " + strings.ToUpper(id), Selectable: true,
		})
	}
	ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(220)).Children(func() {
			picker.TreeMultiSelect(ids, &state, nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices")},
			})
		})
	}, testkit.WithSize(320, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
	panel1 := h.MustAccessByRole(ui.RolePopup, "")
	cat1 := h.MustAccessByRole(ui.RoleTreeItem, "Category")

	ids.Set([]string{"a", "b", "c", "d", "e"})
	h.Frame()
	panel2 := h.MustAccessByRole(ui.RolePopup, "")
	cat2 := h.MustAccessByRole(ui.RoleTreeItem, "Category")
	delta := cat2.Bounds.Y - cat1.Bounds.Y
	if delta < 20 || delta > 36 {
		t.Fatalf("expected 1->2 chip row shift ~28 DIP, got %.1f (cat1=%v cat2=%v)", delta, cat1.Bounds, cat2.Bounds)
	}
	if panel2.Bounds.Y+panel2.Bounds.H > 420 {
		t.Fatalf("popup exceeded viewport after wrapping to 2 rows: %v", panel2.Bounds)
	}
	// The availability probe publishes its first paint after the frame.
	if h.FrameRequested() && !h.Animating() {
		h.Frame()
	}
	if h.FrameRequested() {
		t.Fatal("wrapping tag rows left repaint pending")
	}

	ids.Set([]string{"a"})
	h.Frame()
	cat3 := h.MustAccessByRole(ui.RoleTreeItem, "Category")
	if cat3.Bounds.Y != cat1.Bounds.Y {
		t.Fatalf("collapsing back to 1 chip row left stale offset: got %.1f want %.1f (panel1=%v)", cat3.Bounds.Y, cat1.Bounds.Y, panel1.Bounds)
	}
	if h.FrameRequested() {
		t.Fatal("shrinking tag rows left repaint pending")
	}

	h.SetDirection(ui.RightToLeft)
	h.Frame()
	btn := h.MustAccessByRole(ui.RoleButton, "Remove Item A")
	var chipTextBounds ui.Rect
	okText := false
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleText && a.Name == "Item A" && a.Bounds.Y >= panel1.Bounds.Y {
			chipTextBounds, okText = a.Bounds, true
			break
		}
	}
	if !okText {
		t.Fatal("missing RTL chip text")
	}
	if btn.Bounds.X >= chipTextBounds.X {
		t.Fatalf("RTL remove button should sit left of chip label: btn=%v text=%v", btn.Bounds, chipTextBounds)
	}
}

func BenchmarkTreeMultiToggle(b *testing.B) {
	for _, size := range []int{2000, 4000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			f := newMultiTree(b, true)
			f.state.SetExpanded("group", false)
			leaves := make([]picker.TreeSelectNode, size)
			for i := range leaves {
				id := strconv.Itoa(i)
				leaves[i] = picker.TreeSelectNode{ID: id, Label: id, Selectable: true}
			}
			ns := treeChoices()
			ns[0].Children = leaves
			f.nodes.Set(ns)
			f.onChange = func() {
				if len(f.ids.Peek()) != size {
					b.Fatalf("selected %d leaves", len(f.ids.Peek()))
				}
				f.ids.Set(nil)
				f.changes++
			}
			f.h.Frame()
			f.h.MustClick("Choices")
			row := f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
			p := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}
			for b.Loop() {
				f.h.ClickAt(p)
			}
			if f.changes != b.N {
				b.Fatalf("received %d changes for %d toggles", f.changes, b.N)
			}
		})
	}
}

func TestTreeMultiSelectLeafAfterRemovingChildrenClearsArrowHover(t *testing.T) {
	var state picker.TreeSelectState
	ids := ui.NewSignalFunc([]string{}, slices.Equal)
	nodes := ui.NewSignalFunc([]picker.TreeSelectNode{
		{
			ID:         "branch",
			Label:      "Branch",
			Selectable: true,
			Children: []picker.TreeSelectNode{
				{ID: "child", Label: "Child", Selectable: true},
			},
		},
		{
			ID:    "other",
			Label: "Other",
			Children: []picker.TreeSelectNode{
				{ID: "other-child", Label: "Other Child", Selectable: true},
			},
		},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			picker.TreeMultiSelect(ids, &state, nodes, picker.TreeMultiSelectOptions{
				Label:   prop.Str("Choices"),
				Cascade: true,
			})
		})
	}, testkit.WithSize(320, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
	// Remove children from "branch" while keeping "other" as a branch so
	// "branch" retains its 20x20 empty arrow spacer column.
	nodes.Set([]picker.TreeSelectNode{
		{ID: "branch", Label: "Branch", Selectable: true},
		{
			ID:    "other",
			Label: "Other",
			Children: []picker.TreeSelectNode{
				{ID: "other-child", Label: "Other Child", Selectable: true},
			},
		},
	})
	h.Frame()

	row := h.MustAccessByRole(ui.RoleTreeItem, "Branch")
	// Capture the 20x20 leading arrow spacer when hovering the row's label area
	// vs hovering directly over the empty arrow spacer.
	arrowRect := image.Rect(int(row.Bounds.X)+14, int(row.Bounds.Y)+8, int(row.Bounds.X)+30, int(row.Bounds.Y+row.Bounds.H)-8)
	h.MoveTo(ui.Point{X: row.Bounds.X + row.Bounds.W - 20, Y: row.Bounds.Y + row.Bounds.H/2})
	h.Frame()
	labelHoverImg := testkit.CloneRGBA(h.Image())

	arrowPt := ui.Point{X: row.Bounds.X + 20, Y: row.Bounds.Y + row.Bounds.H/2}
	h.MoveTo(arrowPt)
	h.Frame()
	arrowHoverImg := h.Image()

	if diffs := treePixelDiffs(labelHoverImg, arrowHoverImg, arrowRect); diffs > 0 {
		t.Fatalf("empty arrow spacer still painted hover background after node became a leaf (%d changed pixels)", diffs)
	}
	// Clicking the now-empty arrow spacer must toggle row selection instead of being swallowed.
	h.ClickAt(arrowPt)
	if !slices.Equal(ids.Peek(), []string{"branch"}) {
		t.Fatalf("clicking empty arrow spacer on now-leaf row did not select it: ids=%v", ids.Peek())
	}
}

func TestTreeMultiSelectKeyboardTagRemovalPreservesFocusHighlight(t *testing.T) {
	f := newMultiTree(t, true)
	f.h.SetLocale("en")
	f.state.SetExpanded("group", true)
	f.ids.Set([]string{"a", "c"})
	f.h.Frame()

	// Open popup via keyboard so Category is active with keyboard highlight.
	f.h.Key(0, ui.KeyTab)
	f.h.Key(0, ui.KeyDown)
	f.h.Frame()
	f.h.Key(0, ui.KeyHome)
	f.h.MoveTo(ui.Point{X: 310, Y: 480})
	f.h.Frame()
	catRow := f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
	if !catRow.Focused {
		t.Fatalf("expected Category focused: %+v", catRow)
	}
	keyHighlightedCat := testkit.CloneRGBA(f.h.Image())

	// Focus the tag's Remove Alpha button directly and activate it via keyboard Enter.
	if err := f.h.Focus("Remove Alpha"); err != nil {
		t.Fatalf("could not focus Remove Alpha: %v", err)
	}
	f.h.Frame()
	remBtn := f.h.MustAccessByRole(ui.RoleButton, "Remove Alpha")
	if !remBtn.Focused {
		t.Fatalf("Remove Alpha not focused: %+v", remBtn)
	}
	f.h.Key(0, ui.KeyEnter)
	f.h.MoveTo(ui.Point{X: 310, Y: 480})
	f.h.Frame()

	catAfter := f.h.MustAccessByRole(ui.RoleTreeItem, "Category")
	if !catAfter.Focused {
		t.Fatalf("expected keyboard tag removal to restore focus to Category: %+v", catAfter)
	}
	if d := treePixelDiffs(keyHighlightedCat, f.h.Image(), treeInsetRect(catAfter.Bounds, 2)); d != 0 {
		t.Fatalf("keyboard tag removal hid keyboard focus highlight on restored row (%d pixel diffs)", d)
	}
}
