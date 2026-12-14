package gallery

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeblock"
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
					tt := newGalleryTester(t, s.View, float32(width), 1050)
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

func longMarkdownPage(t *testing.T, height int, expandCode bool) (*State, *ui.Tester) {
	t.Helper()
	s := New()
	t.Cleanup(s.Close)
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-12")
	if expandCode {
		*s.documentState().collapsed("go-code") = false
	}
	tt := newGalleryTester(t, s.View, 1440, float32(height))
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
			s, tt := longMarkdownPage(t, tc.height, tc.outerY != 0)
			doc := s.documentStateFor(s.Page)
			firstHeading, headingOK := tt.Find("Section 1")
			firstBody, bodyOK := tt.Find(strings.Replace(section24Paragraph, "第24节", "第1节", 1))
			if !headingOK || !bodyOK || firstHeading.H < theme.TokensFor(nil).Typography.ReadingSize || firstBody.H < theme.TokensFor(nil).Typography.ReadingSize {
				t.Fatal("first section is clipped before navigation")
			}
			if tc.outerY != 0 {
				tt.Wheel(ui.Point{X: 1380, Y: float32(tc.height) - 80}, 0, tc.outerY, false, 0)
				tt.Advance(time.Second)
			}
			if doc.Scroll.Y() != tc.outerY {
				t.Fatalf("outer scroll before jump = %g, want %g", doc.Scroll.Y(), tc.outerY)
			}
			if tc.action == "link" {
				link, ok := tt.AccessByRole(ui.RoleLink, "跳到第24节")
				if !ok || link.Bounds.H <= 0 {
					t.Fatalf("section link missing or clipped: %+v", link)
				}
				tt.ClickAt(ui.Point{X: link.Bounds.X + 4, Y: link.Bounds.Y + link.Bounds.H/2})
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
			if doc.Scroll.Y() != tc.outerY {
				t.Fatalf("jump moved outer scroll to %g, want %g", doc.Scroll.Y(), tc.outerY)
			}
		})
	}
}

func TestMarkdownReaderSectionJumpBeforeLayout(t *testing.T) {
	d := newMarkdownReaderDemo(11)
	d.Reader.Native.OnLink("#section-24")
	tt := newGalleryTester(t, func() { renderMarkdownReader(11, d, true) }, 760, 480)
	tt.Advance(time.Second)
	body, ok := tt.Find(section24Paragraph)
	if !ok || body.H < theme.TokensFor(nil).Typography.ReadingSize || d.Reader.Scroll().Y() <= 0 {
		t.Fatalf("jump requested before layout: paragraph=%+v scroll=%g", body, d.Reader.Scroll().Y())
	}
}

func TestMarkdownReaderSectionJumpInterruptAndRepeat(t *testing.T) {
	s, tt := longMarkdownPage(t, 900, false)
	reader := &s.MarkdownReaders.Forms[11].Reader
	link, ok := tt.Find("跳到第24节")
	if !ok {
		t.Fatal("section link missing")
	}
	x, y := link.X+4, link.Y+link.H/2
	tt.ClickAt(ui.Point{X: x, Y: y})
	tt.Advance(60 * time.Millisecond)
	if !reader.Scroll().Scrolling() || reader.Scroll().Y() <= 0 {
		t.Fatal("section link did not start a glide")
	}
	beforeWheel := reader.Scroll().Y()
	tt.Wheel(ui.Point{X: x, Y: y}, 0, -80, false, 0)
	tt.Advance(time.Second)
	interrupted := reader.Scroll().Y()
	if reader.Scroll().Scrolling() || interrupted >= beforeWheel {
		t.Fatalf("wheel during glide at %g, reader settled at %g", beforeWheel, interrupted)
	}
	if err := tt.Click(markdownCopy(s.locale, "LastSection")); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	body, ok := tt.Find(section24Paragraph)
	if !ok || body.H < theme.TokensFor(nil).Typography.ReadingSize || reader.Scroll().Y() <= interrupted {
		t.Fatalf("repeat jump after wheel: paragraph=%+v inner=%g", body, reader.Scroll().Y())
	}
	tt.Press(ui.Point{X: body.X + 2, Y: body.Y + 4}, 0)
	tt.MoveTo(ui.Point{X: body.X + body.W - 8, Y: body.Y + body.H - 4})
	tt.Release(ui.Point{X: body.X + body.W - 8, Y: body.Y + body.H - 4})
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != section24Paragraph {
		t.Fatalf("copy of the visible paragraph = %q", got)
	}
}

