package picker_test

import (
	"fmt"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestNativeSelectTabFollowsFocusOrder(t *testing.T) {
	t.Run("non-clearable-tabs-to-next-and-shift-tabs-to-trigger", func(t *testing.T) {
		sel := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280), s.Padding(12), s.Gap(8)).Children(func() {
				ui.Button("Button A")
				picker.Select(sel, pickerChoices(), picker.SelectOptions{
					Label: prop.Str("Choice"),
				})
				ui.Button("Button B")
				ui.Button("Button C")
			})
		}, testkit.WithSize(360, 360), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		// Tab to Button A -> Tab to Choice -> open via keyboard -> wait for row focus -> Tab.
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		if !h.Focused("Choice") {
			t.Fatal("could not Tab to Choice trigger")
		}
		h.Key(0, ui.KeyDown)
		h.Frame()
		h.Key(0, ui.KeyTab)
		h.Frame()
		if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choice"); trig.Expanded {
			t.Fatal("Tab did not dismiss native Select")
		}
		if !h.Focused("Button B") {
			t.Fatalf("Tab from open native Select did not move to Button B (A=%t B=%t C=%t Choice=%t)",
				h.Focused("Button A"), h.Focused("Button B"), h.Focused("Button C"), h.Focused("Choice"))
		}

		// Reopen and press Shift+Tab: must return to Choice trigger, not wrap to Button C.
		h.Key(ui.Shift, ui.KeyTab)
		h.Key(0, ui.KeyDown)
		h.Frame()
		h.Key(ui.Shift, ui.KeyTab)
		h.Frame()
		if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choice"); trig.Expanded {
			t.Fatal("Shift+Tab did not dismiss native Select")
		}
		if !h.Focused("Choice") {
			t.Fatalf("Shift+Tab from open native Select did not return to Choice (A=%t B=%t C=%t)",
				h.Focused("Button A"), h.Focused("Button B"), h.Focused("Button C"))
		}
	})

	t.Run("clearable-and-status-empty-tab-order", func(t *testing.T) {
		for _, mode := range []string{"clearable-normal", "loading", "error", "empty"} {
			t.Run(mode, func(t *testing.T) {
				sel := ui.NewSignal("a")
				loading := mode == "loading"
				errText := ""
				if mode == "error" {
					errText = "Offline"
				}
				choices := pickerChoices()
				if mode == "empty" {
					choices = nil
				}
				clearable := mode == "clearable-normal"
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(280), s.Padding(12), s.Gap(8)).Children(func() {
						ui.Button("Button A")
						picker.Select(sel, choices, picker.SelectOptions{
							Label:     prop.Str("Choice"),
							Clearable: clearable,
							Loading:   prop.Flag(loading),
							Error:     prop.Str(errText),
						})
						ui.Button("Button B")
						ui.Button("Button C")
					})
				}, testkit.WithSize(360, 360), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				h.Frame()

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
				h.Frame()
				h.Key(0, ui.KeyTab)
				h.Frame()
				want := "Button B"
				if clearable {
					want = "Clear selection"
				}
				if !h.Focused(want) {
					t.Fatalf("%s: forward Tab did not focus %q (A=%t B=%t C=%t Clear=%t Choice=%t)",
						mode, want, h.Focused("Button A"), h.Focused("Button B"), h.Focused("Button C"), h.Focused("Clear selection"), h.Focused("Choice"))
				}
				if clearable {
					h.Key(0, ui.KeyEnter)
					h.Frame()
					if sel.Peek() != "" || !h.Focused("Choice") {
						t.Fatalf("keyboard Enter on native Clear selection failed to clear and return focus to Choice: sel=%q choiceFocused=%t", sel.Peek(), h.Focused("Choice"))
					}
					sel.Set("a")
					h.Frame()
				}

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
				h.Frame()
				h.Key(ui.Shift, ui.KeyTab)
				h.Frame()
				if !h.Focused("Choice") {
					t.Fatalf("%s: Shift+Tab did not focus Choice (A=%t B=%t C=%t)",
						mode, h.Focused("Button A"), h.Focused("Button B"), h.Focused("Button C"))
				}
			})
		}
	})
}

