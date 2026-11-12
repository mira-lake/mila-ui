package mila

import (
	"testing"
	"time"
)

func TestWorkingOrbPhaseTransitionRetainsShapeAndClock(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingOrbMotion
	motion.step(now, OrbWorking, true)
	for range 20 {
		now = now.Add(50 * time.Millisecond)
		motion.step(now, OrbWorking, true)
	}
	before := motion
	motion.step(now, OrbThinking, true)
	if motion.angle != before.angle || motion.profile != before.profile {
		t.Fatal("phase change reset the current pose")
	}
	motion.step(now.Add(50*time.Millisecond), OrbThinking, true)
	if motion.profile.speed >= before.profile.speed || motion.profile.speed <= orbProfile(OrbThinking).speed {
		t.Fatal("thinking did not ease from the current working speed")
	}
	if motion.angle <= before.angle {
		t.Fatal("phase change reversed or reset rotation")
	}
	before = motion
	motion.step(now.Add(time.Hour), OrbThinking, true)
	if motion.angle != before.angle || motion.profile != before.profile {
		t.Fatal("resume integrated hidden time")
	}
	motion.step(now.Add(2*time.Hour), OrbPaused, false)
	if motion.moving || motion.angle != before.angle {
		t.Fatal("paused state moved")
	}
	if orbProfile(OrbResting).luster == orbProfile(OrbPaused).luster {
		t.Fatal("resting and paused lost their material distinction")
	}
}
