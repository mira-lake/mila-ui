package icons_test

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
)

func TestFilledSelectionShapesDoNotChangeSharedOutlines(t *testing.T) {
	for _, tc := range []struct {
		name   string
		filled func() *ui.SVG
	}{
		{"heart", icons.HeartFilled},
		{"bookmark", icons.BookmarkFilled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			outline := icons.Must(tc.name)
			before := outline.Image(24, 24, color.White)
			filled := tc.filled()
			if filled == outline || filled != tc.filled() {
				t.Fatal("expected a separate shared selection glyph")
			}
			if from, to := before.RGBAAt(12, 11), filled.Image(24, 24, color.White).RGBAAt(12, 11); from.A != 0 || to.A != 255 {
				t.Fatalf("interior pixel changed from %v to %v, want transparent to opaque", from, to)
			}
			if got := outline.Image(24, 24, color.White).Pix; !bytes.Equal(before.Pix, got) {
				t.Fatal("shared outline mutated")
			}
		})
	}
}

func TestSharedGlyphPaintsWithConsumerTintAcrossFrames(t *testing.T) {
	glyph := icons.Plus()
	red, blue := ui.RGB(220, 35, 42), ui.RGB(30, 80, 222)
	background := ui.RGB(0, 0, 0)
	showSmall := true
	secondSize := float32(24)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().AlignItems(ui.Start).Background(background).Children(func() {
			ui.Box(c).Size(24, 24).TextColor(red).Children(func() {
				if showSmall {
					ui.Icon(c, glyph).Size(24, 24)
				}
			})
			ui.Icon(c, glyph).Size(secondSize, secondSize).TextColor(blue)
		})
	}, 64, 40)
	checkPixel := func(x, y int, want ui.Color) {
		t.Helper()
		if got := tt.Image().RGBAAt(x, y); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Errorf("pixel (%d, %d) = %v, want %v", x, y, got, want)
		}
	}
	checkPixel(12, 12, red)
	checkPixel(36, 12, blue)
	showSmall = false
	secondSize = 32
	tt.Frame()
	checkPixel(12, 12, background)
	checkPixel(40, 16, blue)
	showSmall = true
	tt.Frame()
	checkPixel(12, 12, red)
	checkPixel(40, 16, blue)
}
