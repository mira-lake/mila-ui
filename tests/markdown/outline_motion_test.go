package markdown_test

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestHeadingScrollMotion(t *testing.T) {
	for _, mode := range []string{"smooth", "reduced", "policy reduced", "reduce during glide"} {
		t.Run(mode, func(t *testing.T) {
			var state markdown.State
			source := "# Start\n\n" + strings.Repeat("Body.\n\n", 35) +
				"## Destination\n\n" + strings.Repeat("Tail.\n\n", 12)
			const offset = 12
			startSmooth := mode != "reduced" && mode != "policy reduced"

			h := testkit.New(t, func() {
				if mode == "policy reduced" {
					motion.Adopt(motion.Policy{ReduceMotion: true})
				}
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Button("Jump").OnClick(func() {
						heads := ui.Untrack(state.Headings)
						if len(heads) < 2 {
							t.Fatal("missing destination heading")
						}
						dest := heads[1]
						state.Scroll().ScrollTo(0, 1, ui.Smooth)
						if !state.ScrollToHeading(dest.ID, offset) {
							t.Fatal("measured heading was rejected")
						}
					})
					markdown.MarkdownReader(&state, source, markdown.MarkdownReaderOptions{
						Height:        180,
						TrackHeadings: true,
					})
				})
			}, testkit.WithSize(440, 290), testkit.WithReduceMotion(mode == "reduced"))
			h.Frame()
			h.Frame()

			heads := ui.Untrack(state.Headings)
			if len(heads) != 2 {
				t.Fatalf("expected 2 headings, got %+v", heads)
			}
			dest := heads[1]
			if dest.ID == "" || dest.Position <= offset || dest.Position >= ui.Untrack(state.Scroll().MaxY) {
				t.Fatalf("unreachable target: %+v maxY=%g", dest, ui.Untrack(state.Scroll().MaxY))
			}

			h.MustClick("Jump")
			want := dest.Position - offset
			if startSmooth {
				h.Advance(50 * time.Millisecond)
				curY := ui.Untrack(state.Scroll().Y)
				if !ui.Untrack(state.Scroll().Scrolling) || curY <= 0 || curY >= want {
					t.Fatalf("expected intermediate scroll: y=%g target=%g scrolling=%v",
						curY, want, ui.Untrack(state.Scroll().Scrolling))
				}
			}
			if mode == "reduce during glide" {
				h.SetReduceMotion(true)
				h.Frame()
			}
			if mode != "smooth" {
				curY := ui.Untrack(state.Scroll().Y)
				if ui.Untrack(state.Scroll().Scrolling) || math.Abs(float64(curY-want)) > 1 {
					t.Fatalf("motion change kept a glide: y=%g target=%g scrolling=%v",
						curY, want, ui.Untrack(state.Scroll().Scrolling))
				}
			}
			h.Advance(2 * time.Second)
			curY := ui.Untrack(state.Scroll().Y)
			if math.Abs(float64(curY-want)) > 1 || ui.Untrack(state.NavigationHeading) != dest.ID ||
				ui.Untrack(state.Scroll().Scrolling) || h.FrameRequested() {
				t.Fatalf("settled jump: y=%g target=%g active=%q scrolling=%v frameReq=%v",
					curY, want, ui.Untrack(state.NavigationHeading), ui.Untrack(state.Scroll().Scrolling), h.FrameRequested())
			}
		})
	}
}
