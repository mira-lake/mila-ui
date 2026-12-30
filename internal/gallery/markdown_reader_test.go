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
			code = fmt.Sprintf("MarkdownReader-%02d", i+3)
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
		if !ok || e.key != id || e.NavigationGroup != group || e.NavigationModule != module {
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
					detail := s.markdownReaderSections(i)
					if detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
						t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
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
			doc := s.documentStateFor(s.activeCode())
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
	if !d.Reader.Native.OnLink("#section-24") {
		t.Fatal("section jump fell through to native navigation")
	}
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
			wantCode := fmt.Sprintf("MarkdownReader-%02d", i+3)
			s.RestoreBrowserLocation("#components/" + wantCode)
			tt := newGalleryTester(t, s.View, 1440, 1050)
			d := s.MarkdownReaders.Forms[i]
			if d == nil || s.Code != wantCode {
				t.Fatalf("detail page did not own streaming demo: code=%q", s.Code)
			}
			if err := tt.Click(markdownStreamActionLabel("zh-Hans", i)); err != nil {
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
	s.RestoreBrowserLocation("#components/MarkdownReader-16")
	tt := newGalleryTester(t, s.View, 1440, 1050)
	d := s.MarkdownReaders.Forms[13]
	if d == nil || s.Code != "MarkdownReader-16" {
		t.Fatalf("detail page did not own syntax demo: code=%q", s.Code)
	}
	if err := tt.Click(markdownCopy("zh-Hans", "CompleteSyntax")); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !d.Done.Get() || !d.Reader.Revealed() || !strings.Contains(d.Source.Get(), "现在完成了") {
		t.Fatalf("detail syntax completion did not reveal: done=%t revealed=%t", d.Done.Get(), d.Reader.Revealed())
	}
	partialPicker, ok := tt.AccessByRole(ui.RolePopUpButton, markdownCopy("zh-Hans", "PartialInput"))
	if !ok {
		t.Fatal("missing partial-input picker")
	}
	tt.ClickAt(partialPicker.Bounds.Center())
	mustClick(t, tt, markdownCopy("zh-Hans", "Partialtable"))
	tt.Frame()
	if d.Done.Get() || d.Source.Get() != "| 组件 | 状态 |\n" || tt.HasText("尚未写完") {
		t.Fatalf("switching to the table did not show its opening: done=%t source=%q", d.Done.Get(), d.Source.Get())
	}
	mustClick(t, tt, markdownCopy("zh-Hans", "CompleteSyntax"))
	tt.Frame()
	if !d.Done.Get() || !tt.HasText("本地示例") {
		t.Fatal("completing the table did not reveal its data row")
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
	if !ok || entry.key != "markdown-reader-find" {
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

func TestMarkdownStreamReadback(t *testing.T) {
	for _, size := range []struct{ width, base float32 }{{380, 0}, {260, 0}, {260, 16}, {380, 16}} {
		t.Run(fmt.Sprintf("width%g-font%g", size.width, size.base), func(t *testing.T) {
			testMarkdownStreamReadback(t, size.width, size.base)
		})
	}
}

func testMarkdownStreamReadback(t *testing.T, width, base float32) {
	d := newMarkdownReaderDemo(15)
	app := theme.NewAppearance(theme.AppearanceOptions{Typography: theme.TypographyOptions{BaseSize: base}})
	tt := newGalleryTester(t, func() {
		if base != 0 {
			theme.AdoptAppearance(ui.NewSignal(app))
		}
		ui.Column().Style(style.Width(width)).Children(func() {
			button.Button("Before", button.Options{})
			renderMarkdownReader(15, d, true)
			button.Button("After", button.Options{})
		})
	}, 560, 560)
	tt.SetLocale("en")
	tt.Frame()
	list := d.List.Bounds()
	stage := d.streamStage.Bounds()
	checkStatus := func(key string) {
		t.Helper()
		status, ok := tt.AccessByRole(ui.RoleStatus, markdownCopy("en", key))
		if !ok || status.Bounds.Y < list.Y+list.H || status.Bounds.Y+status.Bounds.H > stage.Y+stage.H || status.Bounds.H == 0 {
			t.Errorf("%s status outside the reserved footer: %+v, list=%v stage=%v", key, status.Bounds, list, stage)
		}
		if d.List.Bounds() != list {
			t.Errorf("reading area changed from %v to %v", list, d.List.Bounds())
		}
		if action, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); shown && (status.Bounds.X+status.Bounds.W > action.Bounds.X || action.Bounds.X+action.Bounds.W > stage.X+stage.W) {
			t.Errorf("crowded footer: status=%v action=%v stage=%v", status.Bounds, action.Bounds, stage)
		}
	}
	checkStatus("Waiting")
	d.start()
	tt.Frame()
	checkStatus("Receiving")
	for range 5 {
		tt.Advance(120 * time.Millisecond)
	}
	tt.Wheel(list.Center(), 0, -240, false, 0)
	tt.Advance(200 * time.Millisecond)
	tt.Advance(200 * time.Millisecond)
	pill, ok := tt.AccessByRole(ui.RoleButton, "Latest output")
	if !ok || pill.Bounds.Y < list.Y+list.H || pill.Bounds.Y+pill.Bounds.H > stage.Y+stage.H {
		t.Errorf("latest output outside the reserved footer: %v, list=%v stage=%v", pill.Bounds, list, stage)
	}
	checkStatus("Receiving")
	for range d.Chunks {
		if d.Done.Get() {
			break
		}
		tt.Advance(120 * time.Millisecond)
	}
	checkStatus("BytesDone")
	tt.Advance(time.Second)
	checkStatus("VisibleDone")
	if err := tt.Focus("Latest output"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	for frame := 0; frame < 100 && !d.List.AtEnd(); frame++ {
		tt.Frame()
	}
	if !d.List.AtEnd() || !d.List.Focused() {
		t.Errorf("return to latest: end=%v list focused=%v y=%g max=%g resuming=%v", d.List.AtEnd(), d.List.Focused(), d.StreamScroll.Y(), d.StreamScroll.MaxY(), d.resumingFollow)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") {
		t.Error("Tab did not continue after the conversation")
	}
	tt.Key(ui.Shift, ui.KeyTab)
	if !d.List.Focused() {
		t.Fatal("Shift+Tab did not return to the conversation")
	}
	tt.Key(0, ui.KeyPageUp)
	tt.Advance(time.Second)
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); shown || d.List.AtEnd() {
		t.Fatal("reading back without new content should leave the action hidden")
	}
	d.Source.Set(d.Source.Get() + "\nNew content.\n")
	tt.Frame()
	if err := tt.Focus("Before"); err != nil {
		t.Fatal(err)
	}
	mustClick(t, tt, "Latest output")
	if !tt.Focused("Before") {
		t.Error("pointer activation moved unrelated focus")
	}
}

func TestMarkdownStreamTabThroughLinks(t *testing.T) {
	d := newMarkdownReaderDemo(15)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(380)).Children(func() {
			button.Button("Before", button.Options{})
			renderMarkdownReader(15, d, true)
			button.Button("After", button.Options{})
		})
	}, 560, 560)
	tt.SetLocale("en")
	tt.Frame()
	d.Source.Set("[Read details](guide) and [More](other).")
	tt.Advance(time.Second)
	if err := tt.Focus("Before"); err != nil {
		t.Fatal(err)
	}
	tab := func(mods ui.Modifiers, want string) {
		t.Helper()
		tt.Key(mods, ui.KeyTab)
		if want == "" {
			if !d.List.Focused() {
				t.Fatal("expected focus on the conversation")
			}
		} else if !tt.Focused(want) {
			t.Fatalf("expected focus on %q", want)
		}
	}
	tab(0, "")
	tab(0, "Read details")
	tab(0, "More")
	tab(0, "After")
	tab(ui.Shift, "More")
	tab(ui.Shift, "Read details")
	tab(ui.Shift, "")
	tab(ui.Shift, "Before")
}

