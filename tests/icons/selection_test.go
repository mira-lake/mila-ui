package icons_test

import (
	"bytes"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
	red, blue := s.RGB(220, 35, 42), s.RGB(30, 80, 222)
	background := s.RGB(0, 0, 0)
	showSmall := ui.NewSignal(true)
	secondSize := ui.NewSignal(float32(24))

	h := testkit.New(t, func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(s.Start), s.Background(background),
		).Children(func() {
			ui.Box().Style(s.Width(24), s.Height(24), s.TextColor(red)).Children(func() {
				ui.Show(showSmall, func() {
					ui.Icon(glyph).Style(s.Width(24), s.Height(24))
				})
			})
			ui.Icon(glyph).Style(s.Width(secondSize), s.Height(secondSize), s.AlignSelf(s.Start), s.TextColor(blue))
		})
	}, testkit.WithSize(64, 40), testkit.WithoutTheme())

	checkPixel := func(x, y int, want s.Color) {
		t.Helper()
		if got := h.Image().RGBAAt(x, y); got != (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
			t.Errorf("pixel (%d, %d) = %v, want %v", x, y, got, want)
		}
	}
	checkPixel(12, 12, red)
	checkPixel(36, 12, blue)
	showSmall.Set(false)
	secondSize.Set(32)
	h.Frame()
	checkPixel(12, 12, background)
	checkPixel(40, 16, blue)
	showSmall.Set(true)
	h.Frame()
	checkPixel(12, 12, red)
	checkPixel(40, 16, blue)
}
