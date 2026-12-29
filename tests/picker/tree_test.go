package picker_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func treeChoices() []picker.TreeSelectNode {
	return []picker.TreeSelectNode{
		{ID: "group", Label: "Category", Children: []picker.TreeSelectNode{
			{ID: "a", Label: "Alpha", Selectable: true},
			{ID: "nested", Label: "Branch", Selectable: true, Children: []picker.TreeSelectNode{
				{ID: "b", Label: "Beta", Selectable: true},
			}},
			{ID: "locked", Label: "Locked", Selectable: true, Disabled: true},
			{ID: "c", Label: "Gamma", Selectable: true},
		}},
		{ID: "last", Label: "Last", Selectable: true},
	}
}

type treeFixture struct {
	state    picker.TreeSelectState
	value    *ui.Signal[string]
	nodes    *ui.Signal[[]picker.TreeSelectNode]
	disabled *ui.Signal[bool]
	loading  *ui.Signal[bool]
	errText  *ui.Signal[string]
	missing  *ui.Signal[map[string]string]
	changes  int
	h        *testkit.Harness
}

func newTreeFixture(t testing.TB) *treeFixture {
	t.Helper()
	f := &treeFixture{
		value:    ui.NewSignal(""),
		nodes:    ui.NewSignalFunc(treeChoices(), nil),
		disabled: ui.NewSignal(false),
		loading:  ui.NewSignal(false),
		errText:  ui.NewSignal(""),
		missing:  ui.NewSignalFunc[map[string]string](nil, nil),
	}
	f.h = testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			picker.TreeSelect(f.value, &f.state, f.nodes, picker.TreeSelectOptions{
				Label:         prop.Str("Choice"),
				Clearable:     true,
				Loading:       f.loading.Get,
				Error:         f.errText.Get,
				MissingLabels: f.missing.Get,
				OnChange:      func() { f.changes++ },
			}).Disabled(f.disabled)
			ui.Button("Next")
		})
	}, testkit.WithSize(320, 500))
	return f
}

func (f *treeFixture) open(t *testing.T) {
	t.Helper()
	pickerClickRole(t, f.h.Tester, ui.RolePopUpButton, "Choice")
}

func treeFocused(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTreeItem, label)
	if !ok || !a.Focused {
		t.Fatalf("expected tree focus on %s: %+v", label, a)
	}
}

func treeOpen(t *testing.T, f *treeFixture, want bool) {
	t.Helper()
	a, ok := f.h.AccessByRole(ui.RolePopUpButton, "Choice")
	if !ok || a.Expanded != want {
		t.Fatalf("popup open=%v, want %v", a.Expanded, want)
	}
}

func treeArrow(t *testing.T, f *treeFixture, label string) {
	t.Helper()
	a := f.h.MustAccessByRole(ui.RoleTreeItem, label)
	f.h.ClickAt(ui.Point{X: a.Bounds.X + 20 + 16*float32(a.Level-1), Y: a.Bounds.Y + a.Bounds.H/2})
}

func TestTreeSelectDisclosureAndExplicitSelection(t *testing.T) {
	f := newTreeFixture(t)
	f.open(t)
	treeOpen(t, f, true)
	treeArrow(t, f, "Category")
	if !f.state.Expanded("group") || f.value.Peek() != "" || f.changes != 0 {
		t.Fatal("disclosure selected or failed")
	}
	treeOpen(t, f, true)
	treeArrow(t, f, "Branch")
	if !f.state.Expanded("nested") || f.value.Peek() != "" || f.changes != 0 {
		t.Fatal("selectable branch arrow selected")
	}
	pickerClickRole(t, f.h.Tester, ui.RoleTreeItem, "Beta")
	if f.value.Peek() != "b" || f.changes != 1 {
		t.Fatalf("value=%q changes=%d", f.value.Peek(), f.changes)
	}
	treeOpen(t, f, false)
	f.open(t)
	a := f.h.MustAccessByRole(ui.RoleTreeItem, "Branch")
	f.h.ClickAt(ui.Point{X: a.Bounds.X + a.Bounds.W - 20, Y: a.Bounds.Y + a.Bounds.H/2})
	if f.value.Peek() != "nested" || f.changes != 2 {
		t.Fatalf("parent value=%q changes=%d", f.value.Peek(), f.changes)
	}
}

