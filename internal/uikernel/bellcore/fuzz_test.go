package bellcore

import (
	"math"
	"testing"
	"time"
)

func refTwoPhasePeak(from, peak, to, peakAt, u float64) float64 {
	if u <= peakAt {
		t := u / peakAt
		inv := 1 - t
		return from + (peak-from)*(1-inv*inv*inv)
	}
	t := (u - peakAt) / (1 - peakAt)
	var ease float64
	if t < 0.5 {
		ease = 4 * t * t * t
	} else {
		inv := -2*t + 2
		ease = 1 - inv*inv*inv/2
	}
	return peak + (to-peak)*ease
}

func FuzzBadgeMotionCurvesAndSequences(f *testing.F) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	f.Add(int64(320e6), int64(300e6), int64(120e6), BadgeEnterStartScale, BadgeEnterStartOpacity, uint8(BadgeEnter), []byte{0, 1, 2, 3, 4, 5, 6, 7})
	f.Add(int64(0), int64(-10), int64(1), float32(1), float32(1), uint8(BadgeExit), []byte{1, 0, 2, 5, 3, 99, 4, 0})
	f.Add(int64(math.MaxInt64), int64(math.MaxInt64), int64(math.MaxInt64), float32(math.MaxFloat32), float32(0.5), uint8(BadgePop), []byte{5, 10, 6, 20, 7, 30})
	f.Add(int64(100e6), int64(100e6), int64(100e6), nan, posInf, uint8(BadgeEnter), []byte{255, 0, 128, 64})
	f.Add(int64(math.MinInt64), int64(0), int64(100e6), negInf, float32(-2), uint8(99), []byte{10, 20, 30, 40})

	f.Fuzz(func(t *testing.T, enterNs, popNs, exitNs int64, fromScale, fromOpacity float32, modeRaw uint8, ops []byte) {
		cfg := BadgeConfig{
			EnterDuration: time.Duration(enterNs),
			PopDuration:   time.Duration(popNs),
			ExitDuration:  time.Duration(exitNs),
		}
		base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

		// Part 1: Direct single-curve invariants and independent curve oracle.
		mode := BadgeMode(modeRaw)
		st := BadgeMotion{
			Mode:        mode,
			StartAt:     base,
			LastAt:      base,
			FromScale:   fromScale,
			FromOpacity: fromOpacity,
		}
		checkFinite := func(label string, sc, op float32) {
			t.Helper()
			if !isFinite32(sc) || sc < 0 {
				t.Fatalf("%s invalid scale: %v", label, sc)
			}
			if !isFinite32(op) || op < 0 || op > 1 {
				t.Fatalf("%s invalid opacity: %v", label, op)
			}
		}

		// Sample across negative, zero, intermediate, terminal, and huge offsets.
		offsets := []time.Duration{
			-50 * time.Millisecond,
			0,
			time.Nanosecond,
			50 * time.Millisecond,
			160 * time.Millisecond,
			320 * time.Millisecond,
			time.Hour,
		}
		var prevOpacity float32
		hasPrev := false
		for idx, off := range offsets {
			s := st
			sc, op, done := s.Sample(base.Add(off), cfg)
			checkFinite("direct", sc, op)

			var dur time.Duration
			switch mode {
			case BadgeEnter:
				dur = cfg.EnterDuration
			case BadgePop:
				dur = cfg.PopDuration
			case BadgeExit:
				dur = cfg.ExitDuration
			}

			switch {
			case mode == BadgeIdle || mode > BadgeExit:
				if !done || sc != 1 || op != 1 {
					t.Fatalf("idle/unknown mode %d gave (%v, %v, %v), want (1, 1, true)", mode, sc, op, done)
				}
			case dur <= 0 || off >= dur:
				wantSc, wantOp := float32(1), float32(1)
				if mode == BadgeExit {
					wantSc, wantOp = BadgeExitEndScale, 0
				}
				if !done || sc != wantSc || op != wantOp {
					t.Fatalf("mode %d off=%v dur=%v gave (%v,%v,%v), want (%v,%v,true)", mode, off, dur, sc, op, done, wantSc, wantOp)
				}
			case off <= 0:
				if done {
					t.Fatalf("mode %d off=%v dur=%v finished prematurely", mode, off, dur)
				}
			default:
				if done {
					t.Fatalf("mode %d off=%v < dur=%v finished early", mode, off, dur)
				}
				// Independent analytic oracle on moderate finite origins.
				if isFinite32(fromScale) && fromScale >= 0 && fromScale <= 10 &&
					isFinite32(fromOpacity) && fromOpacity >= 0 && fromOpacity <= 1 {
					u := float64(off) / float64(dur)
					switch mode {
					case BadgeEnter:
						wantSc := refTwoPhasePeak(float64(fromScale), float64(badgeEnterPeakScale), 1, float64(badgeEnterPeakAt), u)
						fade := min(1.0, u/float64(badgeEnterFadeAt))
						wantOp := float64(fromOpacity) + (1-float64(fromOpacity))*fade
						if math.Abs(float64(sc)-wantSc) > 1e-4 || math.Abs(float64(op)-wantOp) > 1e-4 {
							t.Fatalf("BadgeEnter oracle mismatch u=%v: got=(%v,%v) want=(%v,%v)", u, sc, op, wantSc, wantOp)
						}
					case BadgePop:
						wantSc := refTwoPhasePeak(float64(fromScale), float64(badgePopPeakScale), 1, float64(badgePopPeakAt), u)
						if math.Abs(float64(sc)-wantSc) > 1e-4 || op != 1 {
							t.Fatalf("BadgePop oracle mismatch u=%v: got=(%v,%v) want=(%v,1)", u, sc, op, wantSc)
						}
					case BadgeExit:
						var easeInOut float64
						if u < 0.5 {
							easeInOut = 2 * u * u
						} else {
							inv := -2*u + 2
							easeInOut = 1 - inv*inv/2
						}
						easeOut := 1 - (1-u)*(1-u)
						wantSc := float64(fromScale) + (float64(BadgeExitEndScale)-float64(fromScale))*easeInOut
						wantOp := float64(fromOpacity) * (1 - easeOut)
						if math.Abs(float64(sc)-wantSc) > 1e-4 || math.Abs(float64(op)-wantOp) > 1e-4 {
							t.Fatalf("BadgeExit oracle mismatch u=%v: got=(%v,%v) want=(%v,%v)", u, sc, op, wantSc, wantOp)
						}
					}
				}
				if hasPrev {
					if mode == BadgeEnter && op < prevOpacity-1e-5 {
						t.Fatalf("BadgeEnter opacity decreased: %v -> %v at idx %d", prevOpacity, op, idx)
					}
					if mode == BadgeExit && op > prevOpacity+1e-5 {
						t.Fatalf("BadgeExit opacity increased: %v -> %v at idx %d", prevOpacity, op, idx)
					}
				}
				prevOpacity = op
				hasPrev = true
			}
		}

		// Backward clock monotonicity check on stateful BadgeMotion.
		if mode >= BadgeEnter && mode <= BadgeExit {
			stateful := st
			sc1, op1, d1 := stateful.Sample(base.Add(40*time.Millisecond), cfg)
			sc2, op2, d2 := stateful.Sample(base.Add(10*time.Millisecond), cfg)
			if sc1 != sc2 || op1 != op2 || d1 != d2 {
				t.Fatalf("backward clock changed BadgeMotion sample: (%v,%v,%v) -> (%v,%v,%v)", sc1, op1, d1, sc2, op2, d2)
			}
		}

		// Part 2: Kernel-level mode, origin-pose, and interruption sequences
		// directly driving BadgeMotion across Enter, Pop, Exit, Idle, invalid
		// modes, dynamic configs, backward clocks, and Reset.
		originPool := [...]float32{
			0, BadgeExitEndScale, BadgeEnterStartScale, BadgeEnterStartOpacity, 1, 1.18,
			-1, 2, math.MaxFloat32, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1)),
		}
		var bm BadgeMotion
		bm.Reset()
		now := base
		activeCfg := BadgeConfig{
			EnterDuration: 320 * time.Millisecond,
			PopDuration:   300 * time.Millisecond,
			ExitDuration:  120 * time.Millisecond,
		}
		if enterNs > 0 && enterNs < int64(time.Minute) {
			activeCfg.EnterDuration = time.Duration(enterNs)
		}
		if popNs > 0 && popNs < int64(time.Minute) {
			activeCfg.PopDuration = time.Duration(popNs)
		}
		if exitNs > 0 && exitNs < int64(time.Minute) {
			activeCfg.ExitDuration = time.Duration(exitNs)
		}

		steps := min(len(ops)/2, 80)
		for i := range steps {
			op := ops[2*i]
			arg := ops[2*i+1]
			switch op % 6 {
			case 0:
				// Mid-flight mode switch carrying forward the sampled pose.
				sc, alpha, done := bm.Sample(now, activeCfg)
				checkFinite("pre-interrupt", sc, alpha)
				if done {
					sc, alpha = 1, 1
				}
				modes := [5]BadgeMode{BadgeIdle, BadgeEnter, BadgePop, BadgeExit, BadgeMode(99)}
				bm = BadgeMotion{
					Mode:        modes[int(arg)%len(modes)],
					StartAt:     now,
					LastAt:      now,
					FromScale:   sc,
					FromOpacity: alpha,
				}
				sc2, alpha2, _ := bm.Sample(now, activeCfg)
				checkFinite("post-interrupt", sc2, alpha2)
			case 1:
				// Direct mode launch with arbitrary (including invalid/extreme) origin poses.
				modes := [5]BadgeMode{BadgeIdle, BadgeEnter, BadgePop, BadgeExit, BadgeMode(255)}
				bm = BadgeMotion{
					Mode:        modes[int(arg)%len(modes)],
					StartAt:     now,
					LastAt:      now,
					FromScale:   originPool[int(arg/5)%len(originPool)],
					FromOpacity: originPool[int(op/6)%len(originPool)],
				}
				sc, alpha, _ := bm.Sample(now, activeCfg)
				checkFinite("direct-launch", sc, alpha)
			case 2:
				// Forward time step and sample.
				now = now.Add(time.Duration(arg) * 5 * time.Millisecond)
				sc, alpha, _ := bm.Sample(now, activeCfg)
				checkFinite("forward-sample", sc, alpha)
			case 3:
				// Backward clock sample must match current-time sample identically.
				nowCopy := bm
				wantSc, wantAlpha, wantDone := nowCopy.Sample(now, activeCfg)
				backSc, backAlpha, backDone := bm.Sample(now.Add(-time.Duration(int(arg)+1)*time.Millisecond), activeCfg)
				checkFinite("backward-sample", backSc, backAlpha)
				if wantSc != backSc || wantAlpha != backAlpha || wantDone != backDone {
					t.Fatalf("step %d: backward clock altered sample: (%v,%v,%v) -> (%v,%v,%v)",
						i, wantSc, wantAlpha, wantDone, backSc, backAlpha, backDone)
				}
			case 4:
				// Large forward jump.
				now = now.Add(time.Duration(int(arg)+1) * time.Second)
				sc, alpha, done := bm.Sample(now, activeCfg)
				checkFinite("jump-sample", sc, alpha)
				if !done && activeCfg.EnterDuration < time.Second && activeCfg.PopDuration < time.Second && activeCfg.ExitDuration < time.Second {
					t.Fatalf("step %d: badge did not finish after %ds jump", i, int(arg)+1)
				}
			case 5:
				bm.Reset()
				sc, alpha, done := bm.Sample(now, activeCfg)
				if !done || sc != 1 || alpha != 1 {
					t.Fatalf("step %d: Reset did not settle to (1,1,true): (%v,%v,%v)", i, sc, alpha, done)
				}
			}
		}

		// Final settlement check after advancing past the longest configured duration.
		settleDur := max(activeCfg.EnterDuration, activeCfg.PopDuration, activeCfg.ExitDuration)
		sc, alpha, done := bm.Sample(now.Add(settleDur+time.Millisecond), activeCfg)
		checkFinite("final-settle", sc, alpha)
		if !done {
			t.Fatalf("BadgeMotion failed to settle after %v: mode=%d (%v,%v)", settleDur, bm.Mode, sc, alpha)
		}
	})
}

