package designcore

import (
	"math"
	"testing"
)

func TestPaintedChannels(t *testing.T) {
	fg, bg := RGBA{255, 0, 127, 128}, RGBA{0, 255, 0, 32}
	for _, tc := range []struct {
		name string
		got  RGBA
		want RGBA
	}{
		{"mix", fg.Mix(bg, .5), RGBA{128, 128, 64, 80}},
		{"mix below zero", fg.Mix(bg, -1), fg},
		{"mix above one", fg.Mix(bg, 1.1), bg},
		{"alpha", fg.ScaleAlpha(.25), RGBA{255, 0, 127, 32}},
		{"saturated alpha", fg.ScaleAlpha(4), RGBA{255, 0, 127, 255}},
		{"transparent alpha", fg.ScaleAlpha(-1), RGBA{255, 0, 127, 0}},
		{"composite", Composite(fg, bg), RGBA{128, 127, 64, 255}},
		{"transparent foreground", Composite(RGBA{R: 222}, bg), RGBA{0, 255, 0, 255}},
		{"opaque foreground", Composite(gray(42), bg), gray(42)},
	} {
		if tc.got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, tc.got, tc.want)
		}
	}
}

func TestLuminanceAndContrast(t *testing.T) {
	for i := range 256 {
		s := float64(i) / 255
		linear := s / 12.92
		if s > .04045 {
			linear = math.Pow((s+.055)/1.055, 2.4)
		}
		v := uint8(i)
		for _, tc := range []struct {
			c RGBA
			w float64
		}{{RGBA{R: v}, .2126}, {RGBA{G: v, A: 80}, .7152}, {RGBA{B: v, A: 255}, .0722}} {
			if got := Luminance(tc.c); got != tc.w*linear {
				t.Fatalf("luminance of %v: %.17g, want %.17g", tc.c, got, tc.w*linear)
			}
		}
	}
	if got := ContrastRatio(gray(255), gray(0)); got != 21 {
		t.Errorf("contrast of white on black = %v, want 21", got)
	}
	if got := ContrastRatio(RGBA{R: 200}, gray(73)); got != 1 {
		t.Errorf("transparent contrast = %v, want 1", got)
	}
	ink := RGBA{R: 255, G: 255, B: 255, A: 128}
	if got, want := ContrastRatio(ink, gray(0)), (Luminance(gray(128))+.05)/.05; got != want {
		t.Errorf("translucent contrast = %.17g, want %.17g", got, want)
	}
	for _, tc := range []struct{ ink, bg, want RGBA }{
		{gray(0), gray(255), gray(0)},
		{gray(200), gray(255), gray(118)},
		{gray(32), gray(0), gray(117)},
	} {
		got := SRGB.AdjustContrast(tc.ink, tc.bg, 4.5, tc.bg == gray(0))
		if got != tc.want || Pole(tc.bg) == tc.bg {
			t.Errorf("fit %v over %v = %v, want %v", tc.ink, tc.bg, got, tc.want)
		}
	}
	if got := SRGB.AdjustContrast(gray(32), gray(0), 30, true); got != gray(255) {
		t.Errorf("unreachable floor: got %v, want white", got)
	}
}

func TestInkAcrossBackdrops(t *testing.T) {
	var buf [4]Backdrop
	black, white := gray(0), gray(255)
	bases := AppendBackdrop(buf[:0], RGBA{}, black)
	if got := AppendBackdrop(bases, RGBA{}, RGBA{A: 8}); len(got) != 1 {
		t.Fatal("translucent fill over unknown underlay provided a contrast sample")
	}
	// Fitting first increases alpha, preserving RGB at the minimum passing byte.
	ink := white.ScaleAlpha(.1)
	got := SRGB.FitInk(ink, bases, true, 4.5)
	if got != (RGBA{255, 255, 255, 117}) {
		t.Fatalf("fitted translucent white = %v", got)
	}
	bases = AppendBackdrop(bases, RGBA{}, white)
	if _, ok := LuminanceLimit(bases, false, 4.5); ok {
		t.Fatal("dark ink polarity cannot meet the floor on black")
	}
	// Neither pole passes on both surfaces. Choose a passing intermediate gray.
	got = SRGB.FitInk(white, bases, true, 4.5)
	if got != gray(118) || !MeetsContrast(got, bases, 4.5) {
		t.Errorf("mixed-polarity ink = %v, want %v", got, gray(118))
	}
	var layers [3]Backdrop
	washes := AppendWash(layers[:0], bases, RGBA{R: 255, A: 128})
	if len(washes) != 2 || washes[0].color != (RGBA{128, 0, 0, 255}) || washes[1].color != (RGBA{255, 127, 127, 255}) {
		t.Fatalf("composited washes = %v", washes)
	}
	if got := AppendWash(washes, bases, black); len(got) != 3 || got[2].color != black {
		t.Fatalf("opaque wash = %v", got)
	}
	if opacity := WashOpacity(white, black, white, 4.5); opacity <= 0 || opacity >= 1 || ContrastRatio(white, Composite(white.ScaleAlpha(opacity), black)) < 4.5 {
		t.Errorf("unreadable selection at wash opacity %f", opacity)
	}
}

