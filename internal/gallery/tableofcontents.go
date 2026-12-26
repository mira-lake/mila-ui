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

//go:embed content/anthropic-terms.en.md
var contentsArticleEn string

func contentsArticleFor(locale string) string {
	if markdownIsEnglish(locale) {
		return contentsArticleEn
	}
	return contentsArticle
}

func newContentsDemo() *contentsDemo {
	return &contentsDemo{}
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

const (
	contentsCompactReaderHeight float32 = 460
	contentsDesktopReaderHeight float32 = 540
	contentsDesktopNavHeight    float32 = 500
)

func contentsViewWithDemo(width float32, staticStyle codeblock.CodeStyle, liveStyle func() codeblock.CodeStyle, d *contentsDemo, page *documentState) {
	c := ui.Current()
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
			readerHeight := contentsDesktopReaderHeight
			if compact {
				readerHeight = contentsCompactReaderHeight
			}
			// Without a header or find bar the reader root is the fixed viewport.
			// The compact directory mounts before it, so resolve it at read time.
			var reader ui.Element
			showReader := func() {
				initialStyle := staticStyle
				if liveStyle != nil {
					initialStyle = ui.Untrack(liveStyle)
					ui.Watch(liveStyle, func(next, _ codeblock.CodeStyle) {
						d.reader.SetStyle(next)
					})
				}
				source := func() string {
					if d.source != "" {
						return d.source
					}
					return contentsArticleFor(c.Locale())
				}
				reader = markdown.Reader(&d.reader, source, markdown.MarkdownReaderOptions{Height: readerHeight, BodySize: 16, Style: initialStyle, HideHeader: true, CopyCode: true, TrackHeadings: true})
			}
			if compact {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxHeight(180), style.Margin(0, 0, 20, 0)).Children(func() { d.navigation(146, readerHeight, &reader, page) })
				showReader()
			} else {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Start), style.Gap(28)).Children(func() {
					ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0)).Children(showReader)
					ui.Column().Style(style.Width(164), style.NoShrink(true)).Children(func() { d.navigation(contentsDesktopNavHeight, readerHeight, &reader, page) })
				})
			}
		})
	})
}

func (d *contentsDemo) navigation(height, readerHeight float32, reader *ui.Element, page *documentState) {
	var curItems []tableofcontents.Item
	itemsVer := memoVersion(func() bool {
		headings := d.reader.Headings()
		list := make([]tableofcontents.Item, 0, len(headings))
		for _, h := range headings {
			if h.Level >= 2 {
				list = append(list, tableofcontents.Item{ID: h.ID, Label: h.Label, Level: h.Level - 1, Position: h.Position})
			}
		}
		curItems = list
		return true
	})
	items := func() []tableofcontents.Item { itemsVer.Get(); return curItems }
	scroll := d.reader.Scroll()
	const inset float32 = 20
	readingLine := ui.NewMemo(func() ui.Rect {
		if page == nil || d.reader.View() == nil || !reader.Valid() {
			return ui.Rect{}
		}
		// Layout geometry alone is not reactive. Follow the page and the
		// reader's first layout, even when only its trailing space shows.
		_ = page.Scroll.Y()
		size := reader.Size().Get()
		if size.Height <= 0 {
			return ui.Rect{}
		}
		// Keep room for one line of the largest heading in the directory.
		clip := max(0, page.viewport.LayoutBounds().Y-reader.LayoutBounds().Y)
		th := d.reader.Native.Theme
		h := min(readerHeight, inset+th.FontSize*th.LineHeight*th.Headings[1].Size)
		return ui.Rect{Y: min(clip, readerHeight-h), W: size.Width, H: h}
	})
	jumpLine := ui.NewSignal(float32(0))
	var curReading tableofcontents.Reading
	var hasReading bool
	readingVer := memoVersion(func() bool {
		active := d.reader.NavigationHeading()
		line := readingLine.Get()
		// A pinned jump only describes the reading line it landed on.
		if active != "" && jumpLine.Get() != line.Y {
			active = ""
		}
		offset := inset + line.Y
		if active == "" && scroll.Y() <= 1 && len(items()) > 0 && offset < items()[0].Position {
			active = items()[0].ID
		}
		next := tableofcontents.Reading{Y: scroll.Y(), Max: scroll.MaxY(), Height: readerHeight, Offset: offset, ActiveID: active}
		if !hasReading || next != curReading {
			curReading, hasReading = next, true
			return true
		}
		return false
	})
	reading := func() tableofcontents.Reading { readingVer.Get(); return curReading }
	tableofcontents.Navigation(&d.nav, items, reading, tableofcontents.Options{
		Label: func() string { return galleryText(ui.Current().Locale(), "tocLabel") }, Height: height,
		OnNavigate: func(id string) {
			line := readingLine.Peek()
			if !d.reader.ScrollToHeading(id, inset+line.Y) {
				return
			}
			jumpLine.Set(line.Y)
			if line.H > 0 {
				reader.Reveal(line)
			}
		},
	})
}

func contentsSections(s *State) documentDetail {
	demo := s.contentsDemo()
	return documentDetail{
		Stages: []documentStage{{
			ID:            "reading",
			Title:         galleryText(s.locale, "tocTitle"),
			HeadingInBody: true,
			DirectStage:   true,
			Preview: func(w float32) {
				contentsViewWithDemo(w, s.effectiveCodeStyle(), s.liveCodeStyleReader(), demo, s.activeContentsState())
			},
		}},
		Code: compiledExample("TableOfContents-01"),
	}
}

func contentsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 470, ID: "table-of-contents", Name: galleryText("zh-Hans", "tocTitle"), ShortName: galleryText("zh-Hans", "tocTitle"), Purpose: galleryText("zh-Hans", "tocPurpose"), NavigationGroup: "专业组件", NavigationModule: "文章目录", Category: "阅读与媒体", Topic: "table-of-contents", Guide: "table-of-contents", sourceFile: "tableofcontents.go", Measure: MeasureWide, LivePreview: true, frame: scrollFrame, sections: contentsSections, customRender: func(s *State, size demoSize) {
		contentsViewWithDemo(size.ContentWidth, s.effectiveCodeStyle(), s.liveCodeStyleReader(), s.contentsDemo(), nil)
	}}
}
