package skeleton_test

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSkeletonOLEDBaseStaysSubduedCharcoal(t *testing.T) {
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	tok := app.Tokens()
	wantBase := tok.Surface.Canvas.Mix(tok.Text.Primary, .13)
	wantRGBA := color.RGBA{R: wantBase.R, G: wantBase.G, B: wantBase.B, A: 255}

	var blockRect ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		ui.Column(c).Fill().Padding(20).Children(func() {
			blockRect = skeleton.Block(c, skeleton.BlockOptions{
				Width:  220,
				Height: 24,
				Style:  skeleton.Style{ReduceMotion: true},
			}).Bounds()
		})
	}, 300, 100)
	tt.Frame()
	img := tt.Image()

	got := img.RGBAAt(int(blockRect.X+blockRect.W/2), int(blockRect.Y+blockRect.H/2))
	if got != wantRGBA {
		t.Fatalf("OLED skeleton static base = %v, want subdued charcoal %v", got, wantRGBA)
	}
}
