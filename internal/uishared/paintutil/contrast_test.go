package paintutil

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestFitInk(t *testing.T) {
	white, black := ui.RGB(255, 255, 255), ui.RGB(0, 0, 0)
	blue := ui.Hex("#71c1f7")
	for _, tc := range []struct {
		name                          string
		preferred, backdrop, fallback ui.Color
		floor                         float64
		want                          ui.Color
	}{
		{"passing alpha preserved", black.Alpha(.9), white, black, 4.5, black.Alpha(.9)},
		{"weak alpha repaired", black.Alpha(.1), white, black, 4.5, black},
		{"hue preserved", blue, white, black, 4.5, ui.Color{}},
		{"fallback endpoint", blue, white, ui.Hex("#405267"), 4.5, ui.Color{}},
		{"unreachable floor", blue, ui.Hex("#777777"), black, 7, black},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := FitInk(tc.preferred, tc.backdrop, tc.floor, tc.fallback)
			if tc.want.A != 0 {
				if got != tc.want {
					t.Fatalf("FitInk = %v, want %v", got, tc.want)
				}
			} else if theme.ContrastRatio(got, tc.backdrop) < tc.floor || !(got.R < got.G && got.G < got.B) {
				t.Fatalf("FitInk = %v, want a readable blue", got)
			}
		})
	}
}

func TestFitAnimatedInk(t *testing.T) {
	off, on := ui.Hex("#d4e2ef"), ui.Hex("#202d3c")
	dark, light := ui.RGB(0, 0, 0), ui.RGB(255, 255, 255)
	for _, tc := range []struct{ surface, want ui.Color }{{dark, off}, {light, on}} {
		if got := FitAnimatedInk(tc.surface, off, on, 4.5); got != tc.want {
			t.Errorf("FitAnimatedInk on %v = %v, want %v", tc.surface, got, tc.want)
		}
	}
	var corrected bool
	for i := range 256 {
		surface := dark.Mix(light, float32(i)/255)
		ink := FitAnimatedInk(surface, off, on, 4.5)
		if theme.ContrastRatio(ink, surface) < 4.5 {
			t.Fatalf("animated ink %v fails on %v", ink, surface)
		}
		corrected = corrected || (ink != off && ink != on)
	}
	if !corrected {
		t.Fatal("animation samples did not exercise the low-contrast crossover")
	}
}

func TestApplyInverseFloating(t *testing.T) {
	for _, tc := range []struct {
		name        string
		mode        theme.AppearanceMode
		lowContrast bool
	}{
		{"light", theme.AppearanceLight, false},
		{"dark", theme.AppearanceDark, false},
		{"OLED", theme.AppearanceBlack, false},
		{"matching faces", theme.AppearanceBlack, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tok := theme.NewAppearance(theme.AppearanceOptions{Mode: tc.mode}).Tokens()
			if tc.lowContrast {
				tok.Surface.Inverse = tok.Surface.Canvas
			} else if ratio := theme.ContrastRatio(tok.Surface.Inverse, tok.Surface.Canvas); ratio < theme.ContrastNonText {
				t.Fatalf("inverse face contrast = %.2f:1", ratio)
			}
			render := func(style func(ui.Element)) *ui.Tester {
				return ui.NewTester(func(c *ui.Context) {
					ui.Box(c).Fill().Background(tok.Surface.Canvas).Center().Children(func() {
						el := ui.Box(c).Size(60, 36).Center().Children(func() { ui.Text(c, "Ink") })
						style(el)
					})
				}, 100, 72)
			}
			got := render(func(el ui.Element) { ApplyInverseFloating(tok, el) }).Image()
			want := render(func(el ui.Element) {
				tok.Shadow.Card.Apply(el.Background(tok.Surface.Inverse).TextColor(tok.Text.OnInverse))
				if tc.lowContrast {
					el.Border(theme.BorderWidthBase, tok.Border.Floating)
				}
			}).Image()
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Fatal("inverse floating paint differs from its paired face, ink, shadow, and border")
			}
			if tc.mode == theme.AppearanceBlack && got.RGBAAt(20, 36) == got.RGBAAt(19, 36) {
				t.Fatal("black floating surface has no visible boundary")
			}
		})
	}
}

func TestTransparentGradientStopKeepsHue(t *testing.T) {
	red, white := ui.RGB(255, 0, 0), ui.RGB(255, 255, 255)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(white).Children(func() {
			ui.Box(c).Fill().LinearGradient(ui.LinearGradient{From: red, To: ui.Transparent, Angle: 90})
		})
	}, 101, 20)
	img := tt.Image()
	// Halfway across, premultiplied alpha blends pure red at half opacity.
	// Interpolating the transparent endpoint's RGB would instead darken red.
	got := img.RGBAAt(50, 10)
	if got.R != 255 || got.G != got.B || got.G < 124 || got.G > 132 || got.A != 255 {
		t.Errorf("gradient midpoint = %v, want about %v", got, color.RGBA{R: 255, G: 128, B: 128, A: 255})
	}
}
