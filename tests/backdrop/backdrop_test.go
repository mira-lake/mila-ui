package backdrop_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func backdropScheduled(h *testkit.Harness) bool {
	return h.FrameRequested() || h.Timers() > 0
}

func drainBackdropPacer(h *testkit.Harness) {
	if h.Timers() > 0 {
		h.Advance(40 * time.Millisecond)
	}
}

func renderBackdropEl(t *testing.T, mode theme.AppearanceMode, highContrast bool, opts backdrop.HexagonOptions, clicks *int) (*testkit.Harness, ui.Element) {
	t.Helper()
	var hexEl ui.Element
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		// Leave a 20-DIP outer margin so tests can verify strict clipping and pointer leave.
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(20),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			hexEl = backdrop.Hexagon(opts, func() {
				if clicks != nil {
					ui.Box().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Align(s.Center), s.Justify(s.Center),
					).Children(func() {
						ui.Button("Start").OnClick(func() {
							*clicks++
						})
					})
				}
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithAppearanceOptions(theme.AppearanceOptions{
		Mode:         mode,
		HighContrast: highContrast,
	}))
	return h, hexEl
}

func renderBackdrop(t *testing.T, mode theme.AppearanceMode, highContrast bool, opts backdrop.HexagonOptions, clicks *int) *testkit.Harness {
	t.Helper()
	h, _ := renderBackdropEl(t, mode, highContrast, opts, clicks)
	return h
}

func pixelDiffCount(a, b *image.RGBA) int {
	if a == nil || b == nil || a.Bounds() != b.Bounds() {
		return -1
	}
	diff := 0
	for i := 0; i < len(a.Pix); i += 4 {
		if a.Pix[i] != b.Pix[i] || a.Pix[i+1] != b.Pix[i+1] || a.Pix[i+2] != b.Pix[i+2] || a.Pix[i+3] != b.Pix[i+3] {
			diff++
		}
	}
	return diff
}

func pixelDiffInRect(a, b *image.RGBA, rect image.Rectangle) int {
	diff := 0
	bounds := rect.Intersect(a.Bounds()).Intersect(b.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				diff++
			}
		}
	}
	return diff
}

func nonUniformPixelsInRect(img *image.RGBA, rect image.Rectangle, bg color.RGBA) int {
	count := 0
	bounds := rect.Intersect(img.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			px := img.RGBAAt(x, y)
			if px.R != bg.R || px.G != bg.G || px.B != bg.B {
				count++
			}
		}
	}
	return count
}

func TestHexagonRendersAcrossAppearancesAndHighContrastIdle(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			h := renderBackdrop(t, mode, hc, backdrop.HexagonOptions{}, nil)
			img := h.SnapshotRGBA()
			corner := img.RGBAAt(0, 0)
			if nonUniformPixelsInRect(img, img.Bounds(), corner) == 0 {
				t.Fatalf("%s (hc=%v): expected visible honeycomb lines against canvas", mode, hc)
			}
			if backdropScheduled(h) {
				t.Fatalf("%s (hc=%v): resting backdrop must not request animation frames (frame=%v timers=%d)",
					mode, hc, h.FrameRequested(), h.Timers())
			}
		}
	}
}

func TestHexagonNoEdgeFadeClipsStrictlyInsideBounds(t *testing.T) {
	const pad = 20
	opts := backdrop.HexagonOptions{CellSize: 48, CellGap: 2, NoEdgeFade: true}
	h := renderBackdrop(t, theme.AppearanceDark, false, opts, nil)
	img := h.SnapshotRGBA()
	bg := img.RGBAAt(0, 0)
	b := img.Bounds()

	// Every pixel in the outer 20-DIP margin must stay untouched canvas color.
	margins := []image.Rectangle{
		image.Rect(0, 0, b.Max.X, pad),
		image.Rect(0, b.Max.Y-pad, b.Max.X, b.Max.Y),
		image.Rect(0, pad, pad, b.Max.Y-pad),
		image.Rect(b.Max.X-pad, pad, b.Max.X, b.Max.Y-pad),
	}
	for _, m := range margins {
		if leaked := nonUniformPixelsInRect(img, m, bg); leaked != 0 {
			t.Fatalf("NoEdgeFade leaked %d pixels outside container bounds in margin %v", leaked, m)
		}
	}
	// Inside the container perimeter, honeycomb pixels must be drawn right up to the inner edge.
	innerStrip := image.Rect(pad, pad, pad+32, b.Max.Y-pad)
	if painted := nonUniformPixelsInRect(img, innerStrip, bg); painted == 0 {
		t.Fatal("expected NoEdgeFade to paint honeycomb cells inside the container edge")
	}
}

