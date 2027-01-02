package backdropcore

import (
	"math"
	"testing"
	"time"
)

func TestNormalizeExitDefaultsAndClamps(t *testing.T) {
	if got := NormalizeExitStyle(""); got != ExitRipple {
		t.Fatalf("empty style = %q, want %q", got, ExitRipple)
	}
	if got := NormalizeExitStyle("unknown"); got != ExitRipple {
		t.Fatalf("unknown style = %q, want %q", got, ExitRipple)
	}
	for _, want := range []ExitStyle{ExitRipple, ExitZoomFade, ExitSweep} {
		if got := NormalizeExitStyle(want); got != want {
			t.Fatalf("style %q normalized to %q", want, got)
		}
	}

	if got := NormalizeExitDuration(0); got != DefaultExitDuration {
		t.Fatalf("zero duration = %v, want %v", got, DefaultExitDuration)
	}
	if got := NormalizeExitDuration(-time.Second); got != DefaultExitDuration {
		t.Fatalf("negative duration = %v, want %v", got, DefaultExitDuration)
	}
	if got := NormalizeExitDuration(10 * time.Millisecond); got != MinExitDuration {
		t.Fatalf("low duration = %v, want %v", got, MinExitDuration)
	}
	if got := NormalizeExitDuration(5 * time.Second); got != MaxExitDuration {
		t.Fatalf("high duration = %v, want %v", got, MaxExitDuration)
	}
	if got := NormalizeExitDuration(500 * time.Millisecond); got != 500*time.Millisecond {
		t.Fatalf("in-range duration = %v, want 500ms", got)
	}

	ox, oy := NormalizeExitOrigin(0, 0)
	if ox != DefaultExitOriginX || oy != DefaultExitOriginY {
		t.Fatalf("zero origin = (%v, %v), want (%v, %v)", ox, oy, DefaultExitOriginX, DefaultExitOriginY)
	}
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	ox, oy = NormalizeExitOrigin(nan, inf)
	if ox != DefaultExitOriginX || oy != DefaultExitOriginY {
		t.Fatalf("non-finite origin = (%v, %v), want defaults", ox, oy)
	}
	ox, oy = NormalizeExitOrigin(-0.2, 1.5)
	if ox != DefaultExitOriginX || oy != DefaultExitOriginY {
		t.Fatalf("out-of-range origin = (%v, %v), want defaults", ox, oy)
	}
	// Independent axis fallback when only one axis is specified.
	ox, oy = NormalizeExitOrigin(0, 0.35)
	if ox != DefaultExitOriginX || oy != 0.35 {
		t.Fatalf("partial origin = (%v, %v), want (%v, 0.35)", ox, oy, DefaultExitOriginX)
	}
}

func TestExitProgressBounds(t *testing.T) {
	t0 := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	dur := 340 * time.Millisecond
	if got := ExitProgress(t0, t0.Add(-50*time.Millisecond), dur); got != 0 {
		t.Fatalf("before start = %v, want 0", got)
	}
	if got := ExitProgress(t0, t0, dur); got != 0 {
		t.Fatalf("at start = %v, want 0", got)
	}
	mid := ExitProgress(t0, t0.Add(170*time.Millisecond), dur)
	if math.Abs(float64(mid)-0.5) > 1e-4 {
		t.Fatalf("midpoint = %v, want 0.5", mid)
	}
	if got := ExitProgress(t0, t0.Add(dur), dur); got != 1 {
		t.Fatalf("at end = %v, want 1", got)
	}
	if got := ExitProgress(t0, t0.Add(time.Second), dur); got != 1 {
		t.Fatalf("past end = %v, want 1", got)
	}
	if got := ExitProgress(t0, t0, 0); got != 1 {
		t.Fatalf("zero duration progress = %v, want 1", got)
	}
}

func evalExit(style ExitStyle, progress, px, py, width, height, originX, originY float32) ExitSample {
	return NewExitFrame(style, progress, width, height, originX, originY).Sample(px, py)
}

