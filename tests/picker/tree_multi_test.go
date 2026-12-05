package picker_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
)

type multiTreeFixture struct {
	state           picker.TreeSelectState
	ids             []string
	nodes           []picker.TreeSelectNode
	options         picker.TreeMultiSelectOptions
	changes, builds int
	tt              *ui.Tester
}

func newMultiTree(cascade bool) *multiTreeFixture {
	f := &multiTreeFixture{nodes: treeChoices()}
	f.state.SetExpanded("group", true)
	f.state.SetExpanded("nested", true)
	f.options = picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: "Choices", Clearable: true, OnChange: func() { f.changes++ }}, Cascade: cascade}
	f.tt = ui.NewTester(func(c *ui.Context) {
		f.builds++
		ui.Column(c).Width(240).Children(func() {
			c.Key("multiple")
			picker.TreeMultiSelect(c, &f.ids, &f.state, f.nodes, f.options)
			ui.Button(c, "Next")
		})
	}, 320, 600)
	return f
}
func (f *multiTreeFixture) open(t *testing.T) {
	t.Helper()
	pickerClickRole(t, f.tt, ui.RolePopUpButton, "Choices")
}
func (f *multiTreeFixture) want(t *testing.T, ids []string, changes int) {
	t.Helper()
	if !slices.Equal(f.ids, ids) || f.changes != changes {
		t.Fatalf("ids=%v changes=%d; want %v / %d", f.ids, f.changes, ids, changes)
	}
}
func TestTreeMultiIndependentAndNativeCheckbox(t *testing.T) {
	f := newMultiTree(false)
	f.open(t)
	multiTreeCheckbox(t, f.tt, "Alpha")
	f.want(t, []string{"a"}, 1)
	pickerClickRole(t, f.tt, ui.RoleTreeItem, "Branch")
	f.want(t, []string{"a", "nested"}, 2)
	multiTreeCheckbox(t, f.tt, "Beta")
	f.want(t, []string{"a", "nested", "b"}, 3)
	a, _ := f.tt.AccessByRole(ui.RolePopUpButton, "Choices")
	if !a.Expanded {
		t.Fatal("toggle dismissed")
	}
	// Category row is neither a selection nor a disclosure target.
	pickerClickRole(t, f.tt, ui.RoleTreeItem, "Category")
	f.want(t, []string{"a", "nested", "b"}, 3)
	if !f.state.Expanded("group") {
		t.Fatal("category row collapsed")
	}
	multiTreeCheckbox(t, f.tt, "Alpha")
	f.want(t, []string{"nested", "b"}, 4)
}
func TestTreeMultiCascadeMixedAndPreservation(t *testing.T) {
	f := newMultiTree(true)
	// A collapsed branch can contain multiple leaves with the same selection ID.
	f.nodes[0].Children = append(f.nodes[0].Children, picker.TreeSelectNode{ID: "additional", Label: "Additional", Children: []picker.TreeSelectNode{{ID: "a", Label: "Other alpha", Selectable: true}}})
	f.ids = []string{"unknown", "locked"}
	f.tt.Frame()
	f.open(t)
	multiTreeCheckbox(t, f.tt, "Category")
	f.want(t, []string{"unknown", "locked", "a", "b", "c"}, 1)
	multiTreeCheckbox(t, f.tt, "Beta")
	f.want(t, []string{"unknown", "locked", "a", "c"}, 2)
	a, _ := f.tt.AccessByRole(ui.RoleTreeItem, "Category")
	if !a.Mixed {
		t.Fatal("parent not mixed")
	}
	multiTreeCheckbox(t, f.tt, "Category")
	f.want(t, []string{"unknown", "locked", "a", "c", "b"}, 3)
	multiTreeCheckbox(t, f.tt, "Category")
	f.want(t, []string{"unknown", "locked"}, 4)
	// Explicit removal remains independent of tree availability.
	f.tt.Key(0, ui.KeyEscape)
	f.nodes = nil
	f.tt.Frame()
	f.open(t)
	pickerClickRole(t, f.tt, ui.RoleButton, "移除 unknown")
	f.want(t, []string{"locked"}, 5)
}
func TestTreeMultiNavigationFoldAndExternalUpdates(t *testing.T) {
	f := newMultiTree(true)
	f.open(t)
	f.tt.Key(0, ui.KeyEnd)
	treeFocused(t, f.tt, "Last")
	f.want(t, nil, 0)
	f.tt.Key(0, ui.KeySpace)
	f.want(t, []string{"last"}, 1)
	f.tt.Key(0, ui.KeyHome)
	f.tt.Key(0, ui.KeyLeft)
	if f.state.Expanded("group") {
		t.Fatal("Left did not collapse")
	}
	f.want(t, []string{"last"}, 1)
	f.ids = []string{"b", "absent"}
	f.tt.Frame()
	f.want(t, []string{"b", "absent"}, 1)
	f.tt.Key(0, ui.KeyEscape)
	f.open(t)
	pickerClickRole(t, f.tt, ui.RoleButton, "移除 absent")
	f.want(t, []string{"b"}, 2)
	f.tt.Key(0, ui.KeyEscape)
	if !f.tt.Focused("Choices") {
		t.Fatal("Escape did not restore trigger")
	}
}

