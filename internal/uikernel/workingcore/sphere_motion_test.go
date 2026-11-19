package workingcore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
)

func TestParticleSphereTurnPreservesSurfaceLight(t *testing.T) {
	// The unit point (1, 0, 0), rotated and tilted as in the native projection.
	// Geometry and the narrow Thinking beam must both be continuous.
	beam := func(angle float64) float64 {
		y := math.Sin(angle) * .309
		return math.Pow(math.Max(0, math.Cos(y*3-angle*1.8)), 22)
	}
	for _, boundary := range []float64{2 * math.Pi, 10 * math.Pi} {
		now := time.Unix(1, 0)
		var m workingcore.ParticleOrbMotion
		m.Step(now, workingcore.OrbThinking, true, workingcore.ParticleSphere)
		m.Angle = boundary - .000001
		before := m.Angle
		m.Step(now.Add(time.Microsecond), workingcore.OrbThinking, true, workingcore.ParticleSphere)
		if delta := math.Abs(beam(m.Angle) - beam(before)); delta > .0001 {
			t.Errorf("sphere surface light jumped at turn: angle %g -> %g, beam %g -> %g", before, m.Angle, beam(before), beam(m.Angle))
		}
	}
}

func TestParticleSphereBoundedMotionAndHeldExit(t *testing.T) {
	for _, scale := range []float64{.3, .74, 1} {
		now := time.Unix(1, 0)
		m := workingcore.ParticleOrbMotion{SpeedScale: scale}
		for i := range 20000 {
			phase := workingcore.OrbWorking
			if i%400 >= 200 {
				phase = workingcore.OrbThinking
			}
			now = now.Add(50 * time.Millisecond)
			m.Step(now, phase, true, workingcore.ParticleSphere)
			for _, v := range []float64{m.Angle, m.Light, m.Speed, m.Breath, m.Rate, float64(m.Glow)} {
				if math.IsNaN(v) || math.IsInf(v, 0) {
					t.Fatalf("scale=%g step=%d: nonfinite state %+v", scale, i, m)
				}
			}
			if m.Angle < 0 || m.Angle >= 10*math.Pi || m.Light < .45 || m.Light > 1 ||
				m.Speed < 1.6*scale-1e-12 || m.Speed > 2.8*scale+1e-12 ||
				m.Breath < 0 || m.Breath >= 1 || m.Rate != .5 || m.Glow != 1 || !m.Moving {
				t.Fatalf("scale=%g step=%d: state out of bounds: %+v", scale, i, m)
			}
		}
		for _, phase := range []workingcore.WorkingOrbPhase{workingcore.OrbResting, workingcore.OrbPaused, workingcore.OrbWorking} {
			// Test resting, paused, and explicit permission denial independently.
			m.Step(now, workingcore.OrbThinking, true, workingcore.ParticleSphere)
			now = now.Add(100 * time.Millisecond)
			m.Step(now, workingcore.OrbThinking, true, workingcore.ParticleSphere)
			angle, breath, light := m.Angle, m.Breath, m.Light
			m.Step(now, phase, false, workingcore.ParticleSphere)
			if m.Angle != angle || m.Breath != breath || m.Light != light || m.Glow != 1 || m.Moving {
				t.Fatalf("stop reset held pose/light: %+v", m)
			}
			for _, elapsed := range []time.Duration{100, 200, 300, 400} {
				m.Step(now.Add(elapsed*time.Millisecond), phase, false, workingcore.ParticleSphere)
				if m.Angle != angle || m.Breath != breath || m.Speed != 0 || m.Rate != 0 {
					t.Fatalf("quiet fade moved pose: %+v", m)
				}
				want := max(0, 1-float32(elapsed)/300)
				if math.Abs(float64(m.Glow-want)) > 1e-6 {
					t.Fatalf("fade at %dms = %g, want %g", elapsed, m.Glow, want)
				}
			}
			now = now.Add(time.Hour)
			m.Step(now, workingcore.OrbWorking, true, workingcore.ParticleSphere)
			if m.Angle != angle || m.Breath != breath {
				t.Fatal("resume integrated hidden time")
			}
		}
	}
}

func TestParticleSphereResumesFromPartiallyFadedMaterial(t *testing.T) {
	now := time.Unix(1, 0)
	var m workingcore.ParticleOrbMotion
	step := func(elapsed time.Duration, phase workingcore.WorkingOrbPhase) {
		now = now.Add(elapsed)
		m.Step(now, phase, true, workingcore.ParticleSphere)
	}
	check := func(breath, dim float32) {
		t.Helper()
		if m.BreathWeight != breath || m.Dim != dim {
			t.Fatalf("sphere breath weight/paused dim = %g/%g, want %g/%g", m.BreathWeight, m.Dim, breath, dim)
		}
	}
	step(0, workingcore.OrbWorking)
	check(1, 0)
	step(0, workingcore.OrbPaused)
	check(1, 0)
	step(150*time.Millisecond, workingcore.OrbPaused)
	check(.5, .5)

	angle, breath, light := m.Angle, m.Breath, m.Light
	step(0, workingcore.OrbWorking)
	check(.5, .5)
	if m.Angle != angle || m.Breath != breath || m.Light != light {
		t.Fatal("restart changed the held pose, breath phase or surface light")
	}
	step(75*time.Millisecond, workingcore.OrbWorking)
	check(.75, .25)
	step(0, workingcore.OrbPaused)
	check(.75, .25)
	step(150*time.Millisecond, workingcore.OrbPaused)
	check(.375, .625)
	step(150*time.Millisecond, workingcore.OrbPaused)
	check(0, 1)
	step(0, workingcore.OrbWorking)
	check(0, 1)
	for range 2 {
		step(150*time.Millisecond, workingcore.OrbWorking)
	}
	check(1, 0)
}
