package kernelbase

import (
	"math"
	"testing"
	"time"
)

func TestMathFiniteClampAndSaturating(t *testing.T) {
	nan32 := float32(math.NaN())
	posInf32 := float32(math.Inf(1))
	negInf32 := float32(math.Inf(-1))
	negZero32 := float32(math.Copysign(0, -1))
	negZero64 := math.Copysign(0, -1)

	if !IsFinite32(0) || !IsFinite32(-math.MaxFloat32) || !IsFinite32(math.MaxFloat32) {
		t.Fatal("finite float32 rejected")
	}
	if IsFinite32(nan32) || IsFinite32(posInf32) || IsFinite32(negInf32) {
		t.Fatal("non-finite float32 accepted")
	}
	if !IsFinite64(0) || !IsFinite64(math.MaxFloat64) || IsFinite64(math.NaN()) || IsFinite64(math.Inf(1)) || IsFinite64(math.Inf(-1)) {
		t.Fatal("IsFinite64 mismatch")
	}
	if !IsFiniteRect(Rect{1, 2, 3, 4}) || IsFiniteRect(Rect{1, nan32, 3, 4}) || IsFiniteRect(Rect{1, 2, posInf32, 4}) {
		t.Fatal("IsFiniteRect mismatch")
	}
	if FiniteOrZero32(3.5) != 3.5 || FiniteOrZero32(nan32) != 0 || FiniteOrZero32(negInf32) != 0 {
		t.Fatal("FiniteOrZero32 mismatch")
	}
	if FiniteOrZero64(-2.5) != -2.5 || FiniteOrZero64(math.NaN()) != 0 || FiniteOrZero64(math.Inf(1)) != 0 {
		t.Fatal("FiniteOrZero64 mismatch")
	}
	if NonNegFinite32(2) != 2 || NonNegFinite32(-1) != 0 || NonNegFinite32(nan32) != 0 || NonNegFinite32(posInf32) != 0 {
		t.Fatal("NonNegFinite32 mismatch")
	}
	if math.Float32bits(NonNegFinite32(negZero32)) != math.Float32bits(negZero32) {
		t.Fatal("NonNegFinite32 did not preserve negative zero")
	}
	if ClampNonNeg32(2) != 2 || ClampNonNeg32(-1) != 0 || ClampNonNeg32(nan32) != 0 || ClampNonNeg32(posInf32) != 0 {
		t.Fatal("ClampNonNeg32 mismatch")
	}
	if math.Float32bits(ClampNonNeg32(negZero32)) != 0 {
		t.Fatal("ClampNonNeg32 did not normalize negative zero to +0")
	}
	if !PosFinite32(1e-6) || PosFinite32(0) || PosFinite32(-1) || PosFinite32(nan32) || PosFinite32(posInf32) {
		t.Fatal("PosFinite32 mismatch")
	}
	if PosFiniteOrDefault32(4, 9) != 4 || PosFiniteOrDefault32(0, 9) != 9 || PosFiniteOrDefault32(nan32, 9) != 9 || PosFiniteOrDefault32(posInf32, 9) != 9 {
		t.Fatal("PosFiniteOrDefault32 mismatch")
	}
	if Abs32(-3) != 3 || Abs32(3) != 3 || !math.IsNaN(float64(Abs32(nan32))) || math.Float32bits(Abs32(negZero32)) != math.Float32bits(negZero32) {
		t.Fatal("Abs32 mismatch")
	}

	// Clamp32 / Clamp64 edge cases including reversed bounds, infinities, NaN, and signed zero.
	if Clamp32(2, 0, 4) != 2 || Clamp32(-1, 0, 4) != 0 || Clamp32(9, 0, 4) != 4 ||
		Clamp32(nan32, 1, 4) != 1 || Clamp32(posInf32, 1, 4) != 4 || Clamp32(negInf32, 1, 4) != 1 ||
		Clamp32(2, 5, 1) != 5 || math.Float32bits(Clamp32(negZero32, -1, 1)) != math.Float32bits(negZero32) {
		t.Fatal("Clamp32 mismatch")
	}
	if Clamp64(2, 0, 4) != 2 || Clamp64(-1, 0, 4) != 0 || Clamp64(9, 0, 4) != 4 ||
		Clamp64(math.NaN(), 1, 4) != 1 || Clamp64(math.Inf(1), 1, 4) != 4 || Clamp64(math.Inf(-1), 1, 4) != 1 ||
		Clamp64(2, 5, 1) != 5 || math.Float64bits(Clamp64(negZero64, -1, 1)) != math.Float64bits(negZero64) {
		t.Fatal("Clamp64 mismatch")
	}
	if Clamp01(0.25) != 0.25 || Clamp01(-1) != 0 || Clamp01(2) != 1 || Clamp01(nan32) != 0 || Clamp01(posInf32) != 0 || Clamp01(negInf32) != 0 {
		t.Fatal("Clamp01 mismatch")
	}
	if Clamp01_64(0.25) != 0.25 || Clamp01_64(-1) != 0 || Clamp01_64(2) != 1 || Clamp01_64(math.NaN()) != 0 || Clamp01_64(math.Inf(1)) != 0 || Clamp01_64(math.Inf(-1)) != 0 {
		t.Fatal("Clamp01_64 mismatch")
	}

	// Saturating float32 arithmetic.
	if Saturate32(math.NaN()) != 0 || Saturate32(math.Inf(1)) != math.MaxFloat32 || Saturate32(math.Inf(-1)) != -math.MaxFloat32 || Saturate32(42.5) != 42.5 {
		t.Fatal("Saturate32 mismatch")
	}
	if FiniteAdd32(math.MaxFloat32, math.MaxFloat32) != math.MaxFloat32 ||
		FiniteAdd32(-math.MaxFloat32, -math.MaxFloat32) != -math.MaxFloat32 ||
		FiniteAdd32(posInf32, negInf32) != 0 {
		t.Fatal("FiniteAdd32 mismatch")
	}
	if FiniteSub32(math.MaxFloat32, -math.MaxFloat32) != math.MaxFloat32 ||
		FiniteSub32(-math.MaxFloat32, math.MaxFloat32) != -math.MaxFloat32 ||
		FiniteSub32(posInf32, posInf32) != 0 {
		t.Fatal("FiniteSub32 mismatch")
	}
	if got := FiniteLerp32(-math.MaxFloat32, math.MaxFloat32, 0.5); got != 0 {
		t.Fatalf("FiniteLerp32 opposite extremes = %v, want 0", got)
	}
	if got := FiniteLerp32(10, 20, 0.25); got != 12.5 {
		t.Fatalf("FiniteLerp32 normal = %v, want 12.5", got)
	}

	// Rect64 field sanity.
	r64 := Rect64{X: 1.5, Y: 2.5, W: 3.5, H: 4.5}
	if r64.X != 1.5 || r64.H != 4.5 {
		t.Fatalf("Rect64 = %+v", r64)
	}
}

