package imagecore

import (
	"math"
	"testing"
	"time"
)

func testHandleScroll(s *State, px, py, dx, dy float32, zoomMod, precise, momentum bool, phase ScrollPhase, imgW, imgH float32, layout StageLayout) (consumed, changed bool) {
	if !s.open || !ValidImageSize(imgW, imgH) || !layout.stage.valid() {
		return false, false
	}
	if s.ObserveScrollGesture(zoomMod, precise, momentum, phase, dx, dy) {
		return true, false
	}
	return s.ApplyScroll(px, py, dx, dy, zoomMod, precise, imgW, imgH, layout)
}

func TestZoomAroundScrollPanAndGestures(t *testing.T) {
	var s State
	s.Open(Origin{Item: "diagram"})
	layout := s.ResolveStage(StageInput{WindowW: 1000, WindowH: 720, ImageW: 1800, ImageH: 1200, HasImage: true})

	// Cursor-anchored zoom keeps image point under cursor fixed when interior.
	px, py := float32(620), float32(430)
	s1 := s.EffectiveScale()
	panX1, panY1 := s.Pan()
	imgXBefore := (px - layout.CenterX - panX1) / s1
	imgYBefore := (py - layout.CenterY - panY1) / s1

	if !s.ZoomAround(px, py, 2.0, true, 1800, 1200, layout) {
		t.Fatal("ZoomAround rejected valid zoom")
	}
	if !s.Immediate() {
		t.Fatal("relative ZoomAround did not set Immediate")
	}
	s.ClearImmediate()
	if s.Immediate() {
		t.Fatal("ClearImmediate did not clear Immediate")
	}

	s2 := s.EffectiveScale()
	panX2, panY2 := s.Pan()
	imgXAfter := (px - layout.CenterX - panX2) / s2
	imgYAfter := (py - layout.CenterY - panY2) / s2
	if !almostEqual32(imgXBefore, imgXAfter, 0.05) || !almostEqual32(imgYBefore, imgYAfter, 0.05) {
		t.Fatalf("cursor anchor drifted: before=(%v,%v) after=(%v,%v)", imgXBefore, imgYBefore, imgXAfter, imgYAfter)
	}

	// Non-finite or zero ZoomAround inputs are rejected safely.
	nan := float32(math.NaN())
	if s.ZoomAround(nan, py, 1.2, true, 1800, 1200, layout) ||
		s.ZoomAround(px, py, 0, true, 1800, 1200, layout) ||
		s.ZoomAround(px, py, -1, false, 1800, 1200, layout) ||
		s.ZoomAround(px, py, 1.2, true, 0, 1200, layout) ||
		s.ZoomAround(px, py, 1, true, 1800, 1200, layout) {
		t.Fatal("invalid/no-op ZoomAround unexpectedly reported mutation")
	}

	// Double-click toggle resets to fit when zoomed, and zooms in when fitted.
	if !s.TogglePointZoom(px, py, 1800, 1200, layout) || !s.IsFitted() {
		t.Fatal("TogglePointZoom from zoomed did not reset to fit")
	}
	if !s.TogglePointZoom(px, py, 1800, 1200, layout) || s.IsFitted() || s.EffectiveScale() < 1 {
		t.Fatalf("TogglePointZoom from fit failed: fitted=%v scale=%v", s.IsFitted(), s.EffectiveScale())
	}
	if s.TogglePointZoom(nan, py, 1800, 1200, layout) {
		t.Fatal("TogglePointZoom accepted NaN")
	}

	// Scroll handling: discrete wheel up/down, zero delta, extreme precise scroll, and trackpad pan.
	if consumed, changed := testHandleScroll(&s, px, py, 0, 0, false, false, false, ScrollNoPhase, 1800, 1200, layout); !consumed || changed {
		t.Fatalf("zero-delta wheel = (%v,%v), want (true,false)", consumed, changed)
	}
	before := s.EffectiveScale()
	testHandleScroll(&s, px, py, 0, -120, false, false, false, ScrollNoPhase, 1800, 1200, layout)
	if s.EffectiveScale() <= before {
		t.Fatal("upward discrete wheel did not zoom in")
	}
	before = s.EffectiveScale()
	testHandleScroll(&s, px, py, 0, 120, false, false, false, ScrollNoPhase, 1800, 1200, layout)
	if s.EffectiveScale() >= before {
		t.Fatal("downward discrete wheel did not zoom out")
	}
	// Extreme precise zoom scroll saturates cleanly to ceiling without NaN/Inf.
	testHandleScroll(&s, px, py, 0, -1e9, true, true, false, ScrollNoPhase, 1800, 1200, layout)
	if s.EffectiveScale() != maxManualScale {
		t.Fatalf("extreme precise scroll = %v, want %v", s.EffectiveScale(), maxManualScale)
	}
	// Precise trackpad pan moves viewport and clamps.
	beforeX, beforeY := s.Pan()
	testHandleScroll(&s, px, py, 40, -30, false, true, false, ScrollNoPhase, 1800, 1200, layout)
	afterX, afterY := s.Pan()
	if afterX == beforeX && afterY == beforeY {
		t.Fatal("precise trackpad scroll did not pan")
	}
	if consumed, changed := testHandleScroll(&s, px, py, 10, 10, false, true, false, ScrollNoPhase, 0, 0, layout); consumed || changed {
		t.Fatalf("scroll with zero image size = (%v,%v), want (false,false)", consumed, changed)
	}
	if s.PanBy(nan, 0, 1800, 1200, layout, false) {
		t.Fatal("PanBy accepted NaN")
	}

	// Pointer drag, double-click, canceled press, far release, and backdrop tap.
	if act := s.PointerDown(nan, 100, 1, false); act != PointerDownNone {
		t.Fatalf("NaN PointerDown = %v", act)
	}
	if act := s.PointerDown(500, 360, 2, true); act != PointerDownToggleZoom {
		t.Fatalf("double-click on image = %v", act)
	}
	if s.PointerMove(510, 360, 1800, 1200, layout) || s.PointerUp(510, 360, false) {
		t.Fatal("inactive drag handled move/up")
	}

	// Clean backdrop tap.
	if act := s.PointerDown(12, 320, 1, false); act != PointerDownDrag || !s.DragActive() {
		t.Fatalf("backdrop PointerDown = %v active=%v", act, s.DragActive())
	}
	if !s.PointerUp(12, 320, false) || !s.BackdropTap() || s.DragActive() {
		t.Fatalf("backdrop tap failed: tap=%v active=%v", s.BackdropTap(), s.DragActive())
	}

	// Far release without intermediate move is not a backdrop tap.
	s.PointerDown(12, 320, 1, false)
	s.PointerUp(400, 320, false)
	if s.BackdropTap() {
		t.Fatal("far release counted as backdrop tap")
	}

	// Canceled press is not a backdrop tap.
	s.PointerDown(12, 320, 1, false)
	s.PointerUp(12, 320, true)
	if s.BackdropTap() {
		t.Fatal("canceled press counted as backdrop tap")
	}

	// Drag on image moves pan and does not set backdrop tap.
	s.PointerDown(500, 360, 1, true)
	s.PointerMove(540, 390, 1800, 1200, layout)
	s.PointerUp(540, 390, false)
	if s.BackdropTap() {
		t.Fatal("image drag set backdrop tap")
	}
}

