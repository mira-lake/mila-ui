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
	for _, options := range []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	} {
		var images [2][]*image.RGBA
		for mode := range images {
			appearance := theme.NewAppearance(options)
			palette := appearance.Theme
			bg := theme.TokensForAppearance(appearance).Surface.Base
			open := false
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(palette)
				ui.Column(c).Fill().Padding(16).Background(bg).Children(func() {
					o := expandabletext.Options{Lines: 3}
					if mode == 1 {
						o.FadeBackground = bg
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
				t.Errorf("mode=%v highContrast=%t phase=%d maxDifference=%d", options.Mode, options.HighContrast, phase, largest)
			}
		}
	}
}

func TestFoldedFadeRemeasuresAfterResize(t *testing.T) {
	for _, tc := range []struct {
		name       string
		background ui.Color
	}{
		{"transparent", ui.Color{}},
		{"translucent", ui.RGBA(255, 255, 255, .5)},
		{"opaque", ui.RGB(255, 255, 255)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := false
			value := strings.Repeat("The complete sentence stays available. ", 4)
			tt := ui.NewTester(func(c *ui.Context) {
				expandabletext.Text(c, &open, value, expandabletext.Options{
					Lines: 2, ReduceMotion: true, FadeBackground: tc.background,
				}).MaxWidthPercent(100)
			}, 180, 500)
			if _, ok := tt.Find("Read more"); !ok {
				t.Fatal("narrow text should overflow")
			}
			tt.SetSize(900, 500)
			if _, ok := tt.Find("Read more"); ok {
				t.Fatal("widened text kept the folded disclosure")
			}
			tt.SetSize(180, 500)
			if _, ok := tt.Find("Read more"); !ok {
				t.Fatal("narrowed text did not restore the disclosure")
			}
			if open || tt.FramePending() {
				t.Fatal("resize changed host intent or kept requesting frames")
			}
		})
	}
}