func TestHexagonHoverLightsFadesAndReturnsToIdle(t *testing.T) {
	opts := backdrop.HexagonOptions{
		CellSize:     72,
		CellGap:      3,
		FadeDuration: time.Second,
	}
	h := renderBackdrop(t, theme.AppearanceDark, false, opts, nil)
	rest := h.SnapshotRGBA()

	// Move pointer into the central honeycomb region.
	h.MoveTo(ui.Point{X: 300, Y: 200})
	lit := h.SnapshotRGBA()
	if pixelDiffCount(rest, lit) == 0 {
		t.Fatal("hovering a hexagon cell must visibly brighten it")
	}
	if backdropScheduled(h) {
		t.Fatal("steady single hovered cell should not spin animation frames")
	}

	// Move to an adjacent cell to start a decaying trail on the first cell.
	h.MoveTo(ui.Point{X: 375, Y: 200})
	trailed := h.SnapshotRGBA()
	if pixelDiffCount(lit, trailed) == 0 {
		t.Fatal("moving to another cell must update the lit cells")
	}
	if !backdropScheduled(h) {
		t.Fatal("leaving a cell while hovering another must animate the decaying trail")
	}

	// Halfway through the fade, the trail is still animating purely at paint time (Made==0, Measured==0).
	var mid *image.RGBA
	h.AssertBudget("trail-decay-paint-only", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(400 * time.Millisecond)
		mid = h.SnapshotRGBA()
	})
	if !backdropScheduled(h) {
		t.Fatal("trail should still be decaying at 400ms")
	}
	if pixelDiffCount(trailed, mid) == 0 {
		t.Fatal("decaying trail should smoothly change pixels mid-fade")
	}

	// After full fade duration while resting on the second cell, animation stops.
	h.Advance(700 * time.Millisecond)
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatal("after trail expires while pointer rests on one cell, animation must stop")
	}

	// Leaving the backdrop box fades the remaining hovered cell back to rest.
	h.MoveTo(ui.Point{X: 4, Y: 4})
	if !backdropScheduled(h) {
		t.Fatal("leaving backdrop must animate fade-out of the last hovered cell")
	}
	h.Advance(1100 * time.Millisecond)
	drainBackdropPacer(h)
	after := h.SnapshotRGBA()
	if backdropScheduled(h) {
		t.Fatal("backdrop must stop animating once all cells finish fading")
	}
	if d := pixelDiffCount(rest, after); d != 0 {
		t.Fatalf("after full fade-out pixels differed from resting frame by %d pixels", d)
	}
}

func TestHexagonDoesNotInterceptForegroundControls(t *testing.T) {
	clicks := 0
	h := renderBackdrop(t, theme.AppearanceDark, false, backdrop.HexagonOptions{}, &clicks)

	btn := h.MustFind("Start")
	h.ClickAt(btn.Center())
	if clicks != 1 {
		t.Fatalf("foreground button clicks = %d, want 1", clicks)
	}
}

func TestHexagonTouchDoesNotStickLit(t *testing.T) {
	opts := backdrop.HexagonOptions{FadeDuration: time.Second}
	h, hexEl := renderBackdropEl(t, theme.AppearanceDark, false, opts, nil)
	rest := h.SnapshotRGBA()

	h.UsePointer(ui.PointerTouch, 0.5)
	h.ClickRect(hexEl.LayoutBounds())
	afterTap := h.SnapshotRGBA()
	if d := pixelDiffCount(rest, afterTap); d != 0 {
		t.Fatalf("touch tap left %d lit pixels stuck", d)
	}
	if backdropScheduled(h) {
		t.Fatal("touch tap must not leave backdrop animating")
	}

	// Finger touch drag also stays suppressed without lighting cells.
	h.FingerDown(ui.Point{X: 260, Y: 180})
	h.FingerMove(ui.Point{X: 340, Y: 220})
	duringDrag := h.SnapshotRGBA()
	if d := pixelDiffCount(rest, duringDrag); d != 0 {
		t.Fatalf("finger drag lit %d pixels, want 0", d)
	}
	h.FingerUp(ui.Point{X: 340, Y: 220})
	if backdropScheduled(h) {
		t.Fatal("finger up must not leave backdrop animating")
	}

	// Switching back to mouse movement resumes hover lighting.
	h.UsePointer(ui.PointerMouse, 0)
	h.MoveTo(ui.Point{X: 360, Y: 210})
	mouseLit := h.SnapshotRGBA()
	if pixelDiffCount(rest, mouseLit) == 0 {
		t.Fatal("mouse hover after touch tap should resume lighting cells")
	}
}

