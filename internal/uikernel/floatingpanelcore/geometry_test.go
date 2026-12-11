package floatingpanelcore

import (
	"math"
	"testing"
)

func TestEvaluateAnchorMatrix(t *testing.T) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	last := AnchorSnapshot{
		Bounds:  Rect{X: 100, Y: 80, W: 90, H: 30},
		WindowW: 600,
		WindowH: 400,
	}

	// Unbound centered session stays visible when allowUnbound and last is zero.
	got := EvaluateAnchor(false, false, false, true, AnchorSnapshot{}, AnchorSnapshot{})
	if got.Status != AnchorVisible || got.Snapshot != (AnchorSnapshot{}) {
		t.Fatalf("unbound initial centered = %+v, want AnchorVisible", got)
	}

	// Previously visible anchor disappearing becomes unavailable even when allowUnbound.
	got = EvaluateAnchor(false, false, false, true, AnchorSnapshot{}, last)
	if got.Status != AnchorUnavailable {
		t.Fatalf("vanished anchor = %+v, want AnchorUnavailable", got)
	}

	// Invalid owner never allowed even with zero last.
	got = EvaluateAnchor(false, false, false, false, AnchorSnapshot{}, AnchorSnapshot{})
	if got.Status != AnchorUnavailable {
		t.Fatalf("invalid owner = %+v, want AnchorUnavailable", got)
	}

	// Disabled target is always unavailable.
	got = EvaluateAnchor(true, true, true, true, last, last)
	if got.Status != AnchorUnavailable {
		t.Fatalf("disabled anchor = %+v, want AnchorUnavailable", got)
	}

	// Non-finite coordinates or viewport fail closed.
	for _, bad := range []AnchorSnapshot{
		{Bounds: Rect{X: nan, Y: 0, W: 10, H: 10}, WindowW: 600, WindowH: 400},
		{Bounds: Rect{X: 0, Y: posInf, W: 10, H: 10}, WindowW: 600, WindowH: 400},
		{Bounds: Rect{X: 0, Y: 0, W: negInf, H: 10}, WindowW: 600, WindowH: 400},
		{Bounds: Rect{X: 0, Y: 0, W: 10, H: nan}, WindowW: 600, WindowH: 400},
		{Bounds: Rect{X: 0, Y: 0, W: 10, H: 10}, WindowW: nan, WindowH: 400},
		{Bounds: Rect{X: 0, Y: 0, W: 10, H: 10}, WindowW: 600, WindowH: posInf},
	} {
		got = EvaluateAnchor(true, false, true, true, bad, last)
		if got.Status != AnchorUnavailable {
			t.Errorf("non-finite %+v: status=%v, want AnchorUnavailable", bad, got.Status)
		}
	}

	// In-view target returns AnchorVisible with snapshot.
	got = EvaluateAnchor(true, false, true, true, last, AnchorSnapshot{})
	if got.Status != AnchorVisible || got.Snapshot != last {
		t.Fatalf("in-view = %+v, want AnchorVisible with %+v", got, last)
	}

	// Out-of-view with no previous snapshot is unavailable.
	got = EvaluateAnchor(true, false, false, true, last, AnchorSnapshot{})
	if got.Status != AnchorUnavailable {
		t.Fatalf("out-of-view without last = %+v, want AnchorUnavailable", got)
	}

	// Out-of-view with zero size is unavailable.
	zeroW := AnchorSnapshot{Bounds: Rect{X: 700, Y: 80, W: 0, H: 30}, WindowW: 500, WindowH: 400}
	got = EvaluateAnchor(true, false, false, true, zeroW, last)
	if got.Status != AnchorUnavailable {
		t.Fatalf("zero-width out-of-view = %+v, want AnchorUnavailable", got)
	}

	// Scrolled away without shrinking viewport is unavailable.
	scrolled := AnchorSnapshot{Bounds: Rect{X: 100, Y: 500, W: 90, H: 30}, WindowW: 600, WindowH: 400}
	got = EvaluateAnchor(true, false, false, true, scrolled, last)
	if got.Status != AnchorUnavailable {
		t.Fatalf("scrolled out-of-view = %+v, want AnchorUnavailable", got)
	}

	// Clipped inside container while still inside viewport is unavailable.
	clipped := AnchorSnapshot{Bounds: Rect{X: 100, Y: 80, W: 90, H: 30}, WindowW: 500, WindowH: 300}
	got = EvaluateAnchor(true, false, false, true, clipped, last)
	if got.Status != AnchorUnavailable {
		t.Fatalf("clipped inside viewport = %+v, want AnchorUnavailable", got)
	}

	// Window shrink pushing anchor past right/bottom edge requests margin check.
	shrunk := AnchorSnapshot{Bounds: Rect{X: 350, Y: 320, W: 90, H: 30}, WindowW: 320, WindowH: 300}
	got = EvaluateAnchor(true, false, false, true, shrunk, last)
	if got.Status != AnchorNeedsMarginCheck || got.RightMargin != 120 || got.BottomMargin != 50 || got.Snapshot != shrunk {
		t.Fatalf("shrunk viewport = %+v, want AnchorNeedsMarginCheck(120, 50)", got)
	}

	// Margin calculation clamps float32 overflow safely to MaxFloat32.
	huge := AnchorSnapshot{Bounds: Rect{X: math.MaxFloat32, Y: math.MaxFloat32, W: math.MaxFloat32, H: math.MaxFloat32}, WindowW: 100, WindowH: 100}
	got = EvaluateAnchor(true, false, false, true, huge, last)
	if got.Status != AnchorNeedsMarginCheck || got.RightMargin != math.MaxFloat32 || got.BottomMargin != math.MaxFloat32 {
		t.Fatalf("huge margin clamp = %+v, want MaxFloat32 margins", got)
	}
}

