package split_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSplitResetBeyondCurrentRoom(t *testing.T) {
	width := float32(180)
	var side ui.Handle
	var actual ui.Rect
	var paneDirection ui.Direction
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		w, _ := c.Size()
		ui.Column(c).Width(w).Padding(0, 20).Direction(ui.RightToLeft).Children(func() {
			split.SplitLayout(c, split.SplitOptions{Width: w - 40, SideWidth: &width, Reset: 760}, func() {
				ui.Text(c, "main")
			}, func() {
				paneDirection = c.Direction()
				ui.Box(c).Fill().Bind(&side)
			}).Height(300)
		})
		actual = side.Bounds(c)
	}, 440, 320)
	if paneDirection != ui.LeftToRight {
		t.Fatalf("side content inherited the RTL host: direction=%v", paneDirection)
	}
	r, ok := tt.Find("Divider")
	if !ok {
		t.Fatal("missing native divider")
	}
	// Actual double click on the native hit band, not a state assignment.
	tt.ClickAt(r.X+2, 150)
	tt.ClickAt(r.X+2, 150)
	tt.Frame()
	if width != 760 {
		t.Fatalf("reset width %v", width)
	}
	if actual.X != 67.5 || actual.W != 352.5 {
		t.Fatalf("constrained content bounds %+v", actual)
	}
	tt.SetSize(1040, 320)
	tt.Frame()
	if width != 760 || actual.X != 266.5 || actual.W != 753.5 {
		t.Fatalf("restore width %v, visible %+v", width, actual)
	}
	// Outer band, rather than only the one DIP visual line, takes drags.
	r, _ = tt.Find("Divider")
	tt.Press(r.X-2, 150)
	tt.Move(r.X+28, 150)
	tt.Release(r.X+28, 150)
	if width != 730 {
		t.Fatalf("outer hit-band drag width %v", width)
	}
}
