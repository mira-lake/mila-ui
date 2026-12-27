package slider_test

import (
	"bytes"
	"fmt"
	"image"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSliderPrecisionThemesAndHollowThumb(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, hc := range []bool{false, true} {
			for _, disabled := range []bool{false, true} {
				name := fmt.Sprintf("%s/hc=%t/disabled=%t", mode, hc, disabled)
				t.Run(name, func(t *testing.T) {
					v := ui.NewSignal(50.0)
					opts := theme.AppearanceOptions{Mode: mode, HighContrast: hc}
					tok := theme.NewAppearance(opts).Tokens()
					h := testkit.New(t, func() {
						ui.Column().Style(
							s.Width(s.Fill), s.Height(s.Fill),
							s.Background(tok.Surface.Canvas),
							s.Padding(24),
						).Children(func() {
							el := slider.Slider(v, 0, 100, slider.Options{
								Label: prop.Str("Level"),
							})
							if disabled {
								el.Disabled(true)
							}
						})
					}, testkit.WithSize(320, 140), testkit.WithAppearanceOptions(opts))
					h.Frame() // Allow the first paint to publish inherited availability.
					if h.HasText("50") {
						t.Fatal("bubble should stay hidden at rest")
					}
					if h.MotionPending() {
						t.Fatal("resting precision slider left frames pending")
					}

					a := sliderAccess(t, h, ui.RoleSlider, "Level")
					img := h.Image()
					thumbX := int(math.Round(float64(a.Bounds.X + a.Bounds.W/2)))
					cy := int(math.Round(float64(a.Bounds.Y + 10)))

					// Hollow ring thumb center matches core fill; outer ring matches ring ink.
					wantCore := uiColorRGBA(tok.Surface.Canvas)
					if mode == theme.AppearanceLight && !disabled {
						wantCore = uiColorRGBA(tok.Surface.Overlay)
					}
					wantRing := uiColorRGBA(tok.Text.Primary)
					if disabled {
						wantRing = uiColorRGBA(tok.Disabled.Icon)
					}
					gotCore := img.RGBAAt(thumbX, cy)
					if !colorClose(gotCore, wantCore, 8) {
						t.Fatalf("thumb hollow center at (%d,%d) = %v, want ~%v", thumbX, cy, gotCore, wantCore)
					}
					gotRing := img.RGBAAt(thumbX, cy-7)
					if !colorClose(gotRing, wantRing, 18) {
						t.Fatalf("thumb outer ring at (%d,%d) = %v, want ~%v", thumbX, cy-7, gotRing, wantRing)
					}

					// Filled track left of thumb is monochrome and matches fill ink.
					filledPx := img.RGBAAt(thumbX-40, cy)
					if !colorClose(filledPx, wantRing, 12) {
						t.Fatalf("filled rail at (%d,%d) = %v, want ~%v", thumbX-40, cy, filledPx, wantRing)
					}
					if absDiff(filledPx.R, filledPx.B) > 25 {
						t.Fatalf("filled rail has chromatic tint %v; expected monochrome instrument tone", filledPx)
					}

					// Unfilled rail right of thumb is visually distinct from filled rail.
					unfilledPx := img.RGBAAt(thumbX+40, cy)
					if colorClose(unfilledPx, filledPx, 12) {
						t.Fatalf("unfilled rail %v is indistinguishable from filled rail %v", unfilledPx, filledPx)
					}

					if disabled {
						pressXY(h, float32(thumbX), float32(cy))
						if h.HasText("50") || h.MotionPending() {
							t.Fatalf("disabled slider showed bubble or started motion: text=%t pending=%t", h.HasText("50"), h.MotionPending())
						}
						releaseXY(h, float32(thumbX), float32(cy))
					}
				})
			}
		}
	}
}