func TestHexagonCustomChildHandlerTouchSafetyAndDelivery(t *testing.T) {
	for _, withMove := range []bool{false, true} {
		childEvents := 0
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{}, func() {
					// Custom interactive child occupying the right half with its own pointer handlers.
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
						ui.Box().Style(s.Width(200), s.Height(s.Fill))
						child := ui.Box().Style(s.Grow(1), s.Height(s.Fill)).OnPointer(func(ev ui.PointerEvent) {
							childEvents++
						})
						if withMove {
							child.OnPointerMove(func(_, _ float32) {})
						}
					})
				})
			})
		}, testkit.WithSize(600, 400), testkit.WithMode(theme.AppearanceDark))
		rest := h.SnapshotRGBA()

		// Touch tap and drag over the custom child must reach the child and NEVER light the backdrop.
		h.UsePointer(ui.PointerTouch, 0.5)
		h.FingerDown(ui.Point{X: 360, Y: 200})
		h.FingerMove(ui.Point{X: 420, Y: 220})
		duringTouch := h.SnapshotRGBA()
		if d := pixelDiffCount(rest, duringTouch); d != 0 {
			t.Fatalf("withMove=%v: touch over custom child lit %d backdrop pixels", withMove, d)
		}
		h.FingerUp(ui.Point{X: 420, Y: 220})
		if childEvents == 0 {
			t.Fatalf("withMove=%v: custom child OnPointer received no pointer events", withMove)
		}

		// Subsequent mouse hover on the open left half must still light up cleanly.
		h.UsePointer(ui.PointerMouse, 0)
		h.MoveTo(ui.Point{X: 110, Y: 200})
		mouseLit := h.SnapshotRGBA()
		if pixelDiffCount(rest, mouseLit) == 0 {
			t.Fatalf("withMove=%v: mouse hover on open backdrop failed after child touch", withMove)
		}
	}
}

func TestHexagonPreservesAncestorTouchScrolling(t *testing.T) {
	measureScroll := func(withBackdrop bool) float32 {
		scroll := ui.NewScrollState()
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.ScrollView().TrackScroll(scroll).Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				if withBackdrop {
					backdrop.Hexagon(backdrop.HexagonOptions{}, nil).Style(
						s.Width(s.Fill), s.Height(900), s.NoShrink(true),
					)
				} else {
					ui.Box().Style(s.Width(s.Fill), s.Height(900), s.NoShrink(true))
				}
			})
		}, testkit.WithSize(300, 300), testkit.WithMode(theme.AppearanceDark))
		h.FingerDown(ui.Point{X: 150, Y: 220})
		h.FingerMove(ui.Point{X: 150, Y: 200})
		h.Advance(16 * time.Millisecond)
		h.FingerMove(ui.Point{X: 150, Y: 100})
		h.FingerUp(ui.Point{X: 150, Y: 100})
		return ui.Untrack(scroll.Y)
	}

	baseline := measureScroll(false)
	withHex := measureScroll(true)
	if baseline <= 0 {
		t.Fatalf("baseline scroll did not move: Y=%v", baseline)
	}
	if withHex != baseline {
		t.Fatalf("backdrop altered ancestor touch scroll: got Y=%v, want %v", withHex, baseline)
	}

	// Touch scrolling must also stay identical after a prior mouse hover inside the backdrop.
	scrollAfterHover := ui.NewScrollState()
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.ScrollView().TrackScroll(scrollAfterHover).Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			backdrop.Hexagon(backdrop.HexagonOptions{}, nil).Style(
				s.Width(s.Fill), s.Height(900), s.NoShrink(true),
			)
		})
	}, testkit.WithSize(300, 300), testkit.WithMode(theme.AppearanceDark))
	h.MoveTo(ui.Point{X: 150, Y: 195})
	h.FingerDown(ui.Point{X: 150, Y: 220})
	h.FingerMove(ui.Point{X: 150, Y: 200})
	h.Advance(16 * time.Millisecond)
	h.FingerMove(ui.Point{X: 150, Y: 100})
	h.FingerUp(ui.Point{X: 150, Y: 100})
	if got := ui.Untrack(scrollAfterHover.Y); got != baseline {
		t.Fatalf("touch scroll after mouse hover = %v, want %v", got, baseline)
	}
}

func TestHexagonChainedDisabledSuppressesLightingAndMidTrailToggle(t *testing.T) {
	disabled := ui.NewSignal(true)
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			backdrop.Hexagon(backdrop.HexagonOptions{FadeDuration: time.Second}, nil).Disabled(disabled)
		})
	}, testkit.WithSize(600, 400), testkit.WithMode(theme.AppearanceDark))
	rest := h.SnapshotRGBA()

	// Chained Disabled(true) must stay static and idle on hover over a cell center.
	h.MoveTo(ui.Point{X: 338, Y: 195})
	if d := pixelDiffCount(rest, h.SnapshotRGBA()); d != 0 {
		t.Fatalf("chained Disabled(true) lit %d pixels on hover", d)
	}
	if backdropScheduled(h) {
		t.Fatal("chained Disabled(true) must schedule zero animation frames")
	}

	// Re-enabling allows trail lighting; disabling mid-trail immediately clears and stops frames.
	disabled.Set(false)
	h.Frame()
	restEnabled := h.SnapshotRGBA()
	h.MoveTo(ui.Point{X: 263, Y: 195})
	if pixelDiffCount(restEnabled, h.SnapshotRGBA()) == 0 {
		t.Fatal("re-enabled backdrop did not light hovered cell")
	}
	h.MoveTo(ui.Point{X: 338, Y: 195})
	if !backdropScheduled(h) {
		t.Fatal("re-enabled backdrop should animate active trail")
	}
	disabled.Set(true)
	h.Frame()
	if d := pixelDiffCount(rest, h.SnapshotRGBA()); d != 0 {
		t.Fatalf("disabling mid-trail left %d lit pixels", d)
	}
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatal("disabling mid-trail must stop animation frames")
	}
}