// Checkboxes are native pointer targets within native tree items. The pinned
// SDK exposes tree items as accessibility leaves; checked/mixed live on the row.
func multiTreeCheckbox(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTreeItem, label)
	if !ok {
		t.Fatal(label)
	}
	tt.ClickAt(a.Bounds.X+12+16*float32(a.Level-1)+20+14, a.Bounds.Y+a.Bounds.H/2)
}

func TestTreeMultiDismissalDisabledAndIdle(t *testing.T) {
	f := newMultiTree(true)
	f.ids = []string{"locked"}
	f.tt.Frame()
	f.open(t)
	pickerClickRole(t, f.tt, ui.RoleTreeItem, "Locked")
	f.want(t, []string{"locked"}, 0)
	a, _ := f.tt.AccessByRole(ui.RoleTreeItem, "Locked")
	if !a.Disabled || !(a.Checked || a.Selected) {
		t.Fatalf("disabled existing selection hidden: %+v", a)
	}
	f.tt.Key(0, ui.KeyEscape)
	f.open(t)
	f.tt.Key(0, ui.KeyHome)
	f.tt.Key(0, ui.KeySpace)
	f.want(t, []string{"locked", "a", "b", "c"}, 1)
	f.tt.Advance(time.Second)
	before := f.builds
	f.tt.Advance(2 * time.Second)
	if f.builds != before || f.tt.FramePending() {
		t.Fatal("idle selection keeps rebuilding")
	}
	f.tt.Key(0, ui.KeyTab)
	trigger, _ := f.tt.AccessByRole(ui.RolePopUpButton, "Choices")
	if trigger.Expanded {
		t.Fatal("Tab did not dismiss")
	}
	f.want(t, []string{"locked", "a", "b", "c"}, 1)
	f.options.Disabled = true
	f.tt.Frame()
	f.open(t)
	f.want(t, []string{"locked", "a", "b", "c"}, 1)
	f.options.Disabled = false
	f.nodes[0].Children[1].Disabled = true
	f.tt.Frame()
	f.open(t)
	// A disabled branch is excluded from the group batch; its selected leaf remains.
	pickerClickRole(t, f.tt, ui.RoleTreeItem, "Category")
	f.want(t, []string{"locked", "b"}, 2)
	f.tt.Key(0, ui.KeyEscape)
	pickerClickRole(t, f.tt, ui.RoleButton, "清空选择")
	f.want(t, nil, 3)
}

