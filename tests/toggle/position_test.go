package toggle_test

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

// The solid thumb is the visible position cue. An error outline must not
// move it, whether the switch is on/off, LTR/RTL, or in a light/dark theme.
func TestSwitchInvalidDecorationKeepsThumbPosition(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, rtl := range []bool{false, true} {
			for _, initial := range []bool{false, true} {
				on := ui.NewSignal(initial)
				invalid := ui.NewSignal(false)
				h := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Padding(16),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						toggle.Switch(on, toggle.SwitchOptions{
							Label:   prop.Str("Setting"),
							Invalid: invalid.Get,
						})
					})
				}, testkit.WithSize(180, 100), testkit.WithMode(mode), testkit.WithReduceMotion(true))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				tok := h.Tokens().Peek()
				thumb := tok.Border.Control
				if initial {
					thumb = tok.Action.OnPrimary
				}
				thumbBounds := func() image.Rectangle {
					t.Helper()
					a := switchAccess(t, h, "Setting")
					img := h.Image()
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
				invalid.Set(true)
				h.Frame()
				after := thumbBounds()
				if before != after {
					t.Fatalf("error outline moved thumb: mode=%s rtl=%t on=%t %v -> %v", mode, rtl, initial, before, after)
				}
			}
		}
	}
}