func TestTreeSelectNativeKeyboardAndEscape(t *testing.T) {
	f := newTreeFixture(t)
	f.open(t)
	f.h.Frame()
	treeFocused(t, f.h.Tester, "Category")
	f.h.Key(0, ui.KeyRight)
	if !f.state.Expanded("group") {
		t.Fatal("Right did not expand")
	}
	f.h.Key(0, ui.KeyRight)
	treeFocused(t, f.h.Tester, "Alpha")
	f.h.Key(0, ui.KeyDown)
	treeFocused(t, f.h.Tester, "Branch")
	f.h.Key(0, ui.KeyRight)
	f.h.Key(0, ui.KeyRight)
	treeFocused(t, f.h.Tester, "Beta")
	f.h.Key(0, ui.KeyLeft)
	treeFocused(t, f.h.Tester, "Branch")
	f.h.Key(0, ui.KeyLeft)
	if f.state.Expanded("nested") {
		t.Fatal("Left did not collapse")
	}
	f.h.Key(0, ui.KeyDown)
	treeFocused(t, f.h.Tester, "Gamma")
	f.h.Key(0, ui.KeyUp)
	treeFocused(t, f.h.Tester, "Branch")
	f.h.Key(0, ui.KeyEscape)
	treeOpen(t, f, false)
	a := f.h.MustAccessByRole(ui.RolePopUpButton, "Choice")
	if !a.Focused || f.value.Peek() != "" || f.changes != 0 {
		t.Fatalf("Escape value/focus: %+v", a)
	}
	f.h.Key(0, ui.KeyDown)
	f.h.Frame()
	treeOpen(t, f, true)
	f.h.Key(0, ui.KeyEnd)
	treeFocused(t, f.h.Tester, "Last")
	f.h.Key(0, ui.KeyEnter)
	if f.value.Peek() != "last" || f.changes != 1 {
		t.Fatal("Enter failed")
	}
}

func TestTreeSelectFoldedFocusHostValueAndClear(t *testing.T) {
	f := newTreeFixture(t)
	f.state.SetExpanded("group", true)
	f.state.SetExpanded("nested", true)
	f.value.Set("b")
	f.h.Frame()
	f.open(t)
	f.h.Frame()
	treeFocused(t, f.h.Tester, "Beta")
	f.state.SetExpanded("group", false)
	f.h.Frame()
	f.h.Frame()
	treeFocused(t, f.h.Tester, "Category")
	if f.value.Peek() != "b" || !f.h.HasText("Beta") || f.changes != 0 {
		t.Fatal("fold lost selection")
	}
	f.value.Set("missing")
	f.missing.Set(map[string]string{"missing": "Previous choice"})
	f.nodes.Set(nil)
	f.h.Frame()
	if f.value.Peek() != "missing" || !f.h.HasText("Previous choice") || f.changes != 0 {
		t.Fatal("host value discarded")
	}
	f.h.Key(0, ui.KeyEscape)
	f.h.MustClick("清空选择")
	if f.value.Peek() != "" || f.changes != 1 {
		t.Fatal("clear absent value failed")
	}
}

func TestTreeSelectUnavailableAndDismissal(t *testing.T) {
	f := newTreeFixture(t)
	f.state.SetExpanded("group", true)
	f.open(t)
	pickerClickRole(t, f.h.Tester, ui.RoleTreeItem, "Locked")
	if f.value.Peek() != "" || f.changes != 0 {
		t.Fatal("disabled confirmed")
	}
	f.h.Key(0, ui.KeyEscape)
	f.disabled.Set(true)
	f.h.Frame()
	f.open(t)
	treeOpen(t, f, false)
	f.disabled.Set(false)
	f.h.Frame()
	f.open(t)
	f.h.Frame()
	f.h.Key(0, ui.KeyTab)
	treeOpen(t, f, false)
	f.open(t)
	tree := f.h.MustAccessByRole(ui.RoleTree, "Choice")
	trig := f.h.MustAccessByRole(ui.RolePopUpButton, "Choice")
	f.h.ClickOutside(ui.Rect{
		X: min(tree.Bounds.X, trig.Bounds.X),
		Y: min(tree.Bounds.Y, trig.Bounds.Y),
		W: max(tree.Bounds.X+tree.Bounds.W, trig.Bounds.X+trig.Bounds.W) - min(tree.Bounds.X, trig.Bounds.X),
		H: max(tree.Bounds.Y+tree.Bounds.H, trig.Bounds.Y+trig.Bounds.H) - min(tree.Bounds.Y, trig.Bounds.Y),
	})
	treeOpen(t, f, false)
	if f.value.Peek() != "" || f.changes != 0 {
		t.Fatal("dismissal selected")
	}
}

