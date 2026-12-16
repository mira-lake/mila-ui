package slidercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

func TestScaleSnapStepAndFocusRingBoundaries(t *testing.T) {
	// Fraction invalid / inverted / extreme bounds.
	if got := slidercore.Fraction(5, 10, 10); got != 0 {
		t.Fatalf("Fraction equal bounds = %v, want 0", got)
	}
	if got := slidercore.Fraction(5, 10, 0); got != 0 {
		t.Fatalf("Fraction inverted bounds = %v, want 0", got)
	}
	if got := slidercore.Fraction(5, math.Inf(-1), 10); got != 0 {
		t.Fatalf("Fraction -Inf min = %v, want 0", got)
	}
	if got := slidercore.Fraction(0, 0, 10); got != 0 {
		t.Fatalf("Fraction at min = %v, want 0", got)
	}
	if got := slidercore.Fraction(10, 0, 10); got != 1 {
		t.Fatalf("Fraction at max = %v, want 1", got)
	}

	// ThumbCenterX overflow falls back to finite x.
	if got := slidercore.ThumbCenterX(math.MaxFloat32, math.MaxFloat32, 0, 1); got != math.MaxFloat32 {
		t.Fatalf("ThumbCenterX overflow = %v, want MaxFloat32", got)
	}

	// TickCount exact boundary at PrecisionMaxTicks (61 ticks -> 60 intervals) vs 62 ticks (0).
	if got := slidercore.TickCount(0, 60, 1); got != slidercore.PrecisionMaxTicks {
		t.Fatalf("TickCount 60 intervals = %d, want %d", got, slidercore.PrecisionMaxTicks)
	}
	if got := slidercore.TickCount(0, 61, 1); got != 0 {
		t.Fatalf("TickCount 61 intervals = %d, want 0", got)
	}
	if got := slidercore.TickCount(10, 0, 1); got != 0 {
		t.Fatalf("TickCount inverted = %d, want 0", got)
	}
	if got := slidercore.TickCount(0, 10, 1e-308); got != 0 {
		t.Fatalf("TickCount tiny step = %d, want 0", got)
	}

	// SnapValue: step=0, negative step, NaN step, step > span, huge span overflow, -0 normalization.
	if got := slidercore.SnapValue(math.Copysign(0, -1), -10, 10, 0); got != 0 || math.Signbit(got) {
		t.Fatalf("SnapValue(-0, step=0) = %v (signbit=%t)", got, math.Signbit(got))
	}
	if got := slidercore.SnapValue(5.5, 0, 10, -2); got != 5.5 {
		t.Fatalf("SnapValue neg step = %v, want 5.5", got)
	}
	if got := slidercore.SnapValue(9.5, 0, 10, 20); got != 0 {
		t.Fatalf("SnapValue step>span near max = %v, want 0", got)
	}
	if got := slidercore.SnapValue(1e308, -1e308, 1e308, 1); got != 1e308 {
		t.Fatalf("SnapValue delta overflow = %v, want 1e308", got)
	}
	if got := slidercore.SnapValue(1, 0, 1e308, 1e-308); !slidercore.IsFinite64(got) {
		t.Fatalf("SnapValue q overflow non-finite: %v", got)
	}

	// StepSizes: inverted bounds, negative step, tiny step where pageStep/step overflows.
	ks, ps := slidercore.StepSizes(100, 0, -5)
	if ks != 1 || ps != 10 {
		t.Fatalf("StepSizes inverted neg step = (%v, %v), want (1, 10)", ks, ps)
	}
	ks, ps = slidercore.StepSizes(0, 1e308, 1e-308)
	if ks != 1e-308 || ps != 1e-308 {
		t.Fatalf("StepSizes tiny step overflow = (%v, %v)", ks, ps)
	}

	// ComputeMarkPlacement negative / NaN labelWidth clamps to 0.
	mp := slidercore.ComputeMarkPlacement(50, 0, 100, -10)
	if mp.MarginStart != 0 || mp.Align != slidercore.AlignCenter {
		t.Fatalf("ComputeMarkPlacement neg width = %+v", mp)
	}
	mpNaN := slidercore.ComputeMarkPlacement(100, 0, 100, float32(math.NaN()))
	if mpNaN.MarginStart != 0 || mpNaN.Align != slidercore.AlignEnd {
		t.Fatalf("ComputeMarkPlacement NaN width = %+v", mpNaN)
	}

	// ParseNumber out-of-range and step overflow.
	if _, ok := slidercore.ParseNumber("-1", 0, 100, 0); ok {
		t.Fatal("ParseNumber below min should fail")
	}
	if _, ok := slidercore.ParseNumber("101", 0, 100, 0); ok {
		t.Fatal("ParseNumber above max should fail")
	}
	if _, ok := slidercore.ParseNumber("1e308", 0, 1e308, 1e-308); ok {
		t.Fatal("ParseNumber overflowing step count should fail")
	}
	if _, ok := slidercore.ParseNumber("50", math.NaN(), 100, 0); ok {
		t.Fatal("ParseNumber NaN min should fail")
	}

	// FloatDecimals / FloatSignificantDigits on non-finite and scientific magnitudes.
	if slidercore.FloatDecimals(math.NaN()) != 0 || slidercore.FloatDecimals(1e6) != 0 || slidercore.FloatDecimals(1e-5) != 5 {
		t.Fatal("FloatDecimals extreme mismatch")
	}
	if slidercore.FloatSignificantDigits(math.Inf(1)) != 1 || slidercore.FloatSignificantDigits(1.2345e-9) != 5 {
		t.Fatal("FloatSignificantDigits extreme mismatch")
	}

	// FocusRingGeometry invalid widths, offsets, empty ring, and NaN radius.
	if _, _, _, ok := slidercore.FocusRingGeometry(slidercore.Rect{W: 20, H: 20}, 4, 2, 0, 0); ok {
		t.Fatal("FocusRingGeometry zero width+fallback should fail")
	}
	if _, _, _, ok := slidercore.FocusRingGeometry(slidercore.Rect{W: 20, H: 20}, 4, float32(math.NaN()), 2, 2); ok {
		t.Fatal("FocusRingGeometry NaN offset should fail")
	}
	if _, _, _, ok := slidercore.FocusRingGeometry(slidercore.Rect{W: -20, H: 20}, 4, 1, 2, 2); ok {
		t.Fatal("FocusRingGeometry empty expanded ring should fail")
	}
	ring, rad, w, ok := slidercore.FocusRingGeometry(slidercore.Rect{X: 10, Y: 10, W: 20, H: 20}, float32(math.NaN()), 2, 3, 1)
	if !ok || w != 3 || rad != 5 || ring.W != 30 {
		t.Fatalf("FocusRingGeometry NaN radius = (%+v, %v, %v, %v)", ring, rad, w, ok)
	}
}