func TestTreeMultiSelectKeyboardReachesAndRemovesTags(t *testing.T) {
	var state picker.TreeSelectState
	state.SetExpanded("group", true)
	ids := ui.NewSignalFunc([]string{"missing", "a"}, slices.Equal)
	changes := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(12), s.Gap(8)).Children(func() {
			ui.Button("Before")
			picker.TreeMultiSelect(ids, &state, []picker.TreeSelectNode{
				{ID: "a", Label: "Alpha", Selectable: true},
				{ID: "b", Label: "Beta", Selectable: true},
			}, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{
					Label:     prop.Str("Choices"),
					Clearable: true,
					OnChange:  func() { changes++ },
				},
			})
			ui.Button("After")
		})
	}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	// Tab to Choices trigger and open via Down arrow.
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Choices") {
		t.Fatal("could not Tab to Choices trigger")
	}
	h.Key(0, ui.KeyDown)
	h.Frame()
	treeFocused(t, h.Tester, "Alpha")

	// Shift+Tab from tree moves into the selected tag strip (last tag first).
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if !h.Focused("Remove Alpha") {
		t.Fatalf("first Shift+Tab from tree did not reach Remove Alpha (Choices=%t)", h.Focused("Choices"))
	}
	// Another Shift+Tab moves to the first tag ("Remove missing").
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if !h.Focused("Remove missing") {
		t.Fatalf("second Shift+Tab did not reach Remove missing (Choices=%t)", h.Focused("Choices"))
	}

	// Forward Tab walks back through Remove Alpha -> Alpha tree row -> Clear selection.
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Remove Alpha") {
		t.Fatal("Tab from first tag did not advance to second tag")
	}
	h.Key(0, ui.KeyTab)
	h.Frame()
	treeFocused(t, h.Tester, "Alpha")

	// Navigate back to "Remove missing" and delete it via keyboard Enter, retaining "a".
	h.Key(ui.Shift, ui.KeyTab)
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if !h.Focused("Remove missing") {
		t.Fatal("could not return to Remove missing")
	}
	h.Key(0, ui.KeyEnter)
	h.Frame()
	if !slices.Equal(ids.Peek(), []string{"a"}) || changes != 1 {
		t.Fatalf("keyboard tag removal failed: ids=%v changes=%d", ids.Peek(), changes)
	}
	treeFocused(t, h.Tester, "Alpha")

	// Shift+Tab to the only remaining tag ("Remove Alpha"), then Shift+Tab again closes to trigger.
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if !h.Focused("Remove Alpha") {
		t.Fatal("Shift+Tab did not reach remaining tag")
	}
	h.Key(ui.Shift, ui.KeyTab)
	h.Frame()
	if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choices"); trig.Expanded || !trig.Focused {
		t.Fatalf("Shift+Tab from first tag did not close and return to trigger: %+v", trig)
	}

	// Reopen and verify forward Tab from tree still closes and focuses Clear selection.
	h.Key(0, ui.KeyDown)
	h.Frame()
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.Focused("Clear selection") {
		t.Fatal("Tab from tree row did not close and focus Clear selection")
	}

	for _, tc := range []struct {
		name  string
		nodes []picker.TreeSelectNode
	}{
		{"empty-tree-clearable", nil},
		{"all-disabled-tree-clearable", []picker.TreeSelectNode{
			{ID: "locked", Label: "Locked", Selectable: true, Disabled: true},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st picker.TreeSelectState
			selIDs := ui.NewSignalFunc([]string{"missing-1", "missing-2"}, slices.Equal)
			ch := 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280), s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("Before")
					picker.TreeMultiSelect(selIDs, &st, tc.nodes, picker.TreeMultiSelectOptions{
						TreeSelectOptions: picker.TreeSelectOptions{
							Label:     prop.Str("Choices"),
							Clearable: true,
							OnChange:  func() { ch++ },
						},
					})
					ui.Button("After")
				})
			}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			// Tab to trigger and open with Down.
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			if !h.Focused("Choices") {
				t.Fatal("could not Tab to Choices trigger")
			}
			h.Key(0, ui.KeyDown)
			h.Frame()
			if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choices"); !trig.Expanded {
				t.Fatal("TreeMultiSelect did not open")
			}

			// Tab from trigger must enter the first selected tag rather than closing on Clear selection.
			h.Key(0, ui.KeyTab)
			h.Frame()
			if !h.Focused("Remove missing-1") {
				t.Fatalf("Tab did not reach Remove missing-1 (Clear=%t Choices=%t After=%t)",
					h.Focused("Clear selection"), h.Focused("Choices"), h.Focused("After"))
			}

			// Delete missing-1 via Enter; missing-2 stays selected and focus stays on a valid control.
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if !slices.Equal(selIDs.Peek(), []string{"missing-2"}) || ch != 1 {
				t.Fatalf("Enter did not remove missing-1 cleanly: ids=%v changes=%d", selIDs.Peek(), ch)
			}
			if !h.Focused("Remove missing-2") && !h.Focused("Choices") {
				t.Fatalf("focus lost after removing tag in tree with no navigable rows (Choices=%t Remove2=%t Clear=%t)",
					h.Focused("Choices"), h.Focused("Remove missing-2"), h.Focused("Clear selection"))
			}
			if h.Focused("Choices") {
				h.Key(0, ui.KeyTab)
				h.Frame()
			}
			if !h.Focused("Remove missing-2") {
				t.Fatalf("could not reach remaining tag Remove missing-2 (Choices=%t Clear=%t)",
					h.Focused("Choices"), h.Focused("Clear selection"))
			}

			// Forward Tab from the last remaining tag closes popup and focuses Clear selection.
			h.Key(0, ui.KeyTab)
			h.Frame()
			if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choices"); trig.Expanded {
				t.Fatal("Tab from last tag did not close popup")
			}
			if !h.Focused("Clear selection") {
				t.Fatalf("Tab from last tag did not focus Clear selection (Choices=%t After=%t)",
					h.Focused("Choices"), h.Focused("After"))
			}

			// Reopen, enter remaining tag, and verify Escape closes and restores focus to trigger.
			h.Key(ui.Shift, ui.KeyTab)
			h.Key(0, ui.KeyDown)
			h.Frame()
			h.Key(0, ui.KeyTab)
			h.Frame()
			if !h.Focused("Remove missing-2") {
				t.Fatal("could not re-enter Remove missing-2")
			}
			// First Escape dismisses the focused remove button's tooltip if shown;
			// the next Escape closes the popup and restores trigger focus.
			h.Key(0, ui.KeyEscape)
			h.Frame()
			if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choices"); trig.Expanded {
				h.Key(0, ui.KeyEscape)
				h.Frame()
			}
			if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choices"); trig.Expanded || !trig.Focused {
				t.Fatalf("Escape from tag did not close popup and restore trigger focus: %+v", trig)
			}
		})
	}
}

