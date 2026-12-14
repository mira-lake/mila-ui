package skeleton_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/skeleton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSkeletonOLEDBaseStaysSubduedCharcoal(t *testing.T) {
	tok := theme.Resolve(theme.AppearanceBlack, false)
	wantBase := tok.Surface.Canvas.Mix(tok.Text.Primary, .13)
	wantRGBA := color.RGBA{R: wantBase.R, G: wantBase.G, B: wantBase.B, A: 255}

	var block ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				block = skeleton.Block(skeleton.BlockOptions{
					Width:  220,
					Height: 24,
				})
			})
		})
	}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceBlack))

	blockRect := block.LayoutBounds()
	img := h.Image()
	got := img.RGBAAt(int(blockRect.X+blockRect.W/2), int(blockRect.Y+blockRect.H/2))
	if got != wantRGBA {
		t.Fatalf("OLED skeleton static base = %v, want subdued charcoal %v", got, wantRGBA)
	}
}
