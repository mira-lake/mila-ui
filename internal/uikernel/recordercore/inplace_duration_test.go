package recordercore

import (
	"math"
	"testing"
	"time"
)

var testInPlaceSpecs = [InPlaceEqBarCount]InPlaceEqSpec{
	{Peak: 0.62, StaticH: 0.44, Period: 880 * time.Millisecond, Phase: 0.42, Inner: false},
	{Peak: 1.00, StaticH: 0.94, Period: 660 * time.Millisecond, Phase: 0.14, Inner: true},
	{Peak: 0.78, StaticH: 0.66, Period: 980 * time.Millisecond, Phase: 0.67, Inner: true},
	{Peak: 0.90, StaticH: 0.82, Period: 760 * time.Millisecond, Phase: 0.29, Inner: false},
}

func TestElapsedFormattingAndCache(t *testing.T) {
	cases := []struct {
		d    time.Duration
		want string
	}{
		{math.MinInt64, "0:00"},
		{-time.Second, "0:00"},
		{0, "0:00"},
		{999 * time.Millisecond, "0:00"},
		{time.Second, "0:01"},
		{59 * time.Second, "0:59"},
		{60 * time.Second, "1:00"},
		{65 * time.Second, "1:05"},
		{3600 * time.Second, "60:00"},
		{math.MaxInt64, "153722867:16"},
	}
	var cache elapsedCache
	for _, tc := range cases {
		var buf [32]byte
		if got := string(appendElapsed(buf[:0], tc.d)); got != tc.want {
			t.Fatalf("appendElapsed(%v) = %q, want %q", tc.d, got, tc.want)
		}
		if got := cache.format(tc.d); got != tc.want {
			t.Fatalf("cache.format(%v) = %q, want %q", tc.d, got, tc.want)
		}
	}
	// Cache hit within same whole second.
	if got := cache.format(65*time.Second + 750*time.Millisecond); got != "1:05" {
		t.Fatalf("sub-second cache = %q, want 1:05", got)
	}
	cache.reset()
	if cache.valid || cache.text != "" {
		t.Fatalf("cache.reset retained state: %+v", cache)
	}
}

func TestInPlaceSamplesActionsAndHints(t *testing.T) {
	if sig := RecentInPlaceSamples(nil); sig.Supplied || sig.Energy != 0 {
		t.Fatalf("empty samples = %+v, want unsupplied", sig)
	}
	sig1 := RecentInPlaceSamples([]float32{0.8})
	if !sig1.Supplied || sig1.Bins != ([4]float32{0.8, 0.8, 0.8, 0.8}) || math.Abs(float64(sig1.Energy-0.8)) > 1e-6 {
		t.Fatalf("1-sample signal = %+v", sig1)
	}
	sigSan := RecentInPlaceSamples([]float32{0.1, float32(math.NaN()), -2, 0.5, 2.5})
	if !sigSan.Supplied || sigSan.Bins != ([4]float32{0, 0, 0.5, 1}) || math.Abs(float64(sigSan.Energy-0.375)) > 1e-6 {
		t.Fatalf("sanitized signal = %+v", sigSan)
	}

	if p := ResolveInPlaceAction(PhaseIdle, false, true, true); p.Action != InPlaceStart || p.NativeDisabled || !p.Interactive {
		t.Fatalf("Idle start plan = %+v", p)
	}
	if p := ResolveInPlaceAction(PhaseIdle, false, false, true); p.Action != InPlaceNoAction || !p.NativeDisabled || p.Interactive {
		t.Fatalf("Idle nil-start plan = %+v", p)
	}
	if p := ResolveInPlaceAction(PhaseRecording, false, true, true); p.Action != InPlaceConfirm || p.NativeDisabled || !p.Interactive {
		t.Fatalf("Recording confirm plan = %+v", p)
	}
	if p := ResolveInPlaceAction(PhaseProcessing, false, true, true); p.Action != InPlaceNoAction || p.NativeDisabled || p.Interactive {
		t.Fatalf("Processing plan = %+v", p)
	}
	if p := ResolveInPlaceAction(PhaseRecording, true, true, true); p.Action != InPlaceNoAction || !p.NativeDisabled || p.Interactive {
		t.Fatalf("Disabled plan = %+v", p)
	}

	if ResolveInPlaceHint(PhaseIdle, true) != InPlaceHintPlain ||
		ResolveInPlaceHint(PhaseRecording, true) != InPlaceHintRecordingWithCancel ||
		ResolveInPlaceHint(PhaseRecording, false) != InPlaceHintRecordingNoCancel ||
		ResolveInPlaceHint(PhaseProcessing, true) != InPlaceHintBusyWithCancel ||
		ResolveInPlaceHint(PhaseProcessing, false) != InPlaceHintPlain {
		t.Fatal("ResolveInPlaceHint mismatch")
	}
}

