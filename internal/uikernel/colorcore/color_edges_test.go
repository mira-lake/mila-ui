package colorcore

import (
	"math"
	"strings"
	"testing"
)

func TestFormatStringAndAchromaticFormatting(t *testing.T) {
	wantLabels := map[Format]string{
		FormatHex:   "Hex",
		FormatRGB:   "RGB",
		FormatHSL:   "HSL",
		FormatOKLCH: "OKLCH",
		Format(99):  "Hex",
	}
	for f, want := range wantLabels {
		if got := f.String(); got != want {
			t.Errorf("Format(%d).String() = %q, want %q", f, got, want)
		}
	}

	// Achromatic grays emit deterministic 0 hue in HSL and OKLCH.
	for _, gray := range []RGBA8{{0, 0, 0, 255}, {128, 128, 128, 255}, {255, 255, 255, 255}} {
		oklchText := FormatRGBA8(gray, FormatOKLCH)
		if parsed, err := Parse(oklchText); err != nil || !approxRGBA8(parsed.RGBA, gray, 1) {
			t.Fatalf("achromatic OKLCH %q -> (%+v, %v), want %+v", oklchText, parsed.RGBA, err, gray)
		}
		hslText := FormatRGBA8(gray, FormatHSL)
		if parsed, err := Parse(hslText); err != nil || !approxRGBA8(parsed.RGBA, gray, 2) {
			t.Fatalf("achromatic HSL %q -> (%+v, %v), want %+v", hslText, parsed.RGBA, err, gray)
		}
	}

	// Pure zero alpha formats cleanly across all 4 formats.
	zeroAlpha := RGBA8{10, 20, 30, 0}
	if got := FormatRGBA8(zeroAlpha, FormatHex); got != "#0A141E00" {
		t.Fatalf("zero alpha hex = %q", got)
	}
	if got := FormatRGBA8(zeroAlpha, FormatRGB); got != "rgb(10 20 30 / 0%)" {
		t.Fatalf("zero alpha rgb = %q", got)
	}
}

func TestNormalizeHueClampAndHSVAllSectors(t *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), 360, -360, 720, 360 - 1e-13} {
		if got := NormalizeHue(bad); got != 0 {
			t.Errorf("NormalizeHue(%v) = %v, want 0", bad, got)
		}
	}
	if got := NormalizeHue(-30); math.Abs(got-330) > 1e-9 {
		t.Fatalf("NormalizeHue(-30) = %v, want 330", got)
	}
	if got := NormalizeHue(750.5); math.Abs(got-30.5) > 1e-9 {
		t.Fatalf("NormalizeHue(750.5) = %v, want 30.5", got)
	}

	if Clamp01(math.NaN()) != 0 || Clamp01(-1) != 0 || Clamp01(0.5) != 0.5 || Clamp01(2) != 1 || Clamp01(math.Inf(1)) != 1 || Clamp01(math.Inf(-1)) != 0 {
		t.Fatal("Clamp01 boundary mismatch")
	}

	// Cover all 6 HSV hue sectors plus saturation/value/alpha normalization.
	sectors := []struct {
		h    float64
		want RGBA8
	}{
		{0, RGBA8{255, 0, 0, 255}},
		{30, RGBA8{255, 128, 0, 255}},
		{90, RGBA8{128, 255, 0, 255}},
		{150, RGBA8{0, 255, 128, 255}},
		{210, RGBA8{0, 128, 255, 255}},
		{270, RGBA8{128, 0, 255, 255}},
		{330, RGBA8{255, 0, 128, 255}},
	}
	for _, tc := range sectors {
		got := HSVA{H: tc.h, S: 1, V: 1, A: 1}.ToRGBA8()
		if !approxRGBA8(got, tc.want, 1) {
			t.Errorf("HSVA(H=%v).ToRGBA8() = %+v, want %+v", tc.h, got, tc.want)
		}
		round := FromRGBA8(got).ToRGBA8()
		if round != got {
			t.Errorf("HSV round-trip mismatch for H=%v: %+v -> %+v", tc.h, got, round)
		}
	}

	norm := HSVA{H: -90, S: 2.5, V: -0.5, A: math.NaN()}.Normalized()
	if norm.H != 270 || norm.S != 1 || norm.V != 0 || norm.A != 0 {
		t.Fatalf("Normalized = %+v", norm)
	}
}

