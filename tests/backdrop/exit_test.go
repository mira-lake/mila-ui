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
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
				dismissed := ui.NewSignal(false)
				opts := backdrop.HexagonOptions{
					CellSize:     72,
					CellGap:      3,
					NoEdgeFade:   true,
					Dismissed:    dismissed.Get,
					ExitStyle:    style,
					ExitDuration: 340 * time.Millisecond,
					OnExitComplete: func() {
						completed++
					},
				}
				h := renderBackdrop(t, mode, hc, opts, nil)
				rest := cloneImage(h.Image())
				bg := rest.RGBAAt(0, 0)

				if backdropScheduled(h) {
					t.Fatalf("%s/%s/hc=%v: resting backdrop must not request frames", style, mode, hc)
				}
				if mode == theme.AppearanceBlack && (bg.R != 0 || bg.G != 0 || bg.B != 0) {
					t.Fatalf("OLED canvas pixel = %+v, want pure #000000", bg)
				}

				// Flip Dismissed false -> true: starts one finite exit transition.
				dismissed.Set(true)
				h.Frame()
				if !backdropScheduled(h) {
					t.Fatalf("%s/%s/hc=%v: expected active exit animation after Dismissed=true", style, mode, hc)
				}
				if completed != 0 {
					t.Fatalf("%s/%s/hc=%v: OnExitComplete fired prematurely at t=0", style, mode, hc)
				}

				// Mid-transition frame must differ from both resting honeycomb and bare canvas,
				// and animate purely at paint time (Made == 0, Measured == 0).
				// Ripple uses an ease-out wavefront that expands past center earlier (~105ms).
				sampleAt := 170 * time.Millisecond
				if style == backdrop.HexagonExitRipple {
					sampleAt = 105 * time.Millisecond
				}
				var mid *image.RGBA
				h.AssertBudget("exit-paint-only", testkit.Budget{
					Made:     testkit.Zero,
					Measured: testkit.Zero,
				}, func() {
					h.Advance(sampleAt)
					mid = cloneImage(h.Image())
				})
				if !backdropScheduled(h) {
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
				h.Advance(390*time.Millisecond - sampleAt)
				drainBackdropPacer(h)
				done := cloneImage(h.Image())
				if backdropScheduled(h) {
					t.Fatalf("%s/%s/hc=%v: settled dismissed backdrop must request zero animation frames (frame=%v timers=%d)",
						style, mode, hc, h.FrameRequested(), h.Timers())
				}
				if completed != 1 {
					t.Fatalf("%s/%s/hc=%v: OnExitComplete count = %d, want 1", style, mode, hc, completed)
				}
				if rem := nonUniformPixelsInRect(done, done.Bounds(), bg); rem != 0 {
					t.Fatalf("%s/%s/hc=%v: settled dismissed backdrop left %d painted pixels", style, mode, hc, rem)
				}

				// Extra frames and pointer movement while settled dismissed must remain completely idle and blank.
				h.MoveTo(ui.Point{X: 320, Y: 210})
				h.Frame()
				if backdropScheduled(h) {
					t.Fatalf("%s/%s/hc=%v: pointer move on settled dismissed backdrop scheduled frames", style, mode, hc)
				}
				if completed != 1 {
					t.Fatalf("%s/%s/hc=%v: OnExitComplete refired on steady dismissed frame (%d)", style, mode, hc, completed)
				}
				if rem := nonUniformPixelsInRect(h.Image(), h.Image().Bounds(), bg); rem != 0 {
					t.Fatalf("%s/%s/hc=%v: hover on settled dismissed backdrop painted %d pixels", style, mode, hc, rem)
				}
			}
		}
	}
}

func TestHexagonInitiallyDismissedSkipsPaintAndCallback(t *testing.T) {
	completed := 0
	opts := backdrop.HexagonOptions{
		Dismissed: prop.True,
		ExitStyle: backdrop.HexagonExitRipple,
		OnExitComplete: func() {
			completed++
		},
	}
	h := renderBackdrop(t, theme.AppearanceBlack, false, opts, nil)
	img := cloneImage(h.Image())
	bg := color.RGBA{0, 0, 0, 255}
	if rem := nonUniformPixelsInRect(img, img.Bounds(), bg); rem != 0 {
		t.Fatalf("initially dismissed backdrop painted %d pixels, want 0", rem)
	}
	if backdropScheduled(h) {
		t.Fatal("initially dismissed backdrop must request zero frames")
	}
	if completed != 0 {
		t.Fatalf("initially dismissed backdrop fired OnExitComplete %d times, want 0", completed)
	}
}

