package spinner_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSpinnerSizesAndIndeterminateSemantics(t *testing.T) {
	for _, size := range []spinner.Size{spinner.XSmall, spinner.Small, spinner.Medium, spinner.Large, spinner.XLarge, 0, 255} {
		tt := ui.NewTester(func(c *ui.Context) {
			spinner.Spinner(c, spinner.Options{Size: size, Label: "Saving"})
		}, 100, 100)
		n, ok := tt.AccessByRole(ui.RoleProgress, "Saving")
		want := float32(size)
		if size == 0 || size == 255 {
			want = 20
		}
		if !ok || n.Bounds.W != want || n.Bounds.H != want {
			t.Fatalf("size %d: bounds=%v", size, n.Bounds)
		}
		tt.Key(0, ui.KeyTab)
		if tt.Focused("Saving") {
			t.Fatal("a loading indicator became a keyboard action")
		}
	}
}

func TestSpinnerPaintMotionAndWindowRest(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		builds := 0
		tt := ui.NewTester(func(c *ui.Context) {
			builds++
			c.SetTheme(theme.Theme(true))
			spinner.Spinner(c, spinner.Options{Size: spinner.XLarge, ReduceMotion: reduced})
		}, 100, 100)
		first := bytes.Clone(tt.Image().Pix)
		before := builds
		tt.Advance(300 * time.Millisecond)
		if bytes.Equal(first, tt.Image().Pix) || builds != before {
			t.Fatal("orbit stopped or its paint frames rebuilt the view")
		}
		for _, pause := range []func(){func() { tt.SetWindowActive(false) }, func() { tt.SetWindowHidden(true) }} {
			pause()
			tt.Advance(time.Second)
			still := bytes.Clone(tt.Image().Pix)
			tt.Advance(time.Second)
			if tt.FramePending() || !bytes.Equal(still, tt.Image().Pix) {
				t.Fatal("hidden/inactive loading indicator kept repainting")
			}
			tt.SetWindowActive(true)
			tt.SetWindowHidden(false)
		}
	}
}

func TestSpinnerTrackColorAndRedundantSemantics(t *testing.T) {
	o := spinner.Options{Size: spinner.XLarge, Color: ui.Hex("#b34b40"), Label: "Saving"}
	tt := ui.NewTester(func(c *ui.Context) { spinner.Spinner(c, o).AccessHidden(true) }, 100, 100)
	if _, ok := tt.AccessByRole(ui.RoleProgress, "Saving"); ok {
		t.Fatal("decorative status still announced a second loading indicator")
	}
	first := bytes.Clone(tt.Image().Pix)
	o.HideTrack = true
	tt.Frame()
	if bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("HideTrack did not remove the track")
	}
	o.Color = ui.Hex("#4477cc")
	first = bytes.Clone(tt.Image().Pix)
	tt.Frame()
	if bytes.Equal(first, tt.Image().Pix) {
		t.Fatal("host color update did not reach the light")
	}
}
