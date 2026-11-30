package slider_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/slider"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func colorClose(a, b color.RGBA, tol int) bool {
	diff := func(x, y uint8) int {
		d := int(x) - int(y)
		if d < 0 {
			return -d
		}
		return d
	}
	return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
}

func uiColorRGBA(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}

func countMatchingPixels(img *image.RGBA, rect image.Rectangle, want color.RGBA, tol int) int {
	b := img.Bounds().Intersect(rect)
	count := 0
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if colorClose(img.RGBAAt(x, y), want, tol) {
				count++
			}
		}
	}
	return count
}

func TestSliderPrecisionThemesAndHollowThumb(t *testing.T) {
	modes := []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack}
	for _, mode := range modes {
		for _, hc := range []bool{false, true} {
			for _, disabled := range []bool{false, true} {
				name := fmt.Sprintf("%s/hc=%t/disabled=%t", mode, hc, disabled)
				t.Run(name, func(t *testing.T) {
					v := 50.0
					app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
					tok := theme.TokensForAppearance(app)
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(app.Theme)
						ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(24).Children(func() {
							c.Key("precision")
							slider.Slider(c, &v, 0, 100, slider.Options{
								Label:    "Level",
								Disabled: disabled,
							})
						})
					}, 320, 140)
					if tt.HasText("50") {
						t.Fatal("bubble should stay hidden at rest")
					}
					if tt.FramePending() {
						t.Fatal("resting precision slider left frames pending")
					}

					a := sliderAccess(t, tt, ui.RoleSlider, "Level")
					img := tt.Image()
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

					// Filled track left of thumb is monochrome (no blue accent wash) and matches fill ink.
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
						tt.Press(float32(thumbX), float32(cy))
						if tt.HasText("50") || tt.FramePending() {
							t.Fatalf("disabled slider showed bubble or started motion: text=%t pending=%t", tt.HasText("50"), tt.FramePending())
						}
						tt.Release(float32(thumbX), float32(cy))
					}
				})
			}
		}
	}
}

func absDiff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}