func TestPrecisionTrackTicksAndThumbBoundaries(t *testing.T) {
	// Zero fill and reversed (RTL) fill endpoints.
	noFill := slidercore.ComputePrecisionTrack(slidercore.Rect{X: 0, Y: 0, W: 200, H: 24}, 10, 12, 50, 50)
	if !noFill.Valid || noFill.HasFill {
		t.Fatalf("equal fill bounds should have HasFill=false: %+v", noFill)
	}
	rtlFill := slidercore.ComputePrecisionTrack(slidercore.Rect{X: 0, Y: 0, W: 200, H: 24}, 10, 12, 198, 120)
	if !rtlFill.Valid || !rtlFill.HasFill || rtlFill.FillLeft != 120 || rtlFill.FillRight != 198 {
		t.Fatalf("reversed RTL fill = %+v", rtlFill)
	}
	// Non-finite inputs rejected.
	if bad := slidercore.ComputePrecisionTrack(slidercore.Rect{X: 0, Y: 0, W: 200, H: 24}, float32(math.NaN()), 12, 0, 100); bad.Valid {
		t.Fatalf("NaN inset should yield invalid track: %+v", bad)
	}
	// AppendPrecisionTicks ignores invalid geometry or ticks <= 1.
	var buf [8]slidercore.PrecisionTick
	if ticks := slidercore.AppendPrecisionTicks(buf[:0], slidercore.PrecisionTrackGeometry{}, 5); len(ticks) != 0 {
		t.Fatalf("invalid geom ticks = %d, want 0", len(ticks))
	}
	if ticks := slidercore.AppendPrecisionTicks(buf[:0], noFill, 1); len(ticks) != 0 {
		t.Fatalf("ticks<=1 returned %d, want 0", len(ticks))
	}

	// ComputePrecisionThumb unfocused vs focused with explicit focusWidth.
	unfocused := slidercore.ComputePrecisionThumb(50, 12, 0, 0, 2, 2, 3, false, false, true)
	if unfocused.HasHalo || unfocused.OuterR != slidercore.PrecisionThumbRestR || unfocused.InnerR != slidercore.PrecisionThumbInnerR {
		t.Fatalf("unfocused thumb = %+v", unfocused)
	}
	focused := slidercore.ComputePrecisionThumb(50, 12, 1, 0, 1.5, 2, 2.5, false, true, true)
	if !focused.HasHalo || focused.OuterR != slidercore.PrecisionThumbHoverR || focused.HaloRadius <= focused.OuterR {
		t.Fatalf("focused hover thumb = %+v", focused)
	}
}

