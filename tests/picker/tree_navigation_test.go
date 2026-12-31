package picker_test

import (
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestTreeReopenUsesCurrentSelection(t *testing.T) {
	for _, how := range []string{"escape", "outside", "changed", "clear"} {
		t.Run(how, func(t *testing.T) {
			f := newTreeFixture(t)
			f.state.SetExpanded("group", true)
			f.value.Set("a")
			f.h.Frame()
			f.open(t)
			f.h.Key(0, ui.KeyEnd)
			treeFocused(t, f.h.Tester, "Last")
			if how == "outside" {
				f.h.ClickOutside(f.h.MustAccessByRole(ui.RolePopup, "").Bounds)
			} else {
				f.h.Key(0, ui.KeyEscape)
			}
			treeOpen(t, f, false)
			want := "Alpha"
			switch how {
			case "changed":
				f.value.Set("c")
				want = "Gamma"
			case "clear":
				f.value.Set("")
				want = "Category"
			}
			f.h.Frame()
			f.open(t)
			treeFocused(t, f.h.Tester, want)
		})
	}
}

func TestTreePanelEdgeBudget(t *testing.T) {
	value := ui.NewSignal("")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			picker.TreeSelect(value, nil, treeChoices(), picker.TreeSelectOptions{Label: prop.Str("Choices")})
		})
	}, testkit.WithSize(180, 320))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
	panel := h.MustAccessByRole(ui.RolePopup, "")
	if panel.Bounds.W < 170 || panel.Bounds.W > 172 {
		t.Errorf("narrow popup bounds %v, want 4 DIP edge margins", panel.Bounds)
	}
}

func treeWithHiddenRows(t testing.TB, n int) (*testkit.Harness, *picker.TreeSelectState) {
	t.Helper()
	state := new(picker.TreeSelectState)
	choices := treeChoices()
	hidden := make([]picker.TreeSelectNode, n)
	for i := range hidden {
		hidden[i] = picker.TreeSelectNode{ID: strconv.Itoa(i), Label: "Hidden", Selectable: true}
	}
	choices = append(choices, picker.TreeSelectNode{ID: "hidden", Label: "Hidden", Children: hidden})
	ids := ui.NewSignalFunc([]string(nil), nil)
	h := testkit.New(t, func() {
		picker.TreeMultiSelect(ids, state, choices, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices")}})
	}, testkit.WithSize(360, 480), testkit.WithReduceMotion(true))
	h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Choices").Bounds.Center())
	h.Frame()
	return h, state
}

func TestTreeExpansionCostIndependentOfHiddenRows(t *testing.T) {
	allocations := func(n int) float64 {
		h, state := treeWithHiddenRows(t, n)
		return testing.AllocsPerRun(4, func() { state.Toggle("group"); h.Frame(); state.Toggle("group"); h.Frame() })
	}
	small, large := allocations(10), allocations(10000)
	if large > small+100 {
		t.Errorf("folded subtree increased expansion allocations from %g to %g", small, large)
	}
}

func BenchmarkTreeExpansion(b *testing.B) {
	h, state := treeWithHiddenRows(b, 10000)
	for b.Loop() {
		state.Toggle("group")
		h.Frame()
	}
}

func BenchmarkTreeNavigation(b *testing.B) {
	choices := make([]picker.TreeSelectNode, 500)
	for i := range choices {
		id := strconv.Itoa(i)
		choices[i] = picker.TreeSelectNode{ID: id, Label: id, Selectable: true}
	}
	value := ui.NewSignal("")
	h := testkit.New(b, func() { picker.TreeSelect(value, nil, choices, picker.TreeSelectOptions{Label: prop.Str("Choices")}) }, testkit.WithSize(360, 480), testkit.WithReduceMotion(true))
	h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Choices").Bounds.Center())
	h.Key(0, ui.KeyEnd)
	for b.Loop() {
		h.Key(0, ui.KeyUp)
		h.Key(0, ui.KeyDown)
	}
}

func TestTreeRecoversSameFocus(t *testing.T) {
	for _, cause := range []string{"loading", "error", "empty", "disabled", "drag"} {
		t.Run(cause, func(t *testing.T) {
			f := newTreeFixture(t)
			f.value.Set("last")
			f.h.Frame()
			f.open(t)
			f.h.Frame()
			treeFocused(t, f.h.Tester, "Last")
			switch cause {
			case "loading":
				f.loading.Set(true)
			case "error":
				f.errText.Set("error")
			case "empty":
				f.nodes.Set(nil)
			case "disabled":
				ns := treeChoices()
				ns[0].Disabled = true
				ns[1].Disabled = true
				f.nodes.Set(ns)
			case "drag":
				b := f.h.MustAccessByRole(ui.RolePopUpButton, "Choice").Bounds
				p := ui.Point{X: 300, Y: 350}
				f.h.Press(ui.Point{X: b.X + 20, Y: b.Y + 12}, 0)
				f.h.MoveTo(p)
				f.h.Release(p)
			}
			f.h.Frame()
			f.h.Frame()
			f.loading.Set(false)
			f.errText.Set("")
			f.nodes.Set(treeChoices())
			f.h.Frame()
			f.h.Frame()
			treeOpen(t, f, true)
			treeFocused(t, f.h.Tester, "Last")
			f.h.Key(0, ui.KeyHome)
			f.h.Key(0, ui.KeyEnter)
			if !f.state.Expanded("group") {
				t.Error("keyboard did not return to tree")
			}
		})
	}
}

func TestTreeReusedRowSemantics(t *testing.T) {
	for _, mode := range []string{"single", "multi"} {
		t.Run(mode, func(t *testing.T) {
			var state picker.TreeSelectState
			state.SetExpanded("group", true)
			choices := treeChoices()
			nodes := ui.NewSignalFunc(choices, nil)
			h := testkit.New(t, func() {
				opts := picker.TreeSelectOptions{Label: prop.Str("Choices")}
				if mode == "single" {
					picker.TreeSelect(ui.NewSignal("last"), &state, nodes, opts)
				} else {
					picker.TreeMultiSelect(ui.NewSignalFunc([]string{"last"}, nil), &state, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: opts})
				}
			}, testkit.WithSize(360, 480))
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
			h.Frame()
			moved := treeChoices()
			moved[1].Children = []picker.TreeSelectNode{{ID: "child", Label: "Child", Selectable: true}}
			moved[0].Children = append(moved[0].Children, moved[1])
			nodes.Set(moved[:1])
			h.Frame()
			h.Frame()
			h.Key(0, ui.KeyRight)
			if row := h.MustAccessByRole(ui.RoleTreeItem, "Last"); row.Level != 2 || !row.Expanded || !row.Focused {
				t.Errorf("branch level %d expanded %t focused %t", row.Level, row.Expanded, row.Focused)
			}
			nodes.Set(choices)
			h.Frame()
			h.Frame()
			if row := h.MustAccessByRole(ui.RoleTreeItem, "Last"); row.Level != 1 || row.Expanded || !row.Focused {
				t.Errorf("leaf level %d expanded %t focused %t", row.Level, row.Expanded, row.Focused)
			}
		})
	}
}

