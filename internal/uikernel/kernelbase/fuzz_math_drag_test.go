package kernelbase

import (
	"math"
	"math/big"
	"math/bits"
	"slices"
	"testing"
	"time"
)

func refFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func refFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func FuzzMathAndPopupInvariants(f *testing.F) {
	nan32, inf32, ninf32 := float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))
	nan64, inf64, ninf64 := math.NaN(), math.Inf(1), math.Inf(-1)
	negZero32 := float32(math.Copysign(0, -1))
	negZero64 := math.Copysign(0, -1)

	f.Add(float32(0.5), float32(0), float32(1), float32(0.25), 0.5, 0.0, 1.0, uint64(10), uint64(20))
	f.Add(nan32, inf32, ninf32, nan32, nan64, inf64, ninf64, uint64(math.MaxUint64), uint64(1))
	f.Add(negZero32, float32(-1), float32(1), float32(0), negZero64, -1.0, 1.0, uint64(0), uint64(0))
	f.Add(float32(math.MaxFloat32), float32(math.MaxFloat32), float32(-math.MaxFloat32), float32(0.5), math.MaxFloat64, -math.MaxFloat64, 0.0, uint64(math.MaxUint64-5), uint64(5))
	f.Add(float32(-math.MaxFloat32), float32(math.MaxFloat32), float32(10), float32(1), -math.MaxFloat64, math.MaxFloat64, 0.0, uint64(math.MaxUint64-5), uint64(6))
	f.Add(float32(math.SmallestNonzeroFloat32), float32(0), float32(1), float32(1e-20), math.SmallestNonzeroFloat64, 0.0, 1e-300, uint64(1<<63), uint64(1<<63))
	f.Add(float32(1<<26), float32(1), float32(500), float32(24), 0.25, 0.75, 1e-3, uint64(42), uint64(99))
	f.Add(float32(100), float32(50), float32(20), float32(12), 2.0, 1.0, 1.5, uint64(7), uint64(8))

	f.Fuzz(func(t *testing.T, f1, f2, f3, f4 float32, d1, d2, d3 float64, u1, u2 uint64) {
		// Finiteness predicates.
		if IsFinite32(f1) != refFinite32(f1) {
			t.Fatalf("IsFinite32(%v) mismatch", f1)
		}
		if IsFinite64(d1) != refFinite64(d1) {
			t.Fatalf("IsFinite64(%v) mismatch", d1)
		}
		rect := Rect{X: f1, Y: f2, W: f3, H: f4}
		wantFiniteRect := refFinite32(f1) && refFinite32(f2) && refFinite32(f3) && refFinite32(f4)
		if IsFiniteRect(rect) != wantFiniteRect {
			t.Fatalf("IsFiniteRect(%+v) = %v, want %v", rect, IsFiniteRect(rect), wantFiniteRect)
		}

		// FiniteOrZero / NonNegFinite / ClampNonNeg / PosFinite / Abs.
		foz32 := FiniteOrZero32(f1)
		if !refFinite32(foz32) || (refFinite32(f1) && foz32 != f1) || (!refFinite32(f1) && foz32 != 0) {
			t.Fatalf("FiniteOrZero32(%v) = %v", f1, foz32)
		}
		if FiniteOrZero32(foz32) != foz32 {
			t.Fatalf("FiniteOrZero32 not idempotent on %v", f1)
		}
		foz64 := FiniteOrZero64(d1)
		if !refFinite64(foz64) || (refFinite64(d1) && foz64 != d1) || (!refFinite64(d1) && foz64 != 0) {
			t.Fatalf("FiniteOrZero64(%v) = %v", d1, foz64)
		}

		nn32 := NonNegFinite32(f1)
		if !refFinite32(nn32) || nn32 < 0 || NonNegFinite32(nn32) != nn32 {
			t.Fatalf("NonNegFinite32(%v) = %v", f1, nn32)
		}
		if math.Float32bits(f1) == math.Float32bits(float32(math.Copysign(0, -1))) && math.Float32bits(nn32) != math.Float32bits(f1) {
			t.Fatalf("NonNegFinite32(-0) dropped sign bit")
		}
		cnn32 := ClampNonNeg32(f1)
		if !refFinite32(cnn32) || cnn32 < 0 || math.Signbit(float64(cnn32)) {
			t.Fatalf("ClampNonNeg32(%v) = %v (signbit=%v)", f1, cnn32, math.Signbit(float64(cnn32)))
		}
		if (refFinite32(f1) && f1 > 0) != PosFinite32(f1) {
			t.Fatalf("PosFinite32(%v) mismatch", f1)
		}
		pfd := PosFiniteOrDefault32(f1, f2)
		if PosFinite32(f1) {
			if pfd != f1 {
				t.Fatalf("PosFiniteOrDefault32(%v, %v) = %v, want %v", f1, f2, pfd, f1)
			}
		} else if math.Float32bits(pfd) != math.Float32bits(f2) {
			t.Fatalf("PosFiniteOrDefault32(%v, %v) fallback bits mismatch: %v", f1, f2, pfd)
		}

		abs32 := Abs32(f1)
		if math.IsNaN(float64(f1)) {
			if !math.IsNaN(float64(abs32)) {
				t.Fatalf("Abs32(NaN) = %v, want NaN", abs32)
			}
		} else if f1 < 0 {
			if abs32 != -f1 {
				t.Fatalf("Abs32(%v) = %v, want %v", f1, abs32, -f1)
			}
		} else if math.Float32bits(abs32) != math.Float32bits(f1) {
			t.Fatalf("Abs32(%v) altered bits to %v", f1, abs32)
		}

		// Clamp32 / Clamp64 with finite bounds.
		if refFinite32(f2) && refFinite32(f3) {
			cl := Clamp32(f1, f2, f3)
			if !refFinite32(cl) {
				t.Fatalf("Clamp32(%v, %v, %v) = %v non-finite", f1, f2, f3, cl)
			}
			if f3 < f2 || math.IsNaN(float64(f1)) {
				if cl != f2 {
					t.Fatalf("Clamp32(%v, %v, %v) = %v, want lo %v", f1, f2, f3, cl, f2)
				}
			} else {
				if cl < f2 || cl > f3 {
					t.Fatalf("Clamp32(%v, %v, %v) = %v out of range", f1, f2, f3, cl)
				}
				if Clamp32(cl, f2, f3) != cl {
					t.Fatalf("Clamp32 not idempotent on (%v, %v, %v)", f1, f2, f3)
				}
				if refFinite32(f4) {
					cl2 := Clamp32(f4, f2, f3)
					if refFinite32(f1) && f1 <= f4 && cl > cl2 {
						t.Fatalf("Clamp32 not monotone: %v <= %v gave %v > %v", f1, f4, cl, cl2)
					}
				}
			}
		}
		if refFinite64(d2) && refFinite64(d3) {
			cl := Clamp64(d1, d2, d3)
			if !refFinite64(cl) {
				t.Fatalf("Clamp64(%v, %v, %v) = %v non-finite", d1, d2, d3, cl)
			}
			if d3 < d2 || math.IsNaN(d1) {
				if cl != d2 {
					t.Fatalf("Clamp64(%v, %v, %v) = %v, want lo %v", d1, d2, d3, cl, d2)
				}
			} else if cl < d2 || cl > d3 || Clamp64(cl, d2, d3) != cl {
				t.Fatalf("Clamp64(%v, %v, %v) = %v invalid", d1, d2, d3, cl)
			}
		}

		// Clamp01 / Clamp01_64.
		cl01 := Clamp01(f1)
		if !refFinite32(cl01) || cl01 < 0 || cl01 > 1 || Clamp01(cl01) != cl01 {
			t.Fatalf("Clamp01(%v) = %v", f1, cl01)
		}
		if refFinite32(f1) && refFinite32(f2) && f1 <= f2 && Clamp01(f1) > Clamp01(f2) {
			t.Fatalf("Clamp01 not monotone: %v <= %v", f1, f2)
		}
		cl0164 := Clamp01_64(d1)
		if !refFinite64(cl0164) || cl0164 < 0 || cl0164 > 1 || Clamp01_64(cl0164) != cl0164 {
			t.Fatalf("Clamp01_64(%v) = %v", d1, cl0164)
		}
		if refFinite64(d1) && refFinite64(d2) && d1 <= d2 && Clamp01_64(d1) > Clamp01_64(d2) {
			t.Fatalf("Clamp01_64 not monotone: %v <= %v", d1, d2)
		}

		// Saturate32 / FiniteAdd32 / FiniteSub32 / FiniteLerp32.
		sat := Saturate32(d1)
		if !refFinite32(sat) {
			t.Fatalf("Saturate32(%v) = %v non-finite", d1, sat)
		}
		if refFinite64(d1) && refFinite64(d2) && d1 <= d2 && Saturate32(d1) > Saturate32(d2) {
			t.Fatalf("Saturate32 not monotone: %v <= %v", d1, d2)
		}

		addAB := FiniteAdd32(f1, f2)
		addBA := FiniteAdd32(f2, f1)
		if !refFinite32(addAB) || addAB != addBA {
			t.Fatalf("FiniteAdd32(%v, %v) = %v, reverse = %v", f1, f2, addAB, addBA)
		}
		subAB := FiniteSub32(f1, f2)
		if !refFinite32(subAB) {
			t.Fatalf("FiniteSub32(%v, %v) = %v non-finite", f1, f2, subAB)
		}
		if refFinite32(f1) && refFinite32(f2) {
			wantAdd := Saturate32(float64(f1) + float64(f2))
			if addAB != wantAdd {
				t.Fatalf("FiniteAdd32(%v, %v) = %v, want %v", f1, f2, addAB, wantAdd)
			}
			wantSub := Saturate32(float64(f1) - float64(f2))
			if subAB != wantSub {
				t.Fatalf("FiniteSub32(%v, %v) = %v, want %v", f1, f2, subAB, wantSub)
			}
			if FiniteLerp32(f1, f2, 0) != f1 || FiniteLerp32(f1, f2, 1) != f2 {
				t.Fatalf("FiniteLerp32(%v, %v, 0/1) endpoint mismatch", f1, f2)
			}
		}
		lerp := FiniteLerp32(f1, f2, f3)
		if !refFinite32(lerp) {
			t.Fatalf("FiniteLerp32(%v, %v, %v) = %v non-finite", f1, f2, f3, lerp)
		}

		// Smoothstep64 / Smoothstep32.
		ss64 := Smoothstep64(d1, d2, d3)
		if !refFinite64(ss64) || ss64 < 0 || ss64 > 1 {
			t.Fatalf("Smoothstep64(%v, %v, %v) = %v out of [0,1]", d1, d2, d3, ss64)
		}
		ss32 := Smoothstep32(f1, f2, f3)
		if !refFinite32(ss32) || ss32 < 0 || ss32 > 1 {
			t.Fatalf("Smoothstep32(%v, %v, %v) = %v out of [0,1]", f1, f2, f3, ss32)
		}
		if !refFinite64(d1) || !refFinite64(d2) || !refFinite64(d3) {
			if ss64 != 0 {
				t.Fatalf("Smoothstep64 non-finite input returned %v, want 0", ss64)
			}
		} else if d1 < d2 && refFinite64(d2-d1) {
			if Smoothstep64(d1, d2, d1) != 0 || Smoothstep64(d1, d2, d2) != 1 {
				t.Fatalf("Smoothstep64 boundary mismatch on [%v, %v]", d1, d2)
			}
			// Monotonicity on ordered pair (d3, d4).
			d4 := float64(f4)
			if refFinite64(d4) && d3 <= d4 && Smoothstep64(d1, d2, d3) > Smoothstep64(d1, d2, d4) {
				t.Fatalf("Smoothstep64 not monotone on [%v, %v] for %v <= %v", d1, d2, d3, d4)
			}
		}

		// Easing curves: range, finiteness, endpoints, monotonicity, and symmetry.
		for _, pair := range []struct {
			name string
			fn   func(float64) float64
			sym  bool
		}{
			{"EaseOutQuad", EaseOutQuad, false},
			{"EaseInOutQuad", EaseInOutQuad, true},
			{"EaseInOutCubic64", EaseInOutCubic64, true},
		} {
			v := pair.fn(d1)
			if !refFinite64(v) || v < 0 || v > 1 {
				t.Fatalf("%s(%v) = %v out of [0,1]", pair.name, d1, v)
			}
			if refFinite64(d1) && refFinite64(d2) && d1 <= d2 && v > pair.fn(d2) {
				t.Fatalf("%s not monotone: %v <= %v gave %v > %v", pair.name, d1, d2, v, pair.fn(d2))
			}
			if pair.sym && refFinite64(d1) && d1 >= 0 && d1 <= 1 {
				if diff := math.Abs(v + pair.fn(1-d1) - 1); diff > 1e-12 {
					t.Fatalf("%s symmetry broken at %v: f(t)+f(1-t)=%v", pair.name, d1, v+pair.fn(1-d1))
				}
			}
		}
		ec := EaseOutCubic(f1)
		if !refFinite32(ec) || ec < 0 || ec > 1 {
			t.Fatalf("EaseOutCubic(%v) = %v out of [0,1]", f1, ec)
		}
		if refFinite32(f1) && refFinite32(f2) && f1 <= f2 && ec > EaseOutCubic(f2) {
			t.Fatalf("EaseOutCubic not monotone: %v <= %v", f1, f2)
		}

		// SaturatingAddUint64 against math/bits.Add64 independent oracle.
		gotSum, gotOv := SaturatingAddUint64(u1, u2)
		rawSum, carry := bits.Add64(u1, u2, 0)
		wantOv := carry != 0
		wantSum := rawSum
		if wantOv {
			wantSum = math.MaxUint64
		}
		if gotSum != wantSum || gotOv != wantOv {
			t.Fatalf("SaturatingAddUint64(%d, %d) = (%d, %v), want (%d, %v)", u1, u2, gotSum, gotOv, wantSum, wantOv)
		}

		// PointerMoved independent oracle + symmetry + reflexivity.
		gotMoved := PointerMoved(f1, f2, f3, f4, d1)
		wantMoved := false
		if refFinite32(f1) && refFinite32(f2) && refFinite32(f3) && refFinite32(f4) && !math.IsNaN(d1) {
			if d1 <= 0 {
				wantMoved = f1 != f3 || f2 != f4
			} else {
				wantMoved = math.Abs(float64(f1)-float64(f3)) > d1 || math.Abs(float64(f2)-float64(f4)) > d1
			}
		}
		if gotMoved != wantMoved {
			t.Fatalf("PointerMoved(%v,%v,%v,%v,%v) = %v, want %v", f1, f2, f3, f4, d1, gotMoved, wantMoved)
		}
		if PointerMoved(f3, f4, f1, f2, d1) != gotMoved {
			t.Fatalf("PointerMoved asymmetric on (%v,%v) vs (%v,%v) tol=%v", f1, f2, f3, f4, d1)
		}
		if PointerMoved(f1, f2, f1, f2, d1) {
			t.Fatalf("PointerMoved reported movement for identical coordinates (%v,%v)", f1, f2)
		}

		// PopupMaxHeight and ClampPopupWidth invariants + independent oracle.
		pmh := PopupMaxHeight(f1, f2, f3, f4)
		if !refFinite32(pmh) || pmh < 0 {
			t.Fatalf("PopupMaxHeight(%v,%v,%v,%v) = %v invalid", f1, f2, f3, f4, pmh)
		}
		winH := float64(0)
		if refFinite32(f2) && f2 > 0 {
			winH = float64(f2)
		}
		margin := float64(0)
		if refFinite32(f4) && f4 > 0 {
			margin = float64(f4)
		}
		availH := float64(0)
		if winH > margin {
			availH = winH - margin
		}
		reqH := float64(0)
		if refFinite32(f1) && f1 > 0 {
			reqH = float64(f1)
		} else if refFinite32(f3) && f3 > 0 {
			reqH = float64(f3)
		}
		wantPMH := Saturate32(min(reqH, availH))
		if pmh != wantPMH {
			t.Fatalf("PopupMaxHeight(%v,%v,%v,%v) = %v, want %v", f1, f2, f3, f4, pmh, wantPMH)
		}

		cpw := ClampPopupWidth(f1, f2, f4)
		if !refFinite32(cpw) || cpw < 0 {
			t.Fatalf("ClampPopupWidth(%v,%v,%v) = %v invalid", f1, f2, f4, cpw)
		}
		if ClampPopupWidth(cpw, f2, f4) != cpw {
			t.Fatalf("ClampPopupWidth not idempotent on (%v,%v,%v): %v", f1, f2, f4, cpw)
		}
		wIn := float64(0)
		if refFinite32(f1) && f1 > 0 {
			wIn = float64(f1)
		}
		wantCPW := Saturate32(min(wIn, availH))
		if cpw != wantCPW {
			t.Fatalf("ClampPopupWidth(%v,%v,%v) = %v, want %v", f1, f2, f4, cpw, wantCPW)
		}
	})
}

