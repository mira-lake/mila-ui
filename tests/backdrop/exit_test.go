package backdrop_test

import (
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHexagonExitChoreographyAllStylesAndAppearances(t *testing.T) {
	styles := []backdrop.HexagonExitStyle{
		backdrop.HexagonExitRipple,
		backdrop.HexagonExitZoomFade,
		backdrop.HexagonExitSweep,
	}
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}

	for _, style := range styles {
		for _, mode := range modes {
			for _, hc := range []bool{false, true} {
				completed := 0
				opts := backdrop.HexagonOptions{
					CellSize:     72,
					CellGap:      3,
					NoEdgeFade:   true,
					ExitStyle:    style,
					ExitDuration: 340 * time.Millisecond,
					OnExitComplete: func() {
						completed++
					},
				}
				tt := renderBackdrop(t, mode, hc, &opts, nil)
				rest := cloneImage(tt.Image())
				bg := rest.RGBAAt(0, 0)

				if tt.FramePending() {
					t.Fatalf("%s/%s/hc=%v: resting backdrop must not request frames", style, mode, hc)
				}
				if mode == theme.AppearanceBlack && (bg.R != 0 || bg.G != 0 || bg.B != 0) {
					t.Fatalf("OLED canvas pixel = %+v, want pure #000000", bg)
				}

				// Flip Dismissed false -> true: starts one finite exit transition.
				opts.Dismissed = true
				tt.Frame()
				if !tt.FramePending() {
					t.Fatalf("%s/%s/hc=%v: expected active exit animation after Dismissed=true", style, mode, hc)
				}
				if completed != 0 {
					t.Fatalf("%s/%s/hc=%v: OnExitComplete fired prematurely at t=0", style, mode, hc)
				}

				// Mid-transition frame must differ from both resting honeycomb and bare canvas.
				// Ripple uses an ease-out wavefront that expands past center earlier (~105ms).
				sampleAt := 170 * time.Millisecond
				if style == backdrop.HexagonExitRipple {
					sampleAt = 105 * time.Millisecond
				}
				tt.Advance(sampleAt)
				mid := cloneImage(tt.Image())
				if !tt.FramePending() {
					t.Fatalf("%s/%s/hc=%v: exit animation stopped early at %v", style, mode, hc, sampleAt)
				}
				if pixelDiffCount(rest, mid) == 0 {
					t.Fatalf("%s/%s/hc=%v: mid-exit pixels did not change from resting honeycomb", style, mode, hc)
				}
				if nonUniformPixelsInRect(mid, image.Rect(20, 20, 620, 400), bg) == 0 {
					t.Fatalf("%s/%s/hc=%v: mid-exit cleared everything too early at %v", style, mode, hc, sampleAt)
				}

				// Style-specific spatial clearing checks mid-flight.
				switch style {
				case backdrop.HexagonExitRipple:
					// Origin center around (320, 202) should already be clear while far corner still has seams.
					centerBox := image.Rect(290, 172, 350, 232)
					cornerBox := image.Rect(24, 24, 120, 110)
					if d := nonUniformPixelsInRect(mid, centerBox, bg); d != 0 {
						t.Fatalf("ripple/%s/hc=%v: center origin still had %d non-bg pixels at %v", mode, hc, d, sampleAt)
					}
					if nonUniformPixelsInRect(mid, cornerBox, bg) == 0 {
						t.Fatalf("ripple/%s/hc=%v: outer corner already cleared at %v", mode, hc, sampleAt)
					}
				case backdrop.HexagonExitSweep:
					// Upper band should already be clear while lower band still shows seams.
					topBand := image.Rect(40, 24, 600, 90)
					bottomBand := image.Rect(40, 320, 600, 396)
					if d := nonUniformPixelsInRect(mid, topBand, bg); d != 0 {
						t.Fatalf("sweep/%s/hc=%v: upper band still had %d non-bg pixels at midpoint", mode, hc, d)
					}
					if nonUniformPixelsInRect(mid, bottomBand, bg) == 0 {
						t.Fatalf("sweep/%s/hc=%v: lower band already cleared at midpoint", mode, hc)
					}
				}

				// OLED pure black must never fill tile interiors with gray wash during exit.
				// Local (338, 195) -> screen (358, 215) is dead-center inside cell (Col:4, Row:3).
				if mode == theme.AppearanceBlack {
					px := mid.RGBAAt(358, 215)
					if px.R != 0 || px.G != 0 || px.B != 0 {
						t.Fatalf("OLED/%s/hc=%v: tile interior pixel = %+v, want pure #000000", style, hc, px)
					}
				}

				// Advance past full duration: completely clear, zero frames, OnExitComplete fired once.
				tt.Advance(390*time.Millisecond - sampleAt)
				done := cloneImage(tt.Image())
				if tt.FramePending() {
					t.Fatalf("%s/%s/hc=%v: settled dismissed backdrop must request zero animation frames", style, mode, hc)
				}
				if completed != 1 {
					t.Fatalf("%s/%s/hc=%v: OnExitComplete count = %d, want 1", style, mode, hc, completed)
				}
				if rem := nonUniformPixelsInRect(done, done.Bounds(), bg); rem != 0 {
					t.Fatalf("%s/%s/hc=%v: settled dismissed backdrop left %d painted pixels", style, mode, hc, rem)
				}

				// Extra frames and pointer movement while settled dismissed must remain completely idle and blank.
				tt.Move(320, 210)
				tt.Frame()
				if tt.FramePending() {
					t.Fatalf("%s/%s/hc=%v: pointer move on settled dismissed backdrop scheduled frames", style, mode, hc)
				}
				if completed != 1 {
					t.Fatalf("%s/%s/hc=%v: OnExitComplete refired on steady dismissed rebuild (%d)", style, mode, hc, completed)
				}
				if rem := nonUniformPixelsInRect(tt.Image(), tt.Image().Bounds(), bg); rem != 0 {
					t.Fatalf("%s/%s/hc=%v: hover on settled dismissed backdrop painted %d pixels", style, mode, hc, rem)
				}
			}
		}
	}
}

