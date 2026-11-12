package mila

import (
	"testing"
	"time"
)

func TestParticleOrbContinuousMorphAndHiddenGap(t *testing.T) {
	now := time.Unix(1, 0)
	var motion particleOrbMotion
	motion.step(now, OrbWorking, true)
	motion.step(now.Add(100*time.Millisecond), OrbWorking, true)
	angle := motion.angle
	motion.step(now.Add(100*time.Millisecond), OrbThinking, true)
	if motion.angle != angle || motion.fold != 0 {
		t.Fatal("phase update reset the current pose")
	}
	motion.step(now.Add(150*time.Millisecond), OrbThinking, true)
	if motion.fold <= 0 || motion.fold >= 1 || motion.angle <= angle {
		t.Fatal("sphere did not ease toward the orbit")
	}
	angle, fold := motion.angle, motion.fold
	motion.step(now.Add(time.Hour), OrbThinking, true)
	if motion.angle != angle || motion.fold != fold {
		t.Fatal("hidden gap advanced the particle field")
	}
	motion.step(now.Add(2*time.Hour), OrbResting, false)
	if motion.moving || motion.fold != 0 {
		t.Fatal("resting pose did not settle into a sphere")
	}
}