func TestHexagonOriginShiftReprojectsStationaryPointer(t *testing.T) {
	sidebarWidth := ui.NewSignal(float32(40))
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Row().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			ui.Box().Style(s.Width(sidebarWidth), s.Height(s.Fill))
			backdrop.Hexagon(backdrop.HexagonOptions{CellSize: 72, CellGap: 3, FadeDuration: time.Second}, nil).
				Style(s.Grow(1), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceDark))
	restBefore := h.SnapshotRGBA()

	// Place mouse at screen (378, 195) -> local (338, 195), dead-center of odd row 3, col 4 (cx=337.5, cy=194.86).
	h.MoveTo(ui.Point{X: 378, Y: 195})
	if pixelDiffCount(restBefore, h.SnapshotRGBA()) == 0 {
		t.Fatal("initial stationary pointer should light the cell under (378, 195)")
	}
	if backdropScheduled(h) {
		t.Fatal("steady hover should be idle before layout shift")
	}

	// Expand sidebar by 75 DIP (one full cell pitch) without moving the pointer.
	// Local X shifts from 338 to 263 (dead-center of row 3, col 3) while screen pointer stays at (378, 195).
	sidebarWidth.Set(115)
	h.Frame()
	if !backdropScheduled(h) {
		t.Fatal("shifting container origin under a stationary pointer should transition lit cell and start decaying the old cell")
	}

	// Let the old cell finish fading while pointer remains stationary on the newly projected cell.
	h.Advance(1100 * time.Millisecond)
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatal("after old cell fades out, stationary hover on shifted cell must stop animating")
	}

	// Capture frame with stationary pointer on shifted cell vs resting frame (pointer moved out).
	litShifted := h.SnapshotRGBA()
	h.MoveTo(ui.Point{X: 10, Y: 10}) // move into sidebar (outside backdrop)
	h.Advance(1100 * time.Millisecond)
	drainBackdropPacer(h)
	restShifted := h.SnapshotRGBA()

	// The lit region must be centered around screen (378, 195), NOT shifted right to (453, 195).
	atPointer := image.Rect(348, 165, 408, 225)
	atOldShifted := image.Rect(425, 165, 480, 225)
	if pixelDiffInRect(litShifted, restShifted, atPointer) == 0 {
		t.Fatal("expected hexagon directly under stationary screen pointer to be lit after origin shift")
	}
	if d := pixelDiffInRect(litShifted, restShifted, atOldShifted); d != 0 {
		t.Fatalf("old shifted cell location should have faded out, found %d lit pixels", d)
	}
}

func TestHexagonReduceMotionSuppressesHoverLighting(t *testing.T) {
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(20),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			theme.WithReducedMotion(ui.NewSignal(true), func() {
				backdrop.Hexagon(backdrop.HexagonOptions{}, nil)
			}).Style(s.Width(s.Fill), s.Height(s.Fill))
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceLight))
	rest := h.SnapshotRGBA()

	h.MoveTo(ui.Point{X: 300, Y: 200})
	hovered := h.SnapshotRGBA()
	if d := pixelDiffCount(rest, hovered); d != 0 {
		t.Fatalf("ReduceMotion backdrop changed %d pixels on hover, want 0", d)
	}
	if backdropScheduled(h) {
		t.Fatal("ReduceMotion backdrop must never animate")
	}
}

func TestHexagonDynamicGeometryRemountStartsClean(t *testing.T) {
	cellSize := ui.NewSignal(float32(72))
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Padding(20),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			ui.DynamicOn(cellSize.Get, func(sz float32) {
				backdrop.Hexagon(backdrop.HexagonOptions{
					CellSize:     sz,
					CellGap:      3,
					FadeDuration: time.Second,
				}, nil)
			})
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceDark))

	h.MoveTo(ui.Point{X: 300, Y: 200})
	h.MoveTo(ui.Point{X: 375, Y: 200})
	if !backdropScheduled(h) {
		t.Fatal("expected active trail before geometry change")
	}
	cellSize.Set(48)
	h.Frame()
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatal("remounting with new CellSize must not carry stale decaying trail cells")
	}
	restNew := h.SnapshotRGBA()
	h.MoveTo(ui.Point{X: 376, Y: 200})
	litNew := h.SnapshotRGBA()
	if pixelDiffInRect(litNew, restNew, image.Rect(345, 170, 405, 230)) == 0 {
		t.Fatal("hovering after CellSize remount should light the new cell size immediately")
	}
}

