package bellcore

import (
	"math"
	"testing"
	"time"
)

var (
	testBellCfg = BellConfig{
		TiltDuration: 180 * time.Millisecond,
		RingDuration: 600 * time.Millisecond,
	}
	testBadgeCfg = BadgeConfig{
		EnterDuration: 320 * time.Millisecond,
		PopDuration:   300 * time.Millisecond,
		ExitDuration:  120 * time.Millisecond,
	}
)

func TestBellRingPhysicsContinuityAndClapperLag(t *testing.T) {
	t0 := time.Unix(1000, 0)
	stepDur := testBellCfg.RingDuration / 120 // 5ms
	var st BellMotion
	st.Snap(false)
	st.TriggerRing(t0, false, testBellCfg)

	body0, rel0, done0 := st.Sample(t0, testBellCfg)
	if done0 || body0 != 0 || rel0 != 0 {
		t.Fatalf("t=0 expected active zero pose, got body=%v rel=%v done=%v", body0, rel0, done0)
	}

	var maxPos, minNeg float32
	var sawLagOpposite, sawLagFollow bool
	var prevBody float32
	for step := 1; step <= 120; step++ {
		at := t0.Add(time.Duration(step) * stepDur)
		body, rel, done := st.Sample(at, testBellCfg)
		if math.IsNaN(float64(body)) || math.IsNaN(float64(rel)) {
			t.Fatalf("non-finite angle at step %d", step)
		}
		if math.Abs(float64(rel)) > bellClapperMaxDeg+1e-3 {
			t.Fatalf("clapper relative angle %v exceeded clamp %v", rel, bellClapperMaxDeg)
		}
		if body > maxPos {
			maxPos = body
		}
		if body < minNeg {
			minNeg = body
		}
		// While body swings outward positively at the start, clapper trails negatively.
		if step <= 10 && body > 2 && rel < -0.2 {
			sawLagOpposite = true
		}
		// As body reverses back from the first peak, clapper carries positive inertia.
		if step >= 15 && step <= 35 && body < prevBody && rel > 0.5 {
			sawLagFollow = true
		}
		prevBody = body
		if step == 120 && (!done || body != 0 || rel != 0) {
			t.Fatalf("at ring end expected settled zero, got body=%v rel=%v done=%v", body, rel, done)
		}
	}
	if maxPos < 15 || maxPos > 23 {
		t.Fatalf("expected crisp positive first swing in [15, 23] deg, got %v", maxPos)
	}
	if minNeg > -7 || minNeg < -16 {
		t.Fatalf("expected damped counter swing in [-16, -7] deg, got %v", minNeg)
	}
	if !sawLagOpposite || !sawLagFollow {
		t.Fatalf("clapper inertial lag missing: opposite=%v follow=%v", sawLagOpposite, sawLagFollow)
	}
}