func TestSliderBubbleLifecycleFormattingAndHideBubble(t *testing.T) {
	t.Run("custom-format-and-retract", func(t *testing.T) {
		v := ui.NewSignal(60.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 24)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{
					Label:        prop.Str("Volume"),
					Step:         5,
					FormatBubble: func(val float64) string { return fmt.Sprintf("%.0f%%", val) },
				})
			})
		}, testkit.WithSize(340, 160), testkit.WithMode(theme.AppearanceDark))
		if h.HasText("60%") {
			t.Fatal("bubble visible before interaction")
		}
		a := sliderAccess(t, h, ui.RoleSlider, "Volume")
		x, y := sliderPoint(a, 0.6)
		pressXY(h, x, y)
		h.Advance(250 * time.Millisecond)
		if !h.HasText("60%") {
			t.Fatal("bubble did not appear with custom FormatBubble on press")
		}
		x2, _ := sliderPoint(a, 0.75)
		moveXY(h, x2, y)
		h.Advance(50 * time.Millisecond)
		if !h.HasText("75%") {
			t.Fatalf("bubble did not update while dragging: v=%g", v.Peek())
		}
		releaseXY(h, x2, y)
		h.Advance(time.Second)
		if h.HasText("75%") || h.MotionPending() {
			t.Fatalf("bubble did not retract cleanly to idle: text=%t pending=%t", h.HasText("75%"), h.MotionPending())
		}
	})

	t.Run("fractional-step-auto-format", func(t *testing.T) {
		v := ui.NewSignal(0.5)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 24)).Children(func() {
				slider.Slider(v, 0, 1, slider.Options{
					Label: prop.Str("Gain"),
					Step:  0.25,
				})
			})
		}, testkit.WithSize(320, 160), testkit.WithReduceMotion(true))
		a := sliderAccess(t, h, ui.RoleSlider, "Gain")
		x, y := sliderPoint(a, 0.5)
		pressXY(h, x, y)
		if !h.HasText("0.50") {
			t.Fatalf("expected auto-formatted 0.50 bubble, got texts %v", h.Texts())
		}
		releaseXY(h, x, y)
		if h.HasText("0.50") || h.MotionPending() {
			t.Fatalf("reduced-motion bubble did not close immediately: texts=%v pending=%t", h.Texts(), h.MotionPending())
		}
	})

	t.Run("hide-bubble", func(t *testing.T) {
		v := ui.NewSignal(40.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 24)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{
					Label:        prop.Str("Quiet"),
					Step:         10,
					HideBubble:   true,
					FormatBubble: func(val float64) string { return fmt.Sprintf("%.0f%%", val) },
				})
			})
		}, testkit.WithSize(320, 160))
		a := sliderAccess(t, h, ui.RoleSlider, "Quiet")
		x, y := sliderPoint(a, 0.7)
		pressXY(h, x, y)
		h.Advance(200 * time.Millisecond)
		if v.Peek() != 70 || h.HasText("70%") {
			t.Fatalf("HideBubble failed: v=%g hasText=%t", v.Peek(), h.HasText("70%"))
		}
		releaseXY(h, x, y)
		h.Key(0, ui.KeyRight)
		if v.Peek() != 80 || h.HasText("80%") {
			t.Fatalf("HideBubble showed bubble on keyboard step: v=%g hasText=%t", v.Peek(), h.HasText("80%"))
		}
	})

	t.Run("custom-formatter-external-unit-updates-at-same-value", func(t *testing.T) {
		v := ui.NewSignal(50.0)
		unit := ui.NewSignal("%")
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 24)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{
					Label:        prop.Str("Unit"),
					FormatBubble: func(val float64) string { return fmt.Sprintf("%.0f%s", val, unit.Get()) },
				})
			})
		}, testkit.WithSize(320, 160), testkit.WithReduceMotion(true))
		a := sliderAccess(t, h, ui.RoleSlider, "Unit")
		x, y := sliderPoint(a, 0.5)
		pressXY(h, x, y)
		if !h.HasText("50%") {
			t.Fatalf("expected initial 50%% bubble, got %v", h.Texts())
		}
		unit.Set(" dB")
		h.Frame()
		if !h.HasText("50 dB") {
			t.Fatalf("external unit update with unchanged value did not refresh bubble: %v", h.Texts())
		}
		releaseXY(h, x, y)
	})
}

func TestSliderBubbleFormattingDistinguishesAdjacentSteps(t *testing.T) {
	cases := []struct {
		name           string
		min, max, step float64
		start          float64
		wantFirst      string
		wantSecond     string
	}{
		{
			name:       "billion-base-unit-step",
			min:        1_000_000_000,
			max:        1_000_000_010,
			step:       1,
			start:      1_000_000_000,
			wantFirst:  "1000000000",
			wantSecond: "1000000001",
		},
		{
			name:       "trillion-base-unit-step",
			min:        1e12,
			max:        1e12 + 10,
			step:       1,
			start:      1e12,
			wantFirst:  "1000000000000",
			wantSecond: "1000000000001",
		},
		{
			name:       "unit-base-micro-step-fixed",
			min:        1,
			max:        1.001,
			step:       0.00001,
			start:      1,
			wantFirst:  "1.00000",
			wantSecond: "1.00001",
		},
		{
			name:       "unit-base-submicro-step-scientific",
			min:        1,
			max:        1.000001,
			step:       1e-7,
			start:      1,
			wantFirst:  "1",
			wantSecond: "1.0000001",
		},
		{
			name:       "zero-base-tiny-step",
			min:        0,
			max:        1e-6,
			step:       1e-7,
			start:      0,
			wantFirst:  "0",
			wantSecond: "1e-07",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			v := ui.NewSignal(tc.start)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 24)).Children(func() {
					slider.Slider(v, tc.min, tc.max, slider.Options{
						Label: prop.Str("Scale"),
						Step:  tc.step,
					})
				})
			}, testkit.WithSize(360, 160), testkit.WithReduceMotion(true))
			h.Key(0, ui.KeyTab)
			if !h.HasText(tc.wantFirst) {
				t.Fatalf("first stop bubble = %v, want %q", h.Texts(), tc.wantFirst)
			}
			h.Key(0, ui.KeyRight)
			if !h.HasText(tc.wantSecond) {
				t.Fatalf("second stop bubble = %v, want %q (v=%g)", h.Texts(), tc.wantSecond, v.Peek())
			}
			if tc.wantFirst == tc.wantSecond {
				t.Fatal("test case expects distinct adjacent labels")
			}
		})
	}
}

func TestSliderBubbleKeyboardActivationAndZeroIdleFrames(t *testing.T) {
	v := ui.NewSignal(40.0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 24), s.Gap(16)).Children(func() {
			slider.Slider(v, 0, 100, slider.Options{
				Label:        prop.Str("Level"),
				Step:         10,
				FormatBubble: func(val float64) string { return fmt.Sprintf("B:%0.f", val) },
			})
			ui.Button("Next")
		})
	}, testkit.WithSize(340, 200), testkit.WithMode(theme.AppearanceDark))

	// Tab keyboard focus shows the bubble and settles to 0 idle frames.
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	if !h.HasText("B:40") || h.MotionPending() {
		t.Fatalf("keyboard focus bubble did not show or settle: text=%t pending=%t", h.HasText("B:40"), h.MotionPending())
	}
	h.Key(0, ui.KeyRight)
	if v.Peek() != 50 || !h.HasText("B:50") {
		t.Fatalf("arrow key did not update focused bubble: v=%g text=%t", v.Peek(), h.HasText("B:50"))
	}
	// Tabbing away closes the bubble cleanly.
	h.Key(0, ui.KeyTab)
	h.Advance(time.Second)
	if h.HasText("B:50") || h.MotionPending() {
		t.Fatalf("blur did not retract bubble to idle: text=%t pending=%t", h.HasText("B:50"), h.MotionPending())
	}

	// Pointer click + release, then arrow key nudge shows a temporary bubble and settles.
	a := sliderAccess(t, h, ui.RoleSlider, "Level")
	x, y := sliderPoint(a, 0.5)
	clickXY(h, x, y)
	h.Advance(time.Second)
	if h.HasText("B:50") || h.MotionPending() {
		t.Fatalf("click release left bubble open: text=%t pending=%t", h.HasText("B:50"), h.MotionPending())
	}
	h.Key(0, ui.KeyRight)
	h.Advance(120 * time.Millisecond)
	if v.Peek() != 60 || !h.HasText("B:60") {
		t.Fatalf("arrow nudge after pointer focus did not show bubble: v=%g texts=%v", v.Peek(), h.Texts())
	}
	h.Advance(2 * time.Second)
	if h.HasText("B:60") || h.MotionPending() {
		t.Fatalf("keyboard nudge bubble did not expire cleanly: text=%t pending=%t", h.HasText("B:60"), h.MotionPending())
	}
}

