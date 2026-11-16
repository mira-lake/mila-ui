package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var selectIDs = []string{"select", "select-search", "select-multiple", "select-grouped", "select-clear", "select-tags", "select-icons", "select-multiple-search", "select-tree", "select-tree-multiple", "select-tree-cascade"}

func selectIndex(id string) int { return slices.Index(selectIDs, id) }

type selectCodeKey struct {
	index                     int
	language                  string
	disabled, loading, failed bool
}

type selectDemo struct {
	Single, Query             string
	Multiple                  []string
	Disabled, Loading, Failed bool
	Tree                      picker.TreeSelectState
	code                      exampleCodeCache[selectCodeKey]
}
type selectFamily struct {
	Forms, Previews  [11]selectDemo
	TreeModule       selectDemo
	TreeMultiModules [2]selectDemo
}

func newSelectFamily() selectFamily {
	var f selectFamily
	for i := range f.Forms {
		f.Forms[i] = selectDemo{Single: "claude", Multiple: []string{"claude", "openai"}}
		f.Previews[i] = selectDemo{Single: "claude", Multiple: []string{"claude", "openai"}}
	}
	for i := 9; i < 11; i++ {
		f.Forms[i].Multiple = []string{"guidelines", "research", "platform", "shared"}
		f.Previews[i].Multiple = []string{"guidelines", "research"}
		f.Forms[i].Tree.SetExpanded("resources", true)
		f.Forms[i].Tree.SetExpanded("design", true)
		f.Previews[i].Tree.SetExpanded("resources", true)
	}
	for i := range f.TreeMultiModules {
		d := &f.TreeMultiModules[i]
		d.Multiple = []string{"guidelines", "research", "platform", "shared"}
		d.Tree.SetExpanded("resources", true)
		d.Tree.SetExpanded("design", true)
	}
	f.Forms[8].Single = ""
	f.Previews[8].Single = ""
	return f
}
func selectChoices(index int) []picker.SelectOption {
	choices := []picker.SelectOption{{ID: "claude", Label: "Claude", Group: "Hosted"}, {ID: "openai", Label: "OpenAI", Group: "Hosted"}, {ID: "kimi", Label: "Kimi", Group: "Hosted"}, {ID: "qwen", Label: "Qwen", Group: "Local"}, {ID: "locked", Label: "Unavailable", Group: "Local", Disabled: true}}
	if index != 3 {
		for i := range choices {
			choices[i].Group = ""
		}
	}
	if index == 6 {
		choices[0].Icon = brands.Claude()
		choices[1].Icon = brands.OpenAI()
		choices[2].Icon = brands.Kimi()
		choices[3].Icon = brands.Qwen()
	}
	return choices
}
func selectDemoOptions(index int, d *selectDemo, language string) picker.SelectOptions {
	o := picker.SelectOptions{Label: galleryText(language, "selectLabel"), Placeholder: galleryText(language, "selectPlaceholder"), Disabled: d.Disabled, Loading: d.Loading, Clearable: index == 1 || index == 4 || index >= 5}
	if index == 1 || index == 6 || index == 7 {
		o.Query = &d.Query
	}
	if d.Failed {
		o.Error = galleryText(language, "selectFailure")
	}
	return o
}
func renderSelect(c *ui.Context, index int, d *selectDemo) {
	if index >= 9 {
		renderTreeMultiSelect(c, index, d)
		return
	}
	if index == 8 {
		renderTreeSelect(c, d)
		return
	}
	o := selectDemoOptions(index, d, c.Locale())
	choices := selectChoices(index)
	if index == 2 || index >= 5 {
		picker.MultiSelect(c, &d.Multiple, choices, picker.MultiSelectOptions{SelectOptions: o, Removable: index == 5 || index == 6})
	} else {
		picker.Select(c, &d.Single, choices, o)
	}
}
func selectCode(index int, d *selectDemo, language string) string {
	key := selectCodeKey{index: index, language: language, disabled: d.Disabled, loading: d.Loading, failed: d.Failed}
	return d.code.get(key, func() string { return buildSelectCode(index, d, language) })
}