func TestBellRingBurstCoalescingStaysContinuousAndBounded(t *testing.T) {
	t0 := time.Unix(2000, 0)
	tick1ms := testBellCfg.RingDuration / 600
	tick5ms := testBellCfg.RingDuration / 120

	for _, tc := range []struct {
		name     string
		interval time.Duration
		bursts   int
	}{
		{"80ms_4x", 80 * tick1ms, 4},
		{"16ms_100x", 16 * tick1ms, 100},
		{"5ms_100x", 5 * tick1ms, 100},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st BellMotion
			st.Snap(false)
			st.TriggerRing(t0, false, testBellCfg)

			now := t0
			var peakAbs float64
			for burst := 1; burst <= tc.bursts; burst++ {
				now = now.Add(tc.interval)
				beforeBody, beforeRel, _ := st.Sample(now, testBellCfg)
				peakAbs = max(peakAbs, math.Abs(float64(beforeBody)))
				st.TriggerRing(now, false, testBellCfg)
				afterBody, afterRel, done := st.Sample(now, testBellCfg)
				if done {
					t.Fatalf("burst %d ended ring unexpectedly", burst)
				}
				if math.Abs(float64(afterBody-beforeBody)) > 1e-3 {
					t.Fatalf("burst %d body jump: before=%v after=%v", burst, beforeBody, afterBody)
				}
				if math.Abs(float64(afterRel-beforeRel)) > 1e-3 {
					t.Fatalf("burst %d clapper jump: before=%v after=%v", burst, beforeRel, afterRel)
				}
			}

			// Fine-step across the 42ms lag boundary after the final retrigger to
			// prove C0 continuity for both body and clapper.
			_, prevRel, _ := st.Sample(now, testBellCfg)
			for step := 1; step <= 100; step++ {
				at := now.Add(time.Duration(step) * tick1ms)
				b, rel, _ := st.Sample(at, testBellCfg)
				peakAbs = max(peakAbs, math.Abs(float64(b)))
				if math.Abs(float64(rel-prevRel)) > 1.5 {
					t.Fatalf("clapper discontinuity at +%dms after retrigger: prev=%v cur=%v", step, prevRel, rel)
				}
				prevRel = rel
			}

			for step := 1; step <= 125; step++ {
				at := now.Add(time.Duration(step) * tick5ms)
				b, _, done := st.Sample(at, testBellCfg)
				peakAbs = max(peakAbs, math.Abs(float64(b)))
				if step == 120 && (!done || b != 0) {
					t.Fatalf("burst ring did not settle at end: body=%v done=%v", b, done)
				}
			}
			if peakAbs > 31 {
				t.Fatalf("burst amplitude grew unbounded: peakAbs=%v", peakAbs)
			}
		})
	}
}

func TestBellRingOpenModeAmplitudeAndTiltComposition(t *testing.T) {
	t0 := time.Unix(3000, 0)
	tick5ms := testBellCfg.RingDuration / 120
	var closed, opened BellMotion
	closed.Snap(false)
	opened.Snap(true)
	closed.TriggerRing(t0, false, testBellCfg)
	opened.TriggerRing(t0, true, testBellCfg)

	var maxClosed, maxOpenDelta float64
	for step := 1; step <= 120; step++ {
		at := t0.Add(time.Duration(step) * tick5ms)
		bc, _, _ := closed.Sample(at, testBellCfg)
		bo, _, done := opened.Sample(at, testBellCfg)
		maxClosed = max(maxClosed, math.Abs(float64(bc)))
		maxOpenDelta = max(maxOpenDelta, math.Abs(float64(bo-BellOpenAngle)))
		if step == 120 && (!done || bo != BellOpenAngle) {
			t.Fatalf("open ring did not settle back to %v, got %v done=%v", BellOpenAngle, bo, done)
		}
	}
	if maxOpenDelta >= maxClosed*0.75 || maxOpenDelta < 6 {
		t.Fatalf("expected restrained open ring amplitude relative to closed: open=%v closed=%v", maxOpenDelta, maxClosed)
	}

	// Opening mid-flight composes smoothly onto the ringing angle.
	var mid BellMotion
	mid.Snap(false)
	mid.TriggerRing(t0, false, testBellCfg)
	tSwitch := t0.Add(18 * tick5ms)
	before, _, _ := mid.Sample(tSwitch, testBellCfg)
	mid.StartTilt(tSwitch, true, testBellCfg)
	after, _, _ := mid.Sample(tSwitch, testBellCfg)
	if math.Abs(float64(after-before)) > 1e-3 {
		t.Fatalf("mid-flight tilt start jumped: before=%v after=%v", before, after)
	}
	finalBody, finalRel, done := mid.Sample(t0.Add(testBellCfg.RingDuration+testBellCfg.TiltDuration), testBellCfg)
	if !done || finalBody != BellOpenAngle || finalRel != 0 {
		t.Fatalf("mid-flight tilt+ring did not settle cleanly: body=%v rel=%v done=%v", finalBody, finalRel, done)
	}

	// Cross-mode burst: switching straight from a large closed-state peak into
	// open mode preserves continuous position in ringA without injecting energy
	// (ringB == 0) and settles back to BellOpenAngle.
	var cross BellMotion
	cross.Snap(false)
	cross.TriggerRing(t0, false, testBellCfg)
	tPeak := t0.Add(12 * tick5ms) // ~60ms near the +19 deg closed-mode peak
	beforeCross, beforeRel, _ := cross.Sample(tPeak, testBellCfg)
	if beforeCross <= 15 {
		t.Fatalf("expected large closed peak before cross-mode retrigger, got %v", beforeCross)
	}
	cross.StartTilt(tPeak, true, testBellCfg)
	cross.TriggerRing(tPeak, true, testBellCfg)
	if cross.ringB != 0 {
		t.Fatalf("cross-mode retrigger above open envelope injected energy: ringA=%v ringB=%v", cross.ringA, cross.ringB)
	}
	afterCross, afterRel, _ := cross.Sample(tPeak, testBellCfg)
	if math.Abs(float64(afterCross-beforeCross)) > 1e-3 || math.Abs(float64(afterRel-beforeRel)) > 1e-3 {
		t.Fatalf("cross-mode retrigger jumped: body %v->%v rel %v->%v", beforeCross, afterCross, beforeRel, afterRel)
	}
	settledBody, settledRel, settledDone := cross.Sample(tPeak.Add(testBellCfg.RingDuration+testBellCfg.TiltDuration), testBellCfg)
	if !settledDone || settledBody != BellOpenAngle || settledRel != 0 {
		t.Fatalf("cross-mode retrigger did not settle to %v: body=%v rel=%v done=%v", BellOpenAngle, settledBody, settledRel, settledDone)
	}
}

