package workingcore_test

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"testing"
	"time"
)

func TestWorkingOrbPhaseTransitionRetainsShapeAndClock(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingcore.WorkingOrbMotion
	motion.Step(now, workingcore.OrbWorking, true)
	for range 20 {
		now = now.Add(50 * time.Millisecond)
		motion.Step(now, workingcore.OrbWorking, true)
	}
	before := motion
	motion.Step(now, workingcore.OrbThinking, true)
	if motion.Angle != before.Angle || motion.Profile != before.Profile {
		t.Fatal("phase change reset the current pose")
	}
	motion.Step(now.Add(50*time.Millisecond), workingcore.OrbThinking, true)
	if motion.Profile.Speed >= before.Profile.Speed || motion.Profile.Speed <= workingcore.OrbProfile(workingcore.OrbThinking).Speed {
		t.Fatal("thinking did not ease from the current working speed")
	}
	if motion.Angle <= before.Angle {
		t.Fatal("phase change reversed or reset rotation")
	}
	before = motion
	motion.Step(now.Add(time.Hour), workingcore.OrbThinking, true)
	if motion.Angle != before.Angle || motion.Profile != before.Profile {
		t.Fatal("resume integrated hidden time")
	}
	motion.Step(now.Add(2*time.Hour), workingcore.OrbPaused, false)
	if motion.Moving || motion.Angle != before.Angle {
		t.Fatal("paused state moved")
	}
	if workingcore.OrbProfile(workingcore.OrbResting).Luster == workingcore.OrbProfile(workingcore.OrbPaused).Luster {
		t.Fatal("resting and paused lost their material distinction")
	}
}