func TestTreeClosedReleasesPreviousCatalogAndIcons(t *testing.T) {
	for _, loadingDuringOpen := range []bool{true, false} {
		t.Run(fmt.Sprintf("loading=%t", loadingDuringOpen), func(t *testing.T) {
			var state picker.TreeSelectState
			sel := ui.NewSignal("")
			loading := ui.NewSignal(loadingDuringOpen)
			nodes := ui.NewSignalFunc([]picker.TreeSelectNode(nil), nil)
			var weakIcon weak.Pointer[ui.SVG]

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280)).Children(func() {
					picker.TreeSelect(sel, &state, nodes, picker.TreeSelectOptions{
						Label:   prop.Str("Choices"),
						Loading: loading.Get,
					})
				})
			}, testkit.WithSize(360, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")

			// Create a heap-allocated icon owned solely by the first tree source.
			func() {
				icon := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16"><rect width="16" height="16" fill="currentColor"/></svg>`))
				weakIcon = weak.Make(icon)
				big := make([]picker.TreeSelectNode, 64)
				for i := range big {
					big[i] = picker.TreeSelectNode{
						ID:         strconv.Itoa(i),
						Label:      "Node " + strconv.Itoa(i),
						Selectable: true,
					}
				}
				big[0].Icon = icon
				nodes.Set(big)
				h.Frame()

				// Open popup so popupSnapMemo and catalogMemo compute, then close via Escape.
				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
				h.Frame()
				if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choices"); !trig.Expanded {
					t.Fatal("TreeSelect did not open before close-and-replace GC check")
				}
				h.Key(0, ui.KeyEscape)
				h.Frame()
				if trig := h.MustAccessByRole(ui.RolePopUpButton, "Choices"); trig.Expanded {
					t.Fatal("TreeSelect did not close on Escape before GC check")
				}

				// Replace source with empty slice while control stays mounted.
				nodes.Set(nil)
				h.Frame()
			}()

			collected := false
			for range 8 {
				runtime.GC()
				if weakIcon.Value() == nil {
					collected = true
					break
				}
			}
			if _, ok := h.AccessByRole(ui.RolePopUpButton, "Choices"); !ok {
				t.Fatal("TreeSelect unexpectedly unmounted during GC check")
			}
			if !collected {
				t.Fatalf("closed TreeSelect retained previous tree catalog/icon after source replacement (loading=%t)", loadingDuringOpen)
			}
		})
	}
}