func TestTreeSelectCategoryReopenAndStableIDs(t *testing.T) {
	f := newTreeFixture(t)
	f.open(t)
	f.h.Frame()
	f.h.Key(0, ui.KeyEnter)
	if !f.state.Expanded("group") || f.value.Peek() != "" || f.changes != 0 {
		t.Fatal("category Enter confirmed")
	}
	f.h.Key(0, ui.KeyRight)
	f.h.Key(0, ui.KeyEnter)
	if f.value.Peek() != "a" || f.changes != 1 {
		t.Fatal("leaf confirmation failed")
	}
	f.open(t)
	f.h.Frame()
	treeFocused(t, f.h.Tester, "Alpha")
	f.h.Key(0, ui.KeyEnter)
	if f.changes != 1 {
		t.Fatal("unchanged confirmation emitted change")
	}
	ns := treeChoices()
	ns[0].Children[0].Label = "Duplicate"
	ns[0].Children[3].Label = "Duplicate"
	ns[0].Children[0], ns[0].Children[3] = ns[0].Children[3], ns[0].Children[0]
	f.nodes.Set(ns)
	f.h.Frame()
	if f.value.Peek() != "a" || f.changes != 1 {
		t.Fatal("reorder replaced value")
	}
	f.open(t)
	f.h.Key(0, ui.KeyEscape)
	if !f.state.Expanded("group") || f.value.Peek() != "a" || f.changes != 1 {
		t.Fatal("reopen lost state")
	}
}

func TestTreeSelectStatusAndClearTabDismissal(t *testing.T) {
	for _, status := range []string{"loading", "error", "empty"} {
		t.Run(status, func(t *testing.T) {
			f := newTreeFixture(t)
			f.value.Set("b")
			switch status {
			case "loading":
				f.loading.Set(true)
			case "error":
				f.errText.Set("Unavailable")
			case "empty":
				f.nodes.Set(nil)
			}
			f.h.Frame()
			f.open(t)
			f.h.Key(0, ui.KeyDown)
			f.h.Key(0, ui.KeyEnter)
			if f.value.Peek() != "b" || f.changes != 0 {
				t.Fatal("status confirmed")
			}
			f.h.Key(0, ui.KeyEscape)
			treeOpen(t, f, false)
			f.open(t)
			f.h.Key(0, ui.KeyTab)
			f.h.Key(0, ui.KeyTab)
			treeOpen(t, f, false)
			if f.value.Peek() != "b" || f.changes != 0 {
				t.Fatal("Tab changed value")
			}
		})
	}
}

