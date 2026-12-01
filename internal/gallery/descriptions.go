package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var descriptionsIDs = []string{"descriptions-basic", "descriptions-compact", "descriptions-bordered", "descriptions-flow", "descriptions-vertical", "descriptions-grouped"}

const groupedDescriptionsWidth = 560

func descriptionsIndex(id string) int      { return slices.Index(descriptionsIDs, id) }
func descCopy(language, key string) string { return galleryText(language, "descriptions"+key) }

func descriptionOptions(index int, language string) descriptions.Options {
	t := func(key string) string { return descCopy(language, key) }
	o := descriptions.Options{Label: t("Profile"), Items: []descriptions.DescriptionItem{
		{ID: "name", Label: t("Name"), Value: "Editor"},
		{ID: "model", Label: t("Model"), Value: "Sol"},
		{ID: "mode", Label: t("Mode"), Value: "Build"},
		{ID: "region", Label: t("Region"), Value: "US West"},
	}}
	switch index {
	case 1:
		o.Compact, o.ValueEnd, o.Label = true, true, t("Readings")
		o.Items = []descriptions.DescriptionItem{
			{ID: "time", Label: t("Elapsed"), Value: "84.000 s"},
			{ID: "tokens", Label: t("Tokens"), Value: "24,800 Token"},
			{ID: "speed", Label: t("Speed"), Value: "≈ 42.200 Token/s"},
			{ID: "cache", Label: t("Cache"), Value: "0 Token"},
			{ID: "cost", Label: t("Cost"), Value: t("Unknown")},
		}
	case 2:
		o.Bordered = true
	case 3:
		o.MinColumnWidth = 240
		o.Items = append(o.Items, descriptions.DescriptionItem{ID: "version", Label: t("Version"), Value: "v0.10.0"}, descriptions.DescriptionItem{ID: "updated", Label: t("Updated"), Value: "2026-11-12 19:00"})
		o.Items = append(o.Items, descriptions.DescriptionItem{ID: "note", Label: t("Note"), Value: t("LongValue"), FullWidth: true})
	case 4:
		o.Vertical, o.MinColumnWidth = true, 100
	case 5:
		o.Label = t("Environment")
		o.Items = []descriptions.DescriptionItem{
			{ID: "platform", Label: t("Platform"), Value: "Linux · amd64"},
			{ID: "workspace", Label: t("Workspace"), Value: "/workspace/editor/examples/components/read-only-description-list"},
			{ID: "note", Label: t("Note"), Value: t("LongValue"), Detail: t("Supporting"), FullWidth: true},
		}
	}
	return o
}