func TestHexagonExitReduceMotionImmediateAndCallbackOnce(t *testing.T) {
	for _, viaPolicy := range []bool{false, true} {
		completed := 0
		dismissed := ui.NewSignal(false)
		h := testkit.New(t, func() {
			if viaPolicy {
				motion.Adopt(motion.Policy{ReduceMotion: true})
			}
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				build := func() {
					backdrop.Hexagon(backdrop.HexagonOptions{
						NoEdgeFade: true,
						Dismissed:  dismissed.Get,
						ExitStyle:  backdrop.HexagonExitZoomFade,
						OnExitComplete: func() {
							completed++
						},
					}, nil)
				}
				if !viaPolicy {
					theme.WithReducedMotion(ui.NewSignal(true), build).Style(s.Width(s.Fill), s.Height(s.Fill))
				} else {
					build()
				}
			})
		}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceDark))

		rest := cloneImage(h.Image())
		bg := rest.RGBAAt(0, 0)
		if nonUniformPixelsInRect(rest, rest.Bounds(), bg) == 0 {
			t.Fatalf("viaPolicy=%v: expected resting honeycomb before dismiss", viaPolicy)
		}

		dismissed.Set(true)
		h.Frame()
		if backdropScheduled(h) {
			t.Fatalf("viaPolicy=%v: ReduceMotion dismiss must settle immediately with zero frames", viaPolicy)
		}
		if completed != 1 {
			t.Fatalf("viaPolicy=%v: OnExitComplete count = %d, want 1", viaPolicy, completed)
		}
		if rem := nonUniformPixelsInRect(h.Image(), h.Image().Bounds(), bg); rem != 0 {
			t.Fatalf("viaPolicy=%v: ReduceMotion dismiss left %d painted pixels", viaPolicy, rem)
		}

		// Subsequent frames must not re-fire OnExitComplete.
		h.Frame()
		if completed != 1 {
			t.Fatalf("viaPolicy=%v: OnExitComplete refired (%d)", viaPolicy, completed)
		}
	}
}

