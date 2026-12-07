package gallery

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/searchmatch"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/commandpalette"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/searchresults"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type searchResultsReader struct {
	State  *editor.State
	Source *editor.State
	Reveal uint64
	Handle ui.Handle
}
type searchResultsDemo struct {
	Search      searchresults.State
	Palette     commandpalette.State
	Documents   []*searchresults.Document
	Readers     map[*searchresults.Document]*searchResultsReader
	Opened      *searchresults.Document
	Pending     *searchresults.Batch
	Request     searchresults.Request
	Due         time.Time
	Narrow      bool
	FocusSource bool
	IconTint    theme.Tint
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
			d.Pending = nil
			d.Readers = nil
		}
	}
}
func searchResultsCopy(locale, key string) string { return galleryText(locale, "searchResults"+key) }
func newSearchResultsDemo() *searchResultsDemo {
	d := &searchResultsDemo{
		Readers: map[*searchresults.Document]*searchResultsReader{},
	}
	copyText := "package motion\n\nimport \"github.com/egoist/mygo/ui\"\n\n// CopyFeedback keeps the clipboard action in place.\nfunc CopyFeedback(c *ui.Context, copied bool) {\n    fade := float32(0)\n    if copied { fade = 1 }\n    ui.Text(c, \"Copy\").AnimatePose(ui.Pose{Fade: fade}, ui.Snappy)\n}\n\n// CopyOffset moves a label to its destination.\nfunc CopyOffset(c *ui.Context, target float32) {\n    offset := ui.AnimateTo(c, \"offset\", target, ui.Snappy)\n    ui.Text(c, \"Copied\").Translate(offset, 0)\n}\n"
	expandText := "package motion\n\nimport \"github.com/egoist/mygo/ui\"\n\n// ExpandHeight follows the current content height.\nfunc ExpandHeight(c *ui.Context, height float32) {\n    shown := ui.AnimateTo(c, \"height\", height, ui.Smooth)\n    ui.Box(c).Height(shown).Clip()\n}\n\n// ExpandWidth follows the available parent width.\nfunc ExpandWidth(c *ui.Context, width float32) {\n    shown := ui.AnimateTo(c, \"width\", width, ui.Smooth)\n    ui.Box(c).Width(shown).Clip()\n}\n"
	unicodeText := "# 文字与动效\r\n\r\n中文与 emoji 🧭 共享真实源位置。\r\n搜索「定位」可以检查高亮、选择与复制。\r\nAnimateTo 保持目标；AnimateTo 不代表只重绘。\r\n大小写检索：animateto / ANIMATETO。\r\n\r\n定位 🧭 到原文，保留阅读位置。\r\n"
	longText := "package reading\n\n// Reading notes\n" + strings.Repeat("// Keep the original document and its native reader state.\n", 90) + "\n// 中文 🧭 定位 follows the exact source range.\n// AnimateTo updates a value; use AnimatePose for pure transforms.\n"
	for _, f := range []struct{ id, title, path, text string }{
		{"copy", "copy.go", "ui/motion/copy.go", copyText},
		{"expand", "expand.go", "ui/motion/expand.go", expandText},
		{"notes", "reading.md", "docs/阅读/reading.md", unicodeText},
		{"deep-copy", "copy.go", "internal/workspace/reading/interaction/selection/persistent-results/versioned-documents/preview/long-path/copy.go", longText},
	} {
		d.Documents = append(d.Documents, searchresults.NewDocument(f.id, "v1", f.title, f.path, f.text))
	}
	d.Search.Apply(d.Search.Begin("AnimateTo"), searchresults.Batch{Results: d.query("AnimateTo"), Complete: true})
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
	d.Request = r
	d.Pending = &searchresults.Batch{Results: d.query(r.Query()), Complete: true}
	d.Due = now.Add(220 * time.Millisecond)
}
func (d *searchResultsDemo) advance(c *ui.Context) {
	if d.Pending == nil {
		return
	}
	if c.Now().Before(d.Due) {
		c.After(d.Due.Sub(c.Now()))
		return
	}
	d.Search.Apply(d.Request, *d.Pending)
	d.Pending = nil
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
	d.Opened = doc
	d.FocusSource = true
}
func renderSearchResults(c *ui.Context, d *searchResultsDemo, width float32, reduced bool) {
	renderSearchResultsWithStyle(c, d, width, reduced, codeblock.CodeStyleAuto)
}

