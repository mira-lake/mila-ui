package paintutil

import (
	"bytes"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestContrastSwatchKeepsTheMeasuredAccentWhenInactive(t *testing.T) {
	ui.TakeTurn(t)
	native := *ui.LightTheme()
	native.Accent = s.Hex("#1862a9")
	native.InactiveAccent = s.Hex("#808080")
	tokens := ui.NewSignal(theme.TokensPtrFor(&native))
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(&native)
		ContrastSwatch(tokens, func(tok *theme.Tokens) (s.Color, s.Color, s.Color) {
			return s.Palette.Accent, tok.Native.Accent, tok.Border.Subtle
		})
	}, 14, 14)
	t.Cleanup(tt.Close)
	for _, active := range []bool{true, false, true} {
		tt.SetWindowActive(active)
		tt.Frame()
		img := tt.Image()
		accent := tokens.Peek().Native.Accent.SRGB()
		want := color.RGBA{R: accent.R, G: accent.G, B: accent.B, A: 255}
		if left, right := img.RGBAAt(3, 7), img.RGBAAt(10, 7); left != want || right != want {
			t.Fatalf("active=%v: backdrop %v and composite %v should both match %v", active, left, right, want)
		}
	}
}

func TestFitInk(t *testing.T) {
	white, black := s.RGB(255, 255, 255), s.RGB(0, 0, 0)
	blue := s.Hex("#71c1f7")
	for _, tc := range []struct {
		name                          string
		preferred, backdrop, fallback s.Color
		floor                         float64
		want                          s.Color
	}{
		{"passing alpha preserved", black.Alpha(.9), white, black, 4.5, black.Alpha(.9)},
		{"weak alpha repaired", black.Alpha(.1), white, black, 4.5, black},
		{"hue preserved", blue, white, black, 4.5, s.Color{}},
		{"fallback endpoint", blue, white, s.Hex("#405267"), 4.5, s.Color{}},
		{"unreachable floor", blue, s.Hex("#777777"), black, 7, black},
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
	off, on := s.Hex("#d4e2ef"), s.Hex("#202d3c")
	dark, light := s.RGB(0, 0, 0), s.RGB(255, 255, 255)
	for _, tc := range []struct{ surface, want s.Color }{{dark, off}, {light, on}} {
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

func TestInverseFloatingStyle(t *testing.T) {
	ui.TakeTurn(t)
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
			render := func(attr s.Attr) *ui.Tester {
				return ui.NewTester(func() {
					ui.Box().Style(s.Size(s.Fill), s.Background(tok.Surface.Canvas), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Box().Style(s.Size(60, 36), s.Align(s.Center), s.Justify(s.Center), attr).Children(func() {
							ui.Text("Ink")
						})
					})
				}, 100, 72)
			}
			gotTester := render(InverseFloatingStyle(tok))
			defer gotTester.Close()
			got := gotTester.Image()

			wantBorder := s.Attr{}
			if tc.lowContrast {
				wantBorder = s.Of(s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Floating))
			}
			wantTester := render(s.Of(
				s.Background(tok.Surface.Inverse),
				s.TextColor(tok.Text.OnInverse),
				tok.Shadow.Card.Attr(),
				wantBorder,
			))
			defer wantTester.Close()
			want := wantTester.Image()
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
	ui.TakeTurn(t)
	red, white := s.RGB(255, 0, 0), s.RGB(255, 255, 255)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Size(s.Fill), s.Background(white)).Children(func() {
			ui.Box().Style(s.Size(s.Fill), ui.GradientFill(ui.LinearGradient{From: red, To: s.Transparent, Angle: 90}))
		})
	}, 101, 20)
	t.Cleanup(tt.Close)
	img := tt.Image()
	// Halfway across, premultiplied alpha blends pure red at half opacity.
	// Interpolating the transparent endpoint's RGB would instead darken red.
	got := img.RGBAAt(50, 10)
	if got.R != 255 || got.G != got.B || got.G < 124 || got.G > 132 || got.A != 255 {
		t.Errorf("gradient midpoint = %v, want about %v", got, color.RGBA{R: 255, G: 128, B: 128, A: 255})
	}
}
