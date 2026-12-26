package recordercore

import (
	"slices"
	"testing"
	"time"
)

func waveFrame(m *WaveformMotion, now time.Time, reduced, paused bool) WaveformFrame {
	var frame WaveformFrame
	BuildWaveformFrame(&frame, m, Rect{W: 224, H: 28}, 25, now, reduced, paused)
	return frame
}

func waveUpdate(m *WaveformMotion, now time.Time, samples ...float32) {
	a, n := NormalizeSamples(samples)
	m.Update(a, n, now, defaultWaveformTiming)
}

func waveHistory() []float32 {
	history := make([]float32, 300)
	for i := range history {
		history[i] = .3 + float32(i)/1000
	}
	return history
}

func TestWaveformBurstKeepsWindowFilled(t *testing.T) {
	history := waveHistory()
	for _, step := range []time.Duration{0, 16 * time.Millisecond} {
		now := time.Time{}
		var m WaveformMotion
		a, n := NormalizeSamples(history[:56])
		m.Reset(a, n, now)
		waveUpdate(&m, now, history[:57]...)
		now = now.Add(200 * time.Millisecond)
		waveUpdate(&m, now, history[:58]...)
		for end := 86; end <= 226; end += 28 {
			now = now.Add(step)
			waveUpdate(&m, now, history[:end]...)
			f := waveFrame(&m, now, false, false)
			if f.BarCount < WaveformBars {
				t.Errorf("step %v at %d samples: %d bars", step, end, f.BarCount)
			}
		}
		for dt := time.Duration(0); dt < m.duration; dt += 16 * time.Millisecond {
			if got := waveFrame(&m, now.Add(dt), false, false).BarCount; got < WaveformBars {
				t.Errorf("at %v: %d bars", dt, got)
				break
			}
		}
		f := waveFrame(&m, now.Add(m.duration), false, false)
		if f.NeedsFrame || f.BarCount != WaveformBars || f.Bars[0].Rect.H != history[225]*25 {
			t.Errorf("burst did not land at latest sample: %+v", f.Bars[0])
		}
	}
}

func TestWaveformInterruptedMotion(t *testing.T) {
	history := waveHistory()
	for _, tc := range []struct {
		name                string
		initial, next, last []float32
	}{
		{"append", []float32{0}, []float32{1}, []float32{1, .5}},
		{"replace", history[:56], history[:66], slices.Repeat([]float32{.9}, 56)},
		{"append full", history[:56], history[100:156], history[100:157]},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m WaveformMotion
			now := time.Time{}
			a, n := NormalizeSamples(tc.initial)
			m.Reset(a, n, now)
			waveUpdate(&m, now, tc.next...)
			now = now.Add(10 * time.Millisecond)
			before := waveFrame(&m, now, false, false)
			waveUpdate(&m, now, tc.last...)
			after := waveFrame(&m, now, false, false)
			if !slices.Equal(before.Bars[:before.BarCount], after.Bars[:after.BarCount]) {
				t.Fatalf("bars %d -> %d, first %+v -> %+v", before.BarCount, after.BarCount, before.Bars[0], after.Bars[0])
			}
		})
	}
}

func TestWaveformStaticTarget(t *testing.T) {
	for _, tc := range []struct {
		name  string
		start float32
		next  []float32
	}{
		{"morph", 1, []float32{0}},
		{"scroll", 1, []float32{1, .5}},
		{"threshold", .33, []float32{.08}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m, target WaveformMotion
			now := time.Time{}
			a, n := NormalizeSamples([]float32{tc.start})
			m.Reset(a, n, now)
			waveUpdate(&m, now, tc.next...)
			a, n = NormalizeSamples(tc.next)
			target.Reset(a, n, now)
			want := waveFrame(&target, now, false, false)
			for mode, got := range map[string]WaveformFrame{
				"reduced": waveFrame(&m, now, true, false), "paused": waveFrame(&m, now, false, true), "settled": waveFrame(&m, now.Add(time.Second), false, false),
			} {
				if got != want {
					t.Errorf("%s: clip %+v bars %d, want %+v bars %d", mode, got.Clip, got.BarCount, want.Clip, want.BarCount)
				}
			}
		})
	}
}

