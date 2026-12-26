package picker_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestLiveSearchBlocking(t *testing.T) {
	for _, action := range []string{"pointer", "enter"} {
		t.Run(action, func(t *testing.T) {
			blocked := map[string]string{}
			confirmed := ""
			h := testkit.New(t, func() {
				picker.SearchSelect(ui.NewSignal(""), "", []picker.SearchOption{{ID: "a", Label: "Alpha"}}, picker.SearchOptions{Label: prop.Str("Search"), BlockedReason: func() map[string]string { return blocked }, OnSelect: func(id string) { confirmed = id }})
			}, testkit.WithSize(360, 320))
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
			h.Key(0, ui.KeyDown)
			p := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds.Center()
			if action == "pointer" {
				h.Press(p, 0)
			}
			blocked["a"] = "Unavailable"
			if action == "pointer" {
				h.Release(p)
			} else {
				h.Key(0, ui.KeyEnter)
			}
			if confirmed != "" {
				t.Errorf("committed blocked option %q", confirmed)
			}
		})
	}
}

func TestLiveSearchReopen(t *testing.T) {
	f := mountNavCombo(t, "SearchSelect", ui.NewSignalFunc(itemChoices(30, false, false), nil))
	pickerClickRole(t, f.Tester, ui.RoleComboBox, "Choice")
	f.Type("029")
	f.Key(0, ui.KeyEscape)
	f.Key(0, ui.KeyDown)
	f.Key(0, ui.KeyEnter)
	if f.value.Peek() != "29" {
		t.Errorf("reopened query committed %q", f.value.Peek())
	}
	f.query.Set("missing")
	f.Frame()
	f.Key(0, ui.KeyDown)
	f.Key(0, ui.KeyEnter)
	if f.changes != 1 {
		t.Error("reopening a query without a match committed an option")
	}
}

func TestLiveSearchInitialScroll(t *testing.T) {
	f := mountNavCombo(t, "SearchSelect", ui.NewSignalFunc(itemChoices(30, false, false), nil))
	pickerClickRole(t, f.Tester, ui.RoleComboBox, "Choice")
	f.Key(0, ui.KeyEscape)
	f.Key(0, ui.KeyUp)
	f.Frame()
	if row := focusedOption(t, f.Harness); row.Name != "Item 029" || row.Offscreen || row.Bounds.H <= 0 {
		t.Errorf("initial focus %q at %v", row.Name, row.Bounds)
	}
}

func TestLiveTreeCheckUnmount(t *testing.T) {
	for _, mode := range []string{"remove", "loading"} {
		t.Run(mode, func(t *testing.T) {
			show, loading := ui.NewSignal(true), ui.NewSignal(false)
			ids := ui.NewSignalFunc([]string(nil), nil)
			h := testkit.New(t, func() {
				ui.Show(show, func() {
					picker.TreeMultiSelect(ids, nil, treeChoices(), picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Tree"), Loading: loading.Get, OnChange: func() {
						if mode == "remove" {
							show.Set(false)
						} else {
							loading.Set(true)
						}
						ui.Flush()
					}}})
				})
			}, testkit.WithSize(360, 360))
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
			multiTreeCheckbox(t, h.Tester, "Last")
			if len(ids.Peek()) != 1 {
				t.Fatal("did not toggle last")
			}
		})
	}
}

func TestLiveNativeHighlight(t *testing.T) {
	for _, how := range []string{"remove", "disable", "swap"} {
		t.Run(how, func(t *testing.T) {
			choices := itemChoices(3, false, false)
			nodes := ui.NewSignalFunc(choices, nil)
			value := ui.NewSignal("")
			h := testkit.New(t, func() { picker.Select(value, nodes, picker.SelectOptions{Label: prop.Str("Field")}) }, testkit.WithSize(360, 320))
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Field")
			want := "2"
			next := itemChoices(3, false, false)
			if how == "swap" {
				p := h.MustAccessByRole(ui.RoleListItem, "Item 001").Bounds.Center()
				h.MoveTo(p)
				p.X++
				h.MoveTo(p)
				next[1], next[2] = next[2], next[1]
				want = "1"
			} else {
				h.Key(0, ui.KeyDown)
				if how == "remove" {
					next = append(next[:1], next[2])
				} else {
					next[1].Disabled = true
				}
			}
			nodes.Set(next)
			h.Frame()
			h.Frame()
			if how != "swap" {
				h.Key(0, ui.KeyDown)
			}
			h.Key(0, ui.KeyEnter)
			if value.Peek() != want {
				t.Errorf("selected %q, want %q", value.Peek(), want)
			}
		})
	}
}

