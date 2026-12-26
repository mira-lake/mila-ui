package colorcore

import (
	"math"
	"strings"
	"testing"
)

func TestResolveCustomHighlightOffWhiteThemePoles(t *testing.T) {
	white := RGBA8{255, 255, 255, 255}
	black := RGBA8{0, 0, 0, 255}
	offWhite := RGBA8{0xF0, 0xF0, 0xF0, 255}
	darkTheme := RGBA8{0x18, 0x18, 0x18, 255}
	fallbackBg := RGBA8{230, 232, 236, 255}

	// Opaque highlight where neither off-white nor darkTheme clears 4.5:1 must
	// escalate to pure white (4.74:1) rather than pure black (4.43:1).
	midGray := RGBA8{0x73, 0x73, 0x73, 255}
	bg, fg := ResolveCustomHighlight(white, white, midGray, RGBA8{}, fallbackBg, darkTheme, offWhite, darkTheme, 4.5)
	if bg != midGray {
		t.Fatalf("opaque mid-gray bg = %+v, want %+v", bg, midGray)
	}
	if ratio := contrastRatio8(fg, bg); fg != white || ratio < 4.5 {
		t.Fatalf("opaque mid-gray fg = %+v (ratio=%.3f), want pure white (>=4.5)", fg, ratio)
	}

	// Translucent highlight over a transparent overlay must validate contrast
	// against real opaque black and pure white host endpoints, not offWhite.
	transOverlay := RGBA8{0, 0, 0, 0}
	translucentBlack := RGBA8{0, 0, 0, 142}
	bg, fg = ResolveCustomHighlight(white, transOverlay, translucentBlack, RGBA8{}, fallbackBg, darkTheme, offWhite, darkTheme, 4.5)
	for _, host := range []RGBA8{black, white} {
		surface := compositeRGBA8(bg, compositeRGBA8(transOverlay, host))
		if bg.A == 255 {
			surface = bg
		}
		if ratio := contrastRatio8(fg, surface); ratio < 4.5 {
			t.Fatalf("translucent highlight against host %+v: bg=%+v fg=%+v surface=%+v ratio=%.3f < 4.5",
				host, bg, fg, surface, ratio)
		}
	}

	// Unachievable target (20:1 on mid-gray) returns the best achievable extreme pole.
	bg, fg = ResolveCustomHighlight(white, white, midGray, RGBA8{}, fallbackBg, darkTheme, offWhite, darkTheme, 20.0)
	if bg != midGray || fg != contrastPole8(midGray) {
		t.Fatalf("unachievable target = (%+v, %+v), want (%+v, %+v)", bg, fg, midGray, contrastPole8(midGray))
	}
}

func TestParseLargeAngleTurnAndGradPrecision(t *testing.T) {
	cases := []struct {
		input   string
		wantHue float64
		wantRGB RGBA8
	}{
		{"hsl(1000000000000001turn 100% 50%)", 0, RGBA8{255, 0, 0, 255}},
		{"hsl(-1000000000000001turn 100% 50%)", 0, RGBA8{255, 0, 0, 255}},
		{"hsl(1000000000000001.5turn 100% 50%)", 180, RGBA8{0, 255, 255, 255}},
		{"hsl(4000000000000000grad 100% 50%)", 0, RGBA8{255, 0, 0, 255}},
		{"hsl(-4000000000000000grad 100% 50%)", 0, RGBA8{255, 0, 0, 255}},
	}
	for _, tc := range cases {
		got, err := Parse(tc.input)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected error: %v", tc.input, err)
		}
		if math.Abs(got.ExplicitHue-tc.wantHue) > 1e-6 || got.RGBA != tc.wantRGB {
			t.Fatalf("Parse(%q) = (hue=%v rgba=%+v), want (hue=%v rgba=%+v)",
				tc.input, got.ExplicitHue, got.RGBA, tc.wantHue, tc.wantRGB)
		}
	}

	oklchPos, err := Parse("oklch(60% 0.15 1000000000000001turn)")
	if err != nil || math.Abs(oklchPos.ExplicitHue) > 1e-6 {
		t.Fatalf("Parse large turn oklch = (%+v, %v), want ExplicitHue=0", oklchPos, err)
	}
	oklchNeg, err := Parse("oklch(60% 0.15 -1000000000000001turn)")
	if err != nil || math.Abs(oklchNeg.ExplicitHue) > 1e-6 {
		t.Fatalf("Parse negative large turn oklch = (%+v, %v), want ExplicitHue=0", oklchNeg, err)
	}
	if oklchPos.RGBA != oklchNeg.RGBA {
		t.Fatalf("positive vs negative integer turns differed: %+v vs %+v", oklchPos.RGBA, oklchNeg.RGBA)
	}
}