func TestHexagonInitiallyDismissedSkipsPaintAndCallback(t *testing.T) {
	completed := 0
	opts := backdrop.HexagonOptions{
		Dismissed: true,
		ExitStyle: backdrop.HexagonExitRipple,
		OnExitComplete: func() {
			completed++
		},
	}
	tt := renderBackdrop(t, theme.AppearanceBlack, false, &opts, nil)
	img := cloneImage(tt.Image())
	bg := color.RGBA{0, 0, 0, 255}
	if rem := nonUniformPixelsInRect(img, img.Bounds(), bg); rem != 0 {
		t.Fatalf("initially dismissed backdrop painted %d pixels, want 0", rem)
	}
	if tt.FramePending() {
		t.Fatal("initially dismissed backdrop must request zero frames")
	}
	if completed != 0 {
		t.Fatalf("initially dismissed backdrop fired OnExitComplete %d times, want 0", completed)
	}
}

func TestHexagonExitReduceMotionImmediateAndCallbackOnce(t *testing.T) {
	for _, viaPolicy := range []bool{false, true} {
		completed := 0
		dismissed := false
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark})
		tt := ui.NewTester(func(c *ui.Context) {
			theme.Adopt(c, app)
			if viaPolicy {
				motion.Adopt(c, motion.Policy{ReduceMotion: true})
			}
			tok := theme.TokensOf(c)
			ui.Box(c).Fill().Background(tok.Surface.Canvas).Children(func() {
				c.Key("hex")
				backdrop.Hexagon(c, backdrop.HexagonOptions{
					NoEdgeFade:   true,
					Dismissed:    dismissed,
					ExitStyle:    backdrop.HexagonExitZoomFade,
					ReduceMotion: !viaPolicy,
					OnExitComplete: func() {
						completed++
					},
				}, nil)
			})
		}, 480, 320)

		rest := cloneImage(tt.Image())
		bg := rest.RGBAAt(0, 0)
		if nonUniformPixelsInRect(rest, rest.Bounds(), bg) == 0 {
			t.Fatalf("viaPolicy=%v: expected resting honeycomb before dismiss", viaPolicy)
		}

		dismissed = true
		tt.Frame()
		if tt.FramePending() {
			t.Fatalf("viaPolicy=%v: ReduceMotion dismiss must settle immediately with zero frames", viaPolicy)
		}
		if completed != 1 {
			t.Fatalf("viaPolicy=%v: OnExitComplete count = %d, want 1", viaPolicy, completed)
		}
		if rem := nonUniformPixelsInRect(tt.Image(), tt.Image().Bounds(), bg); rem != 0 {
			t.Fatalf("viaPolicy=%v: ReduceMotion dismiss left %d painted pixels", viaPolicy, rem)
		}

		// Subsequent frames must not re-fire OnExitComplete.
		tt.Frame()
		if completed != 1 {
			t.Fatalf("viaPolicy=%v: OnExitComplete refired (%d)", viaPolicy, completed)
		}
	}
}

