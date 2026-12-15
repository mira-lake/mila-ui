package gallery

import (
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