func TestHexagonCustomChildHandlerReleasesHoverWithoutFreezing(t *testing.T) {
	for _, withMove := range []bool{false, true} {
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{CellSize: 72, CellGap: 3, FadeDuration: time.Second}, func() {
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
						ui.Box().Style(s.Width(200), s.Height(s.Fill))
						child := ui.Box().Style(s.Grow(1), s.Height(s.Fill)).OnPointer(func(ui.PointerEvent) {})
						if withMove {
							child.OnPointerMove(func(_, _ float32) {})
						}
					})
				})
			})
		}, testkit.WithSize(600, 400), testkit.WithMode(theme.AppearanceDark))
		rest := h.SnapshotRGBA()

		// Hover open left half at cell center (112.5, 194.86) -> row 3, col 1.
		h.MoveTo(ui.Point{X: 112, Y: 195})
		lit := h.SnapshotRGBA()
		if pixelDiffInRect(rest, lit, image.Rect(75, 155, 150, 235)) == 0 {
			t.Fatalf("withMove=%v: expected left open cell to light on mouse hover", withMove)
		}
		if backdropScheduled(h) {
			t.Fatalf("withMove=%v: steady hover on open cell must be idle", withMove)
		}

		// Move mouse without clicking onto the custom interactive child on the right half.
		h.MoveTo(ui.Point{X: 338, Y: 195})
		if !backdropScheduled(h) {
			t.Fatalf("withMove=%v: entering custom child must release old cell to fade instead of freezing it", withMove)
		}
		moved := h.SnapshotRGBA()
		if d := pixelDiffInRect(rest, moved, image.Rect(300, 155, 375, 235)); d != 0 {
			t.Fatalf("withMove=%v: custom child region should not light up, got %d diff pixels", withMove, d)
		}

		// Old cell finishes fading back to rest with zero frozen pixels.
		h.Advance(1100 * time.Millisecond)
		drainBackdropPacer(h)
		after := h.SnapshotRGBA()
		if backdropScheduled(h) {
			t.Fatalf("withMove=%v: backdrop must stop animating after released cell fades out", withMove)
		}
		if d := pixelDiffCount(rest, after); d != 0 {
			t.Fatalf("withMove=%v: old hovered cell froze with %d diff pixels after entering custom child", withMove, d)
		}

		// Returning to the open left half lights cleanly again.
		h.MoveTo(ui.Point{X: 112, Y: 195})
		relit := h.SnapshotRGBA()
		if pixelDiffInRect(rest, relit, image.Rect(75, 155, 150, 235)) == 0 {
			t.Fatalf("withMove=%v: moving back to open backdrop failed to resume lighting", withMove)
		}
	}
}

func TestHexagonSameCellChildTouchAndActiveTrailTouchClearImmediately(t *testing.T) {
	newSplitHarness := func() (*testkit.Harness, *image.RGBA, ui.Element) {
		var customChild ui.Element
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{CellSize: 72, CellGap: 3, FadeDuration: time.Second}, func() {
					// Odd row 3, col 2 is centered at (187.5, 194.86) and spans x in [151, 224],
					// straddling the boundary at x=188 between open backdrop and custom child.
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch)).Children(func() {
						ui.Box().Style(s.Width(188), s.Height(s.Fill))
						customChild = ui.Box().Style(s.Grow(1), s.Height(s.Fill)).OnPointer(func(ui.PointerEvent) {})
					})
				})
			})
		}, testkit.WithSize(600, 400), testkit.WithMode(theme.AppearanceDark))
		return h, h.SnapshotRGBA(), customChild
	}

	// Case 1: Hover exposed left half of straddling cell, then PointerTouch tap the
	// custom child inside the EXACT same cell.
	h, rest, customChild := newSplitHarness()
	h.UsePointer(ui.PointerMouse, 0)
	h.MoveTo(ui.Point{X: 170, Y: 195})
	if pixelDiffCount(rest, h.SnapshotRGBA()) == 0 {
		t.Fatal("expected exposed portion of straddling cell to light on mouse hover")
	}
	h.UsePointer(ui.PointerTouch, 0.5)
	childBounds := customChild.LayoutBounds()
	h.ClickAt(ui.Point{X: childBounds.X + 17, Y: childBounds.Y + 195})
	if d := pixelDiffCount(rest, h.SnapshotRGBA()); d != 0 {
		t.Fatalf("same-cell PointerTouch tap on custom child left %d lit pixels", d)
	}
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatal("same-cell PointerTouch tap on custom child must not leave frames pending")
	}

	// Case 2: Hover exposed left half of straddling cell, then native TouchBegan/TouchEnded
	// on the custom child inside the EXACT same cell.
	h, rest, _ = newSplitHarness()
	h.UsePointer(ui.PointerMouse, 0)
	h.MoveTo(ui.Point{X: 170, Y: 195})
	if pixelDiffCount(rest, h.SnapshotRGBA()) == 0 {
		t.Fatal("expected exposed portion of straddling cell to light before TouchBegan")
	}
	h.Touch(1, ui.TouchBegan, ui.Point{X: 205, Y: 195})
	if d := pixelDiffCount(rest, h.SnapshotRGBA()); d != 0 {
		t.Fatalf("same-cell TouchBegan on custom child left %d lit pixels", d)
	}
	h.Touch(1, ui.TouchEnded, ui.Point{X: 205, Y: 195})
	if d := pixelDiffCount(rest, h.SnapshotRGBA()); d != 0 {
		t.Fatalf("same-cell TouchEnded on custom child left %d lit pixels", d)
	}
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatal("same-cell native touch on custom child must not leave frames pending")
	}

	// Case 3: Active decaying trail + hovered cell -> touch drag over custom child
	// immediately clears both trail and hover.
	h, rest, _ = newSplitHarness()
	h.UsePointer(ui.PointerMouse, 0)
	h.MoveTo(ui.Point{X: 112, Y: 195})
	h.MoveTo(ui.Point{X: 170, Y: 195})
	if !backdropScheduled(h) {
		t.Fatal("expected active decaying trail before touch drag")
	}
	h.Touch(2, ui.TouchBegan, ui.Point{X: 210, Y: 195})
	h.Touch(2, ui.TouchMoved, ui.Point{X: 280, Y: 210})
	if d := pixelDiffCount(rest, h.SnapshotRGBA()); d != 0 {
		t.Fatalf("TouchMoved over custom child during active trail left %d lit pixels", d)
	}
	h.Touch(2, ui.TouchEnded, ui.Point{X: 280, Y: 210})
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatal("touch drag over custom child must clear active trail with zero pending frames")
	}
}

