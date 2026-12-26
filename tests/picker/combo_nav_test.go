package picker_test

import (
	"slices"
	"strconv"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func assertFocusedOption(t *testing.T, h *testkit.Harness, want string) {
	t.Helper()
	var focused []string
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleListItem && a.Focused {
			focused = append(focused, a.Name)
		}
	}
	if want == "" {
		if len(focused) != 0 {
			t.Fatalf("focused options = %v, want none", focused)
		}
		return
	}
	if !slices.Equal(focused, []string{want}) {
		t.Fatalf("focused options = %v, want [%s]", focused, want)
	}
}

func mountNavCombo(t *testing.T, kind string, choices *ui.Signal[[]picker.SelectOption]) *comboSubmitTest {
	t.Helper()
	f := &comboSubmitTest{
		query: ui.NewSignal(""),
		value: ui.NewSignal(""),
		ids:   ui.NewSignalFunc([]string(nil), slices.Equal),
	}
	f.Harness = testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16)).Children(func() {
			o := picker.SelectOptions{Label: prop.Str("Choice"), Query: f.query, OnChange: func() { f.changes++ }}
			switch kind {
			case "Select":
				picker.Select(f.value, choices, o)
			case "MultiSelect":
				picker.MultiSelect(f.ids, choices, picker.MultiSelectOptions{SelectOptions: o})
			case "SearchSelect":
				options := func() []picker.SearchOption {
					var out []picker.SearchOption
					for _, opt := range choices.Get() {
						out = append(out, picker.SearchOption{ID: opt.ID, Label: opt.Label})
					}
					return out
				}
				picker.SearchSelect(f.query, f.value, options, picker.SearchOptions{
					Label: o.Label,
					BlockedReason: func() map[string]string {
						blocked := make(map[string]string)
						for _, opt := range choices.Get() {
							if opt.Disabled {
								blocked[opt.ID] = "Unavailable"
							}
						}
						return blocked
					},
					OnSelect: func(id string) { f.value.Set(id); f.changes++ },
				})
			}
		})
	}, testkit.WithSize(420, 360))
	return f
}

func TestComboOpenDirectionsLazySelectionAndReopenRowMap(t *testing.T) {
	for _, kind := range []string{"Select", "MultiSelect", "SearchSelect"} {
		t.Run(kind, func(t *testing.T) {
			choices := []picker.SelectOption{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta", Disabled: true},
				{ID: "c", Label: "Gamma"},
				{ID: "d", Label: "Delta"},
				{ID: "e", Label: "Epsilon", Disabled: true},
			}
			h := mountNavCombo(t, kind, ui.NewSignalFunc(choices, nil))
			h.value.Set("a")
			h.ids.Set([]string{"c"})
			h.Frame()

			// Update host selection before first open to ensure callbacks read selection lazily.
			h.value.Set("c")
			h.Frame()

			// Direction 0 (pointer click): opens with no active highlight; Enter does not commit.
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
			assertFocusedOption(t, h.Harness, "")
			h.Key(0, ui.KeyEnter)
			if h.changes != 0 {
				t.Fatalf("direction-0 Enter committed unexpectedly: changes=%d", h.changes)
			}

			// Escape closes without mutating selection.
			h.Key(0, ui.KeyEscape)
			if cb := h.MustAccessByRole(ui.RoleComboBox, "Choice"); cb.Expanded {
				t.Fatal("Escape left popup open")
			}

			// KeyDown from closed: single/SearchSelect starts from selected "c", MultiSelect starts from first enabled "a".
			h.Key(0, ui.KeyDown)
			if kind == "MultiSelect" {
				assertFocusedOption(t, h.Harness, "Alpha")
				h.Key(0, ui.KeyDown)
				assertFocusedOption(t, h.Harness, "Gamma")
			} else {
				assertFocusedOption(t, h.Harness, "Gamma")
			}
			for range 2 {
				h.Key(0, ui.KeyDown)
				assertFocusedOption(t, h.Harness, "Delta")
			}

			// Close and reopen via KeyUp: rebuilds row map and starts at last enabled "d" (skipping disabled "e").
			h.Key(0, ui.KeyEscape)
			h.Key(0, ui.KeyUp)
			assertFocusedOption(t, h.Harness, "Delta")
			h.Key(0, ui.KeyUp)
			assertFocusedOption(t, h.Harness, "Gamma")
			h.Key(0, ui.KeyUp)
			assertFocusedOption(t, h.Harness, "Alpha")
			h.Key(0, ui.KeyUp)
			assertFocusedOption(t, h.Harness, "Alpha")

			// Confirm "a" on the rebuilt popup.
			h.Key(0, ui.KeyEnter)
			if kind == "MultiSelect" {
				if !slices.Equal(h.ids.Peek(), []string{"c", "a"}) || h.changes != 1 {
					t.Fatalf("multi confirm = %v (%d), want [c a] (1)", h.ids.Peek(), h.changes)
				}
				if cb := h.MustAccessByRole(ui.RoleComboBox, "Choice"); !cb.Expanded {
					t.Fatal("MultiSelect closed after Enter")
				}
				assertFocusedOption(t, h.Harness, "Alpha")
			} else {
				if h.value.Peek() != "a" || h.changes != 1 {
					t.Fatalf("single confirm = %q (%d), want a (1)", h.value.Peek(), h.changes)
				}
				if cb := h.MustAccessByRole(ui.RoleComboBox, "Choice"); cb.Expanded {
					t.Fatalf("%s stayed open after Enter", kind)
				}
			}
		})
	}
}

