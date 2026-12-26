package gallery

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var descriptionsIDs = []string{"descriptions-basic", "descriptions-compact", "descriptions-bordered", "descriptions-flow", "descriptions-vertical", "descriptions-grouped", "descriptions-statistic"}
var descriptionsCodes = []string{"Descriptions-01", "Descriptions-02", "Descriptions-03", "Descriptions-05", "Descriptions-06", "Descriptions-07", "Statistic-01"}

const (
	basicDescriptionsWidth      = 176
	basicDescriptionsENWidth    = 344
	basicDescriptionsENLabel    = 144
	verticalDescriptionsENWidth = 620
	verticalDescriptionsENCol   = 140
	groupedDescriptionsWidth    = 560
)

func descriptionsIndex(id string) int      { return stringIndex(descriptionsIDs, id) }
func descCopy(language, key string) string { return galleryText(language, "descriptions"+key) }
func descriptionsUseWideLabels(language string) bool {
	_, resolved, _ := galleryCatalog.Message(language, "descriptionsName")
	return resolved == "en"
}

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
	case 0:
		if descriptionsUseWideLabels(language) {
			o.LabelWidth = basicDescriptionsENLabel
		}
	case 1:
		o.Compact, o.ValueEnd, o.Label, o.LabelWidth = true, true, prop.Str(t("Readings")), 128
		items = []descriptions.DescriptionItem{
			{ID: "time", Label: prop.Str(t("Elapsed")), Value: prop.Str("84 s")},
			{ID: "tokens", Label: prop.Str(t("Tokens")), Value: prop.Str("24,800 Token")},
			{ID: "speed", Label: prop.Str(t("Speed")), Value: prop.Str("≈ 42.2 Token/s")},
			{ID: "cache", Label: prop.Str(t("Cache")), Value: prop.Str("0 Token")},
			{ID: "cost", Label: prop.Str(t("Cost")), Value: prop.Str(t("Unknown"))},
		}
	case 2:
		o.Bordered, o.LabelWidth = true, 164
	case 3:
		o.MinColumnWidth = 240
		items = append(items, descriptions.DescriptionItem{ID: "version", Label: prop.Str(t("Version")), Value: prop.Str("v0.10.0")}, descriptions.DescriptionItem{ID: "updated", Label: prop.Str(t("Updated")), Value: prop.Str("2026-11-12 19:00")})
		items = append(items, descriptions.DescriptionItem{ID: "note", Label: prop.Str(t("Note")), Value: prop.Str(t("LongValue")), FullWidth: true})
	case 4:
		o.Vertical, o.MinColumnWidth = true, 100
		if descriptionsUseWideLabels(language) {
			o.MinColumnWidth = verticalDescriptionsENCol
		}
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
	ui.DynamicOn(c.Locale, func(locale string) {
		if index == 6 {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(410), style.Gap(theme.SpaceGroup)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceGroup), style.Align(style.Start)).Children(func() {
					descriptions.Statistic("24,800", descriptions.StatisticOptions{
						Label: prop.Str(descCopy(locale, "Requests")), Detail: prop.Str(descCopy(locale, "Window")),
						Color: theme.Color(func(tok *theme.Tokens) style.Color { return tok.Accent.Blue.Text }),
					}).Style(style.Grow(1))
					descriptions.Statistic("96.8%", descriptions.StatisticOptions{
						Label: prop.Str(descCopy(locale, "HitRate")), Detail: prop.Str(descCopy(locale, "HitCount")), ValueEnd: true,
					}).Style(style.Grow(1))
				})
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceGroup), style.Align(style.Start)).Children(func() {
					descriptions.Statistic("14.2×", descriptions.StatisticOptions{
						Label: prop.Str(usageCopy(locale, "Actual")), Detail: prop.Str("$412.00"), Compact: true, InlineLabel: true,
					}).Style(style.Grow(1))
					descriptions.Statistic("22.8×", descriptions.StatisticOptions{
						Label: prop.Str(usageCopy(locale, "Projected")), Detail: prop.Str("$661.20"), Compact: true, InlineLabel: true, ValueEnd: true,
					}).Style(style.Grow(1))
				})
			})
			return
		}
		maxWidth := float32(820)
		switch index {
		case 0:
			if descriptionsUseWideLabels(locale) {
				// The label column needs the full list width, but these short
				// values leave a column of white space on the trailing edge.
				// Spend only spare space on centering the visible text.
				maxWidth = basicDescriptionsENWidth + basicDescriptionsENLabel
			} else {
				maxWidth = basicDescriptionsWidth
			}
		case 1:
			maxWidth = 360
		case 4:
			maxWidth = 460
			if descriptionsUseWideLabels(locale) {
				maxWidth = verticalDescriptionsENWidth
			}
		case 5:
			maxWidth = groupedDescriptionsWidth
		}
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(maxWidth), style.Gap(24)).Children(func() {
			if index == 5 {
				tokens := theme.TokensOf()
				ui.Text(descCopy(locale, "Connection")).Style(paintutil.BodySize(tokens), style.FontWeight(600))
				status := descriptions.DescriptionItem{ID: "status", Label: prop.Str(galleryText(locale, "foundationGroupStatus")), Content: func() {
					ui.Row().Children(func() {
						tag.Tag(descCopy(locale, "Connected"), tag.Options{Tone: func() tag.Tone { return tag.Success }})
					})
				}}
				descriptions.Descriptions([]descriptions.DescriptionItem{status, {ID: "endpoint", Label: prop.Str(descCopy(locale, "Endpoint")), Value: prop.Str("local-worker")}}, descriptions.Options{Label: prop.Str(descCopy(locale, "Connection"))})
				ui.Text(descCopy(locale, "Environment")).Style(paintutil.BodySize(tokens), style.FontWeight(600))
			}
			items, opts := descriptionOptions(index, locale)
			list := descriptions.Descriptions(items, opts)
			if index == 0 && opts.LabelWidth > 0 {
				list.Style(style.MaxWidth(basicDescriptionsENWidth), style.AlignSelf(style.End))
			}
		})
	})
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
		Code: compiledExample(descriptionsCodes[index]),
	}
}

func descriptionsCatalogEntry(index int) CatalogEntry {
	page := 215 + index
	if index == 6 {
		page = 838
	}
	return CatalogEntry{Index: page, ID: descriptionsIDs[index], Name: descCopy("zh-Hans", fmt.Sprintf("Title%d", index)), ShortName: descCopy("zh-Hans", fmt.Sprintf("Title%d", index)), Purpose: descCopy("zh-Hans", fmt.Sprintf("Description%d", index)), NavigationGroup: "基础控件", NavigationModule: "描述列表", Category: "数据展示", Topic: "descriptions", Guide: "descriptions", sourceFile: "descriptions.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.descriptionsSections(index) },
	}
}
