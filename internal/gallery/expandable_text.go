package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
)

func expandableTextLines(index int) int { return []int{3, 2, 6}[index] }

func renderExpandableText(c *ui.Context, index int) {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(12)
	open := ui.Local(root, "expanded", func() bool { return false })
	narrow := ui.Local(root, "narrow", func() bool { return false })
	value := galleryText(c.Locale(), "etBody")
	root.Children(func() {
		ui.Row(c).Gap(8).Children(func() {
			ui.Checkbox(c, narrow, "320 DIP")
			button.CopyButton(c, galleryText(c.Locale(), "etCopy"), value, button.CopyButtonOptions{Style: button.ButtonStyle{Variant: button.Quiet, Size: button.Small}})
		})
		width := float32(620)
		if *narrow {
			width = 320
		}
		c.Key("instruction-73")
		expandabletext.Text(c, open, value, expandabletext.Options{Lines: expandableTextLines(index), MoreLabel: galleryText(c.Locale(), "etMore"), LessLabel: galleryText(c.Locale(), "etLess")}).Width(width).MaxWidthPercent(100)
	})
}

func expandableTextSource(index int, language string) string {
	return fmt.Sprintf(`// Keep message with its original window and stable ID.
c.Key(message.ID)
expandabletext.Text(c, &message.Expanded, message.Text, expandabletext.Options{
    Lines: %d, MoreLabel: %q, LessLabel: %q,
})`, expandableTextLines(index), galleryText(language, "etMore"), galleryText(language, "etLess"))
}

func (s *State) expandableTextSections(index int) []documentSection {
	return []documentSection{{ID: "usage", Title: galleryText(s.locale, "etUsage"), Body: func(c *ui.Context, _ float32) {
		s.documentExample(c, documentExampleOptions{ID: fmt.Sprintf("expandable-text-%d", index), Label: galleryText(c.Locale(), "etUsage"), Code: expandableTextSource(index, c.Locale()), Preview: func() { renderExpandableText(c, index) }})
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
