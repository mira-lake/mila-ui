package pickerexamples

import (
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Select11 demonstrates a single-value hierarchical tree select where branch nodes disclose and only selectable nodes confirm.
//
//mila:example Select-11
func Select11(model *Model) {
	// Retain model.Tree (picker.TreeSelectState) and initialize model.Selected ("") on the owning model.
	nodes := []picker.TreeSelectNode{
		{ID: "resources", Label: "Resources", Children: []picker.TreeSelectNode{
			{ID: "design", Label: "Design", Children: []picker.TreeSelectNode{
				{ID: "guidelines", Label: "Guidelines for accessible interfaces and shared interaction patterns", Selectable: true},
				{ID: "research", Label: "Research", Selectable: true},
			}},
			{ID: "engineering", Label: "Engineering", Children: []picker.TreeSelectNode{
				{ID: "platform", Label: "Platform", Selectable: true},
				{ID: "archive", Label: "Archive (unavailable)", Selectable: true, Disabled: true},
			}},
		}},
		{ID: "shared", Label: "Shared collection", Selectable: true},
	}
	// Category labels disclose; only selectable nodes confirm.
	picker.TreeSelect(model.Selected, &model.Tree, nodes, picker.TreeSelectOptions{
		Label:       prop.Str("Resource"),
		Placeholder: prop.Str("Choose a resource"),
		Clearable:   true,
	})
}

// Select12 demonstrates a multi-value hierarchical tree select with independent node selection.
//
//mila:example Select-12
func Select12(model *Model) {
	// Retain model.Tree (picker.TreeSelectState), expand initial branches with
	// model.Tree.SetExpanded("resources", true) / model.Tree.SetExpanded("design", true),
	// and initialize model.Multiple on the owning model.
	nodes := []picker.TreeSelectNode{
		{ID: "resources", Label: "Resources", Children: []picker.TreeSelectNode{
			{ID: "design", Label: "Design", Children: []picker.TreeSelectNode{
				{ID: "guidelines", Label: "Guidelines for accessible interfaces and shared interaction patterns", Selectable: true},
				{ID: "research", Label: "Research", Selectable: true},
			}},
			{ID: "engineering", Label: "Engineering", Children: []picker.TreeSelectNode{
				{ID: "platform", Label: "Platform", Selectable: true},
				{ID: "archive", Label: "Archive (unavailable)", Selectable: true, Disabled: true},
			}},
		}},
		{ID: "shared", Label: "Shared collection", Selectable: true},
	}
	picker.TreeMultiSelect(model.Multiple, &model.Tree, nodes, picker.TreeMultiSelectOptions{
		TreeSelectOptions: picker.TreeSelectOptions{
			Label:       prop.Str("Resource"),
			Placeholder: prop.Str("Choose a resource"),
			Clearable:   true,
		},
		Cascade: false,
	})
}

// Select13 demonstrates a multi-value hierarchical tree select with cascading branch selection.
//
//mila:example Select-13
func Select13(model *Model) {
	// Retain model.Tree (picker.TreeSelectState), expand initial branches with
	// model.Tree.SetExpanded("resources", true) / model.Tree.SetExpanded("design", true),
	// and initialize model.Multiple on the owning model.
	// Cascade returns enabled selectable leaf IDs.
	nodes := []picker.TreeSelectNode{
		{ID: "resources", Label: "Resources", Children: []picker.TreeSelectNode{
			{ID: "design", Label: "Design", Children: []picker.TreeSelectNode{
				{ID: "guidelines", Label: "Guidelines for accessible interfaces and shared interaction patterns", Selectable: true},
				{ID: "research", Label: "Research", Selectable: true},
			}},
			{ID: "engineering", Label: "Engineering", Children: []picker.TreeSelectNode{
				{ID: "platform", Label: "Platform", Selectable: true},
				{ID: "archive", Label: "Archive (unavailable)", Selectable: true, Disabled: true},
			}},
		}},
		{ID: "shared", Label: "Shared collection", Selectable: true},
	}
	picker.TreeMultiSelect(model.Multiple, &model.Tree, nodes, picker.TreeMultiSelectOptions{
		TreeSelectOptions: picker.TreeSelectOptions{
			Label:       prop.Str("Resource"),
			Placeholder: prop.Str("Choose a resource"),
			Clearable:   true,
		},
		Cascade: true,
	})
}
