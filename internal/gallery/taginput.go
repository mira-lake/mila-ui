package gallery

import (
	"fmt"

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
type tagInputFamily struct{ Form, Module, Preview tagInputDemo }

func tagInputCopy(language, key string) string { return galleryText(language, "tagInput"+key) }
func (d *tagInputDemo) seed() {
	if !d.Seeded {
		d.Values = []string{"release", "web"}
		d.Seeded = true
	}
}
func renderTagInput(c *ui.Context, d *tagInputDemo) {
	d.seed()
	col := ui.Column(c).FillWidth().MinWidth(0).MaxWidth(460)
	if d.Narrow {
		col.MaxWidth(240)
	}
	col.Children(func() {
		c.Key("tags")
		taginput.Input(c, &d.State, &d.Values, taginput.Options{Label: tagInputCopy(c.Locale(), "Label"), Placeholder: tagInputCopy(c.Locale(), "Placeholder"), Description: tagInputCopy(c.Locale(), "Help"), Comma: true, Disabled: d.Disabled, ReadOnly: d.ReadOnly, ReduceMotion: d.Reduced})
	})
}
func (s *State) tagInputSections() []documentSection {
	d := &s.TagInputs.Form
	if s.Browser.ModuleStageOnly {
		d = &s.TagInputs.Module
	}
	return []documentSection{{ID: "usage", Title: tagInputCopy(s.locale, "Title"), Body: func(c *ui.Context, _ float32) {
		s.documentExample(c, documentExampleOptions{ID: "tag-input", Label: tagInputCopy(c.Locale(), "Title"), Code: fmt.Sprintf(`// Keep draftState and tags on the window model.
c.Key("project-tags")
taginput.Input(c, &draftState, &tags, taginput.Options{
    Label: "Project tags", Placeholder: "Add a tag…", Comma: true,
    Description: "Enter or comma to add. Backspace twice to remove.",
    Disabled: %t, ReadOnly: %t, ReduceMotion: %t,
})`, d.Disabled, d.ReadOnly, d.Reduced), Preview: func() { renderTagInput(c, d) }, Settings: func() {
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
func tagInputCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 459, ID: "tag-input", Name: tagInputCopy("zh-Hans", "Title"), ShortName: tagInputCopy("zh-Hans", "Title"), Purpose: tagInputCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "输入框", Category: "输入与选择", Doc: "docs/components/tag-input.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) []documentSection { return s.tagInputSections() }, render: func(s *State, c *ui.Context, d demoSize) {
		for _, section := range s.tagInputSections() {
			c.Key(section.ID)
			ui.Column(c).FillWidth().Gap(14).Children(func() {
				ui.Text(c, section.Title).FontSize(theme.FontSection).FontWeight(600)
				section.Body(c, d.ContentWidth)
			})
		}
	}}
}
