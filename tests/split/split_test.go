package split_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSplitResetBeyondCurrentRoom(t *testing.T) {
	width := ui.NewSignal(float32(180))
	var side ui.Element
	var paneDirection ui.Direction

	h := testkit.New(t, func() {
		c := ui.Current()
		size := c.Size()
		ui.Column().Direction(ui.RightToLeft).Style(
			s.Padding(0, 20),
			s.Dynamic(func() s.Attr { return s.Width(size.Get().Width) }),
		).Children(func() {
			split.SplitLayout(split.Options{
				WidthFunc: func() float32 { return size.Get().Width - 40 },
				SideWidth: width,
				Reset:     760,
			}, func() {
				ui.Text("main")
			}, func() {
				paneDirection = ui.Untrack(c.Direction)
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&side)
			}).Style(s.Height(300))
		})
	}, testkit.WithSize(440, 320), testkit.WithMode(theme.AppearanceDark))

	if paneDirection != ui.LeftToRight {
		t.Fatalf("side content inherited the RTL host: direction=%v", paneDirection)
	}
	r, ok := h.Find("Divider")
	if !ok {
		t.Fatal("missing native divider")
	}
	// Actual double click on the native hit band, not a state assignment.
	h.ClickCount(ui.Point{X: r.X + 2, Y: 150}, 2)
	h.Frame()
	if width.Peek() != 760 {
		t.Fatalf("reset width %v", width.Peek())
	}
	actual := side.Bounds()
	if actual.X != 67.5 || actual.W != 352.5 {
		t.Fatalf("constrained content bounds %+v", actual)
	}
	h.Resize(1040, 320)
	h.Frame()
	actual = side.Bounds()
	if width.Peek() != 760 || actual.X != 266.5 || actual.W != 753.5 {
		t.Fatalf("restore width %v, visible %+v", width.Peek(), actual)
	}
	// Outer band, rather than only the one DIP visual line, takes drags.
	r, _ = h.Find("Divider")
	h.Press(ui.Point{X: r.X - 2, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X + 28, Y: 150})
	h.Release(ui.Point{X: r.X + 28, Y: 150})
	if width.Peek() != 730 {
		t.Fatalf("outer hit-band drag width %v", width.Peek())
	}
}
