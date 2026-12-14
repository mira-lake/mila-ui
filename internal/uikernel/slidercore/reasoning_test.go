package slidercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

func TestReasoningSelectionLabelsTrackAndEffects(t *testing.T) {
	if slidercore.NormalizeReasoningSpeed(slidercore.ReasoningSpeedUltrafast) != slidercore.ReasoningSpeedUltrafast ||
		slidercore.NormalizeReasoningSpeed(slidercore.ReasoningSpeedFast) != slidercore.ReasoningSpeedFast ||
		slidercore.NormalizeReasoningSpeed(slidercore.ReasoningSpeedStandard) != slidercore.ReasoningSpeedStandard ||
		slidercore.NormalizeReasoningSpeed(99) != slidercore.ReasoningSpeedStandard {
		t.Fatal("NormalizeReasoningSpeed mismatch")
	}

	ids := []string{"low", "med", "high", "ultra"}
	idAt := func(i int) string { return ids[i] }
	if got := slidercore.FindReasoningIndex(len(ids), idAt, "high"); got != 2 {
		t.Fatalf("FindReasoningIndex = %d, want 2", got)
	}
	if got := slidercore.FindReasoningIndex(len(ids), idAt, "missing"); got != -1 {
		t.Fatalf("FindReasoningIndex missing = %d, want -1", got)
	}
	if got := slidercore.FindReasoningIndex(0, nil, "low"); got != -1 {
		t.Fatalf("FindReasoningIndex empty = %d, want -1", got)
	}

	if slidercore.ReasoningSelectionFraction(-1, 4) != 0 ||
		slidercore.ReasoningSelectionFraction(0, 1) != 1 ||
		slidercore.ReasoningSelectionFraction(2, 5) != 0.5 ||
		slidercore.ReasoningSelectionFraction(9, 4) != 1 {
		t.Fatal("ReasoningSelectionFraction mismatch")
	}
	if slidercore.ReasoningStopFraction(0, 0) != 0 ||
		slidercore.ReasoningStopFraction(0, 1) != 1 ||
		slidercore.ReasoningStopFraction(1, 3) != 0.5 ||
		slidercore.ReasoningStopFraction(5, 3) != 1 {
		t.Fatal("ReasoningStopFraction mismatch")
	}
	if slidercore.ReasoningClampIndex(1.6, 4) != 2 ||
		slidercore.ReasoningClampIndex(math.NaN(), 4) != 0 ||
		slidercore.ReasoningClampIndex(math.Inf(-1), 4) != 0 ||
		slidercore.ReasoningClampIndex(math.Inf(1), 4) != 3 ||
		slidercore.ReasoningClampIndex(2, 0) != 0 {
		t.Fatal("ReasoningClampIndex mismatch")
	}

	var sigBuf [64]byte
	sig1 := string(slidercore.AppendReasoningSignature(sigBuf[:0], 2, func(i int) string { return []string{"a:b", "c"}[i] }))
	sig2 := string(slidercore.AppendReasoningSignature(sigBuf[:0], 2, func(i int) string { return []string{"a", "b:c"}[i] }))
	if sig1 == sig2 {
		t.Fatalf("signature collision: %q", sig1)
	}

	if slidercore.ReasoningStopDisplayText("Medium", "Med") != "Med" ||
		slidercore.ReasoningStopDisplayText("Medium", "") != "Medium" ||
		slidercore.ReasoningStopFullText("Medium", "Med") != "Medium" ||
		slidercore.ReasoningStopFullText("", "Med") != "Med" {
		t.Fatal("stop text resolution mismatch")
	}
	if slidercore.ReasoningLabelFontSize(11, 4) != 11 ||
		slidercore.ReasoningLabelFontSize(11, 6) != 10.5 ||
		slidercore.ReasoningLabelFontSize(9.5, 7) != 9.5 ||
		slidercore.ReasoningLabelFontSize(0, 4) != 9.5 {
		t.Fatal("ReasoningLabelFontSize mismatch")
	}

	// Label slot fitting and compact readout.
	widths := []float32{22, 24, 24, 28}
	var slotBuf [8]slidercore.ReasoningLabelSlot
	slots, fits := slidercore.AppendReasoningLabelSlots(slotBuf[:0], widths, 280, 16, 12)
	if !fits || len(slots) != 4 || slots[0].Align != slidercore.AlignStart || slots[1].Align != slidercore.AlignCenter || slots[3].Align != slidercore.AlignEnd {
		t.Fatalf("wide labels fit=%v slots=%+v", fits, slots)
	}
	_, fitsNarrow := slidercore.AppendReasoningLabelSlots(slotBuf[:0], widths, 80, 16, 12)
	if fitsNarrow {
		t.Fatal("narrow track should fail label fit")
	}
	singleSlots, fitsSingle := slidercore.AppendReasoningLabelSlots(slotBuf[:0], []float32{30}, 200, 16, 12)
	if !fitsSingle || len(singleSlots) != 1 || singleSlots[0].At != 0.5 {
		t.Fatalf("single stop slot = %+v", singleSlots)
	}
	act, step := slidercore.ReasoningCompactReadout(-1, 4, "")
	if act != "—" || step != "0 / 4" {
		t.Fatalf("compact unselected = (%q, %q)", act, step)
	}
	act, step = slidercore.ReasoningCompactReadout(2, 4, "High")
	if act != "High" || step != "3 / 4" {
		t.Fatalf("compact selected = (%q, %q)", act, step)
	}

	// Track, handle, ticks, and zero-alloc verification.
	if got := slidercore.BasicReasoningDragFraction(110, 220, 10, false); got != 0.5 {
		t.Fatalf("BasicReasoningDragFraction LTR = %v", got)
	}
	if got := slidercore.BasicReasoningDragFraction(60, 220, 10, true); got != 0.75 {
		t.Fatalf("BasicReasoningDragFraction RTL = %v", got)
	}
	if got := slidercore.BasicReasoningDragFraction(60, 10, 10, false); got != 0 {
		t.Fatalf("BasicReasoningDragFraction narrow = %v", got)
	}

	r := slidercore.Rect{X: 0, Y: 0, W: 280, H: 36}
	for _, rtl := range []bool{false, true} {
		for _, flush := range []bool{false, true} {
			geom := slidercore.ComputeReasoningTrack(r, 24, 2, 16, 1.0, rtl, true, flush)
			if !geom.HasFill || geom.FillRect.W <= 0 {
				t.Fatalf("rtl=%v flush=%v geom=%+v", rtl, flush, geom)
			}
			var tickBuf [8]slidercore.ReasoningTick
			ticks := slidercore.AppendReasoningTicks(tickBuf[:0], geom, 4, 4, 1.0, rtl, true)
			if len(ticks) != 4 || !ticks[0].Covered || !ticks[3].Covered {
				t.Fatalf("rtl=%v flush=%v ticks=%+v", rtl, flush, ticks)
			}
		}
	}
	handle := slidercore.BasicReasoningHandleRect(slidercore.ComputeReasoningTrack(r, 24, 0, 10, 0.5, false, true, true), 4, 19)
	if handle.W != 4 || handle.H != 19 {
		t.Fatalf("handle = %+v", handle)
	}

	// Particle & glow stream.
	var stream slidercore.ReasoningStream
	t0 := time.Unix(3000, 0)
	stream.Advance(t0, true, 1.0)
	stream.Advance(t0.Add(50*time.Millisecond), true, 1.0)
	if !stream.Ticking() || stream.Phase() <= 0 || stream.LastTick() != t0.Add(50*time.Millisecond) {
		t.Fatalf("stream advance failed: ticking=%v phase=%v", stream.Ticking(), stream.Phase())
	}
	glows := stream.SampleUltraGlows(slidercore.Rect{X: 2, Y: 6, W: 276, H: 24}, false, true, 1.0)
	if glows[0].Radius != 42 || glows[1].Radius != 48 || glows[2].Radius != 36 {
		t.Fatalf("glows = %+v", glows)
	}
	var ptBuf [slidercore.ReasoningParticleCount]slidercore.ReasoningParticleSample
	pts := stream.SampleParticles(slidercore.Rect{X: 2, Y: 6, W: 276, H: 24}, slidercore.Rect{X: 2, Y: 6, W: 200, H: 24}, true, false, 1.0, 1.0, ptBuf[:0])
	if len(pts) == 0 || !pts[0].HasTail || pts[0].TailAngle != 90 {
		t.Fatalf("ultrafast particles = len %d", len(pts))
	}
	ptsRTL := stream.SampleParticles(slidercore.Rect{X: 2, Y: 6, W: 276, H: 24}, slidercore.Rect{X: 80, Y: 6, W: 200, H: 24}, true, true, 1.0, 1.0, ptBuf[:0])
	if len(ptsRTL) == 0 || ptsRTL[0].TailAngle != 270 {
		t.Fatalf("ultrafast RTL particles = len %d", len(ptsRTL))
	}
	ptsDrift := stream.SampleParticles(slidercore.Rect{X: 2, Y: 6, W: 276, H: 24}, slidercore.Rect{X: 2, Y: 6, W: 200, H: 24}, false, false, 1.0, 0, ptBuf[:0])
	if len(ptsDrift) != slidercore.ReasoningParticleCount || ptsDrift[0].HasTail {
		t.Fatalf("ambient drift particles = len %d", len(ptsDrift))
	}
	stream.Stop()
	if stream.Ticking() {
		t.Fatal("Stop should clear ticking")
	}

	var tickBuf [8]slidercore.ReasoningTick
	allocs := testing.AllocsPerRun(200, func() {
		g := slidercore.ComputeReasoningTrack(r, 24, 2, 16, 0.5, false, true, false)
		_ = slidercore.AppendReasoningTicks(tickBuf[:0], g, 4, 4, 0.5, false, true)
		_ = stream.SampleParticles(g.TrackRect, g.FillRect, true, false, 1.0, 1.0, ptBuf[:0])
		_, _ = slidercore.AppendReasoningLabelSlots(slotBuf[:0], widths, 280, 16, 12)
	})
	if allocs != 0 {
		t.Fatalf("reasoning hot path allocs = %v, want 0", allocs)
	}
}