func renderSearchResultsWithStyle(c *ui.Context, d *searchResultsDemo, width float32, reduced bool, codeStyle codeblock.CodeStyle) {
	d.advance(c)
	text := func(key string) string { return searchResultsCopy(c.Locale(), key) }
	if d.Narrow {
		width = min(width, 430)
	}
	ui.Column(c).Width(width).MaxWidthPercent(100).MinWidth(0).Gap(10).Children(func() {
		ui.Row(c.Key("entry")).Gap(8).AlignItems(ui.Center).Children(func() {
			paletteBtn := button.StyleButton(c, ui.ButtonBase(c.Key("palette-entry")).Label(text("Palette")), button.Style{Variant: button.Neutral, Size: button.Small}).OnClick(func() { d.Palette.Query = d.Search.Query; d.Palette.Open = true })
			paletteBtn.Children(func() {
				ui.Icon(c, icons.Search()).Size(14, 14).TextColor(c.Theme().TextMuted).Shrink(0).AccessHidden(true)
				ui.Text(c, text("Palette")).FontSize(theme.TokensOf(c).Typography.Caption).SingleLine()
			})
			ui.Row(c.Key("palette-keys")).Gap(4).AlignItems(ui.Center).AccessHidden(true).Children(func() {
				shortcut.Kbd(c.Key("ctrl"), "Ctrl", shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true})
				shortcut.Kbd(c.Key("k"), "K", shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true})
				ui.Text(c, "→").FontSize(11).TextColor(c.Theme().TextMuted)
				shortcut.Kbd(c.Key("tab"), "Tab", shortcut.KbdOptions{Size: shortcut.CapSmall, Muted: true})
			})
		})
		panel := ui.Column(c.Key("workspace")).FillWidth().MinWidth(0).Hidden(d.Opened != nil)
		panel.Children(func() {
			liveTint := d.TintEdit.PreviewTint(d.IconTint)
			searchresults.Panel(c.Key("results"), &d.Search, searchresults.Options{Width: width, Height: 480, ReduceMotion: reduced, IconTint: liveTint,
				OnSearch: func(r searchresults.Request) { d.submit(r, c.Now()) }, OnOpen: d.open,
				Preview: func(c *ui.Context, p searchresults.Preview) ui.Element {
					var selectedEditor ui.Element
					doc := p.Result.Document()
					r := d.reader(doc)
					m := p.Result.Match()
					if p.Active && r.Reveal != p.Reveal {
						r.State.Select(m.Start, m.End)
						r.Reveal = p.Reveal
					}
					tok := theme.TokensOf(c)
					nonCurrentTint := tok.Accent.Amber.Mark.Alpha(0.28)
					if tok.Mode == theme.AppearanceDark {
						nonCurrentTint = tok.Accent.Amber.Mark.Alpha(0.24)
					} else if tok.Mode == theme.AppearanceBlack {
						nonCurrentTint = tok.Accent.Amber.Mark.Alpha(0.32)
					}
					q := searchmatch.Compile(d.Search.RanQuery(), searchmatch.ModeSubstring)
					bgs := r.State.TextBackgrounds[:0]
					if !q.Empty() {
						for _, sp := range q.Spans(doc.Text()) {
							if !sp.Matched || (sp.Start == m.Start && sp.End == m.End) {
								continue
							}
							bgs = append(bgs, editor.TextBackground{Start: sp.Start, End: sp.End, Color: nonCurrentTint})
						}
					}
					r.State.TextBackgrounds = bgs
					// Every visited original document keeps a stable native subtree. No buffer
					// is reset when the hit changes or the narrow reader returns to the list.
					for _, original := range d.Documents {
						reader := d.Readers[original]
						if reader == nil {
							continue
						}
						frame := ui.Column(c.Key(original.ID())).FillWidth().MinWidth(0).Hidden(original != doc)
						frame.Children(func() {
							e := codeeditor.CodeEditor(c.Key("preview"), reader.State, codeeditor.Options{Title: original.Title(), Label: text("Preview"), Height: p.Height - 28, Style: codeStyle, HideHeader: true}).Bind(&reader.Handle)
							if original == doc {
								selectedEditor = e
							}
						})
						if original == doc && p.Active {
							searchresults.FadePreview(c, frame, p.Reveal, reduced)
						}
					}
					return selectedEditor
				},
			})
		})
		ui.Column(c.Key("destination")).FillWidth().MinWidth(0).Gap(8).Hidden(d.Opened == nil).Children(func() {
			if d.Opened == nil {
				return
			}
			doc := d.Opened
			r := d.reader(doc)
			ui.Row(c.Key("source-tools")).FillWidth().Height(36).Gap(8).AlignItems(ui.Center).Children(func() {
				button.StyleButton(c, ui.Button(c, text("Return")), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { d.Opened = nil; d.Search.FocusQuery(c) })
				sep := c.Theme().Border.Alpha(.6)
				if theme.ModeOf(c.Theme()) == theme.AppearanceBlack {
					sep = c.Theme().Border
				}
				ui.Box(c).Size(1, 14).Shrink(0).Background(sep)
				ui.Text(c, doc.Path()).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(c.Theme().TextMuted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…").Tooltip(doc.Path())
			})
			source := codeeditor.CodeEditor(c.Key(doc.ID()), r.Source, codeeditor.Options{Title: doc.Title(), Label: text("Source"), Height: 380, Style: codeStyle, Controls: true, Copy: true})
			if d.FocusSource {
				source.Focus()
				d.FocusSource = false
			}
		})
	})
	c.OnShortcut(ui.Ctrl, ui.KeyK, func() { d.Palette.Query = d.Search.Query; d.Palette.Open = true })
	c.OnShortcut(ui.Cmd, ui.KeyK, func() { d.Palette.Query = d.Search.Query; d.Palette.Open = true })
	commandpalette.Palette(c.Key("search-palette"), &d.Palette, nil, commandpalette.Options{OnSearch: func(query string) { d.Opened = nil; d.submit(d.Search.Begin(query), c.Now()); d.Search.FocusQuery(c) }})
}
func (s *State) searchResultsSections() documentDetail {
	d := s.SearchResults.demo(s.Browser.ModuleStageOnly)
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: searchResultsCopy(s.locale, "Title"),
			Preview: func(c *ui.Context, width float32) {
				stageWidth := width - 2
				if !s.Browser.ModuleStageOnly {
					stageWidth -= 2 * documentExampleInset
				}
				renderSearchResultsWithStyle(c, d, max(0, stageWidth), s.Reduced, s.codeStyle)
			},
			Settings: func(c *ui.Context) {
				ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
					ui.Row(c).Gap(8).Wrap().Children(func() {
						button.StyleButton(c, ui.Button(c, searchResultsCopy(c.Locale(), "Width")), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() { d.Narrow = !d.Narrow })
						for _, phase := range []string{"Loading", "Partial", "Failed"} {
							button.StyleButton(c, ui.Button(c, searchResultsCopy(c.Locale(), phase)), button.Style{Variant: button.Quiet, Size: button.Small}).OnClick(func() {
								d.Pending = nil
								r := d.Search.Begin(d.Search.Query)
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
					renderIconTintSection(c, "search-results-tint-section", &d.TintEdit, &d.IconTint)
				})
			},
		}},
		Code: searchResultsUsage,
	}
}
func searchResultsCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 451, ID: "search-results", Name: searchResultsCopy("zh-Hans", "Title"), ShortName: searchResultsCopy("zh-Hans", "Title"), Purpose: searchResultsCopy("zh-Hans", "Purpose"), NavigationGroup: "基础控件", NavigationModule: "搜索结果", Category: "布局与容器", Topic: "search-results", Guide: "search-results", sourceFile: "search_results.go", Measure: MeasureWide, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.searchResultsSections() }, render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.searchResultsSections(), size.ContentWidth)
		},
	}
}

