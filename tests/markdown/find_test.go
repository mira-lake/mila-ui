package markdown_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	nativemd "github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFindDocumentNavigationAndReplacement(t *testing.T) {
	sourceSig := ui.NewSignal("# 压缩\n\n压**缩** [压缩](https://example.test/hidden)\n\n" +
		strings.Repeat("阅读内容。\n\n", 40) + "末尾压缩\n\n```go\n// 压缩\n```\n")
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&state, sourceSig, markdownui.MarkdownReaderOptions{Find: true, Height: 220})
	}, testkit.WithSize(500, 400))
	h.SetLocale("zh-Hans")
	h.Frame()

	h.MustClick("文内查找")
	h.Type("压缩")
	h.Frame()
	if _, ok := h.Find("1/5"); !ok {
		t.Fatalf("visible word matching lost formatting/link/code: %v", h.Texts())
	}

	// Composition confirmation must not navigate (tested via KeyPress/KeyRelease bypassing Tester.Key filter).
	h.Compose("su", 2)
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	if h.HasText("2/5") {
		t.Fatal("composition confirmation navigated")
	}
	h.Compose("", 0)
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("压缩")
	h.Frame()

	h.Key(0, ui.KeyEnter)
	h.Frame()
	if _, ok := h.Find("2/5"); !ok {
		t.Fatalf("Enter did not advance: %v", h.Texts())
	}
	h.Key(ui.Shift, ui.KeyEnter)
	h.Frame()
	h.Key(ui.Shift, ui.KeyEnter)
	h.Frame()
	if _, ok := h.Find("5/5"); !ok {
		t.Fatalf("previous did not wrap: %v", h.Texts())
	}
	if ui.Untrack(state.Scroll().Y) <= 0 {
		t.Fatal("last match was not revealed")
	}

	h.Resize(360, 360)
	h.SetMode(theme.AppearanceDark)
	h.Key(0, ui.KeyEnter)
	h.Key(ui.Shift, ui.KeyEnter)
	if !h.HasText("5/5") {
		t.Fatalf("relayout changed results: %v", h.Texts())
	}

	h.Scroll(ui.Point{X: 150, Y: 250}, 0, -80)
	before := ui.Untrack(state.Scroll().Y)
	for range 4 {
		h.Frame()
	}
	if ui.Untrack(state.Scroll().Y) != before {
		t.Fatalf("idle changed scroll: %g -> %g", before, ui.Untrack(state.Scroll().Y))
	}

	for _, hidden := range []string{"hidden", "**", "https://"} {
		h.Key(ui.Cmd, ui.KeyA)
		h.Type(hidden)
		h.Frame()
		if !h.HasText("无匹配 · 区分大小写") || state.FindCount() != 0 {
			t.Fatalf("hidden syntax %q counted: %v", hidden, h.Texts())
		}
	}

	h.Key(ui.Cmd, ui.KeyA)
	h.Type("压缩")
	h.Frame()
	sourceSig.Set("新文档，只有一次压缩。")
	h.Frame()
	h.Frame()
	if _, ok := h.Find("1/1"); !ok {
		t.Fatalf("source replacement kept stale results: %v", h.Texts())
	}

	h.Key(ui.Cmd, ui.KeyA)
	h.Type("hidden")
	h.Frame()
	if _, ok := h.Find("无匹配 · 区分大小写"); !ok {
		t.Fatalf("link destination counted as visible text: %v", h.Texts())
	}

	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, ok := h.Find("无匹配 · 区分大小写"); ok {
		t.Fatal("Escape did not close find")
	}
	h.Advance(3 * time.Second)
	for range 4 {
		h.Frame()
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("closed find kept requesting frames: frameReq=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestFindRemountWithPendingSourceChange(t *testing.T) {
	var state markdownui.State
	oldSource := ui.NewSignal("hit one and hit two")
	newSource := ui.NewSignal("")
	page := ui.NewSignal("first")
	pauseFirst := ui.NewSignal(false)
	exit := &ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond}, Opacity: true}
	h := testkit.New(t, func() {
		ui.For(func() []string { return []string{page.Get()} }, func(id string) string { return id }, func(id string) {
			source := newSource
			opts := markdownui.MarkdownReaderOptions{Find: true, Height: 180}
			if id == "first" {
				source = oldSource
				opts.Paused = pauseFirst.Get
			}
			markdownui.Reader(&state, source, opts).Style(ui.Animate(exit), s.Exit(s.Opacity(0)))
		})
	}, testkit.WithSize(480, 320))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Find in document")
	h.Type("hit")
	h.Key(0, ui.KeyEnter)
	if !h.HasText("2/2") {
		t.Fatalf("initial navigation failed: %v", h.Texts())
	}

	// Mount an empty document before the old document's posted refresh runs.
	oldView := state.View()
	h.Compose("ab", 2)
	oldSource.Set(oldSource.Peek() + " and hit three")
	page.Set("second")
	h.SettleFrames(2)
	if !oldView.Element.Valid() || state.View() == oldView {
		t.Fatal("expected the old view to be exiting while its replacement is live")
	}
	if !h.HasText("No matches · Case-sensitive") || state.FindCount() != 0 || state.FindQuery() != "hit" || !h.Focused("Find text") {
		t.Fatalf("replacement kept old hits or lost the query: %v, query %q", h.Texts(), state.FindQuery())
	}
	pauseFirst.Set(true)
	oldSource.Set("late hit")
	newSource.Set("hit four and hit five")
	h.SettleFrames(2)
	if !state.FindOpen() || !h.HasText("1/2") {
		t.Fatalf("new document failed to index: %v", h.Texts())
	}
	h.Advance(time.Second)
	if oldView.Element.Valid() || !state.FindOpen() || state.FindCount() != 2 {
		t.Fatalf("old exit cleanup disturbed the new reader: open=%v, count=%d", state.FindOpen(), state.FindCount())
	}
	h.Key(0, ui.KeyEnter)
	if !h.HasText("2/2") {
		t.Fatalf("navigation failed after remount: %v", h.Texts())
	}
	newSource.Set("hit six and hit seven")
	h.SettleFrames(2)
	if !h.HasText("1/2") {
		t.Fatalf("source replacement kept the old ordinal: %v", h.Texts())
	}
}

