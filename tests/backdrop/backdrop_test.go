package backdrop_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func cloneImage(src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	dst := image.NewRGBA(src.Bounds())
	copy(dst.Pix, src.Pix)
	return dst
}

func renderBackdrop(t *testing.T, mode theme.AppearanceMode, highContrast bool, opts *backdrop.HexagonOptions, clicks *int) *ui.Tester {
	t.Helper()
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		tok := theme.TokensOf(c)
		// Leave a 20-DIP outer margin so tests can verify strict clipping and pointer leave.
		ui.Box(c).Fill().Padding(20).Background(tok.Surface.Canvas).Children(func() {
			c.Key("hex")
			backdrop.Hexagon(c, *opts, func() {
				if clicks != nil {
					ui.Box(c).Fill().Center().Children(func() {
						c.Key("cta")
						button.Button(c, "Start", button.Options{}).OnClick(func() {
							*clicks++
						})
					})
				}
			})
		})
	}, 640, 420)
	return tt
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
			opts := backdrop.HexagonOptions{}
			tt := renderBackdrop(t, mode, hc, &opts, nil)
			img := cloneImage(tt.Image())
			corner := img.RGBAAt(0, 0)
			if nonUniformPixelsInRect(img, img.Bounds(), corner) == 0 {
				t.Fatalf("%s (hc=%v): expected visible honeycomb lines against canvas", mode, hc)
			}
			if tt.FramePending() {
				t.Fatalf("%s (hc=%v): resting backdrop must not request animation frames", mode, hc)
			}
		}
	}
}

func TestHexagonNoEdgeFadeClipsStrictlyInsideBounds(t *testing.T) {
	const pad = 20
	opts := backdrop.HexagonOptions{CellSize: 48, CellGap: 2, NoEdgeFade: true}
	tt := renderBackdrop(t, theme.AppearanceDark, false, &opts, nil)
	img := cloneImage(tt.Image())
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
	tt := renderBackdrop(t, theme.AppearanceDark, false, &opts, nil)
	rest := cloneImage(tt.Image())

	// Move pointer into the central honeycomb region.
	tt.Move(300, 200)
	lit := cloneImage(tt.Image())
	if pixelDiffCount(rest, lit) == 0 {
		t.Fatal("hovering a hexagon cell must visibly brighten it")
	}
	if tt.FramePending() {
		t.Fatal("steady single hovered cell should not spin animation frames")
	}

	// Move to an adjacent cell to start a decaying trail on the first cell.
	tt.Move(375, 200)
	trailed := cloneImage(tt.Image())
	if pixelDiffCount(lit, trailed) == 0 {
		t.Fatal("moving to another cell must update the lit cells")
	}
	if !tt.FramePending() {
		t.Fatal("leaving a cell while hovering another must animate the decaying trail")
	}

	// Halfway through the fade, the trail is still animating and visually changing.
	tt.Advance(400 * time.Millisecond)
	mid := cloneImage(tt.Image())
	if !tt.FramePending() {
		t.Fatal("trail should still be decaying at 400ms")
	}
	if pixelDiffCount(trailed, mid) == 0 {
		t.Fatal("decaying trail should smoothly change pixels mid-fade")
	}

	// After full fade duration while resting on the second cell, animation stops.
	tt.Advance(700 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("after trail expires while pointer rests on one cell, animation must stop")
	}

	// Leaving the backdrop box fades the remaining hovered cell back to rest.
	tt.Move(4, 4)
	if !tt.FramePending() {
		t.Fatal("leaving backdrop must animate fade-out of the last hovered cell")
	}
	tt.Advance(1100 * time.Millisecond)
	after := cloneImage(tt.Image())
	if tt.FramePending() {
		t.Fatal("backdrop must stop animating once all cells finish fading")
	}
	if d := pixelDiffCount(rest, after); d != 0 {
		t.Fatalf("after full fade-out pixels differed from resting frame by %d pixels", d)
	}
}

func TestHexagonDoesNotInterceptForegroundControls(t *testing.T) {
	clicks := 0
	opts := backdrop.HexagonOptions{}
	tt := renderBackdrop(t, theme.AppearanceDark, false, &opts, &clicks)

	btn, ok := tt.Find("Start")
	if !ok {
		t.Fatal("missing foreground Start button")
	}
	tt.ClickAt(btn.X+btn.W/2, btn.Y+btn.H/2)
	if clicks != 1 {
		t.Fatalf("foreground button clicks = %d, want 1", clicks)
	}
}