func TestHSLARoundTripAndAllMaxChannels(t *testing.T) {
	samples := []RGBA8{
		{255, 40, 20, 255},  // hi == R
		{20, 255, 80, 200},  // hi == G
		{30, 80, 255, 128},  // hi == B
		{0, 0, 0, 255},      // black
		{255, 255, 255, 99}, // white
		{120, 120, 120, 50}, // mid gray
	}
	for _, src := range samples {
		hsla := RGBA8ToHSLA(src, 137.5)
		hsv := HSLAToHSVA(hsla)
		back := hsv.ToRGBA8()
		if !approxRGBA8(back, src, 1) {
			t.Errorf("HSLA round-trip %+v -> %+v -> %+v", src, hsla, back)
		}
		if src.R == src.G && src.G == src.B {
			if math.Abs(hsla.H-137.5) > 1e-9 || math.Abs(hsv.H-137.5) > 1e-9 {
				t.Errorf("achromatic %+v lost fallback hue: hsla=%+v hsv=%+v", src, hsla, hsv)
			}
		}
	}
	// HSLAToHSVA preserves hue at lightness extremes (L=0 and L=1).
	blackH := HSLAToHSVA(HSLA{H: 215, S: 0.8, L: 0, A: 0.5})
	if blackH.H != 215 || blackH.V != 0 || blackH.S != 0 || blackH.A != 0.5 {
		t.Fatalf("HSLAToHSVA(L=0) = %+v", blackH)
	}
	whiteH := HSLAToHSVA(HSLA{H: 310, S: 0.9, L: 1, A: 1})
	if whiteH.H != 310 || whiteH.V != 1 || whiteH.S != 0 {
		t.Fatalf("HSLAToHSVA(L=1) = %+v", whiteH)
	}
}

func TestOKLCHGamutMappingAndTransferCurves(t *testing.T) {
	// Extended-range signed sRGB transfer curve symmetry and round-trip.
	for _, x := range []float64{-0.5, -0.02, 0, 0.02, 0.04045, 0.5, 1.0, 1.4} {
		lin := srgbToLinear(x)
		back := linearToSRGB(lin)
		if math.Abs(back-x) > 1e-7 {
			t.Errorf("sRGB transfer round-trip(%v) -> %v -> %v", x, lin, back)
		}
	}

	// Boundary L/C/H cases in OKLCHToRGBA8.
	wantInf, _ := OKLCHToRGBA8(OKLCH{L: 0.7, C: oklchMapMaxChroma, H: 145, A: 1})
	cases := []struct {
		name        string
		in          OKLCH
		want        RGBA8
		wantMapped  bool
		checkApprox bool
	}{
		{"L_zero_achromatic", OKLCH{L: 0, C: 0, H: 120, A: 1}, RGBA8{0, 0, 0, 255}, false, false},
		{"L_zero_chromatic", OKLCH{L: 0, C: 0.1, H: 120, A: 1}, RGBA8{0, 0, 0, 255}, true, false},
		{"L_negative", OKLCH{L: -0.2, C: 0, H: 120, A: 0.5}, RGBA8{0, 0, 0, 128}, true, false},
		{"L_one_achromatic", OKLCH{L: 1, C: 0, H: 120, A: 1}, RGBA8{255, 255, 255, 255}, false, false},
		{"L_one_chromatic", OKLCH{L: 1, C: 0.2, H: 120, A: 1}, RGBA8{255, 255, 255, 255}, true, false},
		{"L_above_one", OKLCH{L: 1.5, C: 0, H: 120, A: 1}, RGBA8{255, 255, 255, 255}, true, false},
		{"L_nan", OKLCH{L: math.NaN(), C: 0, H: 120, A: 1}, RGBA8{0, 0, 0, 255}, false, false},
		{"C_negative", OKLCH{L: 0.5, C: -0.1, H: 120, A: 1}, RGBA8{99, 99, 99, 255}, true, true},
		{"C_nan", OKLCH{L: 0.5, C: math.NaN(), H: 120, A: 1}, RGBA8{99, 99, 99, 255}, false, true},
		{"C_inf", OKLCH{L: 0.7, C: math.Inf(1), H: 145, A: 1}, wantInf, true, false},
	}
	for _, tc := range cases {
		got, mapped := OKLCHToRGBA8(tc.in)
		if mapped != tc.wantMapped {
			t.Errorf("%s: mapped=%v, want %v (rgba=%+v)", tc.name, mapped, tc.wantMapped, got)
		}
		if tc.checkApprox {
			if !approxRGBA8(got, tc.want, 2) {
				t.Errorf("%s: got %+v, want ~%+v", tc.name, got, tc.want)
			}
		} else if got != tc.want {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.want)
		}
	}

	// Just-outside-gamut color with deltaE < JND clips directly without flagging gamutMapped.
	// Start from pure red (which sits on the sRGB gamut boundary) and nudge chroma slightly.
	redLCH := RGBA8ToOKLCH(RGBA8{255, 0, 0, 255}, 0)
	barelyOut := OKLCH{L: redLCH.L, C: redLCH.C + 0.005, H: redLCH.H, A: 1}
	gotRed, mapped := OKLCHToRGBA8(barelyOut)
	if mapped || !approxRGBA8(gotRed, RGBA8{255, 0, 0, 255}, 2) {
		t.Fatalf("barely out-of-gamut red = (%+v, mapped=%v), want (~red, false)", gotRed, mapped)
	}

	// In-gamut round-trip across primaries and midtones.
	for _, src := range []RGBA8{
		{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255},
		{255, 255, 0, 255}, {0, 255, 255, 255}, {255, 0, 255, 255},
		{64, 128, 192, 180},
	} {
		lch := RGBA8ToOKLCH(src, 0)
		back, gm := OKLCHToRGBA8(lch)
		if gm || !approxRGBA8(back, src, 1) {
			t.Errorf("OKLCH round-trip %+v -> %+v -> (%+v, gm=%v)", src, lch, back, gm)
		}
	}
}

