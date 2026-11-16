package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/taginput"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type tagInputDemo struct {
	State                               taginput.State
	Values                              []string
	Seeded                              bool
	Disabled, ReadOnly, Narrow, Reduced bool
}
type tagInputFamily struct{ Form, Module, Preview, SuggestionsForm, SuggestionsModule, SuggestionsPreview tagInputDemo }

func tagInputCopy(language, key string) string { return galleryText(language, "tagInput"+key) }
func (d *tagInputDemo) seed() {
	if !d.Seeded {
		d.Values = []string{"release", "web"}
		d.Seeded = true
	}
}
func renderTagInput(c *ui.Context, d *tagInputDemo) { renderTagInputMode(c, d, false) }
func renderTagInputMode(c *ui.Context, d *tagInputDemo, suggestions bool) {
	d.seed()
	col := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(460)
	if d.Narrow {
		col.MaxWidth(240)
	}
	col.Children(func() {
		c.Key("tags")
		var directory []string
		help := tagInputCopy(c.Locale(), "Help")
		if suggestions {
			directory = []string{"设计系统", "设计评审", "产品设计", "accessibility", "release", "web", "customer-facing-accessibility-review", "交互规范", "图标资源", "内容策略", "品牌指南", "用户研究", "版本规划"}
			help = tagInputCopy(c.Locale(), "SuggestionsHelp")
		}
		taginput.Input(c, &d.State, &d.Values, taginput.Options{Suggestions: directory, Label: tagInputCopy(c.Locale(), "Label"), Placeholder: tagInputCopy(c.Locale(), "Placeholder"), Description: help, Comma: true, Disabled: d.Disabled, ReadOnly: d.ReadOnly, ReduceMotion: d.Reduced})
	})
}
func (s *State) tagInputSections(suggestions bool) []documentSection {
	d := &s.TagInputs.Form
	if suggestions {
		d = &s.TagInputs.SuggestionsForm
	}
	if s.Browser.ModuleStageOnly {
		d = &s.TagInputs.Module
		if suggestions {
			d = &s.TagInputs.SuggestionsModule
		}
	}
	title := tagInputCopy(s.locale, "Title")
	id := "tag-input"
	if suggestions {
		title = tagInputCopy(s.locale, "SuggestionsTitle")
		id = "tag-input-suggestions"
	}
	return []documentSection{{ID: "usage", Title: title, Body: func(c *ui.Context, _ float32) {
		s.documentExample(c, documentExampleOptions{ID: id, Label: title, Code: func() string {
			code := fmt.Sprintf(`// Keep draftState and tags on the window model.
c.Key("project-tags")
taginput.Input(c, &draftState, &tags, taginput.Options{
    Label: "Project tags", Placeholder: "Add a tag…", Comma: true,
    Description: "Enter or comma to add. Backspace twice to remove.",
    Disabled: %t, ReadOnly: %t, ReduceMotion: %t,
})`, d.Disabled, d.ReadOnly, d.Reduced)
			if suggestions {
				code = strings.Replace(code, `Label: "Project tags", Placeholder: "Add a tag…", Comma: true,`, `Label: "Project tags", Placeholder: "Add a tag…",
    Suggestions: []string{"设计系统", "设计评审", "release"},`, 1)
				code = strings.Replace(code, "Enter or comma to add. Backspace twice to remove.", "Choose a tag or Create. Escape closes suggestions.", 1)
			}
			return code
		}(), Preview: func() { renderTagInputMode(c, d, suggestions) }, Settings: func() {
			ui.Row(c).Wrap().Gap(16).Children(func() {
				checkbox.Checkbox(c, &d.Disabled, checkbox.CheckboxOptions{Label: tagInputCopy(c.Locale(), "Disabled")})
				checkbox.Checkbox(c, &d.ReadOnly, checkbox.CheckboxOptions{Label: tagInputCopy(c.Locale(), "ReadOnly")})
				checkbox.Checkbox(c, &d.Narrow, checkbox.CheckboxOptions{Label: tagInputCopy(c.Locale(), "Narrow")})
				checkbox.Checkbox(c, &d.Reduced, checkbox.CheckboxOptions{Label: tagInputCopy(c.Locale(), "Reduced")})
			})
			button.ActionGroup(c).Children(func() {
				button.Button(c, tagInputCopy(c.Locale(), "Replace"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
					d.Values = []string{"design", "本周发布", "accessibility"}
					d.State.Draft = ""
					d.Seeded = true
				})
				button.Button(c, tagInputCopy(c.Locale(), "Clear"), button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}}).OnClick(func() { d.Values = nil; d.State.Draft = ""; d.Seeded = true })
			})
		}})
	}}}
}
func tagInputCatalogEntry() CatalogEntry       { return tagInputEntry(false) }
func tagSuggestionsCatalogEntry() CatalogEntry { return tagInputEntry(true) }
func tagInputEntry(suggestions bool) CatalogEntry {
	entry := CatalogEntry{Index: 459, ID: "tag-input", Name: tagInputCopy("zh-Hans", "Title"), ShortName: tagInputCopy("zh-Hans", "Title"), Purpose: tagInputCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "输入框", Category: "输入与选择", Doc: "docs/components/tag-input.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) []documentSection { return s.tagInputSections(suggestions) }, render: func(s *State, c *ui.Context, d demoSize) {
		for _, section := range s.tagInputSections(suggestions) {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(14).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, d.ContentWidth)
			})
		}
	}}

	if suggestions {
		entry.Index = 461
		entry.ID = "tag-input-suggestions"
		entry.Name = tagInputCopy("zh-Hans", "SuggestionsTitle")
		entry.ShortName = entry.Name
		entry.Purpose = tagInputCopy("zh-Hans", "SuggestionsPurpose")
	}
	return entry
}