func TestMarkdownStreamResumeDuringInput(t *testing.T) {
	for _, action := range []string{"append", "press", "press during glide", "page up", "wheel", "remount"} {
		t.Run(action, func(t *testing.T) {
			d := newMarkdownReaderDemo(15)
			show := ui.NewSignal(true)
			tt := newGalleryTester(t, func() {
				ui.Show(show.Get, func() { renderMarkdownReader(15, d, true) })
			}, 540, 460)
			tt.SetLocale("en")
			tt.Frame()
			more := strings.Repeat("Another paragraph.\n\n", 40)
			d.Source.Set(more)
			tt.Advance(time.Second)
			center := d.List.Bounds().Center()
			tt.Wheel(center, 0, -d.StreamScroll.MaxY(), true, 0)
			tt.Frame()
			d.Source.Set(more + "New content below.\n")
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleButton, "Latest output"); !ok || d.StreamScroll.Y() > 1 {
				t.Fatal("expected new output while reading from the top")
			}
			d.List.Focus()
			// Interleave input or a new chunk before the next layout.
			d.jumpToLatest(false)
			switch action {
			case "append":
				d.Source.Set(more + more)
				tt.Frame()
				if _, ok := tt.AccessByRole(ui.RoleButton, "Latest output"); ok {
					t.Error("jump action reappeared while resuming")
				}
				for frame := 0; frame < 100 && !d.List.AtEnd(); frame++ {
					tt.Frame()
				}
				if !d.List.AtEnd() {
					t.Fatalf("missed the new end: %g/%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
				}
				d.Source.Set(more + more + "And more.\n")
				tt.Advance(time.Second)
				if !d.List.AtEnd() {
					t.Errorf("did not resume following new output: %g/%g, scrolling=%v", d.StreamScroll.Y(), d.StreamScroll.MaxY(), d.StreamScroll.Scrolling())
				}
				return
			case "press", "press during glide":
				if action == "press during glide" {
					tt.Advance(50 * time.Millisecond)
					if d.StreamScroll.Y() <= 1 || d.List.AtEnd() {
						t.Fatal("expected a glide in progress")
					}
				}
				tt.Press(center, 0)
				tt.Release(center)
			case "page up":
				tt.Key(0, ui.KeyPageUp)
			case "wheel":
				tt.Wheel(center, 0, -60, true, 0)
			case "remount":
				show.Set(false)
				tt.Frame()
				if d.List != nil || d.resumingFollow || d.resumeTarget != 0 {
					t.Fatal("a pending scroll survived unmount")
				}
				show.Set(true)
				tt.Frame()
			}
			y := d.StreamScroll.Y()
			tt.Advance(time.Second)
			if d.List.AtEnd() || d.StreamScroll.Y() > y+1 {
				t.Errorf("interrupted at %g, still went to %g", y, d.StreamScroll.Y())
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Latest output"); !ok {
				t.Fatal("expected to be able to resume after interrupting")
			}
		})
	}
}

func TestMarkdownStreamSelectionAcrossMessagesDuringReadback(t *testing.T) {
	d := newMarkdownReaderDemo(15)
	tt := newGalleryTester(t, func() { renderMarkdownReader(15, d, true) }, 540, 460)
	tt.SetLocale("en")
	tt.Frame()
	d.Source.Set(d.Source.Get() + strings.Repeat("Another paragraph.\n\n", 40))
	tt.Frame()
	tt.Advance(time.Second)
	list := d.List.Bounds()
	if d.StreamScroll.MaxY() < 2*list.H || !d.List.AtEnd() {
		t.Fatalf("expected several screens of messages, height=%g maxY=%g", list.H, d.StreamScroll.MaxY())
	}
	tt.Wheel(list.Center(), 0, -d.StreamScroll.MaxY(), true, 0)
	tt.Frame()
	question, qOK := tt.Find("How do we compose a Workspace?")
	context, cOK := tt.Find("File tree, editor, and diff are ready.")
	if !qOK || !cOK {
		t.Fatalf("missing question or context after scrolling up: %v %v", question, context)
	}
	from := ui.Point{X: question.X + 1, Y: question.Center().Y}
	to := ui.Point{X: context.X + context.W - 1, Y: context.Center().Y}
	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Release(to)
	tt.Key(ui.Cmd, ui.KeyC)
	selected := tt.Clipboard()
	if !strings.Contains(selected, "How do we compose a Workspace?") || !strings.Contains(selected, "File tree, editor, and diff are ready.") {
		t.Fatalf("cross-message copy = %q", selected)
	}
	tt.Wheel(list.Center(), 0, 60, false, 0)
	d.Source.Set(d.Source.Get() + "New content below.\n")
	tt.Frame()
	tt.Advance(time.Second)
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != selected || d.StreamScroll.Y() <= 0 || d.List.AtEnd() {
		t.Fatalf("selection after scroll and append = %q, want %q at readback position, y=%g", got, selected, d.StreamScroll.Y())
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
		t.Fatal("missing latest output action during readback")
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Latest output") {
		t.Fatal("Tab from selected text missed the latest output action")
	}
	tt.Wheel(list.Center(), 0, d.StreamScroll.MaxY(), true, 0)
	tt.Frame()
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); shown || !d.List.AtEnd() {
		t.Fatal("manual return to the end did not clear the action")
	}
}

func TestMarkdownStreamCodeLineEndSelection(t *testing.T) {
	d := newMarkdownReaderDemo(15)
	tt := newGalleryTester(t, func() { renderMarkdownReader(15, d, true) }, 540, 460)
	d.start()
	tt.Frame()
	for range 5 {
		tt.Advance(120 * time.Millisecond)
	}
	list := d.List.Bounds()
	tt.Wheel(list.Center(), 0, -list.H, true, 0)
	for range d.Chunks {
		tt.Advance(120 * time.Millisecond)
	}
	tt.Advance(time.Second)
	code, ok := tt.AccessNamed("func greet() string {\n\treturn \"hello\"\n}")
	if !ok {
		t.Fatal("missing code block")
	}
	b := code.UnclippedBounds
	// Put the first line near the bottom of the reading area and select
	// the last character from right to left.
	y := list.Y + list.H - theme.SpaceControl - theme.ControlHeightSmall/2
	tt.Wheel(list.Center(), 0, b.Y+b.H/6-y, true, 0)
	if _, ok := tt.AccessByRole(ui.RoleButton, "最新输出"); !ok {
		t.Fatal("missing latest output action")
	}
	from := ui.Point{X: b.X + b.W, Y: y}
	to := ui.Point{X: from.X - b.W/float32(len("func greet() string {")), Y: y}
	tt.Press(from, 0)
	tt.MoveTo(to)
	tt.Release(to)
	tt.Advance(time.Second)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != "{" || d.List.AtEnd() {
		t.Fatalf("copied %q at end=%t, want opening brace without jumping", got, d.List.AtEnd())
	}
}

func TestMarkdownStreamFollowPillAndCodeBlockScrollbarClearance(t *testing.T) {
	d := newMarkdownReaderDemo(15)

	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(380)).Children(func() { renderMarkdownReader(15, d, true) })

	}, 420, 460)
	tt.SetLocale("en")
	initial := d.List.Bounds()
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

	if d.List.Bounds() != initial {
		t.Errorf("action changed reading area: %v to %v", initial, d.List.Bounds())
	}

	// Clicking the pill resumes bottom-follow and hides the pill.
	tt.ClickAt(ui.Point{X: pill.Bounds.X + pill.Bounds.W/2, Y: pill.Bounds.Y + pill.Bounds.H/2})
	tt.Advance(1200 * time.Millisecond)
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