func TestReasoningHighStopCountZeroSteadyStateAllocs(t *testing.T) {
	r := slidercore.Rect{X: 0, Y: 0, W: 4000, H: 36}

	// Steady-state tick generation at 17 and 100 stops for both capsule and basic tracks.
	for _, flush := range []bool{false, true} {
		for _, count := range []int{17, 100} {
			var tickScratch []slidercore.ReasoningTick
			// Warm capacity once, matching root-local scratch slice reuse.
			g0 := slidercore.ComputeReasoningTrack(r, 24, 2, 16, 0.5, false, true, flush)
			tickScratch = slidercore.AppendReasoningTicks(tickScratch[:0], g0, count, 4, 0.5, false, true)
			if len(tickScratch) != count {
				t.Fatalf("flush=%v count=%d len=%d", flush, count, len(tickScratch))
			}
			allocs := testing.AllocsPerRun(200, func() {
				g := slidercore.ComputeReasoningTrack(r, 24, 2, 16, 0.5, false, true, flush)
				tickScratch = slidercore.AppendReasoningTicks(tickScratch[:0], g, count, 4, 0.5, false, true)
			})
			if allocs != 0 {
				t.Fatalf("flush=%v stops=%d steady-state tick allocs = %v, want 0", flush, count, allocs)
			}
		}
	}

	// Steady-state label measurement + slot layout at 9 and 100 stops (fitting and compact fallback).
	for _, tc := range []struct {
		count  int
		trackW float32
		wantOk bool
	}{
		{count: 9, trackW: 800, wantOk: true},
		{count: 9, trackW: 120, wantOk: false},
		{count: 100, trackW: 6000, wantOk: true},
		{count: 100, trackW: 320, wantOk: false},
	} {
		measured := make([]float32, tc.count)
		for i := range measured {
			measured[i] = 20
		}
		var slotScratch []slidercore.ReasoningLabelSlot
		var fits bool
		slotScratch, fits = slidercore.AppendReasoningLabelSlots(slotScratch[:0], measured, tc.trackW, 16, 12)
		if fits != tc.wantOk {
			t.Fatalf("count=%d trackW=%v fits=%v, want %v", tc.count, tc.trackW, fits, tc.wantOk)
		}
		if fits && len(slotScratch) != tc.count {
			t.Fatalf("count=%d slots len=%d", tc.count, len(slotScratch))
		}
		allocs := testing.AllocsPerRun(200, func() {
			for i := range measured {
				measured[i] = 20
			}
			slotScratch, fits = slidercore.AppendReasoningLabelSlots(slotScratch[:0], measured, tc.trackW, 16, 12)
		})
		if allocs != 0 {
			t.Fatalf("count=%d trackW=%v steady-state label slot allocs = %v, want 0", tc.count, tc.trackW, allocs)
		}
	}
}