func TestSliderBubbleUnclippedInClippedCardAndTopFlip(t *testing.T) {
	t.Run("escapes-clipped-card", func(t *testing.T) {
		v := ui.NewSignal(50.0)
		tok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas)).Children(func() {
				// Compact card with explicit Clip positioned well below the top of the window.
				ui.Column().Style(
					s.Position(s.Absolute),
					s.Left(24), s.Top(80), s.Width(272), s.Padding(6), s.Radius(8),
					s.Background(tok.Surface.Base), s.Overflow(s.Clip),
				).Children(func() {
					slider.Slider(v, 0, 100, slider.Options{
						Label: prop.Str("Card Level"),
					})
				})
			})
		}, testkit.WithSize(320, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		a := sliderAccess(t, h, ui.RoleSlider, "Card Level")
		x, y := sliderPoint(a, 0.5)
		pressXY(h, x, y)
		if !h.HasText("50") {
			t.Fatal("bubble text missing inside clipped card")
		}
		// Bubble fill (tok.Text.Primary) must paint ABOVE the clipped card's top edge (y < 80).
		aboveCard := image.Rect(int(x)-24, 44, int(x)+24, 79)
		hits := countMatchingPixels(h.Image(), aboveCard, uiColorRGBA(tok.Text.Primary), 12)
		if hits < 60 {
			t.Fatalf("bubble appears clipped by parent card: only %d inverse pixels above y=80", hits)
		}
		releaseXY(h, x, y)
	})

	t.Run("flips-below-near-top-edge", func(t *testing.T) {
		v := ui.NewSignal(50.0)
		tok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(4, 24, 24, 24)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{
					Label: prop.Str("Top Level"),
				})
			})
		}, testkit.WithSize(320, 140), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		a := sliderAccess(t, h, ui.RoleSlider, "Top Level")
		x, y := sliderPoint(a, 0.5)
		pressXY(h, x, y)
		belowThumb := image.Rect(int(x)-24, int(a.Bounds.Y+a.Bounds.H), int(x)+24, int(a.Bounds.Y+a.Bounds.H)+40)
		hits := countMatchingPixels(h.Image(), belowThumb, uiColorRGBA(tok.Text.Primary), 12)
		if hits < 60 {
			t.Fatalf("top-edge bubble did not flip below thumb: only %d inverse pixels in %v", hits, belowThumb)
		}
		releaseXY(h, x, y)
	})
}

