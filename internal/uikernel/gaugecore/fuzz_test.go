package gaugecore_test

import (
	"encoding/binary"
	"math"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
)

func refFormatReading(value, fraction float64, unit string, decimals int) string {
	v := value
	u := unit
	if u == "" {
		v = fraction * 100
		u = "%"
	}
	prec := decimals
	if prec < 0 {
		prec = 0
	} else if prec > 2 {
		prec = 2
	}
	num := strconv.FormatFloat(v, 'f', prec, 64)
	if len(num) >= 2 && num[0] == '-' {
		allZero := true
		for i := 1; i < len(num); i++ {
			if num[i] != '0' && num[i] != '.' {
				allZero = false
				break
			}
		}
		if allZero {
			num = num[1:]
		}
	}
	return num + u
}

func FuzzFormatReading(f *testing.F) {
	negZero := math.Copysign(0, -1)
	f.Add(10.01, 0.1001, "°C", 0, "10°C")
	f.Add(negZero, negZero, "", 2, "")
	f.Add(-0.004, -0.00004, "ms", 2, "0.00ms")
	f.Add(-0.006, -0.00006, "ms", 2, "")
	f.Add(math.NaN(), math.NaN(), "°C", 1, "")
	f.Add(math.Inf(1), math.Inf(-1), "", 5, "+Inf%")
	f.Add(math.MaxFloat64, math.MaxFloat64, " units", 2, "")
	f.Add(-math.MaxFloat64, -math.SmallestNonzeroFloat64, "W", -10, "")
	f.Add(12.345, 0.5, "百分比", math.MaxInt, "")
	f.Add(0.0, 0.0, "\xff\xfe", math.MinInt, "")

	f.Fuzz(func(t *testing.T, value, fraction float64, unit string, decimals int, previous string) {
		if len(unit) > 256 || len(previous) > 256 {
			return
		}
		got := gaugecore.FormatReading(value, fraction, unit, decimals, previous)
		want := refFormatReading(value, fraction, unit, decimals)
		if got != want {
			t.Fatalf("FormatReading(%v, %v, %q, %d, %q) = %q, want %q", value, fraction, unit, decimals, previous, got, want)
		}
		// Determinism and previous-string reuse equivalence.
		if again := gaugecore.FormatReading(value, fraction, unit, decimals, got); again != got {
			t.Fatalf("FormatReading reuse altered output: %q -> %q", got, again)
		}
		if fresh := gaugecore.FormatReading(value, fraction, unit, decimals, ""); fresh != got {
			t.Fatalf("FormatReading depended on previous value: %q vs %q", fresh, got)
		}
		// Negative zero must never be emitted in the numeric prefix.
		effUnit := unit
		if effUnit == "" {
			effUnit = "%"
		}
		numPrefix := strings.TrimSuffix(got, effUnit)
		if numPrefix == "-0" || numPrefix == "-0.0" || numPrefix == "-0.00" {
			t.Fatalf("negative zero leaked into output %q", got)
		}
		// Valid UTF-8 unit guarantees valid UTF-8 output.
		if utf8.ValidString(unit) && !utf8.ValidString(got) {
			t.Fatalf("valid UTF-8 unit %q produced invalid UTF-8 output %q", unit, got)
		}
	})
}