func TestSliderBubbleLifecycleFormattingAndHideBubble(t *testing.T) {
	t.Run("custom-format-and-retract", func(t *testing.T) {
		v := 60.0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Padding(48, 24).Children(func() {
				c.Key("vol")
				slider.Slider(c, &v, 0, 100, slider.Options{
					Label:        "Volume",
					Step:         5,
					FormatBubble: func(val float64) string { return fmt.Sprintf("%.0f%%", val) },
				})
			})
		}, 340, 160)
		if tt.HasText("60%") {
			t.Fatal("bubble visible before interaction")
		}
		a := sliderAccess(t, tt, ui.RoleSlider, "Volume")
		x, y := sliderPoint(a, 0.6)
		tt.Press(x, y)
		tt.Advance(250 * time.Millisecond)
		if !tt.HasText("60%") {
			t.Fatal("bubble did not appear with custom FormatBubble on press")
		}
		x2, _ := sliderPoint(a, 0.75)
		tt.Move(x2, y)
		tt.Advance(50 * time.Millisecond)
		if !tt.HasText("75%") {
			t.Fatalf("bubble did not update while dragging: v=%g", v)
		}
		tt.Release(x2, y)
		tt.Advance(time.Second)
		if tt.HasText("75%") || tt.FramePending() {
			t.Fatalf("bubble did not retract cleanly to idle: text=%t pending=%t", tt.HasText("75%"), tt.FramePending())
		}
	})

	t.Run("fractional-step-auto-format", func(t *testing.T) {
		v := 0.5
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(48, 24).Children(func() {
				c.Key("gain")
				slider.Slider(c, &v, 0, 1, slider.Options{
					Label:        "Gain",
					Step:         0.25,
					ReduceMotion: true,
				})
			})
		}, 320, 160)
		a := sliderAccess(t, tt, ui.RoleSlider, "Gain")
		x, y := sliderPoint(a, 0.5)
		tt.Press(x, y)
		if !tt.HasText("0.50") {
			t.Fatalf("expected auto-formatted 0.50 bubble, got texts %v", tt.Texts())
		}
		tt.Release(x, y)
		if tt.HasText("0.50") || tt.FramePending() {
			t.Fatalf("reduced-motion bubble did not close immediately: texts=%v pending=%t", tt.Texts(), tt.FramePending())
		}
	})

	t.Run("hide-bubble", func(t *testing.T) {
		v := 40.0
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(48, 24).Children(func() {
				c.Key("quiet")
				slider.Slider(c, &v, 0, 100, slider.Options{
					Label:        "Quiet",
					Step:         10,
					HideBubble:   true,
					FormatBubble: func(val float64) string { return fmt.Sprintf("%.0f%%", val) },
				})
			})
		}, 320, 160)
		a := sliderAccess(t, tt, ui.RoleSlider, "Quiet")
		x, y := sliderPoint(a, 0.7)
		tt.Press(x, y)
		tt.Advance(200 * time.Millisecond)
		if v != 70 || tt.HasText("70%") {
			t.Fatalf("HideBubble failed: v=%g hasText=%t", v, tt.HasText("70%"))
		}
		tt.Release(x, y)
		tt.Key(0, ui.KeyRight)
		if v != 80 || tt.HasText("80%") {
			t.Fatalf("HideBubble showed bubble on keyboard step: v=%g hasText=%t", v, tt.HasText("80%"))
		}
	})

	t.Run("custom-formatter-external-unit-updates-at-same-value", func(t *testing.T) {
		v := 50.0
		unit := "%"
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Column(c).Fill().Padding(48, 24).Children(func() {
				c.Key("unit")
				slider.Slider(c, &v, 0, 100, slider.Options{
					Label:        "Unit",
					ReduceMotion: true,
					FormatBubble: func(val float64) string { return fmt.Sprintf("%.0f%s", val, unit) },
				})
			})
		}, 320, 160)
		a := sliderAccess(t, tt, ui.RoleSlider, "Unit")
		x, y := sliderPoint(a, 0.5)
		tt.Press(x, y)
		if !tt.HasText("50%") {
			t.Fatalf("expected initial 50%% bubble, got %v", tt.Texts())
		}
		unit = " dB"
		tt.Frame()
		if !tt.HasText("50 dB") {
			t.Fatalf("external unit update with unchanged value did not refresh bubble: %v", tt.Texts())
		}
		tt.Release(x, y)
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
			v := tc.start
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(48, 24).Children(func() {
					c.Key("scale")
					slider.Slider(c, &v, tc.min, tc.max, slider.Options{
						Label:        "Scale",
						Step:         tc.step,
						ReduceMotion: true,
					})
				})
			}, 360, 160)
			tt.Key(0, ui.KeyTab)
			if !tt.HasText(tc.wantFirst) {
				t.Fatalf("first stop bubble = %v, want %q", tt.Texts(), tc.wantFirst)
			}
			tt.Key(0, ui.KeyRight)
			if !tt.HasText(tc.wantSecond) {
				t.Fatalf("second stop bubble = %v, want %q (v=%g)", tt.Texts(), tc.wantSecond, v)
			}
			if tc.wantFirst == tc.wantSecond {
				t.Fatal("test case expects distinct adjacent labels")
			}
		})
	}
}

func TestSliderBubbleKeyboardActivationAndZeroIdleFrames(t *testing.T) {
	v := 40.0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(48, 24).Gap(16).Children(func() {
			c.Key("level")
			slider.Slider(c, &v, 0, 100, slider.Options{
				Label:        "Level",
				Step:         10,
				FormatBubble: func(val float64) string { return fmt.Sprintf("B:%0.f", val) },
			})
			ui.Button(c, "Next")
		})
	}, 340, 200)

	// Tab keyboard focus shows the bubble and settles to 0 idle frames.
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if !tt.HasText("B:40") || tt.FramePending() {
		t.Fatalf("keyboard focus bubble did not show or settle: text=%t pending=%t", tt.HasText("B:40"), tt.FramePending())
	}
	tt.Key(0, ui.KeyRight)
	if v != 50 || !tt.HasText("B:50") {
		t.Fatalf("arrow key did not update focused bubble: v=%g text=%t", v, tt.HasText("B:50"))
	}
	// Tabbing away closes the bubble cleanly.
	tt.Key(0, ui.KeyTab)
	tt.Advance(time.Second)
	if tt.HasText("B:50") || tt.FramePending() {
		t.Fatalf("blur did not retract bubble to idle: text=%t pending=%t", tt.HasText("B:50"), tt.FramePending())
	}

	// Pointer click + release, then arrow key nudge shows a temporary bubble and settles.
	a := sliderAccess(t, tt, ui.RoleSlider, "Level")
	x, y := sliderPoint(a, 0.5)
	tt.ClickAt(x, y)
	tt.Advance(time.Second)
	if tt.HasText("B:50") || tt.FramePending() {
		t.Fatalf("click release left bubble open: text=%t pending=%t", tt.HasText("B:50"), tt.FramePending())
	}
	tt.Key(0, ui.KeyRight)
	tt.Advance(120 * time.Millisecond)
	if v != 60 || !tt.HasText("B:60") {
		t.Fatalf("arrow nudge after pointer focus did not show bubble: v=%g texts=%v", v, tt.Texts())
	}
	tt.Advance(2 * time.Second)
	if tt.HasText("B:60") || tt.FramePending() {
		t.Fatalf("keyboard nudge bubble did not expire cleanly: text=%t pending=%t", tt.HasText("B:60"), tt.FramePending())
	}
}