func TestHexagonExitRearmAndMidExitCancellation(t *testing.T) {
	completed := 0
	dismissed := ui.NewSignal(false)
	origin := ui.NewSignal(ui.Point{X: 0.5, Y: 0.48})
	opts := backdrop.HexagonOptions{
		CellSize:     72,
		CellGap:      3,
		NoEdgeFade:   true,
		Dismissed:    dismissed.Get,
		ExitStyle:    backdrop.HexagonExitRipple,
		ExitOrigin:   origin.Get,
		ExitDuration: 240 * time.Millisecond,
		OnExitComplete: func() {
			completed++
		},
	}
	h := renderBackdrop(t, theme.AppearanceDark, false, opts, nil)
	rest := cloneImage(h.Image())
	bg := rest.RGBAAt(0, 0)

	// First exit completes cleanly.
	dismissed.Set(true)
	h.Frame()
	h.Advance(280 * time.Millisecond)
	drainBackdropPacer(h)
	if backdropScheduled(h) || completed != 1 {
		t.Fatalf("after first exit: scheduled=%v completed=%d", backdropScheduled(h), completed)
	}
	if rem := nonUniformPixelsInRect(h.Image(), h.Image().Bounds(), bg); rem != 0 {
		t.Fatalf("after first exit left %d pixels", rem)
	}

	// Re-arm: true -> false restores resting honeycomb with zero idle frames.
	dismissed.Set(false)
	h.Frame()
	if backdropScheduled(h) {
		t.Fatal("re-armed resting honeycomb must request zero idle frames")
	}
	if d := pixelDiffCount(rest, cloneImage(h.Image())); d != 0 {
		t.Fatalf("re-armed honeycomb differed from original rest by %d pixels", d)
	}

	// Hover lighting works again after re-arming (screen (358, 215) = dead-center of cell Col:4, Row:3).
	h.MoveTo(ui.Point{X: 358, Y: 215})
	if pixelDiffCount(rest, cloneImage(h.Image())) == 0 {
		t.Fatal("hover lighting did not resume after re-arming")
	}

	// Start a second exit from a new origin, cancel mid-flight -> restores rest without firing callback.
	origin.Set(ui.Point{X: 0.15, Y: 0.15})
	dismissed.Set(true)
	h.Frame()
	h.Advance(100 * time.Millisecond)
	if !backdropScheduled(h) {
		t.Fatal("second exit should be active at 100ms")
	}
	dismissed.Set(false)
	h.Frame()
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatal("cancelling mid-exit must return to idle immediately")
	}
	if completed != 1 {
		t.Fatalf("cancelled mid-exit must not fire OnExitComplete, got %d", completed)
	}

	// Third exit runs to completion and fires OnExitComplete a second time.
	origin.Set(ui.Point{X: 0.85, Y: 0.85})
	dismissed.Set(true)
	h.Frame()
	h.Advance(280 * time.Millisecond)
	drainBackdropPacer(h)
	if backdropScheduled(h) || completed != 2 {
		t.Fatalf("after re-armed exit: scheduled=%v completed=%d, want false and 2", backdropScheduled(h), completed)
	}
	if rem := nonUniformPixelsInRect(h.Image(), h.Image().Bounds(), bg); rem != 0 {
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
			h := renderBackdrop(t, mode, hc, opts, nil)
			rest := cloneImage(h.Image())
			bg := rest.RGBAAt(0, 0)
			if backdropScheduled(h) {
				t.Fatalf("%s/hc=%v: resting backdrop requested frames", mode, hc)
			}
			if painted := nonUniformPixelsInRect(rest, image.Rect(20, 20, 620, 400), bg); painted == 0 {
				t.Fatalf("%s/hc=%v: resting honeycomb had zero non-background seam pixels", mode, hc)
			}

			// Hover dead-center of cell (Col:4, Row:3) -> local (338, 195) -> screen (358, 215).
			h.MoveTo(ui.Point{X: 358, Y: 215})
			lit := cloneImage(h.Image())
			if diff := pixelDiffCount(rest, lit); diff == 0 {
				t.Fatalf("%s/hc=%v: hovering honeycomb cell produced zero pixel delta", mode, hc)
			}
			if backdropScheduled(h) {
				t.Fatalf("%s/hc=%v: steady hovered cell must remain idle", mode, hc)
			}
		}
	}
}

func TestHexagonExitCompleteDeferredWhileAncestorDisabled(t *testing.T) {
	disabled := ui.NewSignal(true)
	dismissed := ui.NewSignal(false)
	completed := 0

	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Disabled(disabled).Children(func() {
			backdrop.Hexagon(backdrop.HexagonOptions{
				Dismissed:      dismissed.Get,
				ExitDuration:   180 * time.Millisecond,
				OnExitComplete: func() { completed++ },
			}, nil)
		})
	}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceDark))

	// Dismiss while ancestor is disabled: completion must wait until re-enabled.
	dismissed.Set(true)
	h.Frame()
	if completed != 0 || backdropScheduled(h) {
		t.Fatalf("dismiss while disabled: completed=%d scheduled=%v, want 0 and false", completed, backdropScheduled(h))
	}

	// Re-enabling observes enabled paint state and delivers OnExitComplete exactly once with zero idle frames.
	disabled.Set(false)
	h.SettleFrames(2)
	if completed != 1 || backdropScheduled(h) {
		t.Fatalf("after re-enable: completed=%d scheduled=%v, want 1 and false", completed, backdropScheduled(h))
	}
	h.Frame()
	if completed != 1 {
		t.Fatalf("OnExitComplete fired again on subsequent frame: %d", completed)
	}

	// Undo dismiss, disable, dismiss, then undo dismiss BEFORE re-enabling -> must NOT fire stale callback.
	dismissed.Set(false)
	h.Frame()
	disabled.Set(true)
	h.Frame()
	dismissed.Set(true)
	h.Frame()
	dismissed.Set(false)
	h.Frame()
	disabled.Set(false)
	h.SettleFrames(2)
	if completed != 1 {
		t.Fatalf("cancelled dismissal while disabled fired stale callback: %d", completed)
	}
}