func TestFindScopesAndLongParagraph(t *testing.T) {
	var a, b markdownui.State
	source := "开头 " + strings.Repeat("阅读文字 ", 500) + "压缩 结束"
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			markdownui.Reader(&a, source, markdownui.MarkdownReaderOptions{Find: true, Height: 120}).Key("a")
			markdownui.Reader(&b, "另一个阅读器", markdownui.MarkdownReaderOptions{Find: true, Height: 100}).Key("b")
		})
	}, testkit.WithSize(420, 440))
	h.SetLocale("zh-Hans")
	h.Frame()

	r := h.MustFind("另一个阅读器")
	h.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + 10})
	h.Key(ui.Cmd, ui.KeyF)
	if !h.Focused("查找内容") {
		t.Fatal("scoped shortcut did not focus query")
	}
	h.Type("另一个")
	h.Frame()
	if !h.HasText("1/1") || ui.Untrack(a.Scroll().Y) != 0 {
		t.Fatalf("second reader command leaked: texts=%v scrollA=%g", h.Texts(), ui.Untrack(a.Scroll().Y))
	}
	h.Key(0, ui.KeyEscape)

	r = h.MustFind(source)
	h.ClickAt(ui.Point{X: r.X + 10, Y: r.Y + 10})
	h.Key(ui.Cmd, ui.KeyF)
	h.Type("压缩")
	h.Frame()
	h.Frame()
	if !h.HasText("1/1") || ui.Untrack(a.Scroll().Y) < 100 {
		t.Fatalf("long paragraph fragment was not revealed: texts=%v scrollY=%g", h.Texts(), ui.Untrack(a.Scroll().Y))
	}
	before := ui.Untrack(a.Scroll().Y)
	h.Key(0, ui.KeyEscape)
	if after := ui.Untrack(a.Scroll().Y); after != before {
		t.Fatalf("closing find lost the reading position: %g -> %g", before, after)
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if !strings.Contains(h.Clipboard(), "压缩 结束") {
		t.Fatalf("find broke native copy: %q", h.Clipboard())
	}
}

func TestFindVisibleSyntaxUnicodeAndTables(t *testing.T) {
	var state markdownui.State
	source := "压**缩** [压缩](https://hidden.test/压缩)\n\n| 词 |\n| --- |\n| 压缩 |\n\n软\n换行与甲&amp;乙、🙂组合。\\*可见星号。Ab ab\n\n```text\n压缩\n```\n\n<!-- secret -->\n"
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{Find: true, Height: 250})
	}, testkit.WithSize(480, 420))
	h.SetLocale("zh-Hans")
	h.Frame()

	h.MustClick("文内查找")
	for _, q := range []struct{ text, status string }{
		{"压缩", "1/4"},
		{"软换行", "1/1"},
		{"甲&乙", "1/1"},
		{"🙂组合", "1/1"},
		{"*", "1/1"},
		{"ab", "1/1"},
		{"AB", "无匹配 · 区分大小写"},
		{"Ab", "1/1"},
		{"hidden.test", "无匹配 · 区分大小写"},
		{"secret", "无匹配 · 区分大小写"},
		{"", "0/0"},
	} {
		h.Key(ui.Cmd, ui.KeyA)
		if q.text == "" {
			h.Key(0, ui.KeyBackspace)
		} else {
			h.Type(q.text)
		}
		h.Frame()
		if !h.HasText(q.status) {
			t.Fatalf("query %q: want %s; %v", q.text, q.status, h.Texts())
		}
	}
}