func TestParseAnglesNoneKeywordAndMalformedInputs(t *testing.T) {
	valid := []struct {
		input       string
		want        RGBA8
		tol         int
		wantClamped bool
	}{
		{"  RGB ( 10  20  30 / 50% ) ", RGBA8{10, 20, 30, 128}, 1, false},
		{"rgb(none 128 255 / none)", RGBA8{0, 128, 255, 0}, 0, false},
		{"hsl(none none none / none)", RGBA8{0, 0, 0, 0}, 0, false},
		{"hsl(3.141592653589793rad 100% 50%)", RGBA8{0, 255, 255, 255}, 1, false},
		{"HSL(-120deg 100% 50% / 1)", RGBA8{0, 0, 255, 255}, 1, false},
		{"hsl(1e308turn 100% 50%)", RGBA8{255, 0, 0, 255}, 1, false},
		{"hsl(120 150% -10% / 2)", RGBA8{0, 0, 0, 255}, 0, true},
		{"oklch(none none none / none)", RGBA8{0, 0, 0, 0}, 0, false},
		{"oklch(0.6 50% 1.5707963rad / 0.5)", RGBA8{161, 122, 0, 128}, 2, true},
		{"oklch(0.6 25% 1.5707963rad / 0.5)", RGBA8{151, 125, 48, 128}, 2, false},
		{"oklch(-0.1 -0.2 400deg / -0.5)", RGBA8{0, 0, 0, 0}, 0, true},
		{"oklch(1.5 200% -90deg / 150%)", RGBA8{255, 255, 255, 255}, 0, true},
		{"oklch(0.5 20% 200grad / 0.25)", RGBA8{20, 115, 110, 64}, 15, false},
	}
	for _, tc := range valid {
		got, err := Parse(tc.input)
		if err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", tc.input, err)
			continue
		}
		if !approxRGBA8(got.RGBA, tc.want, tc.tol) {
			t.Errorf("Parse(%q) = %+v, want ~%+v (tol %d)", tc.input, got.RGBA, tc.want, tc.tol)
		}
		if got.Clamped != tc.wantClamped {
			t.Errorf("Parse(%q) Clamped=%v, want %v", tc.input, got.Clamped, tc.wantClamped)
		}
	}

	// Verify non-clamped percentage chroma matches equivalent 0.1 numeric chroma.
	pctGot, err := Parse("oklch(60% 25% 180deg / 50%)")
	if err != nil || pctGot.Format != FormatOKLCH || !pctGot.HasHue || pctGot.Clamped || pctGot.GamutMapped {
		t.Fatalf("Parse oklch percent chroma = (%+v, %v)", pctGot, err)
	}
	numGot, err := Parse("oklch(60% 0.1 180deg / 50%)")
	if err != nil || pctGot.RGBA != numGot.RGBA {
		t.Fatalf("oklch 25%% chroma %+v != 0.1 chroma (%+v, %v)", pctGot.RGBA, numGot.RGBA, err)
	}

	invalid := []string{
		"rgb(1 2 3",
		"rgb(   )",
		"rgb(1 2 3 / 0.5 / 0.5)",
		"rgb(1 2 3 / 0.5 0.5)",
		"rgb(1 2 3 4)",
		"rgb(1, 2, 3, 0.5, 0.5)",
		"rgb(1 2, 3, 4)",
		"rgb(1, , 3)",
		"rgb(none, 10, 20)",
		"rgb(10, 20, 30, none)",
		"rgb(10 20 30 / bad)",
		"rgb(0x10 0 0)",
		"rgb(1p2 0 0)",
		"rgb(1e309 0 0)",
		"hsl(50% 50% 50%)",
		"hsl(abcdeg 50% 50%)",
		"hsl(none, 50%, 50%)",
		"hsl(120, none, 50%)",
		"hsl(120 50% 50% / bad)",
		"hsl(120 50%)",
		"oklch(bad 0.1 120)",
		"oklch(0.5 bad 120)",
		"oklch(0.5 0.1 bad)",
		"oklch(0.5 0.1 120 / bad)",
		"oklch(0.5 0.1)",
		"#123456789",
		"12345",
	}
	for _, in := range invalid {
		if got, err := Parse(in); err == nil {
			t.Errorf("Parse(%q) succeeded with %+v, want error", in, got)
		}
	}
}

