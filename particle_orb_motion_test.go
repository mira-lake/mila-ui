package mila

import (
	"testing"
	"time"
)

func TestParticleOrbSpeedContinuityAndHiddenGap(t *testing.T) {
	now := time.Unix(1, 0)
	var motion particleOrbMotion
	motion.step(now, OrbResting, true)
	motion.step(now.Add(100*time.Millisecond), OrbResting, true)
	angle, idleSpeed := motion.angle, motion.speed
	if angle <= .35 || idleSpeed <= 0 {
		t.Fatal("idle did not drift")
	}
	motion.step(now.Add(100*time.Millisecond), OrbWorking, true)
	if motion.angle != angle || motion.speed != idleSpeed {
		t.Fatal("phase update reset pose or snapped speed")
	}
	for i := 2; i <= 22; i++ {
		motion.step(now.Add(time.Duration(i)*50*time.Millisecond), OrbWorking, true)
	}
	if motion.speed <= idleSpeed*2 {
		t.Fatal("working did not accelerate from idle")
	}
	angle, light := motion.angle, motion.light
	motion.step(now.Add(1100*time.Millisecond), OrbThinking, true)
	if motion.angle != angle || motion.light != light {
		t.Fatal("thinking reset the current pose")
	}
	motion.step(now.Add(1150*time.Millisecond), OrbThinking, true)
	if motion.light <= light {
		t.Fatal("thinking did not ease into the light sweep")
	}
	angle = motion.angle
	motion.step(now.Add(time.Hour), OrbThinking, true)
	if motion.angle != angle {
		t.Fatal("hidden gap advanced the field")
	}
	motion.step(now.Add(2*time.Hour), OrbPaused, true)
	if motion.moving || motion.angle != angle {
		t.Fatal("pause did not hold the pose")
	}
}