func TestSmoothstepEasingOverflowAndPointerMoved(t *testing.T) {
	if Smoothstep64(0, 1, -0.5) != 0 || Smoothstep64(0, 1, 0.5) != 0.5 || Smoothstep64(0, 1, 1.5) != 1 {
		t.Fatal("Smoothstep64 normal curve mismatch")
	}
	if Smoothstep64(math.NaN(), 1, 0.5) != 0 || Smoothstep64(0, math.NaN(), 0.5) != 0 || Smoothstep64(0, 1, math.NaN()) != 0 {
		t.Fatal("Smoothstep64 NaN should return 0")
	}
	if Smoothstep64(2, 2, 1) != 0 || Smoothstep64(2, 2, 2) != 1 || Smoothstep64(2, 1, 1) != 1 {
		t.Fatal("Smoothstep64 degenerate step mismatch")
	}
	if Smoothstep64(-math.MaxFloat64, math.MaxFloat64, 0) != 0 {
		t.Fatal("Smoothstep64 overflow span should fail closed to 0")
	}
	if Smoothstep32(0, 1, 0.5) != 0.5 {
		t.Fatal("Smoothstep32 midpoint mismatch")
	}

	// Easing boundaries, midpoints, and NaN safety.
	if EaseOutQuad(0) != 0 || EaseOutQuad(0.5) != 0.75 || EaseOutQuad(1) != 1 || EaseOutQuad(math.NaN()) != 0 {
		t.Fatal("EaseOutQuad mismatch")
	}
	if EaseInOutQuad(0) != 0 || EaseInOutQuad(0.5) != 0.5 || EaseInOutQuad(1) != 1 || math.Abs(EaseInOutQuad(0.25)-0.125) > 1e-12 || math.Abs(EaseInOutQuad(0.75)-0.875) > 1e-12 {
		t.Fatal("EaseInOutQuad mismatch")
	}
	if EaseOutCubic(0) != 0 || EaseOutCubic(1) != 1 || math.Abs(float64(EaseOutCubic(0.5))-0.875) > 1e-6 || EaseOutCubic(float32(math.NaN())) != 0 {
		t.Fatal("EaseOutCubic mismatch")
	}
	if EaseInOutCubic64(0) != 0 || EaseInOutCubic64(0.5) != 0.5 || EaseInOutCubic64(1) != 1 || math.Abs(EaseInOutCubic64(0.25)-0.0625) > 1e-12 || math.Abs(EaseInOutCubic64(0.75)-0.9375) > 1e-12 {
		t.Fatal("EaseInOutCubic64 mismatch")
	}

	// SaturatingAddUint64.
	if sum, ov := SaturatingAddUint64(10, 20); sum != 30 || ov {
		t.Fatalf("SaturatingAddUint64(10, 20) = (%d, %v)", sum, ov)
	}
	if sum, ov := SaturatingAddUint64(math.MaxUint64-5, 5); sum != math.MaxUint64 || ov {
		t.Fatalf("SaturatingAddUint64 exact max = (%d, %v)", sum, ov)
	}
	if sum, ov := SaturatingAddUint64(math.MaxUint64-5, 6); sum != math.MaxUint64 || !ov {
		t.Fatalf("SaturatingAddUint64 overflow = (%d, %v)", sum, ov)
	}

	// PointerMoved.
	if !PointerMoved(1, 0, 0, 0, 0) || PointerMoved(1, 2, 1, 2, 0) {
		t.Fatal("PointerMoved zero tolerance mismatch")
	}
	if PointerMoved(1.0001, 2, 1, 2, 1e-3) || !PointerMoved(1.01, 2, 1, 2, 1e-3) {
		t.Fatal("PointerMoved finite tolerance mismatch")
	}
	if PointerMoved(float32(math.NaN()), 0, 0, 0, 0) || PointerMoved(1, 0, 0, 0, math.NaN()) || PointerMoved(float32(math.Inf(1)), 0, 0, 0, 1) {
		t.Fatal("PointerMoved should fail closed on non-finite coordinates or NaN tolerance")
	}
	if !PointerMoved(math.MaxFloat32, 0, -math.MaxFloat32, 0, 1) {
		t.Fatal("PointerMoved opposite-sign MaxFloat32 should report moved")
	}
}

