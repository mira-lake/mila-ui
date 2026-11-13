package workingcore_test

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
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
