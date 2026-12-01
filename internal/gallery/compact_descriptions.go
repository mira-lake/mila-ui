package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/descriptions"
)

const compactDescriptionsID = "descriptions-compact-bordered"

type compactDescriptionsCodeKey struct {
	language         string
	narrow, longText bool
}

type compactDescriptionsDemo struct {
	Narrow, LongText bool
	code             exampleCodeCache[compactDescriptionsCodeKey]
}

type compactDescriptionsFamily struct {
	Form, Preview compactDescriptionsDemo
}

func compactDescriptionsOptions(d *compactDescriptionsDemo, language string) descriptions.Options {
	// Keep the original bordered example's data and column treatment, so the
	// denser form is directly comparable without adding another visual system.
	o := descriptionOptions(2, language)
	o.Compact = true
	o.Label = galleryText(language, "compactBorderedDescriptionsLabel")
	for i, key := range []string{"Name", "Model", "Mode", "Region"} {
		o.Items[i].Label = galleryText(language, "compactBorderedDescriptions"+key)
	}
	if d.LongText {
		o.Items = append(o.Items, descriptions.DescriptionItem{ID: "note", Label: galleryText(language, "compactBorderedDescriptionsNote"), Value: galleryText(language, "compactBorderedDescriptionsLongValue")})
	}
	return o
}

func compactDescriptionsWidth(d *compactDescriptionsDemo) float32 {
	if d.Narrow {
		return 280
	}
	return 520
}

func renderCompactDescriptions(c *ui.Context, d *compactDescriptionsDemo) {
	ui.Column(c).FillWidth().MaxWidth(compactDescriptionsWidth(d)).MinWidth(0).Children(func() {
		descriptions.Descriptions(c, compactDescriptionsOptions(d, c.Locale()))
	})
}

func compactDescriptionsSource(d *compactDescriptionsDemo, language string) string {
	key := compactDescriptionsCodeKey{language, d.Narrow, d.LongText}
	return d.code.get(key, func() string {
		o := compactDescriptionsOptions(d, language)
		var source strings.Builder
		fmt.Fprintf(&source, "ui.Column(c).FillWidth().MaxWidth(%g).MinWidth(0).Children(func() {\n    descriptions.Descriptions(c, descriptions.Options{\n        Label: %q, Compact: true, Bordered: true,\n        Items: []descriptions.DescriptionItem{\n", compactDescriptionsWidth(d), o.Label)
		for _, item := range o.Items {
			fmt.Fprintf(&source, "            {ID: %q, Label: %q, Value: %q},\n", item.ID, item.Label, item.Value)
		}
		source.WriteString("        },\n    })\n})")
		return source.String()
	})
}

func (s *State) compactDescriptionsSections() documentDetail {
	d := &s.CompactDescriptions.Form
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: descCopy(s.locale, "Usage"),
			Preview: func(c *ui.Context, _ float32) {
				renderCompactDescriptions(c, d)
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: metadataText(c.Locale(), "Narrow")})
					checkbox.Checkbox(c, &d.LongText, checkbox.Options{Label: metadataText(c.Locale(), "LongText")})
				})
			},
		}},
		Code: compactDescriptionsSource(d, s.locale),
	}
}

func compactDescriptionsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 544, ID: compactDescriptionsID,
		Name: galleryText("zh-Hans", "compactBorderedDescriptionsTitle"), ShortName: galleryText("zh-Hans", "compactBorderedDescriptionsTitle"),
		Purpose: galleryText("zh-Hans", "compactBorderedDescriptionsPurpose"), NavigationGroup: "基础控件", NavigationModule: "描述列表", Category: "数据展示", Topic: "descriptions", Guide: "descriptions", sourceFile: "compact_descriptions.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.compactDescriptionsSections() },
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.compactDescriptionsSections(), size.ContentWidth)
		},
	}
}
