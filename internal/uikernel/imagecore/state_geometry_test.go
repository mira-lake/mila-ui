package imagecore

import (
	"math"
	"strings"
	"testing"
	"time"
)

func almostEqual32(a, b, tol float32) bool {
	return math.Abs(float64(a)-float64(b)) <= float64(tol)
}

func TestMathAndRectEdgeCases(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	if isFinite(nan) || isFinite(posInf) || isFinite(negInf) {
		t.Fatal("isFinite accepted non-finite float32")
	}
	if !isFinite(0) || !isFinite(-1.5) {
		t.Fatal("isFinite rejected finite float32")
	}
	if isFinite64(math.NaN()) || isFinite64(math.Inf(1)) || isFinite64(math.Inf(-1)) || !isFinite64(42) {
		t.Fatal("isFinite64 mismatch")
	}
	if finitePositive(0) || finitePositive(-1) || finitePositive(nan) || finitePositive(posInf) || !finitePositive(0.5) {
		t.Fatal("finitePositive mismatch")
	}
	if finitePositiveOr(nan, 7) != 7 || finitePositiveOr(-2, 7) != 7 || finitePositiveOr(3, 7) != 3 {
		t.Fatal("finitePositiveOr mismatch")
	}
	if finiteNonNegative(nan) != 0 || finiteNonNegative(negInf) != 0 || finiteNonNegative(-3) != 0 || finiteNonNegative(0) != 0 || finiteNonNegative(5) != 5 {
		t.Fatal("finiteNonNegative mismatch")
	}
	if finiteOrZero(nan) != 0 || finiteOrZero(posInf) != 0 || finiteOrZero(-4) != -4 {
		t.Fatal("finiteOrZero mismatch")
	}
	if abs32(-3.5) != 3.5 || abs32(3.5) != 3.5 || abs32(0) != 0 {
		t.Fatal("abs32 mismatch")
	}
	if clampFinite(nan, 1, 5) != 1 || clampFinite(negInf, 1, 5) != 1 || clampFinite(posInf, 1, 5) != 5 || clampFinite(3, 5, 1) != 5 || clampFinite(3, 1, 5) != 3 {
		t.Fatal("clampFinite mismatch")
	}
	if got := clampFinite(2, nan, 5); got != 0 {
		t.Fatalf("clampFinite(2, NaN, 5) = %v, want 0", got)
	}
	if got := clampFinite(2, posInf, 5); got != 0 {
		t.Fatalf("clampFinite(2, +Inf, 5) = %v, want 0", got)
	}
	if got := clampFinite(2, negInf, 5); got != 0 {
		t.Fatalf("clampFinite(2, -Inf, 5) = %v, want 0", got)
	}
	if got := clampFinite(2, 1, nan); got != 1 {
		t.Fatalf("clampFinite(2, 1, NaN) = %v, want 1", got)
	}
	if got := clampFinite(2, 1, posInf); got != 1 {
		t.Fatalf("clampFinite(2, 1, +Inf) = %v, want 1", got)
	}
	if got := clampFinite(2, 1, negInf); got != 1 {
		t.Fatalf("clampFinite(2, 1, -Inf) = %v, want 1", got)
	}
	if !ValidImageSize(100, 50) || ValidImageSize(posInf, 50) || ValidImageSize(100, posInf) || ValidImageSize(nan, 50) || ValidImageSize(0, 50) || ValidImageSize(100, -1) {
		t.Fatal("ValidImageSize mismatch")
	}

	r := Rect{X: 10, Y: 20, W: 100, H: 50}
	if !r.valid() {
		t.Fatal("valid rect rejected")
	}
	if !r.Contains(10, 20) || !r.Contains(109.9, 69.9) {
		t.Fatal("interior points not contained")
	}
	if r.Contains(110, 20) || r.Contains(10, 70) || r.Contains(9.9, 20) || r.Contains(10, 19.9) {
		t.Fatal("boundary/outside points falsely contained")
	}
	if r.Contains(nan, 30) || r.Contains(30, posInf) {
		t.Fatal("non-finite point contained")
	}
	for _, bad := range []Rect{
		{X: nan, Y: 0, W: 10, H: 10},
		{X: 0, Y: posInf, W: 10, H: 10},
		{X: 0, Y: 0, W: 0, H: 10},
		{X: 0, Y: 0, W: 10, H: -1},
		{X: 0, Y: 0, W: posInf, H: 10},
	} {
		if bad.valid() || bad.Contains(1, 1) {
			t.Fatalf("invalid rect %+v treated as valid", bad)
		}
	}
}

