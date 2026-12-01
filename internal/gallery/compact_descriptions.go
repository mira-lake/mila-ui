package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/theme"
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

func (s *State) compactDescriptionsSections() []documentSection {
	d := &s.CompactDescriptions.Form
	return []documentSection{
		{ID: "usage", Title: descCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			s.documentExample(c, documentExampleOptions{ID: compactDescriptionsID, Label: descCopy(c.Locale(), "Usage"), Code: compactDescriptionsSource(d, c.Locale()), Preview: func() {
				renderCompactDescriptions(c, d)
			}, Settings: func() {
				ui.Row(c).Wrap().Gap(16).Children(func() {
					checkbox.Checkbox(c, &d.Narrow, checkbox.Options{Label: metadataText(c.Locale(), "Narrow")})
					checkbox.Checkbox(c, &d.LongText, checkbox.Options{Label: metadataText(c.Locale(), "LongText")})
				})
			}})
		}},
		{ID: "contract", Title: descCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, galleryText(c.Locale(), "compactBorderedDescriptionsContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func compactDescriptionsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 544, ID: compactDescriptionsID,
		Name: galleryText("zh-Hans", "compactBorderedDescriptionsTitle"), ShortName: galleryText("zh-Hans", "compactBorderedDescriptionsTitle"),
		Purpose: galleryText("zh-Hans", "compactBorderedDescriptionsPurpose"), NavigationGroup: "基础控件", NavigationModule: "描述列表", Category: "数据展示", Topic: "descriptions", sourceFile: "compact_descriptions.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.compactDescriptionsSections() },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.compactDescriptionsSections() {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() {
					ui.Text(c, section.Title).FontWeight(600)
					section.Body(c, size.ContentWidth)
				})
			}
		},
	}
}