func TestHexagonChainedPaddingAlignsHitTestAndDrawing(t *testing.T) {
	const pad = 40
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			backdrop.Hexagon(backdrop.HexagonOptions{
				CellSize:     72,
				CellGap:      3,
				NoEdgeFade:   true,
				FadeDuration: time.Second,
			}, nil).Style(s.Padding(pad))
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceDark))
	rest := h.SnapshotRGBA()

	// Hovering inside the chained padding margin must not light any cell.
	h.MoveTo(ui.Point{X: 20, Y: 200})
	if d := pixelDiffCount(rest, h.SnapshotRGBA()); d != 0 {
		t.Fatalf("hovering inside chained Padding margin lit %d pixels", d)
	}
	if backdropScheduled(h) {
		t.Fatal("hovering inside chained Padding margin must stay idle")
	}

	// Local (338, 195) is dead-center of odd row 3, col 4 inside trailLayer, which
	// maps to screen (338+40, 195+40) = (378, 235).
	h.MoveTo(ui.Point{X: 338 + pad, Y: 195 + pad})
	lit := h.SnapshotRGBA()
	if pixelDiffInRect(rest, lit, image.Rect(348, 205, 408, 265)) == 0 {
		t.Fatal("expected hexagon directly under padded screen pointer (378, 235) to light up")
	}
	// Check far offset rect is untouched.
	if d := pixelDiffInRect(rest, lit, image.Rect(275, 140, 325, 190)); d != 0 {
		t.Fatalf("unexpected unaligned highlight in offset region (%d diff pixels)", d)
	}
}

func TestHexagonLiveThemeSwitchAndRTL(t *testing.T) {
	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			backdrop.Hexagon(backdrop.HexagonOptions{NoEdgeFade: true}, nil)
		})
	}, testkit.WithSize(400, 260), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceLight}))

	lightImg := h.SnapshotRGBA()
	h.SetAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	darkImg := h.SnapshotRGBA()
	if pixelDiffCount(lightImg, darkImg) == 0 {
		t.Fatal("live switch Light -> Dark did not repaint backdrop")
	}
	h.SetAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
	oledImg := h.SnapshotRGBA()
	if pixelDiffCount(darkImg, oledImg) == 0 {
		t.Fatal("live switch Dark -> OLED Black did not repaint backdrop")
	}
	if bg := oledImg.RGBAAt(0, 0); bg.R != 0 || bg.G != 0 || bg.B != 0 {
		t.Fatalf("OLED canvas pixel = %+v, want pure #000000", bg)
	}
	h.SetAppearanceOptions(theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true})
	hcImg := h.SnapshotRGBA()
	if pixelDiffCount(oledImg, hcImg) == 0 {
		t.Fatal("live switch OLED -> OLED HighContrast did not strengthen honeycomb seams")
	}

	h.SetDirection(ui.RightToLeft)
	h.MoveTo(ui.Point{X: 188, Y: 195})
	if pixelDiffCount(hcImg, h.SnapshotRGBA()) == 0 {
		t.Fatal("RTL hover did not light honeycomb cell")
	}
	if backdropScheduled(h) {
		t.Fatal("steady RTL hover must not request idle frames")
	}
}