func TestBadgeMotionCurvesAndInterruptions(t *testing.T) {
	t0 := time.Unix(4000, 0)
	tick5ms := testBellCfg.RingDuration / 120

	// Enter: 0 -> N starts visible (no blank frame), overshoots, and settles at (1, 1).
	st := BadgeMotion{Mode: BadgeEnter, StartAt: t0, LastAt: t0, FromScale: BadgeEnterStartScale, FromOpacity: BadgeEnterStartOpacity}
	s0, o0, done := st.Sample(t0, testBadgeCfg)
	if done || s0 != BadgeEnterStartScale || o0 != BadgeEnterStartOpacity {
		t.Fatalf("enter start = (%v, %v, %v)", s0, o0, done)
	}
	var peak float32
	for step := 1; step <= 64; step++ {
		s, o, d := st.Sample(t0.Add(time.Duration(step)*tick5ms), testBadgeCfg)
		if o < BadgeEnterStartOpacity || o > 1 {
			t.Fatalf("enter opacity out of range at step %d: %v", step, o)
		}
		if s > peak {
			peak = s
		}
		if d && (s != 1 || o != 1) {
			t.Fatalf("enter settled to (%v, %v), want (1, 1)", s, o)
		}
	}
	if peak < 1.10 {
		t.Fatalf("enter overshoot too small: %v", peak)
	}

	// Pop: M -> N stays fully opaque, peaks near 1.18, settles at 1.
	st = BadgeMotion{Mode: BadgePop, StartAt: t0, LastAt: t0, FromScale: 1, FromOpacity: 1}
	peak = 0
	for step := 1; step <= 60; step++ {
		s, o, d := st.Sample(t0.Add(time.Duration(step)*tick5ms), testBadgeCfg)
		if o != 1 {
			t.Fatalf("pop changed opacity to %v", o)
		}
		if s > peak {
			peak = s
		}
		if d && s != 1 {
			t.Fatalf("pop settled to %v, want 1", s)
		}
	}
	if peak < 1.14 {
		t.Fatalf("pop peak too small: %v", peak)
	}

	// Exit: N -> 0 fades monotonically to 0 and finishes within ExitDuration.
	st = BadgeMotion{Mode: BadgeExit, StartAt: t0, LastAt: t0, FromScale: 1, FromOpacity: 1}
	sMid, oMid, dMid := st.Sample(t0.Add(testBadgeCfg.ExitDuration/2), testBadgeCfg)
	if dMid || sMid >= 1 || oMid <= 0 || oMid >= 1 {
		t.Fatalf("exit midpoint unexpected: scale=%v opacity=%v done=%v", sMid, oMid, dMid)
	}
	sEnd, oEnd, dEnd := st.Sample(t0.Add(testBadgeCfg.ExitDuration), testBadgeCfg)
	if !dEnd || oEnd != 0 || sEnd != BadgeExitEndScale {
		t.Fatalf("exit end unexpected: scale=%v opacity=%v done=%v", sEnd, oEnd, dEnd)
	}
}

