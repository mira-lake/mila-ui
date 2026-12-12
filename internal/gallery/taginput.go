package gallery

import (
	"fmt"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/taginput"
)

type tagInputDemo struct {
	State                               taginput.State
	Values                              *ui.Signal[[]string]
	Disabled, ReadOnly, Narrow, Reduced *ui.Signal[bool]
}
type tagInputFamily struct{ Form, Module, Preview, SuggestionsForm, SuggestionsModule, SuggestionsPreview tagInputDemo }

func tagInputCopy(language, key string) string { return galleryText(language, "tagInput"+key) }
func (d *tagInputDemo) seed() {
	if d.Values == nil {
		d.Values = ui.NewSignalFunc([]string{"release", "web"}, slices.Equal[[]string])
		d.Disabled = ui.NewSignal(false)
		d.ReadOnly = ui.NewSignal(false)
		d.Narrow = ui.NewSignal(false)
		d.Reduced = ui.NewSignal(false)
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
func renderTagInput(d *tagInputDemo) { renderTagInputMode(d, false) }
func renderTagInputMode(d *tagInputDemo, suggestions bool) {
	c := ui.Current()
	d.seed()
	opts := taginput.Options{
		LabelFunc:       pickerText("tagInputLabel"),
		PlaceholderFunc: pickerText("tagInputPlaceholder"),
		DescriptionFunc: pickerText("tagInputHelp"),
		Comma:           true, DisabledFunc: d.Disabled.Get, ReadOnlyFunc: d.ReadOnly.Get, ReduceMotionFunc: d.Reduced.Get,
	}
	if suggestions {
		opts.SuggestionsFunc = func() []string { return tagInputSuggestions(c.Locale()) }
		opts.DescriptionFunc = pickerText("tagInputSuggestionsHelp")
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(func() float32 {
		if d.Narrow.Get() {
			return 240
		}
		return 460
	})).Children(func() {
		taginput.Input(&d.State, d.Values, opts)
	})
}

func (d *tagInputDemo) source(suggestions bool) string {
	help := "Enter or comma to add. Backspace twice to remove."
	directory := ""
	if suggestions {
		help = "Choose a tag or Create. Escape closes suggestions."
		directory = "\n    Suggestions: []string{\"design-system\", \"design-review\", \"release\"},"
	}
	width := 460
	if d.Narrow.Get() {
		width = 240
	}
	return fmt.Sprintf(`var draftState taginput.State
tags := ui.NewSignalFunc([]string{"release", "web"}, nil)
taginput.Input(&draftState, tags, taginput.Options{
    Label: "Project tags", Placeholder: "Add a tag…", Comma: true,%s
    Description: %q,
    Disabled: %t, ReadOnly: %t, ReduceMotion: %t,
}).Style(style.MaxWidth(%d))`, directory, help, d.Disabled.Get(), d.ReadOnly.Get(), d.Reduced.Get(), width)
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
	d.seed()
	return documentDetail{
		Stages: []documentStage{{
			ID: "usage", Title: title,
			Preview: func(_ float32) { renderTagInputMode(d, suggestions) },
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Disabled, checkbox.Options{LabelFunc: pickerText("tagInputDisabled")})
					checkbox.Checkbox(d.ReadOnly, checkbox.Options{LabelFunc: pickerText("tagInputReadOnly")})
					checkbox.Checkbox(d.Narrow, checkbox.Options{LabelFunc: pickerText("tagInputNarrow")})
					checkbox.Checkbox(d.Reduced, checkbox.Options{LabelFunc: pickerText("tagInputReduced")})
				})
				button.ActionGroup().Children(func() {
					opts := button.Options{Style: button.Style{Size: button.Small, Variant: button.Quiet}}
					button.Button(pickerText("tagInputReplace"), opts).OnClick(func() {
						d.Values.Set([]string{"design", tagInputCopy(c.Locale(), "ReplaceRelease"), "accessibility"})
						d.State.EnsureDraft().Set("")
					})
					button.Button(pickerText("tagInputClear"), opts).OnClick(func() {
						d.Values.Set(nil)
						d.State.EnsureDraft().Set("")
					})
				})
			},
		}},
		BuildCode: func() string { return d.source(suggestions) },
	}
}

func tagInputCatalogEntry() CatalogEntry       { return tagInputEntry(false) }
func tagSuggestionsCatalogEntry() CatalogEntry { return tagInputEntry(true) }
func tagInputEntry(suggestions bool) CatalogEntry {
	entry := CatalogEntry{Index: 459, ID: "tag-input", Name: tagInputCopy("zh-Hans", "Title"), ShortName: tagInputCopy("zh-Hans", "Title"), Purpose: tagInputCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "输入框", Category: "输入与选择", Topic: "tag-input", Guide: "tag-input", sourceFile: "taginput.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame, sections: func(s *State) documentDetail { return s.tagInputSections(suggestions) }, render: func(s *State, d demoSize) {
		s.renderDocumentDetail(s.tagInputSections(suggestions), d.ContentWidth)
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
