package designcore

import (
	"math"
	"slices"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

func unpackRGBA(bits uint32) RGBA {
	return RGBA{
		R: uint8(bits >> 24),
		G: uint8(bits >> 16),
		B: uint8(bits >> 8),
		A: uint8(bits),
	}
}

func refLuminance(c RGBA) float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

func refComposite(fg, bg RGBA) RGBA {
	if fg.A == 255 {
		return fg
	}
	if fg.A == 0 {
		return RGBA{bg.R, bg.G, bg.B, 255}
	}
	a := int(fg.A)
	inv := 255 - a
	ch := func(f, b uint8) uint8 {
		return uint8((int(f)*a + int(b)*inv + 127) / 255)
	}
	return RGBA{ch(fg.R, bg.R), ch(fg.G, bg.G), ch(fg.B, bg.B), 255}
}

func refContrast(fg, bg RGBA) float64 {
	l1 := refLuminance(refComposite(fg, bg))
	l2 := refLuminance(bg)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func refFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

var testFitter = Fitter[RGBA]{
	Channels:  func(c RGBA) RGBA { return c },
	FromRGBA:  func(c RGBA) RGBA { return c },
	WithAlpha: func(c RGBA, a uint8) RGBA { c.A = a; return c },
}

func FuzzColorMixCompositeLuminanceAndContrast(f *testing.F) {
	f.Add(uint32(0xFF007F80), uint32(0x00FF0020), uint32(0x202020FF), float32(0.5), float32(0.25), 4.5, true)
	f.Add(uint32(0xFFFFFFFF), uint32(0x000000FF), uint32(0x808080FF), float32(math.NaN()), float32(math.NaN()), math.NaN(), false)
	f.Add(uint32(0x00000000), uint32(0xFFFFFF00), uint32(0x767676FF), float32(math.Inf(1)), float32(math.Inf(1)), math.Inf(1), true)
	f.Add(uint32(0x123456FF), uint32(0xFEDCBA40), uint32(0x11223380), float32(math.Inf(-1)), float32(math.Inf(-1)), math.Inf(-1), false)
	f.Add(uint32(0x808080FF), uint32(0x808080FF), uint32(0x808080FF), float32(-0.5), float32(4.0), 0.0, true)
	f.Add(uint32(0x01020301), uint32(0xFEFDFCFF), uint32(0x000000FF), float32(1.5), float32(-1.0), 21.0, false)

	f.Fuzz(func(t *testing.T, c1Bits, c2Bits, c3Bits uint32, mixT, alphaScale float32, floor float64, lighten bool) {
		c1, c2, c3 := unpackRGBA(c1Bits), unpackRGBA(c2Bits), unpackRGBA(c3Bits)

		// 1. RGBA.Mix bounds, endpoints, NaN safety, and identity.
		mixed := c1.Mix(c2, mixT)
		checkBound := func(label string, v, a, b uint8) {
			lo, hi := min(a, b), max(a, b)
			if v < lo || v > hi {
				t.Fatalf("Mix(%v, %v, %v) %s=%d outside [%d,%d]", c1, c2, mixT, label, v, lo, hi)
			}
		}
		checkBound("R", mixed.R, c1.R, c2.R)
		checkBound("G", mixed.G, c1.G, c2.G)
		checkBound("B", mixed.B, c1.B, c2.B)
		checkBound("A", mixed.A, c1.A, c2.A)
		if math.IsNaN(float64(mixT)) || mixT <= 0 {
			if mixed != c1 {
				t.Fatalf("Mix(%v, %v, %v) = %v, want %v", c1, c2, mixT, mixed, c1)
			}
		} else if mixT >= 1 {
			if mixed != c2 {
				t.Fatalf("Mix(%v, %v, %v) = %v, want %v", c1, c2, mixT, mixed, c2)
			}
		}
		if c1.Mix(c1, mixT) != c1 {
			t.Fatalf("Mix(self, %v) mutated %v", mixT, c1)
		}

		// 2. RGBA.ScaleAlpha preserves RGB and scales/clamps alpha accurately.
		scaled := c1.ScaleAlpha(alphaScale)
		if scaled.R != c1.R || scaled.G != c1.G || scaled.B != c1.B {
			t.Fatalf("ScaleAlpha altered RGB: %v -> %v", c1, scaled)
		}
		if math.IsNaN(float64(alphaScale)) || alphaScale <= 0 {
			if scaled.A != 0 {
				t.Fatalf("ScaleAlpha(%v, %v).A = %d, want 0", c1, alphaScale, scaled.A)
			}
		} else if math.IsInf(float64(alphaScale), 1) {
			wantA := uint8(0)
			if c1.A > 0 {
				wantA = 255
			}
			if scaled.A != wantA {
				t.Fatalf("ScaleAlpha(%v, +Inf).A = %d, want %d", c1, scaled.A, wantA)
			}
		} else {
			exact := min(255.0, float64(c1.A)*float64(alphaScale))
			lo := uint8(math.Floor(max(0, exact-1e-3) + 0.5))
			hi := uint8(math.Floor(min(255, exact+1e-3) + 0.5))
			if scaled.A < lo || scaled.A > hi {
				t.Fatalf("ScaleAlpha(%v, %v).A = %d outside [%d, %d] (exact=%v)", c1, alphaScale, scaled.A, lo, hi, exact)
			}
		}
		if got := c1.ScaleAlpha(0).A; got != 0 {
			t.Fatalf("ScaleAlpha(%v, 0).A = %d, want 0", c1, got)
		}
		if got := c1.ScaleAlpha(1).A; got != c1.A {
			t.Fatalf("ScaleAlpha(%v, 1).A = %d, want %d", c1, got, c1.A)
		}
		halfA := c1.ScaleAlpha(0.5).A
		if c1.A%2 == 0 {
			if halfA != c1.A/2 {
				t.Fatalf("ScaleAlpha(%v, 0.5).A = %d, want %d", c1, halfA, c1.A/2)
			}
		} else if halfA != c1.A/2 && halfA != c1.A/2+1 {
			t.Fatalf("ScaleAlpha(%v, 0.5).A = %d, want %d or %d", c1, halfA, c1.A/2, c1.A/2+1)
		}
		if c1.A > 0 {
			if got := c1.ScaleAlpha(255).A; got != 255 {
				t.Fatalf("ScaleAlpha(%v, 255).A = %d, want 255", c1, got)
			}
		}

		// 3. Composite independent oracle + alpha-invariance of bg.
		comp := Composite(c1, c2)
		wantComp := refComposite(c1, c2)
		if comp != wantComp || comp.A != 255 {
			t.Fatalf("Composite(%v, %v) = %v, want %v", c1, c2, comp, wantComp)
		}
		bgAltAlpha := RGBA{c2.R, c2.G, c2.B, ^c2.A}
		if Composite(c1, bgAltAlpha) != comp {
			t.Fatalf("Composite depended on background alpha: %v vs %v", c2, bgAltAlpha)
		}

		// 4. Luminance independent WCAG oracle, range [0,1], alpha invariance, monotonicity.
		lum1 := Luminance(c1)
		wantLum1 := refLuminance(c1)
		if !refFinite64(lum1) || lum1 < 0 || lum1 > 1 || math.Abs(lum1-wantLum1) > 1e-15 {
			t.Fatalf("Luminance(%v) = %.17g, want %.17g", c1, lum1, wantLum1)
		}
		if Luminance(RGBA{c1.R, c1.G, c1.B, ^c1.A}) != lum1 {
			t.Fatalf("Luminance depended on alpha for %v", c1)
		}
		if c1.R < 255 && Luminance(RGBA{c1.R + 1, c1.G, c1.B, c1.A}) <= lum1 {
			t.Fatalf("Luminance not strictly increasing in R at %v", c1)
		}
		if c1.G < 255 && Luminance(RGBA{c1.R, c1.G + 1, c1.B, c1.A}) <= lum1 {
			t.Fatalf("Luminance not strictly increasing in G at %v", c1)
		}
		if c1.B < 255 && Luminance(RGBA{c1.R, c1.G, c1.B + 1, c1.A}) <= lum1 {
			t.Fatalf("Luminance not strictly increasing in B at %v", c1)
		}

		// 5. ContrastRatio WCAG axioms: range [1,21], reflexivity, opaque symmetry, independent formula.
		cr := ContrastRatio(c1, c2)
		wantCR := refContrast(c1, c2)
		if !refFinite64(cr) || cr < 1 || cr > 21 || math.Abs(cr-wantCR) > 1e-12 {
			t.Fatalf("ContrastRatio(%v, %v) = %.17g, want %.17g", c1, c2, cr, wantCR)
		}
		if selfCR := ContrastRatio(c1, c1); selfCR != 1 {
			t.Fatalf("ContrastRatio(%v, self) = %v, want 1", c1, selfCR)
		}
		if ContrastRatio(c1, bgAltAlpha) != cr {
			t.Fatalf("ContrastRatio depended on bg alpha")
		}
		op1 := RGBA{c1.R, c1.G, c1.B, 255}
		op2 := RGBA{c2.R, c2.G, c2.B, 255}
		if ContrastRatio(op1, op2) != ContrastRatio(op2, op1) {
			t.Fatalf("ContrastRatio opaque asymmetry: (%v,%v)=%v vs reverse=%v",
				op1, op2, ContrastRatio(op1, op2), ContrastRatio(op2, op1))
		}

		// 6. Pole and ContrastInk independent oracles.
		pole := Pole(c2)
		white, black := RGBA{255, 255, 255, 255}, RGBA{0, 0, 0, 255}
		if pole != white && pole != black {
			t.Fatalf("Pole(%v) = %v, want white or black", c2, pole)
		}
		crW, crB := refContrast(white, c2), refContrast(black, c2)
		wantPole := black
		if crW >= crB {
			wantPole = white
		}
		if pole != wantPole {
			t.Fatalf("Pole(%v) = %v, want %v (crW=%v crB=%v)", c2, pole, wantPole, crW, crB)
		}
		if refContrast(pole, c2) < math.Sqrt(21)-1e-12 {
			t.Fatalf("Pole(%v) contrast %v < sqrt(21)", c2, refContrast(pole, c2))
		}

		ci := ContrastInk(c2, c1, c3)
		wantCI := c3
		if refContrast(c1, c2) >= refContrast(c3, c2) {
			wantCI = c1
		}
		if ci != wantCI {
			t.Fatalf("ContrastInk(%v, %v, %v) = %v, want %v", c2, c1, c3, ci, wantCI)
		}

		// 7. Fitter.AdjustContrast invariants.
		adj := testFitter.AdjustContrast(c1, c2, floor, lighten)
		end := black
		if lighten {
			end = white
		}
		if refContrast(c1, c2) >= floor {
			if adj != c1 {
				t.Fatalf("AdjustContrast modified passing ink %v -> %v", c1, adj)
			}
		} else if refContrast(adj, c2) >= floor {
			// A passing shade along the ramp (including non-monotonic translucent blends) is valid.
		} else if refFinite64(floor) && refContrast(end, c2) >= floor {
			t.Fatalf("AdjustContrast(%v, %v, %v, %v) = %v failed reachable floor (cr=%v)",
				c1, c2, floor, lighten, adj, refContrast(adj, c2))
		} else if adj != end {
			t.Fatalf("AdjustContrast unreachable/NaN floor=%v returned %v, want pole %v", floor, adj, end)
		}
	})
}

func FuzzInkBackdropsWashAndLimits(f *testing.F) {
	f.Add(uint32(0xFFFFFFFF), []byte{0, 0, 0, 255, 255, 255, 255, 255}, uint32(0xFF000080), true, 4.5)
	f.Add(uint32(0xFFFFFF20), []byte{0, 0, 0, 255, 252, 252, 252, 255}, uint32(0x000000FF), false, 4.5)
	f.Add(uint32(0x80808080), []byte{10, 20, 30, 128, 200, 210, 220, 255}, uint32(0xFFFFFF40), true, math.NaN())
	f.Add(uint32(0x000000FF), []byte{128, 128, 128, 255}, uint32(0x80808080), false, 0.0)
	f.Add(uint32(0x112233FF), []byte{40, 40, 40, 255}, uint32(0xFFFFFF80), true, -5.0)
	f.Add(uint32(0xAABBCCFF), []byte{20, 20, 20, 255, 240, 240, 240, 255}, uint32(0x00FF0040), true, math.Inf(1))
	f.Add(uint32(0xAABBCCFF), []byte{20, 20, 20, 255}, uint32(0x00FF0040), true, math.Inf(-1))
	f.Add(uint32(0xAABBCCFF), []byte{20, 20, 20, 255}, uint32(0x00FF0040), true, 1e308)
	f.Add(uint32(0x12345678), []byte{}, uint32(0x11223344), false, 3.0)

	f.Fuzz(func(t *testing.T, inkBits uint32, raw []byte, washBits uint32, lightInk bool, floor float64) {
		ink := unpackRGBA(inkBits)
		wash := unpackRGBA(washBits)

		// Build up to 8 backdrop layers through AppendBackdrop and verify its contract.
		var backs []Backdrop
		var refBackColors []RGBA
		count := min(len(raw)/4, 8)
		underlay := RGBA{120, 130, 140, 255}
		for i := range count {
			fill := RGBA{raw[4*i], raw[4*i+1], raw[4*i+2], raw[4*i+3]}
			ul := underlay
			if i%3 == 0 {
				ul.A = 128 // translucent underlay must skip translucent fill
			}
			prevLen := len(backs)
			backs = AppendBackdrop(backs, ul, fill)
			if fill.A != 255 && ul.A != 255 {
				if len(backs) != prevLen {
					t.Fatalf("AppendBackdrop accepted translucent fill %v over translucent underlay %v", fill, ul)
				}
			} else {
				wantC := fill
				if fill.A != 255 {
					wantC = refComposite(fill, ul)
				}
				refBackColors = append(refBackColors, wantC)
				if len(backs) != prevLen+1 || backs[prevLen].color != wantC {
					t.Fatalf("AppendBackdrop mismatch: got %+v, want color %v", backs[prevLen:], wantC)
				}
			}
		}

		// Verify AppendWash contract without mutating bases.
		basesSnap := slices.Clone(backs)
		washed := AppendWash(nil, backs, wash)
		if !slices.Equal(backs, basesSnap) {
			t.Fatal("AppendWash mutated bases slice")
		}
		if wash.A == 255 {
			if len(washed) != 1 || washed[0].color != wash {
				t.Fatalf("AppendWash opaque = %+v, want [%v]", washed, wash)
			}
		} else {
			if len(washed) != len(backs) {
				t.Fatalf("AppendWash translucent len=%d, want %d", len(washed), len(backs))
			}
			for i, w := range washed {
				wantC := refComposite(wash, refBackColors[i])
				if w.color != wantC {
					t.Fatalf("AppendWash[%d] = %v, want %v", i, w.color, wantC)
				}
			}
		}

		// MeetsContrast independent oracle (fail-closed on NaN floor).
		wantMeets := !math.IsNaN(floor)
		if wantMeets {
			for _, bg := range refBackColors {
				if refContrast(ink, bg) < floor {
					wantMeets = false
					break
				}
			}
		}
		if gotMeets := MeetsContrast(ink, backs, floor); gotMeets != wantMeets {
			t.Fatalf("MeetsContrast(%v, n=%d, floor=%v) = %v, want %v", ink, len(backs), floor, gotMeets, wantMeets)
		}

		// LuminanceLimit finiteness and WCAG boundary contract.
		limit, ok := LuminanceLimit(backs, lightInk, floor)
		if !refFinite64(limit) {
			t.Fatalf("LuminanceLimit(n=%d, light=%v, floor=%v) returned non-finite limit=%v (ok=%v)",
				len(backs), lightInk, floor, limit, ok)
		}
		if math.IsNaN(floor) || math.IsInf(floor, 1) {
			if ok {
				t.Fatalf("LuminanceLimit(floor=%v) reported ok=true", floor)
			}
		} else if floor <= 1 {
			if !ok {
				t.Fatalf("LuminanceLimit(floor=%v) reported ok=false for trivially met floor", floor)
			}
		} else if len(refBackColors) > 0 {
			pole := RGBA{0, 0, 0, 255}
			if lightInk {
				pole = RGBA{255, 255, 255, 255}
			}
			polePasses := true
			for _, bg := range refBackColors {
				if refContrast(pole, bg) < floor {
					polePasses = false
					break
				}
			}
			if ok && !polePasses {
				// Allow 1e-12 float rounding only right at the exact boundary.
				minCR := math.Inf(1)
				for _, bg := range refBackColors {
					minCR = min(minCR, refContrast(pole, bg))
				}
				if minCR < floor-1e-12 {
					t.Fatalf("LuminanceLimit returned ok=true (limit=%v) yet pole %v fails floor=%v (minCR=%v)",
						limit, pole, floor, minCR)
				}
			}
			if !ok && polePasses {
				minCR := math.Inf(1)
				for _, bg := range refBackColors {
					minCR = min(minCR, refContrast(pole, bg))
				}
				if minCR > floor+1e-12 {
					t.Fatalf("LuminanceLimit returned ok=false (limit=%v) yet pole %v passes floor=%v (minCR=%v)",
						limit, pole, floor, minCR)
				}
			}
		}

		// BlendAmount finiteness and [0,1] bounds.
		ba := testFitter.BlendAmount(ink, limit, lightInk)
		if math.IsNaN(float64(ba)) || math.IsInf(float64(ba), 0) || ba < 0 || ba > 1 {
			t.Fatalf("BlendAmount(%v, %v, %v) = %v out of [0,1]", ink, limit, lightInk, ba)
		}

		// FitInk invariants: preserves passing ink, opaque when adjusted past alpha, meets reachable gray floor.
		fitted := testFitter.FitInk(ink, backs, lightInk, floor)
		if wantMeets {
			if fitted != ink {
				t.Fatalf("FitInk altered already-passing ink %v -> %v (floor=%v)", ink, fitted, floor)
			}
		} else {
			if fitted.A < ink.A || (fitted.R != ink.R || fitted.G != ink.G || fitted.B != ink.B) && fitted.A != 255 {
				t.Fatalf("FitInk(%v, floor=%v) returned non-opaque hue-shifted color %v", ink, floor, fitted)
			}
			if refFinite64(floor) && floor >= 1 && len(refBackColors) > 0 {
				// Independent check: if any pure gray passes all backdrops, FitInk must pass too.
				anyGrayPasses := false
				for v := range 256 {
					g := gray(uint8(v))
					pass := true
					for _, bg := range refBackColors {
						if refContrast(g, bg) < floor {
							pass = false
							break
						}
					}
					if pass {
						anyGrayPasses = true
						break
					}
				}
				if anyGrayPasses && !MeetsContrast(fitted, backs, floor) {
					t.Fatalf("FitInk(%v, n=%d, light=%v, floor=%v) = %v missed gray-reachable contrast",
						ink, len(backs), lightInk, floor, fitted)
				}
			}
		}

		// WashOpacity invariants.
		bg0 := RGBA{240, 240, 240, 255}
		if len(refBackColors) > 0 {
			bg0 = refBackColors[0]
		}
		wo := WashOpacity(wash, bg0, ink, floor)
		if math.IsNaN(float64(wo)) || math.IsInf(float64(wo), 0) || wo < 0 || wo > 1 {
			t.Fatalf("WashOpacity(%v, %v, %v, %v) = %v out of [0,1]", wash, bg0, ink, floor, wo)
		}
		if refContrast(ink, refComposite(wash, bg0)) >= floor {
			if wo != 1 {
				t.Fatalf("WashOpacity returned %v instead of 1 when full wash passes", wo)
			}
		} else if refFinite64(floor) && refContrast(ink, bg0) >= floor {
			if cr := refContrast(ink, refComposite(wash.ScaleAlpha(wo), bg0)); cr < floor {
				t.Fatalf("WashOpacity=%v failed floor=%v (cr=%v)", wo, floor, cr)
			}
		}
	})
}

func FuzzActionSolidStatesAndBorder(f *testing.F) {
	f.Add(uint32(0x5A5A5AFF), uint32(0x464646FF), uint32(0x323232FF), uint32(0xFFFFFFFF), uint32(0xFFFFFFFF), uint32(0xDADADAFF), uint32(0x404040FF), false, 3.0)
	f.Add(uint32(0xFFFFFFFF), uint32(0x00000000), uint32(0x00000000), uint32(0x000000FF), uint32(0x919191FF), uint32(0x000000FF), uint32(0x404040FF), false, 3.0)
	f.Add(uint32(0xFAC100FF), uint32(0x11223380), uint32(0x44556640), uint32(0x10101080), uint32(0x101010FF), uint32(0x303030FF), uint32(0xC8C8C8FF), true, 4.5)
	f.Add(uint32(0x80808080), uint32(0x80808080), uint32(0x80808080), uint32(0x80808080), uint32(0x808080FF), uint32(0x808080FF), uint32(0x808080FF), true, math.NaN())
	f.Add(uint32(0x00000000), uint32(0x00000000), uint32(0x00000000), uint32(0x00000000), uint32(0x767676FF), uint32(0xFFFFFF80), uint32(0x00000080), false, 0.0)
	f.Add(uint32(0x204060FF), uint32(0x305070FF), uint32(0x406080FF), uint32(0xFFFFFFFF), uint32(0x808080FF), uint32(0xFFFFFF00), uint32(0x404040FF), true, math.Inf(1))
	f.Add(uint32(0x204060FF), uint32(0x305070FF), uint32(0x406080FF), uint32(0xFFFFFFFF), uint32(0x808080FF), uint32(0x000000FF), uint32(0x404040FF), false, -2.0)

	f.Fuzz(func(t *testing.T, fillB, hoverB, pressedB, inkB, refB, overlayB, fallbackB uint32, dark bool, floor float64) {
		states := SolidStates[RGBA]{
			Fill:    unpackRGBA(fillB),
			Hover:   unpackRGBA(hoverB),
			Pressed: unpackRGBA(pressedB),
			Ink:     unpackRGBA(inkB),
		}
		ref := unpackRGBA(refB)
		overlay := unpackRGBA(overlayB)
		fallback := unpackRGBA(fallbackB)

		// 1. FitSolidStates invariants.
		got := testFitter.FitSolidStates(states, dark, ref, floor)
		for name, c := range map[string]RGBA{"Fill": got.Fill, "Hover": got.Hover, "Pressed": got.Pressed} {
			if c.A != 255 {
				t.Fatalf("FitSolidStates returned non-opaque %s=%v (floor=%v)", name, c, floor)
			}
			if cr := refContrast(got.Ink, c); cr < ContrastNormalText {
				t.Fatalf("FitSolidStates %s=%v ink=%v failed 4.5:1 (cr=%v, floor=%v)", name, c, got.Ink, cr, floor)
			}
		}

		// When surround floor is finite, positive, and reachable by at least one pole,
		// every returned fill must meet it.
		white, black := RGBA{255, 255, 255, 255}, RGBA{0, 0, 0, 255}
		if refFinite64(floor) && floor > 0 && (refContrast(white, ref) >= floor || refContrast(black, ref) >= floor) {
			for name, c := range map[string]RGBA{"Fill": got.Fill, "Hover": got.Hover, "Pressed": got.Pressed} {
				if cr := refContrast(c, ref); cr < floor {
					t.Fatalf("FitSolidStates %s=%v failed reachable surround floor=%v against ref=%v (cr=%v)",
						name, c, floor, ref, cr)
				}
			}
		}

		// If input was already valid (opaque, strictly monotonic luminance, passing ink & surround), preserve it verbatim.
		if states.Fill.A == 255 && states.Hover.A == 255 && states.Pressed.A == 255 {
			l0, l1, l2 := refLuminance(states.Fill), refLuminance(states.Hover), refLuminance(states.Pressed)
			mono := (l0 < l1 && l1 < l2) || (l0 > l1 && l1 > l2)
			passAll := true
			for _, c := range []RGBA{states.Fill, states.Hover, states.Pressed} {
				if refContrast(states.Ink, c) < ContrastNormalText || (floor != 0 && !(refContrast(c, ref) >= floor)) {
					passAll = false
					break
				}
			}
			if mono && passAll && got != states {
				t.Fatalf("FitSolidStates altered valid authored states %+v -> %+v", states, got)
			}
		}

		// 2. ActionBorder invariants.
		baseOp := RGBA{ref.R, ref.G, ref.B, 255}
		overOp := RGBA{overlay.R, overlay.G, overlay.B, 255}
		border := testFitter.ActionBorder(states.Fill, ref, overlay, floor, fallback)
		minDual := func(c RGBA) float64 {
			return min(refContrast(c, baseOp), refContrast(c, overOp))
		}
		if minDual(states.Fill) >= floor {
			if border != states.Fill {
				t.Fatalf("ActionBorder altered passing border %v -> %v", states.Fill, border)
			}
		} else {
			if border.A != 255 {
				t.Fatalf("ActionBorder returned non-opaque border %v (floor=%v)", border, floor)
			}
			if refFinite64(floor) && floor >= 1 {
				anyGray := false
				for v := range 256 {
					if minDual(gray(uint8(v))) >= floor {
						anyGray = true
						break
					}
				}
				if anyGray && minDual(border) < floor {
					t.Fatalf("ActionBorder(%v, %v, %v, %v) = %v missed gray-reachable dual contrast (got=%v)",
						states.Fill, baseOp, overOp, floor, border, minDual(border))
				}
			}
		}
	})
}

func FuzzFontStackAndAppearance(f *testing.F) {
	f.Add("", false, "light", false)
	f.Add(" , , \t\n ", true, "black", true)
	f.Add(`"Newsreader";, 'Georgia',`+"\x00\x07 serif", false, "dark", true)
	f.Add("JetBrains Mono, ui-monospace, sans-serif, monospace", true, "", false)
	f.Add("Inter, SYSTEM-UI", false, "unknown", true)
	f.Add("\xff\xfe, 'Menlo'; \"SF Mono\"", true, "BLACK", false)

	generics := map[string]bool{
		"system-ui": true, "ui-sans-serif": true, "-apple-system": true,
		"blinkmacsystemfont": true, "sans-serif": true, "serif": true,
		"ui-serif": true, DefaultMonoFont: true, "ui-monospace": true,
	}

	f.Fuzz(func(t *testing.T, raw string, mono bool, modeStr string, highContrast bool) {
		if len(raw) > 2048 {
			raw = raw[:2048]
		}
		if len(modeStr) > 64 {
			modeStr = modeStr[:64]
		}

		// 1. NormalizeFontStack independent oracle + hygiene + idempotence.
		got := NormalizeFontStack(raw, mono)
		if !utf8.ValidString(got) {
			t.Fatalf("NormalizeFontStack(%q, %v) emitted invalid UTF-8: %q", raw, mono, got)
		}
		for _, r := range got {
			if unicode.IsControl(r) || r == ';' || r == '\'' || r == '"' {
				t.Fatalf("NormalizeFontStack(%q, %v) leaked forbidden rune %U in %q", raw, mono, r, got)
			}
		}
		if again := NormalizeFontStack(got, mono); again != got {
			t.Fatalf("NormalizeFontStack(%q, %v) not idempotent: %q -> %q", raw, mono, got, again)
		}

		// Independent reference parser.
		var parts []string
		hasGeneric := false
		for _, seg := range strings.Split(raw, ",") {
			var b strings.Builder
			for _, r := range seg {
				if unicode.IsControl(r) || r == ';' || r == '\'' || r == '"' {
					continue
				}
				b.WriteRune(r)
			}
			clean := strings.TrimSpace(b.String())
			if clean == "" {
				continue
			}
			if generics[strings.ToLower(clean)] {
				if mono {
					continue
				}
				hasGeneric = true
			}
			parts = append(parts, clean)
		}
		if mono {
			parts = append(parts, DefaultMonoFont)
		} else if len(parts) > 0 && !hasGeneric {
			parts = append(parts, "system-ui")
		}
		want := strings.Join(parts, ", ")
		if got != want {
			t.Fatalf("NormalizeFontStack(%q, %v) = %q, want %q", raw, mono, got, want)
		}

		// 2. TraitsFor independent oracle.
		traits := TraitsFor(AppearanceMode(modeStr), highContrast)
		isBlack := modeStr == "black"
		wantTraits := AppearanceTraits{
			FlatRestingSurfaces: isBlack,
			StrokeElevation:     isBlack,
			SuppressShadows:     isBlack,
			OpaqueFloating:      isBlack,
			StrongBorders:       isBlack || highContrast,
			FocusHalo:           highContrast && !isBlack,
		}
		if traits != wantTraits {
			t.Fatalf("TraitsFor(%q, %v) = %+v, want %+v", modeStr, highContrast, traits, wantTraits)
		}
	})
}