func FuzzTimePhase(f *testing.F) {
	f.Add(int64(3), uint32(0), int64(0), uint32(0), int64(6*time.Second))
	f.Add(int64(-3), uint32(0), int64(-10), uint32(500_000_000), int64(6*time.Second))
	f.Add(int64(-1), uint32(500_000_000), int64(-5), uint32(900_000_000), int64(2*time.Second))
	f.Add(int64(10_000_000), uint32(123_456_789), int64(0), uint32(0), int64(math.MaxInt64))
	f.Add(int64(10_000_000), uint32(999_999_999), int64(-10_000_000_000), uint32(999_999_999), int64(1<<53+1))
	f.Add(int64(16_725_225_600), uint32(150_000_000), int64(-8_520_336_000), uint32(900_000_000), int64(time.Second))
	f.Add(int64(42), uint32(999_999_999), int64(42), uint32(0), int64(1))
	f.Add(int64(100), uint32(0), int64(200), uint32(0), int64(0))
	f.Add(int64(100), uint32(0), int64(50), uint32(0), int64(-time.Second))
	f.Add(int64(100), uint32(0), int64(50), uint32(0), int64(math.MinInt64))
	f.Add(int64(4503599), uint32(627370496), int64(0), uint32(0), int64(1<<53+1))

	bigBillion := big.NewInt(int64(time.Second))
	const maxUnixSec = int64(1e15)

	totalNanosBig := func(sec int64, ns int) *big.Int {
		v := new(big.Int).Mul(big.NewInt(sec), bigBillion)
		return v.Add(v, big.NewInt(int64(ns)))
	}

	f.Fuzz(func(t *testing.T, rawSec1 int64, rawNs1 uint32, rawSec2 int64, rawNs2 uint32, periodNs int64) {
		sec1 := rawSec1
		if sec1 > maxUnixSec {
			sec1 = maxUnixSec
		} else if sec1 < -maxUnixSec {
			sec1 = -maxUnixSec
		}
		sec2 := rawSec2
		if sec2 > maxUnixSec {
			sec2 = maxUnixSec
		} else if sec2 < -maxUnixSec {
			sec2 = -maxUnixSec
		}
		ns1 := int(rawNs1 % 1_000_000_000)
		ns2 := int(rawNs2 % 1_000_000_000)

		now := time.Unix(sec1, int64(ns1)).UTC()
		start := time.Unix(sec2, int64(ns2)).UTC()
		period := time.Duration(periodNs)

		// 1. CyclePhase64 independent big.Int / big.Rat oracle.
		gotCycle := CyclePhase64(now, period)
		if !refFinite64(gotCycle) || gotCycle < 0 || gotCycle >= 1 {
			t.Fatalf("CyclePhase64(%v, %v) = %v out of [0,1)", now, period, gotCycle)
		}
		if period <= 0 {
			if gotCycle != 0 {
				t.Fatalf("CyclePhase64(%v, %v) = %v, want 0", now, period, gotCycle)
			}
		} else {
			pBig := big.NewInt(int64(period))
			t1 := totalNanosBig(now.Unix(), now.Nanosecond())
			rem := new(big.Int).Mod(t1, pBig) // Euclidean modulo in [0, pBig).
			wantCycle, _ := new(big.Rat).SetFrac(rem, pBig).Float64()
			if wantCycle >= 1 {
				wantCycle = math.Nextafter(1, 0)
			}
			if gotCycle != wantCycle {
				t.Fatalf("CyclePhase64(sec=%d ns=%d, period=%d) = %.17g, want %.17g",
					sec1, ns1, period, gotCycle, wantCycle)
			}
		}

		// 2. ElapsedLoopPhase independent big.Int / big.Rat oracle.
		gotElapsed := ElapsedLoopPhase(now, start, period)
		if !refFinite32(gotElapsed) || gotElapsed < 0 || gotElapsed >= 1 {
			t.Fatalf("ElapsedLoopPhase(%v, %v, %v) = %v out of [0,1)", now, start, period, gotElapsed)
		}
		tNow := totalNanosBig(now.Unix(), now.Nanosecond())
		tStart := totalNanosBig(start.Unix(), start.Nanosecond())
		diff := new(big.Int).Sub(tNow, tStart)
		if period <= 0 || diff.Sign() <= 0 {
			if gotElapsed != 0 {
				t.Fatalf("ElapsedLoopPhase(diff=%v, period=%d) = %v, want 0", diff, period, gotElapsed)
			}
		} else {
			pBig := big.NewInt(int64(period))
			rem := new(big.Int).Mod(diff, pBig)
			want64, _ := new(big.Rat).SetFrac(rem, pBig).Float64()
			if want64 >= 1 {
				want64 = math.Nextafter(1, 0)
			}
			want32 := float32(want64)
			if want32 >= 1 {
				want32 = math.Nextafter32(1, 0)
			}
			if gotElapsed != want32 {
				t.Fatalf("ElapsedLoopPhase(now=%d.%09d, start=%d.%09d, period=%d) = %.9g, want %.9g",
					sec1, ns1, sec2, ns2, period, gotElapsed, want32)
			}
		}
	})
}

