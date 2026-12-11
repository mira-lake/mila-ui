package picker_test

import (
	"fmt"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func pickerCenter(b ui.Rect) ui.Point {
	return ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
}

func TestTreeSelectCyclicSharedDeepAndDuplicateTrees(t *testing.T) {
	makeSelfCycle := func() []picker.TreeSelectNode {
		loop := make([]picker.TreeSelectNode, 1)
		loop[0] = picker.TreeSelectNode{ID: "loop", Label: "Loop Root", Children: loop}
		return loop
	}
	makeMutualCycle := func() []picker.TreeSelectNode {
		a := make([]picker.TreeSelectNode, 1)
		b := make([]picker.TreeSelectNode, 1)
		a[0] = picker.TreeSelectNode{ID: "a", Label: "Node A", Children: b}
		b[0] = picker.TreeSelectNode{ID: "b", Label: "Node B", Children: a}
		return a
	}
	makeEmptyIDCycleWithNamedLeaf := func() []picker.TreeSelectNode {
		emptyLoop := make([]picker.TreeSelectNode, 2)
		emptyLoop[0] = picker.TreeSelectNode{ID: "", Label: "Group", Children: emptyLoop}
		emptyLoop[1] = picker.TreeSelectNode{ID: "leaf", Label: "Deep Leaf"}
		return emptyLoop
	}
	makeSharedDiamond := func() []picker.TreeSelectNode {
		leaf := []picker.TreeSelectNode{{ID: "shared-leaf", Label: "Shared Leaf"}}
		mid := []picker.TreeSelectNode{
			{ID: "m1", Label: "Mid 1", Children: leaf},
			{ID: "m2", Label: "Mid 2", Children: leaf},
		}
		return []picker.TreeSelectNode{
			{ID: "p1", Label: "Parent 1", Children: mid},
			{ID: "p2", Label: "Parent 2", Children: mid},
		}
	}
	makeDeepChain := func(depth int) []picker.TreeSelectNode {
		cur := []picker.TreeSelectNode{{ID: "bottom", Label: "Bottom Leaf"}}
		for i := depth; i >= 1; i-- {
			cur = []picker.TreeSelectNode{{
				ID:       fmt.Sprintf("n%d", i),
				Label:    fmt.Sprintf("Node %d", i),
				Children: cur,
			}}
		}
		return cur
	}
	makeDuplicateIDs := func() []picker.TreeSelectNode {
		return []picker.TreeSelectNode{
			{ID: "dup", Label: "First Dup"},
			{ID: "dup", Label: "Second Dup"},
			{ID: "ok", Label: "Other"},
		}
	}

	cases := []struct {
		name      string
		nodes     func() []picker.TreeSelectNode
		initID    string
		wantLabel string
	}{
		{"self_cycle", makeSelfCycle, "loop", "Loop Root"},
		{"mutual_cycle", makeMutualCycle, "b", "Node B"},
		{"empty_id_cycle_and_leaf", makeEmptyIDCycleWithNamedLeaf, "leaf", "Deep Leaf"},
		{"shared_diamond", makeSharedDiamond, "shared-leaf", "Shared Leaf"},
		{"deep_chain", func() []picker.TreeSelectNode { return makeDeepChain(1200) }, "n1", "Node 1"},
		{"duplicate_ids", makeDuplicateIDs, "dup", "First Dup"},
	}

	for _, multi := range []bool{false, true} {
		kind := "single"
		if multi {
			kind = "multi"
		}
		for _, tc := range cases {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				single := ui.NewSignal(tc.initID)
				multiple := ui.NewSignalFunc([]string{tc.initID}, slices.Equal)
				nodesSig := ui.NewSignalFunc(tc.nodes(), nil)
				state := &picker.TreeSelectState{}
				if tc.name == "self_cycle" {
					state.SetExpanded("loop", true)
				}
				if tc.name == "mutual_cycle" {
					state.SetExpanded("a", true)
					state.SetExpanded("b", true)
				}
				if tc.name == "shared_diamond" {
					state.SetExpanded("p1", true)
					state.SetExpanded("p2", true)
					state.SetExpanded("m1", true)
					state.SetExpanded("m2", true)
				}

				h := testkit.New(t, func() {
					if !multi {
						picker.TreeSelect(single, state, nodesSig, picker.TreeSelectOptions{
							Label: "Tree",
						})
					} else {
						picker.TreeMultiSelect(multiple, state, nodesSig, picker.TreeMultiSelectOptions{
							Label: "Tree",
						})
					}
				}, testkit.WithSize(420, 360))

				// Closed state renders bounded summary without stack overflow.
				if !h.HasText(tc.wantLabel) {
					t.Fatalf("closed summary missing expected label %q", tc.wantLabel)
				}

				// Open popup and confirm tree renders cleanly.
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleTree, "Tree"); !ok {
					t.Fatal("tree popup did not open cleanly")
				}

				// Trigger a live update while open to exercise clone + equality on cycles.
				nodesSig.Set(tc.nodes())
				h.Frame()
				if _, ok := h.AccessByRole(ui.RoleTree, "Tree"); !ok {
					t.Fatal("tree popup failed after live cyclic update")
				}
			})
		}
	}
}

