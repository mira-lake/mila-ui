package notificationcenter

import (
	"math"
	"testing"
	"time"
)

func TestBellRingPhysicsContinuityAndClapperLag(t *testing.T) {
	t0 := time.Unix(1000, 0)
	stepDur := bellRingDuration / 120 // 5ms
	var st bellMotionState
	st.snap(false)
	st.triggerRing(t0, false)

	body0, rel0, done0 := st.sample(t0)
	if done0 || body0 != 0 || rel0 != 0 {
		t.Fatalf("t=0 expected active zero pose, got body=%v rel=%v done=%v", body0, rel0, done0)
	}

	var maxPos, minNeg float32
	var sawLagOpposite, sawLagFollow bool
	var prevBody float32
	for step := 1; step <= 120; step++ {
		at := t0.Add(time.Duration(step) * stepDur)
		body, rel, done := st.sample(at)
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
	tick1ms := bellRingDuration / 600
	tick5ms := bellRingDuration / 120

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
			var st bellMotionState
			st.snap(false)
			st.triggerRing(t0, false)

			now := t0
			var peakAbs float64
			for burst := 1; burst <= tc.bursts; burst++ {
				now = now.Add(tc.interval)
				beforeBody, beforeRel, _ := st.sample(now)
				peakAbs = max(peakAbs, math.Abs(float64(beforeBody)))
				st.triggerRing(now, false)
				afterBody, afterRel, done := st.sample(now)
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
			_, prevRel, _ := st.sample(now)
			for step := 1; step <= 100; step++ {
				at := now.Add(time.Duration(step) * tick1ms)
				b, rel, _ := st.sample(at)
				peakAbs = max(peakAbs, math.Abs(float64(b)))
				if math.Abs(float64(rel-prevRel)) > 1.5 {
					t.Fatalf("clapper discontinuity at +%dms after retrigger: prev=%v cur=%v", step, prevRel, rel)
				}
				prevRel = rel
			}

			for step := 1; step <= 125; step++ {
				at := now.Add(time.Duration(step) * tick5ms)
				b, _, done := st.sample(at)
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
	tick5ms := bellRingDuration / 120
	var closed, opened bellMotionState
	closed.snap(false)
	opened.snap(true)
	closed.triggerRing(t0, false)
	opened.triggerRing(t0, true)

	var maxClosed, maxOpenDelta float64
	for step := 1; step <= 120; step++ {
		at := t0.Add(time.Duration(step) * tick5ms)
		bc, _, _ := closed.sample(at)
		bo, _, done := opened.sample(at)
		maxClosed = max(maxClosed, math.Abs(float64(bc)))
		maxOpenDelta = max(maxOpenDelta, math.Abs(float64(bo-bellOpenAngle)))
		if step == 120 && (!done || bo != bellOpenAngle) {
			t.Fatalf("open ring did not settle back to %v, got %v done=%v", bellOpenAngle, bo, done)
		}
	}
	if maxOpenDelta >= maxClosed*0.75 || maxOpenDelta < 6 {
		t.Fatalf("expected restrained open ring amplitude relative to closed: open=%v closed=%v", maxOpenDelta, maxClosed)
	}

	// Opening mid-flight composes smoothly onto the ringing angle.
	var mid bellMotionState
	mid.snap(false)
	mid.triggerRing(t0, false)
	tSwitch := t0.Add(18 * tick5ms)
	before, _, _ := mid.sample(tSwitch)
	mid.startTilt(tSwitch, true)
	after, _, _ := mid.sample(tSwitch)
	if math.Abs(float64(after-before)) > 1e-3 {
		t.Fatalf("mid-flight tilt start jumped: before=%v after=%v", before, after)
	}
	finalBody, finalRel, done := mid.sample(t0.Add(bellRingDuration + bellTiltDuration))
	if !done || finalBody != bellOpenAngle || finalRel != 0 {
		t.Fatalf("mid-flight tilt+ring did not settle cleanly: body=%v rel=%v done=%v", finalBody, finalRel, done)
	}

	// Cross-mode burst: switching straight from a large closed-state peak into
	// open mode preserves continuous position in ringA without injecting energy
	// (ringB == 0) and settles back to bellOpenAngle.
	var cross bellMotionState
	cross.snap(false)
	cross.triggerRing(t0, false)
	tPeak := t0.Add(12 * tick5ms) // ~60ms near the +19 deg closed-mode peak
	beforeCross, beforeRel, _ := cross.sample(tPeak)
	if beforeCross <= 15 {
		t.Fatalf("expected large closed peak before cross-mode retrigger, got %v", beforeCross)
	}
	cross.startTilt(tPeak, true)
	cross.triggerRing(tPeak, true)
	if cross.ringB != 0 {
		t.Fatalf("cross-mode retrigger above open envelope injected energy: ringA=%v ringB=%v", cross.ringA, cross.ringB)
	}
	afterCross, afterRel, _ := cross.sample(tPeak)
	if math.Abs(float64(afterCross-beforeCross)) > 1e-3 || math.Abs(float64(afterRel-beforeRel)) > 1e-3 {
		t.Fatalf("cross-mode retrigger jumped: body %v->%v rel %v->%v", beforeCross, afterCross, beforeRel, afterRel)
	}
	settledBody, settledRel, settledDone := cross.sample(tPeak.Add(bellRingDuration + bellTiltDuration))
	if !settledDone || settledBody != bellOpenAngle || settledRel != 0 {
		t.Fatalf("cross-mode retrigger did not settle to %v: body=%v rel=%v done=%v", bellOpenAngle, settledBody, settledRel, settledDone)
	}
}

func TestBadgeMotionCurvesAndInterruptions(t *testing.T) {
	t0 := time.Unix(4000, 0)
	tick5ms := bellRingDuration / 120

	// Enter: 0 -> N starts visible (no blank frame), overshoots, and settles at (1, 1).
	st := badgeMotionState{mode: badgeEnter, startAt: t0, lastAt: t0, fromScale: badgeEnterStartScale, fromOpacity: badgeEnterStartOpacity}
	s0, o0, done := st.sample(t0)
	if done || s0 != badgeEnterStartScale || o0 != badgeEnterStartOpacity {
		t.Fatalf("enter start = (%v, %v, %v)", s0, o0, done)
	}
	var peak float32
	for step := 1; step <= 64; step++ {
		s, o, d := st.sample(t0.Add(time.Duration(step) * tick5ms))
		if o < badgeEnterStartOpacity || o > 1 {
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
	st = badgeMotionState{mode: badgePop, startAt: t0, lastAt: t0, fromScale: 1, fromOpacity: 1}
	peak = 0
	for step := 1; step <= 60; step++ {
		s, o, d := st.sample(t0.Add(time.Duration(step) * tick5ms))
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

	// Exit: N -> 0 fades monotonically to 0 and finishes within badgeExitDuration.
	st = badgeMotionState{mode: badgeExit, startAt: t0, lastAt: t0, fromScale: 1, fromOpacity: 1}
	sMid, oMid, dMid := st.sample(t0.Add(badgeExitDuration / 2))
	if dMid || sMid >= 1 || oMid <= 0 || oMid >= 1 {
		t.Fatalf("exit midpoint unexpected: scale=%v opacity=%v done=%v", sMid, oMid, dMid)
	}
	sEnd, oEnd, dEnd := st.sample(t0.Add(badgeExitDuration))
	if !dEnd || oEnd != 0 || sEnd != badgeExitEndScale {
		t.Fatalf("exit end unexpected: scale=%v opacity=%v done=%v", sEnd, oEnd, dEnd)
	}
}