func TestHexagonExitRearmAndMidExitCancellation(t *testing.T) {
	completed := 0
	opts := backdrop.HexagonOptions{
		CellSize:     72,
		CellGap:      3,
		NoEdgeFade:   true,
		ExitStyle:    backdrop.HexagonExitRipple,
		ExitDuration: 240 * time.Millisecond,
		OnExitComplete: func() {
			completed++
		},
	}
	tt := renderBackdrop(t, theme.AppearanceDark, false, &opts, nil)
	rest := cloneImage(tt.Image())
	bg := rest.RGBAAt(0, 0)

	// First exit completes cleanly.
	opts.Dismissed = true
	tt.Frame()
	tt.Advance(280 * time.Millisecond)
	if tt.FramePending() || completed != 1 {
		t.Fatalf("after first exit: pending=%v completed=%d", tt.FramePending(), completed)
	}
	if rem := nonUniformPixelsInRect(tt.Image(), tt.Image().Bounds(), bg); rem != 0 {
		t.Fatalf("after first exit left %d pixels", rem)
	}

	// Re-arm: true -> false restores resting honeycomb with zero idle frames.
	opts.Dismissed = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("re-armed resting honeycomb must request zero idle frames")
	}
	if d := pixelDiffCount(rest, cloneImage(tt.Image())); d != 0 {
		t.Fatalf("re-armed honeycomb differed from original rest by %d pixels", d)
	}

	// Hover lighting works again after re-arming (screen (358, 215) = dead-center of cell Col:4, Row:3).
	tt.Move(358, 215)
	if pixelDiffCount(rest, cloneImage(tt.Image())) == 0 {
		t.Fatal("hover lighting did not resume after re-arming")
	}

	// Start a second exit with Sweep, cancel mid-flight -> restores rest without firing callback.
	opts.ExitStyle = backdrop.HexagonExitSweep
	opts.Dismissed = true
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if !tt.FramePending() {
		t.Fatal("second exit should be active at 100ms")
	}
	opts.Dismissed = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("cancelling mid-exit must return to idle immediately")
	}
	if completed != 1 {
		t.Fatalf("cancelled mid-exit must not fire OnExitComplete, got %d", completed)
	}

	// Third exit runs to completion and fires OnExitComplete a second time.
	opts.ExitStyle = backdrop.HexagonExitZoomFade
	opts.Dismissed = true
	tt.Frame()
	tt.Advance(280 * time.Millisecond)
	if tt.FramePending() || completed != 2 {
		t.Fatalf("after re-armed exit: pending=%v completed=%d, want false and 2", tt.FramePending(), completed)
	}
	if rem := nonUniformPixelsInRect(tt.Image(), tt.Image().Bounds(), bg); rem != 0 {
		t.Fatalf("after re-armed exit left %d pixels", rem)
	}
}

func TestHexagonBalancedThreeThemeRestAndHoverContrast(t *testing.T) {
	modes := []theme.AppearanceMode{
		theme.AppearanceLight,
		theme.AppearanceDark,
		theme.AppearanceBlack,
	}
	for _, mode := range modes {
		for _, hc := range []bool{false, true} {
			opts := backdrop.HexagonOptions{
				CellSize:   72,
				CellGap:    3,
				NoEdgeFade: true,
			}
			tt := renderBackdrop(t, mode, hc, &opts, nil)
			rest := cloneImage(tt.Image())
			bg := rest.RGBAAt(0, 0)
			if tt.FramePending() {
				t.Fatalf("%s/hc=%v: resting backdrop requested frames", mode, hc)
			}
			if painted := nonUniformPixelsInRect(rest, image.Rect(20, 20, 620, 400), bg); painted == 0 {
				t.Fatalf("%s/hc=%v: resting honeycomb had zero non-background seam pixels", mode, hc)
			}

			// Hover dead-center of cell (Col:4, Row:3) -> local (338, 195) -> screen (358, 215).
			tt.Move(358, 215)
			lit := cloneImage(tt.Image())
			if diff := pixelDiffCount(rest, lit); diff == 0 {
				t.Fatalf("%s/hc=%v: hovering honeycomb cell produced zero pixel delta", mode, hc)
			}
			if tt.FramePending() {
				t.Fatalf("%s/hc=%v: steady hovered cell must remain idle", mode, hc)
			}
		}
	}
}

func TestHexagonExitCompleteDeferredWhileAncestorDisabled(t *testing.T) {
	disabled := true
	dismissed := false
	completed := 0

	tt := ui.NewTester(func(c *ui.Context) {
		theme.Adopt(c, theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark}))
		ui.Box(c).Fill().Disabled(disabled).Children(func() {
			c.Key("hex")
			backdrop.Hexagon(c, backdrop.HexagonOptions{
				Dismissed:      dismissed,
				ExitDuration:   180 * time.Millisecond,
				OnExitComplete: func() { completed++ },
			}, nil).Fill()
		})
	}, 400, 300)

	// Dismiss while ancestor is disabled: completion must wait until re-enabled.
	dismissed = true
	tt.Frame()
	if completed != 0 || tt.FramePending() {
		t.Fatalf("dismiss while disabled: completed=%d pending=%v, want 0 and false", completed, tt.FramePending())
	}

	// Re-enabling delivers OnExitComplete exactly once with zero idle frames.
	disabled = false
	tt.Frame()
	if completed != 1 || tt.FramePending() {
		t.Fatalf("after re-enable: completed=%d pending=%v, want 1 and false", completed, tt.FramePending())
	}
	tt.Frame()
	if completed != 1 {
		t.Fatalf("OnExitComplete fired again on subsequent frame: %d", completed)
	}

	// Undo dismiss, disable, dismiss, then undo dismiss BEFORE re-enabling -> must NOT fire stale callback.
	dismissed = false
	tt.Frame()
	disabled = true
	tt.Frame()
	dismissed = true
	tt.Frame()
	dismissed = false
	tt.Frame()
	disabled = false
	tt.Frame()
	if completed != 1 {
		t.Fatalf("cancelled dismissal while disabled fired stale callback: %d", completed)
	}
}