func TestTreeKeyboardOpenHighlights(t *testing.T) {
	f := newTreeFixture(t)
	f.open(t)
	f.h.MoveTo(ui.Point{X: 310, Y: 480})
	f.h.Frame()
	row := f.h.MustAccessByRole(ui.RoleTreeItem, "Category").Bounds
	p := ui.Point{X: row.X + row.W - 16, Y: row.Center().Y}
	pixel := func() [4]uint32 {
		r, g, b, a := f.h.Image().At(int(p.X), int(p.Y)).RGBA()
		return [4]uint32{r, g, b, a}
	}
	mouse := pixel()
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyEnter, ui.KeySpace} {
		f.h.Key(0, ui.KeyEscape)
		f.h.Frame()
		f.h.Key(0, key)
		f.h.Frame()
		treeFocused(t, f.h.Tester, "Category")
		if pixel() == mouse {
			t.Errorf("keyboard open %v did not highlight row", key)
		}
	}
}

func TestTreeCollapseRepeatDoesNotSelectAnotherRow(t *testing.T) {
	for _, path := range []string{"single", "multi", "body", "independent"} {
		multi := path == "multi"
		state := new(picker.TreeSelectState)
		state.SetExpanded("group", true)
		state.SetExpanded("nested", true)
		nodes := treeChoices()[:1]
		branchNode := nodes[0].Children[1]
		branchNode.Selectable = path != "body"
		var children []picker.TreeSelectNode
		for i := range 10 {
			children = append(children, picker.TreeSelectNode{ID: "leaf" + strconv.Itoa(i), Label: "Leaf " + strconv.Itoa(i), Selectable: true})
		}
		nodes[0].Children = append(children, branchNode)
		value := ui.NewSignal("")
		ids := ui.NewSignalFunc([]string(nil), nil)
		h := testkit.New(t, func() {
			opts := picker.TreeSelectOptions{Label: prop.Str("Choices")}
			if multi {
				picker.TreeMultiSelect(ids, state, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: opts})
			} else {
				picker.TreeSelect(value, state, nodes, opts)
			}
		}, testkit.WithSize(420, 540), testkit.WithReduceMotion(true))
		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
		h.Scroll(h.MustAccessByRole(ui.RoleTree, "Choices").Bounds.Center(), 0, 1000)
		branch := h.MustAccessByRole(ui.RoleTreeItem, "Branch").Bounds
		point := ui.Point{X: branch.X + 38, Y: branch.Center().Y}
		if path == "body" {
			point = branch.Center()
		}
		h.ClickAt(point)
		if state.Expanded("nested") {
			t.Fatalf("first click failed to collapse the branch on %s", path)
		}
		if path == "independent" {
			h.ClickAt(point)
			if value.Peek() != "leaf9" {
				t.Errorf("independent click selected %q, want leaf9", value.Peek())
			}
			continue
		}
		h.ClickCount(point, 2)
		if value.Peek() != "" || len(ids.Peek()) != 0 {
			t.Errorf("repeat on %s selected a leaf: %q %v", path, value.Peek(), ids.Peek())
		}
	}
}