func TestInPlaceStateInputLifecycleAndTooltip(t *testing.T) {
	t0 := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	var s InPlaceState

	snap := s.SyncPhase(PhaseIdle, InPlaceStart, t0, false, false)
	if snap.PhaseChanged || snap.Transitioning {
		t.Fatalf("initial Idle snap = %+v", snap)
	}

	// Auto-repeat on Enter/Space is consumed; non-repeat clears rejectRelease.
	if !s.ObserveKeyDown(true, true, true) {
		t.Fatal("repeat activate key should be consumed")
	}
	if s.ObserveKeyDown(true, true, false) || s.ObserveKeyDown(false, true, true) {
		t.Fatal("non-repeat or modified key should not be consumed")
	}

	// Normal pointer press and release in same phase allows click.
	s.ObservePointer(false, true, false, false) // non-primary ignored
	s.ObservePointer(true, true, false, false)
	s.ObservePointer(true, false, true, false)
	if !s.AllowClick(InPlaceStart, false) {
		t.Fatal("same-phase click was rejected")
	}

	// Host phase change between press and release (intermediate frame) rejects release.
	s.ObservePointer(true, true, false, false)
	if s.AllowClick(InPlaceConfirm, true) {
		t.Fatal("intermediate frame cross-phase click allowed")
	}
	s.ObservePointer(true, false, true, false)
	if s.AllowClick(InPlaceConfirm, false) {
		t.Fatal("released cross-phase press was allowed")
	}

	// Phase transitions start crossfade when animated, skip when reduced/paused.
	snapRec := s.SyncPhase(PhaseRecording, InPlaceConfirm, t0.Add(time.Second), false, false)
	if !snapRec.PhaseChanged || !snapRec.Transitioning || snapRec.FromPhase != PhaseIdle || snapRec.RecordingAt != t0.Add(time.Second) {
		t.Fatalf("Recording transition = %+v", snapRec)
	}
	if got := s.FormatElapsed(42 * time.Second); got != "0:42" {
		t.Fatalf("FormatElapsed = %q, want 0:42", got)
	}

	// Pausing mid-transition snaps immediately.
	snapPaused := s.SyncPhase(PhaseRecording, InPlaceConfirm, t0.Add(1100*time.Millisecond), false, true)
	if snapPaused.Transitioning || snapPaused.FromPhase != PhaseRecording {
		t.Fatalf("paused Recording did not clear transition: %+v", snapPaused)
	}

	// Transitioning to Processing while reduced sets ProcessingAt without crossfade.
	snapProc := s.SyncPhase(PhaseProcessing, InPlaceNoAction, t0.Add(2*time.Second), true, false)
	if !snapProc.PhaseChanged || snapProc.Transitioning || snapProc.ProcessingAt != t0.Add(2*time.Second) {
		t.Fatalf("reduced Processing transition = %+v", snapProc)
	}

	// Returning to Idle clears elapsed cache.
	_ = s.SyncPhase(PhaseIdle, InPlaceStart, t0.Add(3*time.Second), false, false)
	if s.elapsed.valid || s.elapsed.text != "" {
		t.Fatalf("returning Idle retained elapsed cache: %+v", s.elapsed)
	}

	// Initial mount directly into Recording or Processing stamps respective origin.
	var sRec, sProc InPlaceState
	if got := sRec.SyncPhase(PhaseRecording, InPlaceConfirm, t0, false, false); got.RecordingAt != t0 {
		t.Fatalf("initial Recording mount origin = %v", got.RecordingAt)
	}
	if got := sProc.SyncPhase(PhaseProcessing, InPlaceNoAction, t0, false, false); got.ProcessingAt != t0 {
		t.Fatalf("initial Processing mount origin = %v", got.ProcessingAt)
	}

	// Tooltip suppression.
	if !s.SyncTooltip(false, true, true) || s.SyncTooltip(true, true, true) || !s.SyncTooltip(false, true, false) {
		t.Fatal("in-place tooltip suppression sequence failed")
	}
}

