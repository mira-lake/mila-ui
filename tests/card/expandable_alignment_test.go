package card_test

import (
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func morphingPanel(open *ui.Signal[bool], title string) ui.Element {
	return card.ExpandableCard(open, card.ExpandableCardOptions{
		Title: prop.Str(title), Width: 280, ExpandedWidth: 520,
	}, func() { ui.Text("Details") })
}

func TestExpandableCardMorphKeepsHostAlignment(t *testing.T) {
	for _, tc := range []struct {
		name   string
		dir    ui.Direction
		align  s.Alignment
		offset float32
	}{
		{"start", ui.LeftToRight, s.Start, 0},
		{"center", ui.LeftToRight, s.Center, .5},
		{"end", ui.LeftToRight, s.End, 1},
		{"rtl-start", ui.RightToLeft, s.Start, 1},
		{"rtl-center", ui.RightToLeft, s.Center, .5},
		{"rtl-end", ui.RightToLeft, s.End, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			width := ui.NewSignal(float32(640))
			var host, panel ui.Element
			tt := testkit.New(t, func() {
				host = ui.Column().Direction(tc.dir).Style(s.Width(width), s.Align(tc.align))
				host.Children(func() { panel = morphingPanel(open, "Panel") })
			}, testkit.WithSize(640, 300)).Tester
			check := func() ui.Rect {
				t.Helper()
				h, p := host.Bounds(), panel.Bounds()
				want := h.X + (h.W-p.W)*tc.offset
				if math.Abs(float64(p.X-want)) > 1 || p.W > h.W {
					t.Fatalf("panel %+v in host %+v, want x=%g", p, h, want)
				}
				return p
			}
			closed := check()
			// Reverse at the same point near the original header's right edge.
			point := ui.Point{X: closed.X + closed.W - 10, Y: closed.Center().Y}
			tt.ClickAt(point)
			check()
			tt.Frame()
			if mid := check(); !open.Peek() || mid.W <= closed.W || mid.W >= 520 {
				t.Fatalf("no intermediate width: closed=%+v mid=%+v", closed, mid)
			}
			tt.ClickAt(point)
			check()
			tt.Advance(time.Second)
			if p := check(); open.Peek() || p.W != 280 || tt.FrameRequested() || tt.Timers() != 0 {
				t.Fatalf("reversal did not settle: open=%v panel=%+v", open.Peek(), p)
			}
			// Resize the pane without resizing the window.
			for _, w := range []float32{480, 200, 640} {
				width.Set(w)
				tt.Frame()
				if p := check(); p.W != min(w, 280) {
					t.Fatalf("pane width %g, got panel %+v", w, p)
				}
			}
		})
	}
}

func TestExpandableCardMorphKeepsSiblingGap(t *testing.T) {
	for _, tc := range []struct {
		name    string
		axis    s.Axis
		justify s.Alignment
	}{
		{"column", s.Vertical, s.Start},
		{"row-center", s.Horizontal, s.Center},
		{"row-end", s.Horizontal, s.End},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			var first, second ui.Element
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Direction(tc.axis), s.Justify(tc.justify), s.Width(s.Fill), s.Align(s.Start), s.Gap(8)).Children(func() {
					first = morphingPanel(open, "First")
					second = morphingPanel(ui.NewSignal(false), "Second")
				})
			}, testkit.WithSize(960, 300)).Tester
			for _, want := range []float32{520, 280} {
				open.Set(want == 520)
				tt.Advance(48 * time.Millisecond)
				a, b := first.Bounds(), second.Bounds()
				gap := b.X - a.X - a.W
				if tc.axis == s.Vertical {
					gap = b.Y - a.Y - a.H
				}
				if math.Abs(float64(gap-8)) > 1 || a.W <= 280 || a.W >= 520 {
					t.Fatalf("target=%g first=%+v second=%+v gap=%g", want, a, b, gap)
				}
				tt.Advance(time.Second)
				if first.Bounds().W != want || tt.FrameRequested() {
					t.Fatalf("did not settle at width %g: %+v", want, first.Bounds())
				}
			}
		})
	}
}