func TestBasicPixelFieldLifecycleAndZeroAllocs(t *testing.T) {
	if !slidercore.ValidPixelRects(slidercore.Rect{W: 200, H: 24}, slidercore.Rect{W: 200, H: 24}) {
		t.Fatal("ValidPixelRects should accept valid rects")
	}
	if slidercore.ValidPixelRects(slidercore.Rect{W: 0, H: 24}, slidercore.Rect{W: 200, H: 24}) {
		t.Fatal("ValidPixelRects should reject zero width")
	}
	if d := slidercore.BasicPixelRestDuration(1); d < 360*time.Millisecond || d >= 540*time.Millisecond {
		t.Fatalf("BasicPixelRestDuration = %v", d)
	}

	var field slidercore.BasicPixelField
	t0 := time.Unix(4000, 0)
	track := slidercore.Rect{X: 0, Y: 6, W: 240, H: 24}

	// Mount below max -> idle.
	field.Prepare(t0, true, false, false, false, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
	if field.ShouldPaint() || field.AdvanceExitFade(t0) {
		t.Fatal("below-max initial mount should not paint")
	}

	// Transition to max -> launches entry surge, impact burst, cycles, echo, shimmer, and pointer wake.
	t1 := t0.Add(20 * time.Millisecond)
	field.Prepare(t1, true, true, false, false, true, 120, 18, slidercore.BasicPixelPrepareOptions{})
	if !field.ShouldPaint() {
		t.Fatal("atMax should paint")
	}
	cur := t1
	sawLit := false
	for range 120 {
		res := field.Step(cur, track, track, 0, false)
		if !res.Draw || !res.RequestFrame {
			t.Fatalf("live maxed step at %v = %+v", cur.Sub(t1), res)
		}
		for _, cell := range field.Cells() {
			if a, lit := slidercore.BasicPixelCellAlpha(cell, 1.0, 0.44, res.Fade, res.LitFade); lit && a > 0.004 {
				sawLit = true
			}
		}
		cur = cur.Add(25 * time.Millisecond)
		field.Prepare(cur, true, true, false, false, true, 180, 18, slidercore.BasicPixelPrepareOptions{})
	}
	if !sawLit || len(field.Cells()) == 0 {
		t.Fatalf("expected lit cells during live maxed stream, cells=%d", len(field.Cells()))
	}

	// Steady-state Step allocates zero heap memory.
	allocs := testing.AllocsPerRun(200, func() {
		cur = cur.Add(16 * time.Millisecond)
		_ = field.Step(cur, track, track, 0, false)
	})
	if allocs != 0 {
		t.Fatalf("BasicPixelField.Step steady-state allocs = %v, want 0", allocs)
	}

	// Still mode paints frozen snapshot with zero frame requests (including RTL).
	field.Prepare(cur, true, true, true, true, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
	stillRes := field.Step(cur, track, track, 0, false)
	if !stillRes.Draw || stillRes.RequestFrame {
		t.Fatalf("still snapshot = %+v", stillRes)
	}

	// Resume live -> leave max -> exit fade decays cleanly to zero.
	cur = cur.Add(16 * time.Millisecond)
	field.Prepare(cur, true, true, false, true, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
	_ = field.Step(cur, track, track, 0, false)
	cur = cur.Add(16 * time.Millisecond)
	field.Prepare(cur, true, false, false, true, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
	midExit := field.Step(cur.Add(50*time.Millisecond), track, track, 0, false)
	if !midExit.Draw || !midExit.RequestFrame {
		t.Fatalf("mid exit fade = %+v", midExit)
	}
	doneExit := field.Step(cur.Add(400*time.Millisecond), track, track, 0, false)
	if doneExit.Draw || doneExit.RequestFrame || field.ShouldPaint() {
		t.Fatalf("completed exit fade should settle: %+v", doneExit)
	}

	// Clearing selection drops everything immediately.
	field.Prepare(cur.Add(500*time.Millisecond), true, true, false, false, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
	field.Prepare(cur.Add(510*time.Millisecond), false, false, false, false, false, 0, 0, slidercore.BasicPixelPrepareOptions{})
	if field.ShouldPaint() {
		t.Fatal("clearing selection should reset pixel field")
	}
}