func TestComboDynamicOptionRefreshAndHighlightReconciliation(t *testing.T) {
	for _, kind := range []string{"Select", "MultiSelect", "SearchSelect"} {
		t.Run(kind, func(t *testing.T) {
			choicesSig := ui.NewSignalFunc([]picker.SelectOption{
				{ID: "a", Label: "Alpha"},
				{ID: "b", Label: "Beta"},
				{ID: "c", Label: "Gamma"},
			}, nil)
			h := mountNavCombo(t, kind, choicesSig)

			// Unfiltered: highlight "b", reorder catalog -> "b" stays highlighted.
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyDown)
			assertFocusedOption(t, h.Harness, "Beta")

			choicesSig.Set([]picker.SelectOption{
				{ID: "c", Label: "Gamma"},
				{ID: "b", Label: "Beta"},
				{ID: "a", Label: "Alpha"},
			})
			h.Frame()
			assertFocusedOption(t, h.Harness, "Beta")

			// Disabling/blocking the highlighted unfiltered row clears highlight so Enter is a no-op.
			choicesSig.Set([]picker.SelectOption{
				{ID: "c", Label: "Gamma"},
				{ID: "b", Label: "Beta", Disabled: true},
				{ID: "a", Label: "Alpha"},
			})
			h.Frame()
			assertFocusedOption(t, h.Harness, "")
			h.Key(0, ui.KeyEnter)
			if h.changes != 0 {
				t.Fatalf("Enter confirmed newly disabled unfiltered option: changes=%d", h.changes)
			}

			// Filtered: typing "a" keeps enabledIDs ["c", "a"] unchanged.
			// Inline Select/MultiSelect synchronously highlight enabled[0] via open(true, 1),
			// while SearchSelect's OnEdit only enables filtering until enabledIDs changes or Enter falls back.
			h.Type("a")
			if kind == "SearchSelect" {
				assertFocusedOption(t, h.Harness, "")
			} else {
				assertFocusedOption(t, h.Harness, "Gamma")
			}
			// Narrowing the catalog updates enabledIDs and reconciles highlight to Alpha across all three.
			choicesSig.Set([]picker.SelectOption{
				{ID: "c", Label: "Gamma", Disabled: true},
				{ID: "b", Label: "Beta", Disabled: true},
				{ID: "a", Label: "Alpha"},
			})
			h.Frame()
			assertFocusedOption(t, h.Harness, "Alpha")

			// Confirming reconciled filtered highlight commits "a" and keeps SearchSelect query while clearing inline query.
			h.Key(0, ui.KeyEnter)
			if kind == "MultiSelect" {
				if !slices.Equal(h.ids.Peek(), []string{"a"}) || h.query.Peek() != "" || h.changes != 1 {
					t.Fatalf("filtered multi confirm = %v query=%q changes=%d", h.ids.Peek(), h.query.Peek(), h.changes)
				}
			} else if kind == "SearchSelect" {
				if h.value.Peek() != "a" || h.query.Peek() != "a" || h.changes != 1 {
					t.Fatalf("filtered search confirm = %q query=%q changes=%d", h.value.Peek(), h.query.Peek(), h.changes)
				}
			} else {
				if h.value.Peek() != "a" || h.query.Peek() != "" || h.changes != 1 {
					t.Fatalf("filtered select confirm = %q query=%q changes=%d", h.value.Peek(), h.query.Peek(), h.changes)
				}
			}
		})
	}
}

