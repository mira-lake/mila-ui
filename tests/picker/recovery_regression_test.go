package picker_test

import (
	"fmt"
	"slices"
	"strconv"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSearchSelectStaleHighlightClearedDuringLoading(t *testing.T) {
	q, value := ui.NewSignal(""), ui.NewSignal("a")
	loading := ui.NewSignal(false)
	calls := 0

	h := testkit.New(t, func() {
		in := picker.SearchSelect(q, value, []picker.SearchOption{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, picker.SearchOptions{
			Label:   prop.Str("Find"),
			Loading: loading.Get,
			OnSelect: func(id string) {
				calls++
				value.Set(id)
			},
		})

		in.Element.OnKey(func(k ui.KeyEvent) bool {
			if k.Key == ui.KeyEnter {
				loading.Set(false)
			}
			return false
		})
	}, testkit.WithSize(460, 400), testkit.WithReduceMotion(true))

	h.MustClick("Find")
	h.Key(0, ui.KeyUp)

	if !h.MustAccessByRole(ui.RoleListItem, "Beta").Focused {
		t.Fatal("expected Beta before loading")
	}

	loading.Set(true)
	h.SettleFrames(2)
	h.Type("zzz")
	h.Key(0, ui.KeyEnter)

	if loading.Peek() || q.Peek() != "zzz" ||
		calls != 0 || value.Peek() != "a" {
		t.Fatalf("query=%q calls=%d value=%q",
			q.Peek(), calls, value.Peek())
	}
}

func TestComboRestoredHighlightVisibleAfterLoading(t *testing.T) {
	for _, tc := range []struct {
		kind  string
		count int
	}{
		{"SearchSelect", 30},
		{"Select", 30},
		{"MultiSelect", 30},
		{"MultiSelectVirtual", 160},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			q, value := ui.NewSignal(""), ui.NewSignal("")
			loading := ui.NewSignal(false)
			calls := 0

			var rows []picker.SelectOption
			var search []picker.SearchOption

			for i := range tc.count {
				name := fmt.Sprintf("Item %03d", i)
				rows = append(rows, picker.SelectOption{
					ID: name, Label: name,
				})
				search = append(search, picker.SearchOption{
					ID: name, Label: name,
				})
			}

			choices := ui.NewSignalFunc(rows, nil)
			ids := ui.NewSignalFunc([]string{}, nil)

			h := testkit.New(t, func() {
				o := picker.SelectOptions{
					Label:    prop.Str("Find"),
					Query:    q,
					Loading:  loading.Get,
					OnChange: func() { calls++ },
				}

				switch tc.kind {
				case "SearchSelect":
					picker.SearchSelect(q, value, search,
						picker.SearchOptions{
							Label:   o.Label,
							Loading: loading.Get,
							OnSelect: func(id string) {
								calls++
								value.Set(id)
							},
						})
				case "Select":
					picker.Select(value, choices, o)
				case "MultiSelect", "MultiSelectVirtual":
					picker.MultiSelect(ids, choices,
						picker.MultiSelectOptions{
							SelectOptions: o,
						})
				}
			}, testkit.WithSize(460, 400),
				testkit.WithReduceMotion(true))

			h.MustClick("Find")
			h.Type("Item")

			before := "Item 001"
			if tc.kind == "SearchSelect" {
				h.Key(0, ui.KeyUp)
				before = fmt.Sprintf("Item %03d", tc.count-1)
			} else {
				h.Key(0, ui.KeyDown)
			}

			h.SettleFrames(3)

			if r := h.MustAccessByRole(
				ui.RoleListItem, before,
			); !r.Focused || r.Offscreen {
				t.Fatal("expected visible highlight before loading")
			}

			loading.Set(true)
			h.SettleFrames(3)

			if tc.kind != "SearchSelect" {
				next := slices.Clone(rows)
				last := len(next) - 1
				next[1], next[last] = next[last], next[1]
				choices.Set(next)
			}

			loading.Set(false)
			h.SettleFrames(4)

			visible := ""
			for _, r := range h.AccessAll() {
				if r.Role == ui.RoleListItem &&
					r.Focused && !r.Offscreen {
					visible = r.Name
				}
			}

			h.Key(0, ui.KeyEnter)

			got := value.Peek()
			if (tc.kind == "MultiSelect" || tc.kind == "MultiSelectVirtual") && len(ids.Peek()) == 1 {
				got = ids.Peek()[0]
			}

			if visible != before || got != before || calls != 1 {
				t.Fatalf("before=%q visible=%q confirmed=%q calls=%d",
					before, visible, got, calls)
			}
		})
	}
}