func TestSliderBubbleUnclippedInClippedCardAndTopFlip(t *testing.T) {
	t.Run("escapes-clipped-card", func(t *testing.T) {
		v := 50.0
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tok := theme.TokensForAppearance(app)
		var cardHandle ui.Handle
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
				// Compact card with explicit Clip positioned well below the top of the window.
				ui.Column(c).Absolute().Left(24).Top(80).Width(272).Padding(6).Radius(8).
					Background(tok.Surface.Base).Clip().Bind(&cardHandle).Children(func() {
					c.Key("card-slider")
					slider.Slider(c, &v, 0, 100, slider.Options{
						Label:        "Card Level",
						ReduceMotion: true,
					})
				})
			})
		}, 320, 180)

		a := sliderAccess(t, tt, ui.RoleSlider, "Card Level")
		x, y := sliderPoint(a, 0.5)
		tt.Press(x, y)
		if !tt.HasText("50") {
			t.Fatal("bubble text missing inside clipped card")
		}
		// Bubble fill (tok.Text.Primary) must paint ABOVE the clipped card's top edge (y < 80).
		aboveCard := image.Rect(int(x)-24, 44, int(x)+24, 79)
		hits := countMatchingPixels(tt.Image(), aboveCard, uiColorRGBA(tok.Text.Primary), 12)
		if hits < 60 {
			t.Fatalf("bubble appears clipped by parent card: only %d inverse pixels above y=80", hits)
		}
		tt.Release(x, y)
	})

	t.Run("flips-below-near-top-edge", func(t *testing.T) {
		v := 50.0
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tok := theme.TokensForAppearance(app)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(app.Theme)
			ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(4, 24, 24, 24).Children(func() {
				c.Key("top-slider")
				slider.Slider(c, &v, 0, 100, slider.Options{
					Label:        "Top Level",
					ReduceMotion: true,
				})
			})
		}, 320, 140)

		a := sliderAccess(t, tt, ui.RoleSlider, "Top Level")
		x, y := sliderPoint(a, 0.5)
		tt.Press(x, y)
		belowThumb := image.Rect(int(x)-24, int(a.Bounds.Y+a.Bounds.H), int(x)+24, int(a.Bounds.Y+a.Bounds.H)+40)
		hits := countMatchingPixels(tt.Image(), belowThumb, uiColorRGBA(tok.Text.Primary), 12)
		if hits < 60 {
			t.Fatalf("top-edge bubble did not flip below thumb: only %d inverse pixels in %v", hits, belowThumb)
		}
		tt.Release(x, y)
	})
}

