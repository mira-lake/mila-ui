package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"time"
)

func expandableTextLines(index int) int { return []int{3, 2, 6}[index] }

type expandableTextSettings struct {
	Duration float64
	Narrow   bool
}

func renderExpandableText(c *ui.Context, index int) {
	renderExpandableTextConfigured(c, index, expandableTextSettings{Duration: 240})
}

func renderExpandableTextConfigured(c *ui.Context, index int, settings expandableTextSettings) {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	open := ui.Local(root, "expanded", func() bool { return false })
	value := galleryText(c.Locale(), "etBody")
	root.Children(func() {
		ui.Row(c).Children(func() {
			button.CopyButton(c, galleryText(c.Locale(), "etCopy"), value, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}})
		})
		width := float32(620)
		if settings.Narrow {
			width = 320
		}
		c.Key("instruction-73")
		expandabletext.Text(c, open, value, expandabletext.Options{Duration: time.Duration(settings.Duration) * time.Millisecond, Lines: expandableTextLines(index), MoreLabel: galleryText(c.Locale(), "etMore"), LessLabel: galleryText(c.Locale(), "etLess")}).Width(width).MaxWidthPercent(100)
	})
}

func renderExpandableTextSettings(c *ui.Context, settings *expandableTextSettings) {
	ui.Checkbox(c, &settings.Narrow, "320 DIP")
	ui.Row(c).FillWidth().MaxWidth(400).Gap(10).AlignItems(ui.Center).Children(func() {
		ui.Text(c, galleryText(c.Locale(), "etDuration")).FontSize(13)
		c.Key("duration")
		ui.StepSlider(c, &settings.Duration, 100, 600, 20).Grow(1).MinWidth(0).Label(galleryText(c.Locale(), "etDuration"))
		ui.Text(c, fmt.Sprintf("%.0f ms", settings.Duration)).FontSize(13).Width(52)
	})
}

func expandableTextSource(index int, language string) string {
	return expandableTextSourceDuration(index, language, 240)
}

func expandableTextSourceDuration(index int, language string, duration float64) string {
	return fmt.Sprintf(`// Keep message with its original window and stable ID.
c.Key(message.ID)
expandabletext.Text(c, &message.Expanded, message.Text, expandabletext.Options{
    Duration: %d * time.Millisecond,
    Lines: %d, MoreLabel: %q, LessLabel: %q,
})`, int(duration), expandableTextLines(index), galleryText(language, "etMore"), galleryText(language, "etLess"))
}

func (s *State) expandableTextSections(index int) []documentSection {
	return []documentSection{{ID: "usage", Title: galleryText(s.locale, "etUsage"), Body: func(c *ui.Context, _ float32) {
		root := ui.Column(c).FillWidth().MinWidth(0)
		settings := ui.Local(root, "settings", func() expandableTextSettings { return expandableTextSettings{Duration: 240} })
		root.Children(func() {
			s.documentExample(c, documentExampleOptions{ID: fmt.Sprintf("expandable-text-%d", index), Label: galleryText(c.Locale(), "etUsage"), Code: expandableTextSourceDuration(index, c.Locale(), settings.Duration), Preview: func() { renderExpandableTextConfigured(c, index, *settings) }, Settings: func() { renderExpandableTextSettings(c, settings) }})
		})
		ui.Text(c, galleryText(c.Locale(), "etContract")).FontSize(13).TextColor(c.Theme().TextMuted)
	}}}
}

func expandableTextCatalogEntry(index int) CatalogEntry {
	key := fmt.Sprintf("catalog_expandable_text_%d", index)
	return CatalogEntry{Index: 650 + index, ID: fmt.Sprintf("expandable-text-%d", index), Name: galleryText("zh-Hans", key+"_name"), ShortName: galleryText("zh-Hans", key+"_name"), Purpose: galleryText("zh-Hans", key+"_purpose"), NavigationGroup: "基础控件", NavigationModule: "长文本折叠", Category: "阅读与媒体", Doc: "docs/components/expandable-text.md", Measure: MeasureReading, LivePreview: true, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.expandableTextSections(index) }, render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.expandableTextSections(index) {
				section.Body(c, d.ContentWidth)
			}
		}}
}