func TestHexagonExitCompleteDeferredWhileOffscreenOrHiddenAndDisabled(t *testing.T) {
	t.Run("offscreen-disabled-before-deadline", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		dismissed := ui.NewSignal(false)
		completed := 0
		var sc ui.Element

		h := testkit.New(t, func() {
			sc = ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill))
			sc.Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Disabled(disabled).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(240)).Children(func() {
						backdrop.Hexagon(backdrop.HexagonOptions{
							Dismissed:      dismissed.Get,
							ExitDuration:   200 * time.Millisecond,
							OnExitComplete: func() { completed++ },
						}, nil)
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(600))
				})
			})
		}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceDark))

		// Start animated exit while visible & enabled.
		dismissed.Set(true)
		h.Frame()
		if !backdropScheduled(h) || completed != 0 {
			t.Fatalf("expected active exit: scheduled=%v completed=%d", backdropScheduled(h), completed)
		}

		// Move backdrop offscreen and disable ancestor BEFORE exit deadline.
		sc.ScrollTo(0, 480)
		disabled.Set(true)
		h.Frame()
		h.Advance(350 * time.Millisecond)
		drainBackdropPacer(h)
		if completed != 0 {
			t.Fatalf("OnExitComplete fired while offscreen with disabled ancestor: %d", completed)
		}
		if backdropScheduled(h) {
			t.Fatalf("offscreen settled exit scheduled frames/timers: frame=%v timers=%d", h.FrameRequested(), h.Timers())
		}

		// Scroll back into view while still disabled: must stay deferred.
		sc.ScrollTo(0, 0)
		h.SettleFrames(2)
		if completed != 0 {
			t.Fatalf("OnExitComplete fired while visible but still disabled: %d", completed)
		}

		// Re-enabling confirms live enabled paint and delivers OnExitComplete once.
		disabled.Set(false)
		h.SettleFrames(2)
		if completed != 1 || backdropScheduled(h) {
			t.Fatalf("after re-enable: completed=%d scheduled=%v, want 1 and false", completed, backdropScheduled(h))
		}
	})

	t.Run("hidden-disabled-reenabled-while-hidden", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		disabled := ui.NewSignal(true)
		dismissed := ui.NewSignal(false)
		completed := 0

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Disabled(disabled).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{
					Dismissed:      dismissed.Get,
					ExitDuration:   180 * time.Millisecond,
					OnExitComplete: func() { completed++ },
				}, nil)
			})
		}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceDark))

		// Dismiss while visible and disabled.
		dismissed.Set(true)
		h.Frame()
		if completed != 0 {
			t.Fatalf("fired while disabled: %d", completed)
		}

		// Hide backdrop and re-enable ancestor while hidden: no live paint occurs yet.
		hidden.Set(true)
		h.Frame()
		disabled.Set(false)
		h.Frame()
		h.Advance(300 * time.Millisecond)
		if completed != 0 || backdropScheduled(h) {
			t.Fatalf("while hidden after re-enable: completed=%d scheduled=%v, want 0 and false", completed, backdropScheduled(h))
		}

		// Unhide: fresh enabled paint confirms availability and delivers OnExitComplete once.
		hidden.Set(false)
		h.SettleFrames(2)
		if completed != 1 || backdropScheduled(h) {
			t.Fatalf("after unhide: completed=%d scheduled=%v, want 1 and false", completed, backdropScheduled(h))
		}
	})

	t.Run("offscreen-rearmed-cancels-pending-completion", func(t *testing.T) {
		dismissed := ui.NewSignal(false)
		completed := 0
		var sc ui.Element

		h := testkit.New(t, func() {
			sc = ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill))
			sc.Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(240)).Children(func() {
						backdrop.Hexagon(backdrop.HexagonOptions{
							Dismissed:      dismissed.Get,
							ExitDuration:   180 * time.Millisecond,
							OnExitComplete: func() { completed++ },
						}, nil)
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(600))
				})
			})
		}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceDark))

		dismissed.Set(true)
		h.Frame()
		sc.ScrollTo(0, 480)
		h.Frame()
		h.Advance(300 * time.Millisecond)
		drainBackdropPacer(h)
		if completed != 0 {
			t.Fatalf("offscreen deadline fired before returning to view: %d", completed)
		}

		// Re-arm while offscreen, then return to view: callback must stay cancelled.
		dismissed.Set(false)
		h.Frame()
		sc.ScrollTo(0, 0)
		h.SettleFrames(2)
		if completed != 0 || backdropScheduled(h) {
			t.Fatalf("re-armed offscreen exit fired stale callback: completed=%d scheduled=%v", completed, backdropScheduled(h))
		}
	})
}