func TestSliderBubbleVelocityTiltAndReduceMotion(t *testing.T) {
	darkTok := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}).Tokens()
	captureBubbleRegion := func(h *testkit.Harness, a ui.AccessInfo, frac float32) []byte {
		x, y := sliderPoint(a, frac)
		img := h.Image()
		r := image.Rect(int(x)-32, int(y)-52, int(x)+32, int(y)-8).Intersect(img.Bounds())
		out := make([]byte, 0, r.Dx()*r.Dy()*4)
		for py := r.Min.Y; py < r.Max.Y; py++ {
			row := img.Pix[img.PixOffset(r.Min.X, py):img.PixOffset(r.Max.X, py)]
			out = append(out, row...)
		}
		return out
	}

	bubbleTopCentroidX := func(h *testkit.Harness, a ui.AccessInfo, frac float32) (cx float64, cy float64, ok bool) {
		x, y := sliderPoint(a, frac)
		img := h.Image()
		want := uiColorRGBA(darkTok.Text.Primary)
		// Inspect the upper portion of the bubble above the thumb (pivot sits ~16 DIP above thumb center).
		r := image.Rect(int(x)-44, int(y)-52, int(x)+44, int(y)-32).Intersect(img.Bounds())
		var sumX, sumY float64
		count := 0
		for py := r.Min.Y; py < r.Max.Y; py++ {
			// Use the silhouette so digits cannot bias the centroid.
			left, right := r.Max.X, r.Min.X-1
			for px := r.Min.X; px < r.Max.X; px++ {
				if colorClose(img.RGBAAt(px, py), want, 20) {
					left, right = min(left, px), max(right, px)
				}
			}
			if right >= left {
				n := right - left + 1
				sumX += float64(n*(left+right)) / 2
				sumY += float64(n * py)
				count += n
			}
		}
		if count < 20 {
			return 0, 0, false
		}
		return sumX / float64(count), sumY / float64(count), true
	}

	// Capture upright references at 20% and 80% under ReduceMotion.
	refVal := ui.NewSignal(80.0)
	refH := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(darkTok.Surface.Canvas), s.Padding(56, 24)).Children(func() {
			slider.Slider(refVal, 0, 100, slider.Options{Label: prop.Str("Tilt")})
		})
	}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	refA := sliderAccess(t, refH, ui.RoleSlider, "Tilt")
	rx80, ry := sliderPoint(refA, 0.8)
	pressXY(refH, rx80, ry)
	if refH.MotionPending() {
		t.Fatal("instance ReduceMotion left frames pending on press")
	}
	uprightRef := captureBubbleRegion(refH, refA, 0.8)
	upright80X, upright80Y, ok := bubbleTopCentroidX(refH, refA, 0.8)
	if !ok {
		t.Fatal("failed to locate upright 80% bubble pixels")
	}
	releaseXY(refH, rx80, ry)

	refVal.Set(20.0)
	refH.Frame()
	rx20, _ := sliderPoint(refA, 0.2)
	pressXY(refH, rx20, ry)
	upright20X, upright20Y, ok := bubbleTopCentroidX(refH, refA, 0.2)
	if !ok {
		t.Fatal("failed to locate upright 20% bubble pixels")
	}
	releaseXY(refH, rx20, ry)

	// Perform a rapid horizontal drag left->right (20% -> 80%): top of bubble must tilt LEFT (negative Rotate).
	v := ui.NewSignal(20.0)
	reduced := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(darkTok.Surface.Canvas), s.Padding(56, 24)).Children(func() {
			theme.WithReducedMotion(reduced, func() {
				slider.Slider(v, 0, 100, slider.Options{Label: prop.Str("Tilt")})
			})
		})
	}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceDark))
	a := sliderAccess(t, h, ui.RoleSlider, "Tilt")
	xStart, y := sliderPoint(a, 0.2)
	xEnd, _ := sliderPoint(a, 0.8)
	pivotY := float64(y) - 16 // thumb top (y-9) minus 7 DIP bubble gap

	pressXY(h, xStart, y)
	h.Advance(240 * time.Millisecond)
	for _, frac := range []float32{0.25, 0.35, 0.45, 0.55, 0.65, 0.73, 0.80} {
		fx, _ := sliderPoint(a, frac)
		moveXY(h, fx, y)
	}
	h.Advance(17 * time.Millisecond)
	tilted := captureBubbleRegion(h, a, 0.8)
	if bytes.Equal(tilted, uprightRef) {
		t.Fatal("fast horizontal drag did not visibly tilt the bubble")
	}
	rightDragX, _, ok := bubbleTopCentroidX(h, a, 0.8)
	if !ok || rightDragX >= upright80X-2.0 {
		t.Fatalf("rightward drag must tilt top of bubble left: got topX=%.2f, upright=%.2f (ok=%t)", rightDragX, upright80X, ok)
	}
	rightDragDeg := math.Atan2(math.Abs(rightDragX-upright80X), math.Abs(pivotY-upright80Y)) * 180 / math.Pi
	if rightDragDeg > 15.5 {
		t.Fatalf("rightward drag tilt exceeded 14 deg cap: measured %.2f deg", rightDragDeg)
	}

	// Rapid reversal right->left (80% -> 20%): top of bubble must tilt RIGHT (positive Rotate) and stay capped <= 14 deg.
	maxReversalDeg := 0.0
	sawRightTilt := false
	for _, frac := range []float32{0.73, 0.65, 0.55, 0.45, 0.35, 0.25, 0.20} {
		fx, _ := sliderPoint(a, frac)
		moveXY(h, fx, y)
	}
	for range 12 {
		h.Frame()
		leftDragX, _, ok := bubbleTopCentroidX(h, a, 0.2)
		if !ok {
			continue
		}
		if leftDragX > upright20X+2.0 {
			sawRightTilt = true
		}
		deg := math.Atan2(math.Abs(leftDragX-upright20X), math.Abs(pivotY-upright20Y)) * 180 / math.Pi
		if deg > maxReversalDeg {
			maxReversalDeg = deg
		}
	}
	if !sawRightTilt {
		t.Fatal("leftward reversal drag did not tilt top of bubble right")
	}
	if maxReversalDeg > 15.5 {
		t.Fatalf("rapid reversal tilt overshot 14 deg cap: measured max %.2f deg", maxReversalDeg)
	}

	// Move back to 80%, stop, and hold still: pendulum settles back upright with 0 idle frames.
	moveXY(h, xEnd, y)
	h.Advance(time.Second)
	settled := captureBubbleRegion(h, a, 0.8)
	if !bytes.Equal(settled, uprightRef) {
		t.Fatal("holding still after fast drag did not settle the bubble upright")
	}
	if h.MotionPending() {
		t.Fatal("settled held bubble kept requesting frames")
	}

	// Enabling ReduceMotion mid-drag snaps immediately without overshoot or pending frames.
	moveXY(h, xStart, y)
	h.Advance(16 * time.Millisecond)
	moveXY(h, xEnd, y)
	reduced.Set(true)
	h.Frame()
	if h.MotionPending() {
		t.Fatal("enabling ReduceMotion mid-drag left frames pending")
	}
	if !bytes.Equal(captureBubbleRegion(h, a, 0.8), uprightRef) {
		t.Fatal("enabling ReduceMotion mid-drag did not snap bubble upright")
	}
	releaseXY(h, xEnd, y)

	// System Preferences.ReduceMotion also produces upright instant bubble and zero idle frames.
	reduced.Set(false)
	h.SetPreferences(ui.Preferences{ReduceMotion: true})
	pressXY(h, xStart, y)
	h.Advance(16 * time.Millisecond)
	moveXY(h, xEnd, y)
	if h.MotionPending() || !bytes.Equal(captureBubbleRegion(h, a, 0.8), uprightRef) {
		t.Fatalf("system ReduceMotion failed: pending=%t", h.MotionPending())
	}
	releaseXY(h, xEnd, y)
	if h.MotionPending() {
		t.Fatal("system ReduceMotion left frames pending after release")
	}

	// Inactive window suppresses active bubble and leaves zero pending frames.
	h.SetPreferences(ui.Preferences{})
	pressXY(h, xEnd, y)
	h.Advance(200 * time.Millisecond)
	h.SetWindowActive(false)
	h.Frame()
	if h.HasText("80") || h.MotionPending() {
		t.Fatalf("inactive window kept bubble or frames running: text=%t pending=%t", h.HasText("80"), h.MotionPending())
	}
}

