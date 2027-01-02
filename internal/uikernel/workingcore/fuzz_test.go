package workingcore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/workingcore"
)

func isFinite64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func FuzzWorkingDotBreathAndOrbProfile(f *testing.F) {
	f.Add(0.0, int8(1), uint8(workingcore.OrbWorking))
	f.Add(0.25, int8(3), uint8(workingcore.OrbThinking))
	f.Add(0.5, int8(-2), uint8(workingcore.OrbResting))
	f.Add(0.75, int8(10), uint8(workingcore.OrbPaused))
	f.Add(math.NaN(), int8(1), uint8(255))
	f.Add(math.Inf(1), int8(-1), uint8(4))
	f.Add(math.Inf(-1), int8(0), uint8(100))
	f.Add(1e308, int8(1), uint8(0))
	f.Add(-1e308, int8(-1), uint8(1))
	f.Add(math.SmallestNonzeroFloat64, int8(2), uint8(2))

	f.Fuzz(func(t *testing.T, phase float64, shift int8, orbPhaseRaw uint8) {
		got := workingcore.WorkingDotBreath(phase)
		if !isFinite32(got) || got < 0 || got > 1 {
			t.Fatalf("WorkingDotBreath(%v) out of [0,1]: %v", phase, got)
		}
		if !isFinite64(phase) {
			if got != 0 {
				t.Fatalf("WorkingDotBreath(%v) = %v, want 0", phase, got)
			}
		} else if math.Abs(phase) <= 1e4 {
			// Independent analytic oracle: Hermite smoothstep of (1 - cos(2*pi*phase))/2.
			u := 0.5 - 0.5*math.Cos(2*math.Pi*phase)
			if u < 0 {
				u = 0
			} else if u > 1 {
				u = 1
			}
			want := u * u * (3 - 2*u)
			if math.Abs(float64(got)-want) > 1e-4 {
				t.Fatalf("WorkingDotBreath(%v) = %v, want %v", phase, got, want)
			}
			// Unit periodicity and even/half-cycle symmetry.
			shifted := workingcore.WorkingDotBreath(phase + float64(shift))
			if math.Abs(float64(shifted-got)) > 1e-3 {
				t.Fatalf("WorkingDotBreath periodicity broken: f(%v)=%v vs f(%v+%d)=%v", phase, got, phase, shift, shifted)
			}
			neg := workingcore.WorkingDotBreath(-phase)
			if math.Abs(float64(neg-got)) > 1e-5 {
				t.Fatalf("WorkingDotBreath even symmetry broken: f(%v)=%v vs f(%v)=%v", phase, got, -phase, neg)
			}
			mir := workingcore.WorkingDotBreath(1 - phase)
			if math.Abs(float64(mir-got)) > 1e-3 {
				t.Fatalf("WorkingDotBreath reflection broken: f(%v)=%v vs f(1-%v)=%v", phase, got, phase, mir)
			}
		}

		// OrbProfile invariants and unknown-phase fallback.
		p := workingcore.WorkingOrbPhase(orbPhaseRaw)
		mat := workingcore.OrbProfile(p)
		for _, v := range []float64{mat.Spread, mat.Luster, mat.Speed, mat.Aura, mat.Rings} {
			if !isFinite64(v) || v < 0 {
				t.Fatalf("OrbProfile(%d) invalid field in %+v", p, mat)
			}
		}
		if mat.Spread <= 0 || mat.Luster <= 0 {
			t.Fatalf("OrbProfile(%d) non-positive Spread/Luster: %+v", p, mat)
		}
		if p > workingcore.OrbPaused && mat != workingcore.OrbProfile(workingcore.OrbWorking) {
			t.Fatalf("unknown OrbProfile(%d) = %+v, want OrbWorking profile", p, mat)
		}
	})
}

