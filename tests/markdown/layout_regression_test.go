package markdown_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestMarkdownReaderScrollbarClearsFencedCodeBlock(t *testing.T) {
	source := "# Section\n\n```go\npackage main\n\nfunc main() {\n\tprintln(\"hello\")\n}\n```\n\n" +
		strings.Repeat("Paragraph body text to force vertical scrolling inside the viewport.\n\n", 12)
	var state markdownui.State
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
			Height:     220,
			CopyCode:   true,
			HideHeader: true,
		})
	}, 480, 300)
	tt.SetLocale("en")
	tt.Frame()
	fence, ok := tt.AccessByRole(ui.RoleGroup, "Code, go")
	if !ok {
		t.Fatalf("missing fenced code block group; texts=%v", tt.Texts())
	}
	if rightGap := 480 - (fence.Bounds.X + fence.Bounds.W); rightGap < 12 {
		t.Fatalf("fenced code block right edge overlaps scrollbar gutter: bounds=%+v rightGap=%.1f", fence.Bounds, rightGap)
	}
}

func TestMarkdownReaderWideTableWrapsWithinViewport(t *testing.T) {
	source := "| Document Title | Effective Version Details |\n" +
		"| --- | --- |\n" +
		"| [Consumer Terms of Service](https://example.com/consumer) | 2025-10-08 effective; regional consumer agreement returned during verification |\n" +
		"| [Commercial Service Terms](https://example.com/commercial) | 2025-06-17 effective; standard commercial addendum |\n"
	var state markdownui.State
	const viewportW = 420
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
			Height:     320,
			BodySize:   16,
			HideHeader: true,
		})
	}, viewportW, 380)
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	tbl, ok := tt.AccessByRole(ui.RoleTable, "")
	if !ok {
		t.Fatal("missing rendered Markdown table")
	}
	if tbl.Bounds.X+tbl.Bounds.W > viewportW-10 {
		t.Fatalf("wide Markdown table overflowed reading width: bounds=%+v viewportW=%d", tbl.Bounds, viewportW)
	}
	if tbl.Bounds.H < 90 {
		t.Fatalf("expected wide cell content to wrap across multiple lines, got table bounds=%+v", tbl.Bounds)
	}
}