func TestResolveLayoutCenteredAnchoredAndRTL(t *testing.T) {
	// Centered when anchor is empty or non-finite.
	centered := ResolveLayout(LayoutInput{
		WindowW:        600,
		WindowH:        400,
		RequestedWidth: 220,
		MeasuredHeight: 150,
	})
	if centered.HasAnchor || centered.PanelW != 220 || centered.PanelX != 190 || centered.MorphDX != 0 || centered.MorphDY != 8 {
		t.Fatalf("centered layout = %+v", centered)
	}

	// Non-positive/non-finite viewport and width/height fall back to defaults.
	nan := float32(math.NaN())
	inf := float32(math.Inf(1))
	fallback := ResolveLayout(LayoutInput{
		WindowW:        nan,
		WindowH:        -10,
		RequestedWidth: inf,
		MeasuredHeight: nan,
		Anchor:         Rect{X: nan, Y: 10, W: 50, H: 20},
	})
	if fallback.HasAnchor || fallback.PanelW != 360 || fallback.MaxAvailH != 456 || fallback.EdgeMarginY != 12 {
		t.Fatalf("fallback layout = %+v", fallback)
	}

	// PlacementBelow flips above when bottom room is tighter than above room.
	flippedAbove := ResolveLayout(LayoutInput{
		WindowW:        640,
		WindowH:        450,
		RequestedWidth: 360,
		MeasuredHeight: 200,
		Anchor:         Rect{X: 28, Y: 300, W: 100, H: 34},
		Placement:      PlacementBelow,
	})
	if !flippedAbove.PlaceAbove || !flippedAbove.HasAnchor || flippedAbove.TopGap != 0 || flippedAbove.BottomGap <= 0 {
		t.Fatalf("expected flip above, got %+v", flippedAbove)
	}

	// PlacementAbove flips below when top room is tighter than below room.
	flippedBelow := ResolveLayout(LayoutInput{
		WindowW:        640,
		WindowH:        450,
		RequestedWidth: 360,
		MeasuredHeight: 200,
		Anchor:         Rect{X: 28, Y: 40, W: 100, H: 34},
		Placement:      PlacementAbove,
	})
	if flippedBelow.PlaceAbove || !flippedBelow.HasAnchor || flippedBelow.TopGap <= 0 || flippedBelow.BottomGap != 0 {
		t.Fatalf("expected flip below, got %+v", flippedBelow)
	}

	// PlacementAbove stays above when above has room.
	stayedAbove := ResolveLayout(LayoutInput{
		WindowW:        640,
		WindowH:        500,
		RequestedWidth: 360,
		MeasuredHeight: 160,
		Anchor:         Rect{X: 24, Y: 420, W: 180, H: 34},
		Placement:      PlacementAbove,
	})
	if !stayedAbove.PlaceAbove || stayedAbove.BottomGap != (500-12)-(420-8) || stayedAbove.MorphDY <= 0 {
		t.Fatalf("expected stay above with downward morph toward anchor, got %+v", stayedAbove)
	}

	// PlacementEnd: LTR prefers right, falls back to left, falls back vertically when tight.
	endRight := ResolveLayout(LayoutInput{
		WindowW: 840, WindowH: 560, RequestedWidth: 300, MeasuredHeight: 180,
		Anchor: Rect{X: 40, Y: 100, W: 200, H: 32}, Placement: PlacementEnd,
	})
	if endRight.PanelX != 248 || endRight.PlaceAbove {
		t.Fatalf("endRight = %+v, want PanelX=248", endRight)
	}

	endLeftFallback := ResolveLayout(LayoutInput{
		WindowW: 840, WindowH: 560, RequestedWidth: 300, MeasuredHeight: 180,
		Anchor: Rect{X: 600, Y: 100, W: 200, H: 32}, Placement: PlacementEnd,
	})
	if endLeftFallback.PanelX != 292 || endLeftFallback.PlaceAbove {
		t.Fatalf("endLeftFallback = %+v, want PanelX=292", endLeftFallback)
	}

	endVerticalFallback := ResolveLayout(LayoutInput{
		WindowW: 400, WindowH: 560, RequestedWidth: 300, MeasuredHeight: 180,
		Anchor: Rect{X: 100, Y: 100, W: 200, H: 32}, Placement: PlacementEnd,
	})
	if endVerticalFallback.TopGap != (100+32+8)-12 {
		t.Fatalf("endVerticalFallback = %+v, want vertical below anchor", endVerticalFallback)
	}

	// RTL symmetry for PlacementBelow and PlacementEnd.
	rtlBelow := ResolveLayout(LayoutInput{
		WindowW: 860, WindowH: 400, RequestedWidth: 220, MeasuredHeight: 120,
		Anchor: Rect{X: 360, Y: 28, W: 100, H: 34}, Placement: PlacementBelow, RTL: true,
	})
	if rtlBelow.PanelX+rtlBelow.PanelW != 460 {
		t.Fatalf("rtlBelow right edge = %v, want 460", rtlBelow.PanelX+rtlBelow.PanelW)
	}

	rtlEnd := ResolveLayout(LayoutInput{
		WindowW: 860, WindowH: 400, RequestedWidth: 220, MeasuredHeight: 120,
		Anchor: Rect{X: 360, Y: 28, W: 100, H: 34}, Placement: PlacementEnd, RTL: true,
	})
	if rtlEnd.PanelX+rtlEnd.PanelW != 352 {
		t.Fatalf("rtlEnd right edge = %v, want 352", rtlEnd.PanelX+rtlEnd.PanelW)
	}

	// RTL PlacementEnd falls back to right side when left lacks room.
	rtlEndRightFallback := ResolveLayout(LayoutInput{
		WindowW: 860, WindowH: 400, RequestedWidth: 220, MeasuredHeight: 120,
		Anchor: Rect{X: 40, Y: 28, W: 100, H: 34}, Placement: PlacementEnd, RTL: true,
	})
	if rtlEndRightFallback.PanelX != 148 {
		t.Fatalf("rtlEndRightFallback PanelX = %v, want 148", rtlEndRightFallback.PanelX)
	}

	// Tiny viewport clamps panel cleanly inside [0, winW].
	tiny := ResolveLayout(LayoutInput{
		WindowW: 20, WindowH: 200, RequestedWidth: 360, MeasuredHeight: 196,
	})
	if tiny.PanelW <= 0 || tiny.PanelX < 0 || tiny.PanelX+tiny.PanelW > 20 {
		t.Fatalf("tiny viewport overflowed: %+v", tiny)
	}
}

