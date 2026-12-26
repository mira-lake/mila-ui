package workingcore_test

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"math"
	"testing"
	"time"
)

func TestParticleOrbSpeedContinuityAndHiddenGap(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingcore.ParticleOrbMotion
	motion.Step(now, workingcore.OrbResting, true, workingcore.ParticleSphere)
	motion.Step(now.Add(100*time.Millisecond), workingcore.OrbResting, true, workingcore.ParticleSphere)
	angle, idleSpeed := motion.Angle, motion.Speed
	if angle != .35 || idleSpeed != 0 || motion.Moving {
		t.Fatal("resting sphere did not hold still")
	}
	motion.Step(now.Add(100*time.Millisecond), workingcore.OrbWorking, true, workingcore.ParticleSphere)
	if motion.Angle != angle || motion.Speed != idleSpeed {
		t.Fatal("phase update reset pose or snapped speed")
	}
	for i := 2; i <= 22; i++ {
		motion.Step(now.Add(time.Duration(i)*50*time.Millisecond), workingcore.OrbWorking, true, workingcore.ParticleSphere)
	}
	if motion.Speed < 2.7 {
		t.Fatal("working did not accelerate from idle")
	}
	angle, light := motion.Angle, motion.Light
	motion.Step(now.Add(1100*time.Millisecond), workingcore.OrbThinking, true, workingcore.ParticleSphere)
	if motion.Angle != angle || motion.Light != light {
		t.Fatal("thinking reset the current pose")
	}
	motion.Step(now.Add(1150*time.Millisecond), workingcore.OrbThinking, true, workingcore.ParticleSphere)
	if motion.Light <= light {
		t.Fatal("thinking did not ease into the light sweep")
	}
	angle = motion.Angle
	motion.Afterglow, motion.Moving = workingcore.WorkingAfterglow{}, false
	motion.Step(now.Add(time.Hour), workingcore.OrbThinking, true, workingcore.ParticleSphere)
	if motion.Angle != angle {
		t.Fatal("hidden gap advanced the field")
	}
	motion.Step(now.Add(2*time.Hour), workingcore.OrbPaused, true, workingcore.ParticleSphere)
	if motion.Moving || motion.Angle != angle {
		t.Fatal("pause did not hold the pose")
	}
}

func TestParticleBreathingRetainsPhaseAndStopsWithMotion(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingcore.ParticleOrbMotion
	motion.Step(now, workingcore.OrbWorking, true, workingcore.ParticleSphere)
	for i := 1; i <= 20; i++ {
		motion.Step(now.Add(time.Duration(i)*50*time.Millisecond), workingcore.OrbWorking, true, workingcore.ParticleSphere)
	}
	if motion.Breath < .49 || motion.Breath > .51 || workingcore.WorkingDotBreath(motion.Breath) < .99 {
		t.Fatal("active breathing did not reach its eased half-cycle at one second")
	}
	phase := motion.Breath
	motion.Step(now.Add(time.Second), workingcore.OrbResting, true, workingcore.ParticleSphere)
	if motion.Breath != phase {
		t.Fatal("idle transition restarted breathing")
	}
	motion.Step(now.Add(1100*time.Millisecond), workingcore.OrbResting, true, workingcore.ParticleSphere)
	if motion.Rate != 0 || motion.Moving {
		t.Fatal("resting sphere kept breathing")
	}
	phase = motion.Breath
	motion.Step(now.Add(time.Hour), workingcore.OrbWorking, true, workingcore.ParticleSphere)
	if motion.Breath != phase {
		t.Fatal("breathing caught up hidden time")
	}
	motion.Step(now.Add(2*time.Hour), workingcore.OrbWorking, false, workingcore.ParticleSphere)
	if motion.Breath != phase || motion.Moving {
		t.Fatal("motion denial did not freeze breathing")
	}
}

func TestParticleRingRetainsIdleDrift(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingcore.ParticleOrbMotion
	motion.Step(now, workingcore.OrbResting, true, workingcore.ParticleCircle)
	motion.Step(now.Add(100*time.Millisecond), workingcore.OrbResting, true, workingcore.ParticleCircle)
	if motion.Angle <= .35 || motion.Speed != .16 || !motion.Moving {
		t.Fatal("independent ring lost its idle rotation")
	}
}

func TestParticleRingTurnPreservesLightPhase(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingcore.ParticleOrbMotion
	motion.Step(now, workingcore.OrbWorking, true, workingcore.ParticleCircle)
	for range 84 {
		now = now.Add(100 * time.Millisecond)
		motion.Step(now, workingcore.OrbWorking, true, workingcore.ParticleCircle)
	}
	before := math.Cos(1 - motion.Angle*1.8)
	motion.Step(now.Add(100*time.Millisecond), workingcore.OrbWorking, true, workingcore.ParticleCircle)
	after := math.Cos(1 - motion.Angle*1.8)
	if math.Abs(after-before) > .13 { // At most .7 rad/s × 1.8 × .1s.
		t.Fatalf("ring light phase jumped at a geometric turn: %g -> %g", before, after)
	}
}