func TestComboPointerMotionGateAndModifierIsolation(t *testing.T) {
	for _, kind := range []string{"Select", "SearchSelect"} {
		t.Run(kind, func(t *testing.T) {
			h := newComboSubmitTest(t, kind)
			h.Key(0, ui.KeyDown)
			assertFocusedOption(t, h.Harness, "Alpha")

			// Modified navigation/escape/confirm keys must not hijack combobox navigation.
			h.Key(ui.Ctrl, ui.KeyDown)
			h.Key(ui.Ctrl, ui.KeyUp)
			h.Key(ui.Ctrl, ui.KeyEscape)
			h.Key(ui.Ctrl, ui.KeyEnter)
			if cb := h.MustAccessByRole(ui.RoleComboBox, "Choice"); !cb.Expanded || h.changes != 0 {
				t.Fatalf("modified keys changed state: expanded=%t changes=%d", cb.Expanded, h.changes)
			}
			assertFocusedOption(t, h.Harness, "Alpha")

			// First pointer sample arms the motion gate without stealing keyboard highlight;
			// a second move unlocks the gate, then entering Beta Plus moves highlight to Beta Plus.
			alpha := h.MustAccessByRole(ui.RoleListItem, "Alpha")
			beta := h.MustAccessByRole(ui.RoleListItem, "Beta")
			plus := h.MustAccessByRole(ui.RoleListItem, "Beta Plus")
			pAlpha := testkit.AccessCenter(alpha)
			pBeta := testkit.AccessCenter(beta)
			pPlus := testkit.AccessCenter(plus)
			h.MoveTo(pBeta)
			assertFocusedOption(t, h.Harness, "Alpha")
			h.MoveTo(ui.Point{X: pBeta.X + 4, Y: pBeta.Y})
			h.MoveTo(pPlus)
			assertFocusedOption(t, h.Harness, "Beta Plus")

			// Keyboard navigation resets the pointer gate so entering Alpha on the first
			// pointer sample after stepping does not steal highlight from Beta.
			h.Key(0, ui.KeyUp)
			assertFocusedOption(t, h.Harness, "Beta")
			h.MoveTo(pAlpha)
			assertFocusedOption(t, h.Harness, "Beta")

			h.Key(0, ui.KeyEnter)
			if h.value.Peek() != "beta" || h.changes != 1 {
				t.Fatalf("confirm after pointer gate reset = %q (%d), want beta (1)", h.value.Peek(), h.changes)
			}
		})
	}
}

func TestComboKeyboardStepScrollsOffscreenOptionAfterReopen(t *testing.T) {
	choices := make([]picker.SelectOption, 24)
	for i := range choices {
		id := strconv.Itoa(i)
		label := "Option " + id
		choices[i] = picker.SelectOption{ID: id, Label: label}
	}
	for _, kind := range []string{"Select", "SearchSelect"} {
		t.Run(kind, func(t *testing.T) {
			h := mountNavCombo(t, kind, ui.NewSignalFunc(choices, nil))

			// Exercise twice across Escape close/reopen so the second pass uses the rebuilt row map.
			for round := range 2 {
				pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choice")
				lastBefore := h.MustAccessByRole(ui.RoleListItem, "Option 23")
				if !lastBefore.Offscreen {
					t.Fatalf("round %d: expected Option 23 to start offscreen", round)
				}
				h.Key(0, ui.KeyUp)
				lastAfter := h.MustAccessByRole(ui.RoleListItem, "Option 23")
				if !lastAfter.Focused || lastAfter.Offscreen {
					t.Fatalf("round %d: Option 23 after KeyUp = focused:%t offscreen:%t, want focused & visible", round, lastAfter.Focused, lastAfter.Offscreen)
				}
				h.Key(0, ui.KeyEscape)
			}
		})
	}
}

func TestInlineFilterRetainsActiveChoice(t *testing.T) {
	for _, change := range []string{"append", "reorder"} {
		t.Run(change, func(t *testing.T) {
			nodes := ui.NewSignalFunc(itemChoices(40, false, false), nil)
			h, ids, _ := mountMultiWindow(t, nodes, nil, multiTestModes[0], 360, 300, picker.MultiSelectOptions{})
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
			h.Type("Item")
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyDown)
			if row := focusedOption(t, h); row.Name != "Item 002" {
				t.Fatalf("initial highlight %q", row.Name)
			}
			next := itemChoices(41, false, false)
			if change == "reorder" {
				next = next[:40]
				next[2], next[3] = next[3], next[2]
			}
			nodes.Set(next)
			h.Frame()
			h.Key(0, ui.KeyEnter)
			if len(ids.Peek()) != 1 || ids.Peek()[0] != "2" {
				t.Errorf("confirmed %v, want [2]", ids.Peek())
			}
		})
	}
}

