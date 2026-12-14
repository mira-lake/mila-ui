package markdown_test

import (
	"fmt"
	"image"
	"image/color"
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
	if !markdownui.FindAvailable() {
		t.Fatal("expected FindAvailable() == true")
	}
	sourceSig := ui.NewSignal("# 压缩\n\n压**缩** [压缩](https://example.test/hidden)\n\n" +
		strings.Repeat("阅读内容。\n\n", 40) + "末尾压缩\n\n```go\n// 压缩\n```\n")
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&state, sourceSig, markdownui.MarkdownReaderOptions{Find: true, Height: 220})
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
		if !h.HasText("0/0") {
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
	if _, ok := h.Find("0/0"); !ok {
		t.Fatalf("link destination counted as visible text: %v", h.Texts())
	}

	h.Key(0, ui.KeyEscape)
	h.Frame()
	if _, ok := h.Find("0/0"); ok {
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
				opts.PausedFunc = pauseFirst.Get
			}
			markdownui.MarkdownReader(&state, source, opts).Style(ui.Animate(exit), s.Exit(s.Opacity(0)))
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
	if !h.HasText("0/0") || state.FindQuery() != "hit" || !h.Focused("Find text") {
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
			markdownui.MarkdownReader(&a, source, markdownui.MarkdownReaderOptions{Find: true, Height: 120}).Key("a")
			markdownui.MarkdownReader(&b, "另一个阅读器", markdownui.MarkdownReaderOptions{Find: true, Height: 100}).Key("b")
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
	h.Key(0, ui.KeyEscape)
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
		markdownui.MarkdownReader(&state, source, markdownui.MarkdownReaderOptions{Find: true, Height: 250})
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
		{"hidden.test", "0/0"},
		{"secret", "0/0"},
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
			markdownui.MarkdownReader(&state, "阅读压缩指南。", markdownui.MarkdownReaderOptions{
				Find:       true,
				Height:     120,
				PausedFunc: pausedSig.Get,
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
		markdownui.MarkdownReader(&state, source, markdownui.MarkdownReaderOptions{Find: true, Height: 250})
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
				markdownui.MarkdownReader(&state, source, markdownui.MarkdownReaderOptions{
					Find:          true,
					StreamingFunc: streamingSig.Get,
					Height:        180,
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
		markdownui.MarkdownReader(&state, "正文压缩。\n\n```text\n代码压缩\n```", markdownui.MarkdownReaderOptions{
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
					markdownui.MarkdownReader(&state, "Alpha match beta match gamma.", markdownui.MarkdownReaderOptions{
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
			before := cloneImage(h.Image())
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
			markdownui.MarkdownReader(&state, line1+"\n\n"+line2, markdownui.MarkdownReaderOptions{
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
	unsearched := cloneImage(h.Image())

	h.Type("match")
	h.Frame()
	if ui.Untrack(state.FindCount) != 2 || ui.Untrack(state.FindCurrent) != 1 {
		t.Fatalf("expected 2 hits with hit 1 active, got %d/%d", ui.Untrack(state.FindCurrent), ui.Untrack(state.FindCount))
	}
	matchCol, _ := untrack2(state.FindColors)
	if matchCol != tok.Accent.Blue.SurfacePressed {
		t.Fatalf("OLED MatchColor = %v, want Accent.Blue.SurfacePressed %v", matchCol, tok.Accent.Blue.SurfacePressed)
	}
	hit1Img := cloneImage(h.Image())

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
	hit2Img := cloneImage(h.Image())
	if diffRect(hit1Img, hit2Img, p1) == 0 || diffRect(hit1Img, hit2Img, p2) == 0 {
		t.Fatalf("switching active hit did not repaint both paragraphs: p1=%d p2=%d",
			diffRect(hit1Img, hit2Img, p1), diffRect(hit1Img, hit2Img, p2))
	}
}

func cloneImage(src *image.RGBA) *image.RGBA {
	cp := image.NewRGBA(src.Rect)
	copy(cp.Pix, src.Pix)
	return cp
}

func TestFindSameQueryAfterClearingRevealsAgain(t *testing.T) {
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&state, strings.Repeat("Paragraph.\n\n", 40)+"hit", markdownui.MarkdownReaderOptions{Height: 160, Find: true})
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
		markdownui.MarkdownReader(&state, doc, markdownui.MarkdownReaderOptions{Find: true, Height: 180})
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
