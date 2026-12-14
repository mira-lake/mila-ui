package gallery

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type searchResultsReader struct {
	State  *editor.State
	Source *editor.State
}
type searchReceipt struct {
	request searchresults.Request
	batch   searchresults.Batch
	due     time.Time
}
type searchResultsDemo struct {
	Search      searchresults.State
	Palette     commandpalette.State
	Documents   []*searchresults.Document
	Readers     map[*searchresults.Document]*searchResultsReader
	Opened      *ui.Signal[*searchresults.Document]
	Pending     *ui.Signal[*searchReceipt]
	Narrow      *ui.Signal[bool]
	FocusSource bool
	initialized bool
	IconTint    *ui.Signal[theme.Tint]
	TintEdit    settings.SliderEdit
}
type searchResultsFamily struct{ Form, Module *searchResultsDemo }

func (f *searchResultsFamily) demo(module bool) *searchResultsDemo {
	owner := &f.Form
	if module {
		owner = &f.Module
	}
	if *owner == nil {
		*owner = newSearchResultsDemo()
	}
	return *owner
}
func (f *searchResultsFamily) close() {
	for _, d := range []*searchResultsDemo{f.Form, f.Module} {
		if d != nil {
			d.Search.Close()
			d.Opened.Set(nil)
			d.Pending.Set(nil)
			d.Readers = nil
		}
	}
}
func searchResultsCopy(locale, key string) string { return galleryText(locale, "searchResults"+key) }
func newSearchResultsDemo() *searchResultsDemo {
	d := &searchResultsDemo{
		Readers: map[*searchresults.Document]*searchResultsReader{}, Opened: ui.NewSignal[*searchresults.Document](nil), Pending: ui.NewSignal[*searchReceipt](nil), Narrow: ui.NewSignal(false), IconTint: ui.NewSignal(theme.Tint{}),
	}
	copyText := `package motion

import (
    "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
)

// CopyFeedback keeps the clipboard action in place.
func CopyFeedback(copied *ui.Signal[bool]) {
    ui.Text("Copy").Style(style.Opacity(func() float32 {
        if copied.Get() { return 0 }
        return 1
    }))
}

// CopyOffset moves a label to its destination.
func CopyOffset(target *ui.Signal[float32]) {
    offset := ui.AnimateTo(target.Get, ui.Snappy)
    ui.Text("Copied").Style(style.Dynamic(func() style.Attr {
        return style.Translate(offset.Get(), 0)
    }))
}
`
	expandText := `package motion

import (
    "github.com/egoist/mygo/style"
    "github.com/egoist/mygo/ui"
)

// ExpandHeight follows the current content height.
func ExpandHeight(height *ui.Signal[float32]) {
    shown := ui.AnimateTo(height.Get, ui.Smooth)
    ui.Box().Style(style.Height(shown.Get), style.Overflow(style.Clip))
}

// ExpandWidth follows the available parent width.
func ExpandWidth(width *ui.Signal[float32]) {
    shown := ui.AnimateTo(width.Get, ui.Smooth)
    ui.Box().Style(style.Width(shown.Get), style.Overflow(style.Clip))
}
`
	unicodeText := "# 文字与动效\r\n\r\n中文与 emoji 🧭 共享真实源位置。\r\n搜索「定位」可以检查高亮、选择与复制。\r\nAnimateTo 保持目标；AnimateTo 不代表只重绘。\r\n大小写检索：animateto / ANIMATETO。\r\n\r\n定位 🧭 到原文，保留阅读位置。\r\n"
	longText := "package reading\n\n// Reading notes\n" + strings.Repeat("// Keep the original document and its native reader state.\n", 90) + "\n// 中文 🧭 定位 follows the exact source range.\n// AnimateTo updates a value; use style.Pose for pure transforms.\n"
	for _, f := range []struct{ id, title, path, text string }{
		{"copy", "copy.go", "ui/motion/copy.go", copyText},
		{"expand", "expand.go", "ui/motion/expand.go", expandText},
		{"notes", "reading.md", "docs/阅读/reading.md", unicodeText},
		{"deep-copy", "copy.go", "internal/workspace/reading/interaction/selection/persistent-results/versioned-documents/preview/long-path/copy.go", longText},
	} {
		d.Documents = append(d.Documents, searchresults.NewDocument(f.id, "v1", f.title, f.path, f.text))
	}

	return d
}
func (d *searchResultsDemo) query(query string) []searchresults.Result {
	var rows []searchresults.Result
	for _, doc := range d.Documents {
		for _, match := range searchresults.Find(doc.Text(), query) {
			r, err := searchresults.NewResult(fmt.Sprintf("%s:%d", doc.ID(), match.Start), doc, match)
			if err == nil {
				rows = append(rows, r)
			}
		}
	}
	return rows
}
func (d *searchResultsDemo) submit(r searchresults.Request, now time.Time) {
	d.Pending.Set(&searchReceipt{request: r, batch: searchresults.Batch{Results: d.query(r.Query()), Complete: true}, due: now.Add(220 * time.Millisecond)})
}

