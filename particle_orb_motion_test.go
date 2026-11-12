package mila

import (
	"testing"
	"time"
)

func TestParticleOrbSpeedContinuityAndHiddenGap(t *testing.T) {
	now := time.Unix(1, 0)
	var motion particleOrbMotion
	motion.step(now, OrbResting, true, particleSphere)
	motion.step(now.Add(100*time.Millisecond), OrbResting, true, particleSphere)
	angle, idleSpeed := motion.angle, motion.speed
	if angle != .35 || idleSpeed != 0 || motion.moving {
		t.Fatal("resting sphere did not hold still")
	}
	motion.step(now.Add(100*time.Millisecond), OrbWorking, true, particleSphere)
	if motion.angle != angle || motion.speed != idleSpeed {
		t.Fatal("phase update reset pose or snapped speed")
	}
	for i := 2; i <= 22; i++ {
		motion.step(now.Add(time.Duration(i)*50*time.Millisecond), OrbWorking, true, particleSphere)
	}
	if motion.speed < 2.7 {
		t.Fatal("working did not accelerate from idle")
	}
	angle, light := motion.angle, motion.light
	motion.step(now.Add(1100*time.Millisecond), OrbThinking, true, particleSphere)
	if motion.angle != angle || motion.light != light {
		t.Fatal("thinking reset the current pose")
	}
	motion.step(now.Add(1150*time.Millisecond), OrbThinking, true, particleSphere)
	if motion.light <= light {
		t.Fatal("thinking did not ease into the light sweep")
	}
	angle = motion.angle
	motion.step(now.Add(time.Hour), OrbThinking, true, particleSphere)
	if motion.angle != angle {
		t.Fatal("hidden gap advanced the field")
	}
	motion.step(now.Add(2*time.Hour), OrbPaused, true, particleSphere)
	if motion.moving || motion.angle != angle {
		t.Fatal("pause did not hold the pose")
	}
}

func TestParticleBreathingRetainsPhaseAndStopsWithMotion(t *testing.T) {
	now := time.Unix(1, 0)
	var motion particleOrbMotion
	motion.step(now, OrbWorking, true, particleSphere)
	for i := 1; i <= 20; i++ {
		motion.step(now.Add(time.Duration(i)*50*time.Millisecond), OrbWorking, true, particleSphere)
	}
	if motion.breath < .49 || motion.breath > .51 || workingDotBreath(motion.breath) < .99 {
		t.Fatal("active breathing did not reach its eased half-cycle at one second")
	}
	phase := motion.breath
	motion.step(now.Add(time.Second), OrbResting, true, particleSphere)
	if motion.breath != phase {
		t.Fatal("idle transition restarted breathing")
	}
	motion.step(now.Add(1100*time.Millisecond), OrbResting, true, particleSphere)
	if motion.rate != 0 || motion.moving {
		t.Fatal("resting sphere kept breathing")
	}
	phase = motion.breath
	motion.step(now.Add(time.Hour), OrbWorking, true, particleSphere)
	if motion.breath != phase {
		t.Fatal("breathing caught up hidden time")
	}
	motion.step(now.Add(2*time.Hour), OrbWorking, false, particleSphere)
	if motion.breath != phase || motion.moving {
		t.Fatal("motion denial did not freeze breathing")
	}
}

func TestParticleRingRetainsIdleDrift(t *testing.T) {
	now := time.Unix(1, 0)
	var motion particleOrbMotion
	motion.step(now, OrbResting, true, particleCircle)
	motion.step(now.Add(100*time.Millisecond), OrbResting, true, particleCircle)
	if motion.angle <= .35 || motion.speed != .16 || !motion.moving {
		t.Fatal("independent ring lost its idle rotation")
	}
}
