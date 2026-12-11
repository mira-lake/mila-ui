package segmented_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStyleChoiceMovesMarkWithRTLSelection(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceLight, false)
	ink := tok.Selection.Mark
	mark := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: ink.A}
	current := ui.NewSignal(0)
	callerDrawCalls := 0
	callerDrawOverCalls := 0

	tt := testkit.New(t, func() {
		ui.Column().Direction(ui.RightToLeft).Style(s.Padding(12)).Children(func() {
			parts := ui.SegmentedBase(current)
			parts.Group.Children(func() {
				for i, name := range []string{"First", "Second"} {
					idx := i
					seg := parts.Segment()
					seg.Draw(func(*ui.Painter, ui.Rect) { callerDrawCalls++ })
					seg.DrawOver(func(*ui.Painter, ui.Rect) { callerDrawOverCalls++ })
					row := segmented.StyleChoice(seg, func() bool { return current.Get() == idx }).
						Style(s.Width(90)).
						Label(name)
					row.Children(func() { ui.Text(name) })
				}
			})
		})
	}, testkit.WithSize(240, 96), testkit.WithMode(theme.AppearanceLight))

	check := func() {
		t.Helper()
		img := tt.Image()
		for i, name := range []string{"First", "Second"} {
			item := tt.MustAccessByRole(ui.RoleRadio, name)
			if item.Checked != (i == current.Peek()) {
				t.Fatalf("unexpected %s segment: %+v", name, item)
			}
			r := item.Bounds
			y := int(r.Y + r.H/2)
			left, right := img.RGBAAt(int(r.X)+4, y), img.RGBAAt(int(r.X+r.W)-5, y)
			if left == mark || (right == mark) != item.Checked {
				t.Fatalf("%s checked=%t, left/right=%v/%v, mark=%v", name, item.Checked, left, right, mark)
			}
		}
	}
	check()
	if callerDrawCalls == 0 || callerDrawOverCalls == 0 {
		t.Fatalf("StyleChoice clobbered caller draw slots: draw=%d drawOver=%d", callerDrawCalls, callerDrawOverCalls)
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if current.Peek() != 1 {
		t.Fatal("left arrow did not select the next RTL segment")
	}
	check()
}