func TestWaveformSchedulesVisibleMotion(t *testing.T) {
	var m WaveformMotion
	now := time.Time{}
	for i, samples := range [][]float32{{0}, {0, .04}, {.01, .03}, {.01, .03, 1}, {1}} {
		waveUpdate(&m, now, samples...)
		f := waveFrame(&m, now, false, false)
		if f.NeedsFrame != (i >= 3) {
			t.Errorf("%v: needs frame = %v", samples, f.NeedsFrame)
		}
		now = now.Add(15 * time.Millisecond)
	}
}

func TestEqualizerNeedsAudiblePeriodicBar(t *testing.T) {
	specs := testInPlaceSpecs
	specs[0].Period = 0
	sig := RecentInPlaceSamples([]float32{1, 0, 0, 0})
	f := SampleInPlaceEqualizer(Rect{W: 20, H: 20}, specs, sig, 1, false, false, time.Time{}, time.Time{}, MetricsFor(SizeMedium))
	if f.NeedsFrame {
		t.Fatal("only audible bar is static")
	}
}

func TestInterruptedGlyphWeights(t *testing.T) {
	const duration = 200 * time.Millisecond
	for _, next := range []Phase{PhaseIdle, PhaseProcessing} {
		var s InPlaceState
		now := time.Time{}
		s.SyncPhase(PhaseIdle, now, duration, false, false)
		rec := s.SyncPhase(PhaseRecording, now, duration, false, false)
		now = now.Add(duration / 10)
		before := rec.Transition(now, false, false).Alpha
		snap := s.SyncPhase(next, now, duration, false, false)
		if got := snap.Transition(now, false, false).Alpha; got != before {
			t.Errorf("phase %v: weights %v -> %v", next, before, got)
		}
		end := now.Add(duration)
		settled := s.SyncPhase(next, end, duration, false, false)
		if f := settled.Transition(end, false, false); f.NeedsFrame || f.Alpha[next] != 1 || settled.duration != 0 {
			t.Errorf("phase %v did not settle: %+v", next, f)
		}
	}
}

func TestSlideAutoReopensWithActualAmount(t *testing.T) {
	var s StripState
	in := SlidePlacementInput{WindowWidth: 760, AnchorBounds: Rect{X: 10, W: 40}, Expansion: ExpansionSlideAuto, Phase: PhaseRecording, Width: 320, Amount: 1, Metrics: MetricsFor(SizeDefault)}
	if !s.ResolveSlidePlacement(in).Right {
		t.Fatal("expected right")
	}
	s.CommitPhase(PhaseRecording)
	in.AnchorBounds.X = 360
	in.Phase = PhaseIdle
	in.Amount = .5
	if !s.ResolveSlidePlacement(in).Right {
		t.Fatal("changed side while closing")
	}
	s.CommitPhase(PhaseIdle)
	in.Phase = PhaseRecording
	in.Amount = 1
	if s.ResolveSlidePlacement(in).Right {
		t.Fatal("reopening did not reconsider available space")
	}
}

func TestExitSamplesLimitCapacity(t *testing.T) {
	var s StripState
	s.ResolveContent(PhaseRecording, 0, []float32{1}, 1)
	_, _, v, _ := s.ResolveContent(PhaseIdle, 0, nil, .5)
	if cap(v) != len(v) {
		t.Fatalf("exit slice len %d cap %d", len(v), cap(v))
	}
}

func BenchmarkWaveformPaint(b *testing.B) {
	for _, tc := range []struct {
		name       string
		start, end float32
		elapsed    time.Duration
	}{
		{"silent", .01, .04, 10 * time.Millisecond},
		{"settled", .33, .08, time.Second},
		{"active", .1, .9, 10 * time.Millisecond},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var m WaveformMotion
			now := time.Time{}
			a, n := NormalizeSamples([]float32{tc.start})
			m.Reset(a, n, now)
			waveUpdate(&m, now, tc.end)
			var f WaveformFrame
			for b.Loop() {
				BuildWaveformFrame(&f, &m, Rect{W: 224, H: 28}, 25, now.Add(tc.elapsed), false, false)
			}
		})
	}
}