func TestSliderBubbleVelocityTiltAndReduceMotion(t *testing.T) {
	captureBubbleRegion := func(tt *ui.Tester, a ui.AccessInfo, frac float32) []byte {
		x, y := sliderPoint(a, frac)
		img := tt.Image()
		r := image.Rect(int(x)-32, int(y)-52, int(x)+32, int(y)-8).Intersect(img.Bounds())
		out := make([]byte, 0, r.Dx()*r.Dy()*4)
		for py := r.Min.Y; py < r.Max.Y; py++ {
			row := img.Pix[img.PixOffset(r.Min.X, py):img.PixOffset(r.Max.X, py)]
			out = append(out, row...)
		}
		return out
	}

	bubbleTopCentroidX := func(tt *ui.Tester, a ui.AccessInfo, frac float32) (cx float64, cy float64, ok bool) {
		x, y := sliderPoint(a, frac)
		img := tt.Image()
		tok := theme.TokensFor(theme.Theme(true))
		want := uiColorRGBA(tok.Text.Primary)
		// Inspect the upper portion of the bubble above the thumb (pivot sits ~16 DIP above thumb center).
		r := image.Rect(int(x)-44, int(y)-52, int(x)+44, int(y)-32).Intersect(img.Bounds())
		var sumX, sumY float64
		count := 0
		for py := r.Min.Y; py < r.Max.Y; py++ {
			for px := r.Min.X; px < r.Max.X; px++ {
				if colorClose(img.RGBAAt(px, py), want, 20) {
					sumX += float64(px)
					sumY += float64(py)
					count++
				}
			}
		}
		if count < 20 {
			return 0, 0, false
		}
		return sumX / float64(count), sumY / float64(count), true
	}

	// Capture upright references at 20% and 80% under ReduceMotion.
	refVal := 80.0
	refTT := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Padding(56, 24).Children(func() {
			c.Key("tilt")
			slider.Slider(c, &refVal, 0, 100, slider.Options{Label: "Tilt", ReduceMotion: true})
		})
	}, 360, 180)
	refA := sliderAccess(t, refTT, ui.RoleSlider, "Tilt")
	rx80, ry := sliderPoint(refA, 0.8)
	refTT.Press(rx80, ry)
	if refTT.FramePending() {
		t.Fatal("instance ReduceMotion left frames pending on press")
	}
	uprightRef := captureBubbleRegion(refTT, refA, 0.8)
	upright80X, upright80Y, ok := bubbleTopCentroidX(refTT, refA, 0.8)
	if !ok {
		t.Fatal("failed to locate upright 80% bubble pixels")
	}
	refTT.Release(rx80, ry)

	refVal = 20.0
	refTT.Frame()
	rx20, _ := sliderPoint(refA, 0.2)
	refTT.Press(rx20, ry)
	upright20X, upright20Y, ok := bubbleTopCentroidX(refTT, refA, 0.2)
	if !ok {
		t.Fatal("failed to locate upright 20% bubble pixels")
	}
	refTT.Release(rx20, ry)

	// Perform a rapid horizontal drag left->right (20% -> 80%): top of bubble must tilt LEFT (negative Rotate).
	v := 20.0
	reduced := false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Background(theme.TokensFor(c.Theme()).Surface.Canvas).Padding(56, 24).Children(func() {
			c.Key("tilt")
			slider.Slider(c, &v, 0, 100, slider.Options{Label: "Tilt", ReduceMotion: reduced})
		})
	}, 360, 180)
	a := sliderAccess(t, tt, ui.RoleSlider, "Tilt")
	xStart, y := sliderPoint(a, 0.2)
	xEnd, _ := sliderPoint(a, 0.8)
	pivotY := float64(y) - 16 // thumb top (y-9) minus 7 DIP bubble gap

	tt.Press(xStart, y)
	tt.Advance(240 * time.Millisecond)
	for _, frac := range []float32{0.25, 0.35, 0.45, 0.55, 0.65, 0.73, 0.80} {
		fx, _ := sliderPoint(a, frac)
		tt.Move(fx, y)
		tt.Advance(17 * time.Millisecond)
	}
	tt.Advance(17 * time.Millisecond)
	tilted := captureBubbleRegion(tt, a, 0.8)
	if bytes.Equal(tilted, uprightRef) {
		t.Fatal("fast horizontal drag did not visibly tilt the bubble")
	}
	rightDragX, _, ok := bubbleTopCentroidX(tt, a, 0.8)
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
		tt.Move(fx, y)
		tt.Advance(17 * time.Millisecond)
	}
	for range 12 {
		tt.Advance(17 * time.Millisecond)
		leftDragX, _, ok := bubbleTopCentroidX(tt, a, 0.2)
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
	tt.Move(xEnd, y)
	tt.Advance(time.Second)
	settled := captureBubbleRegion(tt, a, 0.8)
	if !bytes.Equal(settled, uprightRef) {
		t.Fatal("holding still after fast drag did not settle the bubble upright")
	}
	if tt.FramePending() {
		t.Fatal("settled held bubble kept requesting frames")
	}

	// Enabling ReduceMotion mid-drag snaps immediately without overshoot or pending frames.
	tt.Move(xStart, y)
	tt.Advance(16 * time.Millisecond)
	tt.Move(xEnd, y)
	reduced = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("enabling ReduceMotion mid-drag left frames pending")
	}
	if !bytes.Equal(captureBubbleRegion(tt, a, 0.8), uprightRef) {
		t.Fatal("enabling ReduceMotion mid-drag did not snap bubble upright")
	}
	tt.Release(xEnd, y)

	// System Preferences.ReduceMotion also produces upright instant bubble and zero idle frames.
	reduced = false
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Press(xStart, y)
	tt.Advance(16 * time.Millisecond)
	tt.Move(xEnd, y)
	if tt.FramePending() || !bytes.Equal(captureBubbleRegion(tt, a, 0.8), uprightRef) {
		t.Fatalf("system ReduceMotion failed: pending=%t", tt.FramePending())
	}
	tt.Release(xEnd, y)
	if tt.FramePending() {
		t.Fatal("system ReduceMotion left frames pending after release")
	}

	// Inactive window suppresses active bubble and leaves zero pending frames.
	tt.SetPreferences(ui.Preferences{})
	tt.Press(xEnd, y)
	tt.Advance(200 * time.Millisecond)
	tt.SetWindowActive(false)
	tt.Frame()
	if tt.HasText("80") || tt.FramePending() {
		t.Fatalf("inactive window kept bubble or frames running: text=%t pending=%t", tt.HasText("80"), tt.FramePending())
	}
}