func renderDescriptions(c *ui.Context, index int) {
	maxWidth := float32(820)
	switch index {
	case 0:
		maxWidth = 176
	case 4:
		maxWidth = 460
	case 5:
		maxWidth = groupedDescriptionsWidth
	}
	ui.Column(c).FillWidth().MinWidth(0).MaxWidth(maxWidth).Gap(24).Children(func() {
		if index == 5 {
			ui.Text(c, descCopy(c.Locale(), "Connection")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
			status := descriptions.DescriptionItem{ID: "status", Label: descCopy(c.Locale(), "Status"), Content: func() {
				ui.Row(c).Children(func() { tag.Tag(c, descCopy(c.Locale(), "Connected"), tag.Options{Tone: tag.TagSuccess}) })
			}}
			descriptions.Descriptions(c, descriptions.Options{Label: descCopy(c.Locale(), "Connection"), Items: []descriptions.DescriptionItem{status, {ID: "endpoint", Label: descCopy(c.Locale(), "Endpoint"), Value: "local-worker"}}})
			ui.Text(c, descCopy(c.Locale(), "Environment")).FontSize(theme.TokensOf(c).Typography.Body).FontWeight(600)
		}
		descriptions.Descriptions(c, descriptionOptions(index, c.Locale()))
	})
}

var descriptionsUsage = sync.OnceValue(func() map[string][6]string {
	result := make(map[string][6]string)
	for _, language := range galleryCatalog.Languages() {
		var sources [6]string
		for i := range sources {
			sources[i] = buildDescriptionsSource(i, language)
		}
		result[language] = sources
	}
	return result
})

func descriptionsSource(index int, language string) string {
	sources, ok := descriptionsUsage()[language]
	if !ok {
		sources = descriptionsUsage()["zh-Hans"]
	}
	return sources[index]
}

func buildDescriptionsSource(index int, language string) string {
	o := descriptionOptions(index, language)
	var b strings.Builder
	if index == 5 {
		fmt.Fprintf(&b, "ui.Column(c).FillWidth().MinWidth(0).MaxWidth(%d).AlignSelf(ui.Center).Gap(24).Children(func() {\n    ui.Text(c, %q).FontWeight(600)\n    descriptions.Descriptions(c, descriptions.Options{\n        Label: %q, Items: []descriptions.DescriptionItem{\n            {ID: \"status\", Label: %q, Content: func() {\n                ui.Row(c).Children(func() { tag.Tag(c, %q, tag.Options{Tone: tag.TagSuccess}) })\n            }},\n            {ID: \"endpoint\", Label: %q, Value: \"local-worker\"},\n        },\n    })\n    ui.Text(c, %q).FontWeight(600)\n", groupedDescriptionsWidth, descCopy(language, "Connection"), descCopy(language, "Connection"), descCopy(language, "Status"), descCopy(language, "Connected"), descCopy(language, "Endpoint"), descCopy(language, "Environment"))
	}
	fmt.Fprintf(&b, "descriptions.Descriptions(c, descriptions.Options{\n    Label: %q,\n", o.Label)
	if o.Compact {
		b.WriteString("    Compact: true, ValueEnd: true,\n")
	}
	if o.Bordered {
		b.WriteString("    Bordered: true,\n")
	}
	if o.Vertical {
		b.WriteString("    Vertical: true,\n")
	}
	if o.MinColumnWidth > 0 {
		fmt.Fprintf(&b, "    MinColumnWidth: %g,\n", o.MinColumnWidth)
	}
	b.WriteString("    Items: []descriptions.DescriptionItem{\n")
	for _, item := range o.Items {
		fmt.Fprintf(&b, "        {ID: %q, Label: %q, Value: %q", item.ID, item.Label, item.Value)
		if item.Detail != "" {
			fmt.Fprintf(&b, ", Detail: %q", item.Detail)
		}
		if item.FullWidth {
			b.WriteString(", FullWidth: true")
		}
		b.WriteString("},\n")
	}
	b.WriteString("    },\n})")
	if index == 5 {
		b.WriteString("\n})")
	}
	return b.String()
}

func (s *State) descriptionsSections(index int) []documentSection {
	return []documentSection{
		{ID: "usage", Title: descCopy(s.locale, "Usage"), Body: func(c *ui.Context, _ float32) {
			if !s.Browser.ModuleStageOnly {
				ui.Text(c, descCopy(c.Locale(), fmt.Sprintf("Description%d", index))).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.6).TextColor(c.Theme().TextMuted)
			}
			s.documentExample(c, documentExampleOptions{ID: descriptionsIDs[index], Label: descCopy(c.Locale(), "Usage"), Code: descriptionsSource(index, c.Locale()), Preview: func() { renderDescriptions(c, index) }})
		}},
		{ID: "contract", Title: descCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, descCopy(c.Locale(), "Contract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func descriptionsCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 215 + index, ID: descriptionsIDs[index], Name: descCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: descCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: descCopy("zh-Hans", fmt.Sprintf("Description%d", index)), NavigationGroup: "基础控件", NavigationModule: "描述列表", Category: "数据展示", Topic: "descriptions", sourceFile: "descriptions.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.descriptionsSections(index) },
		render: func(s *State, c *ui.Context, size demoSize) {
			for _, section := range s.descriptionsSections(index) {
				c.Key(section.ID)
				ui.Column(c).FillWidth().Gap(14).Children(func() { ui.Text(c, section.Title).FontWeight(600); section.Body(c, size.ContentWidth) })
			}
		},
	}
}