func TestPickersIndependentHostAndInternalDisabled(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}
	treeNodes := []picker.TreeSelectNode{
		{ID: "a", Label: "Alpha", Selectable: true},
		{ID: "b", Label: "Beta", Selectable: true},
	}
	searchChoices := []picker.SearchOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}

	kinds := []string{"select", "multi", "search", "search_query_nil", "tree", "tree_multi"}
	for _, kind := range kinds {
		t.Run(kind, func(t *testing.T) {
			hostDis := ui.NewSignal(true)
			ownDis := ui.NewSignal(true)
			single := ui.NewSignal("a")
			multiple := ui.NewSignalFunc([]string{"a"}, slices.Equal)
			qSig := ui.NewSignal("")
			activeQ := ui.NewSignal[*ui.Signal[string]](nil)
			if kind != "search_query_nil" {
				activeQ.Set(qSig)
			}
			changes := 0

			h := testkit.New(t, func() {
				switch kind {
				case "select":
					picker.Select(single, choices, picker.SelectOptions{
						Label:        "Field",
						DisabledFunc: ownDis.Get,
						OnChange:     func() { changes++ },
					}).Disabled(hostDis.Get)
				case "multi":
					picker.MultiSelect(multiple, choices, picker.MultiSelectOptions{
						Label:        "Field",
						DisabledFunc: ownDis.Get,
						OnChange:     func() { changes++ },
					}).Disabled(hostDis.Get)
				case "search":
					picker.SearchSelect(qSig, single, searchChoices, picker.SearchOptions{
						Label:        "Field",
						DisabledFunc: ownDis.Get,
						OnSelect:     func(id string) { changes++; single.Set(id) },
					}).Disabled(hostDis.Get)
				case "search_query_nil":
					picker.SearchSelect(nil, single, searchChoices, picker.SearchOptions{
						Label:     "Field",
						QueryFunc: activeQ.Get,
						OnSelect:  func(id string) { changes++; single.Set(id) },
					}).Disabled(hostDis.Get)
				case "tree":
					picker.TreeSelect(single, nil, treeNodes, picker.TreeSelectOptions{
						Label:        "Field",
						DisabledFunc: ownDis.Get,
						OnChange:     func() { changes++ },
					}).Disabled(hostDis.Get)
				case "tree_multi":
					picker.TreeMultiSelect(multiple, nil, treeNodes, picker.TreeMultiSelectOptions{
						Label:        "Field",
						DisabledFunc: ownDis.Get,
						OnChange:     func() { changes++ },
					}).Disabled(hostDis.Get)
				}
			}, testkit.WithSize(420, 320))

			role := ui.RolePopUpButton
			if kind == "multi" || kind == "search" || kind == "search_query_nil" {
				role = ui.RoleComboBox
			}

			checkDisabled := func(want bool, phase string) {
				t.Helper()
				h.Frame()
				acc, ok := h.AccessByRole(role, "Field")
				if !ok {
					t.Fatalf("%s: missing control", phase)
				}
				if acc.Disabled != want {
					t.Fatalf("%s: accessible Disabled=%t, want %t", phase, acc.Disabled, want)
				}
				if want {
					h.ClickAt(pickerCenter(acc.Bounds))
					h.Frame()
					if acc2, ok := h.AccessByRole(role, "Field"); ok && acc2.Expanded {
						t.Fatalf("%s: disabled control opened on click", phase)
					}
					if changes != 0 {
						t.Fatalf("%s: disabled control fired callback: changes=%d", phase, changes)
					}
				}
			}

			// 1. Both host and internal disabled -> disabled.
			checkDisabled(true, "host=true own=true")

			// 2. Internal clears (or QueryFunc transitions nil -> writable) while host stays true -> MUST stay disabled!
			if kind == "search_query_nil" {
				activeQ.Set(qSig)
			} else {
				ownDis.Set(false)
			}
			checkDisabled(true, "host=true own=false")

			// 3. Host clears while internal is true -> MUST stay disabled!
			if kind == "search_query_nil" {
				activeQ.Set(nil)
			} else {
				ownDis.Set(true)
			}
			hostDis.Set(false)
			checkDisabled(true, "host=false own=true")

			// 4. Both clear -> enabled and interactive!
			if kind == "search_query_nil" {
				activeQ.Set(qSig)
			} else {
				ownDis.Set(false)
			}
			checkDisabled(false, "host=false own=false")

			acc, _ := h.AccessByRole(role, "Field")
			h.ClickAt(pickerCenter(acc.Bounds))
			h.Frame()
			if kind == "search" || kind == "search_query_nil" {
				h.Type("Bet")
				h.Key(0, ui.KeyEnter)
			} else if kind == "multi" {
				pickerClickRole(t, h.Tester, ui.RoleListItem, "Beta")
			} else {
				if kind == "tree" || kind == "tree_multi" {
					pickerClickRole(t, h.Tester, ui.RoleTreeItem, "Beta")
				} else {
					pickerClickRole(t, h.Tester, ui.RoleListItem, "Beta")
				}
			}
			h.Frame()
			if changes == 0 {
				accAfter, _ := h.AccessByRole(role, "Field")
				t.Fatalf("enabled %s did not commit selection after both disabled flags cleared: acc=%+v focused=%t q=%q single=%q", kind, accAfter, h.Focused("Field"), qSig.Peek(), single.Peek())
			}
		})
	}
}

