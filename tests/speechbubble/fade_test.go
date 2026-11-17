package speechbubble_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompleteMessagePreviewFadesIntoItsOpaqueSurface(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, unframed := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%v/unframed=%v", dark, unframed), func(t *testing.T) {
				palette := theme.Theme(dark)
				red := ui.RGB(245, 30, 20)
				var content ui.Handle
				var bounds ui.Rect
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(palette)
					ui.Column(c).Fill().Background(palette.Background).Children(func() {
						speechbubble.Bubble(c, speechbubble.Options{MaxWidth: 240, Unframed: unframed, Content: func() {
							ui.Box(c).Size(200, 350).Background(red).Bind(&content)
						}})
					})
					bounds = content.Bounds(c)
				}, 320, 500)
				tt.SetLocale("en")
				tt.Advance(time.Second)
				toggle, ok := tt.Find("Read more")
				if !ok || bounds.W <= 0 {
					t.Fatal("missing folded message")
				}
				x, y := int(bounds.X+bounds.W/2), int(toggle.Y-6)
				pixel := tt.Image().RGBAAt(x, y)
				surface := palette.Surface
				if unframed {
					// With no owned surface, preserve the native clip rather than
					// painting an invented background over the host canvas.
					surface = red
				}
				near := func(a, b uint8) bool { return int(a)-int(b) < 30 && int(b)-int(a) < 30 }
				if !near(pixel.R, surface.R) || !near(pixel.G, surface.G) || !near(pixel.B, surface.B) {
					t.Fatalf("preview edge is not faded into the message surface: got %+v, surface %+v", pixel, surface)
				}
				if err := tt.Click("Read more"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				pixel = tt.Image().RGBAAt(x, y)
				if pixel.R != red.R || pixel.G != red.G || pixel.B != red.B {
					t.Fatalf("expanded content retained the preview fade: %+v", pixel)
				}
			})
		}
	}
}