func TestSolidStatesAndBorders(t *testing.T) {
	bg := gray(255)
	authored := SolidStates[RGBA]{gray(90), gray(70), gray(50), gray(255)}
	if got := SRGB.FitSolidStates(authored, false, bg, 3); got != authored {
		t.Errorf("changed passing authored states: %v", got)
	}
	for _, seed := range []RGBA{gray(0), gray(115), gray(255), {R: 250, G: 193, A: 255}} {
		states := SRGB.FitSolidStates(SolidStates[RGBA]{Fill: seed}, false, bg, 3)
		if states.Fill == states.Hover || states.Hover == states.Pressed {
			t.Errorf("seed %v has indistinguishable states %v", seed, states)
		}
		for _, fill := range []RGBA{states.Fill, states.Hover, states.Pressed} {
			if ContrastRatio(fill, bg) < 3 || ContrastRatio(states.Ink, fill) < 4.5 {
				t.Errorf("seed %v has unreadable states %v", seed, states)
			}
		}
	}
	for _, fill := range []RGBA{gray(20), gray(210), {R: 200, G: 14, A: 80}} {
		edge := SRGB.ActionBorder(fill, bg, gray(218), 3, gray(64))
		if ContrastRatio(edge, bg) < 3 || ContrastRatio(edge, gray(218)) < 3 {
			t.Errorf("border for %v = %v", fill, edge)
		}
	}
}

func TestConcreteRGBAHelpersParity(t *testing.T) {
	white, black := gray(255), gray(0)
	// ContrastInk matches Pole on black/white poles and breaks equal contrast in favor of light.
	for v := range 256 {
		bg := gray(uint8(v))
		if got, want := ContrastInk(bg, white, black), Pole(bg); got != want {
			t.Fatalf("ContrastInk(gray(%d), white, black) = %v, want %v", v, got, want)
		}
	}
	if got := ContrastInk(gray(128), gray(200), gray(200)); got != gray(200) {
		t.Fatalf("ContrastInk equal candidates = %v", got)
	}
	lightChoice, darkChoice := RGBA{240, 244, 248, 255}, RGBA{18, 24, 34, 255}
	if ContrastInk(gray(12), lightChoice, darkChoice) != lightChoice {
		t.Fatal("ContrastInk on dark surface should choose lightChoice")
	}
	if ContrastInk(gray(245), lightChoice, darkChoice) != darkChoice {
		t.Fatal("ContrastInk on light surface should choose darkChoice")
	}

	// FitInkRGBA must match SRGB.FitInk bit-for-bit across single, multi, and mixed-polarity backdrops.
	backdropSets := [][]Backdrop{
		AppendBackdrop(nil, RGBA{}, black),
		AppendBackdrop(nil, RGBA{}, white),
		AppendBackdrop(nil, RGBA{}, RGBA{24, 28, 36, 255}),
		AppendBackdrop(AppendBackdrop(nil, RGBA{}, RGBA{24, 28, 36, 255}), RGBA{}, RGBA{40, 48, 60, 255}),
		AppendBackdrop(AppendBackdrop(nil, RGBA{}, black), RGBA{}, white),
		AppendBackdrop(nil, RGBA{}, gray(118)),
	}
	inks := []RGBA{
		white.ScaleAlpha(.1),
		white.ScaleAlpha(.5),
		black.ScaleAlpha(.2),
		{R: 120, G: 130, B: 140, A: 180},
		{R: 220, G: 70, B: 60, A: 255},
		{R: 47, G: 107, B: 255, A: 255},
		white,
		black,
		{R: 90, G: 95, B: 100, A: 255},
	}
	floors := []float64{3.0, ContrastNormalText, 4.95, 7.0, 25.0, math.NaN()}
	for _, bgs := range backdropSets {
		for _, ink := range inks {
			for _, lightInk := range []bool{false, true} {
				for _, floor := range floors {
					got := FitInkRGBA(ink, bgs, lightInk, floor)
					want := SRGB.FitInk(ink, bgs, lightInk, floor)
					if got != want {
						t.Fatalf("FitInkRGBA(%v, len=%d, light=%v, floor=%v) = %v, want %v", ink, len(bgs), lightInk, floor, got, want)
					}
					// For reachable single-backdrop WCAG floors, verify contrast holds.
					if len(bgs) == 1 && !math.IsNaN(floor) && floor <= 4.95 {
						if ContrastRatio(Pole(bgs[0].color), bgs[0].color) >= floor && !MeetsContrast(got, bgs, floor) {
							t.Fatalf("FitInkRGBA(%v, %v, floor=%v) = %v failed contrast %.2f", ink, bgs[0].color, floor, got, ContrastRatio(got, bgs[0].color))
						}
					}
				}
			}
		}
	}
}
