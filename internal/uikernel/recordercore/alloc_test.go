package recordercore

import (
	"testing"
	"time"
)

// Package-level sinks prevent the compiler from eliminating pure value calls
// or avoiding escape of acquired callback closures during allocation checks.
var (
	allocSinkFloat32 float32
	allocSinkInt     int
	allocSinkBool    bool
	allocSinkString  string
	allocSinkRect    Rect
	allocSinkArc     *[processingArcPts][2]float32
	allocSinkFunc    func()
	allocSinkLayout  StripLayout
	allocSinkAnchor  AnchorFrame
	allocSinkPulse   InPlacePulseFrame
	allocSinkTrans   InPlaceTransitionFrame
	allocSinkEq      InPlaceEqFrame
)

func TestSteadyStateZeroAllocations(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 9, 30, 0, 0, time.UTC)
	m := MetricsFor(SizeDefault)

	t.Run("WaveformNormalizeUpdateAndFrame", func(t *testing.T) {
		histA := make([]float32, WaveformBars)
		histB := make([]float32, WaveformBars)
		for i := range WaveformBars {
			histA[i] = float32((i*7)%19) / 18.0
		}
		copy(histB, histA[1:])
		histB[WaveformBars-1] = 0.85

		var wm WaveformMotion
		arrA, nA := NormalizeSamples(histA)
		wm.Reset(arrA, nA, t0)
		wm.Update(arrA, nA, t0.Add(70*time.Millisecond), defaultWaveformTiming)

		var frame WaveformFrame
		bounds := Rect{X: 12, Y: 6, W: 224, H: 28}
		step := 0
		allocs := testing.AllocsPerRun(100, func() {
			step++
			src := histA
			if step%2 == 1 {
				src = histB
			}
			arr, n := NormalizeSamples(src)
			now := t0.Add(time.Duration(step) * 35 * time.Millisecond)
			if wm.Changed(arr, n) {
				wm.Update(arr, n, now, defaultWaveformTiming)
			}
			BuildWaveformFrame(&frame, &wm, bounds, m.WaveformAmp, now.Add(16*time.Millisecond), false, false)
			allocSinkInt = frame.BarCount + frame.RailCount
			allocSinkBool = frame.NeedsFrame
		})
		if allocs != 0 {
			t.Fatalf("waveform hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("PlacementStripAndAnchorGeometry", func(t *testing.T) {
		var s StripState
		in := SlidePlacementInput{
			WindowWidth:  760,
			SlideBounds:  Rect{X: 20, Y: 0, W: 700, H: 120},
			AnchorBounds: Rect{X: 640, Y: 40, W: 40, H: 40},
			Expansion:    ExpansionSlideAuto,
			Phase:        PhaseRecording,
			Width:        320,
			Amount:       0.65,
			Metrics:      m,
		}
		samples := []float32{0.2, 0.7, 0.45, 0.92, 0.33, 0.81}
		_ = s.ResolveSlidePlacement(in)
		allocs := testing.AllocsPerRun(100, func() {
			sf := s.BeginFrame(PhaseRecording, t0.Add(time.Second), false, false, false)
			res := s.ResolveSlidePlacement(in)
			span := StripSpan(m.Slot, res.Extent, 0.65)
			vp, _, vs, show := s.ResolveContent(PhaseRecording, 125*time.Second, samples, 0.65)
			lay := ResolveStripLayout(sf.Active, vp, res.Extent, 0.65, m)
			crossed := CrossedStripThresholds(res.Extent, 280, m)
			af := ResolveAnchorFrame(0.65, m)
			disc := CenteredSquare(Rect{X: 640, Y: 40, W: 38, H: 38}, af.Diameter)
			ang := ProcessingRingAngle(t0.Add(340*time.Millisecond), t0, time.Second, false, false)
			arc := ProcessingArcPoints(m.Size)
			tip := s.SyncAnchorTooltip(sf.PhaseChanged, true, true)
			s.CommitPhase(PhaseRecording)

			allocSinkFloat32 = span + ang
			allocSinkInt = len(vs)
			allocSinkBool = show || crossed || tip
			allocSinkLayout = lay
			allocSinkAnchor = af
			allocSinkRect = disc
			allocSinkArc = arc
		})
		if allocs != 0 {
			t.Fatalf("placement/strip/anchor hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("ActionSlotsRefreshAndAcquire", func(t *testing.T) {
		var slots ActionSlots
		onStart := func() {}
		onConfirm := func() {}
		onCancel := func() {}
		availIdle := ActionAvailability{Phase: PhaseIdle, HasStart: true, HasConfirm: true, HasCancel: true}
		availRec := ActionAvailability{Phase: PhaseRecording, HasStart: true, HasConfirm: true, HasCancel: true}

		// Warm the cached bound closures once.
		slots.Refresh(availIdle, onStart, onConfirm, onCancel)
		allocSinkFunc = slots.StartAction()
		slots.Refresh(availRec, onStart, onConfirm, onCancel)
		allocSinkFunc = slots.ConfirmAction()
		allocSinkFunc = slots.CancelAction()

		step := 0
		allocs := testing.AllocsPerRun(100, func() {
			step++
			if step%2 == 0 {
				slots.Refresh(availIdle, onStart, onConfirm, onCancel)
				allocSinkBool = slots.CanDispatch(ActionStart)
				allocSinkFunc = slots.StartAction()
			} else {
				slots.Refresh(availRec, onStart, onConfirm, onCancel)
				allocSinkBool = slots.CanDispatch(ActionConfirm) && slots.CanDispatch(ActionCancel)
				allocSinkFunc = slots.ConfirmAction()
				allocSinkFunc = slots.CancelAction()
			}
		})
		if allocs != 0 {
			t.Fatalf("warmed ActionSlots refresh/acquire allocs = %v, want 0", allocs)
		}
	})

	t.Run("InPlaceSignalPulseTransitionAndEqualizer", func(t *testing.T) {
		var s InPlaceState
		samples := []float32{0.31, 0.84, 0.62, 0.95, 0.48, 0.73}
		bounds := Rect{X: 20, Y: 20, W: 36, H: 36}
		glyphBounds := Rect{X: 28, Y: 28, W: 20, H: 20}
		med := MetricsFor(SizeMedium)
		_ = s.SyncPhase(PhaseRecording, InPlaceConfirm, t0, false, false)
		allocs := testing.AllocsPerRun(100, func() {
			sig := RecentInPlaceSamples(samples)
			plan := ResolveInPlaceAction(PhaseRecording, false, true, true)
			hint := ResolveInPlaceHint(PhaseRecording, true)
			snap := s.SyncPhase(PhaseRecording, plan.Action, t0.Add(450*time.Millisecond), false, false)
			tip := s.SyncTooltip(snap.PhaseChanged, true, true)
			allow := s.AllowClick(plan.Action, false)
			pf := SampleInPlacePulse(bounds, t0.Add(620*time.Millisecond), snap.RecordingAt, 1500*time.Millisecond, sig, false, true)
			tf := SampleInPlaceTransition(PhaseRecording, PhaseIdle, true, t0, t0.Add(95*time.Millisecond), 220*time.Millisecond, false, false)
			eq := SampleInPlaceEqualizer(glyphBounds, testInPlaceSpecs, sig, 0.8, false, false, t0.Add(620*time.Millisecond), snap.RecordingAt, med)
			mic := InPlaceMicRect(glyphBounds, 16, 0.6, false)

			allocSinkInt = int(hint)
			allocSinkBool = tip || allow
			allocSinkPulse = pf
			allocSinkTrans = tf
			allocSinkEq = eq
			allocSinkRect = mic
		})
		if allocs != 0 {
			t.Fatalf("in-place hot path allocs = %v, want 0", allocs)
		}
	})

	t.Run("DurationFormatting", func(t *testing.T) {
		durations := [4]time.Duration{
			125*time.Second + 350*time.Millisecond,
			3725 * time.Second,
			90061 * time.Second,
			153722867*time.Minute + 16*time.Second,
		}
		var buf [32]byte
		idx := 0
		appendAllocs := testing.AllocsPerRun(100, func() {
			d := durations[idx%len(durations)]
			idx++
			out := appendElapsed(buf[:0], d)
			if len(out) < 4 {
				t.Fatalf("unexpected short reading %q", out)
			}
			allocSinkInt = len(out)
		})
		if appendAllocs != 0 {
			t.Fatalf("appendElapsed varying non-trivial durations allocs = %v, want 0", appendAllocs)
		}

		var strip StripState
		var inPlace InPlaceState
		// Warm up caches on non-trivial duration (2:05).
		allocSinkString = strip.FormatElapsed(125 * time.Second)
		allocSinkString = inPlace.FormatElapsed(125 * time.Second)
		cacheAllocs := testing.AllocsPerRun(100, func() {
			gotStrip := strip.FormatElapsed(125*time.Second + 400*time.Millisecond)
			gotInPlace := inPlace.FormatElapsed(125*time.Second + 800*time.Millisecond)
			if gotStrip != "2:05" || gotInPlace != "2:05" {
				t.Fatalf("cached FormatElapsed = (%q, %q), want 2:05", gotStrip, gotInPlace)
			}
			allocSinkString = gotStrip
		})
		if cacheAllocs != 0 {
			t.Fatalf("steady-state cached FormatElapsed allocs = %v, want 0", cacheAllocs)
		}
	})
}