func TestFindEscapeAndHiddenLifecycle(t *testing.T) {
	var state markdownui.State
	openSig := ui.NewSignal(true)
	pausedSig := ui.NewSignal(false)

	h := testkit.New(t, func() {
		surface.Dialog(openSig, surface.DialogOptions{Title: prop.Str("阅读资料")}, func() {
			markdownui.Reader(&state, "阅读压缩指南。", markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 120,
				Paused: pausedSig.Get,
			})
		}, nil, nil)
	}, testkit.WithSize(500, 400))
	h.SetLocale("zh-Hans")
	h.Frame()

	h.MustClick("文内查找")
	h.Type("压缩")
	h.Frame()
	h.Key(0, ui.KeyEscape)
	if !openSig.Peek() || h.HasText("1/1") {
		t.Fatal("Escape closed parent dialog or retained find")
	}

	h.Key(ui.Cmd, ui.KeyF)
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("压缩")
	h.Frame()
	pausedSig.Set(true)
	h.Frame()
	if h.HasText("1/1") {
		t.Fatal("paused reader retained find")
	}

	pausedSig.Set(false)
	h.Frame()
	h.Key(ui.Cmd, ui.KeyF)
	h.Frame()
	if !h.Focused("查找内容") {
		t.Fatal("resume lost scoped query focus")
	}

	h.SetWindowHidden(true)
	h.SetWindowHidden(false)
	h.Frame()
	if h.HasText("1/1") {
		t.Fatal("hidden window retained search decorations")
	}
}

func TestFindPreservesContinuousSelection(t *testing.T) {
	var state markdownui.State
	source := "# 阅读标题\n\n正文压缩内容。\n\n```go\nconst keep = true\n```\n"
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{Find: true, Height: 250})
	}, testkit.WithSize(500, 420))
	h.SetLocale("zh-Hans")
	h.Frame()

	h.MustClick("正文压缩内容。")
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	before := h.Clipboard()
	if !strings.Contains(before, "阅读标题") || !strings.Contains(before, "const keep") {
		t.Fatalf("precondition: continuous selection missing: %q", before)
	}
	h.MustClick("文内查找")
	h.Type("压缩")
	h.Frame()
	h.Key(0, ui.KeyEscape)
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != before {
		t.Fatalf("find cleared the original continuous selection: got %q want %q", h.Clipboard(), before)
	}
	h.Key(ui.Cmd, ui.KeyA)
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != before {
		t.Fatalf("focus return isolated a paragraph from native selection: got %q want %q", h.Clipboard(), before)
	}
}

func TestFindAfterCompletedStreamFinishesReveal(t *testing.T) {
	for _, code := range []bool{false, true} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			source := "压缩 " + strings.Repeat("阅读文字 ", 40) + "压缩"
			if code {
				source = "阅读说明。\n\n```text\n" + source + "\n```"
			}
			var state markdownui.State
			state.Native.Reveal = &nativemd.Reveal{Unit: nativemd.ByCharacter, CatchUp: time.Second, Fade: -1}
			streamingSig := ui.NewSignal(true)

			h := testkit.New(t, func() {
				markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{
					Find:      true,
					Streaming: streamingSig.Get,
					Height:    180,
				})
			}, testkit.WithSize(440, 340))
			h.SetLocale("zh-Hans")
			h.Advance(100 * time.Millisecond)
			streamingSig.Set(false)
			h.Frame()
			if ui.Untrack(state.Revealed) {
				t.Fatal("precondition: stream already revealed")
			}

			h.MustClick("文内查找")
			h.Type("压缩")
			h.Frame()

			for range 100 {
				if ui.Untrack(state.Revealed) {
					break
				}
				h.Advance(100 * time.Millisecond)
			}
			if !ui.Untrack(state.Revealed) {
				t.Fatal("reveal never completed")
			}
			h.Frame()
			if !h.HasText("1/2") {
				t.Fatalf("completed reveal kept partial results: %v", h.Texts())
			}
		})
	}
}

func TestFindCurrentSurvivesBlockRemoval(t *testing.T) {
	var state markdownui.State
	omitCode := false
	state.Native.Block = func(d *parser.Document, i int) bool {
		if omitCode && d.Block(i).Kind == parser.CodeBlock {
			ui.Text("已折叠")
			return true
		}
		return false
	}

	h := testkit.New(t, func() {
		markdownui.Reader(&state, "正文压缩。\n\n```text\n代码压缩\n```", markdownui.MarkdownReaderOptions{
			Find:   true,
			Height: 180,
		})
	}, testkit.WithSize(440, 340))
	h.SetLocale("zh-Hans")
	h.Frame()

	h.MustClick("文内查找")
	h.Type("压缩")
	h.Frame()
	h.Key(0, ui.KeyEnter)
	if !h.HasText("2/2") {
		t.Fatalf("precondition: second hit not selected: %v", h.Texts())
	}

	omitCode = true
	state.Refresh()
	h.Frame()
	h.Frame()
	if !h.HasText("1/1") {
		t.Fatalf("removed block left invalid current: %v", h.Texts())
	}
	h.Key(0, ui.KeyEscape)
	h.Frame()
	if ui.Untrack(state.FindOpen) {
		t.Fatal("Escape did not close find after block removal")
	}
}