func FuzzWorkingAfterglow(f *testing.F) {
	f.Add(int64(1000), []byte{0, 10, 1, 50, 2, 100, 3, 150, 4, 200, 5, 250})
	f.Add(int64(0), []byte{0, 0, 1, 150, 1, 150, 2, 10, 3, 5})
	f.Add(int64(-10000), []byte{0, 1, 1, 1, 4, 100, 1, 200, 5, 1})

	f.Fuzz(func(t *testing.T, baseSec int64, ops []byte) {
		const fadeDur = 300 * time.Millisecond
		var now time.Time
		if baseSec != 0 {
			// Keep base timestamp within a realistic multi-century range.
			clampedSec := baseSec % (200 * 365 * 24 * 3600)
			now = time.Unix(clampedSec, 0).UTC()
		}

		// Independent reference oracle for WorkingAfterglow.
		var refActive, refFading bool
		var refStop time.Time
		var refDecayed float32
		refStep := func(at time.Time, active, animate bool) float32 {
			if !animate {
				refActive, refFading, refStop, refDecayed = false, false, time.Time{}, 0
				return 0
			}
			if active {
				refActive, refFading, refStop, refDecayed = true, false, time.Time{}, 0
				return 1
			}
			if refActive {
				refActive, refFading, refStop, refDecayed = false, true, at, 0
			}
			if !refFading {
				return 0
			}
			dt := at.Sub(refStop)
			frac := float32(dt) / float32(fadeDur)
			if frac > refDecayed {
				refDecayed = frac
			}
			if refDecayed >= 1 {
				refActive, refFading, refStop, refDecayed = false, false, time.Time{}, 0
				return 0
			}
			return 1 - refDecayed
		}

		var fade workingcore.WorkingAfterglow
		prevFadeVal := float32(1)
		inFade := false
		maxNow := now

		steps := min(len(ops)/2, 80)
		for i := range steps {
			op := ops[2*i]
			arg := ops[2*i+1]

			var active, animate bool
			switch op % 6 {
			case 0:
				active, animate = true, true
			case 1:
				active, animate = false, true
				now = now.Add(time.Duration(arg) * 2 * time.Millisecond)
			case 2:
				active, animate = false, true
				now = now.Add(-time.Duration(int(arg)+1) * 5 * time.Millisecond)
			case 3:
				active, animate = false, false
			case 4:
				active, animate = true, false
			case 5:
				active, animate = false, true
				now = now.Add(time.Duration(int(arg)+1) * time.Second)
			}

			got := fade.Step(now, active, animate)
			if now.After(maxNow) {
				maxNow = now
			}
			want := refStep(now, active, animate)
			if !isFinite32(got) || got < 0 || got > 1 {
				t.Fatalf("step %d: afterglow out of [0,1]: %v", i, got)
			}
			if math.Abs(float64(got-want)) > 1e-6 {
				t.Fatalf("step %d: afterglow=%v want %v (active=%v animate=%v)", i, got, want, active, animate)
			}
			if !animate && got != 0 {
				t.Fatalf("step %d: denied motion returned %v, want 0", i, got)
			}
			if animate && active && got != 1 {
				t.Fatalf("step %d: active motion returned %v, want 1", i, got)
			}
			if animate && !active {
				if inFade && got > prevFadeVal+1e-6 {
					t.Fatalf("step %d: fade rebounded %v -> %v", i, prevFadeVal, got)
				}
				inFade = true
				prevFadeVal = got
			} else {
				inFade = false
				prevFadeVal = got
			}
		}

		// Stopping at maxNow and advancing 300ms while inactive must always settle to zero.
		_ = fade.Step(maxNow, false, true)
		if end := fade.Step(maxNow.Add(fadeDur), false, true); end != 0 {
			t.Fatalf("afterglow did not settle after 300ms: %v", end)
		}
	})
}

