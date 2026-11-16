package markdown_test

import (
	"github.com/egoist/mygo/ui"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/surface"
	"strings"
	"testing"
	"time"
)

func TestFindDocumentNavigationAndReplacement(t *testing.T) {
	if !markdownui.FindAvailable() {
		t.Skip("native find requires enhanced SDK")
	}
	source := "# 压缩\n\n压**缩** [压缩](https://example.test/hidden)\n\n" + strings.Repeat("阅读内容。\n\n", 40) + "末尾压缩\n\n```go\n// 压缩\n```\n"
	var state markdownui.MarkdownState
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Find: true, Height: 220})
	}, 500, 400)
	if err := tt.Click("文内查找"); err != nil {
		t.Fatal(err)
	}
	tt.Type("压缩")
	tt.Frame()
	if _, ok := tt.Find("1/5"); !ok {
		t.Fatal("visible word matching lost formatting/link/code", tt.Texts())
	}
	tt.Compose("su", 2)
	tt.Key(0, ui.KeyEnter)
	if tt.HasText("2/5") {
		t.Fatal("composition confirmation navigated")
	}
	tt.Compose("", 0)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("压缩")
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if _, ok := tt.Find("2/5"); !ok {
		t.Fatal("Enter did not advance")
	}
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if _, ok := tt.Find("5/5"); !ok {
		t.Fatal("previous did not wrap")
	}
	if state.Scroll.Y <= 0 {
		t.Fatal("last match was not revealed")
	}
	tt.SetSize(360, 360)
	tt.SetDark(true)
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	if !tt.HasText("5/5") {
		t.Fatal("relayout changed results")
	}
	tt.Scroll(150, 250, 0, -80)
	before := state.Scroll.Y
	for range 4 {
		tt.Frame()
	}

	if state.Scroll.Y != before {
		t.Fatal("idle changed scroll")
	}
	for _, hidden := range []string{"hidden", "**", "https://"} {
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(hidden)
		tt.Frame()
		if !tt.HasText("0/0") {
			t.Fatalf("hidden syntax %q counted", hidden)
		}
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("压缩")
	tt.Frame()
	source = "新文档，只有一次压缩。"
	tt.Frame()
	if _, ok := tt.Find("1/1"); !ok {
		t.Fatal("source replacement kept stale results")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("hidden")
	tt.Frame()
	if _, ok := tt.Find("0/0"); !ok {
		t.Fatal("link destination counted as visible text")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if _, ok := tt.Find("0/0"); ok {
		t.Fatal("Escape did not close find")
	}
	tt.Advance(3 * time.Second)
	for range 4 {
		tt.Frame()
	}
	if tt.FramePending() {
		t.Fatal("closed find kept requesting frames")
	}
}

func TestFindScopesAndLongParagraph(t *testing.T) {
	if !markdownui.FindAvailable() {
		t.Skip("enhanced SDK")
	}
	var a, b markdownui.MarkdownState
	var bodyA, bodyB ui.Handle
	source := "开头 " + strings.Repeat("阅读文字 ", 500) + "压缩 结束"
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c.Key("a"), &a, source, markdownui.MarkdownReaderOptions{Find: true, Height: 120}).Bind(&bodyA)
		markdownui.MarkdownReader(c.Key("b"), &b, "另一个阅读器", markdownui.MarkdownReaderOptions{Find: true, Height: 100}).Bind(&bodyB)
	}, 420, 440)
	r, _ := tt.Find("另一个阅读器")
	tt.ClickAt(r.X+10, r.Y+10)
	tt.Key(ui.Cmd, ui.KeyF)
	if !tt.Focused("查找内容") {
		t.Fatal("scoped shortcut did not focus query")
	}
	tt.Type("另一个")
	tt.Frame()
	if !tt.HasText("1/1") || a.Scroll.Y != 0 {
		t.Fatal("second reader command leaked")
	}
	tt.Key(0, ui.KeyEscape)
	r, _ = tt.Find(source)
	tt.ClickAt(r.X+10, r.Y+10)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("压缩")
	tt.Frame()
	if !tt.HasText("1/1") || a.Scroll.Y < 100 {
		t.Fatal("long paragraph fragment was not revealed")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if !strings.Contains(tt.Clipboard(), "压缩 结束") {
		t.Fatal("find broke native copy")
	}
}