func TestToolbarMetricsOverflowAvailabilityAndCommands(t *testing.T) {
	wide := ComputeToolbarMetrics(900)
	narrow := ComputeToolbarMetrics(390)
	if wide.PadX != 16 || wide.BarPadX != 6 || narrow.PadX != 10 || narrow.BarPadX != 4 || narrow.MaxBarW != 370 {
		t.Fatalf("ToolbarMetrics mismatch: wide=%+v narrow=%+v", wide, narrow)
	}
	tiny := ComputeToolbarMetrics(float32(math.NaN()))
	if tiny.MaxBarW != 120 {
		t.Fatalf("tiny MaxBarW = %v, want 120", tiny.MaxBarW)
	}

	// Overflow hysteresis (LTR and RTL).
	var ov ToolbarOverflow
	if ov.ResolveStacked(800, true) {
		t.Fatal("wide toolbar stacked before overflow")
	}
	if !ov.ResolveStacked(400, true) || ov.ResolveStacked(400, false) {
		t.Fatal("narrow stacking with/without actions mismatch")
	}
	// LTR overflow triggers stack once and recovers past stackedAtW + 24.
	if !ov.RecordOverflow(480, Rect{X: 10, Y: 8, W: 460, H: 36}, Rect{X: 450, Y: 10, W: 30, H: 28}, Rect{X: 300, Y: 10, W: 155, H: 28}, 460, false) {
		t.Fatal("LTR overflow did not trigger stacking")
	}
	if ov.RecordOverflow(480, Rect{X: 10, Y: 8, W: 460, H: 36}, Rect{X: 450, Y: 10, W: 30, H: 28}, Rect{X: 300, Y: 10, W: 155, H: 28}, 460, false) {
		t.Fatal("duplicate LTR overflow reported state change")
	}
	if !ov.ResolveStacked(500, true) {
		t.Fatal("hysteresis cleared too early at +20 DIP")
	}
	if ov.ResolveStacked(505, true) {
		t.Fatal("hysteresis did not clear past +24 DIP")
	}
	// RTL non-overflow vs overflow.
	if ov.RecordOverflow(800, Rect{X: 16, Y: 12, W: 340, H: 36}, Rect{X: 22, Y: 16, W: 28, H: 28}, Rect{X: 60, Y: 16, W: 80, H: 28}, 768, true) {
		t.Fatal("valid wide RTL toolbar falsely overflowed")
	}
	if !ov.RecordOverflow(480, Rect{X: 10, Y: 8, W: 460, H: 36}, Rect{X: 12, Y: 10, W: 28, H: 28}, Rect{X: 30, Y: 10, W: 130, H: 28}, 460, true) {
		t.Fatal("overlapping RTL toolbar did not overflow")
	}
	// Non-finite rect does not overflow.
	var ovBad ToolbarOverflow
	if ovBad.RecordOverflow(480, Rect{X: float32(math.NaN()), W: 100}, Rect{}, Rect{}, 100, false) {
		t.Fatal("non-finite rect triggered overflow")
	}

	// ToolbarAvailability & FormatScalePercent.
	var s State
	s.Open(Origin{Item: "a"})
	_ = s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 1600, ImageH: 1000, HasImage: true})
	if got := s.ToolbarAvailability(false, 1); got != (ToolbarAvailability{}) {
		t.Fatalf("no-image availability = %+v", got)
	}
	avail := s.ToolbarAvailability(true, s.EffectiveScale())
	if !avail.CanZoomIn || !avail.CanZoomOut || !avail.FitSelected || avail.ActualSelected {
		t.Fatalf("fitted availability unexpected: %+v", avail)
	}
	s.ActualSize()
	avail = s.ToolbarAvailability(true, s.EffectiveScale())
	if !avail.ActualSelected || avail.FitSelected {
		t.Fatalf("1:1 availability unexpected: %+v", avail)
	}
	if s.ScalePercent(false, 1) != "—" || s.ScalePercent(true, float32(math.NaN())) != "—" {
		t.Fatal("invalid scale format did not return em-dash")
	}
	if s.ScalePercent(true, 1) != "100%" || s.ScalePercent(true, 0.998) != "100%" || s.ScalePercent(true, 1.5) != "150%" || s.ScalePercent(true, 1.5) != "150%" {
		t.Fatalf("unexpected scale percents: 1=%q 0.998=%q 1.5=%q",
			s.ScalePercent(true, 1), s.ScalePercent(true, 0.998), s.ScalePercent(true, 1.5))
	}
	// Overflowing float32*100 falls back to float64 formatting cleanly.
	if got := s.ScalePercent(true, 1e37); got == "—" || got[len(got)-1] != '%' {
		t.Fatalf("huge finite scale format = %q", got)
	}
	// Very small fitted scales (< 1%) must not display a misleading "0%".
	if got := s.ScalePercent(true, 0.00376); got != "<1%" {
		t.Fatalf("sub-1%% scale format = %q, want <1%%", got)
	}

	// Commands, numpad deduplication, and pan deltas.
	if s.ApplyCommand(CommandNone) {
		t.Fatal("CommandNone reported handled")
	}
	for _, cmd := range []Command{CommandZoomIn, CommandZoomOut, CommandActualSize, CommandFit} {
		if !s.ApplyCommand(cmd) {
			t.Fatalf("ApplyCommand(%v) failed", cmd)
		}
	}
	if ResolveNumpadCommand(NumpadAdd, false, false) != CommandZoomIn ||
		ResolveNumpadCommand(NumpadSubtract, false, false) != CommandZoomOut ||
		ResolveNumpadCommand(Numpad0, false, false) != CommandFit ||
		ResolveNumpadCommand(Numpad1, false, false) != CommandActualSize ||
		ResolveNumpadCommand(NumpadNone, false, false) != CommandNone ||
		ResolveNumpadCommand(NumpadAdd, true, false) != CommandNone ||
		ResolveNumpadCommand(NumpadAdd, false, true) != CommandNone {
		t.Fatal("ResolveNumpadCommand mapping mismatch")
	}
	if dx, dy := PanStepDelta(PanLeft, false); dx != 48 || dy != 0 {
		t.Fatalf("PanLeft normal = (%v,%v)", dx, dy)
	}
	if dx, dy := PanStepDelta(PanRight, true); dx != -144 || dy != 0 {
		t.Fatalf("PanRight fast = (%v,%v)", dx, dy)
	}
	if dx, dy := PanStepDelta(PanUp, false); dx != 0 || dy != 48 {
		t.Fatalf("PanUp normal = (%v,%v)", dx, dy)
	}
	if dx, dy := PanStepDelta(PanDown, true); dx != 0 || dy != -144 {
		t.Fatalf("PanDown fast = (%v,%v)", dx, dy)
	}
	if dx, dy := PanStepDelta(PanDirection(99), false); dx != 0 || dy != 0 {
		t.Fatalf("unknown PanDirection = (%v,%v)", dx, dy)
	}

	s.Dismiss()
	if s.cachedPctValid || s.cachedPctText != "" {
		t.Fatalf("Dismiss retained scale percent cache: valid=%v text=%q", s.cachedPctValid, s.cachedPctText)
	}
	if s.ApplyCommand(CommandZoomIn) {
		t.Fatal("closed state accepted ApplyCommand")
	}
}

