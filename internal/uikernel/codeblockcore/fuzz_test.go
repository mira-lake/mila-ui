package codeblockcore

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// Independent WCAG 2.1 sRGB luminance & contrast oracle (does not share tables
// or helpers with production code).
func oracleLinearChannel(v uint8) float64 {
	s := float64(v) / 255.0
	if s <= 0.04045 {
		return s / 12.92
	}
	return math.Pow((s+0.055)/1.055, 2.4)
}

func oracleLuminance(c color.RGBA) float64 {
	return 0.2126*oracleLinearChannel(c.R) + 0.7152*oracleLinearChannel(c.G) + 0.0722*oracleLinearChannel(c.B)
}

func oracleComposite(fg, bg color.RGBA) color.RGBA {
	if fg.A == 255 {
		return fg
	}
	if fg.A == 0 {
		return color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255}
	}
	a := float64(fg.A) / 255.0
	blend := func(f, b uint8) uint8 {
		return uint8(math.Round(float64(f)*a + float64(b)*(1.0-a)))
	}
	return color.RGBA{R: blend(fg.R, bg.R), G: blend(fg.G, bg.G), B: blend(fg.B, bg.B), A: 255}
}

func oracleContrast(fg, bg color.RGBA) float64 {
	l1 := oracleLuminance(oracleComposite(fg, bg))
	l2 := oracleLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func oracleOver(c, base color.RGBA) color.RGBA {
	a := float32(c.A) / 255.0
	t := 1.0 - a
	m := func(x, y uint8) uint8 {
		return uint8(float32(x)*(1-t) + float32(y)*t + 0.5)
	}
	return color.RGBA{R: m(c.R, base.R), G: m(c.G, base.G), B: m(c.B, base.B), A: base.A}
}

func rgbaFromBytes(b []byte, idx int) color.RGBA {
	off := idx * 4
	if off+4 > len(b) {
		return color.RGBA{}
	}
	return color.RGBA{R: b[off], G: b[off+1], B: b[off+2], A: b[off+3]}
}

func FuzzSyntaxPaletteAndHighContrastWCAG(f *testing.F) {
	f.Add(uint8(0), uint8(0), []byte{
		0x1e, 0x1e, 0x1e, 0xff, 0x3c, 0x3c, 0x3c, 0xff, 0x80, 0x80, 0x80, 0xff,
		0x60, 0x60, 0x60, 0xff, 0x40, 0x70, 0xc0, 0xff, 0x88, 0x33, 0x33, 0xff,
		0x99, 0x77, 0x22, 0xff, 0x33, 0x88, 0x44, 0xff, 0x55, 0x55, 0x55, 0xff,
		0xff, 0xff, 0xff, 0x14, 0x30, 0x60, 0xaa, 0xff, 0xaa, 0x20, 0x20, 0xff,
	})
	f.Add(uint8(4), uint8(7), []byte{
		0x76, 0x76, 0x76, 0xff, 0x76, 0x76, 0x76, 0xff, 0x76, 0x76, 0x76, 0xff,
		0x76, 0x76, 0x76, 0xff, 0x76, 0x76, 0x76, 0xff, 0x76, 0x76, 0x76, 0xff,
		0x76, 0x76, 0x76, 0xff, 0x76, 0x76, 0x76, 0xff, 0x76, 0x76, 0x76, 0xff,
		0x00, 0x00, 0x00, 0x80, 0x00, 0x00, 0x00, 0x80, 0xff, 0xff, 0xff, 0x80,
	})

	styles := []Style{"", "mila", "classic", "catppuccin", "github", "tokyo-night", "dracula", "unknown"}
	modes := []ColorMode{"", "light", "dark", "other"}

	f.Fuzz(func(t *testing.T, styleIdx, flags uint8, raw []byte) {
		style := styles[int(styleIdx)%len(styles)]
		mode := modes[int(flags>>3)%len(modes)]
		dark := flags&1 != 0
		flatResting := flags&2 != 0
		parentDark := flags&4 != 0

		// 1. Verify ResolveDark against independent Over + luminance oracle.
		customBg := rgbaFromBytes(raw, 10)
		parentBg := rgbaFromBytes(raw, 0)
		parentBg.A = 255
		wantDark := parentDark
		if mode == "light" {
			wantDark = false
		} else if mode == "dark" {
			wantDark = true
		}
		if customBg.A > 0 {
			wantDark = oracleLuminance(oracleOver(customBg, parentBg)) < 0.179
		}
		if got := ResolveDark(parentDark, mode, customBg, parentBg); got != wantDark {
			t.Fatalf("ResolveDark mismatch: got %t, want %t", got, wantDark)
		}

		// 2. Verify ApplyNamedFace / ApplyChromeInk / ApplyHighContrastFace WCAG invariants.
		face := Face{
			Background:     rgbaFromBytes(raw, 0),
			SurfacePressed: rgbaFromBytes(raw, 1),
			Text:           rgbaFromBytes(raw, 2),
			TextMuted:      rgbaFromBytes(raw, 3),
			Accent:         rgbaFromBytes(raw, 4),
			Danger:         rgbaFromBytes(raw, 5),
			Warning:        rgbaFromBytes(raw, 6),
			Success:        rgbaFromBytes(raw, 7),
			Border:         rgbaFromBytes(raw, 8),
			Focus:          rgbaFromBytes(raw, 4),
		}
		face.Background.A = 255
		face.SurfacePressed.A = 255
		if !ApplyNamedFace(&face, style, dark) {
			ApplyChromeInk(&face)
		}
		if r := oracleContrast(face.Text, face.SurfacePressed); r < 4.5-1e-9 {
			t.Fatalf("chrome text contrast %.4f < 4.5 on %v", r, face.SurfacePressed)
		}
		if r := oracleContrast(face.TextMuted, face.SurfacePressed); r < 4.5-1e-9 {
			t.Fatalf("chrome muted contrast %.4f < 4.5 on %v", r, face.SurfacePressed)
		}
		if r := oracleContrast(face.Accent, face.SurfacePressed); r < 4.5-1e-9 {
			t.Fatalf("chrome accent contrast %.4f < 4.5 on %v", r, face.SurfacePressed)
		}
		if r := oracleContrast(face.AccentText, face.Accent); r < 4.5-1e-9 {
			t.Fatalf("chrome accentText contrast %.4f < 4.5 on %v", r, face.Accent)
		}

		ApplyHighContrastFace(&face)
		for _, role := range []color.RGBA{face.Danger, face.Warning, face.Success, face.Focus} {
			if r := oracleContrast(role, face.SurfacePressed); r < 4.5-1e-9 {
				t.Fatalf("high-contrast role contrast %.4f < 4.5 on %v", r, face.SurfacePressed)
			}
		}
		if r := oracleContrast(face.Border, face.SurfacePressed); r < 3.0-1e-9 {
			t.Fatalf("high-contrast border contrast %.4f < 3.0 on %v", r, face.SurfacePressed)
		}

		// 3. Verify ResolveSyntaxColors guarantees >= 4.5:1 across resting & active-line surfaces.
		var syn SyntaxColors
		syn.Background = face.Background
		syn.Text = rgbaFromBytes(raw, 2)
		syn.LineNumber = rgbaFromBytes(raw, 3)
		syn.ActiveLineNumber = face.Text
		syn.ActiveLine = rgbaFromBytes(raw, 9)
		syn.Cursor = rgbaFromBytes(raw, 4)
		for k := range syn.Tokens {
			syn.Tokens[k] = rgbaFromBytes(raw, (k+2)%12)
		}
		origText := syn.Text
		origTokens := syn.Tokens
		ResolveSyntaxColors(&syn, style, dark, flatResting, face.Text, face.TextMuted, face.Focus)
		activeBg := oracleComposite(syn.ActiveLine, syn.Background)
		if r := oracleContrast(syn.Cursor, activeBg); r < 4.5-1e-9 {
			t.Fatalf("syntax cursor contrast %.4f < 4.5 on activeBg %v", r, activeBg)
		}
		// Independent WCAG oracle: whenever black, white, an opaque gray, the
		// opaque fallback face text, or the opaque input ink itself meets
		// >= 4.5:1 on both resting and active-line backdrops, the fitted ink
		// must achieve >= 4.5:1 on both backdrops.
		oracleDual := func(c color.RGBA) float64 {
			return min(oracleContrast(c, syn.Background), oracleContrast(c, activeBg))
		}
		baseDual := max(oracleDual(whiteInk), oracleDual(blackInk))
		if face.Text.A == 255 {
			baseDual = max(baseDual, oracleDual(face.Text))
		}
		if baseDual < 4.5-1e-9 {
			for g := 1; g < 255; g++ {
				if r := oracleDual(rgb(uint8(g), uint8(g), uint8(g))); r > baseDual {
					baseDual = r
				}
			}
		}
		checkDual := func(name string, ink, orig color.RGBA, useOrig bool) {
			bestDual := baseDual
			if useOrig {
				orig.A = 255
				bestDual = max(bestDual, oracleDual(orig))
			}
			rBg := oracleContrast(ink, syn.Background)
			rAct := oracleContrast(ink, activeBg)
			if bestDual >= 4.5-1e-9 && (rBg < 4.5-1e-9 || rAct < 4.5-1e-9) {
				t.Fatalf("syntax %s=%v contrast %.4f (bg=%v) and %.4f (activeBg=%v) with feasible dual=%.4f",
					name, ink, rBg, syn.Background, rAct, activeBg, bestDual)
			}
			if syn.ActiveLine.A == 0 && rBg < 4.5-1e-9 {
				t.Fatalf("syntax %s contrast %.4f < 4.5 with transparent activeLine", name, rBg)
			}
		}
		checkDual("lineNumber", syn.LineNumber, color.RGBA{}, false)
		checkDual("text", syn.Text, origText, true)
		seeded := origTokens
		usedSeeds := SeedStyleTokens(&seeded, style, dark)
		for k, tok := range syn.Tokens {
			if tok.A == 0 {
				continue
			}
			orig := origTokens[k]
			if usedSeeds {
				orig = seeded[k]
			}
			checkDual("token", tok, orig, true)
		}

		// 4. Verify DeriveDiffHunkInk and GutterNumberInk always meet 4.5:1.
		hunk := DeriveDiffHunkInk(rgbaFromBytes(raw, 11), syn.ActiveLine, syn.Background, syn.Text)
		if r := oracleContrast(hunk, activeBg); r < 4.5-1e-9 {
			t.Fatalf("DeriveDiffHunkInk contrast %.4f < 4.5", r)
		}
		gInk := GutterNumberInk(rgbaFromBytes(raw, 3), rgbaFromBytes(raw, 2), syn.Background)
		if r := oracleContrast(gInk, syn.Background); r < 4.5-1e-9 {
			t.Fatalf("GutterNumberInk contrast %.4f < 4.5", r)
		}
	})
}

func FuzzHighlightWashCapAndPulseTable(f *testing.F) {
	f.Add(
		uint8(0x1e), uint8(0x1e), uint8(0x1e),
		uint8(0xd4), uint8(0xd4), uint8(0xd4),
		uint8(0x3b), uint8(0x82), uint8(0xf6), uint8(100),
		uint8(0xff), uint8(0xff), uint8(0xff), uint8(14),
		float32(0.75),
	)
	f.Add(
		uint8(0xff), uint8(0xff), uint8(0xff),
		uint8(0x10), uint8(0x10), uint8(0x10),
		uint8(0x00), uint8(0x5f), uint8(0xb8), uint8(200),
		uint8(0x00), uint8(0x00), uint8(0x00), uint8(10),
		float32(math.NaN()),
	)
	f.Add(
		uint8(0x76), uint8(0x76), uint8(0x76),
		uint8(0x76), uint8(0x76), uint8(0x76),
		uint8(0xff), uint8(0x00), uint8(0x00), uint8(255),
		uint8(0x00), uint8(0x00), uint8(0x00), uint8(0),
		float32(1.0),
	)

	f.Fuzz(func(t *testing.T, bgR, bgG, bgB, txR, txG, txB, wR, wG, wB, wA, alR, alG, alB, alA uint8, strength float32) {
		var syn SyntaxColors
		syn.Background = color.RGBA{R: bgR, G: bgG, B: bgB, A: 255}
		syn.Text = color.RGBA{R: txR, G: txG, B: txB, A: 255}
		syn.LineNumber = syn.Text
		syn.ActiveLineNumber = syn.Text
		syn.ActiveLine = color.RGBA{R: alR, G: alG, B: alB, A: alA}
		syn.Tokens[TokenKeyword] = color.RGBA{R: txR ^ 0x20, G: txG, B: txB, A: 255}
		syn.Tokens[TokenComment] = color.RGBA{R: txR, G: txG ^ 0x10, B: txB, A: 255}

		oracleReadable := func(bg color.RGBA) bool {
			check := func(b color.RGBA) bool {
				if oracleContrast(syn.LineNumber, b) < 4.5 ||
					oracleContrast(syn.ActiveLineNumber, b) < 4.5 ||
					oracleContrast(syn.Text, b) < 4.5 {
					return false
				}
				for _, tok := range syn.Tokens {
					if tok.A != 0 && oracleContrast(tok, b) < 4.5 {
						return false
					}
				}
				return true
			}
			return check(bg) && (syn.ActiveLine.A == 0 || check(oracleComposite(syn.ActiveLine, bg)))
		}

		wash := color.RGBA{R: wR, G: wG, B: wB, A: wA}
		var cache HighlightCache
		cache.SyncPalette(&syn)
		staticFill := cache.ResolveStaticWash(wash)

		// Independent brute-force downward search for highest readable alpha <= wA.
		var wantFill color.RGBA
		for a := int(wA); a >= 1; a-- {
			cand := oracleComposite(color.RGBA{R: wR, G: wG, B: wB, A: uint8(a)}, syn.Background)
			if oracleReadable(cand) {
				wantFill = cand
				break
			}
		}
		if staticFill != wantFill {
			t.Fatalf("ResolveStaticWash = %v, independent oracle = %v", staticFill, wantFill)
		}
		if staticFill.A != 0 {
			if staticFill.A != 255 || !oracleReadable(staticFill) {
				t.Fatalf("staticFill %v invalid or unreadable", staticFill)
			}
		}

		// Pulse color at strength=1.0 must match staticFill identically.
		pulseFull := cache.ResolvePulseColor(color.RGBA{R: wR, G: wG, B: wB, A: 255}, wA, syn.Background, 1.0)
		if pulseFull != wantFill {
			t.Fatalf("ResolvePulseColor(1.0) = %v, want %v", pulseFull, wantFill)
		}
		// Arbitrary strength (including NaN/Inf/negative) must never panic and must be readable if non-zero.
		pulseAny := cache.ResolvePulseColor(color.RGBA{R: wR, G: wG, B: wB, A: 255}, wA, syn.Background, strength)
		if math.IsNaN(float64(strength)) || strength <= 0 {
			if pulseAny != (color.RGBA{}) {
				t.Fatalf("non-positive/NaN strength %v returned %v", strength, pulseAny)
			}
		} else if pulseAny.A != 0 {
			if pulseAny.A != 255 || !oracleReadable(pulseAny) {
				t.Fatalf("pulseAny %v invalid or unreadable at strength %v", pulseAny, strength)
			}
		}
	})
}

func FuzzLocatePulseKinematics(f *testing.F) {
	f.Add(5, 20, 3, uint8(0), int64(320), int64(900), int64(900), int64(320), int64(100), int64(500), int64(1500))
	f.Add(-10, 0, math.MaxInt, uint8(3), int64(-100), int64(0), int64(math.MaxInt64/int64(time.Millisecond)), int64(math.MaxInt64/int64(time.Millisecond)), int64(-500), int64(0), int64(10))

	f.Fuzz(func(t *testing.T, lineIdx, lineCount, shiftDelta int, flags uint8, holdMS, fadeMS, rHoldMS, rFadeMS, dt1MS, dt2MS, dt3MS int64) {
		hidden := flags&1 != 0
		reduced := flags&2 != 0
		clampDur := func(ms int64) time.Duration {
			const limit = 1 << 40
			if ms < -limit {
				return -time.Duration(limit) * time.Millisecond
			}
			if ms > limit {
				return time.Duration(limit) * time.Millisecond
			}
			return time.Duration(ms) * time.Millisecond
		}
		timing := PulseTiming{
			Hold:        clampDur(holdMS),
			Fade:        clampDur(fadeMS),
			ReducedHold: clampDur(rHoldMS),
			ReducedFade: clampDur(rFadeMS),
		}
		t0 := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

		var p LocatePulse
		p.Trigger(lineIdx)
		p.Shift(shiftDelta, lineCount)

		// Independent invariant checks over a sequence of clock steps.
		checkStep := func(step PulseStep, now time.Time) {
			if math.IsNaN(float64(step.Strength)) || math.IsInf(float64(step.Strength), 0) || step.Strength < 0 || step.Strength > 1 {
				t.Fatalf("invalid Strength %v at %v", step.Strength, now)
			}
			if reduced && step.Strength > 0.65+1e-6 {
				t.Fatalf("reduced-motion Strength %v > 0.65", step.Strength)
			}
			if step.WakeAfter < 0 {
				t.Fatalf("negative WakeAfter %v", step.WakeAfter)
			}
			if step.WakeAfter > 0 && step.NeedsFrame {
				t.Fatalf("both WakeAfter=%v and NeedsFrame=true", step.WakeAfter)
			}
			if step.Line == -1 {
				if step.Strength != 0 || step.WakeAfter != 0 || step.NeedsFrame || p.Active() {
					t.Fatalf("inactive step has non-zero fields: %+v active=%t", step, p.Active())
				}
			} else {
				if hidden || lineCount <= 0 || step.Line < 0 || step.Line >= lineCount {
					t.Fatalf("active step out of bounds: %+v hidden=%t lines=%d", step, hidden, lineCount)
				}
			}
		}

		// Monotonic forward check from a fresh pulse on valid non-hidden line.
		if !hidden && lineCount > 0 {
			var m LocatePulse
			m.Trigger(0)
			times := []time.Time{
				t0,
				t0.Add(max(time.Duration(0), clampDur(dt1MS))),
				t0.Add(max(time.Duration(0), clampDur(dt1MS)) + max(time.Duration(0), clampDur(dt2MS))),
				t0.Add(max(time.Duration(0), clampDur(dt1MS)) + max(time.Duration(0), clampDur(dt2MS)) + max(time.Duration(0), clampDur(dt3MS))),
			}
			prev := float32(2.0)
			for _, ts := range times {
				s := m.Advance(ts, lineCount, false, reduced, timing)
				if s.Strength > prev+1e-6 {
					t.Fatalf("strength increased on forward clock: %v -> %v", prev, s.Strength)
				}
				prev = s.Strength
			}
		}

		// Arbitrary (including non-monotonic backward) clock checks on shifted pulse.
		for _, dt := range []int64{0, dt1MS, dt2MS, dt3MS} {
			ts := t0.Add(clampDur(dt))
			checkStep(p.Advance(ts, lineCount, hidden, reduced, timing), ts)
		}
	})
}

func FuzzLineRangesAndGutterGeometry(f *testing.F) {
	f.Add(1, 5, 10, 2, -1, 12, float32(0), float32(0), float32(200), float32(40), float32(10), float32(30), float32(100), float32(40), float32(0), float32(320))
	f.Add(math.MaxInt, math.MaxInt, 10, math.MaxInt, 0, 0, float32(math.NaN()), float32(0), float32(math.Inf(1)), float32(40), float32(0), float32(0), float32(0), float32(0), float32(math.NaN()), float32(-5))

	f.Fuzz(func(t *testing.T, first, last, lineCount, lineIdx, firstVis, lastVis int, vx, vy, vh, cw, px, py, pw, ph, optH, optMax float32) {
		// 1. ClampLineRange & SpanListContains independent interval oracle.
		zf, zl, ok := ClampLineRange(first, last, lineCount)
		wantOK := lineCount > 0 && first > 0 && last >= first && first <= lineCount
		if ok != wantOK {
			t.Fatalf("ClampLineRange(%d,%d,%d) ok=%t, want %t", first, last, lineCount, ok, wantOK)
		}
		if ok {
			if zf < 0 || zl < zf || zl >= lineCount || zf != first-1 {
				t.Fatalf("ClampLineRange(%d,%d,%d) = (%d,%d) invalid", first, last, lineCount, zf, zl)
			}
			if lineIdx >= 0 && lineIdx < lineCount {
				wantIn := lineIdx >= zf && lineIdx <= zl
				if got := SpanListContains([][2]int{{zf, zl}}, lineIdx); got != wantIn {
					t.Fatalf("SpanListContains([%d,%d],%d) = %t, want %t", zf, zl, lineIdx, got, wantIn)
				}
			}
		}

		// 2. ClampVisibleLines oracle.
		fv, lv, vok := ClampVisibleLines(firstVis, lastVis, lineCount)
		if vok && (fv < 0 || lv < fv || lv >= lineCount) {
			t.Fatalf("ClampVisibleLines(%d,%d,%d) = (%d,%d) invalid", firstVis, lastVis, lineCount, fv, lv)
		}

		// 3. GutterClipStrips independent disjoint-strip oracle.
		strips, count := GutterClipStrips(vx, vy, vh, cw, px, py, pw, ph)
		if count < 0 || count > 2 {
			t.Fatalf("GutterClipStrips count = %d", count)
		}
		for i := range count {
			s := strips[i]
			if !kernelbase.IsFinite32(s[0]) || !kernelbase.IsFinite32(s[1]) || s[0] < 0 || s[1] > vh || s[0] >= s[1] {
				t.Fatalf("strip[%d] = %v invalid for vh=%v", i, s, vh)
			}
			if i > 0 && strips[i-1][1] > s[0] {
				t.Fatalf("strips overlap or unordered: %v", strips[:count])
			}
		}
		if kernelbase.IsFinite32(vx) && kernelbase.IsFinite32(vy) && kernelbase.IsFinite32(vh) && kernelbase.IsFinite32(cw) && vh > 0 && cw > 0 {
			if !kernelbase.IsFinite32(pw) || !kernelbase.IsFinite32(ph) || pw <= 0 || ph <= 0 {
				if count != 1 || strips[0] != [2]float32{0, vh} {
					t.Fatalf("non-positive panel (%v x %v) clipped gutter: strips=%v", pw, ph, strips[:count])
				}
			}
		}

		// 4. ViewportHeight & ExpandHeightForFind finite non-negative oracle.
		for _, compact := range []bool{false, true} {
			h, lim, auto := ViewportHeight(optH, optMax, 13, 1.5, lineCount, compact, float64(vh))
			if !kernelbase.IsFinite32(lim) || lim <= 0 {
				t.Fatalf("ViewportHeight limit=%v invalid", lim)
			}
			if !kernelbase.IsFinite32(h) || h < 0 {
				t.Fatalf("ViewportHeight h=%v invalid (auto=%t)", h, auto)
			}
			eh := ExpandHeightForFind(h, lim)
			if !kernelbase.IsFinite32(eh) || eh < 0 || eh > lim {
				t.Fatalf("ExpandHeightForFind(%v,%v) = %v", h, lim, eh)
			}
		}

		// 5. Scroll helpers never emit NaN/Inf/negative.
		uy := UpperThirdScrollY(float64(py), float64(vh), float64(ph))
		ey := EndScrollY(float64(vh), float64(ph))
		if !kernelbase.IsFinite64(uy) || uy < 0 || !kernelbase.IsFinite64(ey) || ey < 0 {
			t.Fatalf("scroll math invalid: uy=%v ey=%v", uy, ey)
		}
	})
}

func FuzzSourceIndexAndOffsets(f *testing.F) {
	f.Add("alpha\r\nbeta\rgamma\ndelta\r\n", "beta\rgamma\n", 10, 7)
	f.Add("", "", 0, -5)
	f.Add("\r\n\r\r\n\xff\xfe\n", "\r\n", 3, math.MaxInt)

	f.Fuzz(func(t *testing.T, source, prev string, prefixBytes, probeOffset int) {
		breaks, meta := ScanSource(nil, source, prefixBytes)

		// Independent oracle: normalize CRLF and CR to LF and count lines.
		normCRLF := strings.ReplaceAll(source, "\r\n", "\n")
		wantBreaks := len(source) - len(normCRLF)
		if len(breaks) != wantBreaks {
			t.Fatalf("len(breaks) = %d, want %d for %q", len(breaks), wantBreaks, source)
		}
		normAll := strings.ReplaceAll(normCRLF, "\r", "\n")
		wantLines := strings.Count(normAll, "\n") + 1
		if meta.Lines != wantLines {
			t.Fatalf("Lines = %d, want %d for %q", meta.Lines, wantLines, source)
		}
		if meta.PureLF != (strings.IndexByte(source, '\r') < 0) {
			t.Fatalf("PureLF = %t for %q", meta.PureLF, source)
		}
		if meta.ValidUTF8 != utf8.ValidString(source) {
			t.Fatalf("ValidUTF8 = %t for %q", meta.ValidUTF8, source)
		}

		// Independent byte-by-byte offset map oracle.
		rawToView := make([]int, len(source)+1)
		v := 0
		for i := 0; i < len(source); i++ {
			rawToView[i] = v
			if source[i] == '\r' && i+1 < len(source) && source[i+1] == '\n' {
				rawToView[i+1] = v
				i++
			}
			v++
		}
		rawToView[len(source)] = v
		if v != len(normCRLF) {
			t.Fatalf("oracle normalized len %d != %d", v, len(normCRLF))
		}
		for i := 0; i <= len(source); i++ {
			if got := ViewOffset(len(source), breaks, i); got != rawToView[i] {
				t.Fatalf("ViewOffset(%d) = %d, want %d for %q", i, got, rawToView[i], source)
			}
			if i > 0 && i < len(source) && source[i-1] == '\r' && source[i] == '\n' {
				continue
			}
			if got := RawOffset(len(source), breaks, rawToView[i]); got != i {
				t.Fatalf("RawOffset(%d) = %d, want %d for %q", rawToView[i], got, i, source)
			}
		}

		// Probe arbitrary out-of-range offsets.
		clampedRaw := RawOffset(len(source), breaks, probeOffset)
		clampedView := ViewOffset(len(source), breaks, probeOffset)
		if clampedRaw < 0 || clampedRaw > len(source) || clampedView < 0 || clampedView > len(normCRLF) {
			t.Fatalf("out-of-range clamp failed: raw=%d view=%d", clampedRaw, clampedView)
		}

		// Independent two-way ClassifySourceTransition prefix oracle using
		// Index == LastIndex so overlapping duplicate occurrences are rejected.
		wantPrefix := ""
		if len(prev) > 0 && len(prev) < len(source) {
			firstMatch := strings.Index(source, prev)
			if firstMatch > 0 && strings.LastIndex(source, prev) == firstMatch {
				prevByte := source[firstMatch-1]
				lineAligned := prevByte == '\n' || (prevByte == '\r' && prev[0] != '\n')
				if lineAligned {
					wantPrefix = source[:firstMatch]
				}
			}
		}
		gotKind, gotPrefBytes := ClassifySourceTransition(true, prev, source, true)
		gotPrefix := ""
		if gotKind == SourcePrefixed {
			gotPrefix = source[:gotPrefBytes]
		}
		if gotPrefix != wantPrefix {
			t.Fatalf("ClassifySourceTransition(%q, %q) prefix = %q (kind=%v), want %q", prev, source, gotPrefix, gotKind, wantPrefix)
		}

		// Independent two-way AppendLFInfo oracle (verifies both ok and failure paths).
		tailHasCR := false
		tailNewlines := 0
		for i := 0; i < len(prev); i++ {
			if prev[i] == '\r' {
				tailHasCR = true
			} else if prev[i] == '\n' {
				tailNewlines++
			}
		}
		wantAppendOK := meta.PureLF && meta.ValidUTF8 && !tailHasCR && utf8.Valid([]byte(prev))
		wantAdded := 0
		if wantAppendOK {
			wantAdded = tailNewlines
		}
		added, ok := AppendLFInfo(meta.PureLF, meta.ValidUTF8, prev)
		if ok != wantAppendOK || added != wantAdded {
			t.Fatalf("AppendLFInfo(%t, %t, %q) = (%d, %t), want (%d, %t)",
				meta.PureLF, meta.ValidUTF8, prev, added, ok, wantAdded, wantAppendOK)
		}
		if ok {
			_, combined := ScanSource(nil, source+prev, 0)
			if combined.Lines != meta.Lines+added || !combined.PureLF || !combined.ValidUTF8 {
				t.Fatalf("AppendLFInfo inconsistency: combined=%+v base=%+v added=%d", combined, meta, added)
			}
		}
	})
}
