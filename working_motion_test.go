package mila

import (
	"testing"
	"time"
)

func TestWorkingAfterglowIsFiniteAndRespectsMotionDenial(t *testing.T) {
	now := time.Unix(1, 0)
	var fade workingAfterglow
	if fade.step(now, true, true) != 1 || fade.step(now, false, true) != 1 {
		t.Fatal("stop discarded the remaining light")
	}
	if value := fade.step(now.Add(150*time.Millisecond), false, true); value <= 0 || value >= 1 {
		t.Fatal("afterglow did not fade over 300ms")
	}
	if fade.step(now.Add(300*time.Millisecond), false, true) != 0 {
		t.Fatal("afterglow did not finish")
	}
	fade.step(now, true, true)
	if fade.step(now, false, false) != 0 || fade.step(now.Add(time.Second), false, true) != 0 {
		t.Fatal("reduced/inactive presentation replayed an exit")
	}
}

func TestParticleStopFreezesPoseWhileItsLightFades(t *testing.T) {
	now := time.Unix(1, 0)
	var motion particleOrbMotion
	for i := range 21 {
		motion.step(now.Add(time.Duration(i)*50*time.Millisecond), OrbWorking, true, particleSphere)
	}
	angle, breath := motion.angle, motion.breath
	stop := now.Add(time.Second)
	motion.step(stop, OrbResting, true, particleSphere)
	if motion.glow != 1 || motion.moving || motion.speed != 0 || motion.angle != angle {
		t.Fatal("stop did not hold the current pose and light")
	}
	motion.step(stop.Add(150*time.Millisecond), OrbResting, true, particleSphere)
	if motion.glow <= 0 || motion.glow >= 1 || motion.angle != angle || motion.breath != breath {
		t.Fatal("exit moved the field or discarded its remaining light")
	}
	motion.step(stop.Add(301*time.Millisecond), OrbResting, true, particleSphere)
	if motion.glow != 0 || motion.moving {
		t.Fatal("particle exit did not settle")
	}
}

func TestFluidStopHoldsAngleAndFadesActivityRings(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingOrbMotion
	for i := range 21 {
		motion.step(now.Add(time.Duration(i)*50*time.Millisecond), OrbWorking, true)
	}
	angle := motion.angle
	stop := now.Add(time.Second)
	motion.step(stop, OrbResting, true)
	motion.step(stop.Add(150*time.Millisecond), OrbResting, true)
	if motion.angle != angle || motion.profile.speed != 0 || motion.profile.rings <= 0 || motion.profile.rings >= 1 {
		t.Fatal("fluid exit moved its held pose or snapped its rings")
	}
	motion.step(stop.Add(301*time.Millisecond), OrbResting, true)
	if motion.profile.rings != 0 || motion.glow != 0 || motion.moving {
		t.Fatal("fluid exit did not settle")
	}
}
