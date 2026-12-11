package recordercore

import (
	"math"
	"testing"
	"time"
)

var defaultWaveformTiming = WaveformTiming{
	MaxIntervalPerColumn: 250 * time.Millisecond,
	DefaultPeriod:        90 * time.Millisecond,
	MorphDuration:        90 * time.Millisecond,
}

func TestNormalizeSamplesClampingAndDetachment(t *testing.T) {
	// Empty input produces zeroed array and zero count.
	arr, n := NormalizeSamples(nil)
	if n != 0 || arr != ([WaveformBars]float32{}) {
		t.Fatalf("empty normalize = (%d, %v), want 0 and zeros", n, arr)
	}

	// Nonfinite and out-of-range values clamp to [0, 1] and right-align.
	src := []float32{
		float32(math.NaN()),
		float32(math.Inf(1)),
		float32(math.Inf(-1)),
		-0.5,
		0.25,
		1.5,
	}
	arr, n = NormalizeSamples(src)
	if n != len(src) {
		t.Fatalf("count = %d, want %d", n, len(src))
	}
	wantTail := []float32{0, 0, 0, 0, 0.25, 1}
	for i, want := range wantTail {
		got := arr[WaveformBars-n+i]
		if got != want {
			t.Fatalf("tail[%d] = %v, want %v", i, got, want)
		}
	}
	// Mutating src must not mutate arr.
	src[4] = 0.99
	if arr[WaveformBars-2] != 0.25 {
		t.Fatal("normalized output aliased caller slice")
	}

	// Oversized input keeps only the newest WaveformBars values.
	big := make([]float32, WaveformBars+17)
	for i := range big {
		big[i] = float32(i) / float32(len(big))
	}
	arr, n = NormalizeSamples(big)
	if n != WaveformBars {
		t.Fatalf("oversized count = %d, want %d", n, WaveformBars)
	}
	if arr[0] != big[17] || arr[WaveformBars-1] != big[len(big)-1] {
		t.Fatalf("oversized window endpoints = (%v, %v), want (%v, %v)", arr[0], arr[WaveformBars-1], big[17], big[len(big)-1])
	}
}

func TestWaveformMotionScrollCadenceAndMorph(t *testing.T) {
	t0 := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	raw := make([]float32, 20)
	raw[12] = 0.8
	s0, n0 := NormalizeSamples(raw)

	var m WaveformMotion
	m.Reset(s0, n0, t0)
	if m.Changed(s0, n0) {
		t.Fatal("Changed reported true immediately after Reset")
	}
	if !m.Changed(s0, -1) || !m.Changed(s0, WaveformBars+5) {
		t.Fatal("Changed did not clamp out-of-range counts properly")
	}

	// Single-column history append triggers scroll mode, not morph.
	copy(raw, raw[1:])
	raw[len(raw)-1] = 0.1
	s1, n1 := NormalizeSamples(raw)
	m.Update(s1, n1, t0.Add(70*time.Millisecond), defaultWaveformTiming)
	if m.morph {
		t.Fatal("overlapping append entered morph mode")
	}
	if m.scrollStart != 1 || m.duration != 90*time.Millisecond {
		t.Fatalf("first append scrollStart=%v duration=%v, want 1 and 90ms", m.scrollStart, m.duration)
	}
	if got := m.progress(t0.Add(40 * time.Millisecond)); got != 0 {
		t.Fatalf("non-monotonic clock progress = %v, want 0", got)
	}
	if got := m.progress(t0.Add(115 * time.Millisecond)); math.Abs(float64(got-0.5)) > 1e-4 {
		t.Fatalf("mid-scroll progress = %v, want 0.5", got)
	}

	// Second append measures live cadence (70ms), third blends into 8-column average.
	copy(raw, raw[1:])
	raw[len(raw)-1] = 0.2
	s2, n2 := NormalizeSamples(raw)
	m.Update(s2, n2, t0.Add(140*time.Millisecond), defaultWaveformTiming)
	if m.period != 70*time.Millisecond {
		t.Fatalf("learned first period = %v, want 70ms", m.period)
	}
	// Batched 2-column append after 140ms keeps period at 70ms.
	copy(raw, raw[2:])
	raw[len(raw)-2], raw[len(raw)-1] = 0.3, 0.4
	s3, n3 := NormalizeSamples(raw)
	m.Update(s3, n3, t0.Add(280*time.Millisecond), defaultWaveformTiming)
	if m.period != 70*time.Millisecond {
		t.Fatalf("blended batched period = %v, want 70ms", m.period)
	}
	if m.pastCount < 3 {
		t.Fatalf("expected bounded past tail >= 3, got %d", m.pastCount)
	}

	// Non-overlapping replacement switches to morph mode and clears past tail.
	rep := []float32{0.9, 0.1, 0.9, 0.1}
	sr, nr := NormalizeSamples(rep)
	m.Update(sr, nr, t0.Add(300*time.Millisecond), defaultWaveformTiming)
	if !m.morph || m.pastCount != 0 || m.period != 0 || m.duration != 90*time.Millisecond {
		t.Fatalf("replacement did not enter morph cleanly: morph=%v past=%d period=%v dur=%v", m.morph, m.pastCount, m.period, m.duration)
	}
	midVals := m.values(t0.Add(345 * time.Millisecond))
	// Quadratic ease-out at t=0.5 is 0.75.
	wantLast := m.from[WaveformBars-1] + (m.target[WaveformBars-1]-m.from[WaveformBars-1])*0.75
	if math.Abs(float64(midVals[WaveformBars-1]-wantLast)) > 1e-5 {
		t.Fatalf("morph mid value = %v, want %v", midVals[WaveformBars-1], wantLast)
	}
	if m.progress(t0.Add(500*time.Millisecond)) != 1 {
		t.Fatal("settled morph did not reach progress 1")
	}

	// Nonpositive MorphDuration settles immediately; huge periods saturate cleanly.
	m.Update(s0, n0, t0.Add(600*time.Millisecond), WaveformTiming{})
	if m.duration != 0 || m.progress(t0.Add(600*time.Millisecond)) != 1 {
		t.Fatalf("zero morph duration did not settle immediately: dur=%v", m.duration)
	}
	if got := mulDurationSaturating(math.MaxInt64/2, 5); got != math.MaxInt64 {
		t.Fatalf("mulDurationSaturating overflow = %v, want MaxInt64", got)
	}
	if got := mulDurationSaturating(-1, 5); got != 0 {
		t.Fatalf("mulDurationSaturating negative = %v, want 0", got)
	}
	if got := blendPeriod(math.MaxInt64/4, math.MaxInt64/2, 1); got <= 0 {
		t.Fatalf("blendPeriod overflow wrapped: %v", got)
	}
	if got := scaleDurationSaturating(math.MaxInt64/2, 4); got != math.MaxInt64 {
		t.Fatalf("scaleDurationSaturating overflow = %v, want MaxInt64", got)
	}
	if got := scaleDurationSaturating(time.Millisecond, math.NaN()); got != 0 {
		t.Fatalf("scaleDurationSaturating NaN = %v, want 0", got)
	}
}