func TestRangeCrossingZeroStepAndExtremeBounds(t *testing.T) {
	// RangeRawFraction non-finite and narrow width fallback.
	if got := slidercore.RangeRawFraction(float32(math.NaN()), 200, 10, false); got != 0 {
		t.Fatalf("RangeRawFraction NaN = %v, want 0", got)
	}
	if got := slidercore.RangeRawFraction(15, 10, 10, false); got != 5 {
		t.Fatalf("RangeRawFraction narrow spanW=1 = %v, want 5", got)
	}
	if got := slidercore.RangeRawFraction(10, 110, 10, true); got != 1 {
		t.Fatalf("RangeRawFraction RTL at start = %v, want 1", got)
	}

	// RangeSelectThumb NaN, below low, closer to high.
	if got := slidercore.RangeSelectThumb(math.NaN(), 20, 80); got != 0 {
		t.Fatalf("RangeSelectThumb NaN = %d, want 0", got)
	}
	if got := slidercore.RangeSelectThumb(10, 20, 80); got != 0 {
		t.Fatalf("RangeSelectThumb < low = %d, want 0", got)
	}
	if got := slidercore.RangeSelectThumb(70, 20, 80); got != 1 {
		t.Fatalf("RangeSelectThumb closer to high = %d, want 1", got)
	}

	// RangeEndpointStep: non-finite, inverted bounds/interval, snapped clamped inside [from, until].
	if v, ch := slidercore.RangeEndpointStep(20, math.NaN(), 0, 100, 0, 100, 5); ch || v != 20 {
		t.Fatalf("RangeEndpointStep NaN target = (%v, %t)", v, ch)
	}
	if v, ch := slidercore.RangeEndpointStep(20, 34, 35, 10, 100, 0, 10); !ch || v != 30 {
		t.Fatalf("RangeEndpointStep inverted bounds = (%v, %t), want (30, true)", v, ch)
	}
	// When snapped grid point lies outside [from, until], endpoint clamps back into [from, until].
	if v, ch := slidercore.RangeEndpointStep(20, 34, 20, 34, 0, 100, 10); !ch || v != 30 {
		t.Fatalf("RangeEndpointStep grid inside [20,34] = (%v, %t)", v, ch)
	}
	if v, ch := slidercore.RangeEndpointStep(22, 36, 22, 36, 0, 100, 10); !ch || v != 36 {
		t.Fatalf("RangeEndpointStep snapped>until clamp = (%v, %t), want (36, true)", v, ch)
	}
	if v, ch := slidercore.RangeEndpointStep(30, 23, 23, 40, 0, 100, 10); !ch || v != 23 {
		t.Fatalf("RangeEndpointStep snapped<from clamp = (%v, %t), want (23, true)", v, ch)
	}

	// RangeApplyKey: continuous zero step, non-finite bounds, inverted bounds, unknown key.
	lo, hi, ch := slidercore.RangeApplyKey(20, 80, 0, 100, 0, 0, slidercore.KeyStepForward)
	if !ch || lo != 21 || hi != 80 {
		t.Fatalf("RangeApplyKey zero step = (%v, %v, %t)", lo, hi, ch)
	}
	lo, hi, ch = slidercore.RangeApplyKey(20, 80, math.NaN(), 100, 5, 0, slidercore.KeyStepForward)
	if ch || lo != 0 || hi != 0 {
		t.Fatalf("RangeApplyKey NaN bounds = (%v, %v, %t)", lo, hi, ch)
	}
	lo, hi, ch = slidercore.RangeApplyKey(20, 80, 100, 0, 5, 1, slidercore.KeyStepBack)
	if !ch || hi != 75 {
		t.Fatalf("RangeApplyKey inverted bounds = (%v, %v, %t)", lo, hi, ch)
	}
	if _, _, ch := slidercore.RangeApplyKey(20, 80, 0, 100, 5, 0, slidercore.KeyAction(99)); ch {
		t.Fatal("RangeApplyKey unknown action should not change")
	}

	// RangeDrag: non-crossing dual-thumb drag, track click (hit=-1), Knob() active state, huge span overlap.
	var drag slidercore.RangeDrag
	res := drag.Update(slidercore.RangeDragInput{
		Hit: 0, LocalX: 190, Width: 220, Inset: 10, Low: 20, High: 50, MinVal: 0, MaxVal: 100, Step: 5,
	})
	if !res.Changed || res.Low != 50 || res.High != 50 || drag.Knob() != 0 {
		t.Fatalf("low thumb dragged past high should stop at high: %+v knob=%d", res, drag.Knob())
	}
	drag.Reset()
	resTrack := drag.Update(slidercore.RangeDragInput{
		Hit: -1, LocalX: 170, Width: 220, Inset: 10, Low: 20, High: 60, MinVal: 0, MaxVal: 100, Step: 5,
	})
	if !resTrack.Changed || resTrack.ActiveKnob != 1 || drag.Knob() != 1 || resTrack.High != 80 {
		t.Fatalf("track click near high = %+v knob=%d", resTrack, drag.Knob())
	}
	// Huge span [-1e308, 1e308] overlap grab and non-finite bounds guard.
	drag.Reset()
	_ = drag.Update(slidercore.RangeDragInput{
		Hit: 0, LocalX: 110, DragDX: float32(math.NaN()), Width: 220, Inset: 10,
		Low: 0, High: 0, MinVal: -1e308, MaxVal: 1e308, Step: 0,
	})
	resHuge := drag.Update(slidercore.RangeDragInput{
		Hit: 0, LocalX: 160, DragDX: 50, Width: 220, Inset: 10,
		Low: 0, High: 0, MinVal: -1e308, MaxVal: 1e308, Step: 0,
	})
	if !slidercore.IsFinite64(resHuge.Low) || !slidercore.IsFinite64(resHuge.High) || resHuge.Low > resHuge.High {
		t.Fatalf("huge overlap drag invalid: %+v", resHuge)
	}
	drag.Reset()
	resInv := drag.Update(slidercore.RangeDragInput{
		Hit: 0, LocalX: 50, Width: 220, Inset: 10, Low: 10, High: 20, MinVal: math.NaN(), MaxVal: 100,
	})
	if resInv.Applied || resInv.Changed {
		t.Fatalf("invalid bounds drag should be no-op: %+v", resInv)
	}
}