func TestTreeSelectNarrowRowsKeepWholeHitArea(t *testing.T) {
	for _, dark := range []bool{false, true} {
		state := picker.TreeSelectState{}
		state.SetExpanded("group", true)
		state.SetExpanded("nested", true)
		selected := ui.NewSignal("b")
		long := "A long resource label with enough words to wrap in a narrow picker"
		nodes := treeChoices()
		nodes[0].Children[1].Children[0].Label = long
		mode := theme.AppearanceLight
		if dark {
			mode = theme.AppearanceDark
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(220)).Children(func() {
				picker.TreeSelect(selected, &state, nodes, picker.TreeSelectOptions{Label: prop.Str("Choice"), Clearable: true})
			})
		}, testkit.WithSize(260, 500), testkit.WithMode(mode))

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
		root := h.MustAccessByRole(ui.RoleTreeItem, "Category")
		child := h.MustAccessByRole(ui.RoleTreeItem, long)
		if root.Bounds.X != child.Bounds.X || root.Bounds.W != child.Bounds.W || child.Bounds.W > 220 || child.Bounds.H <= root.Bounds.H {
			t.Fatalf("dark=%v broken row area/wrapping: root=%v child=%v", dark, root.Bounds, child.Bounds)
		}
		h.MoveTo(ui.Point{X: child.Bounds.X + child.Bounds.W - 8, Y: child.Bounds.Y + 8})
		if selected.Peek() != "b" {
			t.Fatal("hover changed value")
		}
		if child.Level != 3 {
			t.Fatalf("tree level %d", child.Level)
		}
		h.Key(0, ui.KeyEscape)
		if selected.Peek() != "b" {
			t.Fatal("narrow presentation changed value")
		}
	}
}

func TestTreeSelectTabFollowsTriggerOrder(t *testing.T) {
	for _, value := range []string{"", "a"} {
		for _, reverse := range []bool{false, true} {
			f := newTreeFixture(t)
			f.value.Set(value)
			f.h.Frame()
			f.open(t)
			f.h.Frame()
			mods := ui.Modifiers(0)
			want := "Next"
			if value != "" {
				want = "清空选择"
			}
			if reverse {
				mods = ui.Shift
				want = "Choice"
			}
			f.h.Key(mods, ui.KeyTab)
			treeOpen(t, f, false)
			if _, visible := f.h.AccessByRole(ui.RolePopup, ""); visible {
				t.Fatal("Tab left a visible popup after dismissal")
			}
			if !f.h.Focused(want) {
				t.Fatalf("value=%q reverse=%v: Tab did not focus %q", value, reverse, want)
			}
			if f.value.Peek() != value || f.changes != 0 {
				t.Fatal("Tab changed the host value")
			}
		}
	}
}

func TestTreeSelectDisclosureButtonClosesOpenPopup(t *testing.T) {
	f := newTreeFixture(t)
	f.open(t)
	pickerClickRole(t, f.h.Tester, ui.RoleButton, "展开或收起选项")
	treeOpen(t, f, false)
	if f.value.Peek() != "" || f.changes != 0 {
		t.Fatal("disclosure changed the value")
	}
}

func TestTreeSelectPopupKeepsFieldAlignment(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, above := range []bool{false, true} {
			state := picker.TreeSelectState{}
			value := ui.NewSignal("a")
			h := testkit.New(t, func() {
				pane := ui.Column().Style(s.Width(280), s.Margin(0, 12))
				if rtl {
					pane.Direction(ui.RightToLeft)
				}
				if above {
					pane.Style(s.Padding(220, 0, 0, 0))
				}
				pane.Children(func() {
					picker.TreeSelect(value, &state, treeChoices(), picker.TreeSelectOptions{Label: prop.Str("Choice"), Clearable: true})
				})
			}, testkit.WithSize(320, 320))
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			field := h.MustAccessByRole(ui.RoleGroup, "Choice")
			popup := h.MustAccessByRole(ui.RolePopup, "")
			if popup.Bounds.X != field.Bounds.X || popup.Bounds.W != field.Bounds.W {
				t.Fatalf("rtl=%v above=%v: popup/field edges differ: %v / %v", rtl, above, popup.Bounds, field.Bounds)
			}
			gap := popup.Bounds.Y - field.Bounds.Y - field.Bounds.H
			if above {
				gap = field.Bounds.Y - popup.Bounds.Y - popup.Bounds.H
			}
			if gap != 4 {
				t.Fatalf("rtl=%v above=%v: popup gap=%v, want 4", rtl, above, gap)
			}
		}
	}
}