func TestWaveformFloat32SettleParityBurstTravelAndNormalizedChanged(t *testing.T) {
	t0 := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)

	// 89,999,997ns / 90ms rounds to 1.0 under baseline float32 division and
	// must not request an extra animation frame.
	var m WaveformMotion
	a0, n0 := NormalizeSamples([]float32{0.2, 0.8, 0.4, 0.5})
	a1, n1 := NormalizeSamples([]float32{0.9, 0.1, 0.7, 0.3})
	m.Reset(a0, n0, t0)
	m.Update(a1, n1, t0, defaultWaveformTiming)
	if m.duration != 90*time.Millisecond {
		t.Fatalf("morph duration = %v, want 90ms", m.duration)
	}
	nearEnd := t0.Add(89_999_997 * time.Nanosecond)
	if got := m.progress(nearEnd); got != 1 {
		t.Fatalf("progress at 89,999,997ns / 90ms = %v, want 1", got)
	}
	var frame WaveformFrame
	BuildWaveformFrame(&frame, &m, Rect{X: 0, Y: 0, W: 224, H: 28}, 25, nearEnd, false, false)
	if frame.NeedsFrame {
		t.Fatal("waveform requested an extra frame at 89,999,997ns / 90ms")
	}

	// Five consecutive 28-column bursts at the same timestamp must accumulate
	// full 140-column travel (12.6s at 90ms/col) rather than clamping at 112.
	var burst WaveformMotion
	hist := make([]float32, WaveformBars)
	for i := range hist {
		hist[i] = float32(i+1) / 1000
	}
	initArr, initN := NormalizeSamples(hist)
	burst.Reset(initArr, initN, t0)
	seq := WaveformBars + 1
	for range 5 {
		copy(hist, hist[28:])
		for i := WaveformBars - 28; i < WaveformBars; i++ {
			hist[i] = float32(seq) / 1000
			seq++
		}
		arr, n := NormalizeSamples(hist)
		burst.Update(arr, n, t0, defaultWaveformTiming)
	}
	if burst.scrollStart != 140 {
		t.Fatalf("5x28 burst scrollStart = %v, want 140", burst.scrollStart)
	}
	wantDur := 140 * 90 * time.Millisecond
	if burst.duration != wantDur {
		t.Fatalf("5x28 burst duration = %v, want %v", burst.duration, wantDur)
	}

	// Changed must match Reset/Update sanitization for nonfinite trailing
	// samples and dirty unused prefixes so equivalent inputs do not re-trigger.
	var dirty WaveformMotion
	raw := [WaveformBars]float32{}
	raw[0] = 0.77 // unused prefix when count=4
	raw[WaveformBars-4] = float32(math.NaN())
	raw[WaveformBars-3] = float32(math.Inf(1))
	raw[WaveformBars-2] = -2.5
	raw[WaveformBars-1] = 3.5
	dirty.Reset(raw, 4, t0)
	if dirty.Changed(raw, 4) {
		t.Fatal("Changed reported true for identical unnormalized trailing input after Reset")
	}
	raw[0] = 0.11 // changing unused prefix must still not trigger Changed
	if dirty.Changed(raw, 4) {
		t.Fatal("Changed reported true when only unused prefix differed")
	}
	raw[WaveformBars-1] = 0.5
	if !dirty.Changed(raw, 4) {
		t.Fatal("Changed missed real effective-tail amplitude change")
	}
}

