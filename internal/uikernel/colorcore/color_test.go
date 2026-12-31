package colorcore

import (
	"math"
	"strings"
	"testing"
)

func TestSplitFunctionalArgsAllocations(t *testing.T) {
	for _, tc := range []struct {
		body string
		ok   bool
	}{
		{"1 2 3 / 50%", true}, {"1, 2, 3, .5", true},
		{strings.Repeat("1 ", 1024), false}, {strings.Repeat("1,", 1024), false},
	} {
		if n := testing.AllocsPerRun(20, func() {
			if _, _, _, _, ok := splitFunctionalArgs(tc.body, true); ok != tc.ok {
				t.Fatalf("accepted = %t for %q", ok, tc.body)
			}
		}); n != 0 {
			t.Errorf("split allocated %.0f times", n)
		}
	}
}

func FuzzColorContracts(f *testing.F) {
	f.Add(uint32(0x2266cccc), "rgb(1 2 3 / 50%)")
	f.Add(uint32(0), "oklch(75% 1e300 145)")
	f.Add(^uint32(0), "\xff")
	f.Fuzz(func(t *testing.T, bits uint32, input string) {
		c := RGBA8{uint8(bits >> 24), uint8(bits >> 16), uint8(bits >> 8), uint8(bits)}
		if got := FromRGBA8(c).ToRGBA8(); got != c {
			t.Fatalf("HSV round trip %v -> %v", c, got)
		}
		for _, format := range []Format{FormatHex, FormatRGB} {
			got, err := Parse(FormatRGBA8(c, format))
			if err != nil || got.RGBA != c {
				t.Fatalf("%s round trip %v -> %v, %v", format, c, got.RGBA, err)
			}
		}
		bg := RGBA8{c.B, c.R, c.G, 255}
		if ratio, _, _ := Contrast(c, bg, true); !(ratio >= 1 && ratio <= 21) {
			t.Fatalf("contrast(%v, %v) = %v", c, bg, ratio)
		}
		if got, err := Parse(input); err == nil {
			h := got.HSV
			if !(h.H >= 0 && h.H < 360 && h.S >= 0 && h.S <= 1 && h.V >= 0 && h.V <= 1 && h.A >= 0 && h.A <= 1) {
				t.Fatalf("Parse(%q) returned HSV %+v", input, h)
			}
		}
	})
}