func TestFindMatchColorsDistinctAndLegible(t *testing.T) {
	cases := []struct {
		name string
		mode theme.AppearanceMode
	}{
		{name: "light", mode: theme.AppearanceLight},
		{name: "dark", mode: theme.AppearanceDark},
		{name: "black", mode: theme.AppearanceBlack},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode})
			var state markdownui.State
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(app.Theme.Background)).Children(func() {
					markdownui.Reader(&state, "Alpha match beta match gamma.", markdownui.MarkdownReaderOptions{
						Find:   true,
						Height: 160,
					})
				})
			}, testkit.WithMode(tc.mode), testkit.WithSize(440, 240))
			h.SetLocale("zh-Hans")
			h.Frame()

			h.MustClick("文内查找")
			h.Type("match")
			h.Frame()
			if ui.Untrack(state.FindCount) != 2 {
				t.Fatalf("expected 2 hits, got %d", ui.Untrack(state.FindCount))
			}
			other, active := untrack2(state.FindColors)
			if !other.IsSet() || !active.IsSet() {
				t.Fatalf("expected non-zero find colors, got match=%v current=%v", other, active)
			}
			if other == active {
				t.Fatalf("expected distinct current and non-current match colors, both %v", active)
			}
			tok := app.Tokens()
			for label, fill := range map[string]s.Color{"other": other, "current": active} {
				bg := theme.Composite(fill, tok.Surface.Base)
				if ratio := theme.ContrastRatio(tok.Text.Primary, bg); ratio < theme.ContrastNormalText {
					t.Errorf("%s match background contrast %.2f < %.2f", label, ratio, theme.ContrastNormalText)
				}
			}

			proseRect := h.MustFind("Alpha match beta match gamma.")
			before := testkit.CloneRGBA(h.Image())
			h.Key(0, ui.KeyEnter)
			h.Frame()
			after := h.Image()
			if before.Bounds() != after.Bounds() {
				t.Fatal("rendered image bounds changed")
			}
			diffPixels := countDiffPixels(before, after, proseRect)
			if diffPixels == 0 {
				t.Fatal("advancing active find match did not visibly change highlight inside prose region")
			}
		})
	}
}

func TestFindBlackModeNonCurrentMatchVisibleAndSwitches(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	var state markdownui.State
	const (
		line1 = "First line match here."
		line2 = "Second line match here."
	)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(app.Theme.Background)).Children(func() {
			markdownui.Reader(&state, line1+"\n\n"+line2, markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 180,
			})
		})
	}, testkit.WithMode(theme.AppearanceBlack), testkit.WithSize(440, 260))
	h.SetLocale("zh-Hans")
	h.Frame()
	h.MustClick("文内查找")
	h.Frame()

	p1 := h.MustFind(line1)
	p2 := h.MustFind(line2)
	unsearched := testkit.CloneRGBA(h.Image())

	h.Type("match")
	h.Frame()
	if ui.Untrack(state.FindCount) != 2 || ui.Untrack(state.FindCurrent) != 1 {
		t.Fatalf("expected 2 hits with hit 1 active, got %d/%d", ui.Untrack(state.FindCurrent), ui.Untrack(state.FindCount))
	}
	matchCol, _ := untrack2(state.FindColors)
	if want := tok.InlineWash(tok.Accent.Blue); matchCol != want {
		t.Fatalf("OLED MatchColor = %v, want InlineWash(Accent.Blue) %v", matchCol, want)
	}
	hit1Img := testkit.CloneRGBA(h.Image())

	canvas := color.RGBA{R: tok.Surface.Base.R, G: tok.Surface.Base.G, B: tok.Surface.Base.B, A: 255}
	countHighlightedCanvas := func(base, curr *image.RGBA, rect ui.Rect) int {
		n := 0
		for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
			for x := int(rect.X); x < int(rect.X+rect.W); x++ {
				if base.RGBAAt(x, y) == canvas && curr.RGBAAt(x, y) != canvas {
					n++
				}
			}
		}
		return n
	}
	diffRect := func(a, b *image.RGBA, rect ui.Rect) int {
		n := 0
		for y := int(rect.Y); y < int(rect.Y+rect.H); y++ {
			for x := int(rect.X); x < int(rect.X+rect.W); x++ {
				if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
					n++
				}
			}
		}
		return n
	}

	if got := countHighlightedCanvas(unsearched, hit1Img, p2); got == 0 {
		t.Fatal("OLED non-current second match painted no visible background difference against pure black canvas")
	}

	h.Key(0, ui.KeyEnter)
	h.Frame()
	hit2Img := testkit.CloneRGBA(h.Image())
	if diffRect(hit1Img, hit2Img, p1) == 0 || diffRect(hit1Img, hit2Img, p2) == 0 {
		t.Fatalf("switching active hit did not repaint both paragraphs: p1=%d p2=%d",
			diffRect(hit1Img, hit2Img, p1), diffRect(hit1Img, hit2Img, p2))
	}
}