func TestMarkdownReaderSectionJumpExternalLink(t *testing.T) {
	d := newMarkdownReaderDemo(11)
	const dest = "https://example.test/guide"
	d.Source.Set("[Guide](" + dest + ")\n\n" + d.Source.Get())
	tt := newGalleryTester(t, func() { renderMarkdownReader(11, d, true) }, 760, 480)
	link, ok := tt.AccessByRole(ui.RoleLink, "Guide")
	if !ok {
		t.Fatal("external link missing")
	}
	tt.ClickAt(ui.Point{X: link.Bounds.X + 4, Y: link.Bounds.Y + link.Bounds.H/2})
	tt.Advance(time.Second)
	if d.Feedback.Get() != dest || d.Reader.Scroll().Y() != 0 || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("external link: feedback=%q scroll=%g opened=%v", d.Feedback.Get(), d.Reader.Scroll().Y(), tt.OpenedURLs())
	}
}

func TestMarkdownStreamStartsFromItsCatalogPage(t *testing.T) {
	for _, i := range []int{12, 14, 15} {
		t.Run(markdownReaderIDs[i], func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/Markdown" + fmt.Sprintf("Stream-%02d", i-11))
			tt := newGalleryTester(t, s.View, 1440, 1050)
			d := s.MarkdownReaders.Forms[i]
			if d == nil || s.Page != markdownReaderPage(i) {
				t.Fatalf("detail page did not own streaming demo: page=%d", s.Page)
			}
			if err := tt.Click(markdownCopy("zh-Hans", "Start")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			for n := 0; n < 40 && !d.Done.Get(); n++ {
				tt.Advance(150 * time.Millisecond)
			}
			tt.Advance(time.Second)
			if !d.Done.Get() || d.Chunk == 0 || !d.Reader.Revealed() || !strings.Contains(d.Source.Get(), "完成了") {
				t.Fatalf("detail page stream did not finish: chunk=%d done=%t revealed=%t", d.Chunk, d.Done.Get(), d.Reader.Revealed())
			}
		})
	}
}

