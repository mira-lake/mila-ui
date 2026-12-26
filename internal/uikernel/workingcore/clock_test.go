package workingcore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
)

func TestVisibleMotionIntervals(t *testing.T) {
	for _, start := range []time.Time{{}, time.Unix(1, 0)} {
		for _, dt := range []time.Duration{100 * time.Millisecond, 250 * time.Millisecond, 250*time.Millisecond + 1, time.Second / 3, time.Second / 2, time.Second} {
			var orb workingcore.WorkingOrbMotion
			var sphere workingcore.ParticleOrbMotion
			for _, at := range []time.Time{start, start.Add(dt)} {
				orb.Step(at, workingcore.OrbWorking, true)
				sphere.Step(at, workingcore.OrbWorking, true, workingcore.ParticleSphere)
			}
			if math.Abs(orb.Angle-(-28+46*dt.Seconds())) > 1e-10 || math.Abs(sphere.Angle-(.35+2.8*dt.Seconds())) > 1e-10 || sphere.Breath != .5*dt.Seconds() {
				t.Errorf("start %v interval %v: angles %g/%g, breath %g", start, dt, orb.Angle, sphere.Angle, sphere.Breath)
			}
		}
	}
}

func TestZeroTimeExit(t *testing.T) {
	var fade workingcore.WorkingAfterglow
	var now time.Time
	fade.Step(now, true, true)
	fade.Step(now, false, true)
	if got := fade.Step(now.Add(150*time.Millisecond), false, true); got != .5 {
		t.Fatalf("midpoint glow = %g", got)
	}
}

func TestOrbMotionFramePartition(t *testing.T) {
	start := time.Unix(1, 0)
	for _, steps := range []int{1, 10} {
		var orb workingcore.WorkingOrbMotion
		var sphere workingcore.ParticleOrbMotion
		orb.Step(start, workingcore.OrbPaused, true)
		sphere.Step(start, workingcore.OrbPaused, true, workingcore.ParticleSphere)
		for i := 0; i <= steps; i++ {
			at := start.Add(200 * time.Millisecond * time.Duration(i) / time.Duration(steps))
			orb.Step(at, workingcore.OrbWorking, true)
			sphere.Step(at, workingcore.OrbWorking, true, workingcore.ParticleSphere)
		}
		elapsed := .2 - .16*(1-math.Exp(-.2/.16))
		if math.Abs(orb.Angle+28-46*elapsed) > 1e-10 || math.Abs(sphere.Angle-.35-2.8*elapsed) > 1e-10 || math.Abs(sphere.Breath-.5*elapsed) > 1e-10 {
			t.Errorf("%d steps: got displacement %g/%g and breath %g", steps, orb.Angle+28, sphere.Angle-.35, sphere.Breath)
		}
	}
}

func TestExitRetargetKeepsDisplayedMaterial(t *testing.T) {
	now := time.Unix(1, 0)
	var orb workingcore.WorkingOrbMotion
	var sphere workingcore.ParticleOrbMotion
	step := func(phase workingcore.WorkingOrbPhase) {
		orb.Step(now, phase, true)
		sphere.Step(now, phase, true, workingcore.ParticleSphere)
	}
	step(workingcore.OrbWorking)
	step(workingcore.OrbResting)
	now = now.Add(150 * time.Millisecond)
	step(workingcore.OrbResting)
	before, field := orb.Profile, sphere
	step(workingcore.OrbPaused)
	if orb.Profile != before || sphere.Light != field.Light || sphere.Dim != field.Dim || sphere.BreathWeight != field.BreathWeight {
		t.Errorf("retarget changed material: %+v -> %+v, light %g -> %g, dim %g -> %g", before, orb.Profile, field.Light, sphere.Light, field.Dim, sphere.Dim)
	}
	now = now.Add(125 * time.Millisecond)
	step(workingcore.OrbPaused)
	if orb.Glow <= 0 || sphere.Glow <= 0 {
		t.Error("exit ended before 300ms")
	}
	now = now.Add(25 * time.Millisecond)
	step(workingcore.OrbPaused)
	if orb.Profile != workingcore.OrbProfile(workingcore.OrbPaused) || sphere.Light != 0 || sphere.Dim != 1 || sphere.BreathWeight != 0 || orb.Glow != 0 || sphere.Glow != 0 {
		t.Error("exit missed its original deadline")
	}
}

func TestSphereFallback(t *testing.T) {
	for _, scale := range []float64{math.Inf(1), math.MaxFloat64, math.NaN(), 0} {
		m := workingcore.ParticleOrbMotion{SpeedScale: scale}
		now := time.Unix(1, 0)
		m.Step(now, workingcore.OrbWorking, true, workingcore.ParticleSphere)
		m.SpeedScale = 1
		m.Step(now.Add(time.Second/10), workingcore.OrbWorking, true, workingcore.ParticleSphere)
		if m.Speed != 2.8 || !(math.Abs(m.Angle-.63) < 1e-10) {
			t.Errorf("scale %g left speed %g, angle %g", scale, m.Speed, m.Angle)
		}
	}
	var m workingcore.ParticleOrbMotion
	m.Step(time.Unix(1, 0), 255, true, workingcore.ParticleSphere)
	if m.Speed != 2.8 {
		t.Errorf("unknown phase speed %g", m.Speed)
	}
}

func TestBackwardClockUsesCurrentActivity(t *testing.T) {
	now := time.Unix(1, 0)
	var m workingcore.WorkingOrbMotion
	m.Step(now, workingcore.OrbWorking, true)
	m.Step(now.Add(-time.Millisecond), workingcore.OrbPaused, true)
	if m.Moving || m.Angle != -28 || m.Glow != 1 {
		t.Fatal("clock reversal lost the current pause or changed the pose")
	}
}

func TestSettledPhaseHasNoExit(t *testing.T) {
	var orb workingcore.WorkingOrbMotion
	var ring workingcore.ParticleOrbMotion
	now := time.Unix(1, 0)
	orb.Step(now, workingcore.OrbWorking, true)
	ring.Step(now, workingcore.OrbWorking, true, workingcore.ParticleCircle)
	for range 200 {
		now = now.Add(50 * time.Millisecond)
		orb.Step(now, workingcore.OrbThinking, true)
		ring.Step(now, workingcore.OrbThinking, true, workingcore.ParticleCircle)
	}
	orb.Step(now, workingcore.OrbThinking, false)
	ring.Step(now, workingcore.OrbThinking, false, workingcore.ParticleCircle)
	if orb.Glow != 0 || ring.Glow != 0 {
		t.Fatalf("settled materials requested an exit: %+v, ring light %g", orb.Profile, ring.Light)
	}
}
