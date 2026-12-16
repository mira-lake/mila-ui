package colorcore

import (
	"math"
	"testing"
)

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func FuzzParseAndFormatInvariants(f *testing.F) {
	f.Add("#2F6BFF")
	f.Add("#f80c")
	f.Add("transparent")
	f.Add("rgb(47 107 255 / 80%)")
	f.Add("rgba(10, 20, 30, 0.5)")
	f.Add("hsl(223deg 100% 59% / 80%)")
	f.Add("hsla(0.5turn, 50%, 50%, 50%)")
	f.Add("oklch(58.1% 0.229 263.9 / 80%)")
	f.Add("oklch(0.5 50% none / none)")
	f.Add("rgb(none 100% -20 / 150%)")
	f.Add("oklch(75% 1e300 1e308turn)")
	f.Add("rgb(1 2 3 / 0.5 / 0.5)")
	f.Add("\x00\xff")

	f.Fuzz(func(t *testing.T, input string) {
		got, err := Parse(input)
		if err != nil {
			return
		}
		h := got.HSV
		if !isFinite64(h.H) || !isFinite64(h.S) || !isFinite64(h.V) || !isFinite64(h.A) ||
			h.H < 0 || h.H >= 360 || h.S < 0 || h.S > 1 || h.V < 0 || h.V > 1 || h.A < 0 || h.A > 1 {
			t.Fatalf("Parse(%q) returned invalid HSV %+v", input, h)
		}
		if !isFinite64(got.ExplicitHue) || got.ExplicitHue < 0 || got.ExplicitHue >= 360 {
			t.Fatalf("Parse(%q) returned invalid ExplicitHue %v", input, got.ExplicitHue)
		}

		for _, format := range []Format{FormatHex, FormatRGB, FormatHSL, FormatOKLCH} {
			formatted := FormatRGBA8(got.RGBA, format)
			reparsed, rerr := Parse(formatted)
			if rerr != nil {
				t.Fatalf("FormatRGBA8(%+v, %s) = %q failed to re-parse: %v", got.RGBA, format, formatted, rerr)
			}
			if (format == FormatHex || format == FormatRGB) && reparsed.RGBA != got.RGBA {
				t.Fatalf("%s round-trip mismatch: %+v -> %q -> %+v", format, got.RGBA, formatted, reparsed.RGBA)
			}
		}
	})
}