const searchResultsUsage = `import (
 "fmt"
 "github.com/egoist/mygo/ui"
 "github.com/egoist/mygo/ui/editor"
 "github.com/mira-lake/mila-ui/ui/searchresults"
 "github.com/mira-lake/mila-ui/ui/codeeditor"
)
type SearchWorkspace struct {
 Results searchresults.State
 Document *searchresults.Document
 Reader editor.State
 Reveal uint64
 Open func(searchresults.Result)
}
func NewSearchWorkspace() *SearchWorkspace {
 doc := searchresults.NewDocument("motion", "v1", "copy.go", "ui/motion/copy.go", "package motion\n// AnimateTo follows its target.\n")
 return &SearchWorkspace{Document:doc, Reader:editor.State{Buffer:editor.NewBuffer(doc.Text()), ReadOnly:true}}
}
func (m *SearchWorkspace) View(c *ui.Context, parentWidth float32) {
 searchresults.Panel(c.Key("search"), &m.Results, searchresults.Options{
  Width:parentWidth, OnOpen:m.Open,
  OnSearch:func(request searchresults.Request) {
   var hits []searchresults.Result
   for i, at := range searchresults.Find(m.Document.Text(), request.Query()) {
    hit, err := searchresults.NewResult(fmt.Sprintf("motion:%d",i), m.Document, at)
    if err == nil { hits = append(hits,hit) }
   }
   m.Results.Apply(request,searchresults.Batch{Results:hits,Complete:true})
  },
  Preview:func(c *ui.Context,p searchresults.Preview) ui.Element {
   if p.Active && p.Reveal!=m.Reveal { at:=p.Result.Match(); m.Reader.Select(at.Start,at.End); m.Reveal=p.Reveal }
   return codeeditor.CodeEditor(c.Key("source"),&m.Reader,codeeditor.Options{Height:p.Height-62,Title:m.Document.Title()})
  },
 })
}`