func TestParseRejectsIncompleteDecimalNumbers(t *testing.T) {
	bad := []string{
		"rgb(1. 2 3)",
		"rgb(1.e2 2 3)",
		"rgb(1.E-1 2 3)",
		"rgb(1 2 3 / 1.)",
		"rgb(1 2 3 / 50.%)",
		"hsl(1.deg 50% 50%)",
		"hsl(1. 50% 50%)",
		"hsl(120 50.% 50%)",
		"oklch(0.5 0.1 120.deg)",
		"oklch(50.% 0.1 120)",
	}
	for _, in := range bad {
		if got, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) succeeded with %+v, want error", in, got)
		}
	}

	good := []struct {
		input string
		want  RGBA8
	}{
		{"rgb(.5 2 3)", RGBA8{1, 2, 3, 255}},
		{"rgb(1e2 2 3)", RGBA8{100, 2, 3, 255}},
		{"rgb(1.2E+2 2 3)", RGBA8{120, 2, 3, 255}},
		{"rgb(1.2E-1 2 3)", RGBA8{0, 2, 3, 255}},
		{"hsl(.5turn 100% 50%)", RGBA8{0, 255, 255, 255}},
	}
	for _, tc := range good {
		got, err := Parse(tc.input)
		if err != nil || !approxRGBA8(got.RGBA, tc.want, 1) {
			t.Errorf("Parse(%q) = (%+v, %v), want ~%+v", tc.input, got.RGBA, err, tc.want)
		}
	}
}

func TestParseRejectsNonASCIIFoldedNames(t *testing.T) {
	bad := []string{
		"h\u017fl(120 100% 50%)",
		"h\u017fla(120 100% 50% / 1)",
		"o\u212alch(60% 0.1 120)",
		"tran\u017fparent",
	}
	for _, in := range bad {
		if got, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) succeeded with %+v, want error", in, got)
		}
	}
}

func TestParseOKLCHChromaticAndAchromaticFallbackHue(t *testing.T) {
	// Chromatic OKLCH uses quantized RGB hue directly and sets HasHue=true.
	chrom, err := Parse("oklch(60% 0.15 145)")
	if err != nil || !chrom.HasHue || math.Abs(chrom.HSV.H-FromRGBA8(chrom.RGBA).H) > 1e-9 {
		t.Fatalf("chromatic oklch = (%+v, %v)", chrom, err)
	}

	// Explicit-hue achromatic gray preserves probe hue and sets HasHue=true.
	probe, _ := OKLCHToRGBA8(OKLCH{L: 0.65, C: 0.08, H: 210, A: 1})
	wantProbeH := FromRGBA8(probe).H
	gray, err := Parse("oklch(60% 0 210)")
	if err != nil || !gray.HasHue || math.Abs(gray.HSV.H-wantProbeH) > 1e-9 {
		t.Fatalf("explicit gray oklch = (%+v, %v), want HSV.H=%v", gray, err, wantProbeH)
	}

	// Tiny non-zero chroma that quantizes to R==G==B still preserves probe hue.
	tiny, err := Parse("oklch(60% 0.0002 210)")
	if err != nil || tiny.RGBA.R != tiny.RGBA.G || tiny.RGBA.G != tiny.RGBA.B {
		t.Fatalf("expected tiny-chroma oklch to quantize gray, got (%+v, %v)", tiny, err)
	}
	if !tiny.HasHue || math.Abs(tiny.HSV.H-wantProbeH) > 1e-9 {
		t.Fatalf("tiny-chroma gray lost probe hue: got %+v, want HSV.H=%v", tiny, wantProbeH)
	}

	// Missing hue ("none") on achromatic gray reports HasHue=false and H=0.
	noneGray, err := Parse("oklch(60% 0 none)")
	if err != nil || noneGray.HasHue || noneGray.HSV.H != 0 {
		t.Fatalf("none gray oklch = (%+v, %v)", noneGray, err)
	}
}