func TestResolveLayoutFloat32BoundariesAndOverflowFallbacks(t *testing.T) {
	// Exact float32 horizontal PlacementEnd boundary:
	// winW=640, panelW=220, anchor X=360, W=float32(40.000004).
	// In IEEE float32, 360 + 40.000004 rounds to 400, so right edge = 408 + 220 = 628 == 640 - 12.
	w := float32(40.000004)
	ltrBoundary := ResolveLayout(LayoutInput{
		WindowW:        640,
		WindowH:        480,
		RequestedWidth: 220,
		MeasuredHeight: 160,
		Anchor:         Rect{X: 360, Y: 80, W: w, H: 32},
		Placement:      PlacementEnd,
		RTL:            false,
	})
	if ltrBoundary.PanelX != 408 || ltrBoundary.PlaceAbove {
		t.Fatalf("LTR float32 boundary = %+v, want PanelX=408 (fits right)", ltrBoundary)
	}

	// Exact RTL mirror of the same float32 boundary: mirrored anchor X = 640 - (360 + w) = 240.
	rtlBoundary := ResolveLayout(LayoutInput{
		WindowW:        640,
		WindowH:        480,
		RequestedWidth: 220,
		MeasuredHeight: 160,
		Anchor:         Rect{X: 640 - (360 + w), Y: 80, W: w, H: 32},
		Placement:      PlacementEnd,
		RTL:            true,
	})
	if rtlBoundary.PanelX != 12 || rtlBoundary.PlaceAbove {
		t.Fatalf("RTL float32 boundary mirror = %+v, want PanelX=12 (fits left)", rtlBoundary)
	}

	// Exact float32 vertical PlacementBelow boundary:
	// winH=640, estH=220, anchor Y=360, H=float32(40.000004) -> belowY=408, belowRoom=220 >= 220.
	vertBoundary := ResolveLayout(LayoutInput{
		WindowW:        640,
		WindowH:        640,
		RequestedWidth: 220,
		MeasuredHeight: 220,
		Anchor:         Rect{X: 40, Y: 360, W: 100, H: w},
		Placement:      PlacementBelow,
	})
	if vertBoundary.PlaceAbove || vertBoundary.TopGap != 396 {
		t.Fatalf("vertical float32 boundary = %+v, want below with TopGap=396", vertBoundary)
	}

	// Extreme finite float32 coordinates exercise the wide-precision overflow fallbacks
	// for horizontal right/left/none and vertical above/below paths without NaN/Inf.
	huge := float32(math.MaxFloat32)
	cases := []LayoutInput{
		// Overflowing rightX32, fitsLeft=true (left side selected in float64 fallback).
		{WindowW: 640, WindowH: 480, RequestedWidth: 220, MeasuredHeight: 160, Anchor: Rect{X: 300, Y: 80, W: huge, H: 32}, Placement: PlacementEnd},
		// Overflowing leftX32, fitsRight=true (right side selected in float64 fallback).
		{WindowW: huge, WindowH: 480, RequestedWidth: huge * 0.5, MeasuredHeight: 160, Anchor: Rect{X: -huge * 0.75, Y: 80, W: huge * 0.75, H: 32}, Placement: PlacementEnd},
		// Overflowing both sides, neither fits -> vertical fallback.
		{WindowW: 640, WindowH: 480, RequestedWidth: 220, MeasuredHeight: 160, Anchor: Rect{X: -huge, Y: 80, W: 100, H: 32}, Placement: PlacementEnd},
		// Vertical subtraction overflow in placeAbove bottomGap calculation.
		{WindowW: 640, WindowH: huge, RequestedWidth: 220, MeasuredHeight: 160, Anchor: Rect{X: 40, Y: -huge * 0.75, W: 100, H: 32}, Placement: PlacementAbove},
		// Vertical overflow: preferAbove=false, aboveRoom > belowRoom -> placeAbove=true.
		{WindowW: 640, WindowH: 480, RequestedWidth: 220, MeasuredHeight: 160, Anchor: Rect{X: 40, Y: huge, W: 100, H: huge}, Placement: PlacementBelow},
		// Vertical overflow: preferAbove=false, belowRoom >= estH -> placeAbove=false.
		{WindowW: 640, WindowH: huge, RequestedWidth: 220, MeasuredHeight: 160, Anchor: Rect{X: 40, Y: -huge, W: 100, H: 32}, Placement: PlacementBelow},
		// Vertical overflow: preferAbove=true, aboveRoom >= estH -> placeAbove=true.
		{WindowW: 640, WindowH: 480, RequestedWidth: 220, MeasuredHeight: 160, Anchor: Rect{X: 40, Y: huge, W: 100, H: huge}, Placement: PlacementAbove},
		// Vertical overflow: preferAbove=true, belowRoom > aboveRoom -> placeAbove=false.
		{WindowW: 640, WindowH: huge, RequestedWidth: 220, MeasuredHeight: 160, Anchor: Rect{X: 40, Y: -huge, W: 100, H: 32}, Placement: PlacementAbove},
		// RTL horizontal add/sub overflow.
		{WindowW: 640, WindowH: 480, RequestedWidth: 220, MeasuredHeight: 160, Anchor: Rect{X: huge, Y: 80, W: huge, H: 32}, Placement: PlacementBelow, RTL: true},
	}
	for i, tc := range cases {
		got := ResolveLayout(tc)
		for _, v := range []float32{got.PanelW, got.MaxAvailH, got.EdgeMarginY, got.PanelX, got.TopGap, got.BottomGap, got.MorphDX, got.MorphDY} {
			if math.IsNaN(float64(v)) || math.IsInf(float64(v), 0) {
				t.Fatalf("case %d produced non-finite value in %+v", i, got)
			}
		}
	}
}

