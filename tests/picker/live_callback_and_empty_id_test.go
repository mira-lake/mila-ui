package picker_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestPopupSearchDeferredConfirmValidatesLiveCatalog(t *testing.T) {
	for _, action := range []string{"click", "enter"} {
		for _, mutation := range []string{"swap", "rename", "delete", "disable"} {
			t.Run(action+"/"+mutation, func(t *testing.T) {
				choices := []picker.SelectOption{
					{ID: "alpha", Label: "Alpha"},
					{ID: "beta", Label: "Beta"},
				}
				selected := ui.NewSignal("")
				query := ui.NewSignal("")
				if mutation == "rename" {
					query.Set("Alpha")
				}
				changes := 0
				h := testkit.New(t, func() {
					picker.Select(selected, func() []picker.SelectOption { return choices }, picker.SelectOptions{
						Label:       prop.Str("Choice"),
						Query:       query,
						PopupSearch: true,
						OnChange:    func() { changes++ },
					})
				}, testkit.WithSize(360, 320))

				pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choice")
				row, ok := h.AccessByRole(ui.RoleListItem, "Alpha")
				if !ok {
					t.Fatal("missing Alpha option row")
				}
				p := ui.Point{X: row.Bounds.X + row.Bounds.W/2, Y: row.Bounds.Y + row.Bounds.H/2}

				mutate := func() {
					switch mutation {
					case "swap":
						choices[0], choices[1] = choices[1], choices[0]
					case "rename":
						choices[0].Label = "Other"
					case "delete":
						choices[0] = picker.SelectOption{ID: "gamma", Label: "Gamma"}
					case "disable":
						choices[0].Disabled = true
					}
				}

				if action == "click" {
					h.Press(p, 0)
					mutate()
					h.Release(p)
				} else {
					mutate()
					h.Key(0, ui.KeyEnter)
				}

				switch mutation {
				case "swap", "rename":
					if selected.Peek() != "alpha" || changes != 1 {
						t.Fatalf("confirmed wrong option: selected=%q changes=%d, want alpha 1", selected.Peek(), changes)
					}
				case "delete", "disable":
					if selected.Peek() != "" || changes != 0 {
						t.Fatalf("%s mutated selection: selected=%q changes=%d, want empty 0", mutation, selected.Peek(), changes)
					}
				}
			})
		}
	}
}

func TestTreeSelectDeferredConfirmValidatesLiveNodes(t *testing.T) {
	for _, mutation := range []string{"swap", "delete", "disable", "disable-arrow"} {
		t.Run(mutation, func(t *testing.T) {
			nodes := []picker.TreeSelectNode{
				{
					ID: "group", Label: "Category",
					Children: []picker.TreeSelectNode{
						{ID: "a", Label: "Alpha", Selectable: true},
						{ID: "b", Label: "Beta", Selectable: true},
					},
				},
			}
			var state picker.TreeSelectState
			if mutation != "disable-arrow" {
				state.SetExpanded("group", true)
			}
			selected := ui.NewSignal("")
			changes := 0
			h := testkit.New(t, func() {
				picker.TreeSelect(selected, &state, func() []picker.TreeSelectNode { return nodes }, picker.TreeSelectOptions{
					Label:    prop.Str("Tree"),
					OnChange: func() { changes++ },
				})
			}, testkit.WithSize(320, 420))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")

			if mutation == "disable-arrow" {
				cat, ok := h.AccessByRole(ui.RoleTreeItem, "Category")
				if !ok {
					t.Fatal("missing Category row")
				}
				ap := ui.Point{X: cat.Bounds.X + 20, Y: cat.Bounds.Y + cat.Bounds.H/2}
				h.Press(ap, 0)
				nodes[0].Disabled = true
				h.Release(ap)
				if state.Expanded("group") {
					t.Fatal("disabled branch expanded on stale arrow release")
				}
				return
			}

			row, ok := h.AccessByRole(ui.RoleTreeItem, "Alpha")
			if !ok {
				t.Fatal("missing Alpha row")
			}
			p := ui.Point{X: row.Bounds.X + row.Bounds.W - 16, Y: row.Bounds.Y + row.Bounds.H/2}
			h.Press(p, 0)
			switch mutation {
			case "swap":
				nodes[0].Children[0], nodes[0].Children[1] = nodes[0].Children[1], nodes[0].Children[0]
			case "delete":
				nodes[0].Children[0] = picker.TreeSelectNode{ID: "c", Label: "Gamma", Selectable: true}
			case "disable":
				nodes[0].Children[0].Disabled = true
			}
			h.Release(p)

			if mutation == "swap" {
				if selected.Peek() != "a" || changes != 1 {
					t.Fatalf("swap confirmed wrong node: selected=%q changes=%d, want a 1", selected.Peek(), changes)
				}
			} else {
				if selected.Peek() != "" || changes != 0 {
					t.Fatalf("%s mutated selection: selected=%q changes=%d, want empty 0", mutation, selected.Peek(), changes)
				}
			}
		})
	}
}