func buildSelectCode(index int, d *selectDemo, language string) string {
	if index >= 9 {
		return treeMultiSelectCode(index, d, language)
	}
	if index == 8 {
		return treeSelectCode(d, language)
	}
	o := selectDemoOptions(index, d, language)
	var b strings.Builder
	b.WriteString("// Retain model.Single, model.Multiple and model.Query outside the view.\nc.Key(\"provider-filter\")\nchoices := []picker.SelectOption{\n")
	for _, choice := range selectChoices(index) {
		fmt.Fprintf(&b, "    {ID: %q, Label: %q, Group: %q, Disabled: %t", choice.ID, choice.Label, choice.Group, choice.Disabled)
		if choice.Icon != nil {
			icon := map[string]string{"claude": "Claude", "openai": "OpenAI", "kimi": "Kimi", "qwen": "Qwen"}[choice.ID]
			fmt.Fprintf(&b, ", Icon: brands.%s()", icon)
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	fmt.Fprintf(&b, "options := picker.SelectOptions{Label: %q, Placeholder: %q,\n    Disabled: %t, Loading: %t, Error: %q, Clearable: %t,\n", o.Label, o.Placeholder, o.Disabled, o.Loading, o.Error, o.Clearable)
	if o.Query != nil {
		b.WriteString("    Query: &model.Query,\n")
	}
	b.WriteString("}\n")
	if index == 2 || index >= 5 {
		fmt.Fprintf(&b, "picker.MultiSelect(c, &model.Multiple, choices, picker.MultiSelectOptions{\n    SelectOptions: options, Removable: %t,\n})", index == 5 || index == 6)
	} else {
		b.WriteString("picker.Select(c, &model.Single, choices, options)")
	}
	return b.String()
}
func (s *State) selectSections(index int) []documentSection {
	d := &s.Selects.Forms[index]
	if s.Browser.ModuleStageOnly {
		if index == 8 {
			d = &s.Selects.TreeModule
		} else if index >= 9 {
			d = &s.Selects.TreeMultiModules[index-9]
		}
	}
	contractTitle := "selectContractTitle"
	if index >= 8 {
		contractTitle = "treeSelectContractTitle"
	}
	return []documentSection{{ID: "usage", Title: galleryText(s.locale, "selectUsage"), Body: func(c *ui.Context, width float32) {
		s.documentExample(c, documentExampleOptions{ID: "usage", Label: galleryText(c.Locale(), "selectUsage"), Code: selectCode(index, d, c.Locale()), Preview: func() {
			ui.Column(c).FillWidth().MaxWidth(480).MinWidth(0).Children(func() { renderSelect(c, index, d) })
		}, Settings: func() {
			ui.Row(c).Wrap().Gap(16).AlignItems(ui.Center).Children(func() {
				checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "selectDisabled")})
				checkbox.Checkbox(c, &d.Loading, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "selectLoading")})
				checkbox.Checkbox(c, &d.Failed, checkbox.CheckboxOptions{Label: galleryText(c.Locale(), "selectFailed")})
			})
		}})
	}}, {ID: "contract", Title: galleryText(s.locale, contractTitle), Body: func(c *ui.Context, width float32) {
		key := "selectContract"
		if index >= 8 {
			key = "treeSelectContract"
		}
		if index >= 9 {
			key = "treeMultiContract"
		}
		ui.Text(c, galleryText(c.Locale(), key)).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}
func selectCatalogEntry(index int, id string) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(id, "-", "_")
	page := 131 + index
	if index == 8 {
		page = 424
	}
	if index >= 9 {
		page = 425 + index - 9
	}
	return CatalogEntry{Index: page, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "选择器", Category: "输入与选择", Doc: "docs/components/picker.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.selectSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
					section.Body(c, d.ContentWidth)
				})
			}
		}, sections: func(s *State) []documentSection { return s.selectSections(index) }}
}