func TestMarkdownStreamCompletesIncompleteSyntaxOnDetailPage(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownStream-02")
	tt := newGalleryTester(t, s.View, 1440, 1050)
	d := s.MarkdownReaders.Forms[13]
	if d == nil || s.Page != markdownReaderPage(13) {
		t.Fatalf("detail page did not own syntax demo: page=%d", s.Page)
	}
	if err := tt.Click(markdownCopy("zh-Hans", "CompleteSyntax")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !d.Done.Get() || !d.Reader.Revealed() || !strings.Contains(d.Source.Get(), "现在完成了") {
		t.Fatalf("detail syntax completion did not reveal: done=%t revealed=%t", d.Done.Get(), d.Reader.Revealed())
	}
}

func TestMarkdownStreamReplayStartsFromOriginalSource(t *testing.T) {
	for _, i := range []int{12, 14, 15} {
		t.Run(markdownReaderIDs[i], func(t *testing.T) {
			d := newMarkdownReaderDemo(i)
			base := d.StreamBase
			tt := newGalleryTester(t, func() { renderMarkdownReader(i, d, true) }, 620, 500)
			for run := 1; run <= 2; run++ {
				d.start()
				if d.Source.Get() != base {
					t.Fatalf("run %d started from stale source: %q", run, d.Source.Get())
				}
				tt.Frame()
				for n := 0; n < 40 && !d.Done.Get(); n++ {
					tt.Advance(150 * time.Millisecond)
				}
				tt.Advance(time.Second)
				if !d.Done.Get() || !d.Reader.Revealed() {
					t.Fatalf("run %d did not finish: done=%t revealed=%t", run, d.Done.Get(), d.Reader.Revealed())
				}
				if got := strings.Count(d.Source.Get(), "先保留原文"); got != 1 {
					t.Fatalf("run %d duplicated the reply: %d occurrences", run, got)
				}
			}
		})
	}
}

func TestMarkdownReaderStreamAndOriginalOwner(t *testing.T) {
	d := newMarkdownReaderDemo(12)
	active := ui.NewSignal(true)
	tt := newGalleryTester(t, func() { mountMarkdownReader(12, d, active.Get, codeblock.CodeStyleAuto) }, 620, 500)
	d.start()
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if d.Chunk == 0 {
		t.Fatal("stream did not append")
	}
	active.Set(false)
	tt.Frame()
	before := d.Source.Get()
	tt.Advance(2 * time.Second)
	if d.Source.Get() != before || tt.Timers() != 0 {
		t.Fatal("hidden demo kept scheduling host appends")
	}
	active.Set(true)
	tt.Frame()
	for n := 0; n < 30 && !d.Done.Get(); n++ {
		tt.Advance(150 * time.Millisecond)
	}
	tt.Advance(time.Second)
	if !d.Done.Get() || !d.Reader.Revealed() || !strings.Contains(d.Source.Get(), "完成了") {
		t.Fatal("stream did not reach real host+visual completion")
	}
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-01")
	tt = newGalleryTester(t, s.View, 1440, 1050)
	detail := s.MarkdownReaders.Forms[0]
	detail.Reader.Scroll().ScrollTo(0, 80)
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
	tt := newGalleryTester(t, func() { renderMarkdownReader(9, d, true) }, 620, 480)
	tt.Click("复制原始Markdown")
	if tt.Clipboard() != d.Source.Get() {
		t.Fatal("exact source changed")
	}
	tt.Click(markdownCopy("zh-Hans", "ViewSource"))
	if !d.Raw.Get() || !tt.HasText(d.Source.Get()) || !tt.HasText(markdownCopy("zh-Hans", "ViewRendered")) {
		t.Fatal("raw composition did not show original source")
	}
	tt.Click(markdownCopy("zh-Hans", "ViewRendered"))
	if d.Raw.Get() || !tt.HasText("原始文稿") || !tt.HasText(markdownCopy("zh-Hans", "ViewSource")) {
		t.Fatal("rendered mode did not return")
	}
	tt.SetLocale("en")
	if err := tt.Click(markdownCopy("en", "ViewSource")); err != nil || !d.Raw.Get() || !tt.HasText(markdownCopy("en", "ViewRendered")) {
		t.Fatal("English source action did not match the mode", err)
	}
	if err := tt.Click(markdownCopy("en", "ViewRendered")); err != nil || d.Raw.Get() {
		t.Fatal("English rendered action did not return", err)
	}
	for _, p := range markdownPartial {
		d = newMarkdownReaderDemo(13)
		d.Source.Set(p.Open)
		tt = newGalleryTester(t, func() { renderMarkdownReader(13, d, true) }, 620, 480)
		d.Source.Set(p.Closed)
		d.Done.Set(true)
		tt.Frame()
		if !d.Reader.Revealed() {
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
	tt := newGalleryTester(t, s.View, 1440, 1050)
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
	tt := newGalleryTester(t, func() { renderMarkdownReader(8, d, true) }, 740, 480)
	for _, style := range []string{"mila", "classic", "catppuccin"} {
		for _, mode := range []string{"light", "dark"} {
			d.Style.Set(style)
			d.Mode.Set(mode)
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
			d.Mode.Set("light")
			if dark {
				d.Mode.Set("dark")
			}
			parent := theme.Theme(dark)
			parentSignal := ui.NewSignal(parent)
			tt := newGalleryTester(t, func() {
				c := ui.Current()
				ui.Watch(parentSignal.Get, func(v, _ *ui.Theme) { c.SetTheme(v) })
				renderMarkdownReader(0, d, true)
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
			parentSignal.Set(parent)
			tt.Frame()
			if d.surfaceTheme.Text != parent.Text || d.surfaceTheme.TextMuted != parent.TextMuted ||
				d.surfaceTheme.FontSize != parent.FontSize || d.surfaceTheme.Spacing != parent.Spacing ||
				d.Reader.ResolvedTheme().Resolve(d.Reader.Native.Theme.Headings[0].Color) != parent.Resolve(parent.Text) {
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
	tt := newGalleryTester(t, s.View, 1440, 1050)
	initial := s.MarkdownReaders.Forms[16].Handles[0]
	if !tt.HasText("上下文压缩指南") {
		t.Fatal("Chinese find document missing")
	}
	if err := tt.Click("文内查找"); err != nil {
		t.Fatal(err)
	}
	tt.Type("压缩")
	if !tt.HasText("1/7") {
		t.Fatal("find did not index the displayed Chinese document")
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
	if !tt.Focused("Find text") {
		d := s.MarkdownReaders.Forms[16]
		t.Fatalf("language refresh dropped find input focus: same reader=%t, open=%t, query=%q", initial == d.Handles[0], d.Reader.FindOpen(), d.Reader.FindQuery())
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
	tt := newGalleryTester(t, s.View, 1440, 1300)
	tt.SetLocale("en")
	tt.Frame()
	if !tt.HasText("P99 latency on the product detail endpoint") || !tt.HasText("Read 6 files and searched 14 call sites") {
		t.Fatal("English conversation thread content missing in MarkdownReader-14")
	}
	if tt.HasText("最近高峰期商品详情接口") {
		t.Fatal("Chinese conversation text remained under English locale")
	}
	scrollBounds := s.MarkdownReaders.Forms[17].railFrame.Bounds()
	bubbleBounds := s.MarkdownReaders.Forms[17].Handles[1].Bounds()
	clearance := (scrollBounds.X + scrollBounds.W) - (bubbleBounds.X + bubbleBounds.W)
	if scrollBounds.W <= 0 || bubbleBounds.W <= 0 || clearance < 16 {
		t.Fatalf("user bubble overlaps scrollbar track: scroll=%+v bubble=%+v clearance=%g", scrollBounds, bubbleBounds, clearance)
	}
	shot(t, tt, "markdown-14-en-conversation")

	d := s.MarkdownReaders.Forms[17]
	d.FocusMode.Set("document")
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
	if !tt.HasText("Layout Rhythm Reference") || d.Reader.Scroll().Y() <= 0 {
		t.Fatalf("English Jump to table did not scroll to table heading: scrollY=%g", d.Reader.Scroll().Y())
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
	tt := newGalleryTester(t, func() { renderMarkdownReader(14, d, true) }, 760, 500)
	r, ok := tt.Find(strings.TrimSpace(d.StreamBase))
	if !ok {
		t.Fatal("selection form's original text missing")
	}
	tt.Press(ui.Point{X: r.X + 2, Y: r.Y + 10}, 0)
	tt.MoveTo(ui.Point{X: r.X + 90, Y: r.Y + 10})
	tt.Release(ui.Point{X: r.X + 90, Y: r.Y + 10})
	tt.Key(ui.Cmd, ui.KeyC)
	selected := tt.Clipboard()
	if selected == "" {
		t.Fatal("selection form has no native selection")
	}
	d.start()
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if d.Chunk == 0 || d.Reader.Revealed() {
		t.Fatal("selection form skipped the new text's entrance")
	}
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != selected {
		t.Fatal("selection form lost original copy while animating")
	}
	markdownImage(t, tt, "stream-selection-arrival")
	for n := 0; n < 40 && !d.Done.Get(); n++ {
		tt.Advance(150 * time.Millisecond)
	}
	tt.Advance(time.Second)
	if !d.Done.Get() || !d.Reader.Revealed() {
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

	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(380)).Children(func() { renderMarkdownReader(15, d, true) })

	}, 420, 460)
	tt.SetLocale("en")
	d.start()
	tt.Frame()
	// Stream until the conversation overflows the 380-DIP stage viewport.
	for range 5 {
		tt.Advance(120 * time.Millisecond)
	}
	if d.StreamScroll.MaxY() <= 0 {
		t.Fatalf("expected streaming messages to overflow viewport, maxY=%g", d.StreamScroll.MaxY())
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); shown {
		t.Fatal("follow pill appeared while already auto-following at the end")
	}

	// Scroll up mid-stream to pause auto-follow, then let additional chunks arrive.
	tt.Wheel(ui.Point{X: 190, Y: 200}, 0, -240, false, 0)
	tt.Advance(200 * time.Millisecond)
	if d.List.AtEnd() {
		t.Fatalf("wheel scroll up did not pause auto-follow: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}
	tt.Advance(250 * time.Millisecond)
	pill, ok := tt.AccessByRole(ui.RoleButton, "Latest output")
	if !ok || pill.Bounds.W <= 0 || pill.Bounds.H <= 0 {
		t.Fatalf("floating follow pill did not appear after new content arrived below: %+v", pill)
	}

	// Clicking the pill resumes bottom-follow and hides the pill.
	tt.ClickAt(ui.Point{X: pill.Bounds.X + pill.Bounds.W/2, Y: pill.Bounds.Y + pill.Bounds.H/2})
	tt.Advance(time.Second)
	if !d.List.AtEnd() {
		t.Fatalf("clicking follow pill did not return to end: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}
	if _, stillShown := tt.AccessByRole(ui.RoleButton, "Latest output"); stillShown {
		t.Fatal("follow pill stayed visible after returning to latest")
	}
	// Finish streaming and verify auto-follow stays engaged through completion.
	for range 12 {
		tt.Advance(120 * time.Millisecond)
	}
	tt.Advance(time.Second)
	if !d.Done.Get() || !d.List.AtEnd() {
		t.Fatalf("auto-follow did not stay engaged after pill click: done=%t atEnd=%t", d.Done.Get(), d.List.AtEnd())
	}

	// Rendered reply content and code blocks leave end clearance for the stage scrollbar track.
	listBounds, replyBounds := d.List.Bounds(), d.Handles[2].Bounds()
	clearance := (listBounds.X + listBounds.W) - (replyBounds.X + replyBounds.W)
	if listBounds.W <= 0 || replyBounds.W <= 0 || clearance < 13.5 {
		t.Fatalf("reply markdown reaches into the stage vertical scrollbar track: list=%+v reply=%+v clearance=%g", listBounds, replyBounds, clearance)
	}
}

func TestMarkdownStreamUpwardWheelCancelsLatestOutputGlide(t *testing.T) {
	d := newMarkdownReaderDemo(15)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(380)).Children(func() { renderMarkdownReader(15, d, true) })
	}, 420, 460)
	tt.SetLocale("en")
	d.start()
	tt.Frame()
	for range 5 {
		tt.Advance(120 * time.Millisecond)
	}
	if d.StreamScroll.MaxY() <= 0 {
		t.Fatalf("expected streaming messages to overflow viewport, maxY=%g", d.StreamScroll.MaxY())
	}
	// Scroll up mid-stream and let a chunk arrive so Latest output appears.
	tt.Wheel(ui.Point{X: 190, Y: 200}, 0, -240, false, 0)
	tt.Advance(200 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	pill, ok := tt.AccessByRole(ui.RoleButton, "Latest output")
	if !ok {
		t.Fatal("floating Latest output pill missing before click")
	}

	// Click Latest output to begin smooth glide, then immediately wheel upward mid-glide to interrupt.
	tt.ClickAt(ui.Point{X: pill.Bounds.X + pill.Bounds.W/2, Y: pill.Bounds.Y + pill.Bounds.H/2})
	tt.Advance(60 * time.Millisecond)
	tt.Wheel(ui.Point{X: 190, Y: 200}, 0, -240, false, 0)
	tt.Advance(250 * time.Millisecond)
	// Append additional content below while scrolled up and rebuild.
	d.Source.Set(d.Source.Get() + "\nExtra trailing paragraph after wheel interruption.\n")
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	if d.List.AtEnd() || d.StreamScroll.Y() >= d.StreamScroll.MaxY()-20 {
		t.Fatalf("upward wheel during Latest output glide was hijacked back to bottom: atEnd=%t y=%g maxY=%g", d.List.AtEnd(), d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
		t.Fatalf("Latest output pill did not reappear after interrupting glide with upward wheel: atEnd=%t hasNew=%t resuming=%t y=%g maxY=%g", d.List.AtEnd(), d.hasNewBelow.Get(), d.resumingFollow, d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}
}

func TestMarkdownReaderFocusRailUsageCacheRoundTrip(t *testing.T) {
	d := newMarkdownReaderDemo(17)
	convFirst := markdownReaderUsage(17, d)
	for _, want := range []string{"markdown.FocusRail(", "sc.Track(", "Height: 520"} {
		if !strings.Contains(convFirst, want) {
			t.Fatalf("conversation mode snippet missing %q:\n%s", want, convFirst)
		}
	}
	if strings.Contains(convFirst, "rail.SetEnabled(false)") || strings.Contains(convFirst, "theme.WithReducedMotion(") {
		t.Fatalf("conversation mode default snippet unexpectedly disabled rail or reduced motion:\n%s", convFirst)
	}

	d.FocusMode.Set("document")
	docSrc := markdownReaderUsage(17, d)
	if strings.Contains(docSrc, "markdown.FocusRail(") || !strings.Contains(docSrc, "FocusRail:true, TrackHeadings:true, Controls:true") || strings.Contains(docSrc, "theme.WithReducedMotion(") {
		t.Fatalf("document mode snippet did not switch cleanly:\n%s", docSrc)
	}

	d.FocusMode.Set("conversation")
	convBack := markdownReaderUsage(17, d)
	if convBack != convFirst {
		t.Fatalf("conversation -> document -> conversation did not restore conversation snippet:\ngot:\n%s\nwant:\n%s", convBack, convFirst)
	}

	d.FocusRail.Set(false)
	d.ReduceMotion.Set(true)
	convToggled := markdownReaderUsage(17, d)
	if !strings.Contains(convToggled, "rail.SetEnabled(false)") || !strings.Contains(convToggled, "theme.WithReducedMotion(ui.NewSignal(true)") {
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
	docDemo.FocusMode.Set("document")
	docDemo.ReduceMotion.Set(true)
	docSetup, docView, ok := strings.Cut(markdownReaderUsage(17, docDemo), "\n// In View;")
	if !ok {
		t.Fatal("document snippet missing setup/view split")
	}

	source := `package input_test
import (
	"testing"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)
func TestCopiedMarkdownFocusRailUsage(t *testing.T) {
	t.Run("conversation", func(t *testing.T) {
		active := true
		replySources := [2]string{"First reply", "Second reply"}
		renderToolSummary := func(text string) { ui.Text(text) }
` + convSetup + `
		tt := ui.NewTester(func() {
` + "// In View:" + convView + `
		}, 680, 600)
		defer tt.Close()
		tt.Frame()
	})
	t.Run("document", func(t *testing.T) {
		active := true
		source := "# Heading\n\nParagraph text.\n"
		openOriginalDocumentLink := func(string) {}
` + docSetup + `
		tt := ui.NewTester(func() {
` + "// In View;" + docView + `
		}, 680, 560)
		defer tt.Close()
		tt.Frame()
	})
}
`
	testCopiedUsage(t, source, "TestCopiedMarkdownFocusRailUsage")
}

func TestMarkdownReaderWindowReducedJump(t *testing.T) {
	d := newMarkdownReaderDemo(11)
	tt := newGalleryTester(t, func() {
		motion.Adopt(motion.Policy{ReduceMotion: true})
		reduced := motion.Reduced()
		scroll := d.Reader.Scroll()
		button.Button("End", button.Options{}).OnClick(func() { jumpMarkdownScroll(scroll, math.MaxFloat32, d.ReduceMotion.Peek() || reduced.Peek()) })
		renderMarkdownReader(11, d, true)
	}, 760, 480)
	if d.Reader.Scroll().MaxY() <= 0 || d.Reader.Scroll().Y() != 0 {
		t.Fatal("expected scrollable document at top")
	}
	mustClick(t, tt, "End")
	tt.Frame()
	s := d.Reader.Scroll()
	if s.Scrolling() || s.Y() != s.MaxY() {
		t.Fatalf("jump left scroll at %v/%v, scrolling=%v", s.Y(), s.MaxY(), s.Scrolling())
	}
}

func TestMarkdownStreamSuspendsUntilVisible(t *testing.T) {
	d := newMarkdownReaderDemo(12)
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted.Get, func() { renderMarkdownReader(12, d, true) })
	}, 620, 500)
	d.start()
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	for _, hide := range []func(bool){tt.SetWindowHidden, func(hidden bool) { mounted.Set(!hidden); tt.Frame() }} {
		before := d.Source.Peek()
		hide(true)
		if tt.Timers() != 0 {
			t.Fatalf("suspended stream retained %d timers", tt.Timers())
		}
		tt.Advance(time.Second)
		if d.Source.Peek() != before {
			t.Fatal("suspended stream appended source")
		}
		hide(false)
		tt.Advance(200 * time.Millisecond)
		if d.Source.Peek() == before || !strings.HasPrefix(d.Source.Peek(), before) {
			t.Fatal("resume replaced the original stream")
		}
	}
}