func TestBubbleTiltGapsNegativeClockAndOutlineClamping(t *testing.T) {
	var bt slidercore.BubbleTracker
	t0 := time.Unix(8000, 0)

	// Start drag, build velocity, then jump across > BubbleMaxGapSec resets velX to 0.
	_, _ = bt.SampleTiltTarget(t0, true, false, 0, 100)
	tilt, _ := bt.SampleTiltTarget(t0.Add(16*time.Millisecond), true, false, 0, 180)
	if tilt == 0 {
		t.Fatal("expected nonzero tilt during fast drag")
	}
	tiltGap, schedGap := bt.SampleTiltTarget(t0.Add(500*time.Millisecond), true, false, 0, 220)
	if tiltGap != 0 || schedGap != slidercore.BubbleScheduleNone {
		t.Fatalf("large gap move = (%v, %v), want (0, None)", tiltGap, schedGap)
	}

	// Negative clock jump while idle resets velocity immediately.
	_, _ = bt.SampleTiltTarget(t0.Add(516*time.Millisecond), true, false, 0, 300)
	tiltBack, schedBack := bt.SampleTiltTarget(t0.Add(400*time.Millisecond), true, false, 0, 300)
	if tiltBack != 0 || schedBack != slidercore.BubbleScheduleNone {
		t.Fatalf("negative idle jump = (%v, %v), want (0, None)", tiltBack, schedBack)
	}

	// Switching thumb index resets velocity.
	_, _ = bt.SampleTiltTarget(t0.Add(532*time.Millisecond), true, false, 0, 380)
	tiltSwitch, _ := bt.SampleTiltTarget(t0.Add(548*time.Millisecond), true, false, 1, 420)
	if tiltSwitch != 0 {
		t.Fatalf("thumb switch should reset velocity, got tilt=%v", tiltSwitch)
	}

	// Still mode resets velocity.
	if tiltStill, sched := bt.SampleTiltTarget(t0.Add(564*time.Millisecond), true, true, 1, 500); tiltStill != 0 || sched != slidercore.BubbleScheduleNone {
		t.Fatalf("still mode tilt = (%v, %v)", tiltStill, sched)
	}

	// AppendBubbleOutline clamps oversized radius and handles NaN tipX.
	var ops [16]slidercore.PathOp
	out := slidercore.AppendBubbleOutline(ops[:0], 0, 0, 16, 12, 50, float32(math.NaN()), 10, 4, true)
	if len(out) != 14 {
		t.Fatalf("outline len = %d, want 14", len(out))
	}
	for _, op := range out {
		if !slidercore.IsFinite32(op.X) || !slidercore.IsFinite32(op.Y) {
			t.Fatalf("non-finite clamped outline op: %+v", op)
		}
	}

	// FormatBubbleValue scientific fallback on inverted/zero span and high precision step.
	if got := slidercore.FormatBubbleValue(12.345, 10, 10, 0, nil); got == "" {
		t.Fatal("zero span FormatBubbleValue returned empty")
	}
	if got := slidercore.FormatBubbleValue(1.23456789e9, 0, 2e9, 1e6, nil); got == "" {
		t.Fatal("large step FormatBubbleValue returned empty")
	}
	if got := slidercore.FormatBubbleValue(-1e-18, -1, 1, 1e-12, nil); got == "" {
		t.Fatal("tiny negative FormatBubbleValue returned empty")
	}
}