func FuzzDragGeomAndPermutation(f *testing.F) {
	nan32, inf32, ninf32 := float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))
	f.Add([]byte{0, 10, 44, 80, 128, 40}, 0, 1, 1, float32(40), float32(5), float32(0.12), float32(40), float32(12), float32(20), false)
	f.Add([]byte{128, 40, 44, 80, 0, 40}, 2, 1, 1, float32(40), float32(5), float32(0.12), float32(40), float32(-25), float32(20), true)
	f.Add([]byte{10, 0, 20, 255, 30, 50}, 1, 2, 0, nan32, nan32, inf32, nan32, nan32, nan32, false)
	f.Add([]byte{0, 10, 10, 10, 20, 10}, 0, 2, 1, inf32, float32(10), float32(1), float32(10), inf32, float32(20), false)
	f.Add([]byte{0, 10, 10, 10, 20, 10}, 2, 0, 1, ninf32, inf32, float32(0.5), float32(-10), ninf32, inf32, true)
	f.Add([]byte{}, -1, 0, 0, float32(0), float32(0), float32(0), float32(0), float32(0), float32(-5), false)
	f.Add([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, 0, 4, 2, float32(math.MaxFloat32), float32(100), float32(0.25), float32(math.MaxFloat32), float32(math.MaxFloat32), float32(math.MaxFloat32), false)
	f.Add([]byte{80, 254, 255, 20}, 2, 3, 2, float32(0), float32(1), float32(1), float32(1), float32(1), float32(1), false)

	f.Fuzz(func(t *testing.T, raw []byte, fromRaw, toRaw, curRaw int, pos, hystCap, hystFrac, step, vel, maxAbs float32, reversed bool) {
		// Decode up to 16 slots, injecting special IEEE edge cases via sentinel byte patterns.
		n := len(raw) / 2
		if n > 16 {
			n = 16
		}
		decodeCoord := func(b byte) float32 {
			switch b {
			case 251:
				return float32(math.NaN())
			case 252:
				return float32(math.Inf(1))
			case 253:
				return float32(math.Inf(-1))
			case 254:
				return math.MaxFloat32
			case 255:
				return -math.MaxFloat32
			default:
				return float32(int(b) - 80)
			}
		}
		decodeExtent := func(b byte) float32 {
			switch b {
			case 251:
				return float32(math.NaN())
			case 252:
				return float32(math.Inf(1))
			case 253:
				return float32(math.Inf(-1))
			case 254:
				return math.MaxFloat32
			case 255:
				return -10
			default:
				return float32(int(b) - 20)
			}
		}

		slots := make([]SlotSpan, n)
		for i := range n {
			slots[i] = SlotSpan{
				Start:  decodeCoord(raw[2*i]),
				Extent: decodeExtent(raw[2*i+1]),
			}
		}
		at := func(i int) SlotSpan { return slots[i] }

		// 1. SlotsSpan independent oracle.
		gotMin, gotMax := SlotsSpan(n, at)
		if !refFinite32(gotMin) || !refFinite32(gotMax) {
			t.Fatalf("SlotsSpan returned non-finite (%v, %v)", gotMin, gotMax)
		}
		var wantMin, wantMax float32
		found := false
		for _, s := range slots {
			if !refFinite32(s.Start) || !refFinite32(s.Extent) {
				continue
			}
			ext := s.Extent
			if ext < 0 {
				ext = 0
			}
			end := s.Start + ext
			if !refFinite32(end) {
				continue
			}
			if !found || s.Start < wantMin {
				wantMin = s.Start
			}
			if !found || end > wantMax {
				wantMax = end
			}
			found = true
		}
		if found {
			if gotMin != wantMin || gotMax != wantMax || gotMin > gotMax {
				t.Fatalf("SlotsSpan = (%v, %v), want (%v, %v)", gotMin, gotMax, wantMin, wantMax)
			}
		} else if gotMin != 0 || gotMax != 0 {
			t.Fatalf("SlotsSpan with no valid slots = (%v, %v), want (0, 0)", gotMin, gotMax)
		}

		// Bound indices to exercise both in-range and out-of-range paths.
		mapIdx := func(v int) int {
			if n == 0 {
				return v % 3
			}
			mod := v % (n + 4)
			if mod < 0 {
				mod += n + 4
			}
			return mod - 2 // covers [-2, n+1]
		}
		from := mapIdx(fromRaw)
		to := mapIdx(toRaw)
		curTo := mapIdx(curRaw)

		// 2. SlotLanding finite & independent oracle.
		refLanding := func(fIdx, tIdx int) (float32, bool) {
			if n <= 0 || fIdx < 0 || fIdx >= n || tIdx < 0 || tIdx >= n {
				return 0, false
			}
			ts := slots[tIdx]
			if !refFinite32(ts.Start) || !refFinite32(ts.Extent) {
				return 0, false
			}
			tExt := max(float32(0), ts.Extent)
			tEnd := ts.Start + tExt
			if !refFinite32(tEnd) {
				return 0, false
			}
			if (!reversed && tIdx > fIdx) || (reversed && tIdx < fIdx) {
				mExt := slots[fIdx].Extent
				if !refFinite32(mExt) {
					return 0, false
				}
				p := tEnd - max(float32(0), mExt)
				if !refFinite32(p) {
					return 0, false
				}
				return p, true
			}
			return ts.Start, true
		}
		gotLanding := SlotLanding(n, at, from, to, reversed)
		if !refFinite32(gotLanding) {
			t.Fatalf("SlotLanding returned non-finite %v", gotLanding)
		}
		wantLanding, _ := refLanding(from, to)
		if gotLanding != wantLanding {
			t.Fatalf("SlotLanding(%d->%d, rev=%v) = %v, want %v", from, to, reversed, gotLanding, wantLanding)
		}

		// 3. NearestSlot independent reference oracle (including tie-breaking and hysteresis).
		gotNearest := NearestSlot(n, at, from, curTo, pos, hystCap, hystFrac, reversed)
		wantNearest := from
		if n > 0 && from >= 0 && from < n && !math.IsNaN(float64(pos)) {
			bestIdx := -1
			var bestP, curP, curExt float32
			curOK := false
			refDelta := func(a, b float64) float64 {
				p64 := float64(pos)
				if p64 >= a && p64 >= b {
					return b - a
				}
				if p64 <= a && p64 <= b {
					return a - b
				}
				return math.Abs(p64-a) - math.Abs(p64-b)
			}
			for i := range n {
				p, ok := refLanding(from, i)
				if !ok {
					continue
				}
				if i == curTo {
					curP, curExt, curOK = p, max(float32(0), slots[i].Extent), true
				}
				if bestIdx < 0 {
					bestIdx, bestP = i, p
					continue
				}
				d := refDelta(float64(p), float64(bestP))
				if d < 0 || (d == 0 && i == from) {
					bestIdx, bestP = i, p
				}
			}
			if bestIdx >= 0 {
				wantNearest = bestIdx
				if curOK && curTo != bestIdx && refFinite32(pos) && refFinite32(hystFrac) && hystFrac > 0 && hystCap > 0 {
					hyst := min(float64(hystCap), float64(curExt)*float64(hystFrac))
					if refDelta(float64(curP), float64(bestP)) <= hyst {
						wantNearest = curTo
					}
				}
			}
		}
		if gotNearest != wantNearest {
			t.Fatalf("NearestSlot(n=%d from=%d cur=%d pos=%v cap=%v frac=%v rev=%v) = %d, want %d",
				n, from, curTo, pos, hystCap, hystFrac, reversed, gotNearest, wantNearest)
		}
		if n > 0 && from >= 0 && from < n && (gotNearest < 0 || gotNearest >= n) {
			t.Fatalf("NearestSlot returned out-of-range index %d for n=%d", gotNearest, n)
		}

		// 4. MovedSourceIndex bijection and NeighborShift displacement oracle.
		permN := n
		if permN == 0 {
			permN = 1
		}
		pFrom := fromRaw % permN
		if pFrom < 0 {
			pFrom += permN
		}
		pTo := toRaw % permN
		if pTo < 0 {
			pTo += permN
		}
		// Build explicit splice permutation: remove pFrom, insert at pTo.
		orig := make([]int, permN)
		for i := range permN {
			orig[i] = i
		}
		moved := slices.Clone(orig)
		item := moved[pFrom]
		moved = slices.Delete(moved, pFrom, pFrom+1)
		moved = slices.Insert(moved, pTo, item)

		seen := make([]bool, permN)
		newSlotOf := make([]int, permN)
		for slot := range permN {
			src := MovedSourceIndex(slot, pFrom, pTo)
			if src != moved[slot] {
				t.Fatalf("MovedSourceIndex(slot=%d, %d->%d) = %d, want %d", slot, pFrom, pTo, src, moved[slot])
			}
			if seen[src] {
				t.Fatalf("MovedSourceIndex(%d->%d) duplicated source %d", pFrom, pTo, src)
			}
			seen[src] = true
			newSlotOf[src] = slot
		}
		// Out-of-range slots remain identity.
		if MovedSourceIndex(-1, pFrom, pTo) != -1 || MovedSourceIndex(permN, pFrom, pTo) != permN {
			t.Fatalf("MovedSourceIndex mutated out-of-range slot")
		}

		// NeighborShift geometric consistency on a uniform stride grid.
		for j := range permN {
			shift := NeighborShift(j, pFrom, pTo, step, reversed)
			if !refFinite32(shift) {
				t.Fatalf("NeighborShift returned non-finite %v", shift)
			}
			if !refFinite32(step) || step == 0 {
				if shift != 0 {
					t.Fatalf("NeighborShift non-zero %v for step=%v", shift, step)
				}
				continue
			}
			if j == pFrom {
				if shift != 0 {
					t.Fatalf("NeighborShift moved source item itself: %v", shift)
				}
				continue
			}
			sign := float64(1)
			if reversed {
				sign = -1
			}
			wantShift := sign * float64(newSlotOf[j]-j) * float64(step)
			if math.Abs(float64(shift)-wantShift) > 1e-4*max(1, math.Abs(wantShift)) {
				t.Fatalf("NeighborShift(j=%d, %d->%d, step=%v, rev=%v) = %v, want %v",
					j, pFrom, pTo, step, reversed, shift, wantShift)
			}
		}

		// 5. ClampVelocity independent oracle.
		cv := ClampVelocity(vel, maxAbs)
		if math.IsNaN(float64(cv)) {
			t.Fatalf("ClampVelocity(%v, %v) returned NaN", vel, maxAbs)
		}
		if math.IsNaN(float64(vel)) || math.IsNaN(float64(maxAbs)) || maxAbs <= 0 {
			if cv != 0 {
				t.Fatalf("ClampVelocity(%v, %v) = %v, want 0", vel, maxAbs, cv)
			}
		} else if refFinite32(maxAbs) {
			if !refFinite32(cv) || cv < -maxAbs || cv > maxAbs {
				t.Fatalf("ClampVelocity(%v, %v) = %v out of [-%v, %v]", vel, maxAbs, cv, maxAbs, maxAbs)
			}
			if ClampVelocity(cv, maxAbs) != cv {
				t.Fatalf("ClampVelocity not idempotent on (%v, %v)", vel, maxAbs)
			}
		} else if cv != vel {
			t.Fatalf("ClampVelocity(%v, +Inf) = %v, want %v", vel, cv, vel)
		}
	})
}