func TestCycleAndElapsedLoopPhase(t *testing.T) {
	if CyclePhase64(time.Unix(10, 0), 0) != 0 || CyclePhase64(time.Unix(10, 0), -time.Second) != 0 {
		t.Fatal("CyclePhase64 non-positive period must return 0")
	}
	if got := CyclePhase64(time.Unix(3, 0), 6*time.Second); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("CyclePhase64 half = %v, want 0.5", got)
	}
	// Pre-epoch negative Unix timestamp wraps positively into [0, 1).
	if got := CyclePhase64(time.Unix(-3, 0), 6*time.Second); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("CyclePhase64 pre-epoch = %v, want 0.5", got)
	}
	if got := CyclePhase64(time.Unix(-1, 500_000_000), 2*time.Second); math.Abs(got-0.75) > 1e-12 {
		t.Fatalf("CyclePhase64 pre-epoch fractional = %v, want 0.75", got)
	}
	// Far-future and far-past timestamps outside UnixNano's [1677, 2262] range.
	farFuture := time.Date(3500, 1, 1, 0, 0, 3, 500_000_000, time.UTC)
	if got := CyclePhase64(farFuture, 10*time.Second); !(got >= 0 && got < 1) {
		t.Fatalf("CyclePhase64 far future out of range: %v", got)
	}
	farPast := time.Date(1000, 1, 1, 0, 0, 3, 500_000_000, time.UTC)
	if got := CyclePhase64(farPast, 10*time.Second); !(got >= 0 && got < 1) {
		t.Fatalf("CyclePhase64 far past out of range: %v", got)
	}
	// Period larger than 2^53 nanoseconds exercises longCycleFraction.
	longPeriod := time.Duration(math.MaxInt64)
	if got := CyclePhase64(time.Unix(10_000_000, 123_456_789), longPeriod); !(got > 0 && got < 1) {
		t.Fatalf("CyclePhase64 long period = %v", got)
	}
	// ElapsedLoopPhase normal, backwards clock, and >292-year overflow spans.
	start := time.Unix(100, 250_000_000)
	if got := ElapsedLoopPhase(start, start, time.Second); got != 0 {
		t.Fatalf("ElapsedLoopPhase zero elapsed = %v", got)
	}
	if got := ElapsedLoopPhase(start.Add(-time.Second), start, time.Second); got != 0 {
		t.Fatalf("ElapsedLoopPhase backwards clock = %v", got)
	}
	if got := ElapsedLoopPhase(start.Add(2500*time.Millisecond), start, time.Second); math.Abs(float64(got)-0.5) > 1e-6 {
		t.Fatalf("ElapsedLoopPhase 2.5s mod 1s = %v, want 0.5", got)
	}
	// Span > 292 years (saturates time.Time.Sub to math.MaxInt64).
	ancient := time.Date(1700, 1, 1, 0, 0, 0, 900_000_000, time.UTC)
	future := time.Date(2500, 1, 1, 0, 0, 1, 150_000_000, time.UTC)
	// Exact wall-clock fractional second difference is 0.25s mod 1s.
	if got := ElapsedLoopPhase(future, ancient, time.Second); math.Abs(float64(got)-0.25) > 1e-5 {
		t.Fatalf("ElapsedLoopPhase 800-year span = %v, want 0.25", got)
	}
	// Near-wrap elapsed stays strictly < 1.
	if got := ElapsedLoopPhase(start.Add(10*time.Second-time.Nanosecond), start, 10*time.Second); !(got > 0.999 && got < 1) {
		t.Fatalf("ElapsedLoopPhase near wrap = %v, want strictly < 1", got)
	}
}