func TestElasticWakeConvergenceResizeAndSweepBoundaries(t *testing.T) {
	metrics := slidercore.ElasticPresetMetrics(false)
	t0 := time.Unix(9000, 0)
	var barBuf [slidercore.ElasticMaxSegments]slidercore.ElasticBar

	// Invalid / zero rect returns invalid frame.
	inv, _ := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t0, Rect: slidercore.Rect{W: 0, H: 40}, Segments: 48, Metrics: metrics,
	}, nil, barBuf[:0])
	if inv.Valid {
		t.Fatal("zero-width rect should return invalid ElasticFrameLayout")
	}

	// Nil wake falls back cleanly to ElasticBarTargetLit.
	rect := slidercore.Rect{X: 0, Y: 0, W: 300, H: 48}
	nilWakeFrame, nilWakeBars := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t0, Rect: rect, Segments: 48, Metrics: metrics, At: 0.5, Pointer: 0.5, Bloom: 0.8, Hold: 0.5,
	}, nil, barBuf[:0])
	if !nilWakeFrame.Valid || nilWakeFrame.Animating || len(nilWakeBars) == 0 {
		t.Fatalf("nil wake frame = %+v bars=%d", nilWakeFrame, len(nilWakeBars))
	}

	// Very narrow rect where restPitch <= 1 clamps barW to 0 and skips bar emission safely.
	tinyFrame, tinyBars := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t0, Rect: slidercore.Rect{W: 0.5, H: 48}, Segments: 48, Metrics: metrics, At: 0.5,
	}, nil, barBuf[:0])
	if !tinyFrame.Valid || len(tinyBars) != 0 {
		t.Fatalf("sub-1px rect frame = %+v bars=%d", tinyFrame, len(tinyBars))
	}

	// ElasticWake edge paths: single-bar keyboard ripple (span==0), long sweep (>14 bars),
	// RTL sweep, negative dt, dtMove==0, pause reset, still reset, config change reset, and invalid Advance.
	var wake slidercore.ElasticWake
	if wake.Advance(t0, 0, 0, 300, 6, 4, 150, false, false) {
		t.Fatal("Advance with 0 segments should return false")
	}
	if wake.Advance(t0, 48, float32(math.NaN()), 300, 6, 4, 150, false, false) {
		t.Fatal("Advance with NaN trackX should return false")
	}

	// Initialize at 0.5, then single-bar edit (span == 0, |at-lastAt| > 1e-6).
	wake.Prepare(t0, 48, false, false, false, false, false, 0.5)
	_, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t0, Rect: rect, Segments: 48, Metrics: metrics, At: 0.5,
	}, &wake, barBuf[:0])

	// Tiny edit <= 1e-6 is a no-op.
	wake.Prepare(t0.Add(10*time.Millisecond), 48, false, true, false, false, false, 0.5+1e-7)
	// Same-bar keyboard ripple (span == 0) + same-timestamp edit (dtMove == 0).
	wake.Prepare(t0.Add(16*time.Millisecond), 48, false, true, false, false, false, 0.502)
	fRipple, _ := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: t0.Add(16 * time.Millisecond), Rect: rect, Segments: 48, Metrics: metrics, At: 0.502,
	}, &wake, barBuf[:0])
	if !fRipple.Animating {
		t.Fatal("single-bar keyboard edit should trigger subtle neighbor ripple")
	}

	// Long pause (> ElasticWakePauseSec) + continuous forward sweep > 14 bars.
	tPause := t0.Add(500 * time.Millisecond)
	wake.Prepare(tPause, 48, false, true, true, false, false, 0.52)
	_, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: tPause, Rect: rect, Segments: 48, Metrics: metrics, At: 0.52,
	}, &wake, barBuf[:0])
	tSweep := tPause.Add(16 * time.Millisecond)
	wake.Prepare(tSweep, 48, false, true, true, false, false, 0.95)
	fSweep, _ := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: tSweep, Rect: rect, Segments: 48, Metrics: metrics, At: 0.95,
	}, &wake, barBuf[:0])
	if !fSweep.Animating {
		t.Fatal("long continuous sweep should animate")
	}
	// Live resize across density boundary on the same frame as an edit.
	tResize := tSweep.Add(16 * time.Millisecond)
	wake.Prepare(tResize, 48, false, true, true, false, false, 0.6)
	_, _ = slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: tResize, Rect: slidercore.Rect{W: 72, H: 48}, Segments: 48, Metrics: metrics, At: 0.6,
	}, &wake, barBuf[:0])
	// Negative dt in Advance does not blow up.
	_ = wake.Advance(tResize.Add(-20*time.Millisecond), 20, 0, 72, 3.6, 4, 40, false, false)

	// Still mode snaps immediately and stops animation.
	wake.Prepare(tResize.Add(16*time.Millisecond), 48, true, true, false, false, true, 0.3)
	fStill, _ := slidercore.ComputeElasticFrame(slidercore.ElasticFrameInput{
		Now: tResize.Add(16 * time.Millisecond), Rect: rect, Segments: 48, Metrics: metrics, At: 0.3, RTL: true, Still: true,
	}, &wake, barBuf[:0])
	if fStill.Animating {
		t.Fatal("still mode must not animate")
	}
}