func FuzzGaugeMotion(f *testing.F) {
	negZero := math.Copysign(0, -1)
	f.Add(0.75, false, []byte{0, 10, 1, 50, 2, 100, 1, 200, 3, 250, 2, 255})
	f.Add(negZero, false, []byte{0, 1, 2, 10, 1, 2, 2, 50})
	f.Add(math.NaN(), true, []byte{0, 0, 1, 10, 2, 50, 4, 1})
	f.Add(math.Inf(1), false, []byte{1, 20, 2, 50, 0, 100, 2, 200})
	f.Add(1e308, false, []byte{2, 10, 1, 50, 2, 100, 5, 1})
	f.Add(-1e308, false, []byte{2, 10, 6, 1, 2, 50, 1, 100})
	f.Add(math.MaxFloat64, false, []byte{2, 1, 1, 255, 2, 10, 3, 50})
	f.Add(0.0, false, []byte{7, 0, 1, 10, 2, 50, 0, 128, 2, 100})

	f.Fuzz(func(t *testing.T, initTarget float64, initReduced bool, ops []byte) {
		base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
		now := base

		isFinite := func(v float64) bool {
			return !math.IsNaN(v) && !math.IsInf(v, 0)
		}

		// Part 1: Direct analytic oracle & no-overshoot verification on a clean
		// finite segment with moderate magnitude, including same-direction carry,
		// near-target speed clamp, and reverse-direction Retarget trajectories at t > 0.
		if isFinite(initTarget) && math.Abs(initTarget) <= 1e100 {
			var clean gaugecore.Motion
			clean.Begin(base, initTarget, initReduced)
			v0, a0 := clean.Sample(base)
			if !isFinite(v0) {
				t.Fatalf("clean Begin(%v, %v) returned non-finite %v", initTarget, initReduced, v0)
			}
			if initReduced || initTarget == 0 {
				if v0 != initTarget || a0 {
					t.Fatalf("reduced/zero Begin(%v, %v) at t=0 gave (%v, %v), want (%v, false)", initTarget, initReduced, v0, a0, initTarget)
				}
			} else {
				lo, hi := min(0.0, initTarget), max(0.0, initTarget)
				tol := 1e-12 * max(1.0, math.Abs(initTarget))
				prev := v0
				for ms := 0; ms <= 700; ms += 35 {
					at := base.Add(time.Duration(ms) * time.Millisecond)
					v, active := clean.Sample(at)
					if !isFinite(v) {
						t.Fatalf("clean Sample at %dms non-finite: %v", ms, v)
					}
					if v < lo-tol || v > hi+tol {
						t.Fatalf("clean Sample at %dms=%v overshot [%v, %v]", ms, v, lo, hi)
					}
					if initTarget > 0 && v < prev-tol {
						t.Fatalf("clean Sample regressed upward at %dms: %v -> %v", ms, prev, v)
					}
					if initTarget < 0 && v > prev+tol {
						t.Fatalf("clean Sample regressed downward at %dms: %v -> %v", ms, prev, v)
					}
					if ms < 700 {
						// Independent critically damped curve: to + (from-to)*(1+14t)*exp(-14t).
						sec := float64(ms) / 1000
						u := 14 * sec
						want := initTarget * (1 - (1+u)*math.Exp(-u))
						if math.Abs(v-want) > 1e-11*max(1.0, math.Abs(initTarget)) {
							t.Fatalf("analytic curve mismatch at %dms: got=%v want=%v", ms, v, want)
						}
						if !active {
							t.Fatalf("clean transition became inactive early at %dms", ms)
						}
					} else if v != initTarget || active {
						t.Fatalf("clean transition did not settle at 700ms: (%v, %v) want (%v, false)", v, active, initTarget)
					}
					prev = v
				}

				// Independent ODE check across all 3 Retarget regimes at t2 > 0
				// when initTarget has non-trivial magnitude.
				if math.Abs(initTarget) >= 1e-6 {
					t1Ms := 80
					t2Ms := 120
					if len(ops) >= 2 {
						t1Ms = 20 + int(ops[0])%200
						t2Ms = 20 + int(ops[1])%400
					}
					t1Sec := float64(t1Ms) / 1000
					t2Sec := float64(t2Ms) / 1000
					e1 := math.Exp(-14 * t1Sec)
					v1 := initTarget * (1 - (1+14*t1Sec)*e1)
					vel1 := 14 * 14 * initTarget * t1Sec * e1
					atRet := base.Add(time.Duration(t1Ms) * time.Millisecond)

					// 1) Same-direction carry (target further along direction of travel),
					// 2) Near-target clamp (small remaining distance triggers 14*distance cap),
					// 3) Reverse-direction cancel (target opposite to velocity cancels momentum).
					retargets := [3]float64{
						initTarget * 2.0,
						v1 + (initTarget-v1)*0.02,
						-initTarget * 0.5,
					}
					for idx, tgt2 := range retargets {
						var seg gaugecore.Motion
						seg.Begin(base, initTarget, false)
						before, _ := seg.Sample(atRet)
						seg.Retarget(atRet, tgt2, false)
						after, _ := seg.Sample(atRet)
						if after != before {
							t.Fatalf("retarget[%d] jumped at t1=%dms: %v -> %v", idx, t1Ms, before, after)
						}
						got2, active2 := seg.Sample(atRet.Add(time.Duration(t2Ms) * time.Millisecond))
						dist := tgt2 - v1
						vel2 := vel1
						if dist >= 0 {
							vel2 = min(max(vel2, 0), 14*dist)
						} else {
							vel2 = max(min(vel2, 0), 14*dist)
						}
						offset := v1 - tgt2
						want2 := tgt2 + (offset+(vel2+14*offset)*t2Sec)*math.Exp(-14*t2Sec)
						rtol := 1e-10 * max(1.0, math.Abs(initTarget), math.Abs(tgt2))
						if !active2 && tgt2 != v1 {
							t.Fatalf("retarget[%d] inactive early at +%dms", idx, t2Ms)
						}
						if !(math.Abs(got2-want2) <= rtol) {
							t.Fatalf("retarget[%d] ODE mismatch at t1=%dms t2=%dms (init=%g tgt2=%g): got=%g want=%g",
								idx, t1Ms, t2Ms, initTarget, tgt2, got2, want2)
						}
						rlo, rhi := min(v1, tgt2), max(v1, tgt2)
						if got2 < rlo-rtol || got2 > rhi+rtol {
							t.Fatalf("retarget[%d] overshot [%g, %g]: got=%g", idx, rlo, rhi, got2)
						}
						if vend, aend := seg.Sample(atRet.Add(700 * time.Millisecond)); vend != tgt2 || aend {
							t.Fatalf("retarget[%d] failed to settle at +700ms: (%g, %v) want (%g, false)", idx, vend, aend, tgt2)
						}
					}
				}
			}
		}

		// Part 2: Adversarial target & time sequence state machine (NaN, ±Inf,
		// ±MaxFloat64, subnormals, backward clocks, rapid retargets, reduced toggles).
		targetPool := []float64{
			0, math.Copysign(0, -1), 0.25, 0.5, 1.0, -1.0,
			math.SmallestNonzeroFloat64, -math.SmallestNonzeroFloat64,
			1e308, -1e308, math.MaxFloat64, -math.MaxFloat64,
			math.NaN(), math.Inf(1), math.Inf(-1),
		}
		var m gaugecore.Motion
		if len(ops) == 0 || ops[0]%8 != 7 {
			m.Begin(now, initTarget, initReduced)
		}
		checkSample := func(label string, at time.Time) (float64, bool) {
			t.Helper()
			v, active := m.Sample(at)
			if !isFinite(v) {
				t.Fatalf("%s returned non-finite position %v (active=%v)", label, v, active)
			}
			return v, active
		}
		vInit, aInit := checkSample("init", now)
		if m.Ready && initReduced && aInit {
			t.Fatalf("Begin with reduced=true remained active: v=%v target=%v", vInit, initTarget)
		}

		steps := min(len(ops)/2, 80)
		for i := range steps {
			op := ops[2*i]
			arg := ops[2*i+1]

			pickTarget := func(b byte) float64 {
				if int(b) < len(targetPool) {
					return targetPool[b]
				}
				if len(ops) >= 8 && b%5 == 0 {
					off := int(b) % (len(ops) - 7)
					return math.Float64frombits(binary.LittleEndian.Uint64(ops[off : off+8]))
				}
				return float64(b) / 255.0
			}

			switch op % 8 {
			case 0:
				tgt := pickTarget(arg)
				reduced := op&8 != 0
				m.Begin(now, tgt, reduced)
				v, active := checkSample("Begin", now)
				if reduced && active {
					t.Fatalf("step %d: Begin(reduced=true, tgt=%v) remained active: v=%v", i, tgt, v)
				}
				if reduced && isFinite(tgt) && v != tgt {
					t.Fatalf("step %d: Begin(reduced=true, tgt=%v) landed at %v", i, tgt, v)
				}
			case 1:
				// Non-reduced Retarget must preserve C0 continuity at now when Ready.
				tgt := pickTarget(arg)
				wasReady := m.Ready
				before, _ := checkSample("pre-Retarget", now)
				m.Retarget(now, tgt, false)
				after, _ := checkSample("post-Retarget", now)
				if wasReady && isFinite(tgt) && after != before {
					t.Fatalf("step %d: non-reduced Retarget(%v) jumped %v -> %v", i, tgt, before, after)
				}
			case 2:
				// Forward step across fine and settle intervals.
				var dt time.Duration
				switch arg % 4 {
				case 0:
					dt = time.Duration(int(arg)+1) * time.Nanosecond
				case 1:
					dt = time.Duration(int(arg)+1) * 5 * time.Millisecond
				case 2:
					dt = time.Duration(int(arg)+1) * 10 * time.Millisecond
				default:
					dt = time.Duration(int(arg)+1) * time.Second
				}
				now = now.Add(dt)
				checkSample("forward", now)
			case 3:
				// Backward clock sample must remain finite and non-panicking.
				back := now.Add(-time.Duration(int(arg)+1) * 20 * time.Millisecond)
				checkSample("backward", back)
			case 4:
				// Reduced Retarget must land immediately and deactivate when Ready.
				tgt := pickTarget(arg)
				wasReady := m.Ready
				m.Retarget(now, tgt, true)
				v, active := checkSample("reduced-Retarget", now)
				if wasReady && active {
					t.Fatalf("step %d: Retarget(reduced=true, tgt=%v) remained active: v=%v", i, tgt, v)
				}
				if wasReady && isFinite(tgt) && v != tgt {
					t.Fatalf("step %d: Retarget(reduced=true, tgt=%v) landed at %v", i, tgt, v)
				}
			case 5:
				// Extreme finite reversal (-1e308 <-> +1e308).
				m.Begin(now, -1e308, false)
				now = now.Add(100 * time.Millisecond)
				checkSample("extreme-mid", now)
				m.Retarget(now, 1e308, false)
				now = now.Add(100 * time.Millisecond)
				checkSample("extreme-rev", now)
			case 6:
				// Non-finite injection followed by finite recovery.
				m.Retarget(now, math.NaN(), false)
				checkSample("after-NaN", now)
				now = now.Add(100 * time.Millisecond)
				m.Retarget(now, 0.5, false)
				checkSample("after-recovery", now)
			case 7:
				// Reset to zero-value Motion and Retarget before Begin.
				m = gaugecore.Motion{}
				m.Retarget(now, pickTarget(arg), op&8 != 0)
				checkSample("pre-Begin", now)
			}
		}

		// Final settlement check: advancing >= 700ms must always stop motion at
		// a finite resting position.
		m.Retarget(now, 0.42, false)
		finalV, finalActive := checkSample("final-settle", now.Add(701*time.Millisecond))
		if finalActive {
			t.Fatalf("Motion failed to settle after 701ms: v=%v", finalV)
		}
		if m.Ready && finalV != 0.42 {
			t.Fatalf("Motion settled to %v, want 0.42", finalV)
		}
	})
}