func TestTreeMultiNarrowOverflowAndReorder(t *testing.T) {
	state := picker.TreeSelectState{}
	ids := []string{"a", "b", "missing"}
	nodes := treeChoices()
	nodes[0].Children[0].Label = "A very long selected resource name which must not grow the field"
	state.SetExpanded("group", true)
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(180).Children(func() {
			picker.TreeMultiSelect(c, &ids, &state, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: "Narrow", Clearable: true, OnChange: func() { changes++ }}})
		})
	}, 220, 500)
	field, _ := tt.AccessByRole(ui.RoleGroup, "Narrow")
	if field.Bounds.H > 40 || field.Bounds.W > 180 {
		t.Fatalf("unbounded field: %v", field.Bounds)
	}
	pickerClickRole(t, tt, ui.RolePopUpButton, "Narrow")
	popup, _ := tt.AccessByRole(ui.RolePopup, "")
	if popup.Bounds.W > 180 {
		t.Fatal("popup overflow")
	}
	nodes[0].Children[0], nodes[0].Children[2] = nodes[0].Children[2], nodes[0].Children[0]
	tt.Frame()
	if !slices.Equal(ids, []string{"a", "b", "missing"}) || changes != 0 {
		t.Fatal("reorder changed selection")
	}
	tt.Key(0, ui.KeyEscape)
	pickerClickRole(t, tt, ui.RoleButton, "清空选择")
	if len(ids) != 0 || changes != 1 {
		t.Fatal("clear failed")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduce motion left repaint pending")
	}
}

func TestTreeMultiSelectedTagsDoNotRunIntoTree(t *testing.T) {
	f := newMultiTree(true)
	f.ids = []string{"a", "b", "c", "missing", "extra-one", "extra-two", "extra-three"}
	f.options.MissingLabels = map[string]string{
		"missing":     "Missing item",
		"extra-one":   "Extra One",
		"extra-two":   "Extra Two",
		"extra-three": "Extra Three",
	}
	f.tt.Frame()
	f.open(t)
	first, okFirst := f.tt.AccessByRole(ui.RoleButton, "移除 Alpha")
	second, okSecond := f.tt.AccessByRole(ui.RoleButton, "移除 Beta")
	if !okFirst || first.Offscreen || !okSecond || second.Offscreen {
		t.Fatal("compact wrapped tags should place first two items onscreen")
	}
	if first.Bounds.Y != second.Bounds.Y {
		t.Fatalf("compact short tags should wrap horizontally on the same row: first=%v second=%v", first.Bounds, second.Bounds)
	}
	category, _ := f.tt.AccessByRole(ui.RoleTreeItem, "Category")
	if category.Bounds.Y < second.Bounds.Y+second.Bounds.H+8 {
		t.Fatalf("selected tags and tree have no separation: tag=%v tree=%v", second.Bounds, category.Bounds)
	}
	hidden, _ := f.tt.AccessByRole(ui.RoleButton, "移除 Extra Three")
	if !hidden.Offscreen {
		t.Fatal("overflow tag escaped selected viewport")
	}
	// Scroll the selected region only; tree position must remain unchanged.
	f.tt.Scroll(first.Bounds.X, first.Bounds.Y+10, 0, 120)
	last, _ := f.tt.AccessByRole(ui.RoleButton, "移除 Extra Three")
	if last.Offscreen {
		t.Fatal("last selected ID is unreachable")
	}
	after, _ := f.tt.AccessByRole(ui.RoleTreeItem, "Category")
	if after.Bounds.Y != category.Bounds.Y {
		t.Fatal("tag scroll moved the tree")
	}
	pickerClickRole(t, f.tt, ui.RoleButton, "移除 Extra Three")
	f.want(t, []string{"a", "b", "c", "missing", "extra-one", "extra-two"}, 1)
}

