package picker_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func windowTreeNodes(n int) []picker.TreeSelectNode {
	nodes := make([]picker.TreeSelectNode, n)
	for i := range nodes {
		key := strconv.Itoa(i)
		nodes[i] = picker.TreeSelectNode{ID: key, Label: "Row " + key, Selectable: true}
	}
	return nodes
}

func TestTreeFocusAcrossExpansion(t *testing.T) {
	for _, multi := range []bool{false, true} {
		for _, open := range []bool{false, true} {
			t.Run("multi="+strconv.FormatBool(multi)+"/expanded="+strconv.FormatBool(open), func(t *testing.T) {
				var state picker.TreeSelectState
				state.SetExpanded("group", open)
				nodes := []picker.TreeSelectNode{{ID: "group", Label: "Group", Children: windowTreeNodes(200)}, {ID: "last", Label: "Last", Selectable: true}}
				opts := picker.TreeSelectOptions{Label: prop.Str("Choices")}
				h := testkit.New(t, func() {
					if multi {
						picker.TreeMultiSelect(ui.NewSignalFunc([]string(nil), nil), &state, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: opts})
					} else {
						picker.TreeSelect(ui.NewSignal(""), &state, nodes, opts)
					}
				}, testkit.WithSize(360, 400))
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
				h.Frame()
				h.Frame()
				h.Key(0, ui.KeyEnd)
				h.Frame()
				h.Frame()
				treeFocused(t, h.Tester, "Last")
				state.SetExpanded("group", !open)
				h.Frame()
				h.Frame()
				h.Frame()
				treeFocused(t, h.Tester, "Last")
				h.Key(0, ui.KeyHome)
				h.Frame()
				h.Frame()
				treeFocused(t, h.Tester, "Group")
			})
		}
	}
}

func TestTreePartialRowClickKeepsViewport(t *testing.T) {
	nodes := windowTreeNodes(250)
	ids := ui.NewSignalFunc([]string(nil), slices.Equal)
	h := testkit.New(t, func() {
		picker.TreeMultiSelect(ids, nil, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices")}})
	}, testkit.WithSize(420, 480), testkit.WithReduceMotion(true))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
	h.Frame()
	h.Frame()
	first := h.MustAccessByRole(ui.RoleTreeItem, "Row 0").Bounds
	h.Scroll(first.Center(), 0, first.H*1.3)
	h.Frame()
	h.Frame()
	partial := h.MustAccessByRole(ui.RoleTreeItem, "Row 1").Bounds
	if partial.H <= 0 || partial.H >= first.H {
		t.Fatalf("partial row = %v, full = %v", partial, first)
	}
	before := h.MustAccessByRole(ui.RoleTreeItem, "Row 2").Bounds
	h.ClickAt(partial.Center())
	h.Frame()
	h.Frame()
	if !slices.Equal(ids.Peek(), []string{"1"}) {
		t.Fatalf("selected = %v", ids.Peek())
	}
	if after := h.MustAccessByRole(ui.RoleTreeItem, "Row 2").Bounds; before.Y != after.Y {
		t.Errorf("click moved next row from %v to %v", before, after)
	}
}

func TestNativeDragOffTrigger(t *testing.T) {
	h := openLargePicker(t, "native")
	p := h.MustAccessByRole(ui.RolePopUpButton, "Choices").Bounds.Center()
	end := ui.Point{X: p.X, Y: 470}
	h.Press(p, 0)
	h.MoveTo(end)
	h.Release(end)
	h.Frame()
	h.Key(0, ui.KeyDown)
	assertFocusedOption(t, h, "Item 001")
}

func TestStationaryPointerModifierReplay(t *testing.T) {
	for _, search := range []bool{true, false} {
		t.Run("search="+strconv.FormatBool(search), func(t *testing.T) {
			opts := picker.SelectOptions{Label: prop.Str("Field"), PopupSearch: search}
			if search {
				opts.Query = ui.NewSignal("")
			}
			h := testkit.New(t, func() { picker.Select(ui.NewSignal(""), itemChoices(8, false, false), opts) }, testkit.WithSize(360, 340))
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Field")
			p := h.MustAccessByRole(ui.RoleListItem, "Item 002").Bounds.Center()
			h.Key(0, ui.KeyEscape)
			h.MoveTo(p)
			h.Key(0, ui.KeyEnter)
			h.Frame()
			assertFocusedOption(t, h, "Item 000")
			h.HoldModifiers(ui.Shift)
			h.Frame()
			assertFocusedOption(t, h, "Item 000")
			p.X++
			h.MoveTo(p)
			assertFocusedOption(t, h, "Item 002")
		})
	}
}

func TestNativeAppendKeepsViewport(t *testing.T) {
	nodes := ui.NewSignalFunc(itemChoices(80, false, false), nil)
	h := testkit.New(t, func() { picker.Select(ui.NewSignal(""), nodes, picker.SelectOptions{Label: prop.Str("Items")}) }, testkit.WithSize(360, 340))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Items")
	h.Frame()
	p := h.MustAccessByRole(ui.RoleListItem, "Item 000").Bounds.Center()
	h.MoveTo(p)
	h.Scroll(p, 0, 960)
	h.Frame()
	top := topVisibleOption(t, h)
	if top.Name == "Item 000" {
		t.Fatal("list did not scroll")
	}
	assertFocusedOption(t, h, "Item 000")
	nodes.Set(itemChoices(81, false, false))
	h.Frame()
	h.Frame()
	if row := h.MustAccessByRole(ui.RoleListItem, top.Name); row.Offscreen || row.Bounds != top.Bounds {
		t.Errorf("append moved %q from %v to %v", top.Name, top.Bounds, row.Bounds)
	}
}

func TestInlineFilteredLoadingPosition(t *testing.T) {
	loading := ui.NewSignal(false)
	nodes := ui.NewSignalFunc(itemChoices(80, false, false), nil)
	h, _, _ := mountMultiWindow(t, nodes, nil, multiTestModes[0], 360, 300, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Loading: loading.Get}})
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
	h.Type("Item")
	h.Frame()
	h.Frame()
	h.Scroll(h.MustAccessByRole(ui.RoleList, "Items").Bounds.Center(), 0, 960)
	h.Frame()
	top := topVisibleOption(t, h)
	loading.Set(true)
	h.Frame()
	h.Frame()
	loading.Set(false)
	h.Frame()
	h.Frame()
	h.Frame()
	if row := h.MustAccessByRole(ui.RoleListItem, top.Name); row.Offscreen || row.Bounds != top.Bounds {
		t.Errorf("loading moved %q from %v to %v", top.Name, top.Bounds, row.Bounds)
	}
}