func TestHexagonTouchDoesNotStickLit(t *testing.T) {
	opts := backdrop.HexagonOptions{FadeDuration: time.Second}
	tt := renderBackdrop(t, theme.AppearanceDark, false, &opts, nil)
	rest := cloneImage(tt.Image())

	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.ClickAt(300, 200)
	afterTap := cloneImage(tt.Image())
	if d := pixelDiffCount(rest, afterTap); d != 0 {
		t.Fatalf("touch tap left %d lit pixels stuck", d)
	}
	if tt.FramePending() {
		t.Fatal("touch tap must not leave backdrop animating")
	}

	// Finger touch drag also stays suppressed without lighting cells.
	tt.FingerDown(260, 180)
	tt.FingerMove(340, 220)
	duringDrag := cloneImage(tt.Image())
	if d := pixelDiffCount(rest, duringDrag); d != 0 {
		t.Fatalf("finger drag lit %d pixels, want 0", d)
	}
	tt.FingerUp(340, 220)
	if tt.FramePending() {
		t.Fatal("finger up must not leave backdrop animating")
	}

	// Switching back to mouse movement resumes hover lighting.
	tt.UsePointer(ui.PointerMouse, 0)
	tt.Move(360, 210)
	mouseLit := cloneImage(tt.Image())
	if pixelDiffCount(rest, mouseLit) == 0 {
		t.Fatal("mouse hover after touch tap should resume lighting cells")
	}
}

func TestHexagonCustomChildHandlerTouchSafetyAndDelivery(t *testing.T) {
	for _, consume := range []bool{false, true} {
		childEvents := 0
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			tok := theme.TokensOf(c)
			ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
				c.Key("hex")
				backdrop.Hexagon(c, backdrop.HexagonOptions{}, func() {
					// Custom interactive child occupying the right half with its own HandleInput.
					ui.Row(c).Fill().Children(func() {
						ui.Box(c).Width(200).FillHeight()
						c.Key("custom-child")
						ui.Box(c).Grow(1).FillHeight().HandleInput(func(ev ui.InputEvent) bool {
							if ev.Kind == ui.InputPointerDown || ev.Kind == ui.InputPointerMove || ev.Kind == ui.InputPointerUp {
								childEvents++
							}
							return consume
						})
					})
				})
			})
		}, 600, 400)
		rest := cloneImage(tt.Image())

		// Touch tap and drag over the custom child must reach the child and NEVER light the backdrop.
		tt.UsePointer(ui.PointerTouch, 0.5)
		tt.FingerDown(360, 200)
		tt.FingerMove(420, 220)
		duringTouch := cloneImage(tt.Image())
		if d := pixelDiffCount(rest, duringTouch); d != 0 {
			t.Fatalf("consume=%v: touch over custom child lit %d backdrop pixels", consume, d)
		}
		tt.FingerUp(420, 220)
		if childEvents == 0 {
			t.Fatalf("consume=%v: custom child HandleInput received no pointer events", consume)
		}

		// Subsequent mouse hover on the open left half must still light up cleanly.
		tt.UsePointer(ui.PointerMouse, 0)
		tt.Move(110, 200)
		mouseLit := cloneImage(tt.Image())
		if pixelDiffCount(rest, mouseLit) == 0 {
			t.Fatalf("consume=%v: mouse hover on open backdrop failed after child touch", consume)
		}
	}
}

func TestHexagonPreservesAncestorTouchScrolling(t *testing.T) {
	measureScroll := func(withBackdrop bool) float32 {
		var scroll ui.ScrollState
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			tok := theme.TokensOf(c)
			ui.Scroll(c).Fill().TrackScroll(&scroll).Background(tok.Surface.Canvas).Children(func() {
				if withBackdrop {
					c.Key("hex-tall")
					backdrop.Hexagon(c, backdrop.HexagonOptions{}, nil).FillWidth().Height(900).Shrink(0)
				} else {
					ui.Box(c).FillWidth().Height(900).Shrink(0)
				}
			})
		}, 300, 300)
		tt.FingerDown(150, 220)
		tt.FingerMove(150, 200)
		tt.Advance(16 * time.Millisecond)
		tt.FingerMove(150, 100)
		tt.FingerUp(150, 100)
		return scroll.Y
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
	var scrollAfterHover ui.ScrollState
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		tok := theme.TokensOf(c)
		ui.Scroll(c).Fill().TrackScroll(&scrollAfterHover).Background(tok.Surface.Canvas).Children(func() {
			c.Key("hex-tall")
			backdrop.Hexagon(c, backdrop.HexagonOptions{}, nil).FillWidth().Height(900).Shrink(0)
		})
	}, 300, 300)
	tt.Move(150, 195)
	tt.FingerDown(150, 220)
	tt.FingerMove(150, 200)
	tt.Advance(16 * time.Millisecond)
	tt.FingerMove(150, 100)
	tt.FingerUp(150, 100)
	if scrollAfterHover.Y != baseline {
		t.Fatalf("touch scroll after mouse hover = %v, want %v", scrollAfterHover.Y, baseline)
	}
}

