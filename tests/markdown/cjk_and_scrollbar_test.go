package markdown_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownReaderCJKSoftBreakAndOriginalCopySource(t *testing.T) {
	source := "这是一段中文\n换行后的文字。\n\nEnglish soft\nbreak keeps space.\n\n```text\n代码内\n保留换行\n```\n"
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{
			CopySource: true,
			Height:     320,
		})
	}, testkit.WithSize(520, 380))
	h.SetLocale("en")
	h.Frame()

	if !h.HasText("这是一段中文换行后的文字。") {
		t.Fatalf("CJK soft break turned into unwanted space; texts=%v", h.Texts())
	}
	if !h.HasText("English soft break keeps space.") {
		t.Fatalf("Latin soft break lost its space; texts=%v", h.Texts())
	}
	h.MustClick("Copy original Markdown")
	if h.Clipboard() != source {
		t.Fatalf("CopySource altered original source bytes:\ngot:  %q\nwant: %q", h.Clipboard(), source)
	}
	// Short content inside Height: 320 does not overflow and must not reserve scrollbar gutter.
	if ui.Untrack(state.Scroll().MaxY) > 0.5 {
		t.Fatalf("expected non-overflowing Markdown content, got MaxY=%v", ui.Untrack(state.Scroll().MaxY))
	}
	if strings.Contains(strings.Join(h.Texts(), "\n"), "这是一段中文 换行后的文字") {
		t.Fatal("rendered text still contained unwanted CJK soft-break space")
	}
}

func TestMarkdownReaderFullwidthPunctuationAfterASCII(t *testing.T) {
	src := ui.NewSignal("First line\nsecond line")
	h := testkit.New(t, func() {
		markdownui.Reader(nil, src, markdownui.MarkdownReaderOptions{HideHeader: true})
	}, testkit.WithSize(520, 380))
	h.Frame()
	src.Set(src.Peek() + "\n\nOne，\ntwo")
	h.Frame()
	if !h.HasText("First line second line") || !h.HasText("One，two") {
		t.Fatalf("mixed punctuation changed soft breaks: %v", h.Texts())
	}
}