func TestLiveTreeTagResize(t *testing.T) {
	nodes := []picker.TreeSelectNode{{ID: "a", Label: "First label", Selectable: true}, {ID: "b", Label: "Second label", Selectable: true}}
	ids := ui.NewSignalFunc([]string{"a"}, nil)
	h := testkit.New(t, func() {
		picker.TreeMultiSelect(ids, nil, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Tree")}})
	}, testkit.WithSize(440, 420))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
	multiTreeCheckbox(t, h.Tester, "Second label")
	h.Resize(178, 420)
	h.Frame()
	h.Frame()
	if a := h.MustAccessByRole(ui.RoleButton, "移除 Second label"); a.Offscreen || a.Bounds.H <= 0 {
		t.Errorf("wrapped tag action is hidden at %v", a.Bounds)
	}
}

func openLargePicker(t testing.TB, kind string) *testkit.Harness {
	t.Helper()
	choices := itemChoices(1000, false, false)
	nodes := make([]picker.TreeSelectNode, len(choices))
	search := make([]picker.SearchOption, len(choices))
	for i, opt := range choices {
		nodes[i] = picker.TreeSelectNode{ID: opt.ID, Label: opt.Label, Selectable: true}
		search[i] = picker.SearchOption{ID: opt.ID, Label: opt.Label}
	}
	role := ui.RolePopUpButton
	label := prop.Str("Choices")
	h := testkit.New(t, func() {
		switch kind {
		case "native":
			picker.Select(ui.NewSignal(""), choices, picker.SelectOptions{Label: label})
		case "inline":
			role = ui.RoleComboBox
			picker.Select(ui.NewSignal(""), choices, picker.SelectOptions{Label: label, Query: ui.NewSignal("")})
		case "search":
			role = ui.RoleComboBox
			picker.SearchSelect(ui.NewSignal(""), "", search, picker.SearchOptions{Label: label})
		case "tree":
			picker.TreeSelect(ui.NewSignal(""), nil, nodes, picker.TreeSelectOptions{Label: label})
		case "multi":
			picker.TreeMultiSelect(ui.NewSignalFunc([]string(nil), nil), nil, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: label}})
		}
	}, testkit.WithSize(480, 480), testkit.WithReduceMotion(true))
	h.ClickAt(h.MustAccessByRole(role, "Choices").Bounds.Center())
	h.Frame()
	return h
}

func TestLiveLargePicker(t *testing.T) {
	for _, kind := range []string{"native", "inline", "search", "tree", "multi"} {
		t.Run(kind, func(t *testing.T) {
			h := openLargePicker(t, kind)
			role := ui.RoleListItem
			if kind == "tree" || kind == "multi" {
				role = ui.RoleTreeItem
			}
			count := 0
			for _, a := range h.AccessAll() {
				if a.Role == role {
					count++
				}
			}
			if count == 0 || count > 128 {
				t.Errorf("mounted %d options", count)
			}
			if kind == "search" || kind == "inline" {
				h.Key(0, ui.KeyEscape)
				h.Key(0, ui.KeyUp)
			} else {
				h.Key(0, ui.KeyEnd)
			}
			h.Frame()
			h.Frame()
			if a := h.MustAccessByRole(role, "Item 999"); !a.Focused || a.Offscreen || a.Bounds.H <= 0 {
				t.Errorf("last focused=%v bounds=%v", a.Focused, a.Bounds)
			}
			if role == ui.RoleListItem {
				if a := h.MustAccessByRole(role, "Item 999"); a.PosInSet != 1000 || a.SetSize != 1000 {
					t.Errorf("last position = %d of %d", a.PosInSet, a.SetSize)
				}
			}
			h.Key(0, ui.KeyUp)
			h.Frame()
			if a := h.MustAccessByRole(role, "Item 998"); !a.Focused || a.Offscreen {
				t.Errorf("previous focused=%v bounds=%v", a.Focused, a.Bounds)
			}
		})
	}
}

func BenchmarkLargePicker(b *testing.B) {
	for _, kind := range []string{"native", "inline", "search", "tree", "multi"} {
		b.Run(kind, func(b *testing.B) {
			h := openLargePicker(b, kind)
			role := ui.RolePopUpButton
			if kind == "search" || kind == "inline" {
				role = ui.RoleComboBox
			}
			p := h.MustAccessByRole(role, "Choices").Bounds.Center()
			for b.Loop() {
				h.Key(0, ui.KeyEscape)
				h.ClickAt(p)
				h.Frame()
			}
		})
	}
}