func TestEvaluateExitBoundaryAndMonotonicityAllStyles(t *testing.T) {
	const w, h float32 = 800, 600
	points := [][2]float32{
		{0, 0},
		{400, 288},
		{150, 120},
		{790, 590},
		{-40, -40},
		{860, 660},
	}

	for _, style := range []ExitStyle{ExitRipple, ExitZoomFade, ExitSweep} {
		if s := ExitCanvasScale(style, 0); s != 1 {
			t.Fatalf("%s scale(0) = %v, want 1", style, s)
		}
		for _, pt := range points {
			rest := evalExit(style, 0, pt[0], pt[1], w, h, 0.5, 0.48)
			if rest.SeamAlpha != 1 || rest.RimGlow != 0 {
				t.Fatalf("%s at p=0 pt=%v got %+v, want {1, 0}", style, pt, rest)
			}
			done := evalExit(style, 1, pt[0], pt[1], w, h, 0.5, 0.48)
			if done.SeamAlpha != 0 || done.RimGlow != 0 {
				t.Fatalf("%s at p=1 pt=%v got %+v, want {0, 0}", style, pt, done)
			}
			prev := rest.SeamAlpha
			for step := 1; step <= 40; step++ {
				p := float32(step) / 40
				cur := evalExit(style, p, pt[0], pt[1], w, h, 0.5, 0.48)
				if cur.SeamAlpha < 0 || cur.SeamAlpha > 1 || cur.RimGlow < 0 || cur.RimGlow > 1 {
					t.Fatalf("%s at p=%v pt=%v out of [0,1]: %+v", style, p, pt, cur)
				}
				if cur.SeamAlpha > prev+1e-5 {
					t.Fatalf("%s at pt=%v SeamAlpha increased from %v to %v at p=%v", style, pt, prev, cur.SeamAlpha, p)
				}
				prev = cur.SeamAlpha
			}
		}
	}
}

func TestEvaluateExitMidpointChoreographySemantics(t *testing.T) {
	const w, h float32 = 800, 600

	// Ripple with easeOutCubic wavefront and widened 0.40 band:
	// at p=0.28, origin is cleared, mid-radius ring is softly dissolving with RimGlow, and far corner is intact.
	origin := evalExit(ExitRipple, 0.28, 400, 288, w, h, 0.5, 0.48)
	if origin.SeamAlpha != 0 {
		t.Fatalf("ripple origin at p=0.28 SeamAlpha=%v, want 0", origin.SeamAlpha)
	}
	corner := evalExit(ExitRipple, 0.28, 0, 0, w, h, 0.5, 0.48)
	if corner.SeamAlpha <= 0.5 {
		t.Fatalf("ripple far corner at p=0.28 SeamAlpha=%v, want > 0.5", corner.SeamAlpha)
	}
	foundRing := false
	for r := float32(40); r < 460; r += 20 {
		s := evalExit(ExitRipple, 0.28, 400+r, 288, w, h, 0.5, 0.48)
		if s.SeamAlpha > 0 && s.SeamAlpha < 1 && s.RimGlow > 0.1 {
			foundRing = true
			break
		}
	}
	if !foundRing {
		t.Fatal("ripple at p=0.28 did not produce a partial dissolving ring with RimGlow")
	}
	// By p=0.5, the ease-out wavefront has gently reached the outer corner tail.
	if lateCorner := evalExit(ExitRipple, 0.5, 0, 0, w, h, 0.5, 0.48); !(lateCorner.SeamAlpha > 0 && lateCorner.SeamAlpha < 0.5) {
		t.Fatalf("ripple far corner at p=0.5 SeamAlpha=%v, want in (0, 0.5)", lateCorner.SeamAlpha)
	}

	// ZoomFade at p=0.5: uniform smooth fade with subtle outward scale in (1.0, 1.022).
	if math.Abs(float64(ZoomFadeMaxScale)-1.022) > 1e-5 {
		t.Fatalf("ZoomFadeMaxScale = %v, want 1.022", ZoomFadeMaxScale)
	}
	zfA := evalExit(ExitZoomFade, 0.5, 100, 100, w, h, 0.5, 0.48)
	zfB := evalExit(ExitZoomFade, 0.5, 700, 500, w, h, 0.5, 0.48)
	if zfA != zfB || !(zfA.SeamAlpha > 0.2 && zfA.SeamAlpha < 0.5) || zfA.RimGlow != 0 {
		t.Fatalf("zoom-fade midpoint samples unexpected: A=%+v B=%+v", zfA, zfB)
	}
	midScale := ExitCanvasScale(ExitZoomFade, 0.5)
	endScale := ExitCanvasScale(ExitZoomFade, 1)
	if !(midScale > 1 && midScale < ZoomFadeMaxScale) || math.Abs(float64(endScale-ZoomFadeMaxScale)) > 1e-5 {
		t.Fatalf("zoom-fade scale mid=%v end=%v, want (1, %v) and %v", midScale, endScale, ZoomFadeMaxScale, ZoomFadeMaxScale)
	}

	// Sweep at p=0.5: top cleared, middle band dissolving with restrained glint (<=0.38), bottom still visible.
	top := evalExit(ExitSweep, 0.5, 400, 60, w, h, 0.5, 0.48)
	bot := evalExit(ExitSweep, 0.5, 400, 540, w, h, 0.5, 0.48)
	if top.SeamAlpha != 0 {
		t.Fatalf("sweep top at p=0.5 SeamAlpha=%v, want 0", top.SeamAlpha)
	}
	if bot.SeamAlpha <= 0.5 {
		t.Fatalf("sweep bottom at p=0.5 SeamAlpha=%v, want > 0.5", bot.SeamAlpha)
	}
	foundBand := false
	for y := float32(120); y < 500; y += 20 {
		s := evalExit(ExitSweep, 0.5, 400, y, w, h, 0.5, 0.48)
		if s.RimGlow > 0.381 {
			t.Fatalf("sweep rim glint at y=%v = %v, want <= 0.38", y, s.RimGlow)
		}
		if s.SeamAlpha > 0 && s.SeamAlpha < 1 && s.RimGlow > 0.05 {
			foundBand = true
		}
	}
	if !foundBand {
		t.Fatal("sweep at p=0.5 did not produce a partial downward transition band")
	}

	// Non-finite inputs return zero safely without panicking.
	if s := evalExit(ExitRipple, float32(math.NaN()), 100, 100, w, h, 0.5, 0.48); s != (ExitSample{}) {
		t.Fatalf("NaN progress = %+v, want zero", s)
	}
	if s := evalExit(ExitRipple, 0.5, 100, 100, 0, h, 0.5, 0.48); s != (ExitSample{}) {
		t.Fatalf("zero width = %+v, want zero", s)
	}
}

