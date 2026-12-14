package gallery

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var descriptionsIDs = []string{"descriptions-basic", "descriptions-compact", "descriptions-bordered", "descriptions-flow", "descriptions-vertical", "descriptions-grouped"}

const groupedDescriptionsWidth = 560

func descriptionsIndex(id string) int      { return slices.Index(descriptionsIDs, id) }
func descCopy(language, key string) string { return galleryText(language, "descriptions"+key) }

func descriptionOptions(index int, language string) ([]descriptions.DescriptionItem, descriptions.Options) {
	t := func(key string) string { return descCopy(language, key) }
	items := []descriptions.DescriptionItem{
		{ID: "name", Label: prop.Str(t("Name")), Value: prop.Str("Editor")},
		{ID: "model", Label: prop.Str(t("Model")), Value: prop.Str("Sol")},
		{ID: "mode", Label: prop.Str(t("Mode")), Value: prop.Str("Build")},
		{ID: "region", Label: prop.Str(t("Region")), Value: prop.Str("US West")},
	}
	o := descriptions.Options{Label: prop.Str(t("Profile"))}
	switch index {
	case 1:
		o.Compact, o.ValueEnd, o.Label = true, true, prop.Str(t("Readings"))
		items = []descriptions.DescriptionItem{
			{ID: "time", Label: prop.Str(t("Elapsed")), Value: prop.Str("84 s")},
			{ID: "tokens", Label: prop.Str(t("Tokens")), Value: prop.Str("24,800 Token")},
			{ID: "speed", Label: prop.Str(t("Speed")), Value: prop.Str("≈ 42.2 Token/s")},
			{ID: "cache", Label: prop.Str(t("Cache")), Value: prop.Str("0 Token")},
			{ID: "cost", Label: prop.Str(t("Cost")), Value: prop.Str(t("Unknown"))},
		}
	case 2:
		o.Bordered = true
	case 3:
		o.MinColumnWidth = 240
		items = append(items, descriptions.DescriptionItem{ID: "version", Label: prop.Str(t("Version")), Value: prop.Str("v0.10.0")}, descriptions.DescriptionItem{ID: "updated", Label: prop.Str(t("Updated")), Value: prop.Str("2026-11-12 19:00")})
		items = append(items, descriptions.DescriptionItem{ID: "note", Label: prop.Str(t("Note")), Value: prop.Str(t("LongValue")), FullWidth: true})
	case 4:
		o.Vertical, o.MinColumnWidth = true, 100
	case 5:
		o.Label = prop.Str(t("Environment"))
		items = []descriptions.DescriptionItem{
			{ID: "platform", Label: prop.Str(t("Platform")), Value: prop.Str("Linux · amd64")},
			{ID: "workspace", Label: prop.Str(t("Workspace")), Value: prop.Str("/workspace/editor/examples/components/read-only-description-list")},
			{ID: "note", Label: prop.Str(t("Note")), Value: prop.Str(t("LongValue")), Detail: prop.Str(t("Supporting")), FullWidth: true},
		}
	}
	return items, o
}

func renderDescriptions(index int) {
	c := ui.Current()
	maxWidth := float32(820)
	switch index {
	case 0:
		maxWidth = 176
	case 1:
		maxWidth = 360
	case 4:
		maxWidth = 460
	case 5:
		maxWidth = groupedDescriptionsWidth
	}
	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(maxWidth), style.Gap(24)).Children(func() {
		if index == 5 {
			tokens := theme.TokensOf()
			ui.Text(descCopy(c.Locale(), "Connection")).Style(paintutil.BodySize(tokens), style.FontWeight(600))
			status := descriptions.DescriptionItem{ID: "status", Label: func() string { return descCopy(c.Locale(), "Status") }, Content: func() {
				ui.Row().Children(func() {
					tag.Tag(descCopy(c.Locale(), "Connected"), tag.Options{Tone: func() tag.Tone { return tag.TagSuccess }})
				})
			}}
			descriptions.Descriptions([]descriptions.DescriptionItem{status, {ID: "endpoint", Label: func() string { return descCopy(c.Locale(), "Endpoint") }, Value: prop.Str("local-worker")}}, descriptions.Options{Label: func() string { return descCopy(c.Locale(), "Connection") }})
			ui.Text(descCopy(c.Locale(), "Environment")).Style(paintutil.BodySize(tokens), style.FontWeight(600))
		}
		items, opts := descriptionOptions(index, c.Locale())
		descriptions.Descriptions(items, opts)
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
	items, o := descriptionOptions(index, language)
	var b strings.Builder
	if index == 5 {
		fmt.Fprintf(&b, "ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(%d), style.AlignSelf(style.Center), style.Gap(24)).Children(func() {\n    ui.Text(%q).Style(style.FontWeight(600))\n    descriptions.Descriptions([]descriptions.DescriptionItem{\n        {ID: \"status\", Label: prop.Str(%q), Content: func() {\n            ui.Row().Children(func() { tag.Tag(%q, tag.Options{Tone: func() tag.Tone { return tag.TagSuccess }}) })\n        }},\n        {ID: \"endpoint\", Label: prop.Str(%q), Value: prop.Str(\"local-worker\")},\n    }, descriptions.Options{Label: prop.Str(%q)})\n    ui.Text(%q).Style(style.FontWeight(600))\n", groupedDescriptionsWidth, descCopy(language, "Connection"), descCopy(language, "Status"), descCopy(language, "Connected"), descCopy(language, "Endpoint"), descCopy(language, "Connection"), descCopy(language, "Environment"))
	}
	b.WriteString("descriptions.Descriptions([]descriptions.DescriptionItem{\n")
	for _, item := range items {
		fmt.Fprintf(&b, "    {ID: %q, Label: prop.Str(%q), Value: prop.Str(%q)", item.ID, prop.ReadText(item.Label), prop.ReadText(item.Value))
		if detail := prop.ReadText(item.Detail); detail != "" {
			fmt.Fprintf(&b, ", Detail: prop.Str(%q)", detail)
		}
		if item.FullWidth {
			b.WriteString(", FullWidth: true")
		}
		b.WriteString("},\n")
	}
	fmt.Fprintf(&b, "}, descriptions.Options{\n    Label: prop.Str(%q),\n", prop.ReadText(o.Label))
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
	b.WriteString("})")
	if index == 5 {
		b.WriteString("\n})")
	}
	return b.String()
}

func (s *State) descriptionsSections(index int) documentDetail {
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: descCopy(s.locale, "Usage"),
			Preview: func(_ float32) {
				renderDescriptions(index)
			},
		}},
		Code: descriptionsSource(index, s.locale),
	}
}

func descriptionsCatalogEntry(index int) CatalogEntry {
	return CatalogEntry{Index: 215 + index, ID: descriptionsIDs[index], Name: descCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: descCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: descCopy("zh-Hans", fmt.Sprintf("Description%d", index)), NavigationGroup: "基础控件", NavigationModule: "描述列表", Category: "数据展示", Topic: "descriptions", Guide: "descriptions", sourceFile: "descriptions.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.descriptionsSections(index) },
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.descriptionsSections(index), size.ContentWidth)
		},
	}
}
