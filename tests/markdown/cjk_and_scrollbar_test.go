package markdown_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownReaderCJKSoftBreakAndOriginalCopySource(t *testing.T) {
	source := "这是一段中文\n换行后的文字。\n\nEnglish soft\nbreak keeps space.\n\n```text\n代码内\n保留换行\n```\n"
	var state markdownui.State
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
			CopySource: true,
			Height:     320,
		})
	}, 520, 380)
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("这是一段中文换行后的文字。") {
		t.Fatalf("CJK soft break turned into unwanted space; texts=%v", tt.Texts())
	}
	if !tt.HasText("English soft break keeps space.") {
		t.Fatalf("Latin soft break lost its space; texts=%v", tt.Texts())
	}
	if err := tt.Click("Copy original Markdown"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source {
		t.Fatalf("CopySource altered original source bytes:\ngot:  %q\nwant: %q", tt.Clipboard(), source)
	}
	// Short content inside Height: 320 does not overflow and must not reserve scrollbar gutter.
	if state.Scroll.MaxY > 0.5 {
		t.Fatalf("expected non-overflowing Markdown content, got MaxY=%v", state.Scroll.MaxY)
	}
	if strings.Contains(strings.Join(tt.Texts(), "\n"), "这是一段中文 换行后的文字") {
		t.Fatal("rendered text still contained unwanted CJK soft-break space")
	}
}