func TestRangeSliderSingleActiveEndpointBubbleAndOutsideRelease(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			low := ui.NewSignal(20.0)
			high := ui.NewSignal(80.0)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(52, 24)).Children(func() {
					slider.RangeSlider(low, high, 0, 100, slider.Options{
						Label:        prop.Str("Budget"),
						Step:         5,
						FormatBubble: func(val float64) string { return fmt.Sprintf("R:%0.f", val) },
					})
				})
			}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceDark))
			h.SetLocale("en")
			if rtl {
				h.SetDirection(ui.RightToLeft)
			}
			if h.HasText("R:20") || h.HasText("R:80") || h.MotionPending() {
				t.Fatal("range slider showed bubble or pending frames at rest")
			}

			minThumb := sliderAccess(t, h, ui.RoleSlider, "Budget minimum")
			maxThumb := sliderAccess(t, h, ui.RoleSlider, "Budget maximum")

			// Drag low thumb vertically outside the slider row and release outside.
			lx, ly := minThumb.Bounds.X+minThumb.Bounds.W/2, minThumb.Bounds.Y+minThumb.Bounds.H/2
			pressXY(h, lx, ly)
			h.Advance(200 * time.Millisecond)
			if !h.HasText("R:20") || h.HasText("R:80") {
				t.Fatalf("low drag must show only low bubble: texts=%v", h.Texts())
			}
			moveXY(h, lx, ly+70)
			releaseXY(h, lx, ly+70)
			h.Advance(time.Second)
			if h.HasText("R:20") || h.MotionPending() {
				t.Fatalf("release outside range slider left bubble stuck: texts=%v pending=%t", h.Texts(), h.MotionPending())
			}

			// Drag high thumb shows only high bubble.
			hx, hy := maxThumb.Bounds.X+maxThumb.Bounds.W/2, maxThumb.Bounds.Y+maxThumb.Bounds.H/2
			pressXY(h, hx, hy)
			h.Advance(200 * time.Millisecond)
			if !h.HasText("R:80") || h.HasText("R:20") {
				t.Fatalf("high drag must show only high bubble: texts=%v", h.Texts())
			}
			releaseXY(h, hx, hy)
			h.Advance(time.Second)
			if h.HasText("R:80") || h.MotionPending() {
				t.Fatalf("high release left bubble or frames pending: texts=%v pending=%t", h.Texts(), h.MotionPending())
			}

			// Keyboard Shift+Tab switches from maximum thumb to minimum thumb, showing only active endpoint.
			h.Key(ui.Shift, ui.KeyTab)
			h.Advance(250 * time.Millisecond)
			if !h.HasText("R:20") || h.HasText("R:80") {
				t.Fatalf("Shift+Tab to minimum did not switch active bubble: texts=%v", h.Texts())
			}
			h.Key(0, ui.KeyTab)
			h.Advance(250 * time.Millisecond)
			if !h.HasText("R:80") || h.HasText("R:20") {
				t.Fatalf("Tab to maximum did not switch active bubble: texts=%v", h.Texts())
			}

			// Equal overlapping bounds still show only a single bubble.
			low.Set(50)
			high.Set(50)
			h.Frame()
			h.Advance(250 * time.Millisecond)
			count := 0
			for _, txt := range h.Texts() {
				if txt == "R:50" {
					count++
				}
			}
			if count != 1 {
				t.Fatalf("overlapping range thumbs rendered %d bubbles, want 1", count)
			}
		})
	}
}

func TestSliderBubbleCanceledOnDisableHideAndRebind(t *testing.T) {
	for _, cause := range []string{"disabled-ancestor", "late-disabled", "hidden-route", "window-hidden", "remount"} {
		t.Run(cause, func(t *testing.T) {
			first := ui.NewSignal(50.0)
			second := ui.NewSignal(50.0)
			useSecond := ui.NewSignal(false)
			ancestorDisabled := ui.NewSignal(false)
			lateDisabled := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(52, 24)).Disabled(ancestorDisabled).Hidden(hidden).Children(func() {
					ui.DynamicOn(useSecond.Get, func(alt bool) {
						sig := first
						if alt {
							sig = second
						}
						ctrl := slider.Slider(sig, 0, 100, slider.Options{
							Label:        prop.Str("Cancelable"),
							FormatBubble: func(v float64) string { return fmt.Sprintf("C:%0.f", v) },
						})
						if cause == "late-disabled" {
							ctrl.Disabled(lateDisabled)
						}
					})
				})
			}, testkit.WithSize(320, 160))

			a := sliderAccess(t, h, ui.RoleSlider, "Cancelable")
			x, y := sliderPoint(a, 0.5)
			pressXY(h, x, y)
			h.Advance(200 * time.Millisecond)
			if !h.HasText("C:50") {
				t.Fatal("bubble did not open before cancellation")
			}

			switch cause {
			case "disabled-ancestor":
				ancestorDisabled.Set(true)
			case "late-disabled":
				lateDisabled.Set(true)
			case "hidden-route":
				hidden.Set(true)
			case "window-hidden":
				h.SetWindowHidden(true)
			case "remount":
				useSecond.Set(true)
			}
			h.Frame()
			h.Frame()
			h.Advance(500 * time.Millisecond)
			if h.HasText("C:50") || h.MotionPending() {
				t.Fatalf("cause %s did not cancel bubble cleanly: texts=%v pending=%t", cause, h.Texts(), h.MotionPending())
			}
		})
	}
}