func TestFitZoomPanClampingInvariants(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	if got := fittedScale(0, 100, 800, 600); got != 1 {
		t.Fatalf("zero image width fit = %v, want 1", got)
	}
	if got := fittedScale(800, 600, nan, 600); got != 1 {
		t.Fatalf("NaN stage width fit = %v, want 1", got)
	}
	if got := fittedScale(64, 64, 800, 600); got != 1 {
		t.Fatalf("small image upscaled to %v, want 1", got)
	}
	if got := fittedScale(1600, 1000, 800, 600); !almostEqual32(got, 0.5, 1e-6) {
		t.Fatalf("1600x1000 in 800x600 fit = %v, want 0.5", got)
	}
	if got := fittedScale(1000, 2000, 800, 500); !almostEqual32(got, 0.25, 1e-6) {
		t.Fatalf("1000x2000 in 800x500 fit = %v, want 0.25", got)
	}
	// Underflow to zero falls back safely to 1.
	if got := fittedScale(1e38, 1e38, 1e-38, 1e-38); got != 1 {
		t.Fatalf("underflow fit = %v, want 1", got)
	}
	// Overflow on one axis still respects finite ratio on the other axis.
	if got := fittedScale(1e-38, 1000, 1000, 500); !almostEqual32(got, 0.5, 1e-6) {
		t.Fatalf("mixed overflow fit = %v, want 0.5", got)
	}

	// Non-reversing zoom clamp outside manual [0.1, 8.0].
	if got := clampZoom(0.03, 0.05); got != 0.05 {
		t.Fatalf("clampZoom below floor reversed: %v", got)
	}
	if got := clampZoom(0.075, 0.05); !almostEqual32(got, 0.075, 1e-6) {
		t.Fatalf("clampZoom step toward floor jumped: %v", got)
	}
	if got := clampZoom(18, 12); got != 12 {
		t.Fatalf("clampZoom above ceiling reversed: %v", got)
	}
	if got := clampZoom(9, 12); got != 9 {
		t.Fatalf("clampZoom step down from above ceiling jumped: %v", got)
	}
	if got := clampZoom(nan, 2); got != 2 {
		t.Fatalf("clampZoom(NaN, 2) = %v, want 2", got)
	}
	if got := clampZoom(posInf, 1); got != maxManualScale {
		t.Fatalf("clampZoom(+Inf, 1) = %v, want %v", got, maxManualScale)
	}
	if got := clampZoom(negInf, 1); got != minManualScale {
		t.Fatalf("clampZoom(-Inf, 1) = %v, want %v", got, minManualScale)
	}
	if got := clampZoom(2, nan); got != 2 {
		t.Fatalf("clampZoom(2, NaN) = %v, want 2", got)
	}

	// Pan clamping.
	if got := clampPanAxis(50, 400, 800); got != 0 {
		t.Fatalf("fitting image panned: %v", got)
	}
	if got := clampPanAxis(nan, 1200, 800); got != 0 {
		t.Fatalf("NaN pan = %v, want 0", got)
	}
	if got := clampPanAxis(posInf, 1200, 800); got != 200 {
		t.Fatalf("+Inf pan = %v, want 200", got)
	}
	if got := clampPanAxis(negInf, 1200, 800); got != -200 {
		t.Fatalf("-Inf pan = %v, want -200", got)
	}
	if got := clampPanAxis(50, posInf, 800); got != 0 {
		t.Fatalf("+Inf image span pan = %v, want 0", got)
	}
	if got := clampPanAxis(50, 1200, 0); got != 0 {
		t.Fatalf("zero stage span pan = %v, want 0", got)
	}
	if got := clampPanAxis(120, 1200, 800); got != 120 {
		t.Fatalf("interior pan altered: %v", got)
	}
	// Very tiny delta where (imgSpan - stageSpan)*0.5 underflows to 0.
	if got := clampPanAxis(1, 1+1e-38, 1); got != 0 {
		t.Fatalf("underflow limit pan = %v, want 0", got)
	}
}

