package gallery

import (
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/picker"
)

var selectIDs = []string{"select", "select-search", "select-multiple", "select-grouped", "select-clear", "select-tags", "select-icons", "select-multiple-search", "select-tree", "select-tree-multiple", "select-tree-cascade"}

func selectIndex(id string) int { return slices.Index(selectIDs, id) }

type selectCodeKey struct {
	index                     int
	language                  string
	disabled, loading, failed bool
}

type selectDemo struct {
	Single, Query             *ui.Signal[string]
	Multiple                  *ui.Signal[[]string]
	Disabled, Loading, Failed *ui.Signal[bool]
	Tree                      picker.TreeSelectState
	code                      exampleCodeCache
}
type selectFamily struct {
	Forms, Previews [11]selectDemo
	Modules         [11]*selectDemo
}

func newSelectDemo(index int, preview bool) selectDemo {
	single, multiple := "claude", []string{"claude", "openai"}
	d := selectDemo{Query: ui.NewSignal(""), Disabled: ui.NewSignal(false), Loading: ui.NewSignal(false), Failed: ui.NewSignal(false)}
	switch {
	case index == 8:
		single = ""
	case index >= 9:
		multiple = []string{"guidelines", "research", "platform", "shared"}
		d.Tree.SetExpanded("resources", true)
		if preview {
			multiple = multiple[:2]
		} else {
			d.Tree.SetExpanded("design", true)
		}
	}
	d.Single = ui.NewSignal(single)
	d.Multiple = ui.NewSignalFunc(multiple, slices.Equal[[]string])
	return d
}

func newSelectFamily() selectFamily {
	var f selectFamily
	for i := range f.Forms {
		f.Forms[i] = newSelectDemo(i, false)
		f.Previews[i] = newSelectDemo(i, true)
	}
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

func pickerText(key string) func() string {
	c := ui.Current()
	return func() string { return galleryText(c.Locale(), key) }
}

func (d *selectDemo) failure(language string) string {
	if d.Failed.Get() {
		return galleryText(language, "selectFailure")
	}
	return ""
}

func selectSearchable(index int) bool { return index == 1 || index == 6 || index == 7 }
func selectClearable(index int) bool  { return index == 1 || index == 4 || index >= 5 }

func renderSelect(index int, d *selectDemo) {
	if index >= 9 {
		renderTreeMultiSelect(index, d)
		return
	}
	if index == 8 {
		renderTreeSelect(d)
		return
	}
	c := ui.Current()
	o := picker.SelectOptions{
		Label: pickerText("selectLabel"), Placeholder: pickerText("selectPlaceholder"),
		Loading:   d.Loading.Get,
		Error:     func() string { return d.failure(c.Locale()) },
		Clearable: selectClearable(index),
	}
	if selectSearchable(index) {
		o.Query = d.Query
	}
	choices := selectChoices(index)
	if index == 2 || index >= 5 {
		picker.MultiSelect(d.Multiple, choices, picker.MultiSelectOptions{SelectOptions: o, Removable: index == 5 || index == 6}).Disabled(d.Disabled.Get)
	} else {
		picker.Select(d.Single, choices, o).Disabled(d.Disabled.Get)
	}
}

func selectCode(index int, d *selectDemo, language string) string {
	key := selectCodeKey{index: index, language: language, disabled: d.Disabled.Get(), loading: d.Loading.Get(), failed: d.Failed.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.store(key, buildSelectCode(index, d, language))
}

func buildSelectCode(index int, d *selectDemo, language string) string {
	if index >= 9 {
		return treeMultiSelectCode(index, d, language)
	}
	if index == 8 {
		return treeSelectCode(d, language)
	}
	var b strings.Builder
	multi := index == 2 || index >= 5
	if multi {
		b.WriteString("selected := ui.NewSignalFunc([]string{\"claude\", \"openai\"}, nil)\n")
	} else {
		b.WriteString("selected := ui.NewSignal(\"claude\")\n")
	}
	if selectSearchable(index) {
		b.WriteString("query := ui.NewSignal(\"\")\n")
	}
	b.WriteString("choices := []picker.SelectOption{\n")
	for _, choice := range selectChoices(index) {
		fmt.Fprintf(&b, "    {ID: %q, Label: %q, Group: %q, Disabled: %t", choice.ID, choice.Label, choice.Group, choice.Disabled)
		if choice.Icon != nil {
			fmt.Fprintf(&b, ", Icon: %s", iconSource(choice.Icon))
		}
		b.WriteString("},\n")
	}
	b.WriteString("}\n")
	fmt.Fprintf(&b, "options := picker.SelectOptions{Label: prop.Str(%q), Placeholder: prop.Str(%q),\n    Loading: prop.Flag(%t), Error: prop.Str(%q), Clearable: %t,\n", galleryText(language, "selectLabel"), galleryText(language, "selectPlaceholder"), d.Loading.Get(), d.failure(language), selectClearable(index))
	if selectSearchable(index) {
		b.WriteString("    Query: query,\n")
	}
	b.WriteString("}\n")
	if multi {
		fmt.Fprintf(&b, "picker.MultiSelect(selected, choices, picker.MultiSelectOptions{\n    SelectOptions: options, Removable: %t,\n}).Disabled(%t)", index == 5 || index == 6, d.Disabled.Get())
	} else {
		fmt.Fprintf(&b, "picker.Select(selected, choices, options).Disabled(%t)", d.Disabled.Get())
	}
	return b.String()
}
func (s *State) selectDetail(index int) documentDetail {
	d := &s.Selects.Forms[index]
	if s.Browser.ModuleStageOnly {
		slot := &s.Selects.Modules[index]
		if *slot == nil {
			value := newSelectDemo(index, false)
			*slot = &value
		}
		d = *slot
	}
	var buildCode func() string
	if !s.Browser.ModuleStageOnly {
		buildCode = func() string { return selectCode(index, d, s.locale) }
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: galleryText(s.locale, "selectUsage"),
			Preview: func(_ float32) {
				ui.Column().Style(style.Width(style.Fill), style.MaxWidth(480), style.MinWidth(0)).Children(func() { renderSelect(index, d) })
			},
			Settings: func() {
				ui.Row().Style(style.Wrap(true), style.Gap(16), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{Label: pickerText("selectDisabled")})
					checkbox.Checkbox(d.Loading, checkbox.Options{Label: pickerText("selectLoading")})
					checkbox.Checkbox(d.Failed, checkbox.Options{Label: pickerText("selectFailed")})
				})
			},
		}},
		BuildCode: buildCode,
	}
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
	return CatalogEntry{Index: page, ID: id, Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "选择器", Category: "输入与选择", Topic: "picker", Guide: "picker", sourceFile: "picker.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.selectDetail(index), d.ContentWidth)
		}, sections: func(s *State) documentDetail { return s.selectDetail(index) }}
}