func TestHexagonChainedDisabledSuppressesLightingAndMidTrailToggle(t *testing.T) {
	disabled := true
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		tok := theme.TokensOf(c)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			c.Key("hex")
			backdrop.Hexagon(c, backdrop.HexagonOptions{FadeDuration: time.Second}, nil).Disabled(disabled)
		})
	}, 600, 400)
	rest := cloneImage(tt.Image())

	// Chained Disabled(true) must stay static and idle on hover over a cell center.
	tt.Move(338, 195)
	if d := pixelDiffCount(rest, cloneImage(tt.Image())); d != 0 {
		t.Fatalf("chained Disabled(true) lit %d pixels on hover", d)
	}
	if tt.FramePending() {
		t.Fatal("chained Disabled(true) must schedule zero animation frames")
	}

	// Re-enabling allows trail lighting; disabling mid-trail immediately clears and stops frames.
	disabled = false
	tt.Frame()
	restEnabled := cloneImage(tt.Image())
	tt.Move(263, 195)
	if pixelDiffCount(restEnabled, cloneImage(tt.Image())) == 0 {
		t.Fatal("re-enabled backdrop did not light hovered cell")
	}
	tt.Move(338, 195)
	if !tt.FramePending() {
		t.Fatal("re-enabled backdrop should animate active trail")
	}
	disabled = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("disabling mid-trail must stop animation frames immediately")
	}
	if d := pixelDiffCount(rest, cloneImage(tt.Image())); d != 0 {
		t.Fatalf("disabling mid-trail left %d lit pixels", d)
	}
}

func TestHexagonOriginShiftReprojectsStationaryPointer(t *testing.T) {
	sidebarWidth := float32(40)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		tok := theme.TokensOf(c)
		ui.Row(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			ui.Box(c).Width(sidebarWidth).FillHeight()
			c.Key("hex")
			backdrop.Hexagon(c, backdrop.HexagonOptions{CellSize: 72, CellGap: 3, FadeDuration: time.Second}, nil).Grow(1).FillHeight()
		})
	}, 640, 420)
	restBefore := cloneImage(tt.Image())

	// Place mouse at screen (378, 195) -> local (338, 195), dead-center of odd row 3, col 4 (cx=337.5, cy=194.86).
	tt.Move(378, 195)
	if pixelDiffCount(restBefore, cloneImage(tt.Image())) == 0 {
		t.Fatal("initial stationary pointer should light the cell under (378, 195)")
	}
	if tt.FramePending() {
		t.Fatal("steady hover should be idle before layout shift")
	}

	// Expand sidebar by 75 DIP (one full cell pitch) without moving the pointer.
	// Local X shifts from 338 to 263 (dead-center of row 3, col 3) while screen pointer stays at (378, 195).
	sidebarWidth = 115
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("shifting container origin under a stationary pointer should transition lit cell and start decaying the old cell")
	}

	// Let the old cell finish fading while pointer remains stationary on the newly projected cell.
	tt.Advance(1100 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("after old cell fades out, stationary hover on shifted cell must stop animating")
	}

	// Capture frame with stationary pointer on shifted cell vs resting frame (pointer moved out).
	litShifted := cloneImage(tt.Image())
	tt.Move(10, 10) // move into sidebar (outside backdrop)
	tt.Advance(1100 * time.Millisecond)
	restShifted := cloneImage(tt.Image())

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
	opts := backdrop.HexagonOptions{ReduceMotion: true}
	tt := renderBackdrop(t, theme.AppearanceLight, false, &opts, nil)
	rest := cloneImage(tt.Image())

	tt.Move(300, 200)
	hovered := cloneImage(tt.Image())
	if d := pixelDiffCount(rest, hovered); d != 0 {
		t.Fatalf("ReduceMotion backdrop changed %d pixels on hover, want 0", d)
	}
	if tt.FramePending() {
		t.Fatal("ReduceMotion backdrop must never animate")
	}
}