func TestLifecycleOpenCloseInvalidateAndUpgrade(t *testing.T) {
	var s State
	if s.IsOpen() || s.EffectiveScale() != 1 || !s.IsFitted() {
		t.Fatal("zero state unexpected")
	}
	key1 := s.InstanceKey()
	if key1 == "" || s.InstanceKey() != key1 {
		t.Fatalf("InstanceKey unstable: %q", key1)
	}

	// Closed commands are safe no-ops.
	s.Fit()
	s.ZoomIn()
	s.ZoomOut()
	s.ActualSize()
	if s.Invalidate(Origin{Item: "a"}) {
		t.Fatal("Invalidate closed state succeeded")
	}

	bigOrigin := Origin{
		Window: strings.Repeat("w", 128),
		Source: strings.Repeat("s", 128),
		Item:   strings.Repeat("i", 128),
	}
	req := s.Open(bigOrigin)
	if !s.IsOpen() || !s.IsCurrent(req.Generation) || s.Request() != req || req.Generation == 0 {
		t.Fatalf("unexpected open state: open=%v req=%+v", s.IsOpen(), s.Request())
	}

	// Stale generation and mismatched origin rejected.
	if s.ApplyUpgrade(Request{Origin: bigOrigin, Generation: req.Generation - 1}, bigOrigin, 400, 250, 1600, 1000) {
		t.Fatal("accepted stale generation")
	}
	if s.ApplyUpgrade(req, Origin{Item: "other"}, 400, 250, 1600, 1000) {
		t.Fatal("accepted mismatched origin")
	}
	if s.Invalidate(Origin{Item: "other"}) || !s.IsOpen() {
		t.Fatal("wrong origin invalidated state")
	}

	// Layout preview, enter custom zoom, then progressively upgrade resolution.
	layout := s.ResolveStage(StageInput{WindowW: 1000, WindowH: 720, ImageW: 400, ImageH: 250, HasImage: true})
	if !layout.HasImage || layout.FitScale != 1 {
		t.Fatalf("preview layout unexpected: %+v", layout)
	}
	s.ActualSize()
	s.ZoomIn()
	beforeW := 400 * s.EffectiveScale()
	if !s.ApplyUpgrade(req, bigOrigin, 400, 250, 1600, 1000) {
		t.Fatal("valid upgrade rejected")
	}
	afterW := 1600 * s.EffectiveScale()
	if !almostEqual32(beforeW, afterW, 0.01) {
		t.Fatalf("upgrade jumped on-screen width: %v -> %v", beforeW, afterW)
	}

	// Overflowing ratio in ApplyUpgrade leaves existing scale finite.
	prevScale := s.EffectiveScale()
	if !s.ApplyUpgrade(req, bigOrigin, 1e38, 100, 1e-38, 100) {
		t.Fatal("valid request rejected on extreme dims")
	}
	if s.EffectiveScale() != prevScale {
		t.Fatalf("overflow upgrade mutated scale: %v -> %v", prevScale, s.EffectiveScale())
	}

	// Fit-mode upgrade invalidates cached fit scale so pre-layout zoom uses fresh bounds.
	s.Fit()
	_ = s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 40, ImageH: 25, HasImage: true})
	if !s.ApplyUpgrade(req, bigOrigin, 40, 25, 1600, 1000) {
		t.Fatal("fit upgrade rejected")
	}
	s.ZoomIn()
	layout = s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 1600, ImageH: 1000, HasImage: true})
	if !almostEqual32(1600*layout.Scale, (800-48)*1.5, 0.05) {
		t.Fatalf("queued zoom after fit upgrade yielded %v DIPs", 1600*layout.Scale)
	}

	// Invalidate closes, clears retained origin strings, and advances generation.
	if !s.Invalidate(bigOrigin) || s.IsOpen() {
		t.Fatal("matching Invalidate failed")
	}
	if s.Request().Origin != (Origin{}) {
		t.Fatalf("Close retained stale origin strings: %+v", s.Request().Origin)
	}
	if s.Request().Generation <= req.Generation {
		t.Fatal("Close did not advance generation")
	}
	if s.ApplyUpgrade(req, bigOrigin, 1600, 1000, 2400, 1500) {
		t.Fatal("closed state accepted stale upgrade")
	}
}