func TestSliderInputShowsBubbleOnDrag(t *testing.T) {
	v := ui.NewSignal(45.0)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(52, 24)).Children(func() {
			slider.Input(v, 0, 100, slider.SliderInputOptions{
				Options: slider.Options{
					Label:        prop.Str("Volume"),
					Step:         1,
					FormatBubble: func(val float64) string { return fmt.Sprintf("S:%0.f", val) },
				},
				InputLabel: prop.Str("Exact volume"),
			})
		})
	}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceDark))
	if h.HasText("S:45") {
		t.Fatal("SliderInput bubble visible at rest")
	}
	a := sliderAccess(t, h, ui.RoleSlider, "Volume")
	x, y := sliderPoint(a, 0.75)
	pressXY(h, x, y)
	h.Advance(200 * time.Millisecond)
	if v.Peek() != 75 || !h.HasText("S:75") {
		t.Fatalf("SliderInput drag did not show bubble or sync value: v=%g texts=%v", v.Peek(), h.Texts())
	}
	releaseXY(h, x, y)
	h.Advance(time.Second)
	if h.HasText("S:75") || h.MotionPending() {
		t.Fatalf("SliderInput bubble did not settle on release: texts=%v pending=%t", h.Texts(), h.MotionPending())
	}
}

func TestRangeSliderTrackPressOutsideReleaseAndAdjacentClick(t *testing.T) {
	for _, hideBubble := range []bool{false, true} {
		for _, releaseOutOfWindow := range []bool{false, true} {
			name := fmt.Sprintf("hideBubble=%t/outOfWindow=%t", hideBubble, releaseOutOfWindow)
			t.Run(name, func(t *testing.T) {
				low := ui.NewSignal(20.0)
				high := ui.NewSignal(80.0)
				clicks := 0
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(52, 24), s.Gap(28)).Children(func() {
						slider.RangeSlider(low, high, 0, 100, slider.Options{
							Label:        prop.Str("Budget"),
							Step:         5,
							HideBubble:   hideBubble,
							FormatBubble: func(val float64) string { return fmt.Sprintf("B:%.0f", val) },
						})
						ui.Button("After").OnClick(func() { clicks++ })
					})
				}, testkit.WithSize(360, 220), testkit.WithMode(theme.AppearanceDark))

				group := sliderAccess(t, h, ui.RoleGroup, "Budget")
				btn := sliderAccess(t, h, ui.RoleButton, "After")
				bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2

				// Press on the empty track between the two thumbs (at 35% -> moves low).
				tx, ty := sliderPoint(group, 0.35)
				pressXY(h, tx, ty)
				h.Advance(200 * time.Millisecond)
				if !hideBubble && !h.HasText("B:35") {
					t.Fatalf("track press did not show active bubble: low=%g texts=%v", low.Peek(), h.Texts())
				}

				// Drag vertically outside the slider row (or outside the window) and release.
				if releaseOutOfWindow {
					moveXY(h, tx, 260)
					releaseXY(h, tx, 260)
				} else {
					moveXY(h, bx, by)
					releaseXY(h, bx, by)
				}
				h.Advance(time.Second)
				if h.HasText("B:35") || h.MotionPending() {
					t.Fatalf("bubble stayed stuck after track-press outside release: texts=%v pending=%t", h.Texts(), h.MotionPending())
				}

				// Immediately click the adjacent button without any prior buttonless move;
				// the very first click must land on the button (no stale overlay catcher).
				pressXY(h, bx, by)
				releaseXY(h, bx, by)
				if clicks != 1 {
					t.Fatalf("first click on adjacent button after range release was swallowed: clicks=%d", clicks)
				}
			})
		}
	}
}

func TestRangeSliderHostWriteDoesNotStealFocusOrBubble(t *testing.T) {
	low := ui.NewSignal(20.0)
	high := ui.NewSignal(80.0)
	opts := theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true}
	tok := theme.NewAppearance(opts).Tokens()
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(tok.Surface.Canvas), s.Padding(52, 24)).Children(func() {
			slider.RangeSlider(low, high, 0, 100, slider.Options{
				Label:        prop.Str("Budget"),
				Step:         5,
				FormatBubble: func(val float64) string { return fmt.Sprintf("F:%.0f", val) },
			})
		})
	}, testkit.WithSize(360, 200), testkit.WithAppearanceOptions(opts), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// Tab focuses the minimum thumb and shows its focus ring + bubble.
	h.Key(0, ui.KeyTab)
	if !sliderAccess(t, h, ui.RoleSlider, "Budget minimum").Focused {
		t.Fatal("Tab did not focus minimum thumb")
	}
	if !h.HasText("F:20") || h.HasText("F:80") {
		t.Fatalf("expected only minimum bubble F:20, got %v", h.Texts())
	}

	// Host externally mutates high while minimum has keyboard focus.
	high.Set(65)
	h.Frame()

	// Bubble, accessibility focus, and painted HC focus ring must all remain on minimum.
	if !h.HasText("F:20") || h.HasText("F:65") {
		t.Fatalf("external host write to high hijacked bubble: %v", h.Texts())
	}
	minThumb := sliderAccess(t, h, ui.RoleSlider, "Budget minimum")
	maxThumb := sliderAccess(t, h, ui.RoleSlider, "Budget maximum")
	if !minThumb.Focused || maxThumb.Focused {
		t.Fatalf("external host write moved focus: min=%t max=%t", minThumb.Focused, maxThumb.Focused)
	}
	img := h.Image()
	ringRect := func(a ui.AccessInfo) image.Rectangle {
		cx := int(math.Round(float64(a.Bounds.X + a.Bounds.W/2)))
		cy := int(math.Round(float64(a.Bounds.Y + 10)))
		return image.Rect(cx-16, cy-16, cx+16, cy+16)
	}
	focusRingColor := uiColorRGBA(tok.Focus.Ring)
	minRingHits := countMatchingPixels(img, ringRect(minThumb), focusRingColor, 18)
	maxRingHits := countMatchingPixels(img, ringRect(maxThumb), focusRingColor, 18)
	if minRingHits < 15 || maxRingHits > 4 {
		t.Fatalf("focus ring did not remain on minimum thumb: minHits=%d maxHits=%d", minRingHits, maxRingHits)
	}

	// Next arrow key must still move minimum (low), not maximum (high).
	h.Key(0, ui.KeyRight)
	if low.Peek() != 25 || high.Peek() != 65 {
		t.Fatalf("KeyRight after external high write edited wrong endpoint: low=%g high=%g", low.Peek(), high.Peek())
	}
	if !h.HasText("F:25") || h.HasText("F:65") {
		t.Fatalf("bubble after KeyRight did not track minimum: %v", h.Texts())
	}
}