func FuzzColorSpacesAndContrast(f *testing.F) {
	f.Add(223.0, 0.8, 0.9, 0.5, 0.2, 0.8, uint32(0x2F6BFFFF), uint32(0xFFFFFFFF), uint32(0xF5F6F8FF), uint32(0xF5F6F8C0), 4.5)
	f.Add(math.NaN(), math.Inf(1), math.Inf(-1), math.NaN(), math.Inf(1), math.NaN(), uint32(0), uint32(0), uint32(0), uint32(0), math.NaN())
	f.Add(-720.0, -5.0, 5.0, 1.5, -0.5, -1.0, uint32(0xFFFFFFFF), uint32(0x000000FF), uint32(0x101010FF), uint32(0x10101080), -3.0)
	f.Add(359.9999999999999, 0.0, 0.0, 0.0, 1e300, 1.0, uint32(0x80808080), uint32(0x202020FF), uint32(0x808080FF), uint32(0x80808040), 7.0)

	unpack := func(bits uint32) RGBA8 {
		return RGBA8{uint8(bits >> 24), uint8(bits >> 16), uint8(bits >> 8), uint8(bits)}
	}

	f.Fuzz(func(t *testing.T, h, s, v, l, c, a float64, fgBits, bgBits, panelBits, overlayBits uint32, minContrast float64) {
		nh := NormalizeHue(h)
		if !isFinite64(nh) || nh < 0 || nh >= 360 {
			t.Fatalf("NormalizeHue(%v) = %v", h, nh)
		}
		if c01 := Clamp01(a); !isFinite64(c01) || c01 < 0 || c01 > 1 {
			t.Fatalf("Clamp01(%v) = %v", a, c01)
		}

		hsv := HSVA{H: h, S: s, V: v, A: a}
		r, g, b, af := hsv.ToRGBFloat()
		if !isFinite64(r) || !isFinite64(g) || !isFinite64(b) || !isFinite64(af) ||
			r < 0 || r > 1 || g < 0 || g > 1 || b < 0 || b > 1 || af < 0 || af > 1 {
			t.Fatalf("HSVA(%+v).ToRGBFloat() = (%v,%v,%v,%v)", hsv, r, g, b, af)
		}
		_ = hsv.ToRGBA8()

		hslaHSV := HSLAToHSVA(HSLA{H: h, S: s, L: l, A: a})
		if !isFinite64(hslaHSV.H) || hslaHSV.H < 0 || hslaHSV.H >= 360 ||
			!isFinite64(hslaHSV.S) || hslaHSV.S < 0 || hslaHSV.S > 1 ||
			!isFinite64(hslaHSV.V) || hslaHSV.V < 0 || hslaHSV.V > 1 ||
			!isFinite64(hslaHSV.A) || hslaHSV.A < 0 || hslaHSV.A > 1 {
			t.Fatalf("HSLAToHSVA invalid: %+v", hslaHSV)
		}

		okRGBA, _ := OKLCHToRGBA8(OKLCH{L: l, C: c, H: h, A: a})
		okBack := RGBA8ToOKLCH(okRGBA, h)
		if !isFinite64(okBack.L) || okBack.L < 0 || okBack.L > 1 ||
			!isFinite64(okBack.C) || okBack.C < 0 ||
			!isFinite64(okBack.H) || okBack.H < 0 || okBack.H >= 360 ||
			!isFinite64(okBack.A) || okBack.A < 0 || okBack.A > 1 {
			t.Fatalf("RGBA8ToOKLCH(%+v) invalid: %+v", okRGBA, okBack)
		}

		fg := unpack(fgBits)
		bg := unpack(bgBits)
		panel := unpack(panelBits)
		overlay := unpack(overlayBits)

		fbHSV := FromRGBA8WithFallback(fg, h, s)
		if !isFinite64(fbHSV.H) || fbHSV.H < 0 || fbHSV.H >= 360 ||
			!isFinite64(fbHSV.S) || fbHSV.S < 0 || fbHSV.S > 1 ||
			!isFinite64(fbHSV.V) || fbHSV.V < 0 || fbHSV.V > 1 ||
			!isFinite64(fbHSV.A) || fbHSV.A < 0 || fbHSV.A > 1 {
			t.Fatalf("FromRGBA8WithFallback invalid: %+v", fbHSV)
		}
		hsla := RGBA8ToHSLA(fg, h)
		if !isFinite64(hsla.H) || hsla.H < 0 || hsla.H >= 360 ||
			!isFinite64(hsla.S) || hsla.S < 0 || hsla.S > 1 ||
			!isFinite64(hsla.L) || hsla.L < 0 || hsla.L > 1 ||
			!isFinite64(hsla.A) || hsla.A < 0 || hsla.A > 1 {
			t.Fatalf("RGBA8ToHSLA invalid: %+v", hsla)
		}

		_, cr, cg, cb := CompositeOver(fg, bg)
		if !isFinite64(cr) || !isFinite64(cg) || !isFinite64(cb) ||
			cr < 0 || cr > 1 || cg < 0 || cg > 1 || cb < 0 || cb > 1 {
			t.Fatalf("CompositeOver out of [0,1]: (%v,%v,%v)", cr, cg, cb)
		}
		lum := RelativeLuminanceFloat(r, g, b)
		if !isFinite64(lum) || lum < 0 || lum > 1 {
			t.Fatalf("RelativeLuminanceFloat(%v,%v,%v) = %v", r, g, b, lum)
		}

		ratio, grade, _ := Contrast(fg, bg, bg.A == 255)
		if bg.A < 255 {
			if grade != GradeUnknown || ratio != 0 {
				t.Fatalf("translucent bg returned (%v, %v)", ratio, grade)
			}
		} else if !isFinite64(ratio) || ratio < 1 || ratio > 21.0001 {
			t.Fatalf("opaque Contrast returned invalid ratio %v", ratio)
		}

		_, _ = ResolveCustomHighlight(
			RGBA8{panel.R, panel.G, panel.B, 255},
			overlay, fg, bg,
			RGBA8{230, 232, 236, 255}, RGBA8{24, 28, 36, 255},
			RGBA8{255, 255, 255, 255}, RGBA8{24, 28, 36, 255},
			minContrast,
		)
	})
}