func TestHotPathsZeroAllocs(t *testing.T) {
	var s State
	origin := Origin{Window: "win", Source: "doc", Item: "img-1"}
	req := s.Open(origin)
	_ = s.InstanceKey() // Prime one-time ID string outside steady state.

	stageIn := StageInput{
		WindowW: 1200, WindowH: 800,
		ImageW: 2400, ImageH: 1600, HasImage: true,
		HasTitle: true, HasCaption: true, HasMetadata: true,
	}
	layout := s.ResolveStage(stageIn)
	s.ActualSize()
	layout = s.ResolveStage(stageIn)
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	exitDur := 210 * time.Millisecond
	trig := Rect{X: 24, Y: 24, W: 240, H: 156}
	var ov ToolbarOverflow

	checkZero := func(name string, fn func()) {
		t.Helper()
		if allocs := testing.AllocsPerRun(100, fn); allocs != 0 {
			t.Errorf("%s allocated %.2f times/op, want 0", name, allocs)
		}
	}

	checkZero("ResolveStage", func() {
		layout = s.ResolveStage(stageIn)
	})
	checkZero("ZoomAround", func() {
		s.ZoomAround(620, 420, 1.01, true, 2400, 1600, layout)
		s.ZoomAround(620, 420, 1/1.01, true, 2400, 1600, layout)
	})
	checkZero("PanBy", func() {
		s.PanBy(10, -10, 2400, 1600, layout, true)
		s.PanBy(-10, 10, 2400, 1600, layout, false)
	})
	checkZero("HandleScroll", func() {
		testHandleScroll(&s, 600, 400, 8, -8, false, true, false, ScrollNoPhase, 2400, 1600, layout)
		testHandleScroll(&s, 600, 400, 0, -40, true, true, false, ScrollNoPhase, 2400, 1600, layout)
	})
	checkZero("TogglePointZoom", func() {
		s.TogglePointZoom(600, 400, 2400, 1600, layout)
		s.TogglePointZoom(600, 400, 2400, 1600, layout)
	})
	checkZero("PointerGesture", func() {
		s.PointerDown(500, 400, 1, true)
		s.PointerMove(520, 410, 2400, 1600, layout)
		s.PointerUp(520, 410, false)
	})
	checkZero("FlightAndRect", func() {
		_ = layout.FlightMotion(layout.TargetW, layout.TargetH, 10, -10, trig)
		_ = layout.ImageRect(layout.TargetW, layout.TargetH, 10, -10)
		_ = layout.ImageOverflows(layout.TargetW, layout.TargetH)
	})
	// Prime non-100% scale percentage cache for steady-state toolbar builds.
	if got := s.ScalePercent(true, 1.5); got != "150%" {
		t.Fatalf("ScalePercent(1.5) = %q, want 150%%", got)
	}
	checkZero("ToolbarAndAvailability", func() {
		_ = ComputeToolbarMetrics(1200)
		_ = ov.ResolveStacked(1200, true)
		_ = ov.RecordOverflow(1200, Rect{X: 700, Y: 12, W: 480, H: 36}, Rect{X: 1140, Y: 16, W: 28, H: 28}, Rect{X: 1000, Y: 16, W: 120, H: 28}, 1168, false)
		_ = s.ToolbarAvailability(true, 1.5)
		_ = s.ScalePercent(true, 1.5)
	})
	checkZero("ApplyUpgrade", func() {
		_ = s.ApplyUpgrade(req, origin, 2400, 1600, 2400, 1600)
	})
	checkZero("PaintLifecycleAndInstanceKey", func() {
		_ = s.NeedsPaintLayer(now, exitDur)
		_ = s.AdvancePaint(now, false, false, exitDur)
		_ = s.InstanceKey()
		_ = s.IsThumbnailLifted(true, false, origin)
		_, _, _ = ThumbnailMetrics(240, 156, 0, 8)
		_ = ResolveNumpadCommand(NumpadAdd, false, false)
		_, _ = PanStepDelta(PanLeft, true)
	})
	// Pre-layout queued zoom commands also allocate 0 times.
	var q State
	q.Open(origin)
	checkZero("PreLayoutQueuedZoom", func() {
		q.ZoomIn()
		q.ZoomOut()
		q.Fit()
	})
}

