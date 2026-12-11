package recordercore

import (
	"math"
	"testing"
	"time"
)

func TestMetricsWidthSpanLayoutAndAnchor(t *testing.T) {
	if NormalizePhase(Phase(99)) != PhaseIdle {
		t.Fatal("out-of-range phase did not normalize to PhaseIdle")
	}
	if IsSliding(ExpansionCentered) || IsSliding(ExpansionInPlace) {
		t.Fatal("Centered/InPlace reported as sliding")
	}
	if !IsSliding(ExpansionSlideLeft) || !IsSliding(ExpansionSlideRight) || !IsSliding(ExpansionSlideAuto) {
		t.Fatal("SlideLeft/SlideRight/SlideAuto not reported as sliding")
	}

	for _, tc := range []struct {
		size Size
		slot float32
		minW float32
		eqW  float32
	}{
		{SizeDefault, 40, 160, 3},
		{SizeMedium, 36, 144, 3},
		{SizeSmall, 28, 128, 2},
		{Size(99), 40, 160, 3},
	} {
		m := MetricsFor(tc.size)
		if m.Slot != tc.slot || m.MinWidth != tc.minW || m.EqBarWidth != tc.eqW {
			t.Fatalf("MetricsFor(%v) = %+v, want slot=%v minW=%v eqW=%v", tc.size, m, tc.slot, tc.minW, tc.eqW)
		}
		if arc := ProcessingArcPoints(tc.size); len(arc) != 25 {
			t.Fatalf("ProcessingArcPoints(%v) len = %d, want 25", tc.size, len(arc))
		}
	}

	m := MetricsFor(SizeDefault)
	if got := NormalizeWidth(float32(math.NaN()), m); got != 320 {
		t.Fatalf("NaN width = %v, want 320", got)
	}
	if got := NormalizeWidth(-5, m); got != 320 {
		t.Fatalf("negative width = %v, want 320", got)
	}
	if got := NormalizeWidth(80, m); got != m.MinWidth {
		t.Fatalf("narrow width = %v, want %v", got, m.MinWidth)
	}
	if got := NormalizeWidth(420, m); got != 420 {
		t.Fatalf("valid width = %v, want 420", got)
	}

	if got := StripSpan(40, 320, 0.5); got != 180 {
		t.Fatalf("StripSpan(40, 320, 0.5) = %v, want 180", got)
	}
	if got := StripSpan(math.MaxFloat32, math.MaxFloat32, 0.5); !isFinite(got) {
		t.Fatalf("StripSpan overflow = %v, want finite", got)
	}

	// Threshold visibility rules.
	lay := ResolveStripLayout(true, PhaseRecording, 150, 1, m)
	if !lay.ShowStrip || !lay.ShowSignal || lay.ShowTime || lay.StripOpacity != 1 || lay.QuietReveal != 1 {
		t.Fatalf("narrow recording layout = %+v", lay)
	}
	procNarrow := ResolveStripLayout(true, PhaseProcessing, 150, 1, m)
	if procNarrow.ShowSignal {
		t.Fatal("processing signal should hide below HideTimeWidth")
	}
	if !CrossedStripThresholds(159, 160, m) || !CrossedStripThresholds(103, 104, m) {
		t.Fatal("CrossedStripThresholds missed threshold crossing")
	}
	if CrossedStripThresholds(float32(math.NaN()), 200, m) || CrossedStripThresholds(200, float32(math.Inf(1)), m) {
		t.Fatal("nonfinite CrossedStripThresholds returned true")
	}

	// Anchor visuals and centered square.
	af0 := ResolveAnchorFrame(0, m)
	if af0.Activation != 0 || af0.MicAlpha != 1 || af0.FinishAlpha != 0 || af0.UseInverseMicInk || af0.Diameter != m.Inner {
		t.Fatalf("idle anchor frame = %+v", af0)
	}
	af1 := ResolveAnchorFrame(1, m)
	if af1.Activation != 1 || af1.MicAlpha != 0 || af1.FinishAlpha != 1 || !af1.UseInverseMicInk || af1.Diameter != m.ActiveDiameter {
		t.Fatalf("active anchor frame = %+v", af1)
	}
	if sq := CenteredSquare(Rect{X: 10, Y: 20, W: 38, H: 38}, 32); sq != (Rect{X: 13, Y: 23, W: 32, H: 32}) {
		t.Fatalf("CenteredSquare = %+v", sq)
	}
	if sq := CenteredSquare(Rect{X: float32(math.NaN()), W: 38, H: 38}, 32); sq != (Rect{}) {
		t.Fatalf("NaN CenteredSquare = %+v, want zero", sq)
	}
	if sq := CenteredSquare(Rect{X: math.MaxFloat32, Y: -math.MaxFloat32, W: math.MaxFloat32, H: math.MaxFloat32}, 10); !sq.allFinite() {
		t.Fatalf("extreme CenteredSquare = %+v, want finite", sq)
	}

	// Processing ring angle.
	t0 := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	if a := ProcessingRingAngle(t0.Add(250*time.Millisecond), t0, time.Second, false, false); math.Abs(float64(a-90)) > 1e-4 {
		t.Fatalf("quarter-period angle = %v, want 90", a)
	}
	if a := ProcessingRingAngle(t0.Add(-time.Second), t0, time.Second, false, false); a != 0 {
		t.Fatalf("non-monotonic clock angle = %v, want 0", a)
	}
	if a := ProcessingRingAngle(t0.Add(250*time.Millisecond), t0, time.Second, true, false); a != 0 {
		t.Fatalf("reduced angle = %v, want 0", a)
	}
	if a := ProcessingRingAngle(t0.Add(250*time.Millisecond), t0, 0, false, false); a != 0 {
		t.Fatalf("zero-period angle = %v, want 0", a)
	}
}

