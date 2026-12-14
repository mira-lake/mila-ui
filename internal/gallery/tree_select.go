package gallery

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
)

func treeSelectChoices(language string) []picker.TreeSelectNode {
	text := func(key string) string { return galleryText(language, key) }
	return []picker.TreeSelectNode{
		{ID: "resources", Label: text("treeSelectResources"), Children: []picker.TreeSelectNode{
			{ID: "design", Label: text("treeSelectDesign"), Children: []picker.TreeSelectNode{
				{ID: "guidelines", Label: text("treeSelectGuidelines"), Selectable: true},
				{ID: "research", Label: text("treeSelectResearch"), Selectable: true},
			}},
			{ID: "engineering", Label: text("treeSelectEngineering"), Children: []picker.TreeSelectNode{
				{ID: "platform", Label: text("treeSelectPlatform"), Selectable: true},
				{ID: "archive", Label: text("treeSelectArchive"), Selectable: true, Disabled: true},
			}},
		}},
		{ID: "shared", Label: text("treeSelectShared"), Selectable: true},
	}
}
func treeSelectOptions(d *selectDemo) picker.TreeSelectOptions {
	c := ui.Current()
	return picker.TreeSelectOptions{
		Label: pickerText("treeSelectLabel"), Placeholder: pickerText("treeSelectPlaceholder"), Clearable: true,
		Loading: d.Loading.Get,
		Error:   func() string { return d.failure(c.Locale()) },
	}
}

func renderTreeSelect(d *selectDemo) {
	c := ui.Current()
	picker.TreeSelect(d.Single, &d.Tree, func() []picker.TreeSelectNode { return treeSelectChoices(c.Locale()) }, treeSelectOptions(d)).Disabled(d.Disabled.Get)
}

func renderTreeMultiSelect(index int, d *selectDemo) {
	c := ui.Current()
	picker.TreeMultiSelect(d.Multiple, &d.Tree, func() []picker.TreeSelectNode { return treeSelectChoices(c.Locale()) }, picker.TreeMultiSelectOptions{
		TreeSelectOptions: treeSelectOptions(d), Cascade: index == 10,
	}).Disabled(d.Disabled.Get)
}

func treeSelectSource(d *selectDemo, language string) string {
	nodes := treeSelectChoices(language)
	return fmt.Sprintf(`var tree picker.TreeSelectState
nodes := []picker.TreeSelectNode{
    {ID: "resources", Label: %q, Children: []picker.TreeSelectNode{
        {ID: "design", Label: %q, Children: []picker.TreeSelectNode{
            {ID: "guidelines", Label: %q, Selectable: true},
            {ID: "research", Label: %q, Selectable: true},
        }},
        {ID: "engineering", Label: %q, Children: []picker.TreeSelectNode{
            {ID: "platform", Label: %q, Selectable: true},
            {ID: "archive", Label: %q, Selectable: true, Disabled: true},
        }},
    }},
    {ID: "shared", Label: %q, Selectable: true},
}
options := picker.TreeSelectOptions{
    Label: prop.Str(%q), Placeholder: prop.Str(%q), Clearable: true,
    Loading: prop.Flag(%t), Error: prop.Str(%q),
}
`, nodes[0].Label, nodes[0].Children[0].Label, nodes[0].Children[0].Children[0].Label, nodes[0].Children[0].Children[1].Label, nodes[0].Children[1].Label, nodes[0].Children[1].Children[0].Label, nodes[0].Children[1].Children[1].Label, nodes[1].Label, galleryText(language, "treeSelectLabel"), galleryText(language, "treeSelectPlaceholder"), d.Loading.Get(), d.failure(language))
}

func treeSelectCode(d *selectDemo, language string) string {
	return treeSelectSource(d, language) + fmt.Sprintf(`// Category labels disclose. Only selectable nodes confirm.
selected := ui.NewSignal("")
picker.TreeSelect(selected, &tree, nodes, options).Disabled(%t)`, d.Disabled.Get())
}

func treeMultiSelectCode(index int, d *selectDemo, language string) string {
	return treeSelectSource(d, language) + fmt.Sprintf(`// Cascade returns enabled selectable leaf IDs.
selected := ui.NewSignalFunc([]string{"guidelines", "research", "platform", "shared"}, nil)
tree.SetExpanded("resources", true)
tree.SetExpanded("design", true)
picker.TreeMultiSelect(selected, &tree, nodes, picker.TreeMultiSelectOptions{
    TreeSelectOptions: options, Cascade: %t,
}).Disabled(%t)`, index == 10, d.Disabled.Get())
}