func TestTreeSelectOutsidePressKeepsTargetFocus(t *testing.T) {
	state := picker.TreeSelectState{}
	selected := ui.NewSignal("a")
	changes := 0
	h := testkit.New(t, func() {
		ui.Row().Style(s.Gap(16)).Children(func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				picker.TreeSelect(selected, &state, treeChoices(), picker.TreeSelectOptions{
					Label:     prop.Str("Choice"),
					Clearable: true,
					OnChange:  func() { changes++ },
				})
			})
			ui.Button("Outside")
		})
	}, testkit.WithSize(600, 400))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
	h.MustClick("Outside")
	trigger := h.MustAccessByRole(ui.RolePopUpButton, "Choice")
	if trigger.Expanded || !h.Focused("Outside") || selected.Peek() != "a" || changes != 0 {
		t.Fatal("outside dismissal stole focus or changed the value")
	}
}

func TestTreeSelectTriggerClosesOpenPopup(t *testing.T) {
	f := newTreeFixture(t)
	f.open(t)
	f.open(t)
	treeOpen(t, f, false)
	if _, visible := f.h.AccessByRole(ui.RolePopup, ""); visible {
		t.Fatal("trigger left the popup visible")
	}
}

func TestTreeSelectFocusSurvivesUnrelatedOverlay(t *testing.T) {
	state := picker.TreeSelectState{}
	state.SetExpanded("group", true)
	state.SetExpanded("nested", true)
	selected := ui.NewSignal("b")
	hint := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Show(hint, func() {
			ui.Overlay(func() {
				ui.Text("Hint").Style(s.Position(s.Absolute), s.Top(360), s.Left(12))
			})
		})
		ui.Column().Style(s.Width(280)).Children(func() {
			picker.TreeSelect(selected, &state, treeChoices(), picker.TreeSelectOptions{Label: prop.Str("Choice"), Clearable: true})
		})
	}, testkit.WithSize(320, 420))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
	h.Frame()
	treeFocused(t, h.Tester, "Beta")
	for _, visible := range []bool{true, false} {
		hint.Set(visible)
		h.Frame()
		treeFocused(t, h.Tester, "Beta")
		trigger := h.MustAccessByRole(ui.RolePopUpButton, "Choice")
		if !trigger.Expanded || selected.Peek() != "b" {
			t.Fatal("another overlay dismissed the tree or changed its value")
		}
	}
}

func TestTreeSelectOpenPopupSurvivesHostAvailabilityChanges(t *testing.T) {
	for _, replacement := range []string{"loading", "error", "empty"} {
		t.Run(replacement, func(t *testing.T) {
			f := newTreeFixture(t)
			f.value.Set("a")
			f.state.SetExpanded("group", true)
			f.h.Frame()
			f.open(t)
			f.h.Frame()
			treeFocused(t, f.h.Tester, "Alpha")

			f.value.Set("host-only")
			f.missing.Set(map[string]string{"host-only": "Host choice"})
			switch replacement {
			case "loading":
				f.loading.Set(true)
			case "error":
				f.errText.Set("Unavailable")
			case "empty":
				f.nodes.Set(nil)
			}
			f.h.Frame()
			f.h.Frame()
			treeOpen(t, f, true)
			trigger := f.h.MustAccessByRole(ui.RolePopUpButton, "Choice")
			if !trigger.Focused || trigger.Value != "Host choice" {
				t.Fatalf("missing restored trigger focus or host label: %+v", trigger)
			}
			if replacement == "empty" {
				if !f.h.HasText("没有匹配项") {
					t.Fatal("missing empty state")
				}
			} else if _, ok := f.h.AccessByRole(ui.RoleStatus, ""); !ok {
				t.Fatal("missing availability status")
			}
			if f.value.Peek() != "host-only" || f.changes != 0 {
				t.Fatalf("host update changed selection: %q (%d callbacks)", f.value.Peek(), f.changes)
			}

			f.nodes.Set([]picker.TreeSelectNode{
				{ID: "x", Label: "Duplicate", Selectable: true},
				{ID: "y", Label: "Duplicate", Selectable: true},
			})
			f.loading.Set(false)
			f.errText.Set("")
			f.h.Frame()
			f.h.Frame()
			treeOpen(t, f, true)
			f.h.Key(0, ui.KeyEnd)
			f.h.Key(0, ui.KeyEnter)
			if f.value.Peek() != "y" || f.changes != 1 {
				t.Fatalf("replacement confirmation selected %q (%d callbacks), want y once", f.value.Peek(), f.changes)
			}
		})
	}
}