func TestComboLoadingRecoveryTimingAndInterruption(t *testing.T) {
	t.Run("single-frame-enter-protects-offscreen-restore", func(t *testing.T) {
		q, value := ui.NewSignal(""), ui.NewSignal("")
		loading := ui.NewSignal(false)
		calls := 0
		search := make([]picker.SearchOption, 30)
		for i := range search {
			name := fmt.Sprintf("Item %02d", i)
			search[i] = picker.SearchOption{ID: name, Label: name}
		}

		h := testkit.New(t, func() {
			picker.SearchSelect(q, value, search, picker.SearchOptions{
				Label:   prop.Str("Find"),
				Loading: loading.Get,
				OnSelect: func(id string) {
					calls++
					value.Set(id)
				},
			})
		}, testkit.WithSize(460, 400), testkit.WithReduceMotion(true))

		h.MustClick("Find")
		h.Type("Item")
		h.Key(0, ui.KeyUp)
		h.SettleFrames(3)
		if r := h.MustAccessByRole(ui.RoleListItem, "Item 29"); !r.Focused || r.Offscreen {
			t.Fatal("expected Item 29 visible before loading")
		}

		loading.Set(true)
		h.SettleFrames(2)
		loading.Set(false)
		h.Frame()

		r, ok := h.AccessByRole(ui.RoleListItem, "Item 29")
		if !ok || r.Offscreen {
			h.Key(0, ui.KeyEnter)
			if calls != 0 || value.Peek() != "" {
				t.Fatalf("committed offscreen Item 29 on first frame: calls=%d value=%q", calls, value.Peek())
			}
			h.SettleFrames(3)
			r = h.MustAccessByRole(ui.RoleListItem, "Item 29")
			if r.Offscreen || !r.Focused {
				t.Fatalf("Item 29 not revealed: focused=%t offscreen=%t", r.Focused, r.Offscreen)
			}
		}
		h.Key(0, ui.KeyEnter)
		if calls != 1 || value.Peek() != "Item 29" {
			t.Fatalf("expected Item 29 confirmed once: calls=%d value=%q", calls, value.Peek())
		}
	})

	t.Run("matching-query-during-loading-onkey-enter", func(t *testing.T) {
		for _, startUp := range []bool{false, true} {
			q, value := ui.NewSignal(""), ui.NewSignal("a")
			loading := ui.NewSignal(false)
			calls := 0

			h := testkit.New(t, func() {
				in := picker.SearchSelect(q, value, []picker.SearchOption{
					{ID: "a", Label: "Alpha"},
					{ID: "b", Label: "Beta"},
				}, picker.SearchOptions{
					Label:   prop.Str("Find"),
					Loading: loading.Get,
					OnSelect: func(id string) {
						calls++
						value.Set(id)
					},
				})
				in.Element.OnKey(func(k ui.KeyEvent) bool {
					if k.Key == ui.KeyEnter {
						loading.Set(false)
					}
					return false
				})
			}, testkit.WithSize(460, 400), testkit.WithReduceMotion(true))

			h.MustClick("Find")
			if startUp {
				h.Key(0, ui.KeyUp)
			} else {
				h.Key(0, ui.KeyDown)
			}
			loading.Set(true)
			h.SettleFrames(2)
			h.Type("Beta")
			h.Key(0, ui.KeyEnter)

			if calls != 0 || value.Peek() != "a" {
				t.Fatalf("startUp=%t committed unseen candidate after OnKey cleared Loading: calls=%d value=%q", startUp, calls, value.Peek())
			}
		}
	})

	t.Run("unrelated-refresh-after-flush-preserves-scroll", func(t *testing.T) {
		q, value := ui.NewSignal(""), ui.NewSignal("")
		loading := ui.NewSignal(false)
		opts := make([]picker.SelectOption, 30)
		for i := range opts {
			name := fmt.Sprintf("Item %02d", i)
			opts[i] = picker.SelectOption{ID: name, Label: name}
		}
		choices := ui.NewSignalFunc(opts, nil)

		h := testkit.New(t, func() {
			picker.Select(value, choices, picker.SelectOptions{
				Label:   prop.Str("Find"),
				Query:   q,
				Loading: loading.Get,
			})
		}, testkit.WithSize(460, 400), testkit.WithReduceMotion(true))

		h.MustClick("Find")
		h.Type("Item")
		h.Key(0, ui.KeyDown)
		h.SettleFrames(3)

		loading.Set(true)
		h.SettleFrames(2)

		next := slices.Clone(opts)
		next[1], next[29] = next[29], next[1]
		choices.Set(next)
		loading.Set(false)
		ui.Flush()

		// Disable an unrelated row at index 0 before the scroll lands.
		next2 := slices.Clone(next)
		next2[0].Disabled = true
		choices.Set(next2)
		h.SettleFrames(4)

		r := h.MustAccessByRole(ui.RoleListItem, "Item 01")
		if !r.Focused || r.Offscreen {
			t.Fatalf("unrelated refresh canceled pending scroll: focused=%t offscreen=%t", r.Focused, r.Offscreen)
		}
	})
}

