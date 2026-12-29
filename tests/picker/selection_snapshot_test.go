package picker_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestMultiSelectCallersPreserveHostSelectionSnapshot(t *testing.T) {
	choices := []picker.SelectOption{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
	}

	t.Run("combo_multi_toggle", func(t *testing.T) {
		saved := []string{"a", "b"}
		selected := ui.NewSignalFunc(saved, slices.Equal)
		watchCalls := 0
		var watchedPrev []string
		h := testkit.New(t, func() {
			ui.WatchFunc(selected.Get, func(next, prev []string) {
				watchCalls++
				watchedPrev = slices.Clone(prev)
			}, slices.Equal)
			ui.Column().Style(s.Width(280)).Children(func() {
				picker.MultiSelect(selected, choices, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{Label: prop.Str("Choices")},
				})
			})
		}, testkit.WithSize(360, 360))

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choices")
		h.Frame()
		pickerClickRole(t, h.Tester, ui.RoleListItem, "Alpha")
		h.Frame()
		if !slices.Equal(saved, []string{"a", "b"}) {
			t.Fatalf("host snapshot mutated after remove: got %q, want [a b]", saved)
		}
		if !slices.Equal(watchedPrev, []string{"a", "b"}) {
			t.Fatalf("WatchFunc received corrupted prev: got %q, want [a b]", watchedPrev)
		}
		pickerClickRole(t, h.Tester, ui.RoleListItem, "Gamma")
		h.Frame()
		if !slices.Equal(saved, []string{"a", "b"}) {
			t.Fatalf("host snapshot mutated after add: got %q, want [a b]", saved)
		}
		if !slices.Equal(selected.Peek(), []string{"b", "c"}) || watchCalls != 3 {
			t.Fatalf("selected=%q watchCalls=%d, want [b c] and 3 (initial + 2 edits)", selected.Peek(), watchCalls)
		}
	})

	t.Run("popup_search_multi_toggle", func(t *testing.T) {
		saved := []string{"a", "b"}
		selected := ui.NewSignalFunc(saved, slices.Equal)
		query := ui.NewSignal("")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				picker.MultiSelect(selected, choices, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{
						Label:       prop.Str("Choices"),
						Query:       query,
						PopupSearch: true,
					},
				})
			})
		}, testkit.WithSize(360, 360))

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Choices")
		h.Frame()
		pickerClickRole(t, h.Tester, ui.RoleListItem, "Alpha")
		h.Frame()
		if !slices.Equal(saved, []string{"a", "b"}) {
			t.Fatalf("host snapshot mutated after popup search remove: got %q", saved)
		}
		pickerClickRole(t, h.Tester, ui.RoleListItem, "Gamma")
		h.Frame()
		if !slices.Equal(saved, []string{"a", "b"}) {
			t.Fatalf("host snapshot mutated after popup search add: got %q", saved)
		}
		if !slices.Equal(selected.Peek(), []string{"b", "c"}) {
			t.Fatalf("selected=%q, want [b c]", selected.Peek())
		}
	})

	t.Run("multi_list_unavailable_chip_remove", func(t *testing.T) {
		saved := []string{"ghost", "a"}
		selected := ui.NewSignalFunc(saved, slices.Equal)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				picker.MultiSelect(selected, choices, picker.MultiSelectOptions{
					SelectOptions: picker.SelectOptions{Label: prop.Str("Choices")},
				})
			})
		}, testkit.WithSize(360, 360))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RoleComboBox, "Choices")
		h.Frame()
		pickerClickRole(t, h.Tester, ui.RoleButton, "Remove ghost")
		h.Frame()
		if !slices.Equal(saved, []string{"ghost", "a"}) {
			t.Fatalf("host snapshot mutated after unavailable chip remove: got %q", saved)
		}
		if !slices.Equal(selected.Peek(), []string{"a"}) {
			t.Fatalf("selected=%q, want [a]", selected.Peek())
		}
	})

	t.Run("tree_multi_chip_remove", func(t *testing.T) {
		nodes := []picker.TreeSelectNode{
			{ID: "a", Label: "Alpha", Selectable: true},
			{ID: "b", Label: "Beta", Selectable: true},
		}
		saved := []string{"a", "b"}
		selected := ui.NewSignalFunc(saved, slices.Equal)
		var state picker.TreeSelectState
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				picker.TreeMultiSelect(selected, &state, nodes, picker.TreeMultiSelectOptions{
					TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Scope")},
				})
			})
		}, testkit.WithSize(360, 360))
		h.SetLocale("en")
		h.Frame()

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Scope")
		h.Frame()
		pickerClickRole(t, h.Tester, ui.RoleButton, "Remove Alpha")
		h.Frame()
		if !slices.Equal(saved, []string{"a", "b"}) {
			t.Fatalf("host snapshot mutated after tree chip remove: got %q", saved)
		}
		if !slices.Equal(selected.Peek(), []string{"b"}) {
			t.Fatalf("selected=%q, want [b]", selected.Peek())
		}
	})

	t.Run("tree_popup_cascade_toggle", func(t *testing.T) {
		nodes := []picker.TreeSelectNode{
			{
				ID:    "grp",
				Label: "Group",
				Children: []picker.TreeSelectNode{
					{ID: "a", Label: "Alpha", Selectable: true},
					{ID: "b", Label: "Beta", Selectable: true},
				},
			},
			{ID: "c", Label: "Gamma", Selectable: true},
		}
		saved := []string{"a", "b", "c"}
		selected := ui.NewSignalFunc(saved, slices.Equal)
		var state picker.TreeSelectState
		state.SetExpanded("grp", true)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(280)).Children(func() {
				picker.TreeMultiSelect(selected, &state, nodes, picker.TreeMultiSelectOptions{
					TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Scope")},
					Cascade:           true,
				})
			})
		}, testkit.WithSize(360, 360))

		pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Scope")
		h.Frame()
		pickerClickRole(t, h.Tester, ui.RoleTreeItem, "Group")
		h.Frame()
		if !slices.Equal(saved, []string{"a", "b", "c"}) {
			t.Fatalf("host snapshot mutated after cascade remove: got %q", saved)
		}
		if !slices.Equal(selected.Peek(), []string{"c"}) {
			t.Fatalf("selected=%q, want [c]", selected.Peek())
		}
		pickerClickRole(t, h.Tester, ui.RoleTreeItem, "Group")
		h.Frame()
		if !slices.Equal(saved, []string{"a", "b", "c"}) {
			t.Fatalf("host snapshot mutated after cascade re-add: got %q", saved)
		}
		if !slices.Equal(selected.Peek(), []string{"c", "a", "b"}) {
			t.Fatalf("selected=%q, want [c a b]", selected.Peek())
		}
	})
}

func TestStaticTreeCascadeUsesMountedChildren(t *testing.T) {
	nodes := []picker.TreeSelectNode{{ID: "group", Label: "Group", Children: []picker.TreeSelectNode{{ID: "a", Label: "Alpha", Selectable: true}}}}
	selected := ui.NewSignalFunc([]string(nil), slices.Equal)
	var state picker.TreeSelectState
	state.SetExpanded("group", true)
	h := testkit.New(t, func() {
		picker.TreeMultiSelect(selected, &state, nodes, picker.TreeMultiSelectOptions{
			TreeSelectOptions: picker.TreeSelectOptions{Label: prop.Str("Scope")}, Cascade: true,
		})
	}, testkit.WithSize(360, 360))
	pickerClickRole(t, h.Tester, ui.RolePopUpButton, "Scope")
	h.Frame()
	h.MustAccessByRole(ui.RoleTreeItem, "Alpha")
	nodes[0].Children[0].ID = "other"
	pickerClickRole(t, h.Tester, ui.RoleTreeItem, "Group")
	if !slices.Equal(selected.Peek(), []string{"a"}) {
		t.Fatalf("cascade selected %q, want [a]", selected.Peek())
	}
}