func TestHexagonGeometryChangeClearsStaleTrailAndReprojects(t *testing.T) {
	opts := backdrop.HexagonOptions{CellSize: 72, CellGap: 3, FadeDuration: time.Second}
	tt := renderBackdrop(t, theme.AppearanceDark, false, &opts, nil)

	tt.Move(300, 200)
	tt.Move(375, 200)
	if !tt.FramePending() {
		t.Fatal("expected active trail before geometry change")
	}
	opts.CellSize = 48
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("changing CellSize must clear stale decaying trail cells")
	}
	litNew := cloneImage(tt.Image())
	tt.Move(4, 4)
	tt.Advance(1100 * time.Millisecond)
	restNew := cloneImage(tt.Image())
	if pixelDiffInRect(litNew, restNew, image.Rect(345, 170, 405, 230)) == 0 {
		t.Fatal("stationary pointer should light the new cell size immediately after CellSize change")
	}
}

func TestHexagonCustomChildHandlerReleasesHoverWithoutFreezing(t *testing.T) {
	for _, consume := range []bool{false, true} {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			tok := theme.TokensOf(c)
			ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
				c.Key("hex")
				backdrop.Hexagon(c, backdrop.HexagonOptions{CellSize: 72, CellGap: 3, FadeDuration: time.Second}, func() {
					ui.Row(c).Fill().Children(func() {
						ui.Box(c).Width(200).FillHeight()
						c.Key("custom-child")
						ui.Box(c).Grow(1).FillHeight().HandleInput(func(ev ui.InputEvent) bool {
							return consume
						})
					})
				})
			})
		}, 600, 400)
		rest := cloneImage(tt.Image())

		// Hover open left half at cell center (112.5, 194.86) -> row 3, col 1.
		tt.Move(112, 195)
		lit := cloneImage(tt.Image())
		if pixelDiffInRect(rest, lit, image.Rect(75, 155, 150, 235)) == 0 {
			t.Fatalf("consume=%v: expected left open cell to light on mouse hover", consume)
		}
		if tt.FramePending() {
			t.Fatalf("consume=%v: steady hover on open cell must be idle", consume)
		}

		// Move mouse without clicking onto the custom HandleInput child on the right half.
		tt.Move(338, 195)
		if !tt.FramePending() {
			t.Fatalf("consume=%v: entering custom HandleInput child must release old cell to fade instead of freezing it", consume)
		}
		moved := cloneImage(tt.Image())
		if d := pixelDiffInRect(rest, moved, image.Rect(300, 155, 375, 235)); d != 0 {
			t.Fatalf("consume=%v: custom HandleInput child region should not light up, got %d diff pixels", consume, d)
		}

		// Old cell finishes fading back to rest with zero frozen pixels.
		tt.Advance(1100 * time.Millisecond)
		after := cloneImage(tt.Image())
		if tt.FramePending() {
			t.Fatalf("consume=%v: backdrop must stop animating after released cell fades out", consume)
		}
		if d := pixelDiffCount(rest, after); d != 0 {
			t.Fatalf("consume=%v: old hovered cell froze with %d diff pixels after entering custom child", consume, d)
		}

		// Returning to the open left half lights cleanly again.
		tt.Move(112, 195)
		relit := cloneImage(tt.Image())
		if pixelDiffInRect(rest, relit, image.Rect(75, 155, 150, 235)) == 0 {
			t.Fatalf("consume=%v: moving back to open backdrop failed to resume lighting", consume)
		}
	}
}

