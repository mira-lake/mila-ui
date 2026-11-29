package gallery

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const expandableTextDefaultDuration = 240

var expandableTextIDs = []string{"expandable-text-0", "expandable-text-1", "expandable-text-2"}

func expandableTextIndex(id string) int { return slices.Index(expandableTextIDs, id) }

func expandableTextLines(index int) int { return []int{3, 2, 6}[index] }

type expandableTextSettings struct {
	Duration float64
	Narrow   bool
}

type expandableTextCodeKey struct {
	Index    int
	Language string
	Settings expandableTextSettings
}

type expandableTextDemo struct {
	Settings expandableTextSettings
	code     exampleCodeCache[expandableTextCodeKey]
}

func (d *expandableTextDemo) source(index int, language string) string {
	key := expandableTextCodeKey{Index: index, Language: language, Settings: d.Settings}
	return d.code.get(key, func() string {
		return expandableTextSourceSettings(key.Index, key.Language, key.Settings)
	})
}

func (s expandableTextSettings) width() int {
	if s.Narrow {
		return 320
	}
	return 620
}

func renderExpandableText(c *ui.Context, index int) {
	renderExpandableTextConfigured(c, index, expandableTextSettings{Duration: expandableTextDefaultDuration}, browserPreviewSurface(c.Theme(), browserCatalogSurface))
}

func renderExpandableTextConfigured(c *ui.Context, index int, settings expandableTextSettings, background ui.Color) {
	root := ui.Column(c).FillWidth().MaxWidth(float32(settings.width())).MinWidth(0).Padding(12, 16).Gap(12).Background(background)
	open := ui.Local(root, "expanded", func() bool { return false })
	value := galleryText(c.Locale(), "etBody")
	root.Children(func() {
		ui.Row(c).Children(func() {
			button.CopyButton(c, galleryText(c.Locale(), "etCopy"), value, button.CopyButtonOptions{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).Padding(0, 4).MarginStart(-4).BorderWidth(0)
		})
		c.Key("message")
		expandabletext.Text(c, open, value, expandabletext.Options{
			Duration: time.Duration(settings.Duration) * time.Millisecond,
			Lines:    expandableTextLines(index), FadeBackground: background,
			MoreLabel: galleryText(c.Locale(), "etMore"), LessLabel: galleryText(c.Locale(), "etLess"),
		}).FillWidth().MaxWidthPercent(100)
	})
}

func renderExpandableTextSettings(c *ui.Context, settings *expandableTextSettings) {
	checkbox.Checkbox(c, &settings.Narrow, checkbox.Options{Label: galleryText(c.Locale(), "etNarrow")})
	ui.Row(c).FillWidth().MaxWidth(400).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, galleryText(c.Locale(), "etDuration")).FontSize(13)
		c.Key("duration")
		ui.Column(c).Grow(1).MinWidth(0).Children(func() {
			slider.Slider(c, &settings.Duration, 100, 600, slider.Options{Label: galleryText(c.Locale(), "etDuration"), Step: 20})
		})
		ui.Text(c, fmt.Sprintf("%.0f ms", settings.Duration)).FontSize(13).Shrink(0)
	})
}

func expandableTextSource(index int, language string) string {
	return expandableTextSourceSettings(index, language, expandableTextSettings{Duration: expandableTextDefaultDuration})
}

func expandableTextSourceSettings(index int, language string, settings expandableTextSettings) string {
	light, dark := browserStageColor(false), browserStageColor(true)
	return fmt.Sprintf(`// Match the fade to the opaque surface hosting the text.
background := ui.RGB(%d, %d, %d)
switch theme.ModeOf(c.Theme()) {
case theme.AppearanceBlack:
    background = c.Theme().Background
case theme.AppearanceDark:
    background = ui.RGB(%d, %d, %d)
}
// Keep message with its original window and stable ID.
c.Key(message.ID)
ui.Column(c).FillWidth().MaxWidth(%d).MinWidth(0).Padding(12, 16).Background(background).Children(func() {
    c.Key("text")
    expandabletext.Text(c, &message.Expanded, message.Text, expandabletext.Options{
        Duration: %d * time.Millisecond,
        Lines: %d, FadeBackground: background, MoreLabel: %q, LessLabel: %q,
    }).FillWidth().MaxWidthPercent(100)
})`, light.R, light.G, light.B, dark.R, dark.G, dark.B, settings.width(), int(settings.Duration), expandableTextLines(index), galleryText(language, "etMore"), galleryText(language, "etLess"))
}

func (s *State) expandableTextSections(index int) []documentSection {
	return []documentSection{{ID: "usage", Title: galleryText(s.locale, "etUsage"), Body: func(c *ui.Context, _ float32) {
		root := ui.Column(c).FillWidth().MinWidth(0)
		demo := ui.Local(root, "demo", func() expandableTextDemo {
			return expandableTextDemo{Settings: expandableTextSettings{Duration: expandableTextDefaultDuration}}
		})
		root.Children(func() {
			var code string
			if !s.Browser.ModuleStageOnly {
				code = demo.source(index, c.Locale())
			}
			s.documentExample(c, documentExampleOptions{
				ID:    expandableTextIDs[index],
				Label: galleryText(c.Locale(), "etUsage"),
				Code:  code,
				Preview: func() {
					renderExpandableTextConfigured(c, index, demo.Settings, browserPreviewSurface(c.Theme(), browserStageColor))
				},
				Settings: func() { renderExpandableTextSettings(c, &demo.Settings) },
			})
		})
	}}, {ID: "contract", Title: galleryText(s.locale, "etContractTitle"), Body: func(c *ui.Context, _ float32) {
		ui.Text(c, galleryText(c.Locale(), "etContract")).FontSize(theme.FontBody).LineHeight(1.7)
	}}}
}

func expandableTextCatalogEntry(index int) CatalogEntry {
	key := "catalog_" + strings.ReplaceAll(expandableTextIDs[index], "-", "_")
	return CatalogEntry{Index: 650 + index, ID: expandableTextIDs[index], Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "长文本折叠", Category: "阅读与媒体", Topic: "expandable-text", sourceFile: "expandable_text.go", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.expandableTextSections(index) }, render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.expandableTextSections(index) {
				section.Body(c, d.ContentWidth)
			}
		}}
}