func TestInPlacePulseTransitionEqualizerAndMicRect(t *testing.T) {
	t0 := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	bounds := Rect{X: 10, Y: 10, W: 36, H: 36}

	// Degenerate / nonfinite bounds hide pulse ring.
	if pf := SampleInPlacePulse(Rect{X: float32(math.NaN()), W: 36, H: 36}, t0, t0, 1500*time.Millisecond, InPlaceSignal{}, false, false); pf.Visible {
		t.Fatalf("NaN pulse visible: %+v", pf)
	}
	if pf := SampleInPlacePulse(Rect{W: 2, H: 2}, t0, t0, 1500*time.Millisecond, InPlaceSignal{}, false, false); pf.Visible {
		t.Fatalf("2x2 pulse visible: %+v", pf)
	}

	// Animated vs paused vs strokeElevation + supplied energy.
	pf := SampleInPlacePulse(bounds, t0.Add(750*time.Millisecond), t0, 1500*time.Millisecond, InPlaceSignal{Energy: 1, Supplied: true}, false, true)
	if !pf.Visible || !pf.NeedsFrame || math.Abs(float64(pf.Alpha-0.32)) > 1e-4 {
		t.Fatalf("peak pulse with strokeElevation = %+v, want alpha ~0.32", pf)
	}
	pfPaused := SampleInPlacePulse(bounds, t0.Add(750*time.Millisecond), t0, 1500*time.Millisecond, InPlaceSignal{}, true, false)
	if !pfPaused.Visible || pfPaused.NeedsFrame || math.Abs(float64(pfPaused.Alpha-0.13)) > 1e-4 {
		t.Fatalf("paused pulse = %+v, want alpha ~0.13, NeedsFrame=false", pfPaused)
	}

	// Transition crossfade.
	if tf := SampleInPlaceTransition(PhaseRecording, PhaseIdle, false, t0, t0, 200*time.Millisecond, false, false); tf.NeedsFrame || !tf.HasTo || tf.ToAlpha != 1 {
		t.Fatalf("non-transitioning frame = %+v", tf)
	}
	if tf := SampleInPlaceTransition(PhaseRecording, PhaseIdle, true, t0, t0.Add(200*time.Millisecond), 200*time.Millisecond, false, false); tf.NeedsFrame || tf.ToAlpha != 1 {
		t.Fatalf("completed transition = %+v", tf)
	}
	tfMid := SampleInPlaceTransition(PhaseRecording, PhaseIdle, true, t0, t0.Add(100*time.Millisecond), 200*time.Millisecond, false, false)
	if !tfMid.NeedsFrame || !tfMid.HasFrom || !tfMid.HasTo || math.Abs(float64(tfMid.ToAlpha-0.875)) > 1e-5 {
		t.Fatalf("mid cubic ease-out transition = %+v, want ToAlpha=0.875", tfMid)
	}
	tfBack := SampleInPlaceTransition(PhaseRecording, PhaseIdle, true, t0, t0.Add(-50*time.Millisecond), 200*time.Millisecond, false, false)
	if !tfBack.NeedsFrame || !tfBack.HasFrom || tfBack.HasTo || tfBack.FromAlpha != 1 {
		t.Fatalf("non-monotonic transition = %+v, want FromAlpha=1 HasTo=false", tfBack)
	}

	// Equalizer: invalid bounds, simulated animated, reduced static, supplied silence, supplied loud, zero periods.
	m := MetricsFor(SizeMedium)
	if eq := SampleInPlaceEqualizer(Rect{W: 0, H: 20}, testInPlaceSpecs, InPlaceSignal{}, 1, false, false, t0, t0, m); eq.Valid {
		t.Fatal("zero-width equalizer reported Valid")
	}
	eqSim := SampleInPlaceEqualizer(Rect{X: 8, Y: 8, W: 20, H: 20}, testInPlaceSpecs, InPlaceSignal{}, 1, false, false, t0.Add(200*time.Millisecond), t0, m)
	if !eqSim.Valid || !eqSim.NeedsFrame || eqSim.Radius != m.EqBarWidth/2 {
		t.Fatalf("simulated equalizer = %+v", eqSim)
	}
	eqSilent := SampleInPlaceEqualizer(Rect{X: 8, Y: 8, W: 20, H: 20}, testInPlaceSpecs, RecentInPlaceSamples([]float32{0, 0, 0, 0}), 1, false, false, t0.Add(200*time.Millisecond), t0, m)
	if !eqSilent.Valid || eqSilent.NeedsFrame {
		t.Fatalf("supplied silence equalizer = %+v, want NeedsFrame=false", eqSilent)
	}
	for i, bar := range eqSilent.Bars {
		if bar.Rect.H != m.EqMinHeight {
			t.Fatalf("silent bar[%d].H = %v, want %v", i, bar.Rect.H, m.EqMinHeight)
		}
	}
	eqLoud := SampleInPlaceEqualizer(Rect{X: 8, Y: 8, W: 20, H: 20}, testInPlaceSpecs, RecentInPlaceSamples([]float32{0.9, 1, 0.8, 0.95}), 1, false, false, t0.Add(200*time.Millisecond), t0, m)
	if !eqLoud.Valid || !eqLoud.NeedsFrame {
		t.Fatalf("loud equalizer = %+v, want NeedsFrame=true", eqLoud)
	}
	eqLoudReduced := SampleInPlaceEqualizer(Rect{X: 8, Y: 8, W: 20, H: 20}, testInPlaceSpecs, RecentInPlaceSamples([]float32{0.9, 1, 0.8, 0.95}), 1, true, false, t0.Add(200*time.Millisecond), t0, m)
	if !eqLoudReduced.Valid || eqLoudReduced.NeedsFrame {
		t.Fatalf("reduced loud equalizer = %+v, want NeedsFrame=false", eqLoudReduced)
	}
	eqReducedSim := SampleInPlaceEqualizer(Rect{X: 8, Y: 8, W: 20, H: 20}, testInPlaceSpecs, InPlaceSignal{}, 1, true, false, t0.Add(200*time.Millisecond), t0, m)
	if !eqReducedSim.Valid || eqReducedSim.NeedsFrame {
		t.Fatalf("reduced simulated equalizer = %+v, want NeedsFrame=false", eqReducedSim)
	}
	zeroSpecs := [InPlaceEqBarCount]InPlaceEqSpec{{Peak: 1, StaticH: 0.5, Phase: math.NaN()}}
	if eqZero := SampleInPlaceEqualizer(Rect{X: math.MaxFloat32, Y: math.MaxFloat32, W: 20, H: 20}, zeroSpecs, InPlaceSignal{}, 1, false, false, t0, t0, m); !eqZero.Valid || eqZero.NeedsFrame {
		t.Fatalf("zero-period equalizer = %+v, want Valid=true NeedsFrame=false", eqZero)
	}

	// Mic icon rect scaling during crossfade vs reduced/opaque.
	rFull := InPlaceMicRect(Rect{X: 0, Y: 0, W: 20, H: 20}, 16, 1, false)
	rMid := InPlaceMicRect(Rect{X: 0, Y: 0, W: 20, H: 20}, 16, 0.5, false)
	rRed := InPlaceMicRect(Rect{X: 0, Y: 0, W: 20, H: 20}, 16, 0.5, true)
	if rFull.W != 16 || rRed.W != 16 || math.Abs(float64(rMid.W-16*0.92)) > 1e-4 {
		t.Fatalf("InPlaceMicRect widths: full=%v mid=%v reduced=%v", rFull.W, rMid.W, rRed.W)
	}
}