func TestZeroDurationBadgeExitAndBellTrigger(t *testing.T) {
	t0 := time.Unix(5000, 0)
	badge := BadgeMotion{Mode: BadgeExit, StartAt: t0, LastAt: t0, FromScale: 1, FromOpacity: 1}
	scale, opacity, done := badge.Sample(t0, BadgeConfig{ExitDuration: 0})
	if !done || scale != BadgeExitEndScale || opacity != 0 {
		t.Fatalf("zero-duration BadgeExit Sample = (%v, %v, %v), want (%v, 0, true)", scale, opacity, done, BadgeExitEndScale)
	}

	var bell BellMotion
	bell.Snap(false)
	bell.TriggerRing(t0, false, BellConfig{RingDuration: 0})
	if bell.Animating() {
		t.Fatal("TriggerRing with RingDuration <= 0 must not arm ringActive")
	}
}

func TestFirstEventSetsTimeFloor(t *testing.T) {
	for _, now := range []time.Time{time.Unix(1000, 0), {}} {
		earlier := now.Add(-20 * time.Millisecond)
		var tilt, ring BellMotion
		tilt.StartTilt(now, true, testBellCfg)
		tilt.TriggerRing(earlier, true, testBellCfg)
		ring.TriggerRing(now, false, testBellCfg)
		ring.StartTilt(earlier, true, testBellCfg)
		for _, st := range []*BellMotion{&tilt, &ring} {
			if body, rel, done := st.Sample(now, testBellCfg); body != 0 || rel != 0 || done {
				t.Errorf("unexpected first pose (%v, %v, %v)", body, rel, done)
			}
		}
	}
}

func TestExtremeTiltDuration(t *testing.T) {
	now := time.Unix(1000, 0)
	var st BellMotion
	cfg := BellConfig{TiltDuration: math.MaxInt64}
	st.StartTilt(now, true, cfg)
	if st.tiltDur != cfg.TiltDuration {
		t.Errorf("full tilt duration = %v", st.tiltDur)
	}
	st.Snap(false)
	st.StartTilt(now, true, testBellCfg)
	st.StartTilt(now.Add(time.Millisecond), false, BellConfig{TiltDuration: 1})
	if st.tiltDur != 1 {
		t.Errorf("short tilt duration = %v", st.tiltDur)
	}
}

func TestBadgeInvalidOrigins(t *testing.T) {
	for _, mode := range []BadgeMode{BadgeEnter, BadgeExit, BadgePop} {
		for _, v := range []float32{float32(math.NaN()), float32(math.Inf(1)), -1, 2} {
			st := BadgeMotion{Mode: mode, FromScale: v, FromOpacity: v}
			for _, at := range []time.Time{{}, time.Time{}.Add(time.Millisecond)} {
				scale, opacity, _ := st.Sample(at, testBadgeCfg)
				if !(scale >= 0 && scale <= math.MaxFloat32 && opacity >= 0 && opacity <= 1) {
					t.Errorf("mode %d origin %v produced (%v,%v)", mode, v, scale, opacity)
				}
			}
		}
	}
}
