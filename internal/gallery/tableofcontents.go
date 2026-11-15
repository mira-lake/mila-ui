package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
	"strings"
)

type contentsDemo struct {
	reader markdown.MarkdownState
	nav    tableofcontents.State
	source string
}

func newContentsDemo() *contentsDemo {
	d := &contentsDemo{}
	var b strings.Builder
	b.WriteString("# 城市里的慢行网络\n\n一条可步行的街道，让日常目的地重新靠近。本文从观察、路线和街区尺度，讨论怎样把零散的路径连接成一张完整的慢行网络。\n\n")
	titles := []string{"从日常出发", "一公里的生活半径", "观察路口与停留", "看见不同的步行速度", "把断点连接起来", "跨越河流与铁路", "让学校成为邻里的一部分：从清晨上学到傍晚散步的共同路径", "树荫、水与季节", "留下可以停留的位置", "夜间的方向与安全", "记录变化", "下一段路"}
	for i, title := range titles {
		level := "##"
		if i%3 != 0 {
			level = "###"
		}
		if i == 3 || i == 7 {
			level = "####"
		}
		fmt.Fprintf(&b, "%s %s\n\n", level, title)
		for j := 0; j < 3; j++ {
			b.WriteString("沿着街道步行时，最容易记住的常常是细小的地方：转角的树、临街的座位、等候信号灯时可以避雨的屋檐。**连续的体验**来自这些地方之间可靠的连接，而不只是一条画在地图上的线。\n\n")
		}
		if i == 4 {
			b.WriteString("```go\ntype Route struct {\n    Name string\n    Length int\n}\n```\n\n")
		}
	}
	b.WriteString("## 继续阅读\n\n带着一张地图，走进下一条街道。\n")
	d.source = b.String()
	return d
}
func contentsView(c *ui.Context, width float32) {
	root := ui.Column(c).FillWidth().MinWidth(0)
	d := *ui.Local(root, "contents", newContentsDemo)
	if actual := root.LayoutBounds().W; actual > 0 {
		width = actual
	}
	root.Children(func() {
		navHeight := float32(360)
		if width < 620 {
			navHeight = 132
		}
		showNav := func() {
			headings := d.reader.Headings(c)
			items := make([]tableofcontents.Item, 0, len(headings))
			for _, h := range headings {
				if h.Level < 2 {
					continue
				}
				items = append(items, tableofcontents.Item{ID: h.ID, Label: h.Label, Level: h.Level - 1, Position: h.Position})
			}
			tableofcontents.Navigation(c, &d.nav, items, tableofcontents.Reading{Y: d.reader.Scroll.Y, Max: d.reader.Scroll.MaxY, Height: 460, Offset: 20, ActiveID: d.reader.NavigationHeading()}, tableofcontents.Options{Label: galleryText(c.Locale(), "tocLabel"), Height: navHeight, OnNavigate: func(id string) { d.reader.ScrollToHeading(c, id, 20) }})
		}
		showReader := func() {
			markdown.MarkdownReader(c, &d.reader, d.source, markdown.MarkdownReaderOptions{Height: 460, BodySize: 16, HideHeader: true, CopyCode: true, TrackHeadings: true})
		}
		if width < 620 {
			ui.Column(c).FillWidth().MinWidth(0).MaxHeight(180).Margin(0, 0, 20).Children(showNav)
			showReader()
		} else {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(28).Children(func() {
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(showReader)
				ui.Column(c).Width(210).Shrink(0).Children(showNav)
			})
		}
	})
}
func contentsSections(s *State) []documentSection {
	return []documentSection{{ID: "reading", Title: galleryText(s.locale, "tocTitle"), Body: func(c *ui.Context, w float32) {
		s.documentExample(c, documentExampleOptions{ID: "contents", Label: galleryText(c.Locale(), "tocTitle"), Code: `// Keep reader and directory states on the window model.
view := markdown.MarkdownReader(c, &reader, source,
    markdown.MarkdownReaderOptions{Height: 460, TrackHeadings: true})
_ = view
// Project reader.Headings(c) to tableofcontents.Item, then pass the actual
// reader.Scroll and the same offset to Navigation and ScrollToHeading.`, Preview: func() { contentsView(c, w) }})
	}}}
}
func contentsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 470, ID: "table-of-contents", Name: galleryText("zh-Hans", "tocTitle"), ShortName: galleryText("zh-Hans", "tocTitle"), Purpose: galleryText("zh-Hans", "tocPurpose"), NavigationGroup: "专业组件", NavigationModule: "文章目录", Category: "阅读与媒体", Doc: "docs/components/table-of-contents.md", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: contentsSections, render: func(s *State, c *ui.Context, size demoSize) { contentsView(c, size.ContentWidth) }}
}