func TestTreeSelectMixedPointerKeyboardFocusVisible(t *testing.T) {
	cloneImg := func(src *image.RGBA) *image.RGBA {
		dst := image.NewRGBA(src.Bounds())
		copy(dst.Pix, src.Pix)
		return dst
	}
	diffIn := func(a, b *image.RGBA, r ui.Rect) int {
		x0, y0 := max(0, int(r.X)-4), max(0, int(r.Y)-4)
		x1, y1 := min(a.Bounds().Max.X, int(r.X+r.W)+4), min(a.Bounds().Max.Y, int(r.Y+r.H)+4)
		diff := 0
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					diff++
				}
			}
		}
		return diff
	}

	f := newTreeFixture(t)
	f.state.SetExpanded("group", true)
	f.value.Set("a")
	f.h.Frame()

	// Capture clear button appearance before focus.
	clrBounds := f.h.MustAccessByRole(ui.RoleButton, "清空选择").Bounds
	f.h.MoveTo(ui.Point{X: 310, Y: 480})
	f.h.Frame()
	unfocusedClear := cloneImg(f.h.Image())

	// 1. Mouse-open clearable tree with existing value, then press Tab:
	// clear button must gain visible keyboard focus ring (not inherit pointer invisibility).
	f.open(t)
	f.h.Frame()
	f.h.MoveTo(ui.Point{X: 310, Y: 480})
	f.h.Key(0, ui.KeyTab)
	f.h.Frame()
	treeOpen(t, f, false)
	clr := f.h.MustAccessByRole(ui.RoleButton, "清空选择")
	if !clr.Focused {
		t.Fatalf("Tab from mouse-opened tree did not focus clear button: %+v", clr)
	}
	if d := diffIn(unfocusedClear, f.h.Image(), clrBounds); d == 0 {
		t.Fatal("Tab from mouse-opened tree focused clear button without FocusVisible ring")
	}

	// 2. Compare initial focused tree row visuals: mouse open (no focus ring) vs keyboard open (focus ring).
	f.open(t)
	f.h.Frame()
	f.h.MoveTo(ui.Point{X: 310, Y: 480})
	f.h.Frame()
	rowBounds := f.h.MustAccessByRole(ui.RoleTreeItem, "Alpha").Bounds
	mouseOpenImg := cloneImg(f.h.Image())

	f.h.Key(0, ui.KeyEscape)
	f.h.Frame()
	f.h.Key(0, ui.KeyDown)
	f.h.Frame()
	treeOpen(t, f, true)
	treeFocused(t, f.h.Tester, "Alpha")
	if d := diffIn(mouseOpenImg, f.h.Image(), rowBounds); d == 0 {
		t.Fatal("keyboard-opened tree initial focused row rendered identically to pointer-opened row (missing FocusVisible)")
	}
}

func TestTreeSelectLeafAfterRemovingChildrenKeepsLeadingClickSelectable(t *testing.T) {
	var state picker.TreeSelectState
	value := ui.NewSignal("")
	nodes := ui.NewSignalFunc([]picker.TreeSelectNode{
		{
			ID:         "branch",
			Label:      "Branch",
			Selectable: true,
			Children: []picker.TreeSelectNode{
				{ID: "child", Label: "Child", Selectable: true},
			},
		},
	}, nil)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280)).Children(func() {
			picker.TreeSelect(value, &state, nodes, picker.TreeSelectOptions{
				Label: prop.Str("Choice"),
			})
		})
	}, testkit.WithSize(320, 400))

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
	nodes.Set([]picker.TreeSelectNode{
		{ID: "branch", Label: "Branch", Selectable: true},
	})
	h.Frame()

	row, ok := h.AccessByRole(ui.RoleTreeItem, "Branch")
	if !ok {
		t.Fatal("missing Branch row")
	}
	h.ClickAt(ui.Point{X: row.Bounds.X + 20, Y: row.Bounds.Y + row.Bounds.H/2})
	if value.Peek() != "branch" {
		t.Fatalf("leading area click on now-leaf row did not select it: value=%q", value.Peek())
	}
}