func TestHexagonNilOptionsAndCallerCallbacksPreserved(t *testing.T) {
	var (
		drawOvers int
		observed  int
		completed int
	)
	mounted := ui.NewSignal(true)
	dismissed := ui.NewSignal(false)

	var hexEl ui.Element
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Show(mounted, func() {
				hexEl = backdrop.Hexagon(backdrop.HexagonOptions{
					Dismissed:      dismissed.Get,
					ExitDuration:   260 * time.Millisecond,
					OnExitComplete: func() { completed++ },
				}, nil).DrawOver(func(_ *ui.Painter, _ ui.Rect) {
					drawOvers++
				}).ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						observed++
					}
				})
			})
		})
	}, testkit.WithSize(360, 240), testkit.WithMode(theme.AppearanceDark))

	if drawOvers == 0 {
		t.Fatal("caller DrawOver on Hexagon root was clobbered")
	}
	h.ClickRect(hexEl.LayoutBounds())
	if observed != 1 {
		t.Fatalf("caller ObserveInput on Hexagon root received %d presses, want 1", observed)
	}

	// Start exit and unmount mid-flight: timer must cancel and OnExitComplete must never fire.
	dismissed.Set(true)
	h.Frame()
	if !backdropScheduled(h) {
		t.Fatal("expected active exit before unmount")
	}
	mounted.Set(false)
	h.Frame()
	h.Advance(500 * time.Millisecond)
	if completed != 0 {
		t.Fatalf("unmounted Hexagon fired OnExitComplete %d times, want 0", completed)
	}
	if backdropScheduled(h) {
		t.Fatalf("unmounted Hexagon left frame/timer pending: frame=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestHexagonHiddenAndOffscreenZeroIdleFrames(t *testing.T) {
	t.Run("hidden", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{FadeDuration: time.Second}, nil)
			})
		}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceDark))

		h.MoveTo(ui.Point{X: 150, Y: 150})
		h.MoveTo(ui.Point{X: 225, Y: 150})
		if !backdropScheduled(h) {
			t.Fatal("expected active trail before hiding")
		}
		hidden.Set(true)
		h.Frame()
		drainBackdropPacer(h)
		before := h.Stats().Painted
		h.Advance(500 * time.Millisecond)
		if h.Stats().Painted != before || backdropScheduled(h) {
			t.Fatalf("hidden backdrop kept animating: painted=%d scheduled=%v",
				h.Stats().Painted-before, backdropScheduled(h))
		}
	})

	t.Run("offscreen", func(t *testing.T) {
		h := testkit.New(t, func() {
			ui.ScrollView().Style(s.Width(300), s.Height(200)).Children(func() {
				ui.Box().Style(s.Width(s.Fill), s.Height(600), s.NoShrink(true))
				backdrop.Hexagon(backdrop.HexagonOptions{NoEdgeFade: true}, nil).
					Style(s.Width(s.Fill), s.Height(200), s.NoShrink(true))
			})
		}, testkit.WithSize(300, 200), testkit.WithMode(theme.AppearanceDark))

		if backdropScheduled(h) {
			t.Fatal("offscreen backdrop scheduled idle frames")
		}
	})
}