func TestResolveChromeLayoutAndClampHelpers(t *testing.T) {
	bare := ResolveChromeLayout(ChromeInput{PanelWidth: 360})
	if bare.HasHeader || bare.AlignHeaderStart || bare.IconBoxSize != 28 || bare.IconSize != 14 ||
		bare.IconTopMargin != 0 || bare.IconUseCardRadius || bare.BodyPaddingTop != 16 ||
		bare.BodyPaddingBottom != 16 || bare.FooterPaddingHoriz != 16 {
		t.Fatalf("bare chrome = %+v", bare)
	}

	full := ResolveChromeLayout(ChromeInput{
		HasTitle: true, HasSubtitle: true, HasIcon: true, ShowCloseButton: true, HasFooter: true, PanelWidth: 94,
	})
	if !full.HasHeader || !full.AlignHeaderStart || full.IconBoxSize != 32 || full.IconSize != 15 ||
		full.IconTopMargin != 2 || !full.IconUseCardRadius || full.BodyPaddingTop != 6 ||
		full.BodyPaddingBottom != 14 || math.Abs(float64(full.FooterPaddingHoriz-9.4)) > 1e-5 {
		t.Fatalf("full chrome = %+v", full)
	}

	nonFinite := ResolveChromeLayout(ChromeInput{PanelWidth: float32(math.NaN())})
	if nonFinite.FooterPaddingHoriz != 0 {
		t.Fatalf("NaN panel width footer pad = %v, want 0", nonFinite.FooterPaddingHoriz)
	}

	// Direct boundary coverage for internal clamping helpers.
	if got := clampAxis32(5, 10, 4); got != 10 {
		t.Fatalf("clampAxis32 inverted bounds = %v, want 10", got)
	}
	if got := clampAxis32(float32(math.NaN()), 2, 5); got != 2 {
		t.Fatalf("clampAxis32(NaN) = %v, want 2", got)
	}
	if got := clampFloat64(math.NaN(), 2, 5); got != 2 {
		t.Fatalf("clampFloat64(NaN) = %v, want 2", got)
	}
	if got := clampNonNegFinite(math.NaN()); got != 0 {
		t.Fatalf("clampNonNegFinite(NaN) = %v, want 0", got)
	}
	if got := toFloat32(math.NaN()); got != 0 {
		t.Fatalf("toFloat32(NaN) = %v, want 0", got)
	}
	if got := toFloat32(math.Inf(1)); got != math.MaxFloat32 {
		t.Fatalf("toFloat32(+Inf) = %v, want MaxFloat32", got)
	}
	if got := toFloat32(math.Inf(-1)); got != -math.MaxFloat32 {
		t.Fatalf("toFloat32(-Inf) = %v, want -MaxFloat32", got)
	}
	ex, ey := exitMorphOffset(float32(math.NaN()), float32(math.Inf(1)))
	if ex != 0 || ey != 0 {
		t.Fatalf("exitMorphOffset(NaN, +Inf) = (%v, %v), want (0, 0)", ex, ey)
	}
	ex, ey = exitMorphOffset(18, -12)
	if math.Abs(float64(ex-8.1)) > 1e-4 || math.Abs(float64(ey+5.4)) > 1e-4 {
		t.Fatalf("exitMorphOffset(18, -12) = (%v, %v), want (8.1, -5.4)", ex, ey)
	}
}