func TestPickersZeroFrameAncestorDisabledBlocksCrossTreeAndClear(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
	}

	t.Run("native Select release and Enter with zero frames", func(t *testing.T) {
		for _, byKey := range []bool{false, true} {
			name := "release"
			if byKey {
				name = "enter"
			}
			t.Run(name, func(t *testing.T) {
				ancDis := ui.NewSignal(false)
				val := ui.NewSignal("a")
				changes := 0
				h := testkit.New(t, func() {
					ui.Column().Disabled(ancDis.Get).Children(func() {
						picker.Select(val, choices, picker.SelectOptions{
							Label:    "Choice",
							OnChange: func() { changes++ },
						})
					})
				}, testkit.WithSize(420, 320))

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
				h.Frame()
				row, ok := h.AccessByRole(ui.RoleListItem, "Beta")
				if !ok {
					t.Fatal("missing Beta row")
				}
				if !byKey {
					p := pickerCenter(row.Bounds)
					h.Press(p, 0)
					ancDis.Set(true) // NO Frame before release!
					h.Release(p)
				} else {
					h.Key(0, ui.KeyDown)
					ancDis.Set(true) // NO Frame before Enter!
					h.Key(0, ui.KeyEnter)
				}
				h.Frame()
				if val.Peek() != "a" || changes != 0 {
					t.Fatalf("zero-frame ancestor disable allowed Select %s: val=%q changes=%d", name, val.Peek(), changes)
				}
				if _, open := h.AccessByRole(ui.RoleList, "Choice"); open {
					t.Fatal("Select popup stayed open after ancestor disable")
				}
			})
		}
	})

	t.Run("PopupSearch single multi and clear with zero frames", func(t *testing.T) {
		for _, mode := range []string{"single_release", "single_enter", "multi_release", "multi_enter", "clear_release"} {
			t.Run(mode, func(t *testing.T) {
				ancDis := ui.NewSignal(false)
				single := ui.NewSignal("a")
				multiple := ui.NewSignalFunc([]string{"a"}, slices.Equal)
				query := ui.NewSignal("")
				changes := 0
				h := testkit.New(t, func() {
					ui.Column().Disabled(ancDis.Get).Children(func() {
						if mode == "multi_release" || mode == "multi_enter" {
							picker.MultiSelect(multiple, choices, picker.MultiSelectOptions{
								Label:       "Choice",
								Query:       query,
								PopupSearch: true,
								OnChange:    func() { changes++ },
							})
						} else {
							picker.Select(single, choices, picker.SelectOptions{
								Label:       "Choice",
								Query:       query,
								PopupSearch: true,
								OnChange:    func() { changes++ },
							})
						}
					})
				}, testkit.WithSize(420, 360))

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
				h.Type("Bet")
				h.Frame()
				switch mode {
				case "single_release", "multi_release":
					row, ok := h.AccessByRole(ui.RoleListItem, "Beta")
					if !ok {
						t.Fatal("missing Beta row")
					}
					p := pickerCenter(row.Bounds)
					h.Press(p, 0)
					ancDis.Set(true) // NO Frame!
					h.Release(p)
				case "single_enter", "multi_enter":
					ancDis.Set(true) // NO Frame!
					h.Key(0, ui.KeyEnter)
				case "clear_release":
					clr, ok := h.AccessByRole(ui.RoleButton, "Clear selection")
					if !ok {
						// Find clear button inside popup search row.
						for _, a := range h.AccessAll() {
							if a.Role == ui.RoleButton && a.Bounds.Y > 40 && a.Bounds.W > 0 {
								clr = a
								ok = true
								break
							}
						}
					}
					if !ok {
						t.Fatal("missing popup search clear button")
					}
					p := pickerCenter(clr.Bounds)
					h.Press(p, 0)
					ancDis.Set(true) // NO Frame!
					h.Release(p)
				}
				h.Frame()
				if single.Peek() != "a" || !slices.Equal(multiple.Peek(), []string{"a"}) || changes != 0 {
					t.Fatalf("%s wrote host despite zero-frame ancestor disable: single=%q multi=%v changes=%d", mode, single.Peek(), multiple.Peek(), changes)
				}
				if mode == "clear_release" && query.Peek() != "Bet" {
					t.Fatalf("clear_release cleared query despite zero-frame ancestor disable: query=%q", query.Peek())
				}
			})
		}
	})

	t.Run("TreeSelect and TreeMultiSelect confirm and expand with zero frames", func(t *testing.T) {
		nodes := []picker.TreeSelectNode{
			{
				ID:    "group",
				Label: "Group",
				Children: []picker.TreeSelectNode{
					{ID: "leaf", Label: "Leaf", Selectable: true},
				},
			},
			{ID: "other", Label: "Other", Selectable: true},
		}
		for _, mode := range []string{"single_release", "single_enter", "single_expand", "multi_release", "multi_enter"} {
			t.Run(mode, func(t *testing.T) {
				ancDis := ui.NewSignal(false)
				single := ui.NewSignal("other")
				multiple := ui.NewSignalFunc([]string{"other"}, slices.Equal)
				state := &picker.TreeSelectState{}
				if mode != "single_expand" {
					state.SetExpanded("group", true)
				}
				changes := 0
				h := testkit.New(t, func() {
					ui.Column().Disabled(ancDis.Get).Children(func() {
						if mode == "multi_release" || mode == "multi_enter" {
							picker.TreeMultiSelect(multiple, state, nodes, picker.TreeMultiSelectOptions{
								Label:    "Tree",
								OnChange: func() { changes++ },
							})
						} else {
							picker.TreeSelect(single, state, nodes, picker.TreeSelectOptions{
								Label:    "Tree",
								OnChange: func() { changes++ },
							})
						}
					})
				}, testkit.WithSize(420, 360))

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
				h.Frame()
				switch mode {
				case "single_release", "multi_release":
					row, ok := h.AccessByRole(ui.RoleTreeItem, "Leaf")
					if !ok {
						t.Fatal("missing Leaf row")
					}
					p := pickerCenter(row.Bounds)
					h.Press(p, 0)
					ancDis.Set(true) // NO Frame!
					h.Release(p)
				case "single_enter", "multi_enter":
					h.Key(0, ui.KeyHome)
					h.Key(0, ui.KeyDown) // Leaf
					ancDis.Set(true)     // NO Frame!
					h.Key(0, ui.KeyEnter)
				case "single_expand":
					h.Key(0, ui.KeyHome) // Group
					ancDis.Set(true)     // NO Frame!
					h.Key(0, ui.KeyRight)
				}
				h.Frame()
				if single.Peek() != "other" || !slices.Equal(multiple.Peek(), []string{"other"}) || changes != 0 {
					t.Fatalf("%s wrote host despite zero-frame ancestor disable: single=%q multi=%v changes=%d", mode, single.Peek(), multiple.Peek(), changes)
				}
				if mode == "single_expand" && state.Expanded("group") {
					t.Fatal("single_expand toggled TreeSelectState despite zero-frame ancestor disable")
				}
			})
		}
	})

	t.Run("same-release outer ObserveInput disable blocks trigger clear and chip", func(t *testing.T) {
		ancDis := ui.NewSignal(false)
		disableOnUp := false
		val := ui.NewSignal("a")
		ids := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
		changes := 0

		h := testkit.New(t, func() {
			ui.Column().Disabled(ancDis.Get).ObserveInput(func(ev ui.InputEvent) {
				if disableOnUp && ev.Kind == ui.InputPointerUp && ev.Button == 0 {
					ancDis.Set(true)
				}
			}).Children(func() {
				picker.Select(val, choices, picker.SelectOptions{
					Label:     "Single",
					Clearable: true,
					OnChange:  func() { changes++ },
				})
				picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
					Label:       "Multi",
					PopupSearch: true,
					Removable:   true,
					OnChange:    func() { changes++ },
				})
			})
		}, testkit.WithSize(460, 320))
		h.SetLocale("en")
		h.Frame()

		// 1. Trigger press + outer ObserveInput disables on release.
		trig, ok := h.AccessByRole(ui.RolePopUpButton, "Single")
		if !ok {
			t.Fatal("missing Single trigger")
		}
		p := pickerCenter(trig.Bounds)
		h.Press(p, 0)
		disableOnUp = true
		h.Release(p)
		h.Frame()
		if trig2, _ := h.AccessByRole(ui.RolePopUpButton, "Single"); trig2.Expanded {
			t.Fatal("trigger opened despite same-release outer ObserveInput disable")
		}
		disableOnUp = false
		ancDis.Set(false)
		h.Frame()

		// 2. Clear button press + outer ObserveInput disables on release.
		clr, ok := h.AccessByRole(ui.RoleButton, "Clear selection")
		if !ok {
			t.Fatal("missing clear button")
		}
		p = pickerCenter(clr.Bounds)
		h.Press(p, 0)
		disableOnUp = true
		h.Release(p)
		h.Frame()
		if val.Peek() != "a" || changes != 0 {
			t.Fatalf("clear fired despite same-release outer ObserveInput disable: val=%q changes=%d", val.Peek(), changes)
		}
		disableOnUp = false
		ancDis.Set(false)
		h.Frame()

		// 3. Removable trigger chip press + outer ObserveInput disables on release.
		chip, ok := h.Find("Alpha")
		if !ok {
			t.Fatal("missing Alpha trigger chip")
		}
		p = pickerCenter(chip)
		h.Press(p, 0)
		disableOnUp = true
		h.Release(p)
		h.Frame()
		if multiTrig, ok := h.AccessByRole(ui.RolePopUpButton, "Multi"); ok && multiTrig.Expanded {
			t.Fatal("chip click opened Multi popup despite same-release outer ObserveInput disable")
		}
		if !slices.Equal(ids.Peek(), []string{"a", "b"}) || changes != 0 {
			t.Fatalf("chip action mutated state despite same-release outer ObserveInput disable: ids=%v changes=%d", ids.Peek(), changes)
		}
	})
}

