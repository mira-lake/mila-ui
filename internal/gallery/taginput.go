package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/taginput"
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
func tagInputSuggestions(locale string) []string {
	return []string{
		tagInputCopy(locale, "SugDesignSystem"),
		tagInputCopy(locale, "SugDesignReview"),
		tagInputCopy(locale, "SugProductDesign"),
		"accessibility",
		"release",
		"web",
		"customer-facing-accessibility-review",
		tagInputCopy(locale, "SugInteractionSpec"),
		tagInputCopy(locale, "SugIconAssets"),
		tagInputCopy(locale, "SugContentStrategy"),
		tagInputCopy(locale, "SugBrandGuide"),
		tagInputCopy(locale, "SugUserResearch"),
		tagInputCopy(locale, "SugReleasePlanning"),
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
			directory = tagInputSuggestions(c.Locale())
			help = tagInputCopy(c.Locale(), "SuggestionsHelp")
		}
		taginput.Input(c, &d.State, &d.Values, taginput.Options{Suggestions: directory, Label: tagInputCopy(c.Locale(), "Label"), Placeholder: tagInputCopy(c.Locale(), "Placeholder"), Description: help, Comma: true, Disabled: d.Disabled, ReadOnly: d.ReadOnly, ReduceMotion: d.Reduced})
	})
}
func (s *State) tagInputSections(suggestions bool) documentDetail {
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
	if suggestions {
		title = tagInputCopy(s.locale, "SuggestionsTitle")
	}
	code := fmt.Sprintf(`// Keep draftState and tags on the window model.
c.Key("project-tags")
taginput.Input(c, &draftState, &tags, taginput.Options{
    Label: "Project tags", Placeholder: "Add a tag…", Comma: true,
    Description: "Enter or comma to add. Backspace twice to remove.",
    Disabled: %t, ReadOnly: %t, ReduceMotion: %t,
})`, d.Disabled, d.ReadOnly, d.Reduced)
	if suggestions {
		code = strings.Replace(code, `Label: "Project tags", Placeholder: "Add a tag…", Comma: true,`, `Label: "Project tags", Placeholder: "Add a tag…",
    Suggestions: []string{"design-system", "design-review", "release"},`, 1)
		code = strings.Replace(code, "Enter or comma to add. Backspace twice to remove.", "Choose a tag or Create. Escape closes suggestions.", 1)
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:      "usage",
			Title:   title,
			Preview: func(c *ui.Context, _ float32) { renderTagInputMode(c, d, suggestions) },
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Disabled, checkbox.Options{Label: tagInputCopy(c.Locale(), "Disabled")})
					checkbox.Checkbox(c, &d.ReadOnly, checkbox.Options{Label: tagInputCopy(c.Locale(), "ReadOnly")})
					checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: tagInputCopy(c.Locale(), "Narrow")})
					checkbox.Checkbox(c, &d.Reduced, checkbox.Options{Label: tagInputCopy(c.Locale(), "Reduced")})
				})
				button.ActionGroup(c).Children(func() {
					locale := c.Locale()
					button.Button(c, tagInputCopy(locale, "Replace"), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() {
						d.Values = []string{"design", tagInputCopy(locale, "ReplaceRelease"), "accessibility"}
						d.State.Draft = ""
						d.Seeded = true
					})
					button.Button(c, tagInputCopy(locale, "Clear"), button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}).OnClick(func() { d.Values = nil; d.State.Draft = ""; d.Seeded = true })
				})
			},
		}},
		Code: code,
	}
}
func tagInputCatalogEntry() CatalogEntry       { return tagInputEntry(false) }
func tagSuggestionsCatalogEntry() CatalogEntry { return tagInputEntry(true) }
func tagInputEntry(suggestions bool) CatalogEntry {
	entry := CatalogEntry{Index: 459, ID: "tag-input", Name: tagInputCopy("zh-Hans", "Title"), ShortName: tagInputCopy("zh-Hans", "Title"), Purpose: tagInputCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "输入框", Category: "输入与选择", Topic: "tag-input", Guide: "tag-input", sourceFile: "taginput.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.tagInputSections(suggestions) }, render: func(s *State, c *ui.Context, d demoSize) {
		s.renderDocumentDetail(c, s.tagInputSections(suggestions), d.ContentWidth)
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