func TestFindVisibleSyntaxUnicodeAndTables(t *testing.T) {
	if !markdownui.FindAvailable() {
		t.Skip("enhanced SDK")
	}
	var state markdownui.MarkdownState
	source := "压**缩** [压缩](https://hidden.test/压缩)\n\n| 词 |\n| --- |\n| 压缩 |\n\n软\n换行与甲&amp;乙、🙂组合。\\*可见星号。Ab ab\n\n```text\n压缩\n```\n\n<!-- secret -->\n"
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Find: true, Height: 250})
	}, 480, 420)
	if err := tt.Click("文内查找"); err != nil {
		t.Fatal(err)
	}
	for _, q := range []struct{ text, status string }{{"压缩", "1/4"}, {"软 换行", "1/1"}, {"甲&乙", "1/1"}, {"🙂组合", "1/1"}, {"*", "1/1"}, {"ab", "1/1"}, {"hidden.test", "0/0"}, {"secret", "0/0"}, {"", "0/0"}} {
		tt.Key(ui.Cmd, ui.KeyA)
		tt.Type(q.text)
		tt.Frame()
		if !tt.HasText(q.status) {
			t.Fatalf("query %q: want %s; %v", q.text, q.status, tt.Texts())
		}
	}
}

func TestFindEscapeAndHiddenLifecycle(t *testing.T) {
	if !markdownui.FindAvailable() {
		t.Skip("enhanced SDK")
	}
	var state markdownui.MarkdownState
	open, paused := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		surface.Dialog(c, &open, surface.DialogOptions{Title: "阅读资料"}, func() {
			markdownui.MarkdownReader(c, &state, "阅读压缩指南。", markdownui.MarkdownReaderOptions{Find: true, Height: 120, Paused: paused})
		}, nil, nil)
	}, 500, 400)
	if err := tt.Click("文内查找"); err != nil {
		t.Fatal(err)
	}
	tt.Type("压缩")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	if !open || tt.HasText("1/1") {
		t.Fatal("Escape closed parent dialog or retained find")
	}
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("压缩")
	tt.Frame()
	paused = true
	tt.Frame()
	if tt.HasText("1/1") {
		t.Fatal("paused reader retained find")
	}
	paused = false
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Frame()
	if !tt.Focused("查找内容") {
		t.Fatal("resume lost scoped query focus")
	}
	tt.SetWindowHidden(true)
	tt.SetWindowHidden(false)
	tt.Frame()
	if tt.HasText("1/1") {
		t.Fatal("hidden window retained search decorations")
	}
}

func TestFindPreservesContinuousSelection(t *testing.T) {
	if !markdownui.FindAvailable() {
		t.Skip("enhanced SDK")
	}
	var state markdownui.MarkdownState
	source := "# 阅读标题\n\n正文压缩内容。\n\n```go\nconst keep = true\n```\n"
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Find: true, Height: 250})
	}, 500, 420)
	if err := tt.Click("正文压缩内容。"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	before := tt.Clipboard()
	if !strings.Contains(before, "阅读标题") || !strings.Contains(before, "const keep") {
		t.Fatal("precondition: continuous selection missing")
	}
	if err := tt.Click("文内查找"); err != nil {
		t.Fatal(err)
	}
	tt.Type("压缩")
	tt.Frame()
	tt.Key(0, ui.KeyEscape)
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != before {
		t.Fatal("find cleared the original continuous selection")
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != before {
		t.Fatal("focus return isolated a paragraph from native selection")
	}
}