func TestPickersNoSpuriousFocusOrCallbackClobber(t *testing.T) {
	t.Run("callback focus move wins in Select TreeSelect PopupSearch and SearchSelect", func(t *testing.T) {
		for _, kind := range []string{"select", "popup_search", "tree", "tree_multi", "search"} {
			t.Run(kind, func(t *testing.T) {
				val := ui.NewSignal("a")
				ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
				q := ui.NewSignal("")
				var target ui.Element
				moveFocus := func() {
					if target.Valid() {
						target.Focus()
					}
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Gap(12)).Children(func() {
						switch kind {
						case "select":
							picker.Select(val, []picker.SelectOption{
								{ID: "a", Label: "Alpha"},
								{ID: "b", Label: "Beta"},
							}, picker.SelectOptions{Label: "Field", OnChange: moveFocus})
						case "popup_search":
							picker.Select(val, []picker.SelectOption{
								{ID: "a", Label: "Alpha"},
								{ID: "b", Label: "Beta"},
							}, picker.SelectOptions{Label: "Field", Query: q, PopupSearch: true, OnChange: moveFocus})
						case "tree":
							picker.TreeSelect(val, nil, []picker.TreeSelectNode{
								{ID: "a", Label: "Alpha", Selectable: true},
								{ID: "b", Label: "Beta", Selectable: true},
							}, picker.TreeSelectOptions{Label: "Field", OnChange: moveFocus})
						case "tree_multi":
							picker.TreeMultiSelect(ids, nil, []picker.TreeSelectNode{
								{ID: "a", Label: "Alpha", Selectable: true},
								{ID: "b", Label: "Beta", Selectable: true},
							}, picker.TreeMultiSelectOptions{Label: "Field", OnChange: moveFocus})
						case "search":
							picker.SearchSelect(q, val, []picker.SearchOption{
								{ID: "a", Label: "Alpha"},
								{ID: "b", Label: "Beta"},
							}, picker.SearchOptions{Label: "Field", OnSelect: func(id string) { val.Set(id); moveFocus() }})
						}
						target = button.Button("Next Target", button.Options{Style: button.Style{ReduceMotion: true}})
					})
				}, testkit.WithSize(420, 360))

				if kind == "search" {
					pickerClickRole(t, h.Tester, ui.RoleComboBox, "Field")
					h.Type("Bet")
					h.Key(0, ui.KeyEnter)
				} else {
					pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Field")
					h.Frame()
					if kind == "tree" || kind == "tree_multi" {
						pickerClickRole(t, h.Tester, ui.RoleTreeItem, "Beta")
					} else {
						pickerClickRole(t, h.Tester, ui.RoleListItem, "Beta")
					}
				}
				h.Frame()
				if !h.Focused("Next Target") {
					t.Fatalf("%s clobbered callback-initiated focus move", kind)
				}
			})
		}
	})

	t.Run("chip removal causes zero focus bounce on unrelated host button", func(t *testing.T) {
		ids := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
		hostFocusEvents := 0
		var hostBtn ui.Element
		h := testkit.New(t, func() {
			ui.Column().Style(s.Gap(12)).Children(func() {
				picker.TreeMultiSelect(ids, nil, []picker.TreeSelectNode{
					{ID: "a", Label: "Alpha", Selectable: true},
					{ID: "b", Label: "Beta", Selectable: true},
				}, picker.TreeMultiSelectOptions{
					TreeSelectOptions: picker.TreeSelectOptions{
						Label: "Tags",
					},
				})
				hostBtn = button.Button("Host Button", button.Options{Style: button.Style{ReduceMotion: true}})
				hostBtn.OnFocus(func(bool) { hostFocusEvents++ })
			})
		}, testkit.WithSize(460, 320))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tags")
		h.Frame()
		before := hostFocusEvents
		rm, ok := h.AccessByRole(ui.RoleButton, "Remove Alpha")
		if !ok {
			t.Fatal("missing Remove Alpha")
		}
		h.ClickAt(pickerCenter(rm.Bounds))
		h.Frame()
		if !slices.Equal(ids.Peek(), []string{"b"}) {
			t.Fatalf("chip not removed: ids=%v", ids.Peek())
		}
		// Removing a selected chip inside the popup must never bounce focus
		// through an unrelated host button.
		if hostFocusEvents != before {
			t.Fatalf("unexpected focus bounce on host button: events=%d", hostFocusEvents-before)
		}
	})
}

