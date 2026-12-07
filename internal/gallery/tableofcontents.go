package gallery

import (
	_ "embed"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/tableofcontents"
)

type contentsDemo struct {
	reader markdown.State
	nav    tableofcontents.State
	source string
}

//go:embed content/anthropic-terms.md
var contentsArticle string

func newContentsDemo() *contentsDemo {
	return &contentsDemo{source: contentsArticle}
}

func contentsView(c *ui.Context, width float32) {
	contentsViewWithDemo(c, width, codeblock.CodeStyleAuto, nil)
}

func contentsViewWithStyle(c *ui.Context, width float32, codeStyle codeblock.CodeStyle) {
	contentsViewWithDemo(c, width, codeStyle, nil)
}

func (s *State) contentsDemo() *contentsDemo {
	if s == nil {
		return nil
	}
	slot := &s.tableOfContents
	if s.Browser.ModuleStageOnly {
		slot = &s.moduleTableOfContents
	}
	if *slot == nil {
		*slot = newContentsDemo()
	}
	return *slot
}

func contentsViewWithDemo(c *ui.Context, width float32, codeStyle codeblock.CodeStyle, d *contentsDemo) {
	root := ui.Column(c).FillWidth().MinWidth(0)
	if d == nil {
		d = *ui.Local(root, "contents", newContentsDemo)
	}
	if actual := root.LayoutBounds().W; actual > 0 {
		width = actual
	}
	root.Children(func() {
		navHeight := float32(370)
		if width < 620 {
			navHeight = 146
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
			activeID := d.reader.NavigationHeading()
			if activeID == "" && len(items) > 0 && d.reader.Scroll.Y <= 1 {
				activeID = items[0].ID
			}
			tableofcontents.Navigation(c, &d.nav, items, tableofcontents.Reading{Y: d.reader.Scroll.Y, Max: d.reader.Scroll.MaxY, Height: 460, Offset: 20, ActiveID: activeID}, tableofcontents.Options{Label: galleryText(c.Locale(), "tocLabel"), Height: navHeight, OnNavigate: func(id string) { d.reader.ScrollToHeading(c, id, 20) }})
		}
		showReader := func() {
			markdown.MarkdownReader(c, &d.reader, d.source, markdown.MarkdownReaderOptions{Height: 460, BodySize: 16, Style: codeStyle, HideHeader: true, CopyCode: true, TrackHeadings: true})
		}
		if width < 620 {
			ui.Column(c).FillWidth().MinWidth(0).MaxHeight(180).Margin(0, 0, 20).Children(showNav)
			showReader()
		} else {
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(28).Children(func() {
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Children(showReader)
				ui.Column(c).Width(164).Shrink(0).Children(showNav)
			})
		}
	})
}
func contentsSections(s *State) documentDetail {
	return documentDetail{
		Stages: []documentStage{{
			ID:      "reading",
			Title:   galleryText(s.locale, "tocTitle"),
			Preview: func(c *ui.Context, w float32) { contentsViewWithDemo(c, w, s.effectiveCodeStyle(), s.contentsDemo()) },
		}},
		Code: `// Keep reader and directory states on the window model.
view := markdown.MarkdownReader(c, &reader, source,
    markdown.MarkdownReaderOptions{Height: 460, TrackHeadings: true})
_ = view
// Project reader.Headings(c) to tableofcontents.Item, then pass the actual
// reader.Scroll and the same offset to Navigation and ScrollToHeading.`,
	}
}
func contentsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 470, ID: "table-of-contents", Name: galleryText("zh-Hans", "tocTitle"), ShortName: galleryText("zh-Hans", "tocTitle"), Purpose: galleryText("zh-Hans", "tocPurpose"), NavigationGroup: "专业组件", NavigationModule: "文章目录", Category: "阅读与媒体", Topic: "table-of-contents", Guide: "table-of-contents", sourceFile: "tableofcontents.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: contentsSections, render: func(s *State, c *ui.Context, size demoSize) {
		contentsViewWithDemo(c, size.ContentWidth, s.effectiveCodeStyle(), s.contentsDemo())
	}}
}