func TestResolveSlidePlacementAndTwoActionReversal(t *testing.T) {
	m := MetricsFor(SizeDefault)
	var s StripState

	// Unmeasured active mount hides itself and requests one-shot measure.
	res := s.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth: 400,
		Expansion:   ExpansionSlideLeft,
		Phase:       PhaseRecording,
		Width:       320,
		Amount:      1,
		Metrics:     m,
	})
	if !res.NeedsMeasure || !res.HideUnmeasured || res.Right || res.Extent != 320 {
		t.Fatalf("unmeasured active placement = %+v", res)
	}
	// Repeat with identical dimensions clears NeedsMeasure.
	res2 := s.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth: 400,
		Expansion:   ExpansionSlideLeft,
		Phase:       PhaseIdle,
		Width:       320,
		Amount:      0,
		Metrics:     m,
	})
	if res2.NeedsMeasure || res2.HideUnmeasured {
		t.Fatalf("settled unmeasured idle placement = %+v", res2)
	}

	// SlideLeft near left edge (< MinTwoActions=80) must reverse rightward.
	res = s.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth:  400,
		AnchorBounds: Rect{X: 10, Y: 20, W: 40, H: 40},
		Expansion:    ExpansionSlideLeft,
		Phase:        PhaseRecording,
		Width:        320,
		Amount:       1,
		Metrics:      m,
	})
	if !res.Right || res.Extent != 320 {
		t.Fatalf("SlideLeft near left edge did not reverse right: %+v", res)
	}

	// SlideRight near right edge (< MinTwoActions=80) must reverse leftward.
	res = s.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth:  400,
		AnchorBounds: Rect{X: 350, Y: 20, W: 40, H: 40},
		Expansion:    ExpansionSlideRight,
		Phase:        PhaseRecording,
		Width:        320,
		Amount:       1,
		Metrics:      m,
	})
	if res.Right || res.Extent != 320 {
		t.Fatalf("SlideRight near right edge did not reverse left: %+v", res)
	}

	// SlideAuto locks direction while open and reconsiders once returned Idle.
	var auto StripState
	r1 := auto.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth:  760,
		AnchorBounds: Rect{X: 10, Y: 20, W: 40, H: 40},
		Expansion:    ExpansionSlideAuto,
		Phase:        PhaseRecording,
		Width:        320,
		Amount:       1,
		Metrics:      m,
	})
	auto.CommitPhase(PhaseRecording)
	if !r1.Right {
		t.Fatalf("SlideAuto at left edge should open right: %+v", r1)
	}
	// Move anchor to center while still active: direction stays locked right.
	r2 := auto.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth:  760,
		AnchorBounds: Rect{X: 360, Y: 20, W: 40, H: 40},
		Expansion:    ExpansionSlideAuto,
		Phase:        PhaseRecording,
		Width:        320,
		Amount:       1,
		Metrics:      m,
	})
	if !r2.Right {
		t.Fatalf("SlideAuto flipped while active and still fitting: %+v", r2)
	}
	// Return to Idle and close fully: next open reconsiders leftward preference.
	auto.CommitPhase(PhaseIdle)
	r3 := auto.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth:  760,
		AnchorBounds: Rect{X: 360, Y: 20, W: 40, H: 40},
		Expansion:    ExpansionSlideAuto,
		Phase:        PhaseRecording,
		Width:        320,
		Amount:       0,
		Metrics:      m,
	})
	if r3.Right {
		t.Fatalf("SlideAuto did not reconsider leftward preference after closing: %+v", r3)
	}

	// Nonfinite SlideBounds normalize cleanly without triggering endless remeasures.
	_ = auto.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth:  400,
		SlideBounds:  Rect{X: float32(math.NaN()), W: 200},
		AnchorBounds: Rect{X: 200, W: 40, H: 40},
		Expansion:    ExpansionSlideAuto,
		Phase:        PhaseIdle,
		Width:        320,
		Metrics:      m,
	})
	rNaN2 := auto.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth:  400,
		SlideBounds:  Rect{X: float32(math.NaN()), W: 200},
		AnchorBounds: Rect{X: 200, W: 40, H: 40},
		Expansion:    ExpansionSlideAuto,
		Phase:        PhaseIdle,
		Width:        320,
		Metrics:      m,
	})
	if rNaN2.NeedsMeasure {
		t.Fatal("repeated NaN SlideBounds kept requesting remeasure")
	}

	// Extreme finite SlideBounds and anchor X saturate cleanly.
	rExt := auto.ResolveSlidePlacement(SlidePlacementInput{
		WindowWidth:  math.MaxFloat32,
		SlideBounds:  Rect{X: math.MaxFloat32 / 2, W: math.MaxFloat32},
		AnchorBounds: Rect{X: -math.MaxFloat32, W: 40, H: 40},
		Expansion:    ExpansionSlideLeft,
		Phase:        PhaseRecording,
		Width:        320,
		Metrics:      m,
	})
	if !isFinite(rExt.Extent) || rExt.Extent <= 0 {
		t.Fatalf("extreme slide placement produced invalid extent: %+v", rExt)
	}
}