func TestRangeSliderReduceMotionZeroPendingFramesOnPressAndRelease(t *testing.T) {
	for _, target := range []string{"knob", "track"} {
		t.Run(target, func(t *testing.T) {
			low := ui.NewSignal(20.0)
			high := ui.NewSignal(80.0)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(52, 24)).Children(func() {
					slider.RangeSlider(low, high, 0, 100, slider.Options{
						Label:        prop.Str("Budget"),
						Step:         5,
						FormatBubble: func(val float64) string { return fmt.Sprintf("RM:%.0f", val) },
					})
				})
			}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			if h.MotionPending() {
				t.Fatal("resting reduced-motion range slider left frames pending")
			}

			var x, y float32
			if target == "knob" {
				minThumb := sliderAccess(t, h, ui.RoleSlider, "Budget minimum")
				x, y = minThumb.Bounds.X+minThumb.Bounds.W/2, minThumb.Bounds.Y+minThumb.Bounds.H/2
			} else {
				group := sliderAccess(t, h, ui.RoleGroup, "Budget")
				x, y = sliderPoint(group, 0.35)
			}

			pressXY(h, x, y)
			if h.MotionPending() {
				t.Fatalf("reduced-motion range slider requested frames immediately on %s press", target)
			}
			wantLabel := fmt.Sprintf("RM:%.0f", low.Peek())
			if !h.HasText(wantLabel) {
				t.Fatalf("reduced-motion range slider did not show bubble immediately on %s press: %v", target, h.Texts())
			}

			releaseXY(h, x, y)
			if h.MotionPending() {
				t.Fatalf("reduced-motion range slider requested frames immediately on %s release", target)
			}
			if h.HasText(wantLabel) {
				t.Fatalf("reduced-motion range slider did not close bubble immediately on %s release: %v", target, h.Texts())
			}
		})
	}
}

func TestSliderBubbleRebindZeroLayoutDoesNotFlashAndPreservesFadeOut(t *testing.T) {
	t.Run("same-owner-fade-out-preserved", func(t *testing.T) {
		v := ui.NewSignal(80.0)
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(52, 24)).Children(func() {
				slider.Slider(v, 0, 100, slider.Options{
					Label:        prop.Str("Fade"),
					FormatBubble: func(val float64) string { return fmt.Sprintf("F:%.0f", val) },
				})
			})
		}, testkit.WithSize(340, 180), testkit.WithMode(theme.AppearanceDark))
		a := sliderAccess(t, h, ui.RoleSlider, "Fade")
		x, y := sliderPoint(a, 0.8)
		pressXY(h, x, y)
		h.Advance(240 * time.Millisecond)
		if !h.HasText("F:80") {
			t.Fatalf("bubble did not open: %v", h.Texts())
		}
		releaseXY(h, x, y)
		h.Advance(16 * time.Millisecond)
		if !h.HasText("F:80") || !h.MotionPending() {
			t.Fatalf("same-owner release skipped exit fade-out: texts=%v pending=%t", h.Texts(), h.MotionPending())
		}
		h.Advance(time.Second)
		if h.HasText("F:80") || h.MotionPending() {
			t.Fatalf("same-owner exit fade-out did not settle: texts=%v pending=%t", h.Texts(), h.MotionPending())
		}
	})

	t.Run("single-remount-zero-layout-no-flash", func(t *testing.T) {
		first := ui.NewSignal(80.0)
		second := ui.NewSignal(20.0)
		useSecond := ui.NewSignal(false)
		boxW := ui.NewSignal(float32(280))
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(52, 24)).Children(func() {
				ui.Box().Style(s.Dynamic(func() s.Attr { return s.Width(boxW.Get()) })).Children(func() {
					ui.DynamicOn(useSecond.Get, func(alt bool) {
						sig := first
						if alt {
							sig = second
						}
						slider.Slider(sig, 0, 100, slider.Options{
							Label:        prop.Str("Volume"),
							FormatBubble: func(val float64) string { return fmt.Sprintf("V:%.0f", val) },
						})
					})
				})
			})
		}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		// Establish a valid anchor and label on the first binding.
		h.Key(0, ui.KeyTab)
		if !h.HasText("V:80") {
			t.Fatalf("initial focused bubble missing: %v", h.Texts())
		}

		// Remount to second while collapsing layout width to zero, then activate via keyboard.
		useSecond.Set(true)
		boxW.Set(0)
		h.Frame()
		h.Key(0, ui.KeyTab)
		if h.HasText("V:80") || h.HasText("V:20") {
			t.Fatalf("zero-layout remount flashed stale or unanchored bubble: %v", h.Texts())
		}

		// Restore geometry: bubble now opens cleanly with the new owner's value.
		boxW.Set(280)
		h.Frame()
		h.Frame()
		if !h.HasText("V:20") || h.HasText("V:80") {
			t.Fatalf("restored geometry did not show new owner bubble: %v", h.Texts())
		}
	})

	t.Run("range-remount-zero-layout-resets-thumb-and-anchor", func(t *testing.T) {
		low1, high1 := ui.NewSignal(10.0), ui.NewSignal(90.0)
		low2, high2 := ui.NewSignal(30.0), ui.NewSignal(70.0)
		useSecond := ui.NewSignal(false)
		boxW := ui.NewSignal(float32(280))
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(52, 24)).Children(func() {
				ui.Box().Style(s.Dynamic(func() s.Attr { return s.Width(boxW.Get()) })).Children(func() {
					ui.DynamicOn(useSecond.Get, func(alt bool) {
						lo, hi := low1, high1
						if alt {
							lo, hi = low2, high2
						}
						slider.RangeSlider(lo, hi, 0, 100, slider.Options{
							Label:        prop.Str("Range"),
							FormatBubble: func(val float64) string { return fmt.Sprintf("R:%.0f", val) },
						})
					})
				})
			})
		}, testkit.WithSize(360, 180), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))

		// Focus the maximum thumb so lastThumbIdx becomes 1 with anchor at R:90.
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		if !h.HasText("R:90") {
			t.Fatalf("maximum thumb bubble missing: %v", h.Texts())
		}

		// Remount under zero layout and activate; old label/thumb must not flash.
		useSecond.Set(true)
		boxW.Set(0)
		h.Frame()
		h.Key(0, ui.KeyTab)
		if h.HasText("R:90") || h.HasText("R:70") || h.HasText("R:30") {
			t.Fatalf("zero-layout range remount flashed bubble: %v", h.Texts())
		}

		boxW.Set(280)
		h.Frame()
		h.Frame()
		if !h.HasText("R:30") || h.HasText("R:90") {
			t.Fatalf("restored range slider did not show minimum thumb bubble: %v", h.Texts())
		}
	})
}

