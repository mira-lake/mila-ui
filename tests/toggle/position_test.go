package toggle_test

import (
	"image"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// The solid thumb is the visible position cue. An error outline must not
// move it, whether the switch is on/off, LTR/RTL, or in a light/dark theme.
func TestSwitchInvalidDecorationKeepsThumbPosition(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, rtl := range []bool{false, true} {
			for _, initial := range []bool{false, true} {
				on, invalid := initial, false
				th := theme.Theme(dark)
				tok := theme.TokensFor(th)
				thumb := tok.Border.Control
				if on {
					thumb = tok.Action.OnPrimary
				}
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(th)
					ui.Column(c).Fill().Padding(16).Background(c.Theme().Background).Children(func() {
						c.Key("setting")
						toggle.Switch(c, &on, toggle.SwitchOptions{Label: "Setting", Invalid: invalid, ReduceMotion: true})
					})
				}, 180, 100)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				thumbBounds := func() image.Rectangle {
					t.Helper()
					a := switchAccess(t, tt, "Setting")
					img := tt.Image()
					bounds := image.Rectangle{}
					for y := int(a.Bounds.Y) + 8; y < int(a.Bounds.Y+a.Bounds.H)-8; y++ {
						for x := int(a.Bounds.X) + 2; x < int(a.Bounds.X+a.Bounds.W)-2; x++ {
							if img.RGBAAt(x, y) == switchPixel(thumb) {
								point := image.Rect(x, y, x+1, y+1)
								if bounds.Empty() {
									bounds = point
								} else {
									bounds = bounds.Union(point)
								}
							}
						}
					}
					if bounds.Empty() {
						t.Fatal("thumb not visible")
					}
					return bounds
				}
				before := thumbBounds()
				invalid = true
				tt.Frame()
				after := thumbBounds()
				if before != after {
					t.Fatalf("error outline moved thumb: dark=%t rtl=%t on=%t %v -> %v", dark, rtl, on, before, after)
				}
			}
		}
	}
}