func TestFindSameQueryAfterClearingRevealsAgain(t *testing.T) {
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&state, strings.Repeat("Paragraph.\n\n", 40)+"hit", markdownui.MarkdownReaderOptions{Height: 160, Find: true})
	}, testkit.WithSize(480, 320))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Find in document")
	for attempt := range 2 {
		h.Type("hit")
		h.SettleFrames(2)
		if state.FindCount() != 1 || state.Scroll().Y() < 100 {
			t.Fatalf("search %d: count=%d, scroll=%g", attempt+1, state.FindCount(), state.Scroll().Y())
		}
		state.Scroll().ScrollTo(0, 0)
		h.SettleFrames(3)
		if state.Scroll().Y() != 0 {
			t.Fatal("idle search overrode a manual scroll")
		}
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(2)
		if state.Scroll().Y() < 100 {
			t.Fatal("single match not revealed")
		}
		h.Key(ui.Cmd, ui.KeyA)
		h.Key(0, ui.KeyBackspace)
		if state.FindCount() != 0 {
			t.Fatal("cleared search kept matches")
		}
	}
}

func TestFindNavigationDuringSourceReplacement(t *testing.T) {
	var state markdownui.State
	doc := ui.NewSignal("~~~text\nhit hit\n~~~")
	var ordinals []int
	h := testkit.New(t, func() {
		markdownui.Reader(&state, doc, markdownui.MarkdownReaderOptions{Find: true, Height: 180})
		ui.Watch(state.FindCurrent, func(current, _ int) { ordinals = append(ordinals, current) })
	}, testkit.WithSize(480, 320))
	h.SetLocale("en")
	h.Frame()
	h.MustClick("Find in document")
	h.Type("hit")
	h.SettleFrames(2)
	if state.FindCount() != 2 {
		t.Fatal("expected two initial matches")
	}
	ordinals = nil
	// Navigate before the posted refresh of this equal-length edit.
	doc.Set("~~~text\nhit new\n~~~")
	h.Key(0, ui.KeyEnter)
	if state.FindCount() != 1 || state.FindCurrent() != 1 {
		t.Fatalf("result after edit: %v", h.Texts())
	}
	for _, n := range ordinals {
		if n > 1 {
			t.Fatalf("navigation published a removed hit: %v", ordinals)
		}
	}
	doc.Set("~~~text\nhit new hit\n~~~")
	h.SettleFrames(2)
	h.Key(ui.Shift, ui.KeyEnter)
	if state.FindCount() != 2 || state.FindCurrent() != 2 {
		t.Fatalf("previous after edit: %v", h.Texts())
	}
}

func TestFindInlineCodeParagraphHighlightAlignment(t *testing.T) {
	const src = "Alpha`code`target"
	measureHighlightStart := func(margin float32) (hlLeft int, paraW float32) {
		t.Helper()
		var st markdownui.State
		th := nativemd.Theme{InlineCodeMargin: margin}
		h := testkit.New(t, func() {
			markdownui.Reader(&st, src, markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 160,
				Theme:  &th,
			})
		}, testkit.WithSize(460, 220))
		defer h.Close()
		h.SetLocale("en")
		h.Frame()

		st.SetFindOpen(true)
		h.Frame()
		prose := h.MustFind("Alphacodetarget")
		before := testkit.CloneRGBA(h.Image())

		st.SetFindQuery("target")
		h.Frame()
		if ui.Untrack(st.FindCount) != 1 || ui.Untrack(st.FindCurrent) != 1 {
			t.Fatalf("margin=%g: expected 1 active match, got %d/%d", margin, ui.Untrack(st.FindCurrent), ui.Untrack(st.FindCount))
		}
		after := h.Image()
		minX := -1
		for y := int(prose.Y); y < int(prose.Y+prose.H); y++ {
			for x := int(prose.X); x < int(prose.X+prose.W); x++ {
				if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
					if minX < 0 || x < minX {
						minX = x
					}
				}
			}
		}
		if minX < 0 {
			t.Fatalf("margin=%g: find highlight painted no pixels inside %+v", margin, prose)
		}
		// Measure shrink-wrapped native paragraph width using the exact Reader typography.
		nt := testkit.New(t, func() {
			opts := markdownui.ReadingMarkdown()
			nth := *opts.Theme
			nth.InlineCodeMargin = margin
			opts.Theme = &nth
			ui.Row().Children(func() {
				nativemd.View(src, &opts)
			})
		}, testkit.WithSize(460, 120))
		defer nt.Close()
		nt.Frame()
		return minX - int(prose.X), nt.MustFind("Alphacodetarget").W
	}

	leftOff, wOff := measureHighlightStart(-1)
	leftDef, wDef := measureHighlightStart(0)
	leftWide, wWide := measureHighlightStart(0.5)

	// InlineCodeMargin expands the native rendered paragraph around `code`;
	// the painted find highlight for "target" after `code` must shift right
	// by the exact same horizontal delta (default 0.125em and custom 0.5em).
	defNative := wDef - wOff
	wideNative := wWide - wOff
	if defNative <= 2 || wideNative <= defNative {
		t.Fatalf("expected inline-code margins to widen rendered paragraph: wOff=%.2f wDef=%.2f wWide=%.2f", wOff, wDef, wWide)
	}
	if defHL := float32(leftDef - leftOff); math.Abs(float64(defHL-defNative)) > 1.5 {
		t.Fatalf("default inline-code find highlight shifted by %.1fpx, rendered paragraph shifted by %.1fpx (leftOff=%d leftDef=%d)",
			defHL, defNative, leftOff, leftDef)
	}
	if wideHL := float32(leftWide - leftOff); math.Abs(float64(wideHL-wideNative)) > 1.5 {
		t.Fatalf("wide inline-code find highlight shifted by %.1fpx, rendered paragraph shifted by %.1fpx (leftOff=%d leftWide=%d)",
			wideHL, wideNative, leftOff, leftWide)
	}
}