func TestSVGRasterSizeQuantizationAndPaintedHitBounds(t *testing.T) {
	// Six 1.02x pinches on a 1500x1500 SVG at 2x DPI must reuse the cached
	// 3000x3000 raster with zero size transitions during the gesture.
	cw, ch := SVGRasterSize(1500, 1500, 2, 0, 0, false)
	if cw != 3000 || ch != 3000 {
		t.Fatalf("settled 1500x1500 @2x = (%d,%d), want (3000,3000)", cw, ch)
	}
	w := float32(1500)
	changes := 0
	for range 6 {
		w *= 1.02
		nw, nh := SVGRasterSize(w, w, 2, cw, ch, true)
		if nw != cw || nh != ch {
			changes++
			cw, ch = nw, nh
		}
	}
	if changes != 0 {
		t.Fatalf("6x 1.02 continuous SVG pinches changed raster size %d times, want 0", changes)
	}

	// Sweeping continuously across 32x zoom (0.25x..8x) must stay within a
	// small bounded set of quantized raster tiers.
	cw, ch = SVGRasterSize(150, 150, 2, 0, 0, false)
	sweepChanges := 0
	for i := 1; i <= 120; i++ {
		span := float32(150) * float32(1+float64(i)*0.25)
		nw, nh := SVGRasterSize(span, span, 2, cw, ch, true)
		if nw > MaxSVGRasterPixels || nh > MaxSVGRasterPixels || nw < 1 || nh < 1 {
			t.Fatalf("out-of-bounds SVG raster size (%d,%d)", nw, nh)
		}
		if nw != cw || nh != ch {
			sweepChanges++
			cw, ch = nw, nh
		}
	}
	if sweepChanges > 5 {
		t.Fatalf("continuous 32x SVG zoom changed raster size %d times, want <= 5", sweepChanges)
	}

	// Extreme sliver SVG preserves >=1px minor axis and caps major axis cleanly.
	sw, sh := SVGRasterSize(40000, 14, 1, 0, 0, false)
	if sw != MaxSVGRasterPixels || sh != 1 {
		t.Fatalf("40000x14 sliver raster = (%d,%d), want (%d,1)", sw, sh, MaxSVGRasterPixels)
	}

	// PaintedImageRect aligns ultra-thin sliver hit box to exact painted pixel.
	var st State
	st.Open(Origin{Window: "w", Source: "s", Item: "sliver"})
	layout := st.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 1, ImageH: 12000, HasImage: true})
	r := layout.ScreenImageRect(layout.FitW, layout.FitH, 0, 0, 0, 0, 1, 1)
	if !r.Contains(400.5, 320) {
		t.Fatalf("even-width sliver ScreenImageRect %+v missed painted center (400.5, 320)", r)
	}
	if r.Contains(400.5, 42) {
		t.Fatalf("sliver ScreenImageRect %+v spilled into top margin", r)
	}

	// FlightToInnerPoint maps flying image center back to stage center.
	ix, iy := layout.FlightToInnerPoint(99.5, 70.5, 99.5-layout.CenterX, 70.5-layout.CenterY, 0.25)
	if abs32(ix-layout.CenterX) > 1e-3 || abs32(iy-layout.CenterY) > 1e-3 {
		t.Fatalf("FlightToInnerPoint = (%.2f,%.2f), want stage center (%.2f,%.2f)", ix, iy, layout.CenterX, layout.CenterY)
	}
}