func TestHotGeometryPathsZeroAllocs(t *testing.T) {
	in := LayoutInput{
		WindowW:        1280,
		WindowH:        720,
		RequestedWidth: 360,
		MeasuredHeight: 196,
		Anchor:         Rect{X: 240, Y: 120, W: 140, H: 32},
		Placement:      PlacementEnd,
		RTL:            false,
	}
	last := AnchorSnapshot{Bounds: in.Anchor, WindowW: 1280, WindowH: 720}
	now := AnchorSnapshot{Bounds: Rect{X: 900, Y: 600, W: 140, H: 32}, WindowW: 800, WindowH: 500}
	chromeIn := ChromeInput{HasTitle: true, HasSubtitle: true, HasIcon: true, HasFooter: true, PanelWidth: 360}

	var sinkLayout PanelLayout
	var sinkCheck AnchorCheckResult
	var sinkChrome ChromeLayout

	if allocs := testing.AllocsPerRun(200, func() {
		sinkLayout = ResolveLayout(in)
	}); allocs != 0 {
		t.Errorf("ResolveLayout allocated %.1f times/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		sinkCheck = EvaluateAnchor(true, false, false, true, now, last)
	}); allocs != 0 {
		t.Errorf("EvaluateAnchor allocated %.1f times/op, want 0", allocs)
	}
	if allocs := testing.AllocsPerRun(200, func() {
		sinkChrome = ResolveChromeLayout(chromeIn)
	}); allocs != 0 {
		t.Errorf("ResolveChromeLayout allocated %.1f times/op, want 0", allocs)
	}
	_, _, _ = sinkLayout, sinkCheck, sinkChrome
}
