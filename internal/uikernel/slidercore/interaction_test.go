package slidercore

import (
	"math"
	"testing"
	"time"
)

func TestDecimalGridRoundTrip(t *testing.T) {
	for _, g := range []struct {
		min, max, step float64
		n              int
	}{
		{0, .3, .1, 4}, {.2, .3, .1, 2}, {100000, 100000.002, .001, 3}, {1e6, 1e6 + 1, .001, 1001},
		{1000000.001, 1000000.002, .001, 2},
	} {
		if ValidateScale(g.min, g.max, g.step) != ScaleOK {
			t.Errorf("invalid scale %+v", g)
		}
		if g.n <= PrecisionMaxTicks && TickCount(g.min, g.max, g.step) != g.n {
			t.Errorf("missing ticks %+v", g)
		}
		for i := 0; i < g.n; i++ {
			v := SnapValue(g.min+float64(i)*g.step, g.min, g.max, g.step)
			if i == g.n-1 && v != g.max {
				t.Errorf("last stop %g, want %g", v, g.max)
			}
			if got, ok := ParseNumber(FormatNumber(v), g.min, g.max, g.step); !ok || got != v {
				t.Errorf("parse %g = %g,%t", v, got, ok)
				break
			}
		}
	}
	if TickCount(0, 10, 3) != 0 {
		t.Error("invalid scale has ticks")
	}
	if _, ok := ParseNumber("1000000.0015", 1e6, 1e6+1, .001); ok {
		t.Error("accepted half step")
	}
	if FormatBubbleValue(1001500000, 1000500000, 1010500000, 1e6, nil) == FormatBubbleValue(1002500000, 1000500000, 1010500000, 1e6, nil) {
		t.Error("adjacent values have identical labels")
	}
}

func TestRangePointerPrecision(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		in := RangeDragInput{Width: 220, Inset: 10, MaxVal: 100, Low: 20, High: 80, Step: 10, LocalX: 80, RTL: rtl}
		if rtl {
			in.LocalX = 140
		}
		if r := new(RangeDrag).Update(in); r.Low != 40 {
			t.Errorf("half step rtl=%t: %+v", rtl, r)
		}
		in.Low, in.Step, in.LocalX = 30, 0, 70
		if rtl {
			in.LocalX = 150
		}
		if r := new(RangeDrag).Update(in); r.Changed {
			t.Errorf("stationary: %+v", r)
		}
		in.Hit, in.Low, in.High, in.MinVal, in.MaxVal, in.LocalX = 1, -1e16, 1, -1e16, 1, 210
		if rtl {
			in.LocalX = 10
		}
		if r := new(RangeDrag).Update(in); r.Changed {
			t.Errorf("end: %+v", r)
		}
	}
}

func TestRangeOverlapLayout(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		var d RangeDrag
		in := RangeDragInput{Width: 220, Inset: 10, MaxVal: 100, Low: 20, High: 20, Step: 10, LocalX: 50}
		d.Update(in)
		if rtl {
			in.RTL = true
		} else {
			in.Width = 420
		}
		if r := d.Update(in); r.Changed {
			t.Errorf("layout changed range %+v", r)
		}
	}
	for _, v := range []float64{34, 36} {
		for k, a := range []KeyAction{KeyStepForward, KeyStepBack} {
			if lo, hi, ok := RangeApplyKey(v, v, 0, 100, 10, k, a); ok {
				t.Errorf("blocked %g key %v moved to %g..%g", v, a, lo, hi)
			}
		}
	}
}

func TestFiniteExpandedGeometry(t *testing.T) {
	if _, _, _, ok := FocusRingGeometry(Rect{W: 20, H: 20}, 10, math.MaxFloat32, 2, 2); ok {
		t.Error("overflowed ring")
	}
	const far = 0.75 * math.MaxFloat32
	for _, r := range []Rect{
		{X: far, W: far, H: 20},
		{Y: far, W: 20, H: far},
	} {
		if ring, _, _, ok := FocusRingGeometry(r, 10, 2, 2, 2); ok {
			t.Errorf("accepted ring with overflowing edge: %+v", ring)
		}
	}
	ticks := AppendPrecisionTicks(nil, ComputePrecisionTrack(Rect{W: 3e38, H: 24}, 10, 12, 10, 20), 3)
	if !IsFinite32(ticks[2].Rect.X) {
		t.Error("overflowed tick")
	}
}

func TestBubbleHoldSampling(t *testing.T) {
	now := time.Unix(1, 0)
	var b BubbleTracker
	sample := func(b *BubbleTracker, ms int, x float32) (float32, BubbleSchedule) {
		return b.SampleTiltTarget(now.Add(time.Duration(ms)*time.Millisecond), true, false, 0, x)
	}
	sample(&b, 0, 0)
	sample(&b, 16, 12)
	other := b
	sample(&other, 43, 12)
	a, _ := sample(&b, 48, 12)
	c, _ := sample(&other, 48, 12)
	if a != c {
		t.Errorf("tilt after hold %g vs %g", a, c)
	}
	for i := 64; i < 500; i += 16 {
		if tilt, s := sample(&b, i, 12); tilt == 0 && s != BubbleScheduleNone {
			t.Fatalf("scheduled idle frame at %d", i)
		}
	}
}