func TestFindPartialThemeHeadingInlineHTMLAndFootnoteAlignment(t *testing.T) {
	measureHighlightLeft := func(t *testing.T, src, query, blockText string, th *nativemd.Theme) (int, int) {
		t.Helper()
		var st markdownui.State
		h := testkit.New(t, func() {
			markdownui.Reader(&st, src, markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 180,
				Theme:  th,
			})
		}, testkit.WithSize(520, 240))
		defer h.Close()
		h.SetLocale("en")
		h.Frame()

		st.SetFindOpen(true)
		h.Frame()
		block := h.MustFind(blockText)
		before := testkit.CloneRGBA(h.Image())

		st.SetFindQuery(query)
		h.Frame()
		count := ui.Untrack(st.FindCount)
		if count == 0 {
			return -1, 0
		}
		after := h.Image()
		minX := -1
		for y := int(block.Y); y < int(block.Y+block.H); y++ {
			for x := int(block.X); x < int(block.X+block.W); x++ {
				if before.RGBAAt(x, y) != after.RGBAAt(x, y) {
					if minX < 0 || x < minX {
						minX = x
					}
				}
			}
		}
		if minX < 0 {
			t.Fatalf("query %q painted no highlight pixels inside %+v", query, block)
		}
		return minX - int(block.X), count
	}

	t.Run("partial_theme_heading", func(t *testing.T) {
		const src = "# 前文`x`目标"
		partial := nativemd.Theme{InlineCodeMargin: 0.25}
		explicit := nativemd.Theme{InlineCodeMargin: 0.25}
		explicit.Headings[0] = nativemd.HeadingStyle{Size: 1.6, Weight: 700}
		bodySized := nativemd.Theme{InlineCodeMargin: 0.25}
		bodySized.Headings[0] = nativemd.HeadingStyle{Size: 1.0, Weight: 600}

		leftPartial, cntP := measureHighlightLeft(t, src, "目标", "前文x目标", &partial)
		leftExplicit, cntE := measureHighlightLeft(t, src, "目标", "前文x目标", &explicit)
		leftBody, _ := measureHighlightLeft(t, src, "目标", "前文x目标", &bodySized)
		if cntP != 1 || cntE != 1 {
			t.Fatalf("unexpected match counts: partial=%d explicit=%d", cntP, cntE)
		}
		if math.Abs(float64(leftPartial-leftExplicit)) > 1.5 {
			t.Fatalf("partial-theme H1 highlight left=%dpx, want explicit default H1 left=%dpx", leftPartial, leftExplicit)
		}
		if leftPartial <= leftBody+8 {
			t.Fatalf("partial-theme H1 highlight left=%dpx fell back toward body-sized left=%dpx", leftPartial, leftBody)
		}
	})

	t.Run("inline_html_code_and_kbd", func(t *testing.T) {
		const src = "甲<code>x</code>乙 和 <kbd>y</kbd>目标"
		off := nativemd.Theme{InlineCodeMargin: -1}
		wide := nativemd.Theme{InlineCodeMargin: 0.5}
		leftOff, cntOff := measureHighlightLeft(t, src, "乙", "甲x乙 和 y目标", &off)
		leftWide, cntWide := measureHighlightLeft(t, src, "乙", "甲x乙 和 y目标", &wide)
		if cntOff != 1 || cntWide != 1 {
			t.Fatalf("unexpected HTML code match counts: off=%d wide=%d", cntOff, cntWide)
		}
		if leftWide-leftOff <= 4 {
			t.Fatalf("inline <code> margin did not shift highlight of 乙 right: off=%dpx wide=%dpx", leftOff, leftWide)
		}
		if _, cntTag := measureHighlightLeft(t, src, "kbd", "甲x乙 和 y目标", &wide); cntTag != 0 {
			t.Fatalf("inline <kbd> tag leaked into visible find text: count=%d", cntTag)
		}
	})

	t.Run("footnote_numbering", func(t *testing.T) {
		const src = "前文[^longname]目标\n\n[^longname]: 说明\n"
		if _, cntNum := measureHighlightLeft(t, src, "[1]", "前文[1]目标", nil); cntNum != 1 {
			t.Fatalf("expected numbered footnote [1] match, got %d", cntNum)
		}
		if _, cntRaw := measureHighlightLeft(t, src, "longname", "前文[1]目标", nil); cntRaw != 0 {
			t.Fatalf("expected raw footnote label not to match visible text, got %d", cntRaw)
		}
		leftNote, cntTarget := measureHighlightLeft(t, src, "目标", "前文[1]目标", nil)
		leftShort, _ := measureHighlightLeft(t, "前文[^1]目标\n\n[^1]: 说明\n", "目标", "前文[1]目标", nil)
		if cntTarget != 1 || math.Abs(float64(leftNote-leftShort)) > 1.5 {
			t.Fatalf("footnote target highlight misaligned: longname=%dpx short=%dpx count=%d", leftNote, leftShort, cntTarget)
		}
	})
}

