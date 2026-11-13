package split_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"testing"
)

func TestSplitResetBeyondCurrentRoom(t *testing.T) {
	width := float32(180)
	var side ui.Handle
	var actual ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		w, _ := c.Size()
		split.SplitLayout(c, split.SplitOptions{Width: w, SideWidth: &width, Reset: 760}, func() { ui.Text(c, "main") }, func() { ui.Box(c).Fill().Bind(&side) }).Height(300)
		actual = side.Bounds(c)
	}, 400, 320)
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
	if actual.W != 352.5 {
		t.Fatalf("constrained content width %v", actual.W)
	}
	tt.SetSize(1000, 320)
	tt.Frame()
	if width != 760 || actual.W != 753.5 {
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