func TestRangeSliderSingleActiveEndpointBubbleAndOutsideRelease(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		t.Run(fmt.Sprintf("rtl=%t", rtl), func(t *testing.T) {
			low, high := 20.0, 80.0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Padding(52, 24).Children(func() {
					c.Key("budget")
					slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{
						Label:        "Budget",
						Step:         5,
						FormatBubble: func(val float64) string { return fmt.Sprintf("R:%0.f", val) },
					})
				})
			}, 360, 200)
			if rtl {
				tt.SetDirection(ui.RightToLeft)
			}
			if tt.HasText("R:20") || tt.HasText("R:80") || tt.FramePending() {
				t.Fatal("range slider showed bubble or pending frames at rest")
			}

			minThumb := sliderAccess(t, tt, ui.RoleSlider, "Budget minimum")
			maxThumb := sliderAccess(t, tt, ui.RoleSlider, "Budget maximum")

			// Drag low thumb vertically outside the slider row and release outside.
			lx, ly := minThumb.Bounds.X+minThumb.Bounds.W/2, minThumb.Bounds.Y+minThumb.Bounds.H/2
			tt.Press(lx, ly)
			tt.Advance(200 * time.Millisecond)
			if !tt.HasText("R:20") || tt.HasText("R:80") {
				t.Fatalf("low drag must show only low bubble: texts=%v", tt.Texts())
			}
			tt.Move(lx, ly+70)
			tt.Release(lx, ly+70)
			tt.Advance(time.Second)
			if tt.HasText("R:20") || tt.FramePending() {
				t.Fatalf("release outside range slider left bubble stuck: texts=%v pending=%t", tt.Texts(), tt.FramePending())
			}

			// Drag high thumb shows only high bubble.
			hx, hy := maxThumb.Bounds.X+maxThumb.Bounds.W/2, maxThumb.Bounds.Y+maxThumb.Bounds.H/2
			tt.Press(hx, hy)
			tt.Advance(200 * time.Millisecond)
			if !tt.HasText("R:80") || tt.HasText("R:20") {
				t.Fatalf("high drag must show only high bubble: texts=%v", tt.Texts())
			}
			tt.Release(hx, hy)
			tt.Advance(time.Second)
			if tt.HasText("R:80") || tt.FramePending() {
				t.Fatalf("high release left bubble or frames pending: texts=%v pending=%t", tt.Texts(), tt.FramePending())
			}

			// Keyboard Shift+Tab switches from maximum thumb to minimum thumb, showing only active endpoint.
			tt.Key(ui.Shift, ui.KeyTab)
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText("R:20") || tt.HasText("R:80") {
				t.Fatalf("Shift+Tab to minimum did not switch active bubble: texts=%v", tt.Texts())
			}
			tt.Key(0, ui.KeyTab)
			tt.Advance(250 * time.Millisecond)
			if !tt.HasText("R:80") || tt.HasText("R:20") {
				t.Fatalf("Tab to maximum did not switch active bubble: texts=%v", tt.Texts())
			}

			// Equal overlapping bounds still show only a single bubble.
			low, high = 50, 50
			tt.Frame()
			tt.Advance(250 * time.Millisecond)
			count := 0
			for _, txt := range tt.Texts() {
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
	for _, cause := range []string{"disabled-opt", "disabled-ancestor", "late-disabled", "hidden-route", "window-hidden", "rebind"} {
		t.Run(cause, func(t *testing.T) {
			first, second := 50.0, 50.0
			ptr := &first
			optDisabled, ancestorDisabled, lateDisabled, hidden := false, false, false, false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(52, 24).Disabled(ancestorDisabled).Hidden(hidden).Children(func() {
					c.Key("cancel-bubble")
					ctrl := slider.Slider(c, ptr, 0, 100, slider.Options{
						Label:        "Cancelable",
						Disabled:     optDisabled,
						FormatBubble: func(v float64) string { return fmt.Sprintf("C:%0.f", v) },
					})
					if lateDisabled {
						ctrl.Disabled(true)
					}
				})
			}, 320, 160)

			a := sliderAccess(t, tt, ui.RoleSlider, "Cancelable")
			x, y := sliderPoint(a, 0.5)
			tt.Press(x, y)
			tt.Advance(200 * time.Millisecond)
			if !tt.HasText("C:50") {
				t.Fatal("bubble did not open before cancellation")
			}

			switch cause {
			case "disabled-opt":
				optDisabled = true
			case "disabled-ancestor":
				ancestorDisabled = true
			case "late-disabled":
				lateDisabled = true
			case "hidden-route":
				hidden = true
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "rebind":
				ptr = &second
			}
			tt.Frame()
			tt.Frame()
			tt.Advance(500 * time.Millisecond)
			if tt.HasText("C:50") || tt.FramePending() {
				t.Fatalf("cause %s did not cancel bubble cleanly: texts=%v pending=%t", cause, tt.Texts(), tt.FramePending())
			}
		})
	}
}

