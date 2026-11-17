package toggle_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchTrackColorsAreOpaque(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, custom := range []bool{false, true} {
			on := false
			th := theme.Theme(dark)
			opts := toggle.SwitchOptions{Label: "Setting", ReduceMotion: true}
			wantOff, wantOn := th.Border.Mix(th.Text, .2), th.Accent
			if custom {
				opts.OffColor = ui.RGBA(26, 92, 190, .35)
				opts.OnColor = ui.RGBA(196, 88, 43, .6)
				wantOff, wantOn = opts.OffColor, opts.OnColor
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(th)
				ui.Column(c).Fill().Padding(12).Background(th.Background).Children(func() {
					toggle.Switch(c, &on, opts)
				})
			}, 100, 64)
			for _, want := range []ui.Color{wantOff, wantOn} {
				r := switchAccess(t, tt, "Setting").Bounds
				// Sample the uncovered, solid half of the track well inside the pill.
				x := 32
				if on {
					x = 12
				}
				got := tt.Image().RGBAAt(int(r.X)+x, int(r.Y+r.H/2))
				if expected := (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}); got != expected {
					t.Errorf("dark=%v custom=%v on=%v: track pixel %v, want %v", dark, custom, on, got, expected)
				}
				on = true
				tt.Frame()
			}
		}
	}
}
