package expandabletext_test

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/expandabletext"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOpaqueFadeMatchesAlphaMaskThroughReversal(t *testing.T) {
	for _, dark := range []bool{false, true} {
		var images [2][]*image.RGBA
		for mode := range images {
			palette := theme.Theme(dark)
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(palette)
				ui.Column(c).Fill().Padding(16).Background(palette.Surface).Children(func() {
					o := expandabletext.Options{Lines: 3}
					if mode == 1 {
						o.FadeBackground = palette.Surface
					}
					expandabletext.Text(c, &open, strings.Repeat("Keep every word and the original line breaks.\n", 12), o)
				})
			}, 380, 400)
			tt.Advance(time.Second)
			images[mode] = append(images[mode], tt.Image())
			open = true
			tt.Frame()
			tt.Advance(80 * time.Millisecond)
			images[mode] = append(images[mode], tt.Image())
			open = false
			tt.Frame()
			tt.Advance(60 * time.Millisecond)
			images[mode] = append(images[mode], tt.Image())
			tt.Advance(time.Second)
			images[mode] = append(images[mode], tt.Image())
			if tt.FramePending() {
				t.Fatal("fade kept requesting frames after reversal settled")
			}
		}
		for phase, masked := range images[0] {
			painted := images[1][phase]
			largest := 0
			for i, value := range masked.Pix {
				delta := int(value) - int(painted.Pix[i])
				if delta < 0 {
					delta = -delta
				}
				largest = max(largest, delta)
			}
			// The two compositing paths quantize coverage separately; allow
			// less than 2.4% channel error while retaining every pixel position.
			if largest > 6 {
				t.Errorf("dark=%v phase=%d maxDifference=%d", dark, phase, largest)
			}
		}
	}
}
