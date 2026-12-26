package workingcore_test

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
	"testing"
	"time"
)

func TestMotionIgnoresElapsedTimeAlreadyIntegrated(t *testing.T) {
	start := time.Unix(1, 0)
	var orb workingcore.WorkingOrbMotion
	var particle workingcore.ParticleOrbMotion
	step := func(at time.Time) {
		orb.Step(at, workingcore.OrbWorking, true)
		particle.Step(at, workingcore.OrbWorking, true, workingcore.ParticleSphere)
	}
	step(start)
	last := start.Add(100 * time.Millisecond)
	step(last)
	wantOrb, wantParticle := orb, particle
	for _, at := range []time.Time{start, last, {}, last} {
		step(at)
		if orb != wantOrb || particle != wantParticle {
			t.Fatalf("replayed timestamp %v changed the integrated motion", at)
		}
	}
}

func TestWorkingAfterglowIsFiniteAndRespectsMotionDenial(t *testing.T) {
	now := time.Unix(1, 0)
	var fade workingcore.WorkingAfterglow
	if fade.Step(now, true, true) != 1 || fade.Step(now, false, true) != 1 {
		t.Fatal("stop discarded the remaining light")
	}
	if value := fade.Step(now.Add(150*time.Millisecond), false, true); value <= 0 || value >= 1 {
		t.Fatal("afterglow did not fade over 300ms")
	}
	if fade.Step(now.Add(300*time.Millisecond), false, true) != 0 {
		t.Fatal("afterglow did not finish")
	}
	fade.Step(now, true, true)
	if fade.Step(now, false, false) != 0 || fade.Step(now.Add(time.Second), false, true) != 0 {
		t.Fatal("reduced/inactive presentation replayed an exit")
	}
}

func TestWorkingAfterglowIsMonotonicOnBackwardClock(t *testing.T) {
	now := time.Unix(1, 0)
	var fade workingcore.WorkingAfterglow
	fade.Step(now, true, true)
	fade.Step(now, false, true)
	half := fade.Step(now.Add(150*time.Millisecond), false, true)
	if half <= 0 || half >= 1 {
		t.Fatalf("mid-fade glow = %v, want in (0, 1)", half)
	}
	rebound := fade.Step(now.Add(60*time.Millisecond), false, true)
	if rebound > half {
		t.Fatalf("backward timestamp rebounded glow from %v to %v", half, rebound)
	}
	// Reactivating clears prior decay and starts fresh on the next stop.
	if got := fade.Step(now.Add(200*time.Millisecond), true, true); got != 1 {
		t.Fatalf("reactivated glow = %v, want 1", got)
	}
	if got := fade.Step(now.Add(200*time.Millisecond), false, true); got != 1 {
		t.Fatalf("fresh stop glow = %v, want 1", got)
	}
}

func TestParticleStopFreezesPoseWhileItsLightFades(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingcore.ParticleOrbMotion
	for i := range 21 {
		motion.Step(now.Add(time.Duration(i)*50*time.Millisecond), workingcore.OrbWorking, true, workingcore.ParticleSphere)
	}
	angle, breath := motion.Angle, motion.Breath
	stop := now.Add(time.Second)
	motion.Step(stop, workingcore.OrbResting, true, workingcore.ParticleSphere)
	if motion.Glow != 1 || motion.Moving || motion.Speed != 0 || motion.Angle != angle {
		t.Fatal("stop did not hold the current pose and light")
	}
	motion.Step(stop.Add(150*time.Millisecond), workingcore.OrbResting, true, workingcore.ParticleSphere)
	if motion.Glow <= 0 || motion.Glow >= 1 || motion.Angle != angle || motion.Breath != breath {
		t.Fatal("exit moved the field or discarded its remaining light")
	}
	motion.Step(stop.Add(301*time.Millisecond), workingcore.OrbResting, true, workingcore.ParticleSphere)
	if motion.Glow != 0 || motion.Moving {
		t.Fatal("particle exit did not settle")
	}
}

func TestFluidStopHoldsAngleAndFadesActivityRings(t *testing.T) {
	now := time.Unix(1, 0)
	var motion workingcore.WorkingOrbMotion
	for i := range 21 {
		motion.Step(now.Add(time.Duration(i)*50*time.Millisecond), workingcore.OrbWorking, true)
	}
	angle := motion.Angle
	stop := now.Add(time.Second)
	motion.Step(stop, workingcore.OrbResting, true)
	motion.Step(stop.Add(150*time.Millisecond), workingcore.OrbResting, true)
	if motion.Angle != angle || motion.Profile.Speed != 0 || motion.Profile.Rings <= 0 || motion.Profile.Rings >= 1 {
		t.Fatal("fluid exit moved its held pose or snapped its rings")
	}
	motion.Step(stop.Add(301*time.Millisecond), workingcore.OrbResting, true)
	if motion.Profile.Rings != 0 || motion.Glow != 0 || motion.Moving {
		t.Fatal("fluid exit did not settle")
	}
}
