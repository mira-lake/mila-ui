package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const compactDescriptionsID = "descriptions-compact-bordered"

type compactDescriptionsDemo struct {
	Narrow, LongText *ui.Signal[bool]
}

type compactDescriptionsFamily struct {
	Form, Module, Preview compactDescriptionsDemo
}

func (d *compactDescriptionsDemo) init() {
	if d.Narrow == nil {
		d.Narrow = ui.NewSignal(false)
		d.LongText = ui.NewSignal(false)
	}
}

func compactDescriptionsOptions(d *compactDescriptionsDemo, language string) ([]descriptions.DescriptionItem, descriptions.Options) {
	d.init()
	// Keep the original bordered example's data and column treatment, so the
	// denser form is directly comparable without adding another visual system.
	items, o := descriptionOptions(2, language)
	o.Compact = true
	o.Label = prop.Str(galleryText(language, "compactBorderedDescriptionsLabel"))
	for i, key := range []string{"Name", "Model", "Mode", "Region"} {
		items[i].Label = prop.Str(galleryText(language, "compactBorderedDescriptions"+key))
	}
	if d.LongText.Get() {
		items = append(items, descriptions.DescriptionItem{ID: "note", Label: prop.Str(galleryText(language, "compactBorderedDescriptionsNote")), Value: prop.Str(galleryText(language, "compactBorderedDescriptionsLongValue"))})
	}
	return items, o
}

func compactDescriptionsWidth(d *compactDescriptionsDemo) float32 {
	if d.Narrow.Get() {
		return descriptionsNarrowWidth
	}
	return 520
}

func renderCompactDescriptions(d *compactDescriptionsDemo) {
	d.init()
	c := ui.Current()
	var curItems []descriptions.DescriptionItem
	itemsVer := memoVersion(func() bool {
		list, _ := compactDescriptionsOptions(d, c.Locale())
		curItems = list
		return true
	})
	getItems := func() []descriptions.DescriptionItem { itemsVer.Get(); return curItems }
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(func() float32 { return compactDescriptionsWidth(d) }), style.MinWidth(0)).Children(func() {
		descriptions.Descriptions(getItems, descriptions.Options{
			Label:    func() string { return galleryText(c.Locale(), "compactBorderedDescriptionsLabel") },
			Compact:  true,
			Bordered: true,
		})
	})
}

func (s *State) compactDescriptionsSections() documentDetail {
	d := &s.CompactDescriptions.Form
	if s.Browser.ModuleStageOnly {
		d = &s.CompactDescriptions.Module
	}
	d.init()
	showControls := !s.Browser.ModuleStageOnly
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: descCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				if !showControls {
					renderCompactDescriptions(d)
					return
				}
				c := ui.Current()
				ui.Column().Style(
					style.Width(style.Fill),
					style.MaxWidth(520),
					style.MinWidth(0),
					style.MinHeight(180),
					style.Gap(16),
					style.Align(style.Center),
					style.Justify(style.Start),
				).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(16)).Children(func() {
						checkbox.Checkbox(d.Narrow, checkbox.Options{Label: func() string { return metadataNarrowLabel(c.Locale(), descriptionsNarrowWidth) }})
						checkbox.Checkbox(d.LongText, checkbox.Options{Label: func() string { return metadataText(c.Locale(), "LongText") }})
					})
					renderCompactDescriptions(d)
				})
			},
		}},
		Code: compiledExample("Descriptions-04"),
	}
}

func compactDescriptionsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 544, ID: compactDescriptionsID,
		Name: galleryText("zh-Hans", "compactBorderedDescriptionsTitle"), ShortName: galleryText("zh-Hans", "compactBorderedDescriptionsTitle"),
		Purpose: galleryText("zh-Hans", "compactBorderedDescriptionsPurpose"), NavigationGroup: "基础控件", NavigationModule: "描述列表", Category: "数据展示", Topic: "descriptions", Guide: "descriptions", sourceFile: "compact_descriptions.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.compactDescriptionsSections() },
	}
}