func FuzzBellMotionPhysicsAndSequences(f *testing.F) {
	f.Add(int64(180e6), int64(600e6), false, []byte{0, 1, 1, 5, 2, 10, 1, 16, 2, 42, 3, 20})
	f.Add(int64(0), int64(0), true, []byte{0, 0, 1, 1, 2, 2, 3, 3, 4, 4, 5, 5})
	f.Add(int64(math.MaxInt64), int64(math.MaxInt64), false, []byte{0, 1, 2, 5, 0, 0, 1, 1, 2, 10})
	f.Add(int64(1), int64(2), false, []byte{1, 0, 2, 1, 1, 1, 2, 1, 0, 1})
	f.Add(int64(-100), int64(-200), true, []byte{1, 0, 0, 1, 2, 5, 4, 1})
	f.Add(int64(180e6), int64(600e6), false, []byte{1, 0, 2, 60, 0, 1, 1, 1, 2, 10, 1, 0, 2, 5, 1, 1})

	f.Fuzz(func(t *testing.T, tiltNs, ringNs int64, initOpen bool, ops []byte) {
		cfg := BellConfig{
			TiltDuration: time.Duration(tiltNs),
			RingDuration: time.Duration(ringNs),
		}
		base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		if len(ops) > 0 && ops[0]&0x80 != 0 {
			base = time.Time{}
		}

		// Closed-mode maxAmp bounds the maximum ring displacement for both
		// closed and open modes (including cross-mode residual decay).
		maxClosedAmp := (bellRingBaseVel / bellRingOmega) * bellRingMaxAmpScale
		maxBodyBound := math.Abs(float64(BellOpenAngle)) + maxClosedAmp + 0.25

		var st BellMotion
		st.Snap(initOpen)
		now := base

		checkState := func(label string, body, rel float32, done bool) {
			t.Helper()
			if !isFinite32(body) || !isFinite32(rel) {
				t.Fatalf("%s non-finite pose: body=%v rel=%v", label, body, rel)
			}
			settled := st.SettledTilt()
			if settled != 0 && settled != BellOpenAngle {
				t.Fatalf("%s invalid SettledTilt=%v", label, settled)
			}
			if math.Abs(float64(rel)) > bellClapperMaxDeg+1e-3 {
				t.Fatalf("%s clapper relative angle %v exceeded clamp %v", label, rel, bellClapperMaxDeg)
			}
			if math.Abs(float64(body)) > maxBodyBound {
				t.Fatalf("%s body angle %v exceeded bound %v", label, body, maxBodyBound)
			}
			if done != !st.Animating() {
				t.Fatalf("%s done=%v disagrees with Animating()=%v", label, done, st.Animating())
			}
			if done && (body != settled || rel != 0) {
				t.Fatalf("%s settled pose mismatch: body=%v rel=%v want (%v, 0)", label, body, rel, settled)
			}
		}

		b0, r0, d0 := st.Sample(now, cfg)
		checkState("init", b0, r0, d0)
		if !d0 {
			t.Fatal("Snap must leave BellMotion settled")
		}

		steps := min(len(ops)/2, 80)
		for i := range steps {
			op := ops[2*i]
			arg := ops[2*i+1]
			open := arg&1 != 0

			switch op % 8 {
			case 0:
				// StartTilt preserves C0 body continuity whenever TiltDuration > 0.
				beforeBody, _, _ := st.Sample(now, cfg)
				st.StartTilt(now, open, cfg)
				afterBody, afterRel, done := st.Sample(now, cfg)
				checkState("StartTilt", afterBody, afterRel, done)
				if cfg.TiltDuration > 0 && math.Abs(float64(afterBody-beforeBody)) > 2e-3 {
					t.Fatalf("step %d: StartTilt jumped body %v -> %v", i, beforeBody, afterBody)
				}
			case 1:
				// TriggerRing preserves C0 body and clapper continuity.
				beforeBody, beforeRel, _ := st.Sample(now, cfg)
				st.TriggerRing(now, open, cfg)
				afterBody, afterRel, done := st.Sample(now, cfg)
				checkState("TriggerRing", afterBody, afterRel, done)
				if cfg.RingDuration <= 0 && st.ringActive {
					t.Fatalf("step %d: TriggerRing armed ringActive with RingDuration=%v", i, cfg.RingDuration)
				}
				if cfg.RingDuration > 0 {
					if math.Abs(float64(afterBody-beforeBody)) > 2e-3 || math.Abs(float64(afterRel-beforeRel)) > 2e-3 {
						t.Fatalf("step %d: TriggerRing jumped pose (%v,%v) -> (%v,%v)", i, beforeBody, beforeRel, afterBody, afterRel)
					}
				}
			case 2:
				// Fine forward step (1ns..255ms) covering lag boundary and tail.
				var dt time.Duration
				switch arg % 4 {
				case 0:
					dt = time.Duration(int(arg)+1) * time.Nanosecond
				case 1:
					dt = time.Duration(int(arg)+1) * time.Millisecond
				case 2:
					dt = time.Duration(int(arg)+1) * 5 * time.Millisecond
				default:
					dt = time.Duration(int(arg)+1) * 20 * time.Millisecond
				}
				now = now.Add(dt)
				body, rel, done := st.Sample(now, cfg)
				checkState("forward", body, rel, done)
			case 3:
				// Backward clock sample must match current-time sample identically
				// on an isolated value copy under the same config.
				nowCopy := st
				wantBody, wantRel, wantDone := nowCopy.Sample(now, cfg)
				back := now.Add(-time.Duration(int(arg)+1) * 10 * time.Millisecond)
				body, rel, done := st.Sample(back, cfg)
				checkState("backward", body, rel, done)
				if body != wantBody || rel != wantRel || done != wantDone {
					t.Fatalf("step %d: backward clock altered bell sample: now=(%v,%v,%v) back=(%v,%v,%v)",
						i, wantBody, wantRel, wantDone, body, rel, done)
				}
			case 4:
				// Large forward jump (seconds to hours).
				now = now.Add(time.Duration(int(arg)+1) * time.Second)
				body, rel, done := st.Sample(now, cfg)
				checkState("large-jump", body, rel, done)
			case 5:
				// Snap immediately settles and resets ring state.
				st.Snap(open)
				body, rel, done := st.Sample(now, cfg)
				checkState("Snap", body, rel, done)
				if !done {
					t.Fatalf("step %d: Snap did not settle", i)
				}
			case 6:
				// Dynamic config switch (e.g. reduced-motion or pace change).
				switch arg % 4 {
				case 0:
					cfg = BellConfig{TiltDuration: 180 * time.Millisecond, RingDuration: 600 * time.Millisecond}
				case 1:
					cfg = BellConfig{TiltDuration: 0, RingDuration: 0}
				case 2:
					cfg = BellConfig{TiltDuration: 1, RingDuration: 2}
				default:
					cfg = BellConfig{TiltDuration: time.Duration(tiltNs), RingDuration: time.Duration(ringNs)}
				}
				body, rel, done := st.Sample(now, cfg)
				checkState("cfg-switch", body, rel, done)
			case 7:
				// Burst retrigger sequence without intervening pauses.
				burstCfg := BellConfig{TiltDuration: 180 * time.Millisecond, RingDuration: 600 * time.Millisecond}
				for k := range 8 {
					now = now.Add(time.Duration(1+int(arg)%20) * time.Millisecond)
					st.TriggerRing(now, (k+int(arg))&1 != 0, burstCfg)
					body, rel, done := st.Sample(now, burstCfg)
					checkState("burst", body, rel, done)
				}
			}
		}

		// Finite-duration convergence verification: re-arm under bounded
		// durations and verify full settlement once time advances past both.
		settleCfg := BellConfig{TiltDuration: 180 * time.Millisecond, RingDuration: 600 * time.Millisecond}
		st.StartTilt(now, !initOpen, settleCfg)
		st.TriggerRing(now, !initOpen, settleCfg)
		if !st.Animating() {
			t.Fatal("re-armed bell with positive durations should be animating")
		}
		finalBody, finalRel, finalDone := st.Sample(now.Add(601*time.Millisecond), settleCfg)
		checkState("final-settle", finalBody, finalRel, finalDone)
		if !finalDone {
			t.Fatalf("bell failed to settle after 601ms: body=%v rel=%v", finalBody, finalRel)
		}
	})
}

func isFinite32(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}
