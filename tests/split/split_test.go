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
	h.Press(ui.Point{X: r.X + 1, Y: 150}, 0)
	h.MoveTo(ui.Point{X: r.X + 31, Y: 150})
	h.Release(ui.Point{X: r.X + 31, Y: 150})
	if width.Peek() != 730 {
		t.Fatalf("outer hit-band drag width %v", width.Peek())
	}
}

func TestSplitFixedWidthParentMatchingInitialWindowKeepsParentWidthOnResize(t *testing.T) {
	width := ui.NewSignal(float32(180))
	var splitEl, sideEl ui.Element

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(500), s.Height(300)).Children(func() {
			splitEl = split.SplitLayout(split.Options{
				SideWidth: width,
				Reset:     180,
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill))
			}, func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Ref(&sideEl)
			}).Style(s.Height(s.Fill))
		})
	}, testkit.WithSize(500, 320), testkit.WithMode(theme.AppearanceDark))
	h.Frame()

	initSplit := splitEl.Bounds()
	initSide := sideEl.Bounds()
	initDiv, ok := h.Find("Divider")
	if !ok {
		t.Fatal("missing initial divider")
	}
	if initSplit.W != 500 || initSide.X+initSide.W > 500.5 {
		t.Fatalf("initial fixed-parent layout mismatch: split=%+v side=%+v", initSplit, initSide)
	}

	// Grow window beyond fixed parent width (500 -> 1000). The split must keep
	// the fixed 500px parent geometry instead of adopting the 1000px viewport.
	h.Resize(1000, 320)
	h.Frame()
	afterSplit := splitEl.Bounds()
	afterSide := sideEl.Bounds()
	afterDiv, ok := h.Find("Divider")
	if !ok {
		t.Fatal("missing divider after window growth")
	}
	if afterSplit.W != 500 || afterSide != initSide || afterDiv.X != initDiv.X {
		t.Fatalf("split latched onto grown viewport width: split=%+v side=%+v (want %+v) divX=%g (want %g)",
			afterSplit, afterSide, initSide, afterDiv.X, initDiv.X)
	}

	// Second growth must remain anchored at 500 as well.
	h.Resize(1280, 320)
	h.Frame()
	if got := sideEl.Bounds(); got != initSide {
		t.Fatalf("second window growth altered fixed-parent side bounds: got %+v, want %+v", got, initSide)
	}
	h.AssertClean()
}
