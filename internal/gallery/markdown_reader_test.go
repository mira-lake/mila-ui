package gallery

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func markdownImage(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	dir := os.Getenv("MILA_MARKDOWN_EVIDENCE")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tt.Image()); err != nil {
		t.Fatal(err)
	}
}
func TestMarkdownReaderGalleryForms(t *testing.T) {
	for i, id := range markdownReaderIDs {
		code := fmt.Sprintf("MarkdownReader-%02d", i+1)
		if i >= 12 && i <= 15 {
			code = fmt.Sprintf("MarkdownStream-%02d", i-11)
		}
		if i == 16 {
			code = "MarkdownReader-13"
		}
		group, module := "专业组件", "Markdown 阅读器"
		if i >= 12 && i <= 15 {
			group, module = "AI 组件", "流式回复"
		}
		e, ok := LookupCatalogCode(code)
		if !ok || e.ID != id || e.NavigationGroup != group || e.NavigationModule != module {
			t.Fatalf("invalid markdown identity: %+v", e)
		}
		for _, width := range []int{390, 1440} {
			for _, dark := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%d/%t", code, width, dark), func(t *testing.T) {
					s := New()
					defer s.Close()
					s.ComponentsOnly, s.Dark = true, dark
					s.RestoreBrowserLocation("#components/" + code)
					tt := ui.NewTester(s.View, width, 1050)
					if !tt.HasText(code) {
						t.Fatal("missing stable identity")
					}
					if i != 15 {
						r, ok := tt.Find("复制原始Markdown")
						if !ok || r.X < 0 || r.X+r.W > float32(width)+1 {
							t.Fatalf("reader toolbar unreachable: %+v", r)
						}
					}
					markdownImage(t, tt, fmt.Sprintf("%s-%d-dark-%t", code, width, dark))
				})
			}
		}
	}
}

func TestMarkdownStreamStartsFromItsCatalogPage(t *testing.T) {
	for _, i := range []int{12, 14, 15} {
		t.Run(markdownReaderIDs[i], func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Markdown" + fmt.Sprintf("Stream-%02d", i-11))
			tt := ui.NewTester(s.View, 1440, 1050)
			d := s.MarkdownReaders.Forms[i]
			if d == nil || s.Page != markdownReaderPage(i) {
				t.Fatalf("detail page did not own streaming demo: page=%d", s.Page)
			}
			if err := tt.Click(markdownCopy("zh-Hans", "Start")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			for n := 0; n < 40 && !d.Done; n++ {
				tt.Advance(150 * time.Millisecond)
			}
			tt.Advance(time.Second)
			if !d.Done || d.Chunk == 0 || !d.Revealed || !strings.Contains(d.Source, "完成了") {
				t.Fatalf("detail page stream did not finish: chunk=%d done=%t revealed=%t", d.Chunk, d.Done, d.Revealed)
			}
		})
	}
}

