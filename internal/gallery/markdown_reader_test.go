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
	"github.com/mira-lake/mila-ui/ui/motion"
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
		if i == 17 {
			code = "MarkdownReader-14"
		}
		group, module := "阅读与开发", "Markdown 阅读器"
		if i >= 12 && i <= 15 {
			group, module = "AI 对话与执行", "流式回复"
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
					if i != 15 && i != 17 {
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

func longMarkdownPage(t *testing.T, height int) (*State, *ui.Tester) {
	t.Helper()
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-12")
	tt := ui.NewTester(s.View, 1440, height)
	tt.Frame()
	return s, tt
}

const section24Paragraph = "第24节说明。原生Markdown缓存解析与文字布局，每帧仍构造文档块；更长历史应由宿主按章节或消息组织。"

func TestMarkdownReaderSectionJump(t *testing.T) {
	for _, tc := range []struct {
		action string
		height int
		outerY float32
	}{
		{"link", 900, 0}, {"settings", 900, 0},
		{"link", 900, 240}, {"settings", 900, 240},
		{"settings", 720, 460}, {"settings", 720, 500}, {"settings", 720, 535},
	} {
		t.Run(fmt.Sprintf("%s/%d/outer-%g", tc.action, tc.height, tc.outerY), func(t *testing.T) {
			s, tt := longMarkdownPage(t, tc.height)
			if tc.outerY != 0 {
				*s.documentState().collapsed("go-code") = false
				tt.Frame()
			}
			doc := s.documentStateFor(s.Page)
			firstHeading, headingOK := tt.Find("Section 1")
			firstBody, bodyOK := tt.Find(strings.Replace(section24Paragraph, "第24节", "第1节", 1))
			if !headingOK || !bodyOK || firstHeading.H < theme.TokensFor(nil).Typography.ReadingSize || firstBody.H < theme.TokensFor(nil).Typography.ReadingSize {
				t.Fatal("first section is clipped before navigation")
			}
			if tc.outerY != 0 {
				tt.Wheel(1380, float32(tc.height)-80, 0, tc.outerY)
				tt.Advance(time.Second)
			}
			if doc.Scroll.Y != tc.outerY {
				t.Fatalf("outer scroll before jump = %g, want %g", doc.Scroll.Y, tc.outerY)
			}
			if tc.action == "link" {
				link, ok := tt.AccessByRole(ui.RoleLink, "跳到第24节")
				if !ok || link.Bounds.H <= 0 {
					t.Fatalf("section link missing or clipped: %+v", link)
				}
				tt.ClickAt(link.Bounds.X+4, link.Bounds.Y+link.Bounds.H/2)
			} else if err := tt.Click(markdownCopy(s.locale, "LastSection")); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			heading, ok := tt.Find("Section 24")
			body, found := tt.Find(section24Paragraph)
			viewport, visible := tt.Find("document")
			wantBody := min(firstBody.H, viewport.H-(firstBody.Y-firstHeading.Y))
			if !visible || !ok || !found || heading.Y+1 < viewport.Y || heading.H+1 < firstHeading.H ||
				body.Y < heading.Y+heading.H || wantBody < theme.TokensFor(nil).Typography.ReadingSize || body.H+1 < wantBody {
				t.Fatalf("section in %+v: heading=%+v paragraph=%+v, want paragraph height %g", viewport, heading, body, wantBody)
			}
			if doc.Scroll.Y != tc.outerY {
				t.Fatalf("jump moved outer scroll to %g, want %g", doc.Scroll.Y, tc.outerY)
			}
		})
	}
}

func TestMarkdownReaderSectionJumpBeforeLayout(t *testing.T) {
	d := newMarkdownReaderDemo(11)
	d.Reader.Native.OnLink("#section-24")
	tt := ui.NewTester(func(c *ui.Context) { renderMarkdownReader(c, 11, d, true) }, 760, 480)
	tt.Advance(time.Second)
	body, ok := tt.Find(section24Paragraph)
	if !ok || body.H < theme.TokensFor(nil).Typography.ReadingSize || d.Reader.Scroll.Y <= 0 {
		t.Fatalf("jump requested before layout: paragraph=%+v scroll=%g", body, d.Reader.Scroll.Y)
	}
}

func TestMarkdownReaderSectionJumpInterruptAndRepeat(t *testing.T) {
	s, tt := longMarkdownPage(t, 900)
	reader := &s.MarkdownReaders.Forms[11].Reader
	link, ok := tt.Find("跳到第24节")
	if !ok {
		t.Fatal("section link missing")
	}
	x, y := link.X+4, link.Y+link.H/2
	tt.ClickAt(x, y)
	tt.Advance(60 * time.Millisecond)
	if !reader.Scroll.Scrolling() || reader.Scroll.Y <= 0 {
		t.Fatal("section link did not start a glide")
	}
	beforeWheel := reader.Scroll.Y
	tt.Wheel(x, y, 0, -80)
	tt.Advance(time.Second)
	interrupted := reader.Scroll.Y
	if reader.Scroll.Scrolling() || interrupted >= beforeWheel {
		t.Fatalf("wheel during glide at %g, reader settled at %g", beforeWheel, interrupted)
	}
	if err := tt.Click(markdownCopy(s.locale, "LastSection")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	body, ok := tt.Find(section24Paragraph)
	if !ok || body.H < theme.TokensFor(nil).Typography.ReadingSize || reader.Scroll.Y <= interrupted {
		t.Fatalf("repeat jump after wheel: paragraph=%+v inner=%g", body, reader.Scroll.Y)
	}
	tt.Press(body.X+2, body.Y+4)
	tt.Move(body.X+body.W-8, body.Y+body.H-4)
	tt.Release(body.X+body.W-8, body.Y+body.H-4)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != section24Paragraph {
		t.Fatalf("copy of the visible paragraph = %q", got)
	}
}

func TestMarkdownReaderSectionJumpExternalLink(t *testing.T) {
	d := newMarkdownReaderDemo(11)
	const dest = "https://example.test/guide"
	d.Source = "[Guide](" + dest + ")\n\n" + d.Source
	tt := ui.NewTester(func(c *ui.Context) { renderMarkdownReader(c, 11, d, true) }, 760, 480)
	link, ok := tt.AccessByRole(ui.RoleLink, "Guide")
	if !ok {
		t.Fatal("external link missing")
	}
	tt.ClickAt(link.Bounds.X+4, link.Bounds.Y+link.Bounds.H/2)
	tt.Advance(time.Second)
	if d.Feedback != dest || d.Reader.Scroll.Y != 0 || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("external link: feedback=%q scroll=%g opened=%v", d.Feedback, d.Reader.Scroll.Y, tt.OpenedURLs())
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
	zh := markdownFindDocument("zh-Hans")
	if strings.Count(zh, "## 阅读阶段 ") != 18 || !strings.Contains(zh, "压**缩**") {
		t.Fatal("Chinese find fixture lost long formatted document")
	}
	en := markdownFindDocument("en")
	if strings.Count(en, "## Reading Stage ") != 18 || !strings.Contains(en, "co**mpaction**") ||
		!strings.Contains(en, "const keepOriginal = true") {
		t.Fatal("English find fixture lost long formatted document")
	}
	t.Logf("find fixtures: zh=%d bytes, en=%d bytes, 18 reading stages, 7 keyword matches", len(zh), len(en))
}

func TestMarkdownFindGalleryRefreshesLanguage(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-13")
	tt := ui.NewTester(s.View, 1440, 1050)
	if !tt.HasText("上下文压缩指南") {
		t.Fatal("Chinese find document missing")
	}
	if markdown.FindAvailable() {
		if err := tt.Click("文内查找"); err != nil {
			t.Fatal(err)
		}
		tt.Type("压缩")
		if !tt.HasText("1/7") {
			t.Fatal("find did not index the displayed Chinese document")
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
	if !tt.HasText("Context Compaction Guide") {
		t.Fatal("English find document did not replace Chinese copy")
	}
	shot(t, tt, "markdown-13-en")
	if !markdown.FindAvailable() {
		return
	}
	if !tt.Focused("Find text") {
		t.Fatal("language refresh dropped find input focus")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("compaction")
	if !tt.HasText("1/7") {
		t.Fatal("find did not index the displayed English document")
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
	if copied := tt.Clipboard(); !strings.Contains(copied, "Context Compaction Guide") ||
		!strings.Contains(copied, "const keepOriginal = true") || !strings.Contains(copied, "Reading Stage 18") {
		t.Fatal("closing find after a code jump lost continuous document copy")
	}
}

func TestMarkdownReaderFocusRailEnglishAndScrollbarClearance(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-14")
	var scrollBounds, bubbleBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		s.View(c)
		if d := s.MarkdownReaders.Forms[17]; d != nil {
			scrollBounds = d.ThreadRail.Scroll.Bounds(c)
			bubbleBounds = d.Handles[1].Bounds(c)
		}
	}, 1440, 1300)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("P99 latency on the product detail endpoint") || !tt.HasText("Read 6 files and searched 14 call sites") {
		t.Fatal("English conversation thread content missing in MarkdownReader-14")
	}
	if tt.HasText("最近高峰期商品详情接口") {
		t.Fatal("Chinese conversation text remained under English locale")
	}
	clearance := (scrollBounds.X + scrollBounds.W) - (bubbleBounds.X + bubbleBounds.W)
	if scrollBounds.W <= 0 || bubbleBounds.W <= 0 || clearance < 16 {
		t.Fatalf("user bubble overlaps scrollbar track: scroll=%+v bubble=%+v clearance=%g", scrollBounds, bubbleBounds, clearance)
	}
	shot(t, tt, "markdown-14-en-conversation")

	d := s.MarkdownReaders.Forms[17]
	d.FocusMode = "document"
	tt.Frame()
	shot(t, tt, "markdown-14-en-document")
	if !tt.HasText("Spatial Anchoring for Long-Form Reading") {
		t.Fatal("English focus-rail document missing")
	}
	if tt.HasText("长文阅读的空间锚定") {
		t.Fatal("Chinese focus-rail document remained under English locale")
	}
	if err := tt.Click(markdownCopy("en", "JumpTable")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Layout Rhythm Reference") || d.Reader.Scroll.Y <= 0 {
		t.Fatalf("English Jump to table did not scroll to table heading: scrollY=%g", d.Reader.Scroll.Y)
	}
	if err := tt.Click(markdownCopy("en", "JumpCode")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("Core Tracking Implementation") {
		t.Fatal("English Jump to code block did not scroll to code heading")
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

func TestMarkdownStreamFollowPillAndCodeBlockScrollbarClearance(t *testing.T) {
	d := newMarkdownReaderDemo(15)
	var listBounds, replyBounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(380).Children(func() { renderMarkdownReader(c, 15, d, true) })
		listBounds = d.StreamScroll.Bounds(c)
		replyBounds = d.Handles[2].Bounds(c)
	}, 420, 460)
	tt.SetLocale("en")
	d.start(tt.Now())
	tt.Frame()
	// Stream until the conversation overflows the 380-DIP stage viewport.
	for range 5 {
		tt.Advance(120 * time.Millisecond)
	}
	if d.StreamScroll.MaxY <= 0 {
		t.Fatalf("expected streaming messages to overflow viewport, maxY=%g", d.StreamScroll.MaxY)
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); shown {
		t.Fatal("follow pill appeared while already auto-following at the end")
	}

	// Scroll up mid-stream to pause auto-follow, then let additional chunks arrive.
	tt.Wheel(190, 200, 0, -240)
	tt.Advance(200 * time.Millisecond)
	if d.List.AtEnd() {
		t.Fatalf("wheel scroll up did not pause auto-follow: y=%g maxY=%g", d.StreamScroll.Y, d.StreamScroll.MaxY)
	}
	tt.Advance(250 * time.Millisecond)
	pill, ok := tt.AccessByRole(ui.RoleButton, "Latest output")
	if !ok || pill.Bounds.W <= 0 || pill.Bounds.H <= 0 {
		t.Fatalf("floating follow pill did not appear after new content arrived below: %+v", pill)
	}

	// Clicking the pill resumes bottom-follow and hides the pill.
	tt.ClickAt(pill.Bounds.X+pill.Bounds.W/2, pill.Bounds.Y+pill.Bounds.H/2)
	tt.Advance(time.Second)
	if !d.List.AtEnd() {
		t.Fatalf("clicking follow pill did not return to end: y=%g maxY=%g", d.StreamScroll.Y, d.StreamScroll.MaxY)
	}
	if _, stillShown := tt.AccessByRole(ui.RoleButton, "Latest output"); stillShown {
		t.Fatal("follow pill stayed visible after returning to latest")
	}
	// Finish streaming and verify auto-follow stays engaged through completion.
	for range 12 {
		tt.Advance(120 * time.Millisecond)
	}
	tt.Advance(time.Second)
	if !d.Done || !d.List.AtEnd() {
		t.Fatalf("auto-follow did not stay engaged after pill click: done=%t atEnd=%t", d.Done, d.List.AtEnd())
	}

	// Rendered reply content and code blocks leave end clearance for the stage scrollbar track.
	clearance := (listBounds.X + listBounds.W) - (replyBounds.X + replyBounds.W)
	if listBounds.W <= 0 || replyBounds.W <= 0 || clearance < 13.5 {
		t.Fatalf("reply markdown reaches into the stage vertical scrollbar track: list=%+v reply=%+v clearance=%g", listBounds, replyBounds, clearance)
	}
}

func TestMarkdownStreamUpwardWheelCancelsLatestOutputGlide(t *testing.T) {
	d := newMarkdownReaderDemo(15)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(380).Children(func() { renderMarkdownReader(c, 15, d, true) })
	}, 420, 460)
	tt.SetLocale("en")
	d.start(tt.Now())
	tt.Frame()
	for range 5 {
		tt.Advance(120 * time.Millisecond)
	}
	if d.StreamScroll.MaxY <= 0 {
		t.Fatalf("expected streaming messages to overflow viewport, maxY=%g", d.StreamScroll.MaxY)
	}
	// Scroll up mid-stream and let a chunk arrive so Latest output appears.
	tt.Wheel(190, 200, 0, -240)
	tt.Advance(200 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	pill, ok := tt.AccessByRole(ui.RoleButton, "Latest output")
	if !ok {
		t.Fatal("floating Latest output pill missing before click")
	}

	// Click Latest output to begin smooth glide, then immediately wheel upward mid-glide to interrupt.
	tt.ClickAt(pill.Bounds.X+pill.Bounds.W/2, pill.Bounds.Y+pill.Bounds.H/2)
	tt.Advance(60 * time.Millisecond)
	tt.Wheel(190, 200, 0, -240)
	tt.Advance(250 * time.Millisecond)
	// Append additional content below while scrolled up and rebuild.
	d.Source += "\nExtra trailing paragraph after wheel interruption.\n"
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if d.List.AtEnd() || d.StreamScroll.Y >= d.StreamScroll.MaxY-20 {
		t.Fatalf("upward wheel during Latest output glide was hijacked back to bottom: atEnd=%t y=%g maxY=%g", d.List.AtEnd(), d.StreamScroll.Y, d.StreamScroll.MaxY)
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
		t.Fatalf("Latest output pill did not reappear after interrupting glide with upward wheel: atEnd=%t hasNew=%t resuming=%t y=%g maxY=%g", d.List.AtEnd(), d.hasNewBelow, d.resumingFollow, d.StreamScroll.Y, d.StreamScroll.MaxY)
	}
}

func TestMarkdownReaderFocusRailUsageCacheRoundTrip(t *testing.T) {
	d := newMarkdownReaderDemo(17)
	convFirst := markdownReaderUsage(17, d)
	for _, want := range []string{"markdown.FocusRail(", "sc.Track(", "Enabled:      true", "ReduceMotion: false"} {
		if !strings.Contains(convFirst, want) {
			t.Fatalf("conversation mode snippet missing %q:\n%s", want, convFirst)
		}
	}

	d.FocusMode = "document"
	docSrc := markdownReaderUsage(17, d)
	if strings.Contains(docSrc, "markdown.FocusRail(") || !strings.Contains(docSrc, "FocusRail:true, ReduceMotion:false, TrackHeadings:true") {
		t.Fatalf("document mode snippet did not switch cleanly:\n%s", docSrc)
	}

	d.FocusMode = "conversation"
	convBack := markdownReaderUsage(17, d)
	if convBack != convFirst {
		t.Fatalf("conversation -> document -> conversation did not restore conversation snippet:\ngot:\n%s\nwant:\n%s", convBack, convFirst)
	}

	d.FocusRail = false
	d.ReduceMotion = true
	convToggled := markdownReaderUsage(17, d)
	if !strings.Contains(convToggled, "Enabled:      false") || !strings.Contains(convToggled, "ReduceMotion: true") {
		t.Fatalf("conversation snippet did not reflect FocusRail/ReduceMotion toggles:\n%s", convToggled)
	}
}

func TestMarkdownReaderFocusRailCopiedUsage(t *testing.T) {
	convDemo := newMarkdownReaderDemo(17)
	convSetup, convView, ok := strings.Cut(markdownReaderUsage(17, convDemo), "\n\n// In View:")
	if !ok {
		t.Fatal("conversation snippet missing setup/view split")
	}

	docDemo := newMarkdownReaderDemo(17)
	docDemo.FocusMode = "document"
	docDemo.ReduceMotion = true
	docSetup, docView, ok := strings.Cut(markdownReaderUsage(17, docDemo), "\n// In View;")
	if !ok {
		t.Fatal("document snippet missing setup/view split")
	}

	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/ui"
)
func TestCopiedMarkdownFocusRailUsage(t *testing.T) {
	t.Run("conversation", func(t *testing.T) {
		active := true
		replySources := [2]string{"First reply", "Second reply"}
		renderToolSummary := func(c *ui.Context, text string) { ui.Text(c, text) }
` + convSetup + `
		tt := ui.NewTester(func(c *ui.Context) {
` + "// In View:" + convView + `
		}, 680, 600)
		tt.Frame()
	})
	t.Run("document", func(t *testing.T) {
		active := true
		source := "# Heading\n\nParagraph text.\n"
		openOriginalDocumentLink := func(string) {}
` + docSetup + `
		tt := ui.NewTester(func(c *ui.Context) {
` + "// In View;" + docView + `
		}, 680, 560)
		tt.Frame()
	})
}
`
	testCopiedUsage(t, source, "TestCopiedMarkdownFocusRailUsage")
}

func TestMarkdownReaderWindowReducedJump(t *testing.T) {
	d := newMarkdownReaderDemo(11)
	tt := ui.NewTester(func(c *ui.Context) {
		motion.Adopt(c, motion.Policy{ReduceMotion: true})
		renderMarkdownReader(c, 11, d, true)
	}, 760, 480)
	if d.Reader.Scroll.MaxY <= 0 || d.Reader.Scroll.Y != 0 {
		t.Fatal("expected scrollable document at top")
	}
	d.jumpEndRequested = true
	tt.Frame()
	s := &d.Reader.Scroll
	if s.Scrolling() || s.Y != s.MaxY {
		t.Fatalf("jump left scroll at %v/%v, scrolling=%v", s.Y, s.MaxY, s.Scrolling())
	}
}
