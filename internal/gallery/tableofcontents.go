package gallery

import (
	_ "embed"

	"github.com/egoist/mygo/style"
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

func contentsView(width float32) {
	contentsViewWithDemo(width, codeblock.CodeStyleAuto, nil)
}

func contentsViewWithStyle(width float32, codeStyle codeblock.CodeStyle) {
	contentsViewWithDemo(width, codeStyle, nil)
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

func contentsViewWithDemo(width float32, codeStyle codeblock.CodeStyle, d *contentsDemo) {
	if d == nil {
		d = newContentsDemo()
	}
	root := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
	size := root.Size()
	narrow := func() bool {
		w := size.Get().Width
		if w <= 0 {
			w = width
		}
		return w < 620
	}
	root.Children(func() {
		ui.DynamicOn(narrow, func(compact bool) {
			showReader := func() {
				markdown.MarkdownReader(&d.reader, d.source, markdown.MarkdownReaderOptions{Height: 460, BodySize: 16, Style: codeStyle, HideHeader: true, CopyCode: true, TrackHeadings: true})
			}
			if compact {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxHeight(180), style.Margin(0, 0, 20, 0)).Children(func() { d.navigation(146) })
				showReader()
			} else {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(28)).Children(func() {
					ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(showReader)
					ui.Column().Style(style.Width(164), style.NoShrink(true)).Children(func() { d.navigation(370) })
				})
			}
		})
	})
}

func (d *contentsDemo) navigation(height float32) {
	items := ui.NewMemoFunc(func() []tableofcontents.Item {
		headings := d.reader.Headings()
		list := make([]tableofcontents.Item, 0, len(headings))
		for _, h := range headings {
			if h.Level >= 2 {
				list = append(list, tableofcontents.Item{ID: h.ID, Label: h.Label, Level: h.Level - 1, Position: h.Position})
			}
		}
		return list
	}, nil)
	scroll := d.reader.Scroll()
	reading := ui.NewMemo(func() tableofcontents.Reading {
		active := d.reader.NavigationHeading()
		if active == "" && scroll.Y() <= 1 && len(items.Get()) > 0 {
			active = items.Get()[0].ID
		}
		return tableofcontents.Reading{Y: scroll.Y(), Max: scroll.MaxY(), Height: 460, Offset: 20, ActiveID: active}
	})
	tableofcontents.Navigation(&d.nav, nil, tableofcontents.Reading{}, tableofcontents.Options{
		ItemsReader: items, ReadingReader: reading, Label: galleryText(ui.Current().Locale(), "tocLabel"), Height: height,
		OnNavigate: func(id string) { d.reader.ScrollToHeading(id, 20) },
	})
}

func contentsSections(s *State) documentDetail {
	demo := s.contentsDemo()
	return documentDetail{
		Stages: []documentStage{{
			ID:      "reading",
			Title:   galleryText(s.locale, "tocTitle"),
			Preview: func(w float32) { contentsViewWithDemo(w, s.effectiveCodeStyle(), demo) },
		}},
		Code: `// Keep reader and directory states on the window model.
markdown.MarkdownReader(&reader, source,
    markdown.MarkdownReaderOptions{Height: 460, TrackHeadings: true})
items := ui.NewMemoFunc(func() []tableofcontents.Item {
    var list []tableofcontents.Item
    for _, h := range reader.Headings() {
        if h.Level >= 2 {
            list = append(list, tableofcontents.Item{
                ID: h.ID, Label: h.Label, Level: h.Level - 1, Position: h.Position,
            })
        }
    }
    return list
}, nil)
scroll := reader.Scroll()
reading := ui.NewMemo(func() tableofcontents.Reading {
    return tableofcontents.Reading{
        Y: scroll.Y(), Max: scroll.MaxY(), Height: 460, Offset: 20,
        ActiveID: reader.NavigationHeading(),
    }
})
tableofcontents.Navigation(&directory, nil, tableofcontents.Reading{}, tableofcontents.Options{
    ItemsReader: items, ReadingReader: reading, Height: 370,
    OnNavigate: func(id string) { reader.ScrollToHeading(id, 20) },
})`,
	}
}

func contentsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 470, ID: "table-of-contents", Name: galleryText("zh-Hans", "tocTitle"), ShortName: galleryText("zh-Hans", "tocTitle"), Purpose: galleryText("zh-Hans", "tocPurpose"), NavigationGroup: "专业组件", NavigationModule: "文章目录", Category: "阅读与媒体", Topic: "table-of-contents", Guide: "table-of-contents", sourceFile: "tableofcontents.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: contentsSections, render: func(s *State, size demoSize) {
		contentsViewWithDemo(size.ContentWidth, s.effectiveCodeStyle(), s.contentsDemo())
	}}
}
