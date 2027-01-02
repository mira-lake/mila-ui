package designcore

import (
	"math"
	"testing"
)

var srgb = Fitter[RGBA]{
	Channels: func(c RGBA) RGBA { return c },
	FromRGBA: func(c RGBA) RGBA { return c },
	WithAlpha: func(c RGBA, a uint8) RGBA {
		c.A = a
		return c
	},
}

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
		got := srgb.AdjustContrast(tc.ink, tc.bg, 4.5, tc.bg == gray(0))
		if got != tc.want || Pole(tc.bg) == tc.bg {
			t.Errorf("fit %v over %v = %v, want %v", tc.ink, tc.bg, got, tc.want)
		}
	}
	if got := srgb.AdjustContrast(gray(32), gray(0), 30, true); got != gray(255) {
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
	got := srgb.FitInk(ink, bases, true, 4.5)
	if got != (RGBA{255, 255, 255, 117}) {
		t.Fatalf("fitted translucent white = %v", got)
	}
	bases = AppendBackdrop(bases, RGBA{}, white)
	if _, ok := LuminanceLimit(bases, false, 4.5); ok {
		t.Fatal("dark ink polarity cannot meet the floor on black")
	}
	// Neither pole passes on both surfaces. Choose a passing intermediate gray.
	got = srgb.FitInk(white, bases, true, 4.5)
	if got != gray(118) || !MeetsContrast(got, bases, 4.5) {
		t.Errorf("mixed-polarity ink = %v, want %v", got, gray(118))
	}
	// Narrow mixed-polarity window between adjacent pure grays (116/117) on {0, 252}.
	var narrowBuf [2]Backdrop
	narrowBases := AppendBackdrop(AppendBackdrop(narrowBuf[:0], RGBA{}, black), RGBA{}, gray(252))
	gotNarrow := srgb.FitInk(white, narrowBases, true, 4.5)
	if !MeetsContrast(gotNarrow, narrowBases, 4.5) {
		t.Errorf("narrow mixed-polarity ink = %v failed 4.5 on {0, 252}", gotNarrow)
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
	if got := srgb.FitSolidStates(authored, false, bg, 3); got != authored {
		t.Errorf("changed passing authored states: %v", got)
	}
	for _, seed := range []RGBA{gray(0), gray(115), gray(255), {R: 250, G: 193, A: 255}} {
		states := srgb.FitSolidStates(SolidStates[RGBA]{Fill: seed}, false, bg, 3)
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
		edge := srgb.ActionBorder(fill, bg, gray(218), 3, gray(64))
		if ContrastRatio(edge, bg) < 3 || ContrastRatio(edge, gray(218)) < 3 {
			t.Errorf("border for %v = %v", fill, edge)
		}
	}
	// Light-side fill matching baseBg must still clear both baseBg and overlayBg.
	if edge := srgb.ActionBorder(gray(255), gray(255), gray(218), 3, gray(64)); ContrastRatio(edge, gray(255)) < 3 || ContrastRatio(edge, gray(218)) < 3 {
		t.Errorf("white fill border = %v failed dual-backdrop 3:1 (white=%.3f overlay=%.3f)",
			edge, ContrastRatio(edge, gray(255)), ContrastRatio(edge, gray(218)))
	}
	// Dark-side mirror: black fill matching dark baseBg with lighter dark overlayBg.
	if edge := srgb.ActionBorder(gray(0), gray(0), gray(40), 3, gray(200)); ContrastRatio(edge, gray(0)) < 3 || ContrastRatio(edge, gray(40)) < 3 {
		t.Errorf("black fill border = %v failed dual-backdrop 3:1 (black=%.3f overlay=%.3f)",
			edge, ContrastRatio(edge, gray(0)), ContrastRatio(edge, gray(40)))
	}
	// Mixed-polarity backdrops (black + white) with 3:1 require an intermediate border.
	if edge := srgb.ActionBorder(gray(255), gray(255), gray(0), 3, gray(64)); ContrastRatio(edge, gray(255)) < 3 || ContrastRatio(edge, gray(0)) < 3 {
		t.Errorf("mixed-polarity border = %v failed dual-backdrop 3:1 (white=%.3f black=%.3f)",
			edge, ContrastRatio(edge, gray(255)), ContrastRatio(edge, gray(0)))
	}
}

func TestFitSolidStatesPolaritySwitchAndSweep(t *testing.T) {
	// Light mode with ref=145, floor=3, Fill=white, Ink=black: switching ink polarity
	// must move Fill onto the chosen dark side of ref instead of stalling in the middle.
	ref := gray(145)
	got := srgb.FitSolidStates(SolidStates[RGBA]{Fill: gray(255), Ink: gray(0)}, false, ref, 3)
	for _, fill := range []RGBA{got.Fill, got.Hover, got.Pressed} {
		if ContrastRatio(fill, ref) < 3 || ContrastRatio(got.Ink, fill) < ContrastNormalText {
			t.Fatalf("ref=145 Fill=white produced failing states %+v (fill=%v refRatio=%.3f inkRatio=%.3f)",
				got, fill, ContrastRatio(fill, ref), ContrastRatio(got.Ink, fill))
		}
	}
	if got.Fill == got.Hover || got.Hover == got.Pressed {
		t.Fatalf("ref=145 Fill=white collapsed state steps: %+v", got)
	}

	// Exhaustive grayscale sweep: every (ref, Fill) pair has at least one reachable
	// pole for floor=3 and floor=4.5, so every returned state must clear both constraints.
	for _, floor := range []float64{3, ContrastNormalText} {
		for refV := 0; refV < 256; refV += 3 {
			r := gray(uint8(refV))
			dark := refV < 118
			for fillV := 0; fillV < 256; fillV += 5 {
				f := gray(uint8(fillV))
				st := srgb.FitSolidStates(SolidStates[RGBA]{Fill: f, Ink: Pole(f)}, dark, r, floor)
				for _, c := range []RGBA{st.Fill, st.Hover, st.Pressed} {
					if ContrastRatio(c, r) < floor || ContrastRatio(st.Ink, c) < ContrastNormalText {
						t.Fatalf("floor=%.1f ref=%d fill=%d failed: states=%+v bad=%v refRatio=%.3f inkRatio=%.3f",
							floor, refV, fillV, st, c, ContrastRatio(c, r), ContrastRatio(st.Ink, c))
					}
				}
			}
		}
	}
}

func TestContrastInk(t *testing.T) {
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
}

func TestNarrowInkBand(t *testing.T) {
	bases := AppendBackdrop(AppendBackdrop(nil, RGBA{}, gray(0)), RGBA{}, RGBA{251, 251, 249, 255})
	if got := srgb.FitInk(gray(255), bases, true, 4.5); !MeetsContrast(got, bases, 4.5) {
		t.Errorf("ink %v misses reachable contrast", got)
	}
}

func TestNearGrayInkChroma(t *testing.T) {
	bases := AppendBackdrop(AppendBackdrop(nil, RGBA{}, gray(0)), RGBA{}, RGBA{251, 251, 248, 255})
	got := srgb.FitInk(gray(255), bases, true, 4.5)
	if !MeetsContrast(got, bases, 4.5) || max(got.R, got.G, got.B)-min(got.R, got.G, got.B) > 8 {
		t.Errorf("want passing neutral ink, got %v", got)
	}
}

func BenchmarkNearGrayUnreachable(b *testing.B) {
	bases := []Backdrop{{luminance: 0}, {luminance: .962500000000001}}
	for b.Loop() {
		bestGrayInk(gray(255), bases, 4.5)
	}
}

func TestNearGrayContrastBoundary(t *testing.T) {
	// Construct a narrow band whose lower boundary is exactly a
	// representable color. Inverting the ratio can move it by one ULP.
	for v := uint8(93); v <= 115; v++ {
		candidate := RGBA{v, v, v + 1, 255}
		l := Luminance(candidate)
		floor := luminanceContrast(l, 0)
		bases := []Backdrop{{luminance: 0}, {luminance: (l+.05)*floor - .05 + 1e-12}}
		if got := bestGrayInk(gray(255), bases, floor); got != candidate {
			t.Errorf("got %v, want boundary color %v", got, candidate)
		}
	}
}

func TestUnreachableNearGrayKeepsBestGray(t *testing.T) {
	bases := []Backdrop{{luminance: 0}, {luminance: .962500000000001}}
	if got := bestGrayInk(gray(255), bases, 4.5); got != gray(116) {
		t.Errorf("got %v, want gray 116", got)
	}
}

func TestSolidStateOpacity(t *testing.T) {
	white := gray(255)
	for _, tc := range []struct {
		states SolidStates[RGBA]
		floor  float64
	}{
		{SolidStates[RGBA]{}, 3},
		{SolidStates[RGBA]{RGBA{}, gray(80), gray(110), white}, 0},
		{SolidStates[RGBA]{gray(60), gray(30).ScaleAlpha(.5), gray(10).ScaleAlpha(.5), white}, 3},
		{SolidStates[RGBA]{gray(60).ScaleAlpha(.6), gray(30), gray(10), white}, 3},
	} {
		got := srgb.FitSolidStates(tc.states, false, white, tc.floor)
		for _, fill := range []RGBA{got.Fill, got.Hover, got.Pressed} {
			if fill.A != 255 || ContrastRatio(got.Ink, Composite(fill, white)) < ContrastNormalText || ContrastRatio(fill, white) < tc.floor {
				t.Errorf("invalid painted fill for %v: %v", tc.states, got)
				break
			}
		}
		a, b, c := Luminance(got.Fill), Luminance(got.Hover), Luminance(got.Pressed)
		if !(a < b && b < c || a > b && b > c) {
			t.Errorf("nonmonotonic ramp %v", got)
		}
	}
}

func TestBorderTranslucentBackdropChannels(t *testing.T) {
	white, black := gray(255), gray(0)
	for _, base := range []RGBA{white.ScaleAlpha(.8), white.ScaleAlpha(0)} {
		edge := srgb.ActionBorder(white, base, black, 3, white)
		if ContrastRatio(edge, white) < 3 || ContrastRatio(edge, black) < 3 {
			t.Errorf("border %v missed one backdrop", edge)
		}
	}
}

func TestNonFiniteAndDegenerateFloorGuards(t *testing.T) {
	bases := AppendBackdrop(nil, RGBA{}, gray(128))
	ink := RGBA{128, 128, 128, 128}

	if MeetsContrast(ink, bases, math.NaN()) {
		t.Error("MeetsContrast accepted NaN floor")
	}
	if MeetsContrast(ink, nil, math.NaN()) {
		t.Error("MeetsContrast accepted NaN floor on empty backdrops")
	}

	for _, tc := range []struct {
		name     string
		lightInk bool
		floor    float64
		wantOK   bool
	}{
		{"zero-dark", false, 0, true},
		{"zero-light", true, 0, true},
		{"neg-dark", false, -5, true},
		{"neg-inf-light", true, math.Inf(-1), true},
		{"pos-inf-light", true, math.Inf(1), false},
		{"pos-inf-dark", false, math.Inf(1), false},
		{"nan-light", true, math.NaN(), false},
		{"huge-light", true, 1e308, false},
	} {
		limit, ok := LuminanceLimit(bases, tc.lightInk, tc.floor)
		if math.IsNaN(limit) || math.IsInf(limit, 0) {
			t.Errorf("LuminanceLimit(%s) returned non-finite limit=%v", tc.name, limit)
		}
		if ok != tc.wantOK {
			t.Errorf("LuminanceLimit(%s) ok=%v, want %v (limit=%v)", tc.name, ok, tc.wantOK, limit)
		}
	}

	if got := srgb.FitInk(ink, bases, true, math.NaN()); got.A != 255 {
		t.Errorf("FitInk(NaN floor) returned non-opaque %v", got)
	}
	if got := bestGrayInk(ink, bases, math.NaN()); got.A != 255 {
		t.Errorf("bestGrayInk(NaN floor) returned non-opaque %v", got)
	}
	if got := bestGrayInk(ink, bases, -1); got.A != 255 {
		t.Errorf("bestGrayInk(negative floor) returned non-opaque %v", got)
	}
}