func TestPendingQueueBoundsAndCoalescing(t *testing.T) {
	// Deterministic regression: 64 zoom-ins followed by 1 zoom-out on fit scale 1
	// saturates the ceiling (8.0) and then steps down once to 8.0 / 1.5 = 5.3333335.
	var s State
	s.Open(Origin{Item: "saturated-fifo"})
	for range maxPendingActions {
		s.ZoomIn()
	}
	s.ZoomOut()
	if int(s.pendingLen) != maxPendingActions {
		t.Fatalf("saturated FIFO length = %d, want %d", s.pendingLen, maxPendingActions)
	}
	layout := s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 400, ImageH: 300, HasImage: true})
	want := float32(maxManualScale / zoomStepFactor)
	if !almostEqual32(layout.Scale, want, 1e-5) || s.pendingLen != 0 {
		t.Fatalf("64 zoom-ins + 1 zoom-out yielded scale=%v (want %v), pendingLen=%d", layout.Scale, want, s.pendingLen)
	}

	// ActualSize supersedes a saturated queue cleanly.
	var s2 State
	s2.Open(Origin{Item: "queued-actual"})
	for range maxPendingActions + 16 {
		s2.ZoomIn()
	}
	s2.ActualSize()
	if !s2.pendingActual || s2.pendingLen != 0 {
		t.Fatalf("saturated ActualSize did not compact queue: actual=%v len=%d", s2.pendingActual, s2.pendingLen)
	}
	layout = s2.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 1600, ImageH: 1000, HasImage: true})
	if layout.Scale != 1 || s2.pendingActual || s2.pendingLen != 0 {
		t.Fatalf("after ResolveStage: scale=%v actual=%v pendingLen=%d", layout.Scale, s2.pendingActual, s2.pendingLen)
	}

	// Relative steps after ActualSize (including overflowing pairs) retain the initial 1:1 anchor.
	var s3 State
	s3.Open(Origin{Item: "actual-plus-pairs"})
	s3.ActualSize()
	for range maxPendingActions {
		s3.ZoomIn()
		s3.ZoomOut()
	}
	layout = s3.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 1600, ImageH: 1000, HasImage: true})
	if !almostEqual32(layout.Scale, 1, 1e-4) {
		t.Fatalf("ActualSize + %d zoom pairs yielded scale=%v, want 1", maxPendingActions, layout.Scale)
	}
}

func TestCaptionClearanceFlightAndThumbnailMetrics(t *testing.T) {
	var s State
	s.Open(Origin{Item: "tall"})

	// Two-line footer (title+metadata AND caption) reserves bottom clearance above footer.
	layout := s.ResolveStage(StageInput{
		WindowW: 900, WindowH: 640,
		ImageW: 800, ImageH: 1200, HasImage: true,
		HasTitle: true, HasMetadata: true, HasCaption: true,
	})
	if !layout.HasFooter {
		t.Fatal("expected HasFooter")
	}
	// Footer top = 640 - 12 - 56 = 572; fitted image bottom must be <= 572 - 16 = 556.
	imgBottom := layout.CenterY + layout.FitH*0.5
	if imgBottom > 556.01 {
		t.Fatalf("fitted image bottom %.2f overlapped footer clearance 556", imgBottom)
	}

	// HideCaption strips title/caption/metadata but keeps status footer when loading or errored.
	hiddenCaption := s.ResolveStage(StageInput{
		WindowW: 500, WindowH: 600,
		ImageW: 800, ImageH: 600, HasImage: true,
		HasTitle: true, HasCaption: true, HasMetadata: true, HasError: true,
		HideCaption: true,
	})
	if !hiddenCaption.HasFooter || hiddenCaption.FooterPadY != 8 {
		t.Fatalf("narrow HideCaption with error unexpected: %+v", hiddenCaption)
	}

	// Non-finite window dimensions normalize safely.
	nan := float32(math.NaN())
	badWin := s.ResolveStage(StageInput{WindowW: nan, WindowH: -50, ImageW: nan, ImageH: 100, HasImage: true})
	if badWin.HasImage || badWin.WindowW != 1 || badWin.WindowH != 1 || badWin.Scale != 1 {
		t.Fatalf("non-finite stage input not normalized: %+v", badWin)
	}

	// ImageOverflows and ImageRect.
	if layout.ImageOverflows(layout.FitW, layout.FitH) {
		t.Fatal("fitted image reported overflow")
	}
	if !layout.ImageOverflows(layout.FitW*3, layout.FitH) {
		t.Fatal("zoomed image did not report overflow")
	}
	if (StageLayout{}).ImageOverflows(100, 100) {
		t.Fatal("invalid stage layout reported overflow")
	}
	rect := layout.ImageRect(nan, -10, nan, 5)
	if rect.W != 0 || rect.H != 0 || !isFinite(rect.X) || !isFinite(rect.Y) {
		t.Fatalf("ImageRect did not sanitize non-finite inputs: %+v", rect)
	}

	// FlightMotion with valid trigger vs invalid trigger / invalid layout.
	fm := layout.FlightMotion(layout.FitW, layout.FitH, 0, 0, Rect{X: 40, Y: 50, W: 240, H: 156})
	if !fm.HasTrigger || fm.EnterScale < minFlightScale || fm.EnterScale > maxFlightScale || fm.ExitScale < minFlightScale || fm.ExitScale > maxFlightScale {
		t.Fatalf("FlightMotion unexpected: %+v", fm)
	}
	if bad := layout.FlightMotion(layout.FitW, layout.FitH, 0, 0, Rect{X: 0, Y: 0, W: 0, H: 100}); bad.HasTrigger {
		t.Fatalf("invalid trigger produced flight: %+v", bad)
	}
	if bad := (StageLayout{CenterX: nan, FitW: 100, FitH: 100}).FlightMotion(100, 100, 0, 0, Rect{X: 0, Y: 0, W: 50, H: 50}); bad.HasTrigger {
		t.Fatalf("NaN stage center produced flight: %+v", bad)
	}
	if bad := layout.FlightMotion(layout.FitW, layout.FitH, 0, 0, Rect{X: 3e38, Y: 0, W: 3e38, H: 100}); bad.HasTrigger {
		t.Fatalf("overflow trigger produced non-finite flight: %+v", bad)
	}
	if bad := layout.FlightMotion(layout.FitW, layout.FitH, 0, 0, Rect{X: -400, Y: 100, W: 100, H: 60}); bad.HasTrigger {
		t.Fatalf("offscreen trigger produced flight: %+v", bad)
	}

	// ThumbnailMetrics with valid and non-finite dimensions.
	tw, th, tr := ThumbnailMetrics(nan, float32(math.Inf(-1)), -2, 8)
	if tw != 240 || th != 156 || tr != 8 {
		t.Fatalf("ThumbnailMetrics defaults = (%v,%v,%v), want (240,156,8)", tw, th, tr)
	}
	tw, th, tr = ThumbnailMetrics(320, 200, 12, nan)
	if tw != 320 || th != 200 || tr != 12 {
		t.Fatalf("ThumbnailMetrics custom = (%v,%v,%v), want (320,200,12)", tw, th, tr)
	}
}