func TestContrastGradesAndCustomHighlightBranches(t *testing.T) {
	white := RGBA8{255, 255, 255, 255}
	black := RGBA8{0, 0, 0, 255}

	// GradeFail (< 3.0)
	ratio, grade, _ := Contrast(RGBA8{200, 200, 200, 255}, white, true)
	if grade != GradeFail || ratio >= 3.0 || ratio < 1.0 {
		t.Fatalf("light gray on white = (%.2f, %v), want GradeFail", ratio, grade)
	}
	// GradeAA ([4.5, 7.0))
	ratio, grade, _ = Contrast(RGBA8{110, 110, 110, 255}, white, true)
	if grade != GradeAA || ratio < 4.5 || ratio >= 7.0 {
		t.Fatalf("mid gray on white = (%.2f, %v), want GradeAA", ratio, grade)
	}

	// RelativeLuminanceFloat clamps out-of-range and NaN channels.
	if lum := RelativeLuminanceFloat(math.NaN(), -1, 0); lum != 0 {
		t.Fatalf("RelativeLuminanceFloat(NaN,-1,0) = %v, want 0", lum)
	}
	if lum := RelativeLuminanceFloat(2, 2, 2); math.Abs(lum-1) > 1e-9 {
		t.Fatalf("RelativeLuminanceFloat(2,2,2) = %v, want 1", lum)
	}

	// ResolveCustomHighlight: default minContrast on <=0 / NaN, inverted pole order, and whitePole translucent win.
	darkPole := RGBA8{24, 28, 36, 255}
	panelBg := RGBA8{20, 22, 26, 255}
	translucentDarkOverlay := RGBA8{20, 22, 26, 210}
	darkWash := RGBA8{15, 20, 45, 210}
	bg, fg := ResolveCustomHighlight(panelBg, translucentDarkOverlay, darkWash, RGBA8{}, panelBg, white, white, darkPole, 0)
	if bg != darkWash || fg != white {
		t.Fatalf("dark translucent wash = (%+v, %+v), want (darkWash, white)", bg, fg)
	}
	bg, fg = ResolveCustomHighlight(panelBg, translucentDarkOverlay, darkWash, RGBA8{}, panelBg, white, white, darkPole, math.NaN())
	if bg != darkWash || fg != white {
		t.Fatalf("NaN minContrast = (%+v, %+v), want (darkWash, white)", bg, fg)
	}
	// Inverted poles (whitePole darker than extremePole) hits the lMin > lMax swap branch.
	bg, fg = ResolveCustomHighlight(panelBg, translucentDarkOverlay, darkWash, RGBA8{}, panelBg, white, black, darkPole, 4.5)
	if bg.A == 0 || fg.A == 0 {
		t.Fatalf("inverted poles returned transparent color: (%+v, %+v)", bg, fg)
	}
}

func TestFormatOKLCHWrapsHue360(t *testing.T) {
	// FormatRGBA8(FormatOKLCH) must wrap hue values rounding to 360.0 to 0.
	cNear360 := RGBA8{R: 255, G: 0, B: 136, A: 255}
	if formatted := FormatRGBA8(cNear360, FormatOKLCH); strings.HasSuffix(formatted, " 360)") || strings.Contains(formatted, " 360 ") {
		t.Fatalf("FormatRGBA8(%+v, FormatOKLCH) = %q emitted hue 360 instead of wrapping to 0", cNear360, formatted)
	}
}