func TestSliderInputShowsBubbleOnDrag(t *testing.T) {
	v := 45.0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(52, 24).Children(func() {
			c.Key("sync-input")
			slider.SliderInput(c, &v, 0, 100, slider.SliderInputOptions{
				Options: slider.Options{
					Label:        "Volume",
					Step:         1,
					FormatBubble: func(val float64) string { return fmt.Sprintf("S:%0.f", val) },
				},
				InputLabel: "Exact volume",
			})
		})
	}, 360, 180)
	if tt.HasText("S:45") {
		t.Fatal("SliderInput bubble visible at rest")
	}
	a := sliderAccess(t, tt, ui.RoleSlider, "Volume")
	x, y := sliderPoint(a, 0.75)
	tt.Press(x, y)
	tt.Advance(200 * time.Millisecond)
	if v != 75 || !tt.HasText("S:75") {
		t.Fatalf("SliderInput drag did not show bubble or sync value: v=%g texts=%v", v, tt.Texts())
	}
	tt.Release(x, y)
	tt.Advance(time.Second)
	if tt.HasText("S:75") || tt.FramePending() {
		t.Fatalf("SliderInput bubble did not settle on release: texts=%v pending=%t", tt.Texts(), tt.FramePending())
	}
}

func TestRangeSliderTrackPressOutsideReleaseAndAdjacentClick(t *testing.T) {
	for _, hideBubble := range []bool{false, true} {
		for _, releaseOutOfWindow := range []bool{false, true} {
			name := fmt.Sprintf("hideBubble=%t/outOfWindow=%t", hideBubble, releaseOutOfWindow)
			t.Run(name, func(t *testing.T) {
				low, high := 20.0, 80.0
				clicks := 0
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					ui.Column(c).Fill().Padding(52, 24).Gap(28).Children(func() {
						c.Key("budget")
						slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{
							Label:        "Budget",
							Step:         5,
							HideBubble:   hideBubble,
							FormatBubble: func(val float64) string { return fmt.Sprintf("B:%.0f", val) },
						})
						if ui.Button(c, "After").Clicked() {
							clicks++
						}
					})
				}, 360, 220)

				group := sliderAccess(t, tt, ui.RoleGroup, "Budget")
				btn := sliderAccess(t, tt, ui.RoleButton, "After")
				bx, by := btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2

				// Press on the empty track between the two thumbs (at 35% -> moves low).
				tx, ty := sliderPoint(group, 0.35)
				tt.Press(tx, ty)
				tt.Advance(200 * time.Millisecond)
				if !hideBubble && !tt.HasText("B:35") {
					t.Fatalf("track press did not show active bubble: low=%g texts=%v", low, tt.Texts())
				}

				// Drag vertically outside the slider row (or outside the window) and release.
				if releaseOutOfWindow {
					tt.Move(tx, 260)
					tt.Release(tx, 260)
				} else {
					tt.Move(bx, by)
					tt.Release(bx, by)
				}
				tt.Advance(time.Second)
				if tt.HasText("B:35") || tt.FramePending() {
					t.Fatalf("bubble stayed stuck after track-press outside release: texts=%v pending=%t", tt.Texts(), tt.FramePending())
				}

				// Immediately click the adjacent button without any prior buttonless move;
				// the very first click must land on the button (no stale overlay catcher).
				tt.Press(bx, by)
				tt.Release(bx, by)
				if clicks != 1 {
					t.Fatalf("first click on adjacent button after range release was swallowed: clicks=%d", clicks)
				}
			})
		}
	}
}