func TestPaintLifecycleAndNonMonotonicClock(t *testing.T) {
	var s State
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	exitDur := 210 * time.Millisecond

	if s.NeedsPaintLayer(t0, exitDur) {
		t.Fatal("idle closed viewer needed paint layer")
	}
	if step := s.AdvancePaint(t0, false, false, exitDur); step.Action != PaintNone {
		t.Fatalf("idle AdvancePaint = %+v, want PaintNone", step)
	}

	origin := Origin{Window: "w", Source: "s", Item: "i"}
	req := s.Open(origin)
	step := s.AdvancePaint(t0, false, false, exitDur)
	if step.Action != PaintOpen || step.Generation != req.Generation || !step.NeedInvalidate || step.ReduceMotion {
		t.Fatalf("first open AdvancePaint = %+v", step)
	}
	if !s.PaintedOpen() || !s.IsThumbnailLifted(true, false, origin) || s.IsThumbnailLifted(true, false, Origin{}) {
		t.Fatal("lifted state mismatch while painted open")
	}
	if !s.IsThumbnailLifted(true, true, Origin{}) {
		t.Fatal("same trigger handle should be lifted even with empty origin")
	}

	// Suspending painted viewer invalidates once and preserves generation for calm restore.
	if !s.SuspendPaint() || s.SuspendPaint() {
		t.Fatal("SuspendPaint invalidation flag mismatch")
	}
	restored := s.AdvancePaint(t0.Add(time.Second), false, false, exitDur)
	if restored.Action != PaintOpen || !restored.ReduceMotion || !restored.NeedInvalidate {
		t.Fatalf("returning to same generation did not suppress opening flight: %+v", restored)
	}

	// Window hidden clears active gesture.
	s.PointerDown(100, 100, 1, false)
	if !s.DragActive() {
		t.Fatal("drag did not start")
	}
	s.AdvancePaint(t0.Add(2*time.Second), false, true, exitDur)
	if s.DragActive() {
		t.Fatal("hidden window did not reset drag")
	}

	// Dismiss with normal motion enters PaintExitFlight for exitDur.
	s.Dismiss()
	tClose := t0.Add(3 * time.Second)
	exit1 := s.AdvancePaint(tClose, false, false, exitDur)
	if exit1.Action != PaintExitFlight || exit1.Generation != req.Generation {
		t.Fatalf("first exit frame = %+v", exit1)
	}
	if !s.NeedsPaintLayer(tClose.Add(100*time.Millisecond), exitDur) {
		t.Fatal("mid-exit should need paint layer")
	}
	// Non-monotonic backwards clock jump expires exit cleanly instead of sticking.
	if s.NeedsPaintLayer(tClose.Add(-time.Second), exitDur) {
		t.Fatal("backwards clock jump kept exit flight stuck")
	}
	if step := s.AdvancePaint(tClose.Add(-time.Second), false, false, exitDur); step.Action != PaintNone {
		t.Fatalf("after backwards jump: %+v", step)
	}

	// Dismiss with reduceMotion or non-positive exitDur settles immediately.
	s.Open(origin)
	s.AdvancePaint(tClose, false, false, exitDur)
	s.Dismiss()
	if step := s.AdvancePaint(tClose, true, false, exitDur); step.Action != PaintNone {
		t.Fatalf("reduced-motion dismiss did not settle immediately: %+v", step)
	}
	s.Open(origin)
	s.AdvancePaint(tClose, false, false, exitDur)
	s.Dismiss()
	if step := s.AdvancePaint(tClose, false, false, 0); step.Action != PaintNone {
		t.Fatalf("zero exitDuration did not settle immediately: %+v", step)
	}
	// Dismissing mid-exit when reduceMotion turns on immediately stops exit.
	s.Open(origin)
	s.AdvancePaint(tClose, false, false, exitDur)
	s.Dismiss()
	_ = s.AdvancePaint(tClose, false, false, exitDur)
	if step := s.AdvancePaint(tClose.Add(50*time.Millisecond), true, false, exitDur); step.Action != PaintNone {
		t.Fatalf("mid-exit reduceMotion did not settle: %+v", step)
	}
}