func approxRGBA8(a, b RGBA8, tol int) bool {
	diff := func(x, y uint8) int {
		d := int(x) - int(y)
		if d < 0 {
			return -d
		}
		return d
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol && diff(a.A, b.A) <= tol
}

func TestFormatConvertsColorModels(t *testing.T) {
	opaque := RGBA8{R: 47, G: 107, B: 255, A: 255} // #2F6BFF
	if got := FormatRGBA8(opaque, FormatHex); got != "#2F6BFF" {
		t.Fatalf("Hex opaque = %q, want #2F6BFF", got)
	}
	if got := FormatRGBA8(opaque, FormatRGB); got != "rgb(47 107 255)" {
		t.Fatalf("RGB opaque = %q, want rgb(47 107 255)", got)
	}
	if got := FormatRGBA8(opaque, FormatHSL); got != "hsl(222.69 100% 59.2%)" {
		t.Fatalf("HSL opaque = %q, want hsl(222.69 100%% 59.2%%)", got)
	}
	if got := FormatRGBA8(opaque, FormatOKLCH); got != "oklch(58.1% 0.229 263.9)" {
		t.Fatalf("OKLCH opaque = %q, want oklch(58.1%% 0.229 263.9)", got)
	}

	translucent := RGBA8{R: 47, G: 107, B: 255, A: 204} // 80% alpha
	if got := FormatRGBA8(translucent, FormatHex); got != "#2F6BFFCC" {
		t.Fatalf("Hex alpha = %q, want #2F6BFFCC", got)
	}
	if got := FormatRGBA8(translucent, FormatRGB); got != "rgb(47 107 255 / 80%)" {
		t.Fatalf("RGB alpha = %q, want rgb(47 107 255 / 80%%)", got)
	}
	if got := FormatRGBA8(translucent, FormatHSL); got != "hsl(222.69 100% 59.2% / 80%)" {
		t.Fatalf("HSL alpha = %q, want hsl(222.69 100%% 59.2%% / 80%%)", got)
	}
	if got := FormatRGBA8(translucent, FormatOKLCH); got != "oklch(58.1% 0.229 263.9 / 80%)" {
		t.Fatalf("OKLCH alpha = %q, want oklch(58.1%% 0.229 263.9 / 80%%)", got)
	}
}

func TestGrayscaleAndBlackPreserveFallbackHue(t *testing.T) {
	gray := RGBA8{R: 128, G: 128, B: 128, A: 255}
	hsv := FromRGBA8WithFallback(gray, 223.5, 0.7)
	if math.Abs(hsv.H-223.5) > 1e-9 || hsv.S != 0 || math.Abs(hsv.V-128.0/255) > 1e-9 {
		t.Fatalf("gray fallback HSV = %+v, want H=223.5 S=0", hsv)
	}

	black := RGBA8{R: 0, G: 0, B: 0, A: 200}
	hsvBlack := FromRGBA8WithFallback(black, 145, 0.62)
	if math.Abs(hsvBlack.H-145) > 1e-9 || math.Abs(hsvBlack.S-0.62) > 1e-9 || hsvBlack.V != 0 {
		t.Fatalf("black fallback HSV = %+v, want H=145 S=0.62 V=0", hsvBlack)
	}
}

func TestParseAllSupportedFormats(t *testing.T) {
	cases := []struct {
		input       string
		want        RGBA8
		tol         int
		wantClamped bool
	}{
		{input: "#2f6bff", want: RGBA8{47, 107, 255, 255}},
		{input: "2F6BFF", want: RGBA8{47, 107, 255, 255}},
		{input: "#f80", want: RGBA8{255, 136, 0, 255}},
		{input: "#f80c", want: RGBA8{255, 136, 0, 204}},
		{input: "#2F6BFFCC", want: RGBA8{47, 107, 255, 204}},
		{input: "rgb(47 107 255)", want: RGBA8{47, 107, 255, 255}},
		{input: "rgb(47 107 255 / 80%)", want: RGBA8{47, 107, 255, 204}},
		{input: "rgba(47, 107, 255, 0.8)", want: RGBA8{47, 107, 255, 204}},
		{input: "rgb(100%, 0%, 50%, 50%)", want: RGBA8{255, 0, 128, 128}, tol: 1},
		{input: "rgb(300 -20 100 / 150%)", want: RGBA8{255, 0, 100, 255}, wantClamped: true},
		{input: "hsl(223 100% 59% / 80%)", want: RGBA8{46, 107, 255, 204}, tol: 2},
		{input: "hsla(0.5turn, 100%, 50%, 0.5)", want: RGBA8{0, 255, 255, 128}, tol: 1},
		{input: "hsl(200grad 100% 50%)", want: RGBA8{0, 255, 255, 255}, tol: 1},
		{input: "oklch(58.1% 0.229 263.9 / 80%)", want: RGBA8{47, 107, 255, 204}, tol: 2},
		{input: "oklch(0.581 0.229 263.9deg)", want: RGBA8{47, 107, 255, 255}, tol: 2},
		{input: "oklch(75% 0.38 145)", want: RGBA8{0, 214, 0, 255}, tol: 1, wantClamped: true},
		{input: "oklch(74% 0.34 152)", want: RGBA8{0, 208, 92, 255}, tol: 1, wantClamped: true},
		{input: "oklch(75% 1e300 145)", want: RGBA8{0, 214, 0, 255}, tol: 1, wantClamped: true},
		{input: "transparent", want: RGBA8{0, 0, 0, 0}},
		{input: "  TRANSPARENT ", want: RGBA8{0, 0, 0, 0}},
	}

	for _, tc := range cases {
		got, err := Parse(tc.input)
		if err != nil {
			t.Fatalf("Parse(%q) unexpected error: %v", tc.input, err)
		}
		if !approxRGBA8(got.RGBA, tc.want, tc.tol) {
			t.Fatalf("Parse(%q) = %+v, want %+v (tol %d)", tc.input, got.RGBA, tc.want, tc.tol)
		}
		if got.Clamped != tc.wantClamped {
			t.Fatalf("Parse(%q) Clamped = %v, want %v", tc.input, got.Clamped, tc.wantClamped)
		}
	}
}

func TestAll256AlphaValuesRoundTripLosslessly(t *testing.T) {
	formats := []Format{FormatHex, FormatRGB, FormatHSL, FormatOKLCH}
	for a := range 256 {
		src := RGBA8{R: 47, G: 107, B: 255, A: uint8(a)}
		for _, f := range formats {
			text := FormatRGBA8(src, f)
			parsed, err := Parse(text)
			if err != nil {
				t.Fatalf("alpha=%d format=%s text=%q parse error: %v", a, f, text, err)
			}
			if parsed.RGBA.A != uint8(a) {
				t.Fatalf("alpha=%d format=%s text=%q round-trip A=%d, want %d", a, f, text, parsed.RGBA.A, a)
			}
			if f == FormatHex || f == FormatRGB {
				if parsed.RGBA != src {
					t.Fatalf("alpha=%d format=%s text=%q round-trip RGBA=%+v, want %+v", a, f, text, parsed.RGBA, src)
				}
			}
			if parsed.Clamped {
				t.Fatalf("alpha=%d format=%s text=%q unexpectedly flagged Clamped=true", a, f, text)
			}
		}
	}
}

func TestParseAchromaticHuePreservation(t *testing.T) {
	got, err := Parse("hsl(280 0% 50%)")
	if err != nil {
		t.Fatalf("Parse achromatic HSL: %v", err)
	}
	if !got.HasHue || math.Abs(got.HSV.H-280) > 1e-6 {
		t.Fatalf("achromatic HSL lost hue: %+v", got)
	}

	noneHue, err := Parse("oklch(60% 0 none)")
	if err != nil {
		t.Fatalf("Parse oklch none hue: %v", err)
	}
	if noneHue.HasHue {
		t.Fatalf("oklch none hue should report HasHue=false: %+v", noneHue)
	}
}

func TestParseRejectsInvalidInputs(t *testing.T) {
	bad := []string{
		"",
		"   ",
		"#12",
		"#12345",
		"#1234567",
		"#GGGGGG",
		"rgb()",
		"rgb(10 20)",
		"rgb(10, 20, 50%)", // mixed number and percent in legacy comma mode
		"rgb(10, 20, 30 / 50%)",
		"rgb(10 20 30 /)",
		"rgb(NaN 0 0)",
		"rgb(Inf 0 0)",
		"rgb(1_0 20 30)",
		"hsl(120 50 50%)", // missing % on saturation
		"oklch(50%, 0.1, 200)",
		"cmyk(0 100% 100% 0)",
	}
	for _, input := range bad {
		if got, err := Parse(input); err == nil {
			t.Fatalf("Parse(%q) succeeded with %+v; want error", input, got)
		}
	}
}

func TestContrastCompositingAndUnknownBackground(t *testing.T) {
	// Unknown background must never fabricate a WCAG grade.
	ratio, grade, _ := Contrast(RGBA8{47, 107, 255, 255}, RGBA8{}, false)
	if grade != GradeUnknown || ratio != 0 {
		t.Fatalf("missing background = (%v, %v), want GradeUnknown", ratio, grade)
	}
	// Translucent background has an unknown backdrop behind it.
	ratio, grade, _ = Contrast(RGBA8{47, 107, 255, 255}, RGBA8{255, 255, 255, 128}, true)
	if grade != GradeUnknown || ratio != 0 {
		t.Fatalf("translucent background = (%v, %v), want GradeUnknown", ratio, grade)
	}

	// #2F6BFF at 80% alpha over #FFFFFF has a 3.27:1 contrast ratio, meeting AA for large text.
	ratio, grade, comp := Contrast(RGBA8{47, 107, 255, 204}, RGBA8{255, 255, 255, 255}, true)
	if math.Abs(ratio-3.27) > 0.02 || grade != GradeAALarge {
		t.Fatalf("#2F6BFFCC on white = (%.2f, %v), want (3.27, GradeAALarge)", ratio, grade)
	}
	if !approxRGBA8(comp, RGBA8{89, 137, 255, 255}, 1) {
		t.Fatalf("composited = %+v, want ~{89, 137, 255, 255}", comp)
	}

	// Pure black on pure white = 21:1 AAA.
	ratio, grade, _ = Contrast(RGBA8{0, 0, 0, 255}, RGBA8{255, 255, 255, 255}, true)
	if math.Abs(ratio-21.0) > 1e-6 || grade != GradeAAA {
		t.Fatalf("black on white = (%.2f, %v), want (21.00, GradeAAA)", ratio, grade)
	}
}

func TestResolveCustomHighlight(t *testing.T) {
	white := RGBA8{255, 255, 255, 255}
	black := RGBA8{0, 0, 0, 255}
	darkPole := RGBA8{24, 28, 36, 255}
	panelBg := RGBA8{245, 246, 248, 255}
	opaqueOverlay := panelBg
	translucentOverlay := RGBA8{245, 246, 248, 220}
	veryTranslucentOverlay := RGBA8{245, 246, 248, 80}
	fallbackBg := RGBA8{230, 232, 236, 255}
	fallbackFg := darkPole

	// Both highlight colors zero-alpha -> preserves fallback pair.
	bg, fg := ResolveCustomHighlight(panelBg, opaqueOverlay, RGBA8{}, RGBA8{}, fallbackBg, fallbackFg, white, darkPole, 4.5)
	if bg != fallbackBg || fg != fallbackFg {
		t.Fatalf("zero highlight = (%+v, %+v), want fallback", bg, fg)
	}

	// Explicit text without background keeps fallbackBg and uses hText.
	customText := RGBA8{10, 90, 200, 255}
	bg, fg = ResolveCustomHighlight(panelBg, opaqueOverlay, RGBA8{}, customText, fallbackBg, fallbackFg, white, darkPole, 4.5)
	if bg != fallbackBg || fg != customText {
		t.Fatalf("text-only highlight = (%+v, %+v)", bg, fg)
	}

	// Explicit opaque bg + explicit text returned verbatim.
	customBg := RGBA8{20, 40, 120, 255}
	bg, fg = ResolveCustomHighlight(panelBg, opaqueOverlay, customBg, customText, fallbackBg, fallbackFg, white, darkPole, 4.5)
	if bg != customBg || fg != customText {
		t.Fatalf("explicit bg+text = (%+v, %+v)", bg, fg)
	}

	// Opaque dark bg without hText selects whitePole (>= 4.5:1).
	bg, fg = ResolveCustomHighlight(panelBg, opaqueOverlay, customBg, RGBA8{}, fallbackBg, fallbackFg, white, darkPole, 4.5)
	if bg != customBg || fg != white || contrastRatio8(fg, bg) < 4.5 {
		t.Fatalf("opaque dark auto-ink = (%+v, %+v) ratio=%.2f", bg, fg, contrastRatio8(fg, bg))
	}

	// Opaque mid-tone bg where soft darkPole falls below 4.5:1 escalates to pure black.
	midLight := RGBA8{125, 125, 125, 255}
	softDark := RGBA8{70, 70, 70, 255}
	bg, fg = ResolveCustomHighlight(panelBg, opaqueOverlay, midLight, RGBA8{}, fallbackBg, fallbackFg, white, softDark, 4.5)
	if bg != midLight || fg != black || contrastRatio8(fg, bg) < 4.5 {
		t.Fatalf("opaque mid-tone escalation = (%+v, %+v) ratio=%.2f", bg, fg, contrastRatio8(fg, bg))
	}

	// Translucent bg over mostly-opaque translucent panel where darkPole clears >= 4.5:1
	// across the entire [black..white] host backdrop interval keeps bg translucent.
	lightWash := RGBA8{255, 255, 200, 200}
	bg, fg = ResolveCustomHighlight(panelBg, translucentOverlay, lightWash, RGBA8{}, fallbackBg, fallbackFg, white, darkPole, 4.5)
	if bg != lightWash || bg.A != 200 || fg != darkPole {
		t.Fatalf("safe translucent highlight = (%+v, %+v), want translucent bg + darkPole", bg, fg)
	}

	// Translucent bg over very translucent panel where no single ink clears >= 4.5:1
	// across both black and white host backdrops promotes bg to opaque composite over panelBg.
	subtleWash := RGBA8{128, 128, 128, 90}
	bg, fg = ResolveCustomHighlight(panelBg, veryTranslucentOverlay, subtleWash, RGBA8{}, fallbackBg, fallbackFg, white, darkPole, 4.5)
	if bg.A != 255 || bg != compositeRGBA8(subtleWash, panelBg) || contrastRatio8(fg, bg) < 4.5 {
		t.Fatalf("unsafe translucent promotion = (%+v, %+v) ratio=%.2f", bg, fg, contrastRatio8(fg, bg))
	}
}