func TestSVGRasterSizeTierBoundaryAndTinyStability(t *testing.T) {
	// Crossing upward from 1024 at 2049 must pick the nearest tier (2048), not
	// skip straight to 4094, and a slight reversal to 2046 must stay on 2048.
	pw, ph := SVGRasterSize(2049, 2049, 1, 1024, 1024, true)
	if pw != 2048 || ph != 2048 {
		t.Fatalf("crossing 1024->2049 = (%d,%d), want nearest tier (2048,2048)", pw, ph)
	}
	rw, rh := SVGRasterSize(2046, 2046, 1, pw, ph, true)
	if rw != pw || rh != ph {
		t.Fatalf("slight reverse 2049->2046 re-rasterized to (%d,%d), want reused (%d,%d)", rw, rh, pw, ph)
	}

	// Bidirectional sweep across every power-of-two tier: once a tier switches,
	// reversing by 15% must never trigger a second switch.
	tiers := []float32{64, 128, 256, 512, 1024, 2048, float32(MaxSVGRasterPixels)}
	for _, tier := range tiers {
		for _, factor := range []float32{1.85, 0.54} {
			target := tier * factor
			nw, nh := SVGRasterSize(target, target, 1, int(tier), int(tier), true)
			rev := target / 1.15
			if factor < 1 {
				rev = target * 1.15
			}
			rw, rh := SVGRasterSize(rev, rev, 1, nw, nh, true)
			if rw != nw || rh != nh {
				t.Fatalf("tier=%v factor=%v switched to (%d,%d) then 15%% reverse (%v) switched again to (%d,%d)",
					tier, factor, nw, nh, rev, rw, rh)
			}
		}
	}

	// Tiny alternating fractional sizes must settle on one stable bottom tier
	// without oscillating between adjacent integer pixel widths.
	cw, ch := SVGRasterSize(9.45, 9.45, 1, 0, 0, true)
	changes := 0
	for i := range 10 {
		span := float32(10.55)
		if i%2 == 1 {
			span = 9.45
		}
		nw, nh := SVGRasterSize(span, span, 1, cw, ch, true)
		if nw != cw || nh != ch {
			changes++
			cw, ch = nw, nh
		}
	}
	if changes != 0 {
		t.Fatalf("tiny alternating SVG sizes oscillated %d times (last=%dx%d), want 0", changes, cw, ch)
	}

	// Sub-floor gesture targets (< 32 px) must clamp uniformly to the bottom
	// 32 px tier regardless of any non-standard settled cache size.
	for _, tc := range []struct {
		cached int
		target float32
	}{
		{16, 20},
		{48, 8},
		{32, 8},
	} {
		gw, gh := SVGRasterSize(tc.target, tc.target, 1, tc.cached, tc.cached, true)
		if gw != minSVGQuantizePx || gh != minSVGQuantizePx {
			t.Fatalf("sub-floor gesture target=%.1f cached=%d returned (%d,%d), want (%d,%d)",
				tc.target, tc.cached, gw, gh, minSVGQuantizePx, minSVGQuantizePx)
		}
	}
}