func TestReasoningTiersLabelsGlowsAndPixelFieldEdges(t *testing.T) {
	// ReasoningClampIndex boundaries and AppendReasoningSignature empty/nil guards.
	if slidercore.ReasoningClampIndex(-5, 4) != 0 || slidercore.ReasoningClampIndex(99, 4) != 3 {
		t.Fatal("ReasoningClampIndex out-of-range clamp mismatch")
	}
	if sig := slidercore.AppendReasoningSignature(nil, 0, nil); len(sig) != 0 {
		t.Fatalf("empty signature = %q", sig)
	}

	// ReasoningLabelsFit: <=1 stop, trackW <= 0 fallback, edge clipping via large edgePull.
	if !slidercore.ReasoningLabelsFit([]float32{200}, 10, 16, 12) {
		t.Fatal("single label should always fit")
	}
	if !slidercore.ReasoningLabelsFit([]float32{20, 20, 20}, 0, 16, 12) {
		t.Fatal("zero trackW should fall back to ReasoningFallbackWidth")
	}
	if slidercore.ReasoningLabelsFit([]float32{20, 20, 20}, 280, 10, 30) {
		t.Fatal("oversized edgePull clipping past left edge should not fit")
	}

	// ReasoningCompactReadout negative count and out-of-range index.
	if act, step := slidercore.ReasoningCompactReadout(5, -3, "X"); act != "—" || step != "0 / 0" {
		t.Fatalf("negative count compact readout = (%q, %q)", act, step)
	}

	// ComputeReasoningTrack non-finite rect, unselected, partial fill LTR/RTL × flush/capsule.
	if bad := slidercore.ComputeReasoningTrack(slidercore.Rect{X: float32(math.NaN()), W: 100, H: 36}, 24, 2, 16, 0.5, false, true, false); bad.HasFill {
		t.Fatal("NaN track rect should not have fill")
	}
	r := slidercore.Rect{X: 0, Y: 0, W: 280, H: 36}
	unsel := slidercore.ComputeReasoningTrack(r, 24, 2, 16, 0.5, false, false, false)
	if unsel.HasFill {
		t.Fatal("unselected track should not have fill")
	}
	for _, rtl := range []bool{false, true} {
		for _, flush := range []bool{false, true} {
			g := slidercore.ComputeReasoningTrack(r, 24, 2, 16, 0.5, rtl, true, flush)
			if !g.HasFill || g.FillRect.W <= 0 {
				t.Fatalf("partial fill rtl=%t flush=%t geom=%+v", rtl, flush, g)
			}
		}
	}

	// AppendReasoningTicks with count <= 0 and count == 1.
	if got := slidercore.AppendReasoningTicks(nil, unsel, 0, 4, 0.5, false, false); len(got) != 0 {
		t.Fatalf("zero count ticks = %d", len(got))
	}
	if got := slidercore.AppendReasoningTicks(nil, unsel, 1, 4, 1.0, false, true); len(got) != 1 || got[0].StopFrac != 1 {
		t.Fatalf("single stop tick = %+v", got)
	}

	// ReasoningStream RTL glows, effects=false, low alpha, non-finite rect.
	var stream slidercore.ReasoningStream
	t0 := time.Unix(9500, 0)
	stream.Advance(t0, true, 0)
	glowsRTL := stream.SampleUltraGlows(slidercore.Rect{X: 0, Y: 0, W: 200, H: 24}, true, false, 1.0)
	glowsLTR := stream.SampleUltraGlows(slidercore.Rect{X: 0, Y: 0, W: 200, H: 24}, false, false, 1.0)
	if glowsRTL[0].Rect.X <= glowsLTR[0].Rect.X {
		t.Fatalf("RTL glow[0] should mirror to the right side: rtl=%+v ltr=%+v", glowsRTL[0], glowsLTR[0])
	}
	var ptBuf [slidercore.ReasoningParticleCount]slidercore.ReasoningParticleSample
	if pts := stream.SampleParticles(r, r, true, false, 0.005, 1, ptBuf[:0]); len(pts) != 0 {
		t.Fatalf("low alpha should emit 0 particles, got %d", len(pts))
	}
	if pts := stream.SampleParticles(slidercore.Rect{W: float32(math.NaN()), H: 24}, r, true, false, 1, 1, ptBuf[:0]); len(pts) != 0 {
		t.Fatalf("NaN trackRect should emit 0 particles, got %d", len(pts))
	}

	// DefaultBasicPixelTiming + custom timing resolution + mount-at-max + paused + invalid rect + exit fade edges.
	defTiming := slidercore.DefaultBasicPixelTiming()
	if defTiming.FadeIn <= 0 || defTiming.SweepDur <= 0 || defTiming.RestDuration == nil {
		t.Fatalf("DefaultBasicPixelTiming incomplete: %+v", defTiming)
	}

	var pf slidercore.BasicPixelField
	pf.Timing = slidercore.BasicPixelTiming{FadeIn: 100 * time.Millisecond}
	track := slidercore.Rect{X: 0, Y: 6, W: 200, H: 24}

	// First mount directly at max in live mode.
	pf.Prepare(t0, true, true, false, true, true, float32(math.NaN()), 10, slidercore.BasicPixelPrepareOptions{})
	if !pf.AdvanceExitFade(t0) {
		t.Fatal("AdvanceExitFade while atMax should return true")
	}
	if inv := pf.Step(t0, slidercore.Rect{W: 0, H: 24}, track, 0, false); inv.Draw || inv.RequestFrame {
		t.Fatalf("invalid rect Step = %+v", inv)
	}
	// Paused while atMax returns frozen snapshot without requesting frames.
	pausedMax := pf.Step(t0, track, track, 0, true)
	if !pausedMax.Draw || pausedMax.RequestFrame {
		t.Fatalf("paused atMax Step = %+v", pausedMax)
	}
	// Live step with RTL handle bursts & huge dt clamped cleanly.
	cur := t0
	for range 40 {
		res := pf.Step(cur, track, track, 0, false)
		if !res.Draw || !res.RequestFrame {
			t.Fatalf("live RTL step = %+v", res)
		}
		cur = cur.Add(60 * time.Millisecond)
	}
	// Transition to paused while below max -> returns empty.
	pf.Prepare(cur, true, false, false, true, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
	pausedExit := pf.Step(cur.Add(20*time.Millisecond), track, track, 0, true)
	if pausedExit.Draw || pausedExit.RequestFrame {
		t.Fatalf("paused below-max Step = %+v", pausedExit)
	}
	// Still mode below max clears fade immediately.
	pf.Prepare(cur.Add(30*time.Millisecond), true, false, true, false, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
	if pf.ShouldPaint() {
		t.Fatal("still mode below max should not paint")
	}
}