func TestDragGeomLTRRTLAndHysteresis(t *testing.T) {
	// Variable-height LTR slots: [0..40], [44..124], [128..168].
	ltr := []SlotSpan{
		{Start: 0, Extent: 40},
		{Start: 44, Extent: 80},
		{Start: 128, Extent: 40},
	}
	atLTR := func(i int) SlotSpan { return ltr[i] }

	minS, maxE := SlotsSpan(len(ltr), atLTR)
	if minS != 0 || maxE != 168 {
		t.Fatalf("SlotsSpan = (%v, %v), want (0, 168)", minS, maxE)
	}
	// Non-finite slot entries are skipped; negative extent clamps to 0.
	dirty := []SlotSpan{
		{Start: float32(math.NaN()), Extent: 10},
		{Start: 10, Extent: -5},
		{Start: 20, Extent: 30},
	}
	minS, maxE = SlotsSpan(len(dirty), func(i int) SlotSpan { return dirty[i] })
	if minS != 10 || maxE != 50 {
		t.Fatalf("SlotsSpan dirty = (%v, %v), want (10, 50)", minS, maxE)
	}

	// LTR landing aligns trailing edge when moving forward (to > from).
	if got := SlotLanding(len(ltr), atLTR, 0, 1, false); got != 84 {
		t.Fatalf("SlotLanding LTR 0->1 = %v, want 84", got)
	}
	if got := SlotLanding(len(ltr), atLTR, 2, 1, false); got != 44 {
		t.Fatalf("SlotLanding LTR 2->1 = %v, want 44", got)
	}

	// RTL slots decrease in physical coordinate as index increases:
	// idx 0 at [128..168], idx 1 at [44..124], idx 2 at [0..40].
	rtl := []SlotSpan{
		{Start: 128, Extent: 40},
		{Start: 44, Extent: 80},
		{Start: 0, Extent: 40},
	}
	atRTL := func(i int) SlotSpan { return rtl[i] }
	// Moving to smaller index (toward larger physical X) aligns trailing edge.
	if got := SlotLanding(len(rtl), atRTL, 2, 1, true); got != 84 {
		t.Fatalf("SlotLanding RTL 2->1 = %v, want 84", got)
	}
	if got := SlotLanding(len(rtl), atRTL, 0, 1, true); got != 44 {
		t.Fatalf("SlotLanding RTL 0->1 = %v, want 44", got)
	}

	// NearestSlot hysteresis boundary:
	// Slot 0 landing = 0, slot 1 landing = 84 (midpoint = 42).
	// For currentTo=1 (extent=80), hysteresis = min(5, 80*0.12) = 5.
	// At pos=40: dist(0)=40, dist(1)=44 -> 40+5 >= 44 => stays at 1.
	if got := NearestSlot(len(ltr), atLTR, 0, 1, 40, 5, 0.12, false); got != 1 {
		t.Fatalf("NearestSlot inside hysteresis = %d, want 1", got)
	}
	// At pos=39.5: dist(0)=39.5, dist(1)=44.5 -> 39.5+5 == 44.5 => boundary stays at 1.
	if got := NearestSlot(len(ltr), atLTR, 0, 1, 39.5, 5, 0.12, false); got != 1 {
		t.Fatalf("NearestSlot exact hysteresis boundary = %d, want 1", got)
	}
	// At pos=39.4: dist(0)=39.4, dist(1)=44.6 -> 39.4+5 = 44.4 < 44.6 => switches to 0.
	if got := NearestSlot(len(ltr), atLTR, 0, 1, 39.4, 5, 0.12, false); got != 0 {
		t.Fatalf("NearestSlot past hysteresis = %d, want 0", got)
	}
	// Without hysteresis (cap=0), pos=40 switches immediately to 0 and exact tie favors from.
	if got := NearestSlot(len(ltr), atLTR, 0, 1, 42, 0, 0, false); got != 0 {
		t.Fatalf("NearestSlot exact tie without hysteresis = %d, want 0", got)
	}
	// Non-finite positions.
	if got := NearestSlot(len(ltr), atLTR, 1, 1, float32(math.NaN()), 5, 0.12, false); got != 1 {
		t.Fatalf("NearestSlot NaN = %d, want 1", got)
	}
	if got := NearestSlot(len(ltr), atLTR, 1, 1, float32(math.Inf(-1)), 5, 0.12, false); got != 0 {
		t.Fatalf("NearestSlot -Inf = %d, want 0", got)
	}
	if got := NearestSlot(len(ltr), atLTR, 1, 1, float32(math.Inf(1)), 5, 0.12, false); got != 2 {
		t.Fatalf("NearestSlot +Inf = %d, want 2", got)
	}
	// RTL +Inf selects lowest index (highest physical coordinate).
	if got := NearestSlot(len(rtl), atRTL, 1, 1, float32(math.Inf(1)), 0, 0, true); got != 0 {
		t.Fatalf("NearestSlot RTL +Inf = %d, want 0", got)
	}

	// NeighborShift LTR and RTL.
	if NeighborShift(2, 1, 3, 40, false) != -40 || NeighborShift(2, 1, 3, 40, true) != 40 {
		t.Fatal("NeighborShift forward move mismatch")
	}
	if NeighborShift(2, 3, 1, 40, false) != 40 || NeighborShift(2, 3, 1, 40, true) != -40 {
		t.Fatal("NeighborShift backward move mismatch")
	}
	if NeighborShift(0, 1, 3, 40, false) != 0 || NeighborShift(2, 1, 3, float32(math.NaN()), false) != 0 {
		t.Fatal("NeighborShift unaffected/NaN mismatch")
	}

	// MovedSourceIndex forward and backward permutation round-trip.
	wantForward := []int{0, 2, 3, 1} // move index 1 -> slot 3
	for slot, want := range wantForward {
		if got := MovedSourceIndex(slot, 1, 3); got != want {
			t.Fatalf("MovedSourceIndex(%d, 1, 3) = %d, want %d", slot, got, want)
		}
	}
	wantBackward := []int{0, 3, 1, 2} // move index 3 -> slot 1
	for slot, want := range wantBackward {
		if got := MovedSourceIndex(slot, 3, 1); got != want {
			t.Fatalf("MovedSourceIndex(%d, 3, 1) = %d, want %d", slot, got, want)
		}
	}
}