func TestHSVAndHSLHueParity(t *testing.T) {
	samples := []RGBA8{
		{255, 0, 0, 255},
		{0, 255, 0, 255},
		{0, 0, 255, 255},
		{255, 255, 0, 255},
		{0, 255, 255, 255},
		{255, 0, 255, 255},
		{180, 180, 40, 200},
		{40, 180, 180, 200},
		{180, 40, 180, 200},
		{0, 0, 0, 255},
		{128, 128, 128, 255},
		{255, 255, 255, 255},
	}
	for _, c := range samples {
		hsv := FromRGBA8WithFallback(c, 213.5, 0.4)
		hsl := RGBA8ToHSLA(c, 213.5)
		if math.Abs(hsv.H-hsl.H) > 1e-9 {
			t.Errorf("hue mismatch for %+v: hsv=%v hsl=%v", c, hsv.H, hsl.H)
		}
	}
}

func TestParseOKLCHSubJNDVsPerceptualGamutMapping(t *testing.T) {
	// Barely outside sRGB (clipped deltaE < JND 0.02): clips directly without
	// setting GamutMapped or Clamped.
	mild, err := Parse("oklch(62.8% .263 29.2)")
	if err != nil {
		t.Fatalf("Parse mild out-of-gamut: %v", err)
	}
	if !approxRGBA8(mild.RGBA, RGBA8{255, 0, 0, 255}, 1) || mild.GamutMapped || mild.Clamped {
		t.Fatalf("mild out-of-gamut = %+v, want (~red, GamutMapped=false, Clamped=false)", mild)
	}

	// Clearly outside sRGB (requires perceptual chroma reduction): sets both.
	wide, err := Parse("oklch(75% 0.38 145)")
	if err != nil {
		t.Fatalf("Parse wide out-of-gamut: %v", err)
	}
	if !wide.GamutMapped || !wide.Clamped {
		t.Fatalf("wide out-of-gamut = %+v, want GamutMapped=true and Clamped=true", wide)
	}
}

func TestParseLongInputsZeroAlloc(t *testing.T) {
	longFn := strings.Repeat("A", 1<<20) + "(1 2 3)"
	if allocs := testing.AllocsPerRun(5, func() {
		if _, err := Parse(longFn); err == nil {
			t.Fatal("expected long unknown function to fail")
		}
	}); allocs != 0 {
		t.Errorf("long unknown function allocated %.0f times, want 0", allocs)
	}

	longNum := "rgb(" + strings.Repeat("0", 1<<20) + "1E0 0 0)"
	if allocs := testing.AllocsPerRun(5, func() {
		got, err := Parse(longNum)
		if err != nil || got.RGBA != (RGBA8{1, 0, 0, 255}) {
			t.Fatalf("Parse long numeric token = (%+v, %v), want {1 0 0 255}", got.RGBA, err)
		}
	}); allocs != 0 {
		t.Errorf("long numeric token allocated %.0f times, want 0", allocs)
	}
}

func BenchmarkParseLongFunctionReject(b *testing.B) {
	input := strings.Repeat("A", 1<<20) + "(1 2 3)"
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = Parse(input)
	}
}

func BenchmarkParseLongNumericToken(b *testing.B) {
	input := "rgb(" + strings.Repeat("0", 1<<20) + "1E0 0 0)"
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		_, _ = Parse(input)
	}
}

func BenchmarkParseChromaticOKLCH(b *testing.B) {
	b.ReportAllocs()
	for b.Loop() {
		_, _ = Parse("oklch(58.1% 0.229 263.9 / 80%)")
	}
}

func BenchmarkOKLCHGamutMap(b *testing.B) {
	in := OKLCH{L: 0.75, C: 0.38, H: 145, A: 1}
	b.ReportAllocs()
	for b.Loop() {
		_, _ = OKLCHToRGBA8(in)
	}
}