func TestMarkdownReaderCompiledExamplesStayStaticAcrossControls(t *testing.T) {
	s := New()
	defer s.Close()
	for i, code := range markdownReaderCodes {
		want := compiledExample(code)
		detail := s.markdownReaderSections(i)
		if detail.BuildCode != nil || detail.resolveCode() != want {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
		if !strings.Contains(want, "markdown.Reader(") {
			t.Fatalf("%s missing markdown.Reader call:\n%s", code, want)
		}
	}
	d := s.MarkdownReaders.form(17, false)
	d.FocusMode.Set("document")
	d.FocusRail.Set(false)
	d.ReduceMotion.Set(true)
	if detail := s.markdownReaderSections(17); detail.BuildCode != nil || detail.resolveCode() != compiledExample("MarkdownReader-14") {
		t.Fatalf("MarkdownReader-14 snippet changed under live settings, dynamic=%v", detail.BuildCode != nil)
	}
	for _, want := range []string{"markdown.FocusRail(", "sc.Track(", "Height: 520"} {
		if !strings.Contains(compiledExample("MarkdownReader-14"), want) {
			t.Fatalf("MarkdownReader-14 missing %q", want)
		}
	}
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

func TestMarkdownTablesLinkAndSource(t *testing.T) {
	const target = "https://example.test/a/long/path/to/the/original/document?locale=zh-Hans&include=metadata"
	for _, mode := range []string{"narrow", "wide"} {
		t.Run(mode, func(t *testing.T) {
			d := newMarkdownReaderDemo(4)
			d.TableWidth.Set(mode)
			tt := newGalleryTester(t, func() { renderMarkdownReader(4, d, true) }, 920, 1200)
			tt.SetLocale("en")
			tt.Frame()
			mustClick(t, tt, "Copy original Markdown")
			if tt.Clipboard() != markdownSampleFor(4, "en")+"\n"+markdownTablesNarrowFor("en") {
				t.Fatalf("incomplete table source: %q", tt.Clipboard())
			}
			link, ok := tt.AccessByRole(ui.RoleLink, target)
			if !ok {
				t.Fatal("table link missing")
			}
			tt.ClickAt(ui.Point{X: link.Bounds.X + 4, Y: link.Bounds.Y + 9})
			tt.Frame()
			if d.Feedback.Get() != target || len(tt.OpenedURLs()) != 0 {
				t.Fatalf("destination=%q, opened=%v", d.Feedback.Get(), tt.OpenedURLs())
			}
		})
	}
}

func TestMarkdownReaderTablesNarrowFrameAndWidthToggle(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-05")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	d := s.MarkdownReaders.Forms[4]
	if d == nil {
		t.Fatal("MarkdownReader-05 demo not created")
	}
	if !tt.HasText(galleryText("en", "envEditorNarrow")) {
		t.Fatal("narrow table container caption missing in initial state")
	}
	narrowFrame := d.tableFrame.Bounds()
	if narrowFrame.W < 478 || narrowFrame.W > 482 {
		t.Fatalf("narrow table container width = %g, want bounded ~480 DIP", narrowFrame.W)
	}
	narrowURL, ok := tt.Find("https://example.test/a/long/path/to/the/original/document?locale=zh-Hans&include=metadata")
	if !ok || narrowURL.H <= 0 {
		t.Fatalf("narrow table long URL missing: %+v", narrowURL)
	}
	narrowDesc, ok := tt.Find("Sent to the host alongside the document version held by the current window so late results never apply to another document.")
	if !ok || narrowDesc.H <= 0 {
		t.Fatalf("narrow table description missing: %+v", narrowDesc)
	}
	if narrowURL.X+narrowURL.W > narrowFrame.X+narrowFrame.W-8 || narrowDesc.X+narrowDesc.W > narrowFrame.X+narrowFrame.W-8 {
		t.Fatalf("narrow table right column clipped by frame: frame=%+v url=%+v desc=%+v", narrowFrame, narrowURL, narrowDesc)
	}
	if got := d.TableReaders[0].Native.Theme.TableMaxColumn; got <= 0 || got > 14 {
		t.Fatalf("narrow table did not fit TableMaxColumn to 480-DIP frame: got=%g", got)
	}
	wideToggleBefore, ok := tt.Find(galleryText("en", "modelSelectorBasicWidthRegular"))
	if !ok {
		t.Fatal("width toggle missing on first 900-DIP screen")
	}

	mustClick(t, tt, galleryText("en", "modelSelectorBasicWidthRegular"))
	tt.Frame()
	tt.Frame()
	if !tt.HasText(galleryText("en", "listWide")) {
		t.Fatal("wide table container caption missing after switch")
	}
	wideToggleAfter, ok := tt.Find(galleryText("en", "modelSelectorBasicWidthRegular"))
	if !ok || math.Abs(float64(wideToggleAfter.Y-wideToggleBefore.Y)) > 1 {
		t.Fatalf("width toggle shifted vertically on click: before=%+v after=%+v", wideToggleBefore, wideToggleAfter)
	}
	wideFrame := d.tableFrame.Bounds()
	if wideFrame.W < narrowFrame.W+200 {
		t.Fatalf("wide table container did not expand: narrow=%g wide=%g", narrowFrame.W, wideFrame.W)
	}
	wideURL, ok := tt.Find("https://example.test/a/long/path/to/the/original/document?locale=zh-Hans&include=metadata")
	if !ok || wideURL.W <= narrowURL.W+40 || wideURL.H >= narrowURL.H {
		t.Fatalf("wide table cell did not reflow across wider container: narrow=%+v wide=%+v", narrowURL, wideURL)
	}
	if got := d.TableReaders[1].Native.Theme.TableMaxColumn; got < 18 {
		t.Fatalf("wide table did not expand TableMaxColumn for 760-DIP lane: got=%g", got)
	}

	mustClick(t, tt, galleryText("en", "editableTextNarrow"))
	tt.Frame()
	tt.Frame()
	if back := d.tableFrame.Bounds(); back.W > 482 {
		t.Fatalf("table container did not return to narrow width: %g", back.W)
	}
}

func TestMarkdownReaderAnchorSpacingScrollsTargetIntoView(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-06")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.Frame()

	d := s.MarkdownReaders.Forms[5]
	readerBounds := d.Handles[0].Bounds()
	if readerBounds.H <= 0 || readerBounds.H > 420 {
		t.Fatalf("expected bounded reader height, got %+v", readerBounds)
	}
	if d.Reader.Scroll().MaxY() <= 0 {
		t.Fatalf("expected scrollable anchor document, maxY=%g", d.Reader.Scroll().MaxY())
	}
	if before, found := tt.Find("安装说明"); found && before.Y < readerBounds.Y+readerBounds.H-1 {
		t.Fatalf("target heading already inside reader viewport before clicking anchor: reader=%+v heading=%+v", readerBounds, before)
	}

	link, ok := tt.AccessByRole(ui.RoleLink, "跳到安装说明")
	if !ok || link.Bounds.H <= 0 {
		t.Fatalf("anchor link missing: %+v", link)
	}
	tt.ClickAt(ui.Point{X: link.Bounds.X + 4, Y: link.Bounds.Y + link.Bounds.H/2})
	tt.Advance(time.Second)

	if d.Reader.Scroll().Y() <= 0 {
		t.Fatalf("anchor click did not scroll reader viewport: y=%g maxY=%g", d.Reader.Scroll().Y(), d.Reader.Scroll().MaxY())
	}
	readerAfter := d.Handles[0].Bounds()
	target, ok := tt.Find("安装说明")
	if !ok || target.H <= 0 || target.Y < readerAfter.Y-1 || target.Y+target.H > readerAfter.Y+readerAfter.H+1 {
		t.Fatalf("target heading not visible inside reader viewport after jump: reader=%+v target=%+v", readerAfter, target)
	}
	if target.Y-readerAfter.Y > 120 {
		t.Fatalf("target heading did not land near top of reader viewport: reader=%+v target=%+v", readerAfter, target)
	}
	if usage, found := tt.Find("使用方式"); found && usage.Y+usage.H > readerAfter.Y+1 {
		t.Fatalf("earlier section stayed inside reader viewport above target: reader=%+v usage=%+v target=%+v", readerAfter, usage, target)
	}

	d.Reader.Scroll().ScrollTo(0, 0)
	s.documentStateFor(s.activeCode()).Scroll.ScrollTo(0, 0)
	tt.Frame()
	ext, ok := tt.AccessByRole(ui.RoleLink, "查看参考")
	if !ok {
		t.Fatal("external link missing after returning to top")
	}
	tt.ClickAt(ui.Point{X: ext.Bounds.X + 4, Y: ext.Bounds.Y + ext.Bounds.H/2})
	tt.Frame()
	if d.Feedback.Get() != "https://example.test/guide" {
		t.Fatalf("external link feedback = %q, want https://example.test/guide", d.Feedback.Get())
	}
}

func TestMarkdownReaderThemeControlsAboveCodeInSingleRow(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-09")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()

	d := s.MarkdownReaders.Forms[8]
	themeLbl, ok1 := tt.Find(markdownCopy("en", "CodeTheme"))
	modeLbl, ok2 := tt.Find(markdownCopy("en", "CodeAppearance"))
	sizeLbl, ok3 := tt.Find(markdownCopy("en", "BodySize"))
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("missing visible style control labels: theme=%t mode=%t size=%t", ok1, ok2, ok3)
	}
	if math.Abs(float64(themeLbl.Y-modeLbl.Y)) > 2 || math.Abs(float64(modeLbl.Y-sizeLbl.Y)) > 2 {
		t.Fatalf("style control labels did not share one horizontal row: theme=%+v mode=%+v size=%+v", themeLbl, modeLbl, sizeLbl)
	}
	readerBounds := d.Handles[0].Bounds()
	if themeLbl.Y+themeLbl.H >= readerBounds.Y {
		t.Fatalf("style controls should sit above code preview: label=%+v reader=%+v", themeLbl, readerBounds)
	}
	if readerBounds.Y+readerBounds.H > 900 {
		t.Fatalf("controls and code preview should fit on first 900-DIP screen: reader=%+v", readerBounds)
	}
	if !tt.HasText("package main") || !tt.HasText("const enabled") {
		t.Fatal("code blocks not visible alongside style controls")
	}

	heading16, ok := tt.Find("Fenced Code Blocks")
	if !ok || heading16.H <= 0 {
		t.Fatalf("heading missing before body size switch: %+v", heading16)
	}
	opt14, ok := tt.AccessByRole(ui.RoleRadio, "14")
	if !ok || opt14.Bounds.W <= 0 {
		t.Fatalf("body size 14 segmented option missing: %+v", opt14)
	}
	tt.ClickAt(ui.Point{X: opt14.Bounds.X + opt14.Bounds.W/2, Y: opt14.Bounds.Y + opt14.Bounds.H/2})
	tt.Frame()
	heading14, ok := tt.Find("Fenced Code Blocks")
	if d.Body.Get() != "14" || !ok || heading14.H >= heading16.H {
		t.Fatalf("body size segmented switch failed: signal=%q h16=%g h14=%g", d.Body.Get(), heading16.H, heading14.H)
	}

	tt.SetLocale("zh-Hans")
	tt.Frame()
	for _, key := range []string{"CodeTheme", "CodeAppearance", "BodySize"} {
		if !tt.HasText(markdownCopy("zh-Hans", key)) {
			t.Fatalf("missing localized label %s after locale switch", key)
		}
	}
}

func TestMarkdownStreamActionLabelsDistinguishReplayFromAppend(t *testing.T) {
	for _, tc := range []struct {
		code       string
		index      int
		wantAction func(string) string
		keepsIntro bool
	}{
		{"MarkdownReader-15", 12, func(loc string) string { return galleryText(loc, "markdownReplayFromStart") }, false},
		{"MarkdownReader-17", 14, func(loc string) string { return markdownCopy(loc, "Start") }, true},
		{"MarkdownReader-18", 15, func(loc string) string { return galleryText(loc, "markdownReplayFromStart") }, false},
	} {
		t.Run(tc.code, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/" + tc.code)
			tt := newGalleryTester(t, s.View, 1440, 900)
			for _, locale := range []string{"en", "zh-Hans"} {
				tt.SetLocale(locale)
				tt.Frame()
				want := tc.wantAction(locale)
				if _, ok := tt.AccessByRole(ui.RoleButton, want); !ok {
					t.Fatalf("%s (%s) missing expected action button %q; texts=%v", tc.code, locale, want, tt.Texts())
				}
			}
			d := s.MarkdownReaders.Forms[tc.index]
			initial := d.Source.Peek()
			mustClick(t, tt, tc.wantAction("zh-Hans"))
			tt.Frame()
			tt.Advance(200 * time.Millisecond)
			got := d.Source.Peek()
			if tc.keepsIntro && !strings.HasPrefix(got, initial) {
				t.Fatalf("%s dropped initial text on append: initial=%q got=%q", tc.code, initial, got)
			}
			if !tc.keepsIntro && strings.Contains(got, "已经到达的内容可以先读") {
				t.Fatalf("%s did not replay from stream base: got=%q", tc.code, got)
			}
		})
	}
}