func FuzzOrbAndParticleMotionSequences(f *testing.F) {
	f.Add(1.0, []byte{0, 1, 1, 1, 2, 10, 3, 20, 4, 30, 5, 40})
	f.Add(0.5, []byte{0, 3, 0, 0, 2, 1, 2, 2, 2, 3, 2, 4})
	f.Add(math.NaN(), []byte{0, 0, 1, 1, 2, 50, 6, 1, 2, 100})
	f.Add(math.Inf(1), []byte{0, 2, 1, 0, 7, 1, 2, 10, 5, 5})
	f.Add(math.Inf(-1), []byte{0, 255, 2, 1, 3, 1, 4, 1})
	f.Add(math.SmallestNonzeroFloat64, []byte{0, 3, 0, 0, 2, 0, 2, 1, 2, 2})
	f.Add(0.0, []byte{0, 1, 2, 50, 4, 10, 0, 2, 2, 100, 6, 0, 2, 200})

	f.Fuzz(func(t *testing.T, speedScale float64, ops []byte) {
		base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		if len(ops) > 0 && ops[0]&0x80 != 0 {
			base = time.Time{}
		}

		// Independent frame-partition invariance check: integrating over a
		// positive dt in one step vs two equal halves yields the same pose.
		if len(ops) >= 2 {
			dtMs := time.Duration(1+int(ops[1])%400) * time.Millisecond
			var orb1, orb2 workingcore.WorkingOrbMotion
			var sph1, sph2 workingcore.ParticleOrbMotion
			sph1.SpeedScale, sph2.SpeedScale = speedScale, speedScale
			orb1.Step(base, workingcore.OrbPaused, true)
			orb2.Step(base, workingcore.OrbPaused, true)
			sph1.Step(base, workingcore.OrbPaused, true, workingcore.ParticleSphere)
			sph2.Step(base, workingcore.OrbPaused, true, workingcore.ParticleSphere)

			orb1.Step(base, workingcore.OrbWorking, true)
			orb1.Step(base.Add(dtMs), workingcore.OrbWorking, true)
			sph1.Step(base, workingcore.OrbWorking, true, workingcore.ParticleSphere)
			sph1.Step(base.Add(dtMs), workingcore.OrbWorking, true, workingcore.ParticleSphere)

			half := dtMs / 2
			orb2.Step(base, workingcore.OrbWorking, true)
			orb2.Step(base.Add(half), workingcore.OrbWorking, true)
			orb2.Step(base.Add(dtMs), workingcore.OrbWorking, true)
			sph2.Step(base, workingcore.OrbWorking, true, workingcore.ParticleSphere)
			sph2.Step(base.Add(half), workingcore.OrbWorking, true, workingcore.ParticleSphere)
			sph2.Step(base.Add(dtMs), workingcore.OrbWorking, true, workingcore.ParticleSphere)

			if math.Abs(orb1.Angle-orb2.Angle) > 1e-8 || math.Abs(orb1.Profile.Speed-orb2.Profile.Speed) > 1e-8 {
				t.Fatalf("WorkingOrbMotion partition mismatch over %v: 1-step=(%v,%v) vs 2-step=(%v,%v)",
					dtMs, orb1.Angle, orb1.Profile.Speed, orb2.Angle, orb2.Profile.Speed)
			}
			if math.Abs(sph1.Angle-sph2.Angle) > 1e-8 || math.Abs(sph1.Breath-sph2.Breath) > 1e-8 {
				t.Fatalf("ParticleOrbMotion partition mismatch over %v: 1-step=(%v,%v) vs 2-step=(%v,%v)",
					dtMs, sph1.Angle, sph1.Breath, sph2.Angle, sph2.Breath)
			}
		}

		var orb workingcore.WorkingOrbMotion
		part := workingcore.ParticleOrbMotion{SpeedScale: speedScale}
		now := base
		phase := workingcore.OrbWorking
		active := true
		figure := workingcore.ParticleSphere

		checkInvariants := func(step int) {
			t.Helper()
			// WorkingOrbMotion bounds.
			for _, v := range []float64{
				orb.Angle, orb.Profile.Spread, orb.Profile.Luster,
				orb.Profile.Speed, orb.Profile.Aura, orb.Profile.Rings,
				float64(orb.Glow),
			} {
				if !isFinite64(v) {
					t.Fatalf("step %d: non-finite WorkingOrbMotion state: %+v", step, orb)
				}
			}
			if orb.Glow < 0 || orb.Glow > 1 {
				t.Fatalf("step %d: orb.Glow out of [0,1]: %v", step, orb.Glow)
			}
			if orb.Angle < -28 || orb.Angle >= 100*360 {
				t.Fatalf("step %d: orb.Angle out of [-28, 36000): %v", step, orb.Angle)
			}
			if orb.Profile.Speed < 0 || orb.Profile.Speed > 46+1e-9 {
				t.Fatalf("step %d: orb.Profile.Speed out of [0, 46]: %v", step, orb.Profile.Speed)
			}
			if !orb.Moving && orb.Profile.Speed != 0 {
				t.Fatalf("step %d: stationary orb has non-zero speed %v", step, orb.Profile.Speed)
			}
			if orb.Profile.Spread < 0.72-1e-6 || orb.Profile.Spread > 1.04+1e-6 ||
				orb.Profile.Luster < 0.35-1e-6 || orb.Profile.Luster > 1+1e-6 ||
				orb.Profile.Aura < 0.055-1e-6 || orb.Profile.Aura > 0.30+1e-6 ||
				orb.Profile.Rings < -1e-6 || orb.Profile.Rings > 1+1e-6 {
				t.Fatalf("step %d: orb.Profile out of envelope: %+v", step, orb.Profile)
			}

			// ParticleOrbMotion bounds.
			for _, v := range []float64{
				part.Angle, part.Light, part.Speed, part.Breath, part.Rate,
				float64(part.BreathWeight), float64(part.Dim), float64(part.Glow),
			} {
				if !isFinite64(v) {
					t.Fatalf("step %d: non-finite ParticleOrbMotion state: %+v", step, part)
				}
			}
			if part.Glow < 0 || part.Glow > 1 || part.BreathWeight < 0 || part.BreathWeight > 1 || part.Dim < 0 || part.Dim > 1 {
				t.Fatalf("step %d: particle weights out of [0,1]: glow=%v bw=%v dim=%v", step, part.Glow, part.BreathWeight, part.Dim)
			}
			if part.Angle < 0 || part.Angle >= 10*math.Pi {
				t.Fatalf("step %d: part.Angle out of [0, 10*pi): %v", step, part.Angle)
			}
			if part.Breath < 0 || part.Breath >= 1 {
				t.Fatalf("step %d: part.Breath out of [0, 1): %v", step, part.Breath)
			}
			if part.Light < -1e-9 || part.Light > 1+1e-9 || part.Speed < 0 || part.Speed > 2.8+1e-9 || part.Rate < 0 || part.Rate > 0.5+1e-9 {
				t.Fatalf("step %d: particle kinematics out of envelope: %+v", step, part)
			}
			if !part.Moving && (part.Speed != 0 || part.Rate != 0) {
				t.Fatalf("step %d: stationary particle has speed=%v rate=%v", step, part.Speed, part.Rate)
			}
		}

		steps := min(len(ops)/2, 80)
		initialized := false
		for i := range steps {
			op := ops[2*i]
			arg := ops[2*i+1]

			wasInitialized := initialized
			prevOrbAngle := orb.Angle
			prevOrbMoving := orb.Moving
			prevPartAngle, prevPartBreath := part.Angle, part.Breath
			prevPartMoving := part.Moving

			switch op % 8 {
			case 0:
				// Change phase (including out-of-range phase value 255).
				phases := [5]workingcore.WorkingOrbPhase{
					workingcore.OrbWorking,
					workingcore.OrbThinking,
					workingcore.OrbResting,
					workingcore.OrbPaused,
					workingcore.WorkingOrbPhase(255),
				}
				phase = phases[int(arg)%len(phases)]
				orb.Step(now, phase, active)
				part.Step(now, phase, active, figure)
				initialized = true
			case 1:
				// Toggle activity permission.
				active = arg&1 != 0
				orb.Step(now, phase, active)
				part.Step(now, phase, active, figure)
				initialized = true
			case 2:
				// Advance clock across nanosecond, millisecond, and multi-second ranges.
				var dt time.Duration
				switch arg % 4 {
				case 0:
					dt = time.Duration(1+int(arg)) * time.Nanosecond
				case 1:
					dt = time.Duration(1+int(arg)) * time.Millisecond
				case 2:
					dt = time.Duration(1+int(arg)) * 10 * time.Millisecond
				default:
					dt = time.Duration(1+int(arg)) * time.Second
				}
				now = now.Add(dt)
				orb.Step(now, phase, active)
				part.Step(now, phase, active, figure)
				initialized = true
			case 3:
				// Backward clock sample must match current-time sample identically
				// on isolated value copies (initializing first if not yet initialized,
				// and comparing observable fields without NaN SpeedScale equality).
				if !initialized {
					orb.Step(now, phase, active)
					part.Step(now, phase, active, figure)
					initialized = true
					wasInitialized = true
					prevOrbAngle, prevOrbMoving = orb.Angle, orb.Moving
					prevPartAngle, prevPartBreath, prevPartMoving = part.Angle, part.Breath, part.Moving
				}
				orbNow := orb
				partNow := part
				orbNow.Step(now, phase, active)
				partNow.Step(now, phase, active, figure)
				back := now.Add(-time.Duration(1+int(arg)) * 10 * time.Millisecond)
				orb.Step(back, phase, active)
				part.Step(back, phase, active, figure)
				if orb.Angle != orbNow.Angle || orb.Profile != orbNow.Profile ||
					orb.Glow != orbNow.Glow || orb.Moving != orbNow.Moving {
					t.Fatalf("step %d: backward clock altered orb: now=%+v back=%+v", i, orbNow, orb)
				}
				if part.Angle != partNow.Angle || part.Light != partNow.Light ||
					part.Speed != partNow.Speed || part.Breath != partNow.Breath ||
					part.Rate != partNow.Rate || part.BreathWeight != partNow.BreathWeight ||
					part.Dim != partNow.Dim || part.Glow != partNow.Glow || part.Moving != partNow.Moving {
					t.Fatalf("step %d: backward clock altered particle: now=%+v back=%+v", i, partNow, part)
				}
			case 4:
				// Visibility interruption: clear Afterglow and Moving, advance
				// off-screen clock, and verify first visible frame keeps pose.
				orb.Afterglow, orb.Moving = workingcore.WorkingAfterglow{}, false
				part.Afterglow, part.Moving = workingcore.WorkingAfterglow{}, false
				heldOrbAngle := orb.Angle
				heldPartAngle, heldPartBreath := part.Angle, part.Breath
				now = now.Add(time.Duration(1+int(arg)) * time.Minute)
				orb.Step(now, phase, active)
				part.Step(now, phase, active, figure)
				if wasInitialized {
					if orb.Angle != heldOrbAngle {
						t.Fatalf("step %d: visibility interruption advanced orb angle %v -> %v", i, heldOrbAngle, orb.Angle)
					}
					if part.Angle != heldPartAngle || part.Breath != heldPartBreath {
						t.Fatalf("step %d: visibility interruption advanced particle (%v,%v) -> (%v,%v)",
							i, heldPartAngle, heldPartBreath, part.Angle, part.Breath)
					}
				}
				initialized = true
			case 5:
				// Switch figure (Sphere / Circle / out-of-range).
				figure = workingcore.ParticleFigure(arg % 3)
				part.Step(now, phase, active, figure)
				orb.Step(now, phase, active)
				initialized = true
			case 6:
				// Mutate SpeedScale dynamically (valid, zero, negative, non-finite).
				scales := [...]float64{0.3, 0.74, 1.0, 0, -0.5, 2.0, math.NaN(), math.Inf(1)}
				part.SpeedScale = scales[int(arg)%len(scales)]
				part.Step(now, phase, active, figure)
				orb.Step(now, phase, active)
				initialized = true
			case 7:
				// Huge forward stall (hours) bounded to <=1s motion per frame.
				now = now.Add(time.Duration(1+int(arg)) * time.Hour)
				orb.Step(now, phase, active)
				part.Step(now, phase, active, figure)
				initialized = true
			}

			checkInvariants(i)
			if wasInitialized && !prevOrbMoving && !orb.Moving && orb.Angle != prevOrbAngle {
				t.Fatalf("step %d: stationary orb angle drifted %v -> %v", i, prevOrbAngle, orb.Angle)
			}
			if wasInitialized && !prevPartMoving && !part.Moving && (part.Angle != prevPartAngle || part.Breath != prevPartBreath) {
				t.Fatalf("step %d: stationary particle pose drifted (%v,%v) -> (%v,%v)",
					i, prevPartAngle, prevPartBreath, part.Angle, part.Breath)
			}
		}

		// Final convergence check: disabling activity and advancing past the
		// 300ms afterglow deadline must settle both motions cleanly.
		orb.Step(now, workingcore.OrbPaused, false)
		part.Step(now, workingcore.OrbPaused, false, figure)
		settleAt := now.Add(301 * time.Millisecond)
		orb.Step(settleAt, workingcore.OrbPaused, false)
		part.Step(settleAt, workingcore.OrbPaused, false, figure)
		checkInvariants(steps)
		if orb.Moving || orb.Glow != 0 || orb.Profile != workingcore.OrbProfile(workingcore.OrbPaused) {
			t.Fatalf("WorkingOrbMotion failed to settle: %+v", orb)
		}
		if part.Moving || part.Glow != 0 || part.Light != 0 || part.BreathWeight != 0 || part.Dim != 1 {
			t.Fatalf("ParticleOrbMotion failed to settle: %+v", part)
		}
	})
}