func TestPickerQueryOwnerSwapBatchingSelectionAndModeSwitch(t *testing.T) {
	t.Run("SearchSelect same-batch swap and edit in both orders plus selection collapse", func(t *testing.T) {
		for _, order := range []string{"swap_then_edit", "edit_then_swap"} {
			t.Run(order, func(t *testing.T) {
				qA := ui.NewSignal("alpha")
				qB := ui.NewSignal("bravo")
				activeQ := ui.NewSignal(qA)
				sel := ui.NewSignal("")
				selects := 0
				var in *ui.TextInputElement

				h := testkit.New(t, func() {
					in = picker.SearchSelect(nil, sel, []picker.SearchOption{
						{ID: "a", Label: "alpha"},
						{ID: "b", Label: "bravo"},
						{ID: "x", Label: "Xalpha"},
					}, picker.SearchOptions{
						Label:     "Search",
						QueryFunc: activeQ.Get,
						OnSelect:  func(id string) { selects++; sel.Set(id) },
					})
				}, testkit.WithSize(420, 320))

				pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
				h.Frame()
				// Select all of A's 5-rune text ("alpha") so non-empty selection exists before swap.
				in.SetTextSelection(0, 5)
				if s0, e0 := in.TextSelection(); s0 != 0 || e0 != 5 {
					t.Fatalf("pre-swap selection=(%d,%d), want (0,5)", s0, e0)
				}

				batch := ui.NewStore(0)
				batch.Update(func(*int) {
					if order == "swap_then_edit" {
						activeQ.Set(qB)
						in.ReplaceText(0, 0, "X")
					} else {
						in.ReplaceText(0, 0, "X")
						activeQ.Set(qB)
					}
				})
				h.Frame()

				if qB.Peek() != "bravo" {
					t.Fatalf("%s leaked old buffer into B: qB=%q", order, qB.Peek())
				}
				if order == "swap_then_edit" && qA.Peek() != "alpha" {
					t.Fatalf("swap_then_edit mutated A: qA=%q", qA.Peek())
				}
				if order == "edit_then_swap" && qA.Peek() != "Xalpha" {
					t.Fatalf("edit_then_swap lost pre-swap edit on A: qA=%q", qA.Peek())
				}
				if selects != 0 {
					t.Fatalf("unexpected OnSelect during owner swap: %d", selects)
				}
				if cb, ok := h.AccessByRole(ui.RoleComboBox, "Search"); !ok || cb.Expanded {
					t.Fatalf("popup stayed open after owner swap: %+v", cb)
				}

				// Selection must be collapsed to end of B ("bravo", rune 5) and undo cleared.
				s1, e1 := in.TextSelection()
				if s1 != e1 || s1 != 5 {
					t.Fatalf("stale non-empty selection survived swap: (%d,%d), want (5,5)", s1, e1)
				}
				in.Focus()
				h.Frame()
				h.Command("undo")
				h.Frame()
				if qB.Peek() != "bravo" {
					t.Fatalf("undo restored stale text into B: qB=%q", qB.Peek())
				}
				h.Type("!")
				h.Frame()
				if qB.Peek() != "bravo!" {
					t.Fatalf("typing after refocus replaced stale selection: qB=%q, want %q", qB.Peek(), "bravo!")
				}
			})
		}
	})

	t.Run("SearchSelect A to nil to A separate vs same batch", func(t *testing.T) {
		qA := ui.NewSignal("alpha")
		activeQ := ui.NewSignal(qA)
		sel := ui.NewSignal("")
		h := testkit.New(t, func() {
			picker.SearchSelect(nil, sel, []picker.SearchOption{
				{ID: "a", Label: "alpha"},
			}, picker.SearchOptions{
				Label:     "Search",
				QueryFunc: activeQ.Get,
			})
		}, testkit.WithSize(420, 320))

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
		h.Frame()

		// Same batch A -> nil -> A coalesces cleanly without spurious swap/blur.
		batch := ui.NewStore(0)
		batch.Update(func(*int) {
			activeQ.Set(nil)
			activeQ.Set(qA)
		})
		h.Frame()
		if !h.Focused("Search") || qA.Peek() != "alpha" {
			t.Fatalf("same-batch A->nil->A lost focus or query: focused=%t qA=%q", h.Focused("Search"), qA.Peek())
		}

		// Separate turns A -> nil (flush) -> A retires focus/popup cleanly.
		activeQ.Set(nil)
		h.Frame()
		if cb, ok := h.AccessByRole(ui.RoleComboBox, "Search"); !ok || !cb.Disabled || cb.Expanded {
			t.Fatalf("A->nil did not disable/close combobox: %+v", cb)
		}
		activeQ.Set(qA)
		h.Frame()
		if cb, ok := h.AccessByRole(ui.RoleComboBox, "Search"); !ok || cb.Disabled || qA.Peek() != "alpha" {
			t.Fatalf("nil->A did not restore editable owner: %+v qA=%q", cb, qA.Peek())
		}
	})

	t.Run("inline and popup mode switch batched with query owner swap preserves B", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			startPop  bool
			swapFirst bool
		}{
			{"inline_to_popup_swap_first", false, true},
			{"inline_to_popup_mode_first", false, false},
			{"popup_to_inline_swap_first", true, true},
			{"popup_to_inline_mode_first", true, false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				qA := ui.NewSignal("")
				qB := ui.NewSignal("keepB")
				activeQ := ui.NewSignal(qA)
				popupMode := ui.NewSignal(tc.startPop)
				val := ui.NewSignal("")
				changes := 0

				h := testkit.New(t, func() {
					picker.Select(val, []picker.SelectOption{
						{ID: "a", Label: "Alpha"},
						{ID: "b", Label: "Beta"},
					}, picker.SelectOptions{
						Label:           "ModeField",
						QueryFunc:       activeQ.Get,
						PopupSearchFunc: popupMode.Get,
						OnChange:        func() { changes++ },
					})
				}, testkit.WithSize(420, 340))

				role := ui.RoleComboBox
				if tc.startPop {
					role = ui.RolePopUpButton
				}
				pickerClickRole(t, h.Tester, role, "ModeField")
				h.Type("Alp")
				h.Frame()
				if qA.Peek() != "Alp" {
					t.Fatalf("draft not recorded in A: qA=%q", qA.Peek())
				}

				batch := ui.NewStore(0)
				batch.Update(func(*int) {
					if tc.swapFirst {
						activeQ.Set(qB)
						popupMode.Set(!tc.startPop)
					} else {
						popupMode.Set(!tc.startPop)
						activeQ.Set(qB)
					}
				})
				h.Frame()

				if qA.Peek() != "" {
					t.Fatalf("%s did not retire old draft A: qA=%q", tc.name, qA.Peek())
				}
				if qB.Peek() != "keepB" {
					t.Fatalf("%s corrupted/cleared new owner B: qB=%q", tc.name, qB.Peek())
				}
				if val.Peek() != "" || changes != 0 {
					t.Fatalf("%s unexpectedly confirmed: val=%q changes=%d", tc.name, val.Peek(), changes)
				}
			})
		}
	})
}