func TestTreeMultiTagLabelsFollowHostEdits(t *testing.T) {
	f := newMultiTree(false)
	f.state.SetExpanded("group", false)
	f.nodes[0].Disabled = true
	f.nodes[0].Children[0].Label = "Beta"
	f.nodes = append(f.nodes, picker.TreeSelectNode{ID: "group", Children: []picker.TreeSelectNode{
		{ID: "unknown", Label: "Hidden duplicate branch"},
	}})
	f.ids = []string{"b", "a", "missing", "unknown"}
	f.options.MissingLabels = map[string]string{"b": "Saved Beta", "missing": "Saved"}
	f.tt.Frame()
	f.open(t)

	wantTags := func(want ...string) {
		t.Helper()
		var got []string
		for _, a := range f.tt.AccessAll() {
			if a.Role == ui.RoleText {
				got = append(got, a.Name)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("tag labels = %q, want %q", got, want)
		}
	}
	wantTags("Beta", "Beta", "Saved", "unknown")

	f.nodes[0].Children[1].Children[0].ID = "replacement"
	f.nodes[0].Children[0].Label = "Renamed"
	f.options.MissingLabels["missing"] = "Revised"
	f.tt.Frame()
	wantTags("Saved Beta", "Renamed", "Revised", "unknown")
	f.want(t, []string{"b", "a", "missing", "unknown"}, 0)

	pickerClickRole(t, f.tt, ui.RoleButton, "移除 Renamed")
	f.want(t, []string{"b", "missing", "unknown"}, 1)
	wantTags("Saved Beta", "Revised", "unknown")
}

func TestTreeMultiHighlightedCheckboxKeepsVisibleBox(t *testing.T) {
	for _, ids := range [][]string{{"a"}, {"a", "b", "c"}} {
		f := newMultiTree(true)
		f.ids = ids
		f.tt.Frame()
		f.open(t)
		row, _ := f.tt.AccessByRole(ui.RoleTreeItem, "Category")
		f.tt.Move(row.Bounds.X+row.Bounds.W-8, row.Bounds.Y+row.Bounds.H/2)
		img := f.tt.Image()
		// Read the checkbox fill near its corner (12 start + 20 arrow + 12 gap + 5 box inset = 49),
		// away from the check/dash, and the highlighted row's empty trailing area.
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
	f := newMultiTree(false)
	f.open(t)
	multiTreeCheckbox(t, f.tt, "Alpha")
	f.tt.Key(0, ui.KeyEscape)
	if _, hasSingleRemove := f.tt.AccessByRole(ui.RoleButton, "移除 Alpha"); hasSingleRemove {
		t.Fatal("closed tree multi trigger unexpectedly exposed per-chip remove button")
	}
	pickerClickRole(t, f.tt, ui.RoleButton, "清空选择")
	f.want(t, nil, 2)
	if !f.tt.Focused("Choices") {
		t.Fatal("clear did not return focus to retained trigger")
	}
	f.tt.Key(0, ui.KeyDown)
	treeFocused(t, f.tt, "Alpha")
	f.tt.Key(0, ui.KeySpace)
	f.want(t, []string{"a"}, 3)
}

func TestTreeMultiCollapsedParentShowsSelectedDescendantCount(t *testing.T) {
	for _, cascade := range []bool{false, true} {
		name := "independent"
		if cascade {
			name = "cascade"
		}
		t.Run(name, func(t *testing.T) {
			f := newMultiTree(cascade)
			f.tt.SetLocale("en")
			f.ids = []string{"a", "b"}
			f.state.SetExpanded("group", true)
			f.state.SetExpanded("nested", false)
			f.tt.Frame()
			f.open(t)

			// Expanded parent hides collapsed count; collapsed child branch shows count 1.
			cat, ok := f.tt.AccessByRole(ui.RoleTreeItem, "Category")
			if !ok || cat.Description != "" {
				t.Fatalf("expanded Category should not show collapsed count: %+v", cat)
			}
			branch, ok := f.tt.AccessByRole(ui.RoleTreeItem, "Branch")
			if !ok || branch.Description != "1 item selected" {
				t.Fatalf("collapsed Branch description = %q, want %q", branch.Description, "1 item selected")
			}

			// Collapsing top-level Category aggregates both selected descendants (Alpha + Beta).
			f.state.SetExpanded("group", false)
			f.tt.Frame()
			cat, ok = f.tt.AccessByRole(ui.RoleTreeItem, "Category")
			if !ok || cat.Description != "2 items selected" {
				t.Fatalf("collapsed Category description = %q, want %q", cat.Description, "2 items selected")
			}

			// Expanding Category clears its collapsed count while Branch retains its own.
			f.state.SetExpanded("group", true)
			f.tt.Frame()
			cat, _ = f.tt.AccessByRole(ui.RoleTreeItem, "Category")
			if cat.Description != "" {
				t.Fatalf("re-expanded Category kept collapsed count: %q", cat.Description)
			}

			// Removing Beta inside the popup clears Branch's collapsed count immediately.
			pickerClickRole(t, f.tt, ui.RoleButton, "Remove Beta")
			branch, _ = f.tt.AccessByRole(ui.RoleTreeItem, "Branch")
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
	ids := []string{"a", "b", "missing"}
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(180).Children(func() {
			picker.TreeMultiSelect(c, &ids, &state, treeChoices(), picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: "Choices", Clearable: true, OnChange: func() { changes++ }},
			})
		})
	}, 220, height)

	pickerClickRole(t, tt, ui.RolePopUpButton, "Choices")
	panel, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok || panel.Bounds.Y < 0 || panel.Bounds.Y+panel.Bounds.H > height {
		t.Fatalf("popup escaped viewport: %v", panel.Bounds)
	}
	assertFocusOnscreen := func(label string) {
		t.Helper()
		row, ok := tt.AccessByRole(ui.RoleTreeItem, label)
		if !ok || !row.Focused || row.Offscreen ||
			row.Bounds.Y < panel.Bounds.Y || row.Bounds.Y+row.Bounds.H > panel.Bounds.Y+panel.Bounds.H {
			t.Fatalf("focused row %q is clipped: row=%+v panel=%v", label, row, panel.Bounds)
		}
	}
	assertFocusOnscreen("Alpha")
	lastBefore, ok := tt.AccessByRole(ui.RoleButton, "移除 missing")
	if !ok || !lastBefore.Offscreen {
		t.Fatal("short popup should cap wrapped tags to one complete row")
	}
	tt.Scroll(panel.Bounds.X+20, panel.Bounds.Y+15, 0, 100)
	lastTag, ok := tt.AccessByRole(ui.RoleButton, "移除 missing")
	if !ok || lastTag.Offscreen {
		t.Fatal("overflow tag is unreachable")
	}
	assertFocusOnscreen("Alpha")

	tt.Key(0, ui.KeyEnd)
	assertFocusOnscreen("Last")
	tt.Key(0, ui.KeyEnter)
	if !slices.Equal(ids, []string{"a", "b", "missing", "last"}) || changes != 1 {
		t.Fatalf("ids=%v changes=%d", ids, changes)
	}
}

func TestTreeMultiRemovalChecksAvailability(t *testing.T) {
	for _, action := range []string{"移除 Beta", "清空选择"} {
		t.Run(action, func(t *testing.T) {
			var state picker.TreeSelectState
			ids, changes, disabled := []string{"a", "b"}, 0, false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Width(240).Children(func() {
					picker.TreeMultiSelect(c, &ids, &state, treeChoices(), picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{
						Label: "Choices", Clearable: true, OnChange: func() { changes++ },
					}})
				}).Disabled(disabled)
			}, 320, 600)
			if action == "移除 Beta" {
				pickerClickRole(t, tt, ui.RolePopUpButton, "Choices")
			}
			control, ok := tt.AccessByRole(ui.RoleButton, action)
			if !ok {
				t.Fatalf("missing %q", action)
			}
			b := control.Bounds
			x, y := b.X+b.W/2, b.Y+b.H/2
			tt.Press(x, y)
			if action == "移除 Beta" {
				disabled = true
			} else {
				tt.SetWindowHidden(true)
			}
			tt.Release(x, y)
			if !slices.Equal(ids, []string{"a", "b"}) || changes != 0 {
				t.Fatalf("disabled action changed selection to %v and called back %d times", ids, changes)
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
	ids := []string{"a"}
	tt := ui.NewTesterWith(func(c *ui.Context) {
		ui.Column(c).Width(220).Children(func() {
			picker.TreeMultiSelect(c, &ids, &state, nodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: "Choices"},
			})
		})
	}, 320, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()

	pickerClickRole(t, tt, ui.RolePopUpButton, "Choices")
	panel1, ok := tt.AccessByRole(ui.RolePopup, "")
	if !ok {
		t.Fatal("popup did not open")
	}
	cat1, ok := tt.AccessByRole(ui.RoleTreeItem, "Category")
	if !ok {
		t.Fatal("missing Category row")
	}

	// Expanding from 1 chip row to 2 wrapped chip rows must update tree position immediately
	// in the same frame without overflowing the popup budget.
	ids = []string{"a", "b", "c", "d", "e"}
	tt.Frame()
	panel2, _ := tt.AccessByRole(ui.RolePopup, "")
	cat2, _ := tt.AccessByRole(ui.RoleTreeItem, "Category")
	delta := cat2.Bounds.Y - cat1.Bounds.Y
	if delta < 20 || delta > 36 {
		t.Fatalf("expected 1->2 chip row shift ~28 DIP, got %.1f (cat1=%v cat2=%v)", delta, cat1.Bounds, cat2.Bounds)
	}
	if panel2.Bounds.Y+panel2.Bounds.H > 420 {
		t.Fatalf("popup exceeded viewport after wrapping to 2 rows: %v", panel2.Bounds)
	}
	if tt.FramePending() {
		t.Fatal("wrapping tag rows left repaint pending")
	}

	// Collapsing back to 1 chip row must immediately reclaim the vertical space with no stale gap.
	ids = []string{"a"}
	tt.Frame()
	cat3, _ := tt.AccessByRole(ui.RoleTreeItem, "Category")
	if cat3.Bounds.Y != cat1.Bounds.Y {
		t.Fatalf("collapsing back to 1 chip row left stale offset: got %.1f want %.1f (panel1=%v)", cat3.Bounds.Y, cat1.Bounds.Y, panel1.Bounds)
	}
	if tt.FramePending() {
		t.Fatal("shrinking tag rows left repaint pending")
	}

	// RTL layout mirrors chip padding and keeps the remove button on the leading-end (left) side.
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "Remove Item A")
	var chipTextBounds ui.Rect
	okText := false
	for _, a := range tt.AccessAll() {
		if a.Role == ui.RoleText && a.Name == "Item A" && a.Bounds.Y >= panel1.Bounds.Y {
			chipTextBounds, okText = a.Bounds, true
			break
		}
	}
	if !ok || !okText {
		t.Fatalf("missing RTL chip elements: btn=%v text=%v", ok, okText)
	}
	if btn.Bounds.X >= chipTextBounds.X {
		t.Fatalf("RTL remove button should sit left of chip label: btn=%v text=%v", btn.Bounds, chipTextBounds)
	}
}

func BenchmarkTreeMultiToggle(b *testing.B) {
	for _, size := range []int{2000, 4000} {
		b.Run(strconv.Itoa(size), func(b *testing.B) {
			f := newMultiTree(true)
			f.state.SetExpanded("group", false)
			leaves := make([]picker.TreeSelectNode, size)
			for i := range leaves {
				id := strconv.Itoa(i)
				leaves[i] = picker.TreeSelectNode{ID: id, Label: id, Selectable: true}
			}
			f.nodes[0].Children = leaves
			// Restore an empty selection after each action to exclude chip layout.
			f.options.OnChange = func() {
				if len(f.ids) != size {
					b.Fatalf("selected %d leaves", len(f.ids))
				}
				f.ids = f.ids[:0]
				f.changes++
			}
			f.tt.Frame()
			if err := f.tt.Click("Choices"); err != nil {
				b.Fatal(err)
			}
			row, ok := f.tt.AccessByRole(ui.RoleTreeItem, "Category")
			if !ok {
				b.Fatal("missing branch")
			}
			x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2
			for b.Loop() {
				f.tt.ClickAt(x, y)
			}
			if f.changes != b.N {
				b.Fatalf("received %d changes for %d toggles", f.changes, b.N)
			}
		})
	}
}