func TestNavPopupAndPathOp(t *testing.T) {
	odd := func(i int) bool { return i%2 == 1 }
	none := func(int) bool { return false }

	if got := StepCyclicEnabled(5, 1, 1, odd); got != 3 {
		t.Fatalf("StepCyclicEnabled forward = %d, want 3", got)
	}
	if got := StepCyclicEnabled(5, 3, 1, odd); got != 1 {
		t.Fatalf("StepCyclicEnabled wrap forward = %d, want 1", got)
	}
	if got := StepCyclicEnabled(5, 1, -1, odd); got != 3 {
		t.Fatalf("StepCyclicEnabled wrap backward = %d, want 3", got)
	}
	if got := StepCyclicEnabled(5, -1, 1, odd); got != 1 {
		t.Fatalf("StepCyclicEnabled unset forward = %d, want 1", got)
	}
	if got := StepCyclicEnabled(5, -1, -1, odd); got != 3 {
		t.Fatalf("StepCyclicEnabled unset backward = %d, want 3", got)
	}
	if got := StepCyclicEnabled(5, 1, 0, odd); got != -1 {
		t.Fatalf("StepCyclicEnabled delta 0 = %d, want -1", got)
	}
	if got := StepCyclicEnabled(5, 1, 1, none); got != -1 {
		t.Fatalf("StepCyclicEnabled none enabled = %d, want -1", got)
	}
	if got := StepCyclicEnabled(0, 0, 1, nil); got != -1 {
		t.Fatalf("StepCyclicEnabled empty = %d, want -1", got)
	}

	if got := StepLinearEnabled(5, -1, 1, odd); got != 1 {
		t.Fatalf("StepLinearEnabled unset forward = %d, want 1", got)
	}
	if got := StepLinearEnabled(5, -1, -1, odd); got != 3 {
		t.Fatalf("StepLinearEnabled unset backward = %d, want 3", got)
	}
	if got := StepLinearEnabled(5, 3, 1, odd); got != 3 {
		t.Fatalf("StepLinearEnabled clamped at end = %d, want 3", got)
	}
	if got := StepLinearEnabled(5, 1, -1, odd); got != 1 {
		t.Fatalf("StepLinearEnabled clamped at start = %d, want 1", got)
	}
	if got := StepLinearEnabled(5, 2, 0, odd); got != 2 {
		t.Fatalf("StepLinearEnabled delta 0 = %d, want 2", got)
	}
	if got := StepLinearEnabled(0, -1, 1, nil); got != -1 {
		t.Fatalf("StepLinearEnabled empty = %d, want -1", got)
	}

	// Popup sizing.
	if got := PopupMaxHeight(0, 500, 360, 24); got != 360 {
		t.Fatalf("PopupMaxHeight default = %v, want 360", got)
	}
	if got := PopupMaxHeight(400, 300, 360, 24); got != 276 {
		t.Fatalf("PopupMaxHeight clamped = %v, want 276", got)
	}
	if got := PopupMaxHeight(float32(math.NaN()), 20, 360, 24); got != 0 {
		t.Fatalf("PopupMaxHeight tight viewport = %v, want 0", got)
	}
	if got := ClampPopupWidth(320, 200, 24); got != 176 {
		t.Fatalf("ClampPopupWidth = %v, want 176", got)
	}
	if got := ClampPopupWidth(float32(math.Inf(1)), 200, 24); got != 0 {
		t.Fatalf("ClampPopupWidth +Inf = %v, want 0", got)
	}

	// PathOp enum distinctiveness and struct fields.
	op := PathOp{Kind: PathCubeTo, X1: 1, Y1: 2, X2: 3, Y2: 4, X: 5, Y: 6}
	if op.Kind == PathMoveTo || op.Kind == PathLineTo || op.Kind == PathQuadTo || op.Kind == PathClose || op.X != 5 || op.Y != 6 {
		t.Fatalf("PathOp unexpected: %+v", op)
	}
}

func TestFiniteLerp32ExactEndpoints(t *testing.T) {
	for _, pair := range [][2]float32{{1 << 26, 1}, {1000, 0.01}, {-1 << 26, -1}, {1, 1 << 26}} {
		for i, want := range pair {
			if got := FiniteLerp32(pair[0], pair[1], float32(i)); got != want {
				t.Errorf("FiniteLerp32(%v,%v,%d) = %v, want %v", pair[0], pair[1], i, got, want)
			}
		}
	}
}

func TestSmoothstepNonFiniteInputs(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(-1), math.Inf(1)} {
		for _, args := range [][3]float64{{value, 1, 2}, {0, value, 2}, {0, 1, value}} {
			a, b, x := args[0], args[1], args[2]
			if got := Smoothstep64(a, b, x); got != 0 {
				t.Errorf("Smoothstep64%v = %v, want 0", args, got)
			}
			if got := Smoothstep32(float32(a), float32(b), float32(x)); got != 0 {
				t.Errorf("Smoothstep32%v = %v, want 0", args, got)
			}
		}
	}
}