func TestFindManyCodeBlocksAccurateLineNumbersAndMatches(t *testing.T) {
	const numBlocks = 60
	buildDoc := func(prefixLines int, editedTail string) string {
		var b strings.Builder
		for i := range prefixLines {
			fmt.Fprintf(&b, "Intro line %d with plain prose.\n\n", i)
		}
		for i := range numBlocks {
			fmt.Fprintf(&b, "Section %02d intro paragraph.\n\n```go\nfunc block%02d() {\n\t_ = \"shared_code_needle\"\n\t_ = \"unique_needle_%02d\"\n}\n```\n\n", i, i, i)
		}
		b.WriteString(editedTail)
		return b.String()
	}

	srcSig := ui.NewSignal(buildDoc(0, "Tail baseline paragraph.\n"))
	var st markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&st, srcSig.Get, markdownui.MarkdownReaderOptions{
			Find:   true,
			Height: 240,
		})
	}, testkit.WithSize(560, 320))
	defer h.Close()
	h.SetLocale("en")
	h.Frame()
	h.Frame()

	st.SetFindOpen(true)
	st.SetFindQuery("shared_code_needle")
	h.Frame()
	h.Frame()

	if got := ui.Untrack(st.FindCount); got != numBlocks {
		t.Fatalf("FindCount(shared_code_needle) = %d, want %d", got, numBlocks)
	}

	// Jump to the final code block via unique needle; accurate sourceLine mapping
	// must resolve codeBodies[sourceLine] and scroll the viewport well past y=0.
	st.SetFindQuery("unique_needle_59")
	h.Frame()
	h.Frame()
	if got := ui.Untrack(st.FindCount); got != 1 {
		t.Fatalf("FindCount(unique_needle_59) = %d, want 1", got)
	}
	scrollY1 := ui.Untrack(st.Scroll().Y)
	if scrollY1 <= 200 {
		t.Fatalf("expected find to scroll down to final code block, got scrollY=%.1f", scrollY1)
	}

	// Prepend lines before all code blocks (shifting every code block's sourceLine)
	// and edit the tail paragraph; find must keep accurate line lookup and reflect both updates.
	srcSig.Set(buildDoc(12, "Tail updated_tail_token paragraph.\n"))
	h.Frame()
	h.Frame()

	st.SetFindQuery("shared_code_needle")
	h.Frame()
	h.Frame()
	if got := ui.Untrack(st.FindCount); got != numBlocks {
		t.Fatalf("after prepend FindCount(shared_code_needle) = %d, want %d", got, numBlocks)
	}

	st.SetFindQuery("unique_needle_59")
	h.Frame()
	h.Frame()
	if got := ui.Untrack(st.FindCount); got != 1 {
		t.Fatalf("after prepend FindCount(unique_needle_59) = %d, want 1", got)
	}
	scrollY2 := ui.Untrack(st.Scroll().Y)
	if scrollY2 <= scrollY1 {
		t.Fatalf("expected shifted final code block scrollY > %.1f, got %.1f", scrollY1, scrollY2)
	}

	st.SetFindQuery("updated_tail_token")
	h.Frame()
	h.Frame()
	if got := ui.Untrack(st.FindCount); got != 1 {
		t.Fatalf("FindCount(updated_tail_token) = %d, want 1", got)
	}
}