func (d *searchResultsDemo) watchSearch(frame ui.Element) {
	c := ui.Current()
	visible := frame.InView(ui.InViewOptions{})
	ui.Watch(func() *searchReceipt {
		if c.WindowHidden().Get() || !visible.Get() {
			return nil
		}
		return d.Pending.Get()
	}, func(reply, _ *searchReceipt) {
		if !d.initialized {
			d.initialized = true
			d.Search.Apply(d.Search.Begin("AnimateTo"), searchresults.Batch{Results: d.query("AnimateTo"), Complete: true})
		}
		if reply == nil {
			return
		}
		ui.OnCleanup(c.After(max(0, reply.due.Sub(c.Now())), func() {
			if d.Pending.Peek() != reply {
				return
			}
			d.Pending.Set(nil)
			d.Search.Apply(reply.request, reply.batch)
		}))
	})
	ui.Watch(d.Search.Loading, func(loading, _ bool) {
		if !loading && d.Pending.Peek() != nil {
			d.Pending.Set(nil)
		}
	})
}

func (d *searchResultsDemo) reader(doc *searchresults.Document) *searchResultsReader {
	if r := d.Readers[doc]; r != nil {
		return r
	}
	language := "go"
	if strings.HasSuffix(doc.Title(), ".md") {
		language = "markdown"
	}
	state := newNativeCodeEditor(doc.Text(), language)
	state.ReadOnly = true
	state.SoftWrap = true
	state.NoFolding = true
	source := newNativeCodeEditor(doc.Text(), language)
	source.Buffer = state.Buffer
	source.ReadOnly = true
	source.SoftWrap = true
	source.NoFolding = true
	r := &searchResultsReader{State: state, Source: source}
	d.Readers[doc] = r
	return r
}
func (d *searchResultsDemo) open(result searchresults.Result) {
	doc := result.Document()
	r := d.reader(doc)
	match := result.Match()
	r.Source.Select(match.Start, match.End)
	r.Source.Refresh()
	d.FocusSource = true
	d.Opened.Set(doc)
}
func renderSearchResults(d *searchResultsDemo, width float32, reduced bool) {
	renderSearchResultsWithStyle(d, width, reduced, codeblock.CodeStyleAuto)
}