func TestTreeHostDropsFocusedTagAfterRefresh(t *testing.T) {
	items := []picker.TreeSelectNode{
		{ID: "a", Label: "Alpha", Selectable: true},
		{ID: "b", Label: "Beta", Selectable: true},
	}
	nodes := ui.NewSignalFunc(items, nil)
	ids := ui.NewSignalFunc([]string{"a"}, slices.Equal)
	changes := 0
	h := testkit.New(t, func() {
		picker.TreeMultiSelect(ids, nil, nodes, picker.TreeMultiSelectOptions{
			TreeSelectOptions: picker.TreeSelectOptions{
				Label: prop.Str("Choices"), OnChange: func() { changes++ },
			},
		})
	}, testkit.WithSize(360, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	h.SettleFrames(2)
	h.Key(ui.Shift, ui.KeyTab)
	if !h.Focused("Remove Alpha") {
		t.Fatal("missing initial tag focus")
	}

	nodes.Set(items[1:])
	h.SettleFrames(3)
	ids.Set([]string{})
	h.SettleFrames(3)
	row := h.MustAccessByRole(ui.RoleTreeItem, "Beta")
	if !row.Focused || changes != 0 {
		t.Errorf("Beta focused=%t, changes=%d, want true and 0",
			row.Focused, changes)
	}
	h.Key(0, ui.KeyEnter)
	if !slices.Equal(ids.Peek(), []string{"b"}) || changes != 1 {
		t.Fatalf("after Enter ids=%v, changes=%d, want [b] and 1",
			ids.Peek(), changes)
	}

	t.Run("partial-drop-keeps-popup-focus", func(t *testing.T) {
		partialNodes := ui.NewSignalFunc(items, nil)
		partialIDs := ui.NewSignalFunc([]string{"a", "b"}, slices.Equal)
		h2 := testkit.New(t, func() {
			picker.TreeMultiSelect(partialIDs, nil, partialNodes, picker.TreeMultiSelectOptions{
				TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Choices")},
			})
		}, testkit.WithSize(360, 400), testkit.WithReduceMotion(true))
		h2.SetLocale("en")
		h2.Key(0, ui.KeyTab)
		h2.Key(0, ui.KeyDown)
		h2.SettleFrames(2)
		h2.Key(ui.Shift, ui.KeyTab)
		h2.Key(ui.Shift, ui.KeyTab)
		if !h2.Focused("Remove Alpha") {
			t.Fatal("missing initial Alpha tag focus")
		}
		partialNodes.Set(items[1:])
		h2.SettleFrames(3)
		partialIDs.Set([]string{"b"})
		h2.SettleFrames(3)
		if !h2.MustAccessByRole(ui.RoleTreeItem, "Beta").Focused {
			t.Fatal("expected focus on Beta after host dropped focused tag")
		}
	})
}

func TestTreePromoteSelectionAfterShrink(t *testing.T) {
	items := make([]picker.TreeSelectNode, 129)
	for i := range items {
		id := strconv.Itoa(i)
		items[i] = picker.TreeSelectNode{
			ID: id, Label: "Row " + id, Selectable: true,
		}
	}
	nodes := ui.NewSignalFunc(items, nil)
	ids := ui.NewSignalFunc([]string{}, slices.Equal)
	changes := 0
	h := testkit.New(t, func() {
		picker.TreeMultiSelect(ids, nil, nodes, picker.TreeMultiSelectOptions{
			TreeSelectOptions: picker.TreeSelectOptions{
				Label: prop.Str("Choices"),
				OnChange: func() {
					changes++
					if !slices.Equal(ids.Peek(), []string{"127"}) {
						t.Errorf("OnChange saw %v, want [127]", ids.Peek())
						return
					}
					sorted := slices.Clone(nodes.Peek())
					sorted[0], sorted[127] = sorted[127], sorted[0]
					nodes.Set(sorted)
				},
			},
		})
	}, testkit.WithSize(360, 400), testkit.WithReduceMotion(true))
	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyDown)
	h.SettleFrames(3)
	h.Key(0, ui.KeyEnd)
	h.SettleFrames(3)
	h.Key(0, ui.KeyUp)
	h.SettleFrames(2)
	if r := h.MustAccessByRole(ui.RoleTreeItem, "Row 127"); !r.Focused || r.Offscreen {
		t.Fatal("expected Row 127 focused and visible")
	}

	nodes.Set(items[:128])
	h.Frame()
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(5)
	if !slices.Equal(ids.Peek(), []string{"127"}) || changes != 1 {
		t.Fatalf("ids=%v changes=%d, want [127] and 1",
			ids.Peek(), changes)
	}
	r := h.MustAccessByRole(ui.RoleTreeItem, "Row 127")
	if !r.Focused || r.Offscreen {
		t.Fatalf("Row 127 focused=%t offscreen=%t, want true and false",
			r.Focused, r.Offscreen)
	}
}