func TestInlineClickFromUnavailableTag(t *testing.T) {
	for _, n := range []int{40, 180} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			nodes := ui.NewSignalFunc(itemChoices(n, false, false), nil)
			h, ids, _ := mountMultiWindow(t, nodes, []string{"missing"}, multiTestModes[0], 360, 300, picker.MultiSelectOptions{})
			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
			h.Key(0, ui.KeyTab)
			if !h.MustAccessByRole(ui.RoleButton, "Remove missing").Focused {
				t.Fatal("remove button did not receive focus")
			}
			pickerClickRole(t, h.Tester, ui.RoleListItem, "Item 002")
			if len(ids.Peek()) != 2 || ids.Peek()[1] != "2" || !h.MustAccessByRole(ui.RoleComboBox, "Items").Expanded {
				t.Errorf("selection after click %v", ids.Peek())
			}
		})
	}
}

func TestMultiFilterConfirmationShowsActive(t *testing.T) {
	for _, mode := range multiTestModes {
		t.Run(mode.name, func(t *testing.T) {
			nodes := ui.NewSignalFunc(itemChoices(40, false, false), nil)
			h, _, _ := mountMultiWindow(t, nodes, nil, mode, 360, 300, picker.MultiSelectOptions{})
			pickerClickRole(t, h.Tester, mode.role, "Items")
			h.Type("Item 039")
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if row := focusedOption(t, h); row.Name != "Item 039" || row.Offscreen || row.Bounds.H <= 0 {
				t.Errorf("confirmed %q at %v", row.Name, row.Bounds)
			}
		})
	}
}

func TestInlinePresetQuery(t *testing.T) {
	nodes := ui.NewSignalFunc(itemChoices(40, false, false), nil)
	h, ids, q := mountMultiWindow(t, nodes, nil, multiTestModes[0], 360, 300, picker.MultiSelectOptions{})
	q.Set("Item 039")
	h.Frame()
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
	h.Key(0, ui.KeyDown)
	h.Key(0, ui.KeyEnter)
	if len(ids.Peek()) != 1 || ids.Peek()[0] != "39" {
		t.Errorf("confirmed %v for prefilled query", ids.Peek())
	}
}

func TestInlineVisibleReorder(t *testing.T) {
	for _, n := range []int{40, 160} {
		nodes := ui.NewSignalFunc(itemChoices(n, false, false), nil)
		h, _, _ := mountMultiWindow(t, nodes, nil, multiTestModes[0], 360, 300, picker.MultiSelectOptions{})
		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
		h.Key(0, ui.KeyDown)
		next := itemChoices(n, false, false)
		next[0], next[n-1] = next[n-1], next[0]
		nodes.Set(next)
		h.Frame()
		h.Frame()
		h.Frame()
		if row := focusedOption(t, h); row.Name != "Item 000" || row.Offscreen || row.Bounds.H <= 0 {
			t.Errorf("%d items, focus %q at %v", n, row.Name, row.Bounds)
		}
	}
}

func TestEagerLoadingPosition(t *testing.T) {
	for _, mode := range multiTestModes {
		t.Run(mode.name, func(t *testing.T) {
			nodes := ui.NewSignalFunc(itemChoices(80, false, false), nil)
			loading := ui.NewSignal(false)
			h, _, _ := mountMultiWindow(t, nodes, nil, mode, 360, 300, picker.MultiSelectOptions{SelectOptions: picker.SelectOptions{Loading: loading.Get}})
			pickerClickRole(t, h.Tester, mode.role, "Items")
			h.Scroll(h.MustAccessByRole(ui.RoleList, "Items").Bounds.Center(), 0, 960)
			h.Frame()
			top := topVisibleOption(t, h).Name
			loading.Set(true)
			h.Frame()
			h.Frame()
			loading.Set(false)
			h.Frame()
			h.Frame()
			h.Frame()
			if a := h.MustAccessByRole(ui.RoleListItem, top); a.Offscreen || a.Bounds.H <= 0 {
				t.Errorf("lost anchor %q after loading", top)
			}
		})
	}
}

func TestUnavailableChoicesWindow(t *testing.T) {
	nodes := ui.NewSignalFunc(itemChoices(5000, false, false), nil)
	missing := make([]string, 500)
	for i := range missing {
		missing[i] = "missing-" + strconv.Itoa(i)
	}
	h, ids, _ := mountMultiWindow(t, nodes, missing, multiTestModes[0], 520, 440, picker.MultiSelectOptions{})
	before := h.Stats().Made
	pickerClickRole(t, h.Tester, ui.RoleComboBox, "Items")
	h.Frame()
	h.Frame()
	if made := h.Stats().Made - before; made > 1500 {
		t.Errorf("mounted %d nodes for missing choices", made)
	}
	for _, id := range missing[:33] {
		h.Key(0, ui.KeyTab)
		h.Frame()
		if !h.MustAccessByRole(ui.RoleButton, "Remove "+id).Focused {
			t.Fatalf("Tab skipped %q", id)
		}
	}
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if slices.Contains(ids.Peek(), missing[32]) {
		t.Fatal("focused removal did not update the selection")
	}
}