func TestTreeMultiTagRemoveRechecksLiveLoadingAndError(t *testing.T) {
	for _, cause := range []string{"loading", "error"} {
		t.Run(cause, func(t *testing.T) {
			var state picker.TreeSelectState
			ids := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
			changes := 0
			liveLoading := false
			liveErr := ""
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(280)).Children(func() {
					picker.TreeMultiSelect(ids, &state, treeChoices(), picker.TreeMultiSelectOptions{
						TreeSelectOptions: picker.TreeSelectOptions{
							Label:    prop.Str("Choices"),
							Loading:  func() bool { return liveLoading },
							Error:    func() string { return liveErr },
							OnChange: func() { changes++ },
						},
					})
				})
			}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
			h.Frame()
			rem := h.MustAccessByRole(ui.RoleButton, "Remove Beta")
			p := rem.Bounds.Center()
			h.Press(p, 0)
			if cause == "loading" {
				liveLoading = true
			} else {
				liveErr = "Service offline"
			}
			h.Release(p)
			h.Frame()
			if !slices.Equal(ids.Peek(), []string{"a", "b"}) || changes != 0 {
				t.Fatalf("%s: tag removal bypassed non-reactive %s state: ids=%v changes=%d", cause, cause, ids.Peek(), changes)
			}
		})
	}
}

func TestSearchSelectBlockedOptionSemanticsAndPositions(t *testing.T) {
	for _, count := range []int{3, 129} {
		t.Run(fmt.Sprintf("count=%d", count), func(t *testing.T) {
			opts := make([]picker.SearchOption, count)
			for i := range opts {
				opts[i] = picker.SearchOption{
					ID:    strconv.Itoa(i),
					Label: fmt.Sprintf("Choice %03d", i),
				}
			}
			confirmed := ""
			h := testkit.New(t, func() {
				picker.SearchSelect(ui.NewSignal(""), "", opts, picker.SearchOptions{
					Label: prop.Str("Search"),
					Detail: func() map[string]string {
						return map[string]string{"1": "Restricted tier"}
					},
					BlockedReason: func() map[string]string {
						return map[string]string{"1": "Quota exceeded"}
					},
					OnSelect: func(id string) { confirmed = id },
				})
			}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RoleComboBox, "Search")
			h.Frame()

			opt0 := h.MustAccessByRole(ui.RoleListItem, "Choice 000")
			opt1, ok := h.AccessByRole(ui.RoleListItem, "Choice 001")
			if !ok {
				t.Fatalf("count=%d: blocked option Choice 001 missing RoleOption/RoleListItem semantics", count)
			}
			if !opt1.Disabled {
				t.Fatalf("count=%d: blocked option Choice 001 not marked Disabled: %+v", count, opt1)
			}
			if !strings.Contains(opt1.Description, "Quota exceeded") || !strings.Contains(opt1.Description, "Restricted tier") {
				t.Fatalf("count=%d: blocked option description %q missing detail/reason", count, opt1.Description)
			}
			opt2 := h.MustAccessByRole(ui.RoleListItem, "Choice 002")
			if opt0.PosInSet != 1 || opt0.SetSize != count ||
				opt1.PosInSet != 2 || opt1.SetSize != count ||
				opt2.PosInSet != 3 || opt2.SetSize != count {
				t.Fatalf("count=%d: positions mismatch: opt0=%d/%d opt1=%d/%d opt2=%d/%d",
					count, opt0.PosInSet, opt0.SetSize, opt1.PosInSet, opt1.SetSize, opt2.PosInSet, opt2.SetSize)
			}

			// Clicking blocked option or navigating with Down+Enter must skip it.
			h.ClickAt(opt1.Bounds.Center())
			if confirmed != "" {
				t.Fatalf("clicking blocked option confirmed %q", confirmed)
			}
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyDown)
			h.Key(0, ui.KeyEnter)
			if confirmed != "2" {
				t.Fatalf("keyboard navigation did not skip blocked option: confirmed=%q, want 2", confirmed)
			}
		})
	}
}

