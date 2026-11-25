package segmented_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestStyleChoiceMovesMarkWithRTLSelection(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	ink := theme.TokensForAppearance(app).Selection.Mark
	mark := color.RGBA{R: ink.R, G: ink.G, B: ink.B, A: ink.A}
	current := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Column(c).Direction(ui.RightToLeft).Padding(12).Children(func() {
			parts := ui.SegmentedBase(c, &current, 2)
			parts.Track.Children(func() {
				for i, name := range []string{"First", "Second"} {
					row := segmented.StyleChoice(c, parts.Segment(i), current == i).Width(90).Label(name)
					row.Children(func() { ui.Text(c, name) })
				}
			})
		})
	}, 240, 96)
	check := func() {
		t.Helper()
		img := tt.Image()
		for i, name := range []string{"First", "Second"} {
			item, ok := tt.AccessByRole(ui.RoleRadio, name)
			if !ok || item.Checked != (i == current) {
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
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyLeft)
	if current != 1 {
		t.Fatal("left arrow did not select the next RTL segment")
	}
	check()
}