func TestFindSameLengthEditsAccuracyAndBoundedMemory(t *testing.T) {
	t.Run("same_length_html_and_code_accuracy", func(t *testing.T) {
		const numEditable = 8
		buildDoc := func(htmlVisible []bool, codeEdited []bool) string {
			var b strings.Builder
			for i := range numEditable {
				if htmlVisible[i] {
					// Exact same byte length (24 bytes) as the HTML comment form below.
					fmt.Fprintf(&b, "<p>__html_tok_%02d_vis</p>\n\n", i)
				} else {
					fmt.Fprintf(&b, "<!-- html_tok_%02d_hid -->\n\n", i)
				}
				if codeEdited[i] {
					fmt.Fprintf(&b, "```go\nvar c%02d = \"code_hit_%02d\"\n```\n\n", i, i)
				} else {
					fmt.Fprintf(&b, "```go\nvar c%02d = \"code_old_%02d\"\n```\n\n", i, i)
				}
			}
			return b.String()
		}

		htmlVis := make([]bool, numEditable)
		codeEd := make([]bool, numEditable)
		srcSig := ui.NewSignal(buildDoc(htmlVis, codeEd))

		var st markdownui.State
		h := testkit.New(t, func() {
			markdownui.Reader(&st, srcSig.Get, markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 220,
			})
		}, testkit.WithSize(520, 300))
		defer h.Close()
		h.SetLocale("en")
		h.Frame()
		h.Frame()

		st.SetFindOpen(true)
		st.SetFindQuery("code_hit_")
		h.Frame()
		if got := ui.Untrack(st.FindCount); got != 0 {
			t.Fatalf("initial FindCount(code_hit_) = %d, want 0", got)
		}

		for i := range numEditable {
			htmlVis[i] = true
			codeEd[i] = true
			srcSig.Set(buildDoc(htmlVis, codeEd))
			h.Frame()

			st.SetFindQuery(fmt.Sprintf("html_tok_%02d_vis", i))
			h.Frame()
			if got := ui.Untrack(st.FindCount); got != 1 {
				t.Fatalf("step %d: edited HTML block not found (count=%d)", i, got)
			}
			st.SetFindQuery(fmt.Sprintf("code_hit_%02d", i))
			h.Frame()
			if got := ui.Untrack(st.FindCount); got != 1 {
				t.Fatalf("step %d: edited code block not found (count=%d)", i, got)
			}
			st.SetFindQuery(fmt.Sprintf("code_old_%02d", i))
			h.Frame()
			if got := ui.Untrack(st.FindCount); got != 0 {
				t.Fatalf("step %d: stale code token still matched (count=%d)", i, got)
			}
		}

		st.SetFindQuery("code_hit_")
		h.Frame()
		if got := ui.Untrack(st.FindCount); got != numEditable {
			t.Fatalf("final FindCount(code_hit_) = %d, want %d", got, numEditable)
		}
	})

	t.Run("cached_srcSlice_does_not_pin_old_documents", func(t *testing.T) {
		const (
			numEditable = 24
			padBytes    = 512 * 1024
		)
		// Link reference definitions belong to the full document source without
		// creating layout or find entries, isolating e.srcSlice retention across
		// repeated same-length edits to different HTML blocks.
		padBlock := "[unused-pad-ref]: https://example.test/" + strings.Repeat("p", padBytes)

		buildDoc := func(htmlVisible []bool) string {
			var b strings.Builder
			b.Grow(padBytes + 1024)
			for i := range numEditable {
				if htmlVisible[i] {
					fmt.Fprintf(&b, "<p>__html_tok_%02d_vis</p>\n\n", i)
				} else {
					fmt.Fprintf(&b, "<!-- html_tok_%02d_hid -->\n\n", i)
				}
			}
			b.WriteString(padBlock)
			b.WriteByte('\n')
			return b.String()
		}

		htmlVis := make([]bool, numEditable)
		srcSig := ui.NewSignal(buildDoc(htmlVis))

		var st markdownui.State
		h := testkit.New(t, func() {
			markdownui.Reader(&st, srcSig.Get, markdownui.MarkdownReaderOptions{
				Find:   true,
				Height: 220,
			})
		}, testkit.WithSize(520, 300))
		defer h.Close()
		h.SetLocale("en")
		h.Frame()
		h.Frame()

		st.SetFindOpen(true)
		st.SetFindQuery("html_tok_")
		h.Frame()
		if got := ui.Untrack(st.FindCount); got != 0 {
			t.Fatalf("initial hidden comments matched (count=%d)", got)
		}

		runtime.GC()
		runtime.GC()
		var before runtime.MemStats
		runtime.ReadMemStats(&before)

		for i := range numEditable {
			htmlVis[i] = true
			srcSig.Set(buildDoc(htmlVis))
			h.Frame()
			if got := ui.Untrack(st.FindCount); got != i+1 {
				t.Fatalf("step %d: FindCount(html_tok_) = %d, want %d", i, got, i+1)
			}
		}

		runtime.GC()
		runtime.GC()
		var after runtime.MemStats
		runtime.ReadMemStats(&after)

		var growth int64
		if after.HeapAlloc > before.HeapAlloc {
			growth = int64(after.HeapAlloc - before.HeapAlloc)
		}
		// Pinning all 24 copies of the ~512 KiB document would retain >12 MiB.
		const maxAllowedGrowth = 4 * 1024 * 1024
		if growth > maxAllowedGrowth {
			t.Fatalf("cached find slices retained excessive heap across %d edits: growth=%d bytes (before=%d after=%d, limit=%d)",
				numEditable, growth, before.HeapAlloc, after.HeapAlloc, maxAllowedGrowth)
		}
	})
}
