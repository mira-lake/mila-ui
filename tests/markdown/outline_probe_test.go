package markdown_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"strings"
	"testing"
)

// TestOutlineProbe checks an additive zero-height block marker against the
// default renderer, without replacing a heading or measuring a second document.
func TestOutlineProbe(t *testing.T) {
	var state markdownui.MarkdownState
	var marks [3]ui.Handle
	var count int
	source := "# 中文 **标题**\n\n" + strings.Repeat("Prose with selectable text.\n\n", 20) + "## 重名\n\nTail.\n\n## 重名\n\nLast.\n\n```\n# Not a heading\n```\n"
	state.Native.Block = func(c *ui.Context, d *parser.Document, i int) bool {
		if d.Block(i).Kind == parser.Heading {
			n := count
			count++
			ui.Box(c.Key(i)).Size(0, 0).Bind(&marks[n])
		}
		return false
	}
	var points [3]ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		count = 0
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Height: 180})
		for i := range marks {
			points[i] = marks[i].Bounds(c)
		}
	}, 420, 260)
	tt.Frame()
	heading, ok := tt.Find("中文 标题")
	if !ok {
		t.Fatal("default heading missing")
	}
	if points[0].Y != heading.Y {
		t.Fatalf("marker %v != default heading %v", points[0], heading)
	}
	before := points[0].Y
	state.Scroll.Y = 100
	tt.Frame()
	tt.Frame()
	if points[0].Y != before-100 {
		t.Fatalf("nested viewport marker did not track actual scroll: %v", points)
	}
	state.Native.Anchor = "重名"
	state.Native.AnchorVersion++
	tt.Frame()
	tt.Frame()
	t.Logf("real marker bounds=%v scroll=%+v", points, state.Scroll)
	if state.Scroll.Y <= 100 {
		t.Fatal("native anchor failed")
	}
	if tt.FramePending() {
		t.Fatal("idle frame loop")
	}
}