func TestMarkdownStreamReadbackResize(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-18")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()
	d := s.MarkdownReaders.Forms[15]
	list := d.List
	desktop := d.streamStage.Bounds()
	d.start()
	for range 6 {
		tt.Advance(120 * time.Millisecond)
	}
	tt.Wheel(list.Bounds().Center(), 0, -list.Bounds().H, true, 0)
	tt.Advance(4 * time.Second)
	for _, width := range []float32{492, 1440} {
		tt.Resize(width, 900)
		tt.Frame()
		stage := d.streamStage.Bounds()
		if stage.X < documentExampleInset || stage.X+stage.W > width-documentExampleInset || stage.H != desktop.H || width == 1440 && stage.W != desktop.W {
			t.Errorf("window %g, stage %v, desktop %v", width, stage, desktop)
		}
		action, ok := tt.AccessByRole(ui.RoleButton, "Latest output")
		if !ok || action.Bounds.X+action.Bounds.W > stage.X+stage.W || list != d.List || list.AtEnd() {
			t.Errorf("resize lost readback or its action: %v", action.Bounds)
		}
	}
}

func TestMarkdownStream04DesktopWidthAvoidsOrphanWrapAndStillFollows(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
			s.RestoreBrowserLocation("#components/MarkdownReader-18")
			tt := newGalleryTester(t, s.View, 1440, 900)
			tt.SetLocale("en")
			tt.Frame()
			tt.Frame()

			d := s.MarkdownReaders.Forms[15]
			stage := d.streamStage.Bounds()
			statusCount := 0
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleStatus && node.Name == markdownCopy("en", "Waiting") {
					statusCount++
				}
			}
			if statusCount != 1 {
				t.Fatalf("expected one waiting status, got %d", statusCount)
			}
			if stage.W < 490 || stage.W > 510 || math.Abs(float64(stage.H-380)) > 1 {
				t.Fatalf("MarkdownReader-18 desktop stage bounds = %+v, want ~500x380", stage)
			}
			intro, ok := tt.Find("Arrived content is readable and copyable right away.")
			if !ok {
				t.Fatal("MarkdownReader-18 initial reply prose missing")
			}
			readingSize := theme.TokensFor(nil).Typography.ReadingSize
			if intro.H > readingSize*2.1 {
				t.Fatalf("MarkdownReader-18 initial prose wrapped onto multiple lines at widened lane: bounds=%+v readingSize=%g", intro, readingSize)
			}

			mustClick(t, tt, galleryText("en", "markdownReplayFromStart"))
			tt.Frame()
			for range 14 {
				tt.Advance(120 * time.Millisecond)
			}
			tt.Advance(time.Second)
			if !d.Done.Get() || d.StreamScroll.MaxY() <= 0 || !d.List.AtEnd() {
				t.Fatalf("widened MarkdownReader-18 did not overflow and auto-follow: done=%t maxY=%g atEnd=%t", d.Done.Get(), d.StreamScroll.MaxY(), d.List.AtEnd())
			}
			listBounds, replyBounds := d.List.Bounds(), d.Handles[2].Bounds()
			clearance := (listBounds.X + listBounds.W) - (replyBounds.X + replyBounds.W)
			if clearance < 13.5 {
				t.Fatalf("widened MarkdownReader-18 lost scrollbar clearance: list=%+v reply=%+v clearance=%g", listBounds, replyBounds, clearance)
			}
		})
	}
}