func TestRangeSliderHostWriteDoesNotStealFocusOrBubble(t *testing.T) {
	low, high := 20.0, 80.0
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true})
	tok := theme.TokensForAppearance(app)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(app.Theme)
		ui.Column(c).Fill().Background(tok.Surface.Canvas).Padding(52, 24).Children(func() {
			c.Key("budget")
			slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{
				Label:        "Budget",
				Step:         5,
				ReduceMotion: true,
				FormatBubble: func(val float64) string { return fmt.Sprintf("F:%.0f", val) },
			})
		})
	}, 360, 200)

	// Tab focuses the minimum thumb and shows its focus ring + bubble.
	tt.Key(0, ui.KeyTab)
	if !sliderAccess(t, tt, ui.RoleSlider, "Budget minimum").Focused {
		t.Fatal("Tab did not focus minimum thumb")
	}
	if !tt.HasText("F:20") || tt.HasText("F:80") {
		t.Fatalf("expected only minimum bubble F:20, got %v", tt.Texts())
	}

	// Host externally mutates high while minimum has keyboard focus.
	high = 65
	tt.Frame()

	// Bubble, accessibility focus, and painted HC focus ring must all remain on minimum.
	if !tt.HasText("F:20") || tt.HasText("F:65") {
		t.Fatalf("external host write to high hijacked bubble: %v", tt.Texts())
	}
	minThumb := sliderAccess(t, tt, ui.RoleSlider, "Budget minimum")
	maxThumb := sliderAccess(t, tt, ui.RoleSlider, "Budget maximum")
	if !minThumb.Focused || maxThumb.Focused {
		t.Fatalf("external host write moved focus: min=%t max=%t", minThumb.Focused, maxThumb.Focused)
	}
	img := tt.Image()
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
	tt.Key(0, ui.KeyRight)
	if low != 25 || high != 65 {
		t.Fatalf("KeyRight after external high write edited wrong endpoint: low=%g high=%g", low, high)
	}
	if !tt.HasText("F:25") || tt.HasText("F:65") {
		t.Fatalf("bubble after KeyRight did not track minimum: %v", tt.Texts())
	}
}

func TestRangeSliderReduceMotionZeroPendingFramesOnPressAndRelease(t *testing.T) {
	for _, target := range []string{"knob", "track"} {
		t.Run(target, func(t *testing.T) {
			low, high := 20.0, 80.0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Fill().Padding(52, 24).Children(func() {
					c.Key("budget")
					slider.RangeSlider(c, &low, &high, 0, 100, slider.Options{
						Label:        "Budget",
						Step:         5,
						ReduceMotion: true,
						FormatBubble: func(val float64) string { return fmt.Sprintf("RM:%.0f", val) },
					})
				})
			}, 360, 200)
			if tt.FramePending() {
				t.Fatal("resting reduced-motion range slider left frames pending")
			}

			var x, y float32
			if target == "knob" {
				minThumb := sliderAccess(t, tt, ui.RoleSlider, "Budget minimum")
				x, y = minThumb.Bounds.X+minThumb.Bounds.W/2, minThumb.Bounds.Y+minThumb.Bounds.H/2
			} else {
				group := sliderAccess(t, tt, ui.RoleGroup, "Budget")
				x, y = sliderPoint(group, 0.35)
			}

			tt.Press(x, y)
			if tt.FramePending() {
				t.Fatalf("reduced-motion range slider requested frames immediately on %s press", target)
			}
			wantLabel := fmt.Sprintf("RM:%.0f", low)
			if !tt.HasText(wantLabel) {
				t.Fatalf("reduced-motion range slider did not show bubble immediately on %s press: %v", target, tt.Texts())
			}

			tt.Release(x, y)
			if tt.FramePending() {
				t.Fatalf("reduced-motion range slider requested frames immediately on %s release", target)
			}
			if tt.HasText(wantLabel) {
				t.Fatalf("reduced-motion range slider did not close bubble immediately on %s release: %v", target, tt.Texts())
			}
		})
	}
}