func renderSearchResultsWithStyle(d *searchResultsDemo, width float32, reduced bool, codeStyle codeblock.CodeStyle) {
	c := ui.Current()
	text := func(key string) string { return searchResultsCopy(c.Locale(), key) }
	panelWidth := func() float32 {
		if d.Narrow.Get() {
			return min(width, 430)
		}
		return width
	}
	palette := func() { d.Palette.Query.Set(d.Search.Query()); d.Palette.Open.Set(true) }
	frame := ui.Column().IgnoreInput(c.WindowHidden().Get).Style(style.Width(panelWidth), style.MaxWidth(style.Percent(100)), style.MinWidth(0), style.Gap(10))
	d.watchSearch(frame)
	frame.Children(func() {
		ui.Shortcut(ui.Ctrl, ui.KeyK, palette)
		ui.Shortcut(ui.Cmd, ui.KeyK, palette)
		ui.Row().Key("entry").Style(style.Gap(8), style.Align(style.Center)).Children(func() {
			button.Button(text("Palette"), button.Options{Style: button.Style{Variant: button.Neutral, Size: button.Small}, Content: func() {
				ui.Icon(icons.Search()).Style(style.Width(14), style.Height(14), style.TextColor(style.Palette.TextMuted), style.NoShrink(true)).AccessHidden(true)
				ui.Text(text("Palette")).Style(theme.TextRoleStyle(theme.TextCaption), style.SingleLine(true))
			}}).OnClick(palette)
			ui.Row().Key("palette-keys").Style(style.Gap(4), style.Align(style.Center)).AccessHidden(true).Children(func() {
				shortcut.Kbd("Ctrl", shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: prop.True})
				shortcut.Kbd("K", shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: prop.True})
				ui.Text("→").Style(style.FontSize(11), style.TextColor(style.Palette.TextMuted))
				shortcut.Kbd("Tab", shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: prop.True})
			})
		})
		panel := ui.Column().Key("workspace").Style(style.Width(style.Fill), style.MinWidth(0)).Hidden(func() bool { return d.Opened.Get() != nil })
		panel.Children(func() {
			tintKey := func() uint64 {
				t := d.TintEdit.PreviewTint(d.IconTint.Get())
				if !t.IsSet() {
					return 0
				}
				return 1 | uint64(math.Float32bits(t.Amount(0)))<<1
			}
			galleryReduced(reduced, func() {
				ui.DynamicOn(tintKey, func(k uint64) {
					var iconTint theme.Tint
					if k&1 != 0 {
						iconTint = theme.TintAmount(math.Float32frombits(uint32(k >> 1)))
					}
					searchresults.Panel(&d.Search, searchresults.Options{Height: 480,
						IconTint: iconTint,
						OnSearch: func(r searchresults.Request) { d.submit(r, c.Now()) }, OnOpen: d.open,
						Preview: func(p searchresults.Preview) ui.Element {
							reader := d.reader(p.Document).State
							p.OnReveal(func(result searchresults.Result) {
								m := result.Match()
								reader.Select(m.Start, m.End)
								reader.Refresh()
							})
							tok := theme.TokensOf()
							type highlights struct {
								query   string
								current searchresults.Range
								tint    style.Color
							}
							readers.WatchSnapshot(func() highlights {
								t := tok.Get()
								alpha := float32(.28)
								if t.Mode == theme.AppearanceDark {
									alpha = .24
								} else if t.Mode == theme.AppearanceBlack {
									alpha = .32
								}
								h := highlights{query: d.Search.RanQuery(), tint: t.Accent.Amber.Mark.Alpha(alpha)}
								if current, ok := d.Search.Selected(); ok && current.Document() == p.Document {
									h.current = current.Match()
								}
								return h
							}, func(h, _ highlights) {
								q := searchmatch.Compile(h.query, searchmatch.ModeSubstring)
								bgs := reader.TextBackgrounds[:0]
								if !q.Empty() {
									for _, sp := range q.Spans(p.Document.Text()) {
										if sp.Matched && (sp.Start != h.current.Start || sp.End != h.current.End) {
											bgs = append(bgs, editor.TextBackground{Start: sp.Start, End: sp.End, Color: h.tint})
										}
									}
								}
								reader.TextBackgrounds = bgs
								reader.Refresh()
							})
							var selected ui.Element
							body := ui.Column().Style(style.Width(style.Fill), style.MinWidth(0))
							body.Children(func() {
								selected = codeeditor.CodeEditor(reader, codeeditor.Options{Title: prop.Str(p.Document.Title()), Label: prop.Str(text("Preview")), Style: codeStyle, HideHeader: true}).Style(style.Height(func() style.Length { return style.Px(p.Height() - 28) }))
							})
							searchresults.FadePreview(body, p.Reveal)
							return selected
						},
					})
				})
			}, style.Width(style.Fill), style.MinWidth(0))
		})
		ui.DynamicOn(d.Opened.Get, func(doc *searchresults.Document) {
			if doc == nil {
				return
			}
			r := d.reader(doc)
			ui.Column().Key("destination").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
				ui.Row().Key("source-tools").Style(style.Width(style.Fill), style.Height(36), style.Gap(8), style.Align(style.Center)).Children(func() {
					button.Button(text("Return"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() { d.Opened.Set(nil); d.Search.FocusQuery() })
					ui.Box().Style(style.Width(1), style.Height(14), style.NoShrink(true), theme.Style(func(t *theme.Tokens) style.Attr {
						if t.Mode == theme.AppearanceBlack {
							return style.Background(style.Palette.Border)
						}
						return style.Background(style.Palette.Border.Alpha(.6))
					}))
					ui.Text(doc.Path()).Style(paintutil.CaptionSize(theme.TokensOf()), style.TextColor(style.Palette.TextMuted), style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…")).Tooltip(doc.Path())
				})
				source := codeeditor.CodeEditor(r.Source, codeeditor.Options{Title: prop.Str(doc.Title()), Label: prop.Str(text("Source")), Height: 380, Style: codeStyle, Controls: true, Copy: true})
				if d.FocusSource {
					source.AutoFocus()
					d.FocusSource = false
				}
			})
		})
	})
	commandpalette.Palette(&d.Palette, []commandpalette.Item(nil), commandpalette.Options{OnSearch: func(query string) {
		d.Opened.Set(nil)
		d.submit(d.Search.Begin(query), c.Now())
		d.Search.FocusQuery()
	}})
}
func (s *State) searchResultsSections() documentDetail {
	module := s.Browser.ModuleStageOnly
	d := s.SearchResults.demo(module)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: searchResultsCopy(s.locale, "Title"),
			Preview: func(width float32) {
				stageWidth := width - 2
				if !module {
					stageWidth -= 2 * documentExampleInset
				}
				renderSearchResultsWithStyle(d, max(0, stageWidth), s.Reduced, s.codeStyle)
			},
			Settings: func() {
				c := ui.Current()
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(func() {
					ui.Row().Style(style.Gap(8), style.Wrap(true)).Children(func() {
						button.Button(searchResultsCopy(c.Locale(), "Width"), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(toggleFlag(d.Narrow))
						for _, phase := range []string{"Loading", "Partial", "Failed"} {
							button.Button(searchResultsCopy(c.Locale(), phase), button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}}).OnClick(func() {
								d.Pending.Set(nil)
								r := d.Search.Begin(d.Search.Query())
								switch phase {
								case "Partial":
									rows := d.query(r.Query())
									d.Search.Apply(r, searchresults.Batch{Results: rows[:min(2, len(rows))]})
								case "Failed":
									d.Search.Apply(r, searchresults.Batch{Error: searchResultsCopy(c.Locale(), "Failure")})
								}
							})
						}
					})
					renderIconTintSection("search-results-tint-section", &d.TintEdit, d.IconTint)
				})
			},
		}},
		Code: searchResultsUsage,
	}
}
func searchResultsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 451, ID: "search-results", Name: searchResultsCopy("zh-Hans", "Title"), ShortName: searchResultsCopy("zh-Hans", "Title"), Purpose: searchResultsCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "搜索结果", Category: "布局与容器", Topic: "search-results", Guide: "search-results", sourceFile: "search_results.go", Measure: MeasureWide, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.searchResultsSections() }, render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.searchResultsSections(), size.ContentWidth)
		},
	}
}