func BenchmarkEqualizerStatic(b *testing.B) {
	specs := testInPlaceSpecs
	specs[0].Period = 0
	sig := RecentInPlaceSamples([]float32{1, 0, 0, 0})
	m := MetricsFor(SizeMedium)
	for b.Loop() {
		SampleInPlaceEqualizer(Rect{W: 20, H: 20}, specs, sig, 1, false, false, time.Time{}, time.Time{}, m)
	}
}

func TestWaveformReplacementDuringScroll(t *testing.T) {
	history := waveHistory()
	for _, tc := range []struct {
		name                  string
		shift, packets, count int
		appendNext            bool
	}{
		{"replace burst", 28, 5, 56, false},
		{"replace then append", 10, 1, 1, true},
		{"burst then append", 28, 5, 56, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var m WaveformMotion
			now := time.Time{}
			a, n := NormalizeSamples(history[:WaveformBars])
			m.Reset(a, n, now)
			for i := 1; i <= tc.packets; i++ {
				waveUpdate(&m, now, history[:WaveformBars+i*tc.shift]...)
			}
			now = now.Add(10 * time.Millisecond)
			before := waveFrame(&m, now, false, false)
			next := slices.Repeat([]float32{.8}, tc.count)
			waveUpdate(&m, now, next...)
			after := waveFrame(&m, now, false, false)
			if !slices.Equal(before.Bars[:before.BarCount], after.Bars[:after.BarCount]) {
				t.Fatal("replacement moved the visible bars")
			}
			for dt := time.Duration(0); dt <= 300*time.Millisecond; dt += 5 * time.Millisecond {
				at := now.Add(dt)
				if tc.appendNext && dt == 10*time.Millisecond {
					next = append(next, .9)
					waveUpdate(&m, at, next...)
				}
				frame := waveFrame(&m, at, false, false)
				if frame.BarCount < tc.count {
					t.Fatalf("at %v: got %d bars, want at least %d", dt, frame.BarCount, tc.count)
				}
			}
			end := waveFrame(&m, now.Add(300*time.Millisecond), false, false)
			if end.NeedsFrame || end.BarCount != min(WaveformBars, len(next)) || end.Bars[0].Rect.H != next[len(next)-1]*25 {
				t.Fatal("replacement retained scroll travel")
			}
		})
	}
}

func TestWaveformMorphVisibility(t *testing.T) {
	var m WaveformMotion
	now := time.Time{}
	a, n := NormalizeSamples([]float32{1, 0})
	m.Reset(a, n, now)
	waveUpdate(&m, now, 1, .01)
	if waveFrame(&m, now, false, false).NeedsFrame {
		t.Error("unchanged peak and sub-threshold noise requested another frame")
	}
	m.Reset([WaveformBars]float32{}, 1, now)
	waveUpdate(&m, now, 1)
	if !waveFrame(&m, now, false, false).NeedsFrame {
		t.Error("growing peak did not request another frame")
	}
	waveUpdate(&m, now.Add(time.Second), 1, .5)
	if f := waveFrame(&m, now, false, false); f.BarCount != 1 || f.Bars[0].Rect.H != 25 {
		t.Errorf("clock reversal revived a completed morph: %d bars", f.BarCount)
	}
}

func BenchmarkWaveformStaticPeak(b *testing.B) {
	var m WaveformMotion
	now := time.Time{}
	a, n := NormalizeSamples([]float32{1, 0})
	m.Reset(a, n, now)
	waveUpdate(&m, now, 1, .01)
	var f WaveformFrame
	frames := 0
	for b.Loop() {
		for i := 0; i < 10; i++ {
			BuildWaveformFrame(&f, &m, Rect{W: 224, H: 28}, 25, now.Add(time.Duration(i)*16*time.Millisecond), false, false)
			frames++
			if !f.NeedsFrame {
				break
			}
		}
	}
	b.ReportMetric(float64(frames)/float64(b.N), "frames/op")
}