func TestApplyUpgradeClearsLastFitScaleInCustomAndHeightChange(t *testing.T) {
	var s State
	origin := Origin{Item: "hero"}
	req := s.Open(origin)
	_ = s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 40, ImageH: 25, HasImage: true})
	// Enter custom zoom, then upgrade image dimensions, then Fit() + ZoomIn() before next ResolveStage.
	s.ZoomIn()
	if !s.ApplyUpgrade(req, origin, 40, 25, 1600, 1000) {
		t.Fatal("ApplyUpgrade rejected valid custom-zoom upgrade")
	}
	s.Fit()
	s.ZoomIn()
	layout := s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 1600, ImageH: 1000, HasImage: true})
	wantW := (800 - 48) * float32(1.5)
	if !almostEqual32(1600*layout.Scale, wantW, 0.05) {
		t.Fatalf("ZoomIn after custom-mode upgrade + Fit yielded %.2f DIPs, want %.2f", 1600*layout.Scale, wantW)
	}

	// Same width but different height in custom zoom must also invalidate lastFitScale.
	_ = s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 400, ImageH: 200, HasImage: true})
	s.ZoomIn()
	if !s.ApplyUpgrade(req, origin, 400, 200, 400, 1600) {
		t.Fatal("ApplyUpgrade rejected valid height-only upgrade")
	}
	s.Fit()
	s.ZoomIn()
	layout = s.ResolveStage(StageInput{WindowW: 800, WindowH: 600, ImageW: 400, ImageH: 1600, HasImage: true})
	wantFitH := layout.FitH * 1.5
	if !almostEqual32(1600*layout.Scale, wantFitH, 0.05) {
		t.Fatalf("ZoomIn after height-only upgrade + Fit yielded %.2f DIPs tall, want %.2f", 1600*layout.Scale, wantFitH)
	}
}

func TestInstanceKeyAcrossMountOrderAndReopen(t *testing.T) {
	var early, late State
	earlyKey := early.InstanceKey()
	origin := Origin{Item: "same"}
	first := early.Open(origin)
	second := late.Open(origin)
	lateKey := late.InstanceKey()
	if earlyKey == "" || lateKey == "" || earlyKey == lateKey || first.Generation == second.Generation {
		t.Fatalf("shared identity for two viewers: keys %q, %q, requests %v, %v", earlyKey, lateKey, first, second)
	}
	early.Dismiss()
	late.Dismiss()
	early.Open(origin)
	late.Open(origin)
	if early.InstanceKey() != earlyKey || late.InstanceKey() != lateKey || early.IsCurrent(first.Generation) || late.IsCurrent(second.Generation) {
		t.Fatal("reopening must retain viewer identity and retire both requests")
	}
}