func TestWakeAfterSync(t *testing.T) {
	now := time.Unix(1, 0)
	var w ElasticWake
	w.Prepare(now, 48, false, false, false, false, false, 1)
	w.Advance(now, 48, 0, 240, 5, 4, 238, false, false)
	w.Prepare(now, 48, false, false, false, false, false, .3)
	w.Prepare(now, 48, false, true, true, false, false, .8)
	if !w.Advance(now, 48, 0, 240, 5, 4, 192, false, false) {
		t.Error("lost edit")
	}
	w.Advance(now, 12, 0, 240, 20, 4, 192, false, false)
	if w.Lit(30) != 0 {
		t.Error("stale fill")
	}
}

func TestAmbientWrap(t *testing.T) {
	p := reasoningParticleTable[0]
	r := Rect{W: 240, H: 24}
	y := func(at time.Time) float32 {
		s := ReasoningStream{lastTick: at}
		return s.SampleParticles(r, r, false, false, 1, 0, nil)[0].DotRect.Y
	}
	now := time.Unix(0, 0).Add(p.Duration - p.Delay)
	if math.Abs(float64(y(now)-y(now.Add(-1)))) > .001 {
		t.Error("particle jumped at wrap")
	}
}

func TestAmbientParticleTrajectory(t *testing.T) {
	p := reasoningParticleTable[0]
	r := Rect{W: 240, H: 24}
	start := time.Unix(0, 0).Add(-p.Delay)
	// One vertical orbit takes 20/17 horizontal periods.
	period := p.Duration * 20 / 17
	for i, want := range []float32{2.2, 0, -2.2, 0, 2.2} {
		elapsed := period * time.Duration(i) / 4
		s := ReasoningStream{lastTick: start.Add(elapsed)}
		dot := s.SampleParticles(r, r, false, false, 1, 0, nil)[0]
		dy := dot.DotRect.Y + dot.DotR - p.Top*r.H
		if math.Abs(float64(dy-want)) > .001 {
			t.Errorf("vertical offset at %d/4 orbit = %g, want %g", i, dy, want)
		}
	}
}

func TestPixelResume(t *testing.T) {
	r := Rect{W: 240, H: 24}
	start := time.Unix(1, 0)
	resume := func(extra bool) BasicPixelStepResult {
		var f BasicPixelField
		prepare := func(ms int, full bool) time.Time {
			at := start.Add(time.Duration(ms) * time.Millisecond)
			f.Prepare(at, true, full, false, false, ms == 0, 120, 12, BasicPixelPrepareOptions{})
			return at
		}
		f.Step(prepare(0, true), r, r, 0, false)
		prepare(10, false)
		if extra {
			prepare(400, false)
		}
		return f.Step(prepare(500, true), r, r, 0, false)
	}
	if a, b := resume(false), resume(true); a.Fade != b.Fade {
		t.Errorf("resume %+v vs %+v", a, b)
	}
}

func TestPixelCycleSkip(t *testing.T) {
	var a BasicPixelField
	now := time.Unix(1, 0)
	a.Prepare(now, true, true, false, false, false, 0, 0, BasicPixelPrepareOptions{})
	b := a
	timing := a.Timing.resolved()
	for range 4 {
		now = a.cycleStart.Add(timing.SweepDur + a.cycleRest)
		a.animate(now, 0, timing)
	}
	b.animate(now, 0, timing)
	if a.cycleStart != b.cycleStart || a.cycleIndex != b.cycleIndex {
		t.Errorf("cycle %d at %v vs %d at %v", a.cycleIndex, a.cycleStart, b.cycleIndex, b.cycleStart)
	}
}

func BenchmarkElasticIdle(b *testing.B) {
	var buf [ElasticMaxSegments]ElasticBar
	in := ElasticFrameInput{Rect: Rect{W: 640, H: 32}, Segments: 64, Metrics: ElasticPresetMetrics(false), At: .5}
	for b.Loop() {
		ComputeElasticFrame(in, nil, buf[:0])
	}
}

func BenchmarkPixelIdle(b *testing.B) {
	var f BasicPixelField
	f.ensureSize(Rect{W: 1200, H: 48})
	now := time.Unix(1, 0)
	for b.Loop() {
		f.Prepare(now, false, false, false, false, false, 0, 0, BasicPixelPrepareOptions{})
	}
}

func TestAdjacentRangeMidpoints(t *testing.T) {
	for _, g := range []struct {
		min, max, step float64
		stops          int
	}{
		{0, 100, 1, 100}, {0, 1, .1, 10}, {-10, 0, .1, 100}, {-1, 1, .05, 40}, {-120, -20, 1, 100},
	} {
		for _, w := range []float32{220, 320, 460, 337} {
			for _, rtl := range []bool{false, true} {
				for i := range g.stops {
					x := (float64(i) + .5) * float64(w-20) / float64(g.stops)
					if rtl {
						x = float64(w-20) - x
					}
					in := RangeDragInput{
						Hit: -1, LocalX: float32(10 + x), Width: w, Inset: 10, RTL: rtl,
						Low: gridValue(g.min, float64(i), g.step), High: gridValue(g.min, float64(i+1), g.step),
						MinVal: g.min, MaxVal: g.max, Step: g.step,
					}
					if got := new(RangeDrag).Update(in); got.Changed || got.Applied || got.Low != in.Low || got.High != in.High {
						t.Errorf("width=%g rtl=%t midpoint=%g [%g,%g] step=%g: %+v", w, rtl, in.LocalX, in.Low, in.High, in.Step, got)
						break
					}
					for _, dx := range []float32{-.25, .25} {
						side := in
						side.LocalX += dx
						if got := new(RangeDrag).Update(side); !got.Applied || got.Changed || (got.ActiveKnob == 0) != ((dx < 0) != rtl) {
							t.Fatalf("off-center press %+v: %+v", side, got)
						}
					}
				}
			}
		}
	}
}