func TestTreeRowSiblingPosInSetAndSetSize(t *testing.T) {
	t.Run("virtualized-1000-siblings", func(t *testing.T) {
		for _, kind := range []string{"tree", "multi"} {
			t.Run(kind, func(t *testing.T) {
				h := openLargePicker(t, kind)
				h.Key(0, ui.KeyEnd)
				h.Frame()
				h.Frame()
				last := h.MustAccessByRole(ui.RoleTreeItem, "Item 999")
				if last.PosInSet != 1000 || last.SetSize != 1000 {
					t.Fatalf("%s: virtual tree last row PosInSet/SetSize = %d/%d, want 1000/1000", kind, last.PosInSet, last.SetSize)
				}
			})
		}
	})

	t.Run("nested-sibling-positions-not-flat-indices", func(t *testing.T) {
		var state picker.TreeSelectState
		state.SetExpanded("group", true)
		state.SetExpanded("nested", true)
		h := testkit.New(t, func() {
			picker.TreeSelect(ui.NewSignal(""), &state, treeChoices(), picker.TreeSelectOptions{
				Label: prop.Str("Choices"),
			})
		}, testkit.WithSize(360, 480), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
		h.Frame()

		for _, tc := range []struct {
			name string
			pos  int
			size int
		}{
			{"Category", 1, 2},
			{"Alpha", 1, 4},
			{"Branch", 2, 4},
			{"Beta", 1, 1},
			{"Locked", 3, 4},
			{"Gamma", 4, 4},
			{"Last", 2, 2},
		} {
			a := h.MustAccessByRole(ui.RoleTreeItem, tc.name)
			if a.PosInSet != tc.pos || a.SetSize != tc.size {
				t.Errorf("%s: PosInSet/SetSize = %d/%d, want %d/%d", tc.name, a.PosInSet, a.SetSize, tc.pos, tc.size)
			}
		}
	})
}

func TestTreeExpandCallbackDoesNotOverwriteReplacedTreeFocus(t *testing.T) {
	for _, multi := range []bool{false, true} {
		t.Run(fmt.Sprintf("multi=%t", multi), func(t *testing.T) {
			var state picker.TreeSelectState
			single := ui.NewSignal("")
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			nodes := ui.NewSignalFunc([]picker.TreeSelectNode{
				{ID: "group", Label: "Branch A", Children: []picker.TreeSelectNode{
					{ID: "child", Label: "Child", Selectable: true},
				}},
				{ID: "b", Label: "Leaf B", Selectable: true},
			}, nil)
			h := testkit.New(t, func() {
				// Host observes branch expansion and replaces tree removing Branch A.
				ui.Watch(func() bool { return state.Expanded("group") }, func(expanded, _ bool) {
					if expanded {
						nodes.Set([]picker.TreeSelectNode{
							{ID: "b", Label: "Leaf B", Selectable: true},
						})
					}
				})
				opts := picker.TreeSelectOptions{Label: prop.Str("Choices")}
				if multi {
					picker.TreeMultiSelect(ids, &state, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: opts})
				} else {
					picker.TreeSelect(single, &state, nodes, opts)
				}
			}, testkit.WithSize(360, 360), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
			h.Frame()
			treeFocused(t, h.Tester, "Branch A")

			// Expand Branch A via keyboard; host immediately removes Branch A leaving Leaf B.
			h.Key(0, ui.KeyRight)
			h.Frame()
			h.Frame()

			treeFocused(t, h.Tester, "Leaf B")
			if b := h.MustAccessByRole(ui.RoleTreeItem, "Leaf B"); !b.Focused || b.Disabled {
				t.Fatalf("Leaf B not properly focused after tree replacement: %+v", b)
			}
			h.Key(0, ui.KeyEnter)
			h.Frame()
			if multi {
				if !slices.Equal(ids.Peek(), []string{"b"}) {
					t.Fatalf("stale deferred focus broke Enter confirmation on Leaf B: ids=%v", ids.Peek())
				}
			} else if single.Peek() != "b" {
				t.Fatalf("stale deferred focus broke Enter confirmation on Leaf B: single=%q", single.Peek())
			}
		})
	}
}

func BenchmarkTreeExpansionWithLeadingCollapsedSubtree(b *testing.B) {
	var state picker.TreeSelectState
	hidden := make([]picker.TreeSelectNode, 100_000)
	for i := range hidden {
		hidden[i] = picker.TreeSelectNode{ID: "h" + strconv.Itoa(i), Label: "Hidden", Selectable: true}
	}
	nodes := []picker.TreeSelectNode{
		{ID: "big", Label: "Big Collapsed", Children: hidden},
		{ID: "small", Label: "Small Group", Children: []picker.TreeSelectNode{
			{ID: "s1", Label: "Small 1", Selectable: true},
			{ID: "s2", Label: "Small 2", Selectable: true},
		}},
		{ID: "last", Label: "Last", Selectable: true},
	}
	ids := ui.NewSignalFunc([]string(nil), slices.Equal)
	h := testkit.New(b, func() {
		picker.TreeMultiSelect(ids, &state, nodes, picker.TreeMultiSelectOptions{
			TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices")},
		})
	}, testkit.WithSize(360, 480), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.ClickAt(h.MustAccessByRole(ui.RolePopUpButton, "Choices").Bounds.Center())
	h.Frame()
	h.Key(0, ui.KeyEnd)
	h.Frame()
	b.ResetTimer()
	for b.Loop() {
		state.Toggle("small")
		h.Frame()
	}
}