func TestSelectSecondaryButtonCaptureStealDoesNotActivateOption(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}

	for _, kind := range []string{"native_select", "popup_search", "tree_select"} {
		t.Run(kind, func(t *testing.T) {
			val := ui.NewSignal("a")
			q := ui.NewSignal("")
			changes := 0
			h := testkit.New(t, func() {
				switch kind {
				case "native_select":
					picker.Select(val, choices, picker.SelectOptions{
						Label:    "Choice",
						OnChange: func() { changes++ },
					})
				case "popup_search":
					picker.Select(val, choices, picker.SelectOptions{
						Label:       "Choice",
						Query:       q,
						PopupSearch: true,
						OnChange:    func() { changes++ },
					})
				case "tree_select":
					picker.TreeSelect(val, nil, []picker.TreeSelectNode{
						{ID: "a", Label: "Alpha", Selectable: true},
						{ID: "b", Label: "Beta", Selectable: true},
						{ID: "c", Label: "Gamma", Selectable: true},
					}, picker.TreeSelectOptions{
						Label:    "Choice",
						OnChange: func() { changes++ },
					})
				}
			}, testkit.WithSize(420, 360))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
			h.Frame()
			itemRole := ui.RoleListItem
			if kind == "tree_select" {
				itemRole = ui.RoleTreeItem
			}
			rowA, okA := h.AccessByRole(itemRole, "Alpha")
			rowB, okB := h.AccessByRole(itemRole, "Beta")
			if !okA || !okB {
				t.Fatalf("missing rows: A=%t B=%t", okA, okB)
			}
			pA := pickerCenter(rowA.Bounds)
			pB := pickerCenter(rowB.Bounds)

			// Press primary on A, press secondary on B (stealing capture), KEEP
			// secondary held while releasing primary on B, then release secondary.
			h.PressButton(pA, 0, 1)
			h.PressButton(pB, 2, 1)
			h.ReleaseButton(pB, 0)
			h.ReleaseButton(pB, 2)
			h.Frame()

			if val.Peek() != "a" || changes != 0 {
				t.Fatalf("secondary capture steal activated Beta: val=%q changes=%d", val.Peek(), changes)
			}

			// Subsequent legitimate click on Beta works cleanly.
			rowB, okB = h.AccessByRole(itemRole, "Beta")
			if !okB {
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
				h.Frame()
				rowB, okB = h.AccessByRole(itemRole, "Beta")
			}
			if !okB {
				t.Fatal("missing Beta for valid click")
			}
			h.ClickAt(pickerCenter(rowB.Bounds))
			h.Frame()
			if val.Peek() != "b" || changes != 1 {
				t.Fatalf("valid click after blocked steal failed: val=%q changes=%d", val.Peek(), changes)
			}
		})
	}
}