func TestMarkdownStream03CompletionCueJumpAndManualScrollBack(t *testing.T) {
	s := New()
	defer s.Close()
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/MarkdownReader-17")
	tt := newGalleryTester(t, s.View, 1440, 900)
	tt.SetLocale("en")
	tt.Frame()

	d := s.MarkdownReaders.Forms[14]
	// Select part of the opening sentence before starting the append.
	intro, ok := tt.Find(strings.TrimSpace(d.StreamBase))
	if !ok {
		t.Fatal("MarkdownReader-17 initial text missing")
	}
	tt.Press(ui.Point{X: intro.X + 2, Y: intro.Y + 10}, 0)
	tt.MoveTo(ui.Point{X: intro.X + 90, Y: intro.Y + 10})
	tt.Release(ui.Point{X: intro.X + 90, Y: intro.Y + 10})
	tt.Key(ui.Cmd, ui.KeyC)
	selected := tt.Clipboard()
	if selected == "" {
		t.Fatal("failed to select initial text in MarkdownReader-17")
	}

	mustClick(t, tt, markdownStreamActionLabel("en", 14))
	tt.Frame()
	for n := 0; n < 40 && !d.Done.Get(); n++ {
		tt.Advance(150 * time.Millisecond)
	}
	tt.Advance(time.Second)

	// Reading position and selection stay untouched during append.
	if d.Reader.Scroll().Y() != 0 || d.Reader.Scroll().MaxY() <= 0 {
		t.Fatalf("expected overflowing reader to stay at top: y=%g maxY=%g", d.Reader.Scroll().Y(), d.Reader.Scroll().MaxY())
	}
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != selected {
		t.Fatalf("selection corrupted during append: got %q want %q", tt.Clipboard(), selected)
	}

	// An in-viewport completion + jump-to-end pill must be visible above the fold.
	jumpLabel := galleryText("en", "markdownStreamCompleteJump")
	pill, ok := tt.AccessByRole(ui.RoleButton, jumpLabel)
	if !ok || pill.Offscreen || pill.Bounds.Y+pill.Bounds.H > 900 {
		t.Fatalf("MarkdownReader-17 missing visible in-viewport completion pill %q: ok=%v node=%+v", jumpLabel, ok, pill)
	}

	// Clicking the pill jumps smoothly to the end so the final line becomes visible.
	tt.ClickAt(pill.Bounds.Center())
	tt.Advance(time.Second)
	if d.Reader.Scroll().Y() < d.Reader.Scroll().MaxY()-4 {
		t.Fatalf("clicking completion pill did not reach end: y=%g maxY=%g", d.Reader.Scroll().Y(), d.Reader.Scroll().MaxY())
	}
	if _, still := tt.AccessByRole(ui.RoleButton, jumpLabel); still {
		t.Fatal("jump-to-end pill stayed visible after reaching the bottom")
	}

	// Manual upward wheel scrolls back up without snapping back down and re-exposes the return-to-end control.
	readerRect := d.Handles[0].Bounds()
	tt.Wheel(ui.Point{X: readerRect.X + readerRect.W/2, Y: readerRect.Y + readerRect.H/2}, 0, -240, false, 0)
	tt.Advance(500 * time.Millisecond)
	if d.Reader.Scroll().Y() >= d.Reader.Scroll().MaxY()-10 {
		t.Fatalf("manual upward wheel did not scroll back up: y=%g maxY=%g", d.Reader.Scroll().Y(), d.Reader.Scroll().MaxY())
	}
	returnLabel := galleryText("en", "markdownStreamJumpEnd")
	if back, ok := tt.AccessByRole(ui.RoleButton, returnLabel); !ok || back.Offscreen {
		t.Fatalf("manual scroll back up did not expose %q pill: ok=%v node=%+v", returnLabel, ok, back)
	}
}

func renderMarkdownReader(i int, d *markdownReaderDemo, active bool) {
	renderMarkdownReaderWithStyle(i, d, active, codeblock.CodeStyleAuto)
}

func TestMarkdownStreamMessageFocusRing(t *testing.T) {
	var first ui.Element
	tt := newGalleryTester(t, func() {
		ui.List([]string{"question", "reply"}, stringKey, func(id string, row ui.ListRow) {
			if id == "question" {
				first = row.Element()
			}
			markdownStreamMessage(row).Children(func() { ui.Text(id) })
		}).Style(style.Size(style.Fill))
	}, 500, 380)
	tt.Frame()
	b := first.Bounds()
	before := tt.Image()
	first.Focus(ui.FocusOptions{FocusVisible: true})
	tt.Frame()
	if !first.FocusVisible() || first.Bounds() != b {
		t.Fatalf("focus visible=%v, bounds %v -> %v", first.FocusVisible(), b, first.Bounds())
	}
	after := tt.Image()
	x, y := int(b.Center().X), int(b.Center().Y)
	for _, p := range [][2]int{{int(b.X) + 1, y}, {int(b.X+b.W) - 2, y}, {x, int(b.Y) + 1}, {x, int(b.Y+b.H) - 2}} {
		if before.RGBAAt(p[0], p[1]) == after.RGBAAt(p[0], p[1]) {
			t.Errorf("missing focus ring inside %v at %v", b, p)
		}
	}
}

func TestConversationReadingSize(t *testing.T) {
	t.Run("stream", func(t *testing.T) {
		d := newMarkdownReaderDemo(12)
		opts := ui.NewSignal(theme.AppearanceOptions{})
		tt := newGalleryTester(t, func() {
			theme.AdoptOptions(opts)
			mountMarkdownReader(12, d, func() bool { return true }, codeblock.CodeStyleAuto)
		}, 850, 500)
		_, paragraph, _ := strings.Cut(d.Source.Peek(), "\n\n")
		paragraph = strings.TrimSpace(paragraph)
		before, ok := tt.Find(paragraph)
		opts.Set(theme.AppearanceOptions{Typography: theme.TypographyOptions{ReadingSize: 24}})
		tt.Frame()
		after, found := tt.Find(paragraph)
		if !ok || !found || after.H <= before.H {
			t.Fatalf("stream paragraph height %v to %v", before, after)
		}
	})
	t.Run("reply", func(t *testing.T) {
		opts := ui.NewSignal(theme.AppearanceOptions{})
		b := conversationBlocks("en")[0]
		b.response = "Reply"
		tt := newGalleryTester(t, func() { theme.AdoptOptions(opts); conversationMessage(b) }, 700, 400)
		before, ok := tt.Find(b.response)
		opts.Set(theme.AppearanceOptions{Typography: theme.TypographyOptions{ReadingSize: 24}})
		tt.Frame()
		after, found := tt.Find(b.response)
		if !ok || !found || after.H <= before.H {
			t.Fatalf("reply height %v to %v", before, after)
		}
	})
}

func selectedPlainText(list *ui.ListElement[string, string]) string {
	parts := list.SelectedTexts()
	if len(parts) == 0 {
		return ""
	}
	var b strings.Builder
	for i, part := range parts {
		if i > 0 {
			b.WriteByte('\n')
		}
		runes := []rune(part.Text)
		b.WriteString(string(runes[part.Start:part.End]))
	}
	return b.String()
}

