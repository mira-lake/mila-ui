package picker_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func TestPopupSearchDeferredConfirmValidatesLiveCatalog(t *testing.T) {
	for _, action := range []string{"click", "enter"} {
		for _, mutation := range []string{"swap", "delete", "disable"} {
			t.Run(action+"/"+mutation, func(t *testing.T) {
				choices := []picker.SelectOption{
					{ID: "alpha", Label: "Alpha"},
					{ID: "beta", Label: "Beta"},
				}
				selected, query, changes := "", "", 0
				tt := ui.NewTester(func(c *ui.Context) {
					picker.Select(c, &selected, choices, picker.SelectOptions{
						Label:       "Choice",
						Query:       &query,
						PopupSearch: true,
						OnChange:    func() { changes++ },
					})
				}, 360, 320)

				pickerClickRole(t, tt, ui.RolePopUpButton, "Choice")
				row, ok := tt.AccessByRole(ui.RoleOption, "Alpha")
				if !ok {
					t.Fatal("missing Alpha option row")
				}
				x, y := row.Bounds.X+row.Bounds.W/2, row.Bounds.Y+row.Bounds.H/2

				mutate := func() {
					switch mutation {
					case "swap":
						// Swap elements in the same backing array before the callback executes.
						choices[0], choices[1] = choices[1], choices[0]
					case "delete":
						// Replace element in place so "alpha" no longer exists.
						choices[0] = picker.SelectOption{ID: "gamma", Label: "Gamma"}
					case "disable":
						choices[0].Disabled = true
					}
				}

				if action == "click" {
					tt.Press(x, y)
					mutate()
					tt.Release(x, y)
				} else {
					mutate()
					tt.Key(0, ui.KeyEnter)
				}

				switch mutation {
				case "swap":
					if selected != "alpha" || changes != 1 {
						t.Fatalf("swap confirmed wrong option: selected=%q changes=%d, want alpha 1", selected, changes)
					}
				case "delete", "disable":
					if selected != "" || changes != 0 {
						t.Fatalf("%s mutated selection: selected=%q changes=%d, want empty 0", mutation, selected, changes)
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
			selected, changes := "", 0
			tt := ui.NewTester(func(c *ui.Context) {
				picker.TreeSelect(c, &selected, &state, nodes, picker.TreeSelectOptions{
					Label:    "Tree",
					OnChange: func() { changes++ },
				})
			}, 320, 420)

			pickerClickRole(t, tt, ui.RolePopUpButton, "Tree")

			if mutation == "disable-arrow" {
				cat, ok := tt.AccessByRole(ui.RoleTreeItem, "Category")
				if !ok {
					t.Fatal("missing Category row")
				}
				ax, ay := cat.Bounds.X+20, cat.Bounds.Y+cat.Bounds.H/2
				tt.Press(ax, ay)
				nodes[0].Disabled = true
				tt.Release(ax, ay)
				if state.Expanded("group") {
					t.Fatal("disabled branch expanded on stale arrow release")
				}
				return
			}

			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Alpha")
			if !ok {
				t.Fatal("missing Alpha row")
			}
			x, y := row.Bounds.X+row.Bounds.W-16, row.Bounds.Y+row.Bounds.H/2
			tt.Press(x, y)
			switch mutation {
			case "swap":
				nodes[0].Children[0], nodes[0].Children[1] = nodes[0].Children[1], nodes[0].Children[0]
			case "delete":
				nodes[0].Children[0] = picker.TreeSelectNode{ID: "c", Label: "Gamma", Selectable: true}
			case "disable":
				nodes[0].Children[0].Disabled = true
			}
			tt.Release(x, y)

			if mutation == "swap" {
				if selected != "a" || changes != 1 {
					t.Fatalf("swap confirmed wrong node: selected=%q changes=%d, want a 1", selected, changes)
				}
			} else {
				if selected != "" || changes != 0 {
					t.Fatalf("%s mutated selection: selected=%q changes=%d, want empty 0", mutation, selected, changes)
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
			var ids []string
			changes := 0
			tt := ui.NewTester(func(c *ui.Context) {
				picker.TreeMultiSelect(c, &ids, &state, nodes, picker.TreeMultiSelectOptions{
					TreeSelectOptions: picker.TreeSelectOptions{
						Label:    "Tree",
						OnChange: func() { changes++ },
					},
					Cascade: true,
				})
			}, 320, 420)

			pickerClickRole(t, tt, ui.RolePopUpButton, "Tree")
			row, ok := tt.AccessByRole(ui.RoleTreeItem, "Alpha")
			if !ok {
				t.Fatal("missing Alpha row")
			}
			x, y := row.Bounds.X+row.Bounds.W-16, row.Bounds.Y+row.Bounds.H/2
			tt.Press(x, y)
			switch mutation {
			case "swap":
				nodes[0].Children[0], nodes[0].Children[1] = nodes[0].Children[1], nodes[0].Children[0]
			case "delete":
				nodes[0].Children[0] = picker.TreeSelectNode{ID: "c", Label: "Gamma", Selectable: true}
			case "disable":
				nodes[0].Children[0].Disabled = true
			}
			tt.Release(x, y)

			if mutation == "swap" {
				if !slices.Equal(ids, []string{"a"}) || changes != 1 {
					t.Fatalf("swap toggled wrong node: ids=%v changes=%d, want [a] 1", ids, changes)
				}
			} else {
				if len(ids) != 0 || changes != 0 {
					t.Fatalf("%s mutated selection: ids=%v changes=%d, want [] 0", mutation, ids, changes)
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
	var state picker.TreeSelectState
	selected := ""
	tt := ui.NewTester(func(c *ui.Context) {
		picker.TreeSelect(c, &selected, &state, chain, picker.TreeSelectOptions{Label: "Deep"})
	}, 280, 120)
	tt.Frame()
	emptyImg := bytes.Clone(tt.Image().Pix)

	selected = "leaf"
	tt.Frame()
	trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Deep")
	if !ok || trigger.Value != "Deep Item" {
		t.Fatalf("closed deep chain label = %+v, want Deep Item", trigger)
	}
	withIconImg := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(emptyImg, withIconImg) {
		t.Fatal("closed deep chain did not render label and icon")
	}
	// Verify icon actually rendered by clearing Icon on leaf and checking pixels change.
	cur := &chain[0]
	for len(cur.Children) > 0 {
		cur = &cur.Children[0]
	}
	cur.Icon = nil
	tt.Frame()
	if bytes.Equal(withIconImg, tt.Image().Pix) {
		t.Fatal("closed deep chain did not render leaf icon")
	}
}

func TestPopupSearchOpenEmptyIDSelectionUsesAddressableCatalog(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "", Label: "Bogus Empty"},
		{ID: "a", Label: "Alpha"},
	}
	ids := []string{"", "a"}
	query := ""
	changes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		picker.MultiSelect(c, &ids, choices, picker.MultiSelectOptions{
			SelectOptions: picker.SelectOptions{
				Label:         "Choices",
				Query:         &query,
				PopupSearch:   true,
				MissingLabels: map[string]string{"": "Blank Entry"},
				OnChange:      func() { changes++ },
			},
		})
	}, 400, 360)
	tt.SetLocale("en")
	tt.Frame()

	// Closed state preserves baseline raw-catalog lookup.
	closedTrigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Choices")
	if !ok || closedTrigger.Value != "Bogus Empty, Alpha" {
		t.Fatalf("closed trigger summary = %q, want %q", closedTrigger.Value, "Bogus Empty, Alpha")
	}

	// Open state feeds the addressable unique catalog (without empty-ID rows) to
	// both summary and unavailable removal chips.
	pickerClickRole(t, tt, ui.RolePopUpButton, "Choices")
	openTrigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Choices")
	if !ok || openTrigger.Value != "Blank Entry, Alpha" {
		t.Fatalf("open trigger summary = %q, want %q", openTrigger.Value, "Blank Entry, Alpha")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove Blank Entry"); !ok {
		t.Fatal("open popup did not expose unavailable remove chip for empty ID")
	}
	pickerClickRole(t, tt, ui.RoleButton, "Remove Blank Entry")
	if !slices.Equal(ids, []string{"a"}) || changes != 1 {
		t.Fatalf("removing empty ID gave ids=%v changes=%d, want [a] 1", ids, changes)
	}
}
