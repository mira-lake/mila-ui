package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const compactDescriptionsID = "descriptions-compact-bordered"

type compactDescriptionsCodeKey struct {
	language         string
	narrow, longText bool
}

type compactDescriptionsDemo struct {
	Narrow, LongText *ui.Signal[bool]
	code             exampleCodeCache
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
		return 280
	}
	return 520
}

func renderCompactDescriptions(d *compactDescriptionsDemo) {
	d.init()
	c := ui.Current()
	items := readers.MemoFunc(func() []descriptions.DescriptionItem {
		list, _ := compactDescriptionsOptions(d, c.Locale())
		return list
	}, nil)
	ui.Column().Style(style.Width(style.Fill), style.MaxWidth(func() float32 { return compactDescriptionsWidth(d) }), style.MinWidth(0)).Children(func() {
		descriptions.Descriptions(items.Get, descriptions.Options{
			Label:    func() string { return galleryText(c.Locale(), "compactBorderedDescriptionsLabel") },
			Compact:  true,
			Bordered: true,
		})
	})
}

func compactDescriptionsSource(d *compactDescriptionsDemo, language string) string {
	d.init()
	key := compactDescriptionsCodeKey{language, d.Narrow.Get(), d.LongText.Get()}
	if d.code.matches(key) {
		return d.code.text
	}
	return d.code.build(key, func() string {
		items, o := compactDescriptionsOptions(d, language)
		var source strings.Builder
		fmt.Fprintf(&source, "ui.Column().Style(style.Width(style.Fill), style.MaxWidth(%g), style.MinWidth(0)).Children(func() {\n    descriptions.Descriptions([]descriptions.DescriptionItem{\n", compactDescriptionsWidth(d))
		for _, item := range items {
			fmt.Fprintf(&source, "        {ID: %q, Label: prop.Str(%q), Value: prop.Str(%q)},\n", item.ID, prop.ReadText(item.Label), prop.ReadText(item.Value))
		}
		fmt.Fprintf(&source, "    }, descriptions.Options{\n        Label: prop.Str(%q), Compact: true, Bordered: true,\n    })\n})", prop.ReadText(o.Label))
		return source.String()
	})
}

func (s *State) compactDescriptionsSections() documentDetail {
	d := &s.CompactDescriptions.Form
	if s.Browser.ModuleStageOnly {
		d = &s.CompactDescriptions.Module
	}
	d.init()
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: descCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderCompactDescriptions(d)
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(16)).Children(func() {
					checkbox.Checkbox(d.Narrow, checkbox.Options{Label: func() string { return metadataText(c.Locale(), "Narrow") }})
					checkbox.Checkbox(d.LongText, checkbox.Options{Label: func() string { return metadataText(c.Locale(), "LongText") }})
				})
			},
		}},
		BuildCode: func() string { return compactDescriptionsSource(d, s.locale) },
	}
}

func compactDescriptionsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 544, ID: compactDescriptionsID,
		Name: galleryText("zh-Hans", "compactBorderedDescriptionsTitle"), ShortName: galleryText("zh-Hans", "compactBorderedDescriptionsTitle"),
		Purpose: galleryText("zh-Hans", "compactBorderedDescriptionsPurpose"), NavigationGroup: "基础控件", NavigationModule: "描述列表", Category: "数据展示", Topic: "descriptions", Guide: "descriptions", sourceFile: "compact_descriptions.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.compactDescriptionsSections() },
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.compactDescriptionsSections(), size.ContentWidth)
		},
	}
}