func TestHexagonSameCellChildTouchAndActiveTrailTouchClearImmediately(t *testing.T) {
	newSplitTester := func() (*ui.Tester, *image.RGBA) {
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			tok := theme.TokensOf(c)
			ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
				c.Key("hex")
				backdrop.Hexagon(c, backdrop.HexagonOptions{CellSize: 72, CellGap: 3, FadeDuration: time.Second}, func() {
					// Odd row 3, col 2 is centered at (187.5, 194.86) and spans x in [151, 224],
					// straddling the boundary at x=188 between open backdrop and custom-child.
					ui.Row(c).Fill().Children(func() {
						ui.Box(c).Width(188).FillHeight()
						c.Key("custom-child")
						ui.Box(c).Grow(1).FillHeight().HandleInput(func(ev ui.InputEvent) bool {
							return false
						})
					})
				})
			})
		}, 600, 400)
		return tt, cloneImage(tt.Image())
	}

	// Case 1: Hover exposed left half of straddling cell, then PointerTouch tap the
	// custom child inside the EXACT same cell.
	tt, rest := newSplitTester()
	tt.UsePointer(ui.PointerMouse, 0)
	tt.Move(170, 195)
	if pixelDiffCount(rest, cloneImage(tt.Image())) == 0 {
		t.Fatal("expected exposed portion of straddling cell to light on mouse hover")
	}
	tt.UsePointer(ui.PointerTouch, 0.5)
	tt.ClickAt(205, 195)
	if d := pixelDiffCount(rest, cloneImage(tt.Image())); d != 0 {
		t.Fatalf("same-cell PointerTouch tap on custom child left %d lit pixels", d)
	}
	if tt.FramePending() {
		t.Fatal("same-cell PointerTouch tap on custom child must not leave frames pending")
	}

	// Case 2: Hover exposed left half of straddling cell, then native TouchDown/TouchUp
	// on the custom child inside the EXACT same cell.
	tt, rest = newSplitTester()
	tt.UsePointer(ui.PointerMouse, 0)
	tt.Move(170, 195)
	if pixelDiffCount(rest, cloneImage(tt.Image())) == 0 {
		t.Fatal("expected exposed portion of straddling cell to light before TouchDown")
	}
	tt.TouchDown(1, 205, 195)
	if d := pixelDiffCount(rest, cloneImage(tt.Image())); d != 0 {
		t.Fatalf("same-cell TouchDown on custom child left %d lit pixels", d)
	}
	tt.TouchUp(1, 205, 195)
	if d := pixelDiffCount(rest, cloneImage(tt.Image())); d != 0 {
		t.Fatalf("same-cell TouchUp on custom child left %d lit pixels", d)
	}
	if tt.FramePending() {
		t.Fatal("same-cell native touch on custom child must not leave frames pending")
	}

	// Case 3: Active decaying trail + hovered cell -> touch drag over custom child
	// immediately clears both trail and hover.
	tt, rest = newSplitTester()
	tt.UsePointer(ui.PointerMouse, 0)
	tt.Move(112, 195)
	tt.Move(170, 195)
	if !tt.FramePending() {
		t.Fatal("expected active decaying trail before touch drag")
	}
	tt.TouchDown(2, 210, 195)
	tt.TouchMove(2, 280, 210)
	if d := pixelDiffCount(rest, cloneImage(tt.Image())); d != 0 {
		t.Fatalf("TouchMove over custom child during active trail left %d lit pixels", d)
	}
	tt.TouchUp(2, 280, 210)
	if tt.FramePending() {
		t.Fatal("touch drag over custom child must clear active trail with zero pending frames")
	}
}

func TestHexagonChainedPaddingAlignsHitTestAndDrawing(t *testing.T) {
	const pad = 40
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, app)
		tok := theme.TokensOf(c)
		ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
			c.Key("hex-padded")
			backdrop.Hexagon(c, backdrop.HexagonOptions{
				CellSize:     72,
				CellGap:      3,
				NoEdgeFade:   true,
				FadeDuration: time.Second,
			}, nil).Padding(pad)
		})
	}, 640, 420)
	rest := cloneImage(tt.Image())

	// Hovering inside the chained padding margin must not light any cell.
	tt.Move(20, 200)
	if d := pixelDiffCount(rest, cloneImage(tt.Image())); d != 0 {
		t.Fatalf("hovering inside chained Padding margin lit %d pixels", d)
	}
	if tt.FramePending() {
		t.Fatal("hovering inside chained Padding margin must stay idle")
	}

	// Local (338, 195) is dead-center of odd row 3, col 4 inside trailLayer, which
	// maps to screen (338+40, 195+40) = (378, 235).
	tt.Move(338+pad, 195+pad)
	lit := cloneImage(tt.Image())
	if pixelDiffInRect(rest, lit, image.Rect(348, 205, 408, 265)) == 0 {
		t.Fatal("expected hexagon directly under padded screen pointer (378, 235) to light up")
	}
	// If root coordinates had leaked unshifted, the cell around (338-40, 195-40) or
	// top-left of (338, 195) would be lit instead. Check far offset rect is untouched.
	if d := pixelDiffInRect(rest, lit, image.Rect(275, 140, 325, 190)); d != 0 {
		t.Fatalf("unexpected unaligned highlight in offset region (%d diff pixels)", d)
	}
}