func treePixelDiffs(a, b *image.RGBA, r image.Rectangle) int {
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

func treeInsetRect(r ui.Rect, inset int) image.Rectangle {
	return image.Rect(int(r.X)+inset, int(r.Y)+inset, int(r.X+r.W)-inset, int(r.Y+r.H)-inset)
}

func TestTreeSelectCollapseKeyRestoresKeyboardHighlight(t *testing.T) {
	f := newTreeFixture(t)
	f.state.SetExpanded("group", true)
	f.value.Set("a")
	f.h.Frame()

	// Open with mouse -> Alpha is focused with keyHighlightSig == false.
	f.open(t)
	f.h.MoveTo(ui.Point{X: 310, Y: 480})
	f.h.Frame()
	treeFocused(t, f.h.Tester, "Alpha")

	// Press Left (collapseKey) to move focus to parent Category; capture its visual state.
	f.h.Key(0, ui.KeyLeft)
	f.h.Frame()
	treeFocused(t, f.h.Tester, "Category")
	catBounds := f.h.MustAccessByRole(ui.RoleTreeItem, "Category").Bounds
	afterCollapseImg := testkit.CloneRGBA(f.h.Image())

	// Now navigate via Down then Up so keyHighlightSig is definitely true on Category.
	f.h.Key(0, ui.KeyDown)
	f.h.Key(0, ui.KeyUp)
	f.h.Frame()
	treeFocused(t, f.h.Tester, "Category")
	if d := treePixelDiffs(afterCollapseImg, f.h.Image(), treeInsetRect(catBounds, 2)); d != 0 {
		t.Fatalf("collapseKey moved focus to parent without restoring keyboard highlight (%d pixel diffs)", d)
	}
}

func TestTreeActivationReadsLiveNodesOnce(t *testing.T) {
	for _, action := range []string{"single row", "single key", "multi row", "checkbox", "expand"} {
		t.Run(action, func(t *testing.T) {
			var state picker.TreeSelectState
			nodes := treeChoices()
			reads, changes := 0, 0
			read := func() []picker.TreeSelectNode { reads++; return nodes }
			opts := picker.TreeSelectOptions{Label: prop.Str("Choice"), OnChange: func() { changes++ }}
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280)).Children(func() {
					if action == "multi row" || action == "checkbox" {
						picker.TreeMultiSelect(ui.NewSignalFunc([]string(nil), nil), &state, read, picker.TreeMultiSelectOptions{TreeSelectOptions: opts})
					} else {
						picker.TreeSelect(ui.NewSignal(""), &state, read, opts)
					}
				})
			}, testkit.WithSize(320, 500))
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Key(0, ui.KeyEnd)
			reads = 0
			switch action {
			case "single key":
				h.Key(0, ui.KeyEnter)
			case "checkbox":
				multiTreeCheckbox(t, h.Tester, "Last")
			case "expand":
				pickerClickRole(t, h.Tester, ui.RoleTreeItem, "Category")
			default:
				pickerClickRole(t, h.Tester, ui.RoleTreeItem, "Last")
			}
			if reads != 1 {
				t.Errorf("live reads = %d, want 1", reads)
			}
			if action == "expand" {
				if !state.Expanded("group") || changes != 0 {
					t.Fatal("expected expansion only")
				}
			} else if changes != 1 {
				t.Errorf("changes = %d, want 1", changes)
			}
		})
	}
}

func TestTreeRequiresFreshActivation(t *testing.T) {
	f := newTreeFixture(t)
	f.h.Key(0, ui.KeyTab)
	f.h.KeyPress(0, ui.KeyEnter)
	f.h.Key(0, ui.KeyEnd)
	treeFocused(t, f.h.Tester, "Last")
	f.h.KeyRepeat(0, ui.KeyEnter)
	f.h.KeyRelease(0, ui.KeyEnter)
	treeOpen(t, f, true)
	f.h.Key(0, ui.KeyEnter)
	if f.value.Peek() != "last" {
		t.Fatal("fresh Enter did not confirm")
	}
}