func TestBuildWaveformFrameGeometryAndGuards(t *testing.T) {
	t0 := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	samples := make([]float32, WaveformBars)
	samples[WaveformBars-1] = 1.0
	samples[WaveformBars-2] = 0.05 // height 1.25 <= 2 -> skipped
	samples[WaveformBars-10] = 0.5
	arr, n := NormalizeSamples(samples)

	var m WaveformMotion
	m.Reset(arr, n, t0)

	// Nil dst or nil motion or degenerate bounds must not panic.
	BuildWaveformFrame(nil, &m, Rect{W: 200, H: 28}, 25, t0, false, false)
	var frame WaveformFrame
	BuildWaveformFrame(&frame, nil, Rect{W: 200, H: 28}, 25, t0, false, false)
	if frame.RailCount != 0 || frame.BarCount != 0 || frame.NeedsFrame {
		t.Fatalf("nil motion produced non-empty frame: %+v", frame)
	}
	BuildWaveformFrame(&frame, &m, Rect{X: float32(math.NaN()), W: 200, H: 28}, 25, t0, false, false)
	if frame.RailCount != 0 || frame.BarCount != 0 {
		t.Fatalf("NaN bounds produced output: %+v", frame)
	}

	// Normal layout produces full silence rail and 2 visible bars (1.0 and 0.5).
	bounds := Rect{X: 10, Y: 6, W: 240, H: 28}
	BuildWaveformFrame(&frame, &m, bounds, 25, t0, false, false)
	if frame.RailCount != WaveformBars {
		t.Fatalf("RailCount = %d, want %d", frame.RailCount, WaveformBars)
	}
	if frame.BarCount != 2 {
		t.Fatalf("BarCount = %d, want 2 (sub-2px bar skipped)", frame.BarCount)
	}
	if frame.Bars[0].Rect.H != 25 || frame.Bars[0].InkMix != 1 || frame.Bars[0].Alpha != 1 {
		t.Fatalf("newest bar = %+v, want H=25 InkMix=1 Alpha=1", frame.Bars[0])
	}
	if frame.NeedsFrame {
		t.Fatal("settled waveform requested animation frame")
	}

	// Trigger scroll and check NeedsFrame while in-flight vs paused/reduced.
	copy(samples, samples[1:])
	samples[WaveformBars-1] = 0.9
	arr2, n2 := NormalizeSamples(samples)
	m.Update(arr2, n2, t0.Add(50*time.Millisecond), defaultWaveformTiming)

	BuildWaveformFrame(&frame, &m, bounds, 25, t0.Add(70*time.Millisecond), false, false)
	if !frame.NeedsFrame || frame.BarCount < 2 {
		t.Fatalf("in-flight scroll frame = (needs=%v bars=%d), want true and >=2", frame.NeedsFrame, frame.BarCount)
	}
	BuildWaveformFrame(&frame, &m, bounds, 25, t0.Add(70*time.Millisecond), false, true)
	if frame.NeedsFrame {
		t.Fatal("paused waveform requested animation frame")
	}
	BuildWaveformFrame(&frame, &m, bounds, 25, t0.Add(70*time.Millisecond), true, false)
	if frame.NeedsFrame {
		t.Fatal("reduced waveform requested animation frame")
	}

	// Huge bounds width must cap rail count at WaveformBars without int overflow.
	BuildWaveformFrame(&frame, &m, Rect{X: math.MaxFloat32 / 2, Y: math.MaxFloat32 / 2, W: 1e30, H: 28}, 25, t0.Add(70*time.Millisecond), false, false)
	if frame.RailCount != WaveformBars {
		t.Fatalf("huge-width RailCount = %d, want %d", frame.RailCount, WaveformBars)
	}
}