func TestMarkdownStreamSelectionPausesFollow(t *testing.T) {
	setup := func(t *testing.T) (*markdownReaderDemo, *ui.Tester) {
		t.Helper()
		d := newMarkdownReaderDemo(15)
		tt := newGalleryTester(t, func() {
			ui.Column().Style(style.Width(500)).Children(func() { renderMarkdownReader(15, d, true) })
		}, 560, 460)
		tt.SetLocale("en")
		tt.Frame()
		return d, tt
	}

	t.Run("drag during overflow glide holds and stays paused after release", func(t *testing.T) {
		d, tt := setup(t)
		d.start()
		tt.Frame()
		for range 5 {
			tt.Advance(120 * time.Millisecond)
		}
		if d.StreamScroll.MaxY() <= 0 {
			t.Fatalf("expected overflowing stream before drag, maxY=%g", d.StreamScroll.MaxY())
		}
		lineText := "Keep source first. Add native selection."
		line, ok := tt.Find(lineText)
		if !ok {
			lineText = "File tree, editor, and diff are ready."
			line, ok = tt.Find(lineText)
		}
		if !ok {
			t.Fatalf("missing visible prose line for drag: texts=%v", tt.Texts())
		}
		start := ui.Point{X: line.X + 4, Y: line.Y + 8}
		tt.Press(start, 0)
		// Press alone does not pause follow; capture the baseline Y right before dragging out a selection.
		pressedLine, ok := tt.Find(lineText)
		if !ok {
			t.Fatalf("line disappeared on press")
		}
		beforeY := pressedLine.Y
		dragTo := ui.Point{X: start.X + 60, Y: pressedLine.Y + 8}
		tt.MoveTo(dragTo)
		heldLine, ok := tt.Find(lineText)
		if !ok || math.Abs(float64(heldLine.Y-beforeY)) > 1 {
			t.Fatalf("first drag frame drifted before holding: y %g -> %g", beforeY, heldLine.Y)
		}
		tt.Frame()
		heldLine, ok = tt.Find(lineText)
		if !ok || math.Abs(float64(heldLine.Y-beforeY)) > 1 {
			t.Fatalf("next frame after drag drifted: y %g -> %g", beforeY, heldLine.Y)
		}
		selText := selectedPlainText(d.List)
		if selText == "" {
			t.Fatal("drag did not produce a non-empty selection")
		}

		for range 4 {
			tt.Advance(120 * time.Millisecond)
		}
		afterHold, ok := tt.Find(lineText)
		if !ok || math.Abs(float64(afterHold.Y-beforeY)) > 1 {
			t.Fatalf("selected text drifted during streaming drag: y %g -> %g (atEnd=%t scrollY=%g maxY=%g)", beforeY, afterHold.Y, d.List.AtEnd(), d.StreamScroll.Y(), d.StreamScroll.MaxY())
		}
		if got := selectedPlainText(d.List); got != selText {
			t.Fatalf("selection changed while holding pointer still: %q -> %q", selText, got)
		}
		if d.List.AtEnd() {
			t.Fatalf("expected follow to pause while dragging during growth: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
		}
		if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
			t.Fatal("expected Latest output action once new content grew below paused selection")
		}

		// Nudging pointer by a few pixels must stay on the same line, not sweep multiple blocks.
		nudge := ui.Point{X: dragTo.X + 6, Y: dragTo.Y}
		tt.MoveTo(nudge)
		tt.Release(nudge)
		nudgedSel := selectedPlainText(d.List)
		tt.Key(ui.Cmd, ui.KeyC)
		copied := tt.Clipboard()
		if nudgedSel == "" || copied != nudgedSel || !strings.HasPrefix(nudgedSel, selText) || strings.Contains(copied, "\n") || strings.Contains(copied, "Sample Code") {
			t.Fatalf("nudged drag selection crossed paragraphs: sel=%q copied=%q initial=%q", nudgedSel, copied, selText)
		}

		// Releasing pointer must not auto-resume following while remaining chunks arrive.
		for range 12 {
			tt.Advance(120 * time.Millisecond)
		}
		tt.Advance(time.Second)
		if !d.Done.Get() || !d.Reader.Revealed() {
			t.Fatalf("stream did not finish: done=%t revealed=%t", d.Done.Get(), d.Reader.Revealed())
		}
		afterRelease, ok := tt.Find(lineText)
		if !ok || math.Abs(float64(afterRelease.Y-beforeY)) > 1 || d.List.AtEnd() {
			t.Fatalf("releasing selection resumed follow: y %g -> %g atEnd=%t", beforeY, afterRelease.Y, d.List.AtEnd())
		}
		if got := selectedPlainText(d.List); got != nudgedSel {
			t.Fatalf("selection changed after release: %q -> %q", nudgedSel, got)
		}
		pill, shown := tt.AccessByRole(ui.RoleButton, "Latest output")
		if !shown {
			t.Fatal("Latest output disappeared after releasing selection")
		}

		// Clearing the selection after growth must actually empty it and keep follow paused.
		tt.ClickAt(start)
		tt.Frame()
		if got := selectedPlainText(d.List); got != "" {
			t.Fatalf("click did not clear selection: %q", got)
		}
		if d.List.AtEnd() {
			t.Fatal("clearing selection after pause unexpectedly resumed follow")
		}

		// Re-select a word so we verify Latest output resumes while a prior selection stays intact.
		word, ok := tt.Find(lineText)
		if !ok {
			t.Fatalf("missing line %q for re-selection", lineText)
		}
		p := ui.Point{X: word.X + 8, Y: word.Y + 8}
		tt.PressButton(p, 0, 2)
		tt.Release(p)
		tt.Frame()
		reselected := selectedPlainText(d.List)
		if reselected == "" {
			t.Fatal("double-click did not re-select a word")
		}

		tt.ClickAt(pill.Bounds.Center())
		tt.Advance(1500 * time.Millisecond)
		if !d.List.AtEnd() {
			t.Fatalf("clicking Latest output did not return to end: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
		}
		if got := selectedPlainText(d.List); got != reselected {
			t.Fatalf("returning to latest changed prior selection: %q -> %q", reselected, got)
		}
		d.Source.Set(d.Source.Peek() + "\nAdditional line after resuming.\n")
		tt.Advance(time.Second)
		if !d.List.AtEnd() {
			t.Fatalf("follow did not stay resumed after Latest output with prior selection intact: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
		}
	})

	t.Run("drag before overflow holds when stream crosses viewport height", func(t *testing.T) {
		d, tt := setup(t)
		d.start()
		tt.Frame()
		question, ok1 := tt.Find("How do we compose a Workspace?")
		context, ok2 := tt.Find("File tree, editor, and diff are ready.")
		if !ok1 || !ok2 {
			t.Fatalf("missing initial messages: q=%v ctx=%v", ok1, ok2)
		}
		beforeY := context.Y
		from := ui.Point{X: question.X + 4, Y: question.Center().Y}
		to := ui.Point{X: context.X + 80, Y: context.Center().Y}
		tt.Press(from, 0)
		tt.MoveTo(to)
		if cur, ok := tt.Find("File tree, editor, and diff are ready."); !ok || math.Abs(float64(cur.Y-beforeY)) > 1 {
			t.Fatalf("first drag frame drifted before overflow: y %g -> %g", beforeY, cur.Y)
		}
		tt.Frame()
		selText := selectedPlainText(d.List)
		if selText == "" {
			t.Fatal("drag before overflow did not select text")
		}

		for range 12 {
			tt.Advance(120 * time.Millisecond)
		}
		afterHold, ok := tt.Find("File tree, editor, and diff are ready.")
		if !ok || math.Abs(float64(afterHold.Y-beforeY)) > 1 || d.List.AtEnd() {
			t.Fatalf("drag before overflow drifted once content grew: y %g -> %g atEnd=%t scrollY=%g maxY=%g", beforeY, afterHold.Y, d.List.AtEnd(), d.StreamScroll.Y(), d.StreamScroll.MaxY())
		}
		if got := selectedPlainText(d.List); got != selText {
			t.Fatalf("pre-overflow selection drifted while holding: %q -> %q", selText, got)
		}
		nudge := ui.Point{X: to.X + 6, Y: to.Y}
		tt.MoveTo(nudge)
		tt.Release(nudge)
		nudgedSel := selectedPlainText(d.List)
		tt.Key(ui.Cmd, ui.KeyC)
		copied := tt.Clipboard()
		if !strings.Contains(copied, "How do we compose") || strings.Contains(copied, "Streaming Reply") || strings.Contains(copied, "Sample Code") {
			t.Fatalf("nudged drag before overflow swept reply content: %q", copied)
		}
		if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
			t.Fatal("missing Latest output after holding pre-overflow drag")
		}

		// Manual scroll back to the bottom resumes following without clearing the selection.
		tt.Advance(time.Second)
		tt.Wheel(d.List.Bounds().Center(), 0, d.StreamScroll.MaxY()+100, true, 0)
		tt.Frame()
		if !d.List.AtEnd() {
			t.Fatalf("manual wheel to bottom did not reach end: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
		}
		if got := selectedPlainText(d.List); got != nudgedSel {
			t.Fatalf("manual wheel to bottom changed selection: %q -> %q", nudgedSel, got)
		}
		d.Source.Set(d.Source.Peek() + "\nAppended after manual bottom scroll.\n")
		tt.Advance(time.Second)
		if !d.List.AtEnd() {
			t.Fatalf("follow did not resume after manual scroll to bottom: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
		}
	})

	for _, mode := range []string{"clear", "collapse", "wheel up"} {
		t.Run("before overflow "+mode+" keeps follow paused", func(t *testing.T) {
			d, tt := setup(t)
			d.start()
			tt.Frame()
			context, ok := tt.Find("File tree, editor, and diff are ready.")
			if !ok {
				t.Fatal("missing context message")
			}
			heldY := context.Y
			from := ui.Point{X: context.X + 2, Y: context.Center().Y}
			to := ui.Point{X: context.X + 80, Y: context.Center().Y}
			tt.Press(from, 0)
			tt.MoveTo(to)
			if selectedPlainText(d.List) == "" {
				t.Fatal("drag did not select text")
			}
			switch mode {
			case "clear":
				tt.Release(to)
				tt.ClickAt(from)
				tt.Frame()
				if got := selectedPlainText(d.List); got != "" {
					t.Fatalf("early click did not clear selection: %q", got)
				}
			case "collapse":
				tt.MoveTo(from)
				tt.Release(from)
				tt.Frame()
				if got := selectedPlainText(d.List); got != "" {
					t.Fatalf("collapsed drag did not clear selection: %q", got)
				}
			case "wheel up":
				tt.Release(to)
				tt.Wheel(d.List.Bounds().Center(), 0, -10, true, 0)
				tt.Frame()
			}
			if d.StreamScroll.MaxY() != 0 {
				t.Fatalf("expected unoverflowed stage at %s, maxY=%g", mode, d.StreamScroll.MaxY())
			}

			for range 14 {
				tt.Advance(120 * time.Millisecond)
			}
			tt.Advance(time.Second)
			after, ok := tt.Find("File tree, editor, and diff are ready.")
			if !ok || math.Abs(float64(after.Y-heldY)) > 1 || d.List.AtEnd() {
				t.Fatalf("pre-overflow %s resumed follow: y %g -> %g atEnd=%t", mode, heldY, after.Y, d.List.AtEnd())
			}
			if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
				t.Fatalf("missing Latest output after pre-overflow %s", mode)
			}
		})
	}

	for _, reveal := range []string{"word", "once"} {
		t.Run("single large chunk ("+reveal+") pauses and shows Latest output", func(t *testing.T) {
			d, tt := setup(t)
			d.Reveal.Set(reveal)
			d.Chunks = []string{strings.Repeat("output here.\n\n", 24)}
			d.start()
			tt.Frame()
			context, ok := tt.Find("File tree, editor, and diff are ready.")
			if !ok {
				t.Fatal("missing context message")
			}
			heldY := context.Y
			from := ui.Point{X: context.X + 4, Y: context.Center().Y}
			to := ui.Point{X: context.X + 80, Y: context.Center().Y}
			tt.Press(from, 0)
			tt.MoveTo(to)
			selText := selectedPlainText(d.List)
			if selText == "" {
				t.Fatal("drag did not select text")
			}
			tt.Advance(500 * time.Millisecond)
			tt.Release(to)
			tt.Advance(2 * time.Second)
			for range 4 {
				tt.Frame()
			}
			after, ok := tt.Find("File tree, editor, and diff are ready.")
			if !ok || math.Abs(float64(after.Y-heldY)) > 1 || d.List.AtEnd() {
				t.Fatalf("single chunk (%s) drifted: y %g -> %g atEnd=%t", reveal, heldY, after.Y, d.List.AtEnd())
			}
			if got := selectedPlainText(d.List); got != selText {
				t.Fatalf("single chunk (%s) changed selection: %q -> %q", reveal, selText, got)
			}
			if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
				t.Fatalf("single chunk (%s) did not show Latest output (seen=%d len=%d)", reveal, d.seenSourceLen, len(d.Source.Peek()))
			}
		})
	}

	for _, gesture := range []string{"double click", "select all", "shift arrow"} {
		t.Run(gesture+" during streaming pauses follow", func(t *testing.T) {
			d, tt := setup(t)
			d.start()
			tt.Frame()
			context, ok := tt.Find("File tree, editor, and diff are ready.")
			if !ok {
				t.Fatal("missing context message")
			}
			heldY := context.Y
			p := ui.Point{X: context.X + 4, Y: context.Center().Y}
			switch gesture {
			case "double click":
				tt.PressButton(p, 0, 2)
				tt.Release(p)
			case "select all":
				tt.ClickAt(p)
				tt.Key(ui.Cmd, ui.KeyA)
			case "shift arrow":
				tt.ClickAt(p)
				tt.Key(ui.Shift, ui.KeyRight)
			}
			tt.Frame()
			selText := selectedPlainText(d.List)
			if selText == "" {
				t.Fatalf("%s did not create a selection", gesture)
			}
			if gesture == "double click" && selText != "File" {
				t.Fatalf("double-click selected %q, want %q", selText, "File")
			}
			for range 14 {
				tt.Advance(120 * time.Millisecond)
			}
			tt.Advance(time.Second)
			after, ok := tt.Find("File tree, editor, and diff are ready.")
			if !ok || math.Abs(float64(after.Y-heldY)) > 1 || d.List.AtEnd() {
				t.Fatalf("%s during streaming did not pause follow: y %g -> %g atEnd=%t", gesture, heldY, after.Y, d.List.AtEnd())
			}
			if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
				t.Fatalf("%s during streaming did not show Latest output", gesture)
			}
			tt.Key(ui.Cmd, ui.KeyC)
			if got := tt.Clipboard(); got == "" || gesture == "double click" && got != "File" {
				t.Fatalf("%s copied %q", gesture, got)
			}
		})
	}

	t.Run("hidden mounted stream stays idle while paused and keeps hold on return", func(t *testing.T) {
		d := newMarkdownReaderDemo(15)
		active := ui.NewSignal(true)
		tt := newGalleryTester(t, func() {
			ui.Column().Style(style.Width(500)).Children(func() {
				mountMarkdownReader(15, d, active.Get, codeblock.CodeStyleAuto)
			})
		}, 560, 460)
		tt.SetLocale("en")
		tt.Frame()
		d.start()
		tt.Frame()
		context, ok := tt.Find("File tree, editor, and diff are ready.")
		if !ok {
			t.Fatal("missing context message")
		}
		heldY := context.Y
		from := ui.Point{X: context.X + 4, Y: context.Center().Y}
		to := ui.Point{X: context.X + 80, Y: context.Center().Y}
		tt.Press(from, 0)
		tt.MoveTo(to)
		tt.Release(to)
		active.Set(false)
		tt.Advance(400 * time.Millisecond)
		for i := range 3 {
			tt.Frame()
			if tt.Timers() != 0 || tt.FrameRequested() {
				t.Fatalf("hidden mounted stream kept spinning on frame %d: timers=%d frameReq=%t", i, tt.Timers(), tt.FrameRequested())
			}
		}
		active.Set(true)
		tt.Frame()
		for range 16 {
			tt.Advance(120 * time.Millisecond)
		}
		tt.Advance(time.Second)
		after, ok := tt.Find("File tree, editor, and diff are ready.")
		if !ok || math.Abs(float64(after.Y-heldY)) > 1 || d.List.AtEnd() {
			t.Fatalf("latched hold lost after hiding and returning: y %g -> %g atEnd=%t", heldY, after.Y, d.List.AtEnd())
		}
		if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
			t.Fatal("missing Latest output after returning to hidden paused stream")
		}
	})

	t.Run("single click without drag keeps following", func(t *testing.T) {
		d, tt := setup(t)
		d.start()
		tt.Frame()
		for range 5 {
			tt.Advance(120 * time.Millisecond)
		}
		list := d.List.Bounds()
		tt.ClickAt(ui.Point{X: list.X + 30, Y: list.Center().Y})
		tt.Frame()
		if got := selectedPlainText(d.List); got != "" {
			t.Fatalf("single click created selection %q", got)
		}
		for range 14 {
			tt.Advance(120 * time.Millisecond)
		}
		tt.Advance(time.Second)
		if !d.Done.Get() || !d.Reader.Revealed() || !d.List.AtEnd() {
			t.Fatalf("single click interrupted auto-follow: done=%t revealed=%t atEnd=%t y=%g maxY=%g", d.Done.Get(), d.Reader.Revealed(), d.List.AtEnd(), d.StreamScroll.Y(), d.StreamScroll.MaxY())
		}
		if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); shown {
			t.Fatal("single click caused Latest output to appear")
		}
	})

	t.Run("post-completion double click copy, arrow scroll, and zero idle frames", func(t *testing.T) {
		d, tt := setup(t)
		d.start()
		tt.Frame()
		for range 14 {
			tt.Advance(120 * time.Millisecond)
		}
		tt.Advance(time.Second)
		if !d.Done.Get() || !d.Reader.Revealed() || !d.List.AtEnd() {
			t.Fatalf("stream did not settle at end: done=%t revealed=%t atEnd=%t", d.Done.Get(), d.Reader.Revealed(), d.List.AtEnd())
		}
		code, ok := tt.Find("Sample reply complete.")
		if !ok {
			t.Fatal("missing final line")
		}
		p := ui.Point{X: code.X + 8, Y: code.Center().Y}
		tt.PressButton(p, 0, 2)
		tt.Release(p)
		tt.Frame()
		tt.Key(ui.Cmd, ui.KeyC)
		if got := tt.Clipboard(); got != "Sample" {
			t.Fatalf("double-click copied %q, want %q", got, "Sample")
		}
		for range 4 {
			tt.Frame()
		}
		if tt.FrameRequested() {
			t.Fatal("completed stream with selection at end kept requesting idle frames")
		}
		beforeY := d.StreamScroll.Y()
		for range 4 {
			tt.Key(0, ui.KeyUp)
		}
		tt.Advance(400 * time.Millisecond)
		upY := d.StreamScroll.Y()
		if upY >= beforeY {
			t.Fatalf("Up arrows did not scroll upward: before=%g after=%g", beforeY, upY)
		}
		for range 6 {
			tt.Key(0, ui.KeyDown)
		}
		tt.Advance(400 * time.Millisecond)
		if d.StreamScroll.Y() <= upY {
			t.Fatalf("Down arrows did not scroll downward: up=%g after=%g", upY, d.StreamScroll.Y())
		}
	})
}