func TestSliderBubbleRebindZeroLayoutDoesNotFlashAndPreservesFadeOut(t *testing.T) {
	t.Run("same-owner-fade-out-preserved", func(t *testing.T) {
		v := 80.0
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Padding(52, 24).Children(func() {
				c.Key("fade")
				slider.Slider(c, &v, 0, 100, slider.Options{
					Label:        "Fade",
					FormatBubble: func(val float64) string { return fmt.Sprintf("F:%.0f", val) },
				})
			})
		}, 340, 180)
		a := sliderAccess(t, tt, ui.RoleSlider, "Fade")
		x, y := sliderPoint(a, 0.8)
		tt.Press(x, y)
		tt.Advance(240 * time.Millisecond)
		if !tt.HasText("F:80") {
			t.Fatalf("bubble did not open: %v", tt.Texts())
		}
		tt.Release(x, y)
		tt.Advance(16 * time.Millisecond)
		if !tt.HasText("F:80") || !tt.FramePending() {
			t.Fatalf("same-owner release skipped exit fade-out: texts=%v pending=%t", tt.Texts(), tt.FramePending())
		}
		tt.Advance(time.Second)
		if tt.HasText("F:80") || tt.FramePending() {
			t.Fatalf("same-owner exit fade-out did not settle: texts=%v pending=%t", tt.Texts(), tt.FramePending())
		}
	})

	t.Run("single-rebind-zero-layout-no-flash", func(t *testing.T) {
		first, second := 80.0, 20.0
		ptr := &first
		boxW := float32(280)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Padding(52, 24).Children(func() {
				ui.Box(c).Width(boxW).Children(func() {
					c.Key("rebind-single")
					slider.Slider(c, ptr, 0, 100, slider.Options{
						Label:        "Volume",
						ReduceMotion: true,
						FormatBubble: func(val float64) string { return fmt.Sprintf("V:%.0f", val) },
					})
				})
			})
		}, 360, 180)

		// Establish a valid anchor and label on the first binding.
		tt.Key(0, ui.KeyTab)
		if !tt.HasText("V:80") {
			t.Fatalf("initial focused bubble missing: %v", tt.Texts())
		}

		// Rebind to second while collapsing layout width to zero, then activate via keyboard.
		ptr = &second
		boxW = 0
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if tt.HasText("V:80") || tt.HasText("V:20") {
			t.Fatalf("zero-layout rebind flashed stale or unanchored bubble: %v", tt.Texts())
		}

		// Restore geometry: bubble now opens cleanly with the new owner's value.
		boxW = 280
		tt.Frame()
		tt.Frame()
		if !tt.HasText("V:20") || tt.HasText("V:80") {
			t.Fatalf("restored geometry did not show new owner bubble: %v", tt.Texts())
		}
	})

	t.Run("range-rebind-zero-layout-resets-thumb-and-anchor", func(t *testing.T) {
		low1, high1 := 10.0, 90.0
		low2, high2 := 30.0, 70.0
		loPtr, hiPtr := &low1, &high1
		boxW := float32(280)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(true))
			ui.Column(c).Fill().Padding(52, 24).Children(func() {
				ui.Box(c).Width(boxW).Children(func() {
					c.Key("rebind-range")
					slider.RangeSlider(c, loPtr, hiPtr, 0, 100, slider.Options{
						Label:        "Range",
						ReduceMotion: true,
						FormatBubble: func(val float64) string { return fmt.Sprintf("R:%.0f", val) },
					})
				})
			})
		}, 360, 180)

		// Focus the maximum thumb so lastThumbIdx becomes 1 with anchor at R:90.
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyTab)
		if !tt.HasText("R:90") {
			t.Fatalf("maximum thumb bubble missing: %v", tt.Texts())
		}

		// Rebind under zero layout and activate; old label/thumb must not flash.
		loPtr, hiPtr = &low2, &high2
		boxW = 0
		tt.Frame()
		tt.Key(0, ui.KeyTab)
		if tt.HasText("R:90") || tt.HasText("R:70") || tt.HasText("R:30") {
			t.Fatalf("zero-layout range rebind flashed bubble: %v", tt.Texts())
		}

		boxW = 280
		tt.Frame()
		tt.Frame()
		if !tt.HasText("R:30") || tt.HasText("R:90") {
			t.Fatalf("restored range slider did not show minimum thumb bubble: %v", tt.Texts())
		}
	})
}