func TestSliderBubbleVelLoopSurvivesMidDragWatchRerun(t *testing.T) {
	val := ui.NewSignal(10.0)
	suffix := ui.NewSignal("a")
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(56, 24)).Children(func() {
			slider.Slider(val, 0, 100, slider.Options{
				Label: prop.Str("Volume"),
				FormatBubble: func(v float64) string {
					return fmt.Sprintf("%.0f%s", v, suffix.Get())
				},
			})
		})
	}, testkit.WithSize(400, 180), testkit.WithMode(theme.AppearanceDark))

	h.Frame()
	if h.Animating() || h.FrameRequested() {
		t.Fatal("initial slider mount scheduled frames unexpectedly")
	}

	node := h.MustAccessByRole(ui.RoleSlider, "Volume")
	y := node.Bounds.Y + node.Bounds.H/2
	x0 := node.Bounds.X + 24
	x1 := node.Bounds.X + node.Bounds.W - 32
	h.Press(ui.Point{X: x0, Y: y}, 0)
	h.Frame()
	// Rapid drag activates velocity tilt loop.
	h.MoveTo(ui.Point{X: x1, Y: y})
	h.Frame()
	// Trigger an independent reactive watch re-run mid-drag while velocity loop is active.
	suffix.Set("b")
	h.Frame()
	if !h.HasText(fmt.Sprintf("%.0fb", val.Peek())) {
		t.Fatalf("updated reactive bubble suffix not shown: %v", h.Texts())
	}

	// Keep holding stationary so the velocity loop decays tilt cleanly to rest.
	h.Advance(800 * time.Millisecond)
	h.Release(ui.Point{X: x1, Y: y})
	h.SettleMotion(2 * time.Second)
	if h.Animating() || h.FrameRequested() {
		t.Fatal("slider bubble failed to settle cleanly after mid-drag watch re-run")
	}
	h.AssertClean()
}

func TestSiblingRangeSlidersDoNotCrossTalkPointerRemount(t *testing.T) {
	lowA, highA := ui.NewSignal(20.0), ui.NewSignal(80.0)
	lowB, highB := ui.NewSignal(10.0), ui.NewSignal(90.0)
	showA := ui.NewSignal(true)
	genA := ui.NewSignal(0)
	showB := ui.NewSignal(false)
	genB := ui.NewSignal(0)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(48, 24), s.Gap(24)).Children(func() {
			// Sibling B is above A in tree order so B mounts/paints before A.
			ui.Show(showB, func() {
				ui.DynamicOn(genB.Get, func(int) {
					slider.RangeSlider(lowB, highB, 0, 100, slider.Options{
						Label:        prop.Str("RangeB"),
						FormatBubble: func(v float64) string { return fmt.Sprintf("B:%.0f", v) },
					})
				})
			})
			ui.Show(showA, func() {
				ui.DynamicOn(genA.Get, func(int) {
					slider.RangeSlider(lowA, highA, 0, 100, slider.Options{
						Label:        prop.Str("RangeA"),
						FormatBubble: func(v float64) string { return fmt.Sprintf("A:%.0f", v) },
					})
				})
			})
		})
	}, testkit.WithSize(400, 260), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	// 1. Pointer-click RangeA's minimum thumb so RangeA holds pointerFocusedKnob,
	// then simultaneously mount RangeB (above A) and remount RangeA.
	// RangeB painting first must NOT steal RangeA's marker, so RangeA's rescued
	// focus stays quiet (no A:20 bubble).
	aMin := h.MustAccessByRole(ui.RoleSlider, "RangeA minimum")
	pt := aMin.Bounds.Center()
	h.Press(pt, 0)
	h.Release(pt)
	h.Frame()

	showB.Set(true)
	genA.Set(1)
	h.Frame()
	if h.HasText("A:20") {
		t.Fatalf("RangeB stole RangeA pointer-remount marker and popped open A:20 bubble: texts=%v", h.Texts())
	}

	// 2. Now unmount pointer-focused RangeA (leaving RangeA's marker queued) while
	// remounting RangeB and immediately focusing RangeB via Tab before RangeB paints.
	// RangeB must NOT consume RangeA's marker, so RangeB's keyboard focus opens B:10.
	showA.Set(false)
	genB.Set(1)
	h.Key(0, ui.KeyTab)
	h.Frame()
	if !h.HasText("B:10") {
		t.Fatalf("sibling RangeB stole RangeA pointer-remount marker and suppressed B's keyboard bubble: texts=%v", h.Texts())
	}
	h.AssertClean()
}
