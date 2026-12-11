package markdown_test

import (
	"math"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

// TestOutlineProbe checks an additive zero-height block marker against the
// default renderer, without replacing a heading or measuring a second document.
func TestOutlineProbe(t *testing.T) {
	var state markdownui.State
	var marks []ui.Element
	anchorSig := ui.NewSignal("")
	source := "# 中文 **标题**\n\n" + strings.Repeat("Prose with selectable text.\n\n", 20) +
		"## 重名\n\nTail.\n\n## 重名\n\nLast.\n\n```\n# Not a heading\n```\n"
	state.Native.Block = func(d *parser.Document, i int) bool {
		if d.Block(i).Kind == parser.Heading {
			m := ui.Box().Style(s.Width(0), s.Height(0), s.NoShrink(true)).AccessHidden(true)
			marks = append(marks, m)
		}
		return false
	}
	state.Native.Anchor = anchorSig.Get

	h := testkit.New(t, func() {
		markdownui.MarkdownReader(&state, source, markdownui.MarkdownReaderOptions{
			Height:       180,
			ReduceMotion: true,
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	if len(marks) != 3 {
		t.Fatalf("expected 3 heading markers, got %d", len(marks))
	}
	heading := h.MustFind("中文 标题")
	if math.Abs(float64(marks[0].Bounds().Y-heading.Y)) > 1 {
		t.Fatalf("marker %v != default heading %v", marks[0].Bounds(), heading)
	}
	before := marks[0].Bounds().Y
	state.Scroll().ScrollTo(0, 100)
	h.Frame()
	h.Frame()
	if math.Abs(float64(marks[0].Bounds().Y-(before-100))) > 1 {
		t.Fatalf("nested viewport marker did not track actual scroll: got %g want %g", marks[0].Bounds().Y, before-100)
	}

	anchorSig.Set("重名")
	h.Frame()
	h.Frame()
	if ui.Untrack(state.Scroll().Y) <= 100 {
		t.Fatalf("native anchor failed: scrollY=%g", ui.Untrack(state.Scroll().Y))
	}
	if h.FrameRequested() {
		t.Fatal("idle frame loop")
	}
}