const searchResultsUsage = `import (
 "fmt"
 "github.com/egoist/mygo/style"
 "github.com/egoist/mygo/ui"
 "github.com/egoist/mygo/ui/editor"
 "github.com/mira-lake/mila-ui/ui/codeeditor"
 "github.com/mira-lake/mila-ui/ui/prop"
 "github.com/mira-lake/mila-ui/ui/searchresults"
)
type SearchWorkspace struct {
 Results searchresults.State
 Document *searchresults.Document
 Reader editor.State
 Open func(searchresults.Result)
}
func NewSearchWorkspace() *SearchWorkspace {
 doc := searchresults.NewDocument("motion", "v1", "copy.go", "ui/motion/copy.go", "package motion\n// AnimateTo follows its target.\n")
 return &SearchWorkspace{Document:doc, Reader:editor.State{Buffer:editor.NewBuffer(doc.Text()), ReadOnly:true}}
}
func (m *SearchWorkspace) View(parentWidth float32) {
 searchresults.Panel(&m.Results, searchresults.Options{
  Width:parentWidth, OnOpen:m.Open,
  OnSearch:func(request searchresults.Request) {
   var hits []searchresults.Result
   for i, at := range searchresults.Find(m.Document.Text(), request.Query()) {
    hit, err := searchresults.NewResult(fmt.Sprintf("motion:%d",i), m.Document, at)
    if err == nil { hits = append(hits,hit) }
   }
   m.Results.Apply(request,searchresults.Batch{Results:hits,Complete:true})
  },
  Preview:func(p searchresults.Preview) ui.Element {
   p.OnReveal(func(hit searchresults.Result) {
    at := hit.Match()
    m.Reader.Select(at.Start,at.End)
    m.Reader.Refresh()
   })
   return codeeditor.CodeEditor(&m.Reader,codeeditor.Options{Title:prop.Str(m.Document.Title())}).Style(style.Height(func() style.Length {return style.Px(p.Height()-62)}))
  },
 })
}`