func TestExitFrameSampleRejectsNonFiniteCoordinates(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	badPoints := [][2]float32{
		{nan, 100},
		{100, nan},
		{posInf, 100},
		{100, posInf},
		{negInf, 100},
		{100, negInf},
	}
	for _, style := range []ExitStyle{ExitRipple, ExitSweep, ExitZoomFade} {
		for _, progress := range []float32{0, 0.35, 1} {
			frame := NewExitFrame(style, progress, 800, 600, 0.5, 0.48)
			for _, pt := range badPoints {
				if got := frame.Sample(pt[0], pt[1]); got != (ExitSample{}) {
					t.Errorf("%s p=%v Sample(%v, %v) = %+v, want zero", style, progress, pt[0], pt[1], got)
				}
			}
		}
	}
}

func TestExitFrameSubnormalDimensionsAndExtremePoints(t *testing.T) {
	tiny := float32(math.SmallestNonzeroFloat32)

	// Subnormal height must not overflow 1/height to +Inf and collapse ny=0*+Inf to NaN.
	sweep := NewExitFrame(ExitSweep, 0.01, 400, tiny, 0.5, 0.5)
	top := sweep.Sample(100, 0)
	bot := sweep.Sample(100, tiny)
	if top.SeamAlpha < 0.9 || bot.SeamAlpha < 0.9 {
		t.Fatalf("subnormal ExitSweep collapsed at p=0.01: top=%+v bot=%+v", top, bot)
	}

	// Subnormal ripple dimensions must not overflow 1/maxDist to +Inf.
	ripple := NewExitFrame(ExitRipple, 0.01, 1e-42, 1e-42, 0.5, 0.5)
	far := ripple.Sample(1e-42, 1e-42)
	if far.SeamAlpha < 0.9 {
		t.Fatalf("subnormal ExitRipple far corner collapsed at p=0.01: %+v", far)
	}

	// Far finite point whose px-ox overflows float32 must still retain intact seam alpha.
	huge := NewExitFrame(ExitRipple, 0.2, 1e38, 1e38, 0.5, 0.48)
	outside := huge.Sample(-3e38, 0)
	if outside.SeamAlpha < 0.99 || outside.RimGlow != 0 {
		t.Fatalf("extreme-coordinate ExitRipple collapsed: %+v, want SeamAlpha≈1 RimGlow=0", outside)
	}
}
