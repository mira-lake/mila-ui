package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/picker"
	"strings"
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
func treeSelectOptions(d *selectDemo, language string) picker.TreeSelectOptions {
	o := picker.TreeSelectOptions{Label: galleryText(language, "treeSelectLabel"), Placeholder: galleryText(language, "treeSelectPlaceholder"), Clearable: true, Disabled: d.Disabled, Loading: d.Loading}
	if d.Failed {
		o.Error = galleryText(language, "selectFailure")
	}
	return o
}
func renderTreeSelect(c *ui.Context, d *selectDemo) {
	picker.TreeSelect(c, &d.Single, &d.Tree, treeSelectChoices(c.Locale()), treeSelectOptions(d, c.Locale()))
}
func treeSelectCode(d *selectDemo, language string) string {
	o := treeSelectOptions(d, language)
	nodes := treeSelectChoices(language)
	return fmt.Sprintf(`// Retain model.SelectedID and model.Tree (picker.TreeSelectState) outside the view.
// Only explicitly Selectable nodes confirm; category labels disclose.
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
c.Key("resource")
picker.TreeSelect(c, &model.SelectedID, &model.Tree, nodes, picker.TreeSelectOptions{
    Label: %q, Placeholder: %q, Clearable: true,
    Disabled: %t, Loading: %t, Error: %q,
})`, nodes[0].Label, nodes[0].Children[0].Label, nodes[0].Children[0].Children[0].Label, nodes[0].Children[0].Children[1].Label, nodes[0].Children[1].Label, nodes[0].Children[1].Children[0].Label, nodes[0].Children[1].Children[1].Label, nodes[1].Label, o.Label, o.Placeholder, o.Disabled, o.Loading, o.Error)
}

func renderTreeMultiSelect(c *ui.Context, index int, d *selectDemo) {
	picker.TreeMultiSelect(c, &d.Multiple, &d.Tree, treeSelectChoices(c.Locale()), picker.TreeMultiSelectOptions{
		TreeSelectOptions: treeSelectOptions(d, c.Locale()), Cascade: index == 10,
	})
}
func treeMultiSelectCode(index int, d *selectDemo, language string) string {
	code := treeSelectCode(d, language)
	code = strings.Replace(code, "model.SelectedID and model.Tree", "model.SelectedIDs ([]string) and model.Tree", 1)
	code = strings.Replace(code, "// Only explicitly Selectable nodes confirm; category labels disclose.", "// Arrows disclose; checks toggle. Cascade returns enabled selectable leaf IDs.", 1)
	start := strings.Index(code, "picker.TreeSelect(c,")
	return code[:start] + fmt.Sprintf(`picker.TreeMultiSelect(c, &model.SelectedIDs, &model.Tree, nodes, picker.TreeMultiSelectOptions{
    TreeSelectOptions: picker.TreeSelectOptions{Label: %q, Clearable: true, Disabled: %t, Loading: %t, Error: %q},
    Cascade: %t,
})`, treeSelectOptions(d, language).Label, d.Disabled, d.Loading, treeSelectOptions(d, language).Error, index == 10)
}