func TestTreeMultiDeferredConfirmValidatesLiveNodes(t *testing.T) {
	for _, mutation := range []string{"swap", "delete", "disable"} {
		t.Run(mutation, func(t *testing.T) {
			nodes := []picker.TreeSelectNode{
				{
					ID: "group", Label: "Category",
					Children: []picker.TreeSelectNode{
						{ID: "a", Label: "Alpha", Selectable: true},
						{ID: "b", Label: "Beta", Selectable: true},
					},
				},
			}
			var state picker.TreeSelectState
			state.SetExpanded("group", true)
			ids := ui.NewSignalFunc([]string(nil), slices.Equal)
			changes := 0
			h := testkit.New(t, func() {
				picker.TreeMultiSelect(ids, &state, func() []picker.TreeSelectNode { return nodes }, picker.TreeMultiSelectOptions{
					TreeSelectOptions: picker.TreeSelectOptions{
						Label:    prop.Str("Tree"),
						OnChange: func() { changes++ },
					},
					Cascade: true,
				})
			}, testkit.WithSize(320, 420))

			pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Tree")
			row, ok := h.AccessByRole(ui.RoleTreeItem, "Alpha")
			if !ok {
				t.Fatal("missing Alpha row")
			}
			p := ui.Point{X: row.Bounds.X + row.Bounds.W - 16, Y: row.Bounds.Y + row.Bounds.H/2}
			h.Press(p, 0)
			switch mutation {
			case "swap":
				nodes[0].Children[0], nodes[0].Children[1] = nodes[0].Children[1], nodes[0].Children[0]
			case "delete":
				nodes[0].Children[0] = picker.TreeSelectNode{ID: "c", Label: "Gamma", Selectable: true}
			case "disable":
				nodes[0].Children[0].Disabled = true
			}
			h.Release(p)

			if mutation == "swap" {
				if !slices.Equal(ids.Peek(), []string{"a"}) || changes != 1 {
					t.Fatalf("swap toggled wrong node: ids=%v changes=%d, want [a] 1", ids.Peek(), changes)
				}
			} else {
				if len(ids.Peek()) != 0 || changes != 0 {
					t.Fatalf("%s mutated selection: ids=%v changes=%d, want [] 0", mutation, ids.Peek(), changes)
				}
			}
		})
	}
}

func TestClosedTreeSelectDeepEmptyIDChainPreservesLabelAndIcon(t *testing.T) {
	chain := []picker.TreeSelectNode{{ID: "leaf", Label: "Deep Item", Icon: icons.Check(), Selectable: true}}
	for range 75 {
		chain = []picker.TreeSelectNode{{ID: "", Label: "Wrapper", Children: chain}}
	}
	nodesSig := ui.NewSignalFunc(chain, nil)
	var state picker.TreeSelectState
	selected := ui.NewSignal("")
	h := testkit.New(t, func() {
		picker.TreeSelect(selected, &state, nodesSig, picker.TreeSelectOptions{Label: prop.Str("Deep")})
	}, testkit.WithSize(280, 120))
	h.Frame()
	emptyImg := bytes.Clone(h.Image().Pix)

	selected.Set("leaf")
	h.Frame()
	trigger, ok := h.AccessByRole(ui.RolePopUpButton, "Deep")
	if !ok || trigger.Value != "Deep Item" {
		t.Fatalf("closed deep chain label = %+v, want Deep Item", trigger)
	}
	withIconImg := bytes.Clone(h.Image().Pix)
	if bytes.Equal(emptyImg, withIconImg) {
		t.Fatal("closed deep chain did not render label and icon")
	}
	cur := &chain[0]
	for len(cur.Children) > 0 {
		cur = &cur.Children[0]
	}
	cur.Icon = nil
	nodesSig.Set(chain)
	h.Frame()
	if bytes.Equal(withIconImg, h.Image().Pix) {
		t.Fatal("closed deep chain did not render leaf icon")
	}
}

func TestPopupSearchOpenEmptyIDSelectionUsesAddressableCatalog(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "", Label: "Bogus Empty"},
		{ID: "a", Label: "Alpha"},
	}
	ids := ui.NewSignalFunc([]string{"", "a"}, slices.Equal)
	query := ui.NewSignal("")
	changes := 0
	h := testkit.New(t, func() {
		picker.MultiSelect(ids, choices, picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{
				Label:         prop.Str("Choices"),
				Query:         query,
				PopupSearch:   true,
				MissingLabels: func() map[string]string { return map[string]string{"": "Blank Entry"} },
				OnChange:      func() { changes++ },
			},
		})
	}, testkit.WithSize(400, 360))
	h.SetLocale("en")
	h.Frame()

	closedTrigger, ok := h.AccessByRole(ui.RolePopUpButton, "Choices")
	if !ok || closedTrigger.Value != "Bogus Empty, Alpha" {
		t.Fatalf("closed trigger summary = %q, want %q", closedTrigger.Value, "Bogus Empty, Alpha")
	}

	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
	openTrigger, ok := h.AccessByRole(ui.RolePopUpButton, "Choices")
	if !ok || openTrigger.Value != "Blank Entry, Alpha" {
		t.Fatalf("open trigger summary = %q, want %q", openTrigger.Value, "Blank Entry, Alpha")
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Remove Blank Entry"); !ok {
		t.Fatal("open popup did not expose unavailable remove chip for empty ID")
	}
	pickerClickRole(t, h.Tester, ui.RoleButton, "Remove Blank Entry")
	if !slices.Equal(ids.Peek(), []string{"a"}) || changes != 1 {
		t.Fatalf("removing empty ID gave ids=%v changes=%d, want [a] 1", ids.Peek(), changes)
	}
}