func TestHexagonStationaryPointerReprojectsUnderAncestorPose(t *testing.T) {
	tx := ui.NewSignal(float32(0))
	scale := ui.NewSignal(float32(1))

	h := testkit.New(t, func() {
		tok := theme.TokensOf()
		ui.Box().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
		).Children(func() {
			ui.Box().Style(
				s.Width(320), s.Height(220),
				s.Origin(0, 0),
				s.X(tx),
				s.Scale(scale),
			).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{
					CellSize:     72,
					CellGap:      3,
					NoEdgeFade:   true,
					FadeDuration: 150 * time.Millisecond,
				}, nil)
			})
		})
	}, testkit.WithSize(700, 500), testkit.WithMode(theme.AppearanceDark))

	restAtPose := func(x, sc float32) *image.RGBA {
		tx.Set(x)
		scale.Set(sc)
		h.MoveTo(ui.Point{X: 680, Y: 480}) // outside even at 2.0x (640x440)
		h.Advance(300 * time.Millisecond)
		drainBackdropPacer(h)
		return h.SnapshotRGBA()
	}

	restIdentity := restAtPose(0, 1)
	restTranslated := restAtPose(75, 1)
	restScaled := restAtPose(0, 2.0)

	// Hover stationary window point (225, 130) — dead-center of cell (Col:3, Row:2) at identity pose.
	tx.Set(0)
	scale.Set(1)
	h.Frame()
	winPt := ui.Point{X: 225, Y: 130}
	h.MoveTo(winPt)
	litAt := func(base, cur *image.RGBA, x, y int) int {
		return pixelDiffInRect(base, cur, image.Rect(x-16, y-16, x+16, y+16))
	}
	if litAt(restIdentity, h.SnapshotRGBA(), int(winPt.X), int(winPt.Y)) == 0 {
		t.Fatal("initial stationary pointer did not light cell under window point")
	}

	// Shift ancestor by pure translation pose (+75 DIP in X) WITHOUT moving the pointer.
	// Local point becomes (150, 130) (Col:2, Row:2); old Col:3, Row:2 shifts to screen (300, 130) and decays.
	tx.Set(75)
	h.Frame()
	h.Advance(240 * time.Millisecond)
	drainBackdropPacer(h)
	afterTranslate := h.SnapshotRGBA()
	if litAt(restTranslated, afterTranslate, int(winPt.X), int(winPt.Y)) == 0 {
		t.Fatal("translation pose shift did not reproject stationary pointer to the cell under the window point")
	}
	if d := litAt(restTranslated, afterTranslate, int(winPt.X)+75, int(winPt.Y)); d != 0 {
		t.Fatalf("old cell moved by translation pose stayed lit (%d diff pixels)", d)
	}

	// Switch to ancestor scale pose (2.0x around top-left origin, tx=0) WITHOUT moving the pointer.
	// Window point (225, 130) maps via WindowToLocal to local (112.5, 65) — dead-center of (Col:1, Row:1);
	// old local (150, 130) shifts to screen (300, 260) and must fade out.
	tx.Set(0)
	scale.Set(2.0)
	h.Frame()
	h.Advance(240 * time.Millisecond)
	drainBackdropPacer(h)
	afterScale := h.SnapshotRGBA()
	if litAt(restScaled, afterScale, int(winPt.X), int(winPt.Y)) == 0 {
		t.Fatal("scale pose change did not reproject stationary pointer via WindowToLocal")
	}
	if d := litAt(restScaled, afterScale, 300, 260); d != 0 {
		t.Fatalf("stale cell under 2.0x scale pose stayed lit (%d diff pixels)", d)
	}
	if backdropScheduled(h) {
		t.Fatalf("steady posed hover must not keep scheduling frames: frame=%v timers=%d", h.FrameRequested(), h.Timers())
	}
}

func TestHexagonRawDynamicThemedSubtreeToggle(t *testing.T) {
	lightTheme := ui.LightTheme()
	darkTheme := ui.DarkTheme()
	themeSig := ui.NewSignal(lightTheme)

	h := testkit.New(t, func() {
		ui.Themed(themeSig).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			backdrop.Hexagon(backdrop.HexagonOptions{
				CellSize:   72,
				CellGap:    3,
				NoEdgeFade: true,
			}, nil)
		})
	}, testkit.WithSize(400, 300), testkit.WithoutTheme())

	lightRest := h.SnapshotRGBA()
	lightBg := lightRest.RGBAAt(0, 0)
	if nonUniformPixelsInRect(lightRest, image.Rect(16, 16, 384, 284), lightBg) == 0 {
		t.Fatal("light raw ui.Themed backdrop painted zero resting seams")
	}

	h.MoveTo(ui.Point{X: 200, Y: 150})
	lightHover := h.SnapshotRGBA()
	if pixelDiffCount(lightRest, lightHover) == 0 {
		t.Fatal("light raw ui.Themed backdrop did not light hovered cell")
	}

	themeSig.Set(darkTheme)
	h.Frame()
	darkHover := h.SnapshotRGBA()
	darkBg := darkHover.RGBAAt(0, 0)
	if darkBg == lightBg {
		t.Fatalf("raw ui.Themed toggle did not switch background from %+v", lightBg)
	}

	h.MoveTo(ui.Point{X: 399, Y: 299})
	h.Advance(1300 * time.Millisecond)
	drainBackdropPacer(h)
	darkRest := h.SnapshotRGBA()
	if nonUniformPixelsInRect(darkRest, image.Rect(16, 16, 384, 284), darkBg) == 0 {
		t.Fatal("dark raw ui.Themed backdrop painted zero resting seams")
	}
	if pixelDiffCount(darkRest, darkHover) == 0 {
		t.Fatal("dark raw ui.Themed hovered backdrop did not differ from dark rest")
	}

	lightTok := theme.TokensPtrFor(lightTheme)
	staleLightSeam := lightTok.Surface.Canvas.Mix(lightTok.Text.Primary, 0.042)
	staleRGBA := color.RGBA{R: staleLightSeam.R, G: staleLightSeam.G, B: staleLightSeam.B, A: staleLightSeam.A}
	for y := 20; y < 280; y++ {
		for x := 20; x < 380; x++ {
			if darkRest.RGBAAt(x, y) == staleRGBA {
				t.Fatalf("dark raw ui.Themed backdrop painted stale light-theme seam color %+v at (%d,%d)", staleRGBA, x, y)
			}
		}
	}
}