func TestRejectedInlineClickKeepsTagFocus(t *testing.T) {
	loading := false
	nodes := ui.NewSignalFunc(itemChoices(40, false, false), nil)
	h, ids, _ := mountMultiWindow(t, nodes, []string{"missing"}, multiTestModes[0], 360, 300, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Loading: func() bool { return loading }}})
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
	h.Key(0, ui.KeyTab)
	p := h.MustAccessByRole(ui.RoleListItem, "Item 002").Bounds.Center()
	h.Press(p, 0)
	loading = true
	h.Release(p)
	h.Frame()
	if !slices.Equal(ids.Peek(), []string{"missing"}) || !h.MustAccessByRole(ui.RoleButton, "Remove missing").Focused {
		t.Errorf("rejected click changed selection or focus, selected=%v", ids.Peek())
	}
}

func TestTreeFocusAcrossConsecutiveUpdates(t *testing.T) {
	for _, multi := range []bool{false, true} {
		for _, n := range []int{128, 129} {
			t.Run("multi="+strconv.FormatBool(multi)+"/rows="+strconv.Itoa(n), func(t *testing.T) {
				nodes := ui.NewSignalFunc(windowTreeNodes(n), nil)
				opts := picker.TreeSelectOptions{Label: prop.Str("Choices")}
				h := testkit.New(t, func() {
					if multi {
						picker.TreeMultiSelect(ui.NewSignalFunc([]string(nil), nil), nil, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: opts})
					} else {
						picker.TreeSelect(ui.NewSignal(""), nil, nodes, opts)
					}
				}, testkit.WithSize(360, 400))
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
				h.SettleFrames(3)
				h.Key(0, ui.KeyDown)
				h.SettleFrames(3)
				treeFocused(t, h.Tester, "Row 1")
				nodes.Set(windowTreeNodes(257 - n))
				next := windowTreeNodes(257 - n)
				next[0].Label = "Updated"
				nodes.Set(next)
				h.SettleFrames(4)
				treeFocused(t, h.Tester, "Row 1")
			})
		}
	}
}

func TestTreeRefreshRespectsFocusMove(t *testing.T) {
	for _, mode := range []string{"close", "tag"} {
		t.Run(mode, func(t *testing.T) {
			nodes := ui.NewSignalFunc(windowTreeNodes(128), nil)
			var c *ui.Context
			h := testkit.New(t, func() {
				c = ui.Current()
				picker.TreeMultiSelect(ui.NewSignalFunc([]string{"0"}, nil), nil, nodes, picker.TreeMultiSelectOptions{
					TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices")},
				})
			}, testkit.WithSize(360, 400))
			h.SetLocale("en")
			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
			h.SettleFrames(3)
			h.Key(0, ui.KeyDown)
			h.SettleFrames(3)
			treeFocused(t, h.Tester, "Row 1")
			nodes.Set(windowTreeNodes(129))
			nodes.Set(windowTreeNodes(130))
			ui.Flush()
			if mode == "close" {
				h.Key(0, ui.KeyEscape)
				h.SettleFrames(4)
				if !h.MustAccessByRole(ui.RolePopUpButton, "Choices").Focused {
					t.Error("row restore stole trigger focus")
				}
			} else {
				c.Post(func() { h.MustFocus("Remove Row 0") })
				h.SettleFrames(4)
				if !h.Focused("Remove Row 0") {
					t.Error("row restore stole tag focus")
				}
			}
		})
	}
}