func TestMarkdownStreamCompletesIncompleteSyntaxOnDetailPage(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownStream-02")
	tt := ui.NewTester(s.View, 1440, 1050)
	d := s.MarkdownReaders.Forms[13]
	if d == nil || s.Page != markdownReaderPage(13) {
		t.Fatalf("detail page did not own syntax demo: page=%d", s.Page)
	}
	if err := tt.Click(markdownCopy("zh-Hans", "CompleteSyntax")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !d.Done || !d.Revealed || !strings.Contains(d.Source, "现在完成了") {
		t.Fatalf("detail syntax completion did not reveal: done=%t revealed=%t", d.Done, d.Revealed)
	}
}

func TestMarkdownStreamReplayStartsFromOriginalSource(t *testing.T) {
	for _, i := range []int{12, 14, 15} {
		t.Run(markdownReaderIDs[i], func(t *testing.T) {
			d := newMarkdownReaderDemo(i)
			base := d.StreamBase
			tt := ui.NewTester(func(c *ui.Context) { renderMarkdownReader(c, i, d, true) }, 620, 500)
			for run := 1; run <= 2; run++ {
				d.start(tt.Now())
				if d.Source != base {
					t.Fatalf("run %d started from stale source: %q", run, d.Source)
				}
				tt.Frame()
				for n := 0; n < 40 && !d.Done; n++ {
					tt.Advance(150 * time.Millisecond)
				}
				tt.Advance(time.Second)
				if !d.Done || !d.Revealed {
					t.Fatalf("run %d did not finish: done=%t revealed=%t", run, d.Done, d.Revealed)
				}
				if got := strings.Count(d.Source, "先保留原文"); got != 1 {
					t.Fatalf("run %d duplicated the reply: %d occurrences", run, got)
				}
			}
		})
	}
}

func TestMarkdownReaderStreamAndOriginalOwner(t *testing.T) {
	d := newMarkdownReaderDemo(12)
	active := true
	tt := ui.NewTester(func(c *ui.Context) { renderMarkdownReader(c, 12, d, active) }, 620, 500)
	d.start(tt.Now())
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if d.Chunk == 0 {
		t.Fatal("stream did not append")
	}
	active = false
	tt.Frame()
	before := d.Source
	tt.Advance(2 * time.Second)
	if d.Source != before {
		t.Fatal("hidden demo kept scheduling host appends")
	}
	active = true
	tt.Frame()
	for n := 0; n < 30 && !d.Done; n++ {
		tt.Advance(150 * time.Millisecond)
	}
	tt.Advance(time.Second)
	if !d.Done || !d.Revealed || !strings.Contains(d.Source, "完成了") {
		t.Fatal("stream did not reach real host+visual completion")
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-01")
	tt = ui.NewTester(s.View, 1440, 1050)
	detail := s.MarkdownReaders.Forms[0]
	detail.Reader.Scroll.Y = 80
	if err := tt.Click(navigationText("zh-Hans", "Markdown 阅读器")); err != nil {
		t.Fatal(err)
	}
	if s.MarkdownReaders.Modules[0] == detail {
		t.Fatal("detail/module native owner shared")
	}
	s.RestoreBrowserLocation("#components/MarkdownReader-01")
	tt.Frame()
	if s.MarkdownReaders.Forms[0] != detail {
		t.Fatal("return replaced original reader state")
	}
}
func TestMarkdownReaderSourceModeAndIncompleteSyntax(t *testing.T) {
	d := newMarkdownReaderDemo(9)
	tt := ui.NewTester(func(c *ui.Context) { renderMarkdownReader(c, 9, d, true) }, 620, 480)
	tt.Click("复制原始Markdown")
	if tt.Clipboard() != d.Source {
		t.Fatal("exact source changed")
	}
	tt.Click(markdownCopy("zh-Hans", "ViewSource"))
	if !d.Raw || !tt.HasText(d.Source) || !tt.HasText(markdownCopy("zh-Hans", "ViewRendered")) {
		t.Fatal("raw composition did not show original source")
	}
	tt.Click(markdownCopy("zh-Hans", "ViewRendered"))
	if d.Raw || !tt.HasText("原始文稿") || !tt.HasText(markdownCopy("zh-Hans", "ViewSource")) {
		t.Fatal("rendered mode did not return")
	}
	tt.SetLocale("en")
	if err := tt.Click(markdownCopy("en", "ViewSource")); err != nil || !d.Raw || !tt.HasText(markdownCopy("en", "ViewRendered")) {
		t.Fatal("English source action did not match the mode", err)
	}
	if err := tt.Click(markdownCopy("en", "ViewRendered")); err != nil || d.Raw {
		t.Fatal("English rendered action did not return", err)
	}
	for _, p := range markdownPartial {
		d = newMarkdownReaderDemo(13)
		d.Source = p.Open
		tt = ui.NewTester(func(c *ui.Context) { renderMarkdownReader(c, 13, d, true) }, 620, 480)
		d.Source, d.Done = p.Closed, true
		tt.Frame()
		if !d.Revealed {
			t.Fatalf("completed syntax stayed unrevealed: %s", p.ID)
		}
	}
}
func TestUsageSyntaxFenceRetainsAllCode(t *testing.T) {
	for _, source := range []string{"value := 42", "fmt.Println(\"```go\")\n", strings.Repeat("// line\n", 90)} {
		s := usageSyntax{}
		s.set(source)
		doc := parser.Parse(s.Markdown)
		blocks := slices.Collect(doc.Children(0))
		if len(blocks) != 1 || doc.Block(blocks[0]).Kind != parser.CodeBlock {
			t.Fatal("source broke out of its code fence")
		}
		want := source
		if !strings.HasSuffix(want, "\n") {
			want += "\n"
		}
		if doc.Lines(blocks[0]) != want {
			t.Fatal("highlight wrapper changed code")
		}
		first := s.Markdown
		s.set(source)
		if s.Markdown != first {
			t.Fatal("unchanged snippet wrapper changed")
		}
	}
}
func TestMarkdownReaderModuleAndEnglish(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/module/markdown-reader")
	tt := ui.NewTester(s.View, 1440, 1050)
	markdownImage(t, tt, "module-markdown")
	s.RestoreBrowserLocation("#components/MarkdownReader-09")
	tt.SetLocale("en")
	tt.Frame()
	markdownImage(t, tt, "english-themes")
	if !tt.HasText("Markdown Themes and Density") {
		t.Fatal("English title missing")
	}
}

func TestMarkdownReaderPaletteSnapshots(t *testing.T) {
	d := newMarkdownReaderDemo(8)
	tt := ui.NewTester(func(c *ui.Context) { renderMarkdownReader(c, 8, d, true) }, 740, 480)
	for _, style := range []string{"mila", "classic", "catppuccin"} {
		for _, mode := range []string{"light", "dark"} {
			d.Style, d.Mode = style, mode
			tt.Frame()
			if d.Reader.Native.Theme.CodeColors == nil {
				t.Fatal("code palette missing")
			}
			markdownImage(t, tt, "palette-"+style+"-"+mode)
		}
	}
}

func TestMarkdownReaderExplicitModeInheritsHostThemeChanges(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(fmt.Sprint(dark), func(t *testing.T) {
			d := newMarkdownReaderDemo(0)
			d.Mode = "light"
			if dark {
				d.Mode = "dark"
			}
			parent := theme.Theme(dark)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(parent)
				renderMarkdownReader(c, 0, d, true)
			}, 740, 480)
			first := d.surfaceTheme
			tt.Frame()
			if d.surfaceTheme != first {
				t.Fatal("unchanged parent reconstructed the local theme")
			}
			parent = theme.NewAppearance(theme.AppearanceOptions{HighContrast: true, Mode: theme.AppearanceLight}).Theme
			if dark {
				parent = theme.NewAppearance(theme.AppearanceOptions{HighContrast: true, Mode: theme.AppearanceDark}).Theme
			}
			parent.FontSize, parent.Spacing = 18, 6
			tt.Frame()
			if d.surfaceTheme.Text != parent.Text || d.surfaceTheme.TextMuted != parent.TextMuted ||
				d.surfaceTheme.FontSize != parent.FontSize || d.surfaceTheme.Spacing != parent.Spacing ||
				d.Reader.Native.Theme.Headings[0].Color != parent.Text {
				t.Fatal("explicit color mode kept stale host colors or typography")
			}
		})
	}
}