func TestMarkdownStreamLatestClickNearEnd(t *testing.T) {
	d := newMarkdownReaderDemo(15)
	tt := newGalleryTester(t, func() {
		ui.Column().Style(style.Width(500)).Children(func() { renderMarkdownReader(15, d, true) })
	}, 560, 460)
	tt.SetLocale("en")
	tt.Frame()

	d.start()
	tt.Frame()
	for range 5 {
		tt.Advance(120 * time.Millisecond)
	}
	if d.StreamScroll.MaxY() <= 0 {
		t.Fatalf("expected overflowing stream, maxY=%g", d.StreamScroll.MaxY())
	}
	center := d.List.Bounds().Center()
	tt.Wheel(center, 0, -60, false, 0)
	for range 16 {
		tt.Advance(120 * time.Millisecond)
	}
	tt.Advance(time.Second)
	if !d.Done.Get() || !d.Reader.Revealed() {
		t.Fatalf("stream did not complete: done=%t revealed=%t", d.Done.Get(), d.Reader.Revealed())
	}
	pill, ok := tt.AccessByRole(ui.RoleButton, "Latest output")
	if !ok {
		t.Fatal("Latest output button missing before click")
	}

	// Click Latest output, let the spring glide ~0.8s, then click blank space.
	tt.ClickAt(pill.Bounds.Center())
	tt.Advance(800 * time.Millisecond)
	blank := ui.Point{X: d.List.Bounds().X + d.List.Bounds().W - 24, Y: d.List.Bounds().Y + 24}
	tt.ClickAt(blank)
	tt.Advance(200 * time.Millisecond)
	if _, reappeared := tt.AccessByRole(ui.RoleButton, "Latest output"); reappeared {
		t.Fatalf("Latest output reappeared after clicking blank area near bottom: y=%g maxY=%g atEnd=%t",
			d.StreamScroll.Y(), d.StreamScroll.MaxY(), d.List.AtEnd())
	}
	if !d.List.AtEnd() {
		t.Fatalf("expected list to settle at end after click within 2 DIP: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}

	// New output after settling at end continues following automatically.
	d.Source.Set(d.Source.Peek() + "\nTrailing follow line.\n")
	tt.Advance(time.Second)
	if !d.List.AtEnd() {
		t.Fatalf("follow broke after near-end click: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}

	// Scrolling back up by 1 DIP uses native AtEnd: appending stays paused and shows Latest output.
	tt.Wheel(center, 0, -1, true, 0)
	tt.Frame()
	if d.List.AtEnd() {
		t.Fatalf("1 DIP upward wheel stayed at end: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); shown {
		t.Fatal("Latest output falsely appeared when scrolling up with no new content")
	}
	upOneY := d.StreamScroll.Y()
	d.Source.Set(d.Source.Peek() + "\nextra\n")
	tt.Frame()
	tt.Advance(time.Second)
	if d.List.AtEnd() || math.Abs(float64(d.StreamScroll.Y()-upOneY)) > 1 {
		t.Fatalf("1 DIP upward scroll was pulled to end on append: y %g -> %g maxY=%g atEnd=%t", upOneY, d.StreamScroll.Y(), d.StreamScroll.MaxY(), d.List.AtEnd())
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
		t.Fatal("Latest output missing after appending while 1 DIP above bottom")
	}

	// Clicking Latest output when already within 2 DIP settles immediately without leaving a lingering glide.
	d.StreamScroll.ScrollTo(0, d.StreamScroll.MaxY()-1)
	tt.Frame()
	d.hasNewBelow.Set(true)
	d.seenSourceLen = len(d.Source.Peek()) - 1
	tt.Frame()
	pill, ok = tt.AccessByRole(ui.RoleButton, "Latest output")
	if !ok {
		t.Fatal("Latest output missing at 1 DIP above bottom")
	}
	tt.ClickAt(pill.Bounds.Center())
	tt.ClickAt(blank)
	tt.Frame()
	if !d.List.AtEnd() {
		t.Fatalf("near-end Latest output click did not settle at end: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); shown {
		t.Fatal("Latest output reappeared after near-end Latest output click")
	}

	// Interrupting a glide far from the bottom still stops and restores Latest output.
	d.Source.Set(d.Source.Peek() + strings.Repeat("\nAnother trailing line.\n", 18))
	tt.Frame()
	tt.Wheel(center, 0, -d.StreamScroll.MaxY(), true, 0)
	tt.Frame()
	d.Source.Set(d.Source.Peek() + "\nUnread tail.\n")
	tt.Frame()
	pill, ok = tt.AccessByRole(ui.RoleButton, "Latest output")
	if !ok {
		t.Fatal("Latest output missing after scrolling to top")
	}
	tt.ClickAt(pill.Bounds.Center())
	tt.Advance(40 * time.Millisecond)
	tt.ClickAt(blank)
	tt.Advance(300 * time.Millisecond)
	if d.List.AtEnd() {
		t.Fatalf("early mid-glide click should pause instead of jumping to end: y=%g maxY=%g", d.StreamScroll.Y(), d.StreamScroll.MaxY())
	}
	if _, shown := tt.AccessByRole(ui.RoleButton, "Latest output"); !shown {
		t.Fatal("Latest output did not return after early mid-glide interruption")
	}
}