func TestParticleRingMotionBoundsAndExactRates(t *testing.T) {
	for _, phase := range []struct {
		phase workingcore.WorkingOrbPhase
		speed float64
		light float64
	}{{workingcore.OrbWorking, .7, .45}, {workingcore.OrbThinking, 1.05, 1}, {workingcore.OrbResting, .16, .12}, {workingcore.OrbPaused, 0, 0}} {
		now := time.Unix(1, 0)
		motion := workingcore.ParticleOrbMotion{SpeedScale: .3}
		for i := range 20000 {
			beam := math.Cos(1 - motion.Angle*1.8)
			motion.Step(now, phase.phase, true, workingcore.ParticleCircle)
			if motion.Speed != phase.speed || motion.Light != phase.light || motion.Angle < 0 || motion.Angle >= 10*math.Pi || math.IsNaN(motion.Angle) || motion.Breath < 0 || motion.Breath >= 1 {
				t.Fatalf("phase %d exceeded its numeric/rate contract: %+v", phase.phase, motion)
			}
			if i > 0 && math.Abs(math.Cos(1-motion.Angle*1.8)-beam) > phase.speed*1.8*.05+1e-12 {
				t.Fatalf("phase %d light jumped at a numeric wrap", phase.phase)
			}
			now = now.Add(50 * time.Millisecond)
		}
	}
}

func TestParticleRingTransitionHoldsPoseFadesAndSkipsHiddenTime(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingcore.ParticleOrbMotion
	motion.Step(now, workingcore.OrbWorking, true, workingcore.ParticleCircle)
	before := motion
	motion.Step(now, workingcore.OrbThinking, true, workingcore.ParticleCircle)
	if motion.Angle != before.Angle || motion.Speed != before.Speed || motion.Light != before.Light {
		t.Fatal("thinking reset the current ring pose or material")
	}
	now = now.Add(100 * time.Millisecond)
	motion.Step(now, workingcore.OrbThinking, true, workingcore.ParticleCircle)
	if motion.Speed <= before.Speed || motion.Speed >= 1.05 || motion.Light <= before.Light || motion.Light >= 1 {
		t.Fatal("thinking did not ease toward its existing speed/light targets")
	}
	angle, breath, light := motion.Angle, motion.Breath, motion.Light
	motion.Step(now, workingcore.OrbResting, false, workingcore.ParticleCircle)
	if motion.Angle != angle || motion.Breath != breath || motion.Light != light || motion.Glow != 1 || motion.Moving {
		t.Fatal("quiet ring did not immediately hold pose and remaining light")
	}
	motion.Step(now.Add(150*time.Millisecond), workingcore.OrbResting, false, workingcore.ParticleCircle)
	if motion.Angle != angle || motion.Breath != breath || motion.Glow != .5 || math.Abs(motion.Light-(light+.12)/2) > 1e-12 {
		t.Fatal("held ring light did not reach the midpoint of its 300ms fade")
	}
	motion.Step(now.Add(300*time.Millisecond), workingcore.OrbResting, false, workingcore.ParticleCircle)
	if motion.Glow != 0 || motion.Light != .12 || motion.Speed != 0 || motion.Rate != 0 || motion.Moving {
		t.Fatal("quiet ring did not settle after 300ms")
	}
	now = now.Add(time.Hour)
	motion.Step(now, workingcore.OrbResting, true, workingcore.ParticleCircle)
	if motion.Angle != angle || motion.Breath != breath {
		t.Fatal("resuming Ready drift integrated the quiet time")
	}
	motion.Step(now.Add(100*time.Millisecond), workingcore.OrbResting, true, workingcore.ParticleCircle)
	if motion.Angle == angle || !motion.Moving {
		t.Fatal("standalone Ready ring did not resume its slow drift")
	}
	angle, breath = motion.Angle, motion.Breath
	motion.Afterglow, motion.Moving = workingcore.WorkingAfterglow{}, false
	motion.Step(now.Add(time.Hour), workingcore.OrbThinking, true, workingcore.ParticleCircle)
	if motion.Angle != angle || motion.Breath != breath {
		t.Fatal("ring integrated a long hidden paint gap")
	}
	motion.Afterglow, motion.Moving = workingcore.WorkingAfterglow{}, false
	motion.Step(now.Add(2*time.Hour), workingcore.OrbPaused, true, workingcore.ParticleCircle)
	if motion.Angle != angle || motion.Breath != breath || motion.Glow != 0 || motion.Light != 0 || motion.Moving {
		t.Fatal("hidden/paused ring replayed its afterglow")
	}
}