func TestMarkdownFindFixtureAndRegistration(t *testing.T) {
	entry, ok := LookupCatalogCode("MarkdownReader-13")
	if !ok || entry.Index != 613 || entry.ID != "markdown-reader-find" {
		t.Fatal("find identity collision", entry)
	}
	source := markdownFindDocument()
	if strings.Count(source, "## 阅读阶段 ") != 18 || !strings.Contains(source, "压**缩**") {
		t.Fatal("find fixture lost long formatted document")
	}
	t.Logf("find fixture: %d source bytes, 18 reading stages, 7 visible keyword matches", len(source))
}

func TestMarkdownFindGalleryRefreshesLanguage(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-13")
	tt := ui.NewTester(s.View, 1440, 1050)
	if markdown.FindAvailable() {
		if err := tt.Click("文内查找"); err != nil {
			t.Fatal(err)
		}
		tt.Type("压缩")
		if !tt.HasText("1/7") {
			t.Fatal("find did not index the displayed document")
		}
	}
	tt.SetLocale("en")
	tt.Frame()
	if mode, ok := tt.AccessByRole(ui.RolePopUpButton, "Code appearance"); !ok || mode.Value != "Follow app" {
		t.Fatalf("appearance setting did not refresh: %+v", mode)
	}
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Code theme"); !ok {
		t.Fatal("code theme setting did not refresh")
	}
	if !markdown.FindAvailable() {
		return
	}
	if !tt.HasText("1/7") || !tt.Focused("Find text") {
		t.Fatal("language refresh dropped the query or its focus")
	}
	for range 4 {
		tt.Key(0, ui.KeyEnter)
	}
	if !tt.HasText("5/7") {
		t.Fatal("find did not reach the code match")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if copied := tt.Clipboard(); !strings.Contains(copied, "上下文压缩指南") ||
		!strings.Contains(copied, "const keepOriginal = true") || !strings.Contains(copied, "阅读阶段 18") {
		t.Fatal("closing find after a code jump lost continuous document copy")
	}
}

func TestMarkdownStreamSelectionFormAnimatesAndRetainsCopy(t *testing.T) {
	d := newMarkdownReaderDemo(14)
	tt := ui.NewTester(func(c *ui.Context) { renderMarkdownReader(c, 14, d, true) }, 760, 500)
	r, ok := tt.Find(strings.TrimSpace(d.StreamBase))
	if !ok {
		t.Fatal("selection form's original text missing")
	}
	tt.Press(r.X+2, r.Y+10)
	tt.Move(r.X+90, r.Y+10)
	tt.Release(r.X+90, r.Y+10)
	tt.Key(ui.Cmd, ui.KeyC)
	selected := tt.Clipboard()
	if selected == "" {
		t.Fatal("selection form has no native selection")
	}
	d.start(tt.Now())
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if d.Chunk == 0 || d.Revealed {
		t.Fatal("selection form skipped the new text's entrance")
	}
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != selected {
		t.Fatal("selection form lost original copy while animating")
	}
	markdownImage(t, tt, "stream-selection-arrival")
	for n := 0; n < 40 && !d.Done; n++ {
		tt.Advance(150 * time.Millisecond)
	}
	tt.Advance(time.Second)
	if !d.Done || !d.Revealed {
		t.Fatal("selection form did not finish its entrance")
	}
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != selected {
		t.Fatal("selection form lost original copy after completion")
	}
}