func TestTreeSelectStateZeroValueReactivityAndLifecycle(t *testing.T) {
	t.Run("nil receiver is safe", func(t *testing.T) {
		var nilState *picker.TreeSelectState
		if nilState.Expanded("a") {
			t.Fatal("nil TreeSelectState.Expanded returned true")
		}
		nilState.SetExpanded("a", true)
	})

	t.Run("read before first write subscribes memo", func(t *testing.T) {
		var state picker.TreeSelectState
		var memo *ui.Memo[bool]
		runs := 0
		h := testkit.New(t, func() {
			memo = ui.NewMemo(func() bool {
				runs++
				return state.Expanded("root")
			})
			ui.Text(func() string {
				if memo.Get() {
					return "open"
				}
				return "closed"
			})
		}, testkit.WithSize(200, 100))

		if !h.HasText("closed") || memo.Peek() {
			t.Fatal("initial zero-value Expanded was not false")
		}
		runsBefore := runs
		state.SetExpanded("root", true)
		h.Frame()
		if !h.HasText("open") || !memo.Peek() || runs <= runsBefore {
			t.Fatalf("zero-value Expanded did not react to first SetExpanded: open=%t runs=%d/%d", memo.Peek(), runs, runsBefore)
		}
	})

	t.Run("write before read and sequential calls after unmount", func(t *testing.T) {
		var state picker.TreeSelectState
		state.SetExpanded("folder", true)
		mounted := ui.NewSignal(true)
		val := ui.NewSignal("")
		nodes := []picker.TreeSelectNode{
			{ID: "folder", Label: "Folder", Children: []picker.TreeSelectNode{{ID: "leaf", Label: "Leaf"}}},
		}

		h := testkit.New(t, func() {
			ui.Show(mounted, func() {
				picker.TreeSelect(val, &state, nodes, picker.TreeSelectOptions{
					Label: "Tree",
				})
			})
		}, testkit.WithSize(360, 280))

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleTreeItem, "Leaf"); !ok {
			t.Fatal("pre-mount SetExpanded did not show Leaf")
		}

		mounted.Set(false)
		h.Frame()
		// Sequential calls after unmount must remain safe and retain state.
		state.SetExpanded("folder", false)
		if state.Expanded("folder") {
			t.Fatal("Expanded stayed true after post-unmount SetExpanded(false)")
		}
		state.SetExpanded("folder", true)
		if !state.Expanded("folder") {
			t.Fatal("Expanded stayed false after post-unmount SetExpanded(true)")
		}

		mounted.Set(true)
		h.Frame()
		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
		h.Frame()
		if _, ok := h.AccessByRole(ui.RoleTreeItem, "Leaf"); !ok {
			t.Fatal("remounted TreeSelect lost post-unmount state")
		}
	})
}