func TestStripStateActionsFocusAndExitCleanup(t *testing.T) {
	t0 := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	var s StripState

	if s.CommittedDisabled() || !s.SetCommittedDisabled(true) || s.SetCommittedDisabled(true) || !s.CommittedDisabled() {
		t.Fatal("CommittedDisabled change tracking failed")
	}
	s.SetCommittedDisabled(false)

	// Action availability & ActionSlots latest-build refresh/dispatch rules.
	if canDispatch(ActionAvailability{Phase: PhaseIdle, Unavailable: true, HasStart: true}, ActionStart) {
		t.Fatal("unavailable allowed ActionStart")
	}
	if !canDispatch(ActionAvailability{Phase: PhaseIdle, HasStart: true}, ActionStart) ||
		canDispatch(ActionAvailability{Phase: PhaseIdle, HasConfirm: true}, ActionConfirm) ||
		canDispatch(ActionAvailability{Phase: PhaseIdle, HasCancel: true}, ActionCancel) ||
		!canDispatch(ActionAvailability{Phase: PhaseRecording, HasConfirm: true}, ActionConfirm) ||
		!canDispatch(ActionAvailability{Phase: PhaseRecording, HasCancel: true}, ActionCancel) ||
		canDispatch(ActionAvailability{Phase: PhaseProcessing, HasConfirm: true}, ActionConfirm) ||
		!canDispatch(ActionAvailability{Phase: PhaseProcessing, HasCancel: true}, ActionCancel) ||
		canDispatch(ActionAvailability{Phase: PhaseRecording, HasStart: true}, ActionNone) {
		t.Fatal("canDispatch violated phase/action matrix")
	}
	var slots ActionSlots
	starts, confirms, cancels := 0, 0, 0
	slots.Refresh(ActionAvailability{Phase: PhaseIdle, HasStart: true, HasConfirm: true, HasCancel: true},
		func() { starts++ }, func() { confirms++ }, func() { cancels++ })
	if !slots.CanDispatch(ActionStart) || slots.CanDispatch(ActionConfirm) || slots.CanDispatch(ActionCancel) {
		t.Fatal("ActionSlots Idle eligibility mismatch")
	}
	if slots.onConfirm != nil || slots.onCancel != nil {
		t.Fatal("ActionSlots retained ineligible handlers on Idle refresh")
	}
	startFn := slots.StartAction()
	startFn()
	if starts != 1 {
		t.Fatalf("StartAction calls = %d, want 1", starts)
	}
	// Refreshing to Recording swaps/enables Confirm and Cancel and clears Start.
	slots.Refresh(ActionAvailability{Phase: PhaseRecording, HasStart: true, HasConfirm: true, HasCancel: true},
		func() { starts++ }, func() { confirms++ }, func() { cancels++ })
	startFn() // retired start closure must now no-op
	if starts != 1 || slots.onStart != nil {
		t.Fatalf("retired StartAction fired or retained handler: starts=%d", starts)
	}
	slots.ConfirmAction()()
	slots.CancelAction()()
	if confirms != 1 || cancels != 1 {
		t.Fatalf("Confirm/Cancel calls = (%d, %d), want (1, 1)", confirms, cancels)
	}
	if !HasAnchorAction(PhaseIdle, true, false) || !HasAnchorAction(PhaseRecording, false, true) || HasAnchorAction(PhaseProcessing, true, true) {
		t.Fatal("HasAnchorAction mismatch")
	}

	// Focus handoff matrix.
	if got := ResolveStripFocus(false, PhaseIdle, PhaseRecording, true, true, true); got != FocusNone {
		t.Fatalf("moveFocus=false gave %v", got)
	}
	if got := ResolveStripFocus(true, PhaseIdle, PhaseRecording, true, true, true); got != FocusCancel {
		t.Fatalf("Idle->Recording with cancel gave %v, want FocusCancel", got)
	}
	if got := ResolveStripFocus(true, PhaseIdle, PhaseRecording, false, false, true); got != FocusAnchor {
		t.Fatalf("Idle->Recording without cancel gave %v, want FocusAnchor", got)
	}
	if got := ResolveStripFocus(true, PhaseRecording, PhaseProcessing, true, true, false); got != FocusCancel {
		t.Fatalf("Recording->Processing gave %v, want FocusCancel", got)
	}
	if got := ResolveStripFocus(true, PhaseProcessing, PhaseIdle, true, false, true); got != FocusAnchor {
		t.Fatalf("Processing->Idle gave %v, want FocusAnchor", got)
	}
	if got := ResolveStripFocus(true, PhaseProcessing, PhaseRecording, true, true, true); got != FocusNone {
		t.Fatalf("Processing->Recording gave %v, want FocusNone", got)
	}

	// Exit snapshot preserved while closing and cleared once settled closed.
	f1 := s.BeginFrame(PhaseRecording, t0, false, false, false)
	if !f1.Active || !f1.PhaseChanged || !f1.ResetWaveform || f1.TargetAmount != 1 {
		t.Fatalf("Recording BeginFrame = %+v", f1)
	}
	rawSamples := []float32{0.3, 0.8, 0.5}
	vp, ve, vs, show := s.ResolveContent(PhaseRecording, 15*time.Second, rawSamples, 1)
	if vp != PhaseRecording || ve != 15*time.Second || len(vs) != 3 || !show {
		t.Fatalf("active ResolveContent = (%v, %v, len=%d, %v)", vp, ve, len(vs), show)
	}
	if got := s.FormatElapsed(15 * time.Second); got != "0:15" {
		t.Fatalf("FormatElapsed = %q, want 0:15", got)
	}
	s.CommitPhase(PhaseRecording)

	// Transition to Processing stamps processingAt.
	f2 := s.BeginFrame(PhaseProcessing, t0.Add(2*time.Second), false, false, false)
	if f2.ProcessingAt != t0.Add(2*time.Second) {
		t.Fatalf("ProcessingAt = %v, want t0+2s", f2.ProcessingAt)
	}
	s.CommitPhase(PhaseProcessing)

	// Closing with amount=0.5 retains exit snapshot.
	vp, ve, vs, show = s.ResolveContent(PhaseIdle, 0, nil, 0.5)
	if vp != PhaseRecording || ve != 15*time.Second || len(vs) != 3 || !show {
		t.Fatalf("closing ResolveContent = (%v, %v, len=%d, %v)", vp, ve, len(vs), show)
	}

	// Settled closed (amount=0) clears retained samples and elapsed cache.
	_, _, _, show = s.ResolveContent(PhaseIdle, 0, nil, 0)
	if show || s.exitCount != 0 || s.elapsed.valid || s.elapsed.text != "" {
		t.Fatalf("settled close retained state: show=%v exitCount=%d elapsed=%+v", show, s.exitCount, s.elapsed)
	}

	// Anchor tooltip suppression across phase change under stationary pointer.
	if !s.SyncAnchorTooltip(false, true, true) {
		t.Fatal("initial hover should show tooltip")
	}
	if s.SyncAnchorTooltip(true, false, false) {
		t.Fatal("phase change under stationary pointer should suppress tooltip")
	}
	// Newly keyed target with hasBounds=false must not clear suppression.
	if s.SyncAnchorTooltip(false, false, false) {
		t.Fatal("unmeasured build cleared tooltip suppression prematurely")
	}
	// Pointer leaves measured bounds -> restores tooltip.
	if !s.SyncAnchorTooltip(false, true, false) {
		t.Fatal("pointer leaving measured bounds did not restore tooltip")
	}
}
