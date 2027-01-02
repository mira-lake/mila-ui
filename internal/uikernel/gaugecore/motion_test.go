package gaugecore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
)

func TestGaugeMotionContinuityThresholdAndReduced(t *testing.T) {
	now := time.Unix(1, 0)
	m := gaugecore.Motion{}
	m.Begin(now, .95, false)
	previous := 0.0
	for i := 0; i <= 700; i += 10 {
		value, active := m.Sample(now.Add(time.Duration(i) * time.Millisecond))
		if value < previous || value > .95 || (i == 700 && active) {
			t.Fatalf("overshoot or failure to settle at %d: %g", i, value)
		}
		previous = value
	}
	at := now.Add(200 * time.Millisecond)
	before, _ := m.Sample(at)
	m.Retarget(at, .1, false)
	after, _ := m.Sample(at)
	if before != after {
		t.Fatal("retarget jumped")
	}
	m.Retarget(at, .8, true)
	value, active := m.Sample(at)
	if value != .8 || active {
		t.Fatal("reduced motion did not land")
	}

}

func TestGaugeMotionTracksContinuousUpdates(t *testing.T) {
	start := time.Unix(1, 0)
	m := gaugecore.Motion{}
	m.Begin(start, 0, false)
	var displayed float64
	for i := 1; i <= 60; i++ {
		now := start.Add(time.Duration(i) * time.Second / 60)
		target := float64(i) / 60
		m.Retarget(now, target, false)
		displayed, _ = m.Sample(now)
		if displayed < 0 || displayed > target {
			t.Fatalf("continuous updates overshot at %d: %g", i, displayed)
		}
	}
	if displayed < .75 {
		t.Fatalf("continuous updates repeatedly restarted easing: displayed %g, target 1", displayed)
	}
}

func TestGaugeMotionNonFiniteAndExtremeTargets(t *testing.T) {
	now := time.Unix(1, 0)
	isFinite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }

	// Non-finite targets must sanitize to finite values and settle immediately under reduced motion.
	for _, bad := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		var m gaugecore.Motion
		m.Begin(now, bad, true)
		if v, active := m.Sample(now); !isFinite(v) || active {
			t.Fatalf("Begin(%v, reduced=true) = (%v, %v), want finite inactive", bad, v, active)
		}

		m = gaugecore.Motion{}
		m.Begin(now, 0.5, false)
		m.Retarget(now.Add(100*time.Millisecond), bad, false)
		if v, _ := m.Sample(now.Add(200 * time.Millisecond)); !isFinite(v) {
			t.Fatalf("Retarget(%v) leaked non-finite position %v", bad, v)
		}
		m.Retarget(now.Add(250*time.Millisecond), 0.75, false)
		if v, active := m.Sample(now.Add(1000 * time.Millisecond)); v != 0.75 || active {
			t.Fatalf("recovery after %v failed: (%v, %v), want (0.75, false)", bad, v, active)
		}
	}

	// Extreme finite targets must stay finite and bounded without overflowing intermediate arithmetic.
	for _, extreme := range []float64{1e308, -1e308, math.MaxFloat64, -math.MaxFloat64, math.Copysign(0, -1)} {
		var m gaugecore.Motion
		m.Begin(now, extreme, false)
		for ms := 10; ms < 700; ms += 70 {
			v, _ := m.Sample(now.Add(time.Duration(ms) * time.Millisecond))
			if !isFinite(v) {
				t.Fatalf("Begin(%g) at %dms returned non-finite %v", extreme, ms, v)
			}
		}
		if v, active := m.Sample(now.Add(700 * time.Millisecond)); !isFinite(v) || v != extreme || active {
			t.Fatalf("Begin(%g) at 700ms = (%v, %v), want (%g, false)", extreme, v, active, extreme)
		}
	}

	// Full-range reversal (-MaxFloat64 -> +MaxFloat64) must remain finite throughout.
	var rev gaugecore.Motion
	rev.Begin(now, -math.MaxFloat64, false)
	mid := now.Add(100 * time.Millisecond)
	if v, _ := rev.Sample(mid); !isFinite(v) {
		t.Fatalf("reversal pre-retarget non-finite: %v", v)
	}
	rev.Retarget(mid, math.MaxFloat64, false)
	if v, _ := rev.Sample(mid.Add(100 * time.Millisecond)); !isFinite(v) {
		t.Fatalf("reversal post-retarget non-finite: %v", v)
	}
	if v, active := rev.Sample(mid.Add(700 * time.Millisecond)); v != math.MaxFloat64 || active {
		t.Fatalf("reversal did not settle: (%v, %v)", v, active)
	}
}

func TestGaugeMotionRetargetVelocityOracle(t *testing.T) {
	now := time.Unix(1, 0)
	// First segment: 0 -> 0.8 over 100ms with critically damped omega = 14.
	const (
		initTarget = 0.8
		t1Sec      = 0.1
	)
	u1 := 14 * t1Sec
	e1 := math.Exp(-u1)
	v1 := initTarget * (1 - (1+u1)*e1)
	vel1 := 14 * 14 * initTarget * t1Sec * e1 // exact d/dt at t=0.1s

	cases := []struct {
		name     string
		target2  float64
		wantVel2 float64
	}{
		{
			name:     "same_direction_carry",
			target2:  1.0,
			wantVel2: vel1, // vel1 (~3.868) < 14*(1.0 - v1) (~8.299): preserved verbatim
		},
		{
			name:     "near_target_speed_clamp",
			target2:  v1 + 0.05,
			wantVel2: 14 * 0.05, // vel1 (~3.868) > 14*0.05 (0.7): clamped to 14*distance
		},
		{
			name:     "reverse_direction_cancel",
			target2:  0.1,
			wantVel2: 0, // opposing momentum cancelled to zero
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var m gaugecore.Motion
			m.Begin(now, initTarget, false)
			atRetarget := now.Add(100 * time.Millisecond)
			before, _ := m.Sample(atRetarget)
			if math.Abs(before-v1) > 1e-12 {
				t.Fatalf("pre-retarget pos = %g, want %g", before, v1)
			}
			m.Retarget(atRetarget, tc.target2, false)
			after, active0 := m.Sample(atRetarget)
			if after != before || !active0 {
				t.Fatalf("retarget instant = (%g, %v), want (%g, true)", after, active0, before)
			}

			lo, hi := min(v1, tc.target2), max(v1, tc.target2)
			for _, ms := range []int{25, 75, 150, 350, 650} {
				dt := float64(ms) / 1000
				got, active := m.Sample(atRetarget.Add(time.Duration(ms) * time.Millisecond))
				offset := v1 - tc.target2
				coeff := tc.wantVel2 + 14*offset
				want := tc.target2 + (offset+coeff*dt)*math.Exp(-14*dt)
				if !active {
					t.Fatalf("at +%dms became inactive early", ms)
				}
				if !(math.Abs(got-want) <= 1e-12) {
					t.Fatalf("at +%dms got=%g want=%g (diff=%g)", ms, got, want, math.Abs(got-want))
				}
				if got < lo-1e-12 || got > hi+1e-12 {
					t.Fatalf("at +%dms got=%g escaped [%g, %g]", ms, got, lo, hi)
				}
			}
			if vEnd, activeEnd := m.Sample(atRetarget.Add(700 * time.Millisecond)); vEnd != tc.target2 || activeEnd {
				t.Fatalf("at +700ms = (%g, %v), want (%g, false)", vEnd, activeEnd, tc.target2)
			}
		})
	}
}
