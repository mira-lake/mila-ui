package button_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoldButtonDangerRetractNoFlashAndConfirmSettle(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reduced=%t", mode, reduced), func(t *testing.T) {
				confirmed := ui.NewSignal(false)
				calls := 0
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						button.HoldButton(confirmed, "Hold to delete", button.HoldButtonOptions{
							Duration: 600 * time.Millisecond,
							Style:    button.Style{Variant: button.Danger, ReduceMotion: reduced},
							OnConfirm: func() {
								calls++
							},
						})
					})
				}, testkit.WithSize(400, 140), testkit.WithMode(mode))
				r := tt.MustFind("Hold to delete")
				pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				// Hover first to capture exact resting hover surface on the
				// unfilled right side of the button.
				tt.MoveTo(pt)
				tt.Advance(250 * time.Millisecond)
				sampleAt := func(px, py int) s.Color {
					p := tt.Image().RGBAAt(px, py)
					return s.RGB(p.R, p.G, p.B)
				}
				rightX, topY := int(r.X+r.W-10), int(r.Y+4)
				hoverLum := theme.RelativeLuminance(sampleAt(rightX, topY))

				// Hold to ~50%, capture unfilled hold-base luminance, then release early.
				tt.Press(pt, 0)
				tt.Advance(300 * time.Millisecond)
				holdBaseLum := theme.RelativeLuminance(sampleAt(rightX, topY))
				loLum, hiLum := min(hoverLum, holdBaseLum)-0.015, max(hoverLum, holdBaseLum)+0.015

				tt.Release(pt)
				releaseLum := theme.RelativeLuminance(sampleAt(rightX, topY))
				if releaseLum < loLum || releaseLum > hiLum {
					t.Fatalf("%s early-release flashed unfilled face: lum=%.4f outside [%.4f, %.4f]", mode, releaseLum, loLum, hiLum)
				}
				tt.Advance(400 * time.Millisecond)
				if motionPending(tt) || confirmed.Peek() || calls != 0 {
					t.Fatalf("early release did not settle cleanly: pending=%v confirmed=%v calls=%d", motionPending(tt), confirmed.Peek(), calls)
				}

				// Confirm via pointer hold: verifies immediate confirmed state,
				// smooth release-spring + exhale settle, and zero idle frames.
				tt.Press(pt, 0)
				tt.Advance(600 * time.Millisecond)
				if !confirmed.Peek() || calls != 1 {
					t.Fatalf("600ms hold did not confirm: confirmed=%v calls=%d", confirmed.Peek(), calls)
				}
				info := tt.MustAccessByRole(ui.RoleButton, "已确认")
				if !info.Disabled {
					t.Fatalf("confirmation frame did not immediately latch disabled state: %+v", info)
				}
				if reduced {
					tt.Advance(time.Second / 60)
					if motionPending(tt) {
						t.Fatal("reduced-motion confirmation kept scheduling settle frames")
					}
					tt.Release(pt)
					return
				}
				prev := bytes.Clone(tt.Image().Pix)
				changes := 0
				for range 6 {
					tt.Advance(time.Second / 60)
					if !bytes.Equal(prev, tt.Image().Pix) {
						changes++
						copy(prev, tt.Image().Pix)
					}
				}
				if changes < 3 {
					t.Fatalf("pointer confirm settle painted only %d changing frames, want smooth exhale", changes)
				}
				tt.Release(pt)
				tt.Advance(350 * time.Millisecond)
				if motionPending(tt) {
					t.Fatal("pointer confirm settle did not stop scheduling frames")
				}

				// Rearm and confirm via keyboard (no pointer press-scale spring):
				// verify confirm settle paints strictly with zero layout/rebuild work
				// and stops scheduling frames cleanly.
				confirmed.Set(false)
				tt.MoveTo(ui.Point{})
				tt.Frame()
				tt.Key(0, ui.KeyTab)
				tt.KeyPress(0, ui.KeySpace)
				tt.Advance(600 * time.Millisecond)
				if !confirmed.Peek() || calls != 2 {
					t.Fatalf("keyboard confirm failed: confirmed=%v calls=%d", confirmed.Peek(), calls)
				}
				tt.Advance(time.Second / 60)
				prev = bytes.Clone(tt.Image().Pix)
				changes = 0
				tt.AssertBudget("keyboard confirm settle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					for range 6 {
						tt.Advance(time.Second / 60)
						if !bytes.Equal(prev, tt.Image().Pix) {
							changes++
							copy(prev, tt.Image().Pix)
						}
					}
				})
				if changes < 3 {
					t.Fatalf("keyboard confirm settle painted only %d changing frames, want smooth exhale", changes)
				}
				tt.KeyRelease(0, ui.KeySpace)
				tt.Advance(350 * time.Millisecond)
				if motionPending(tt) {
					t.Fatal("keyboard confirm settle did not stop scheduling frames")
				}
			})
		}
	}
}

func TestUndoButtonSmoothstepMeniscusContinuityAcrossThemes(t *testing.T) {
	configs := []struct {
		name     string
		size     button.Size
		variant  button.Variant
		iconOnly bool
	}{
		{"small-quiet-icon", button.Small, button.Quiet, true},
		{"medium-neutral-text", button.Medium, button.Neutral, false},
	}
	for _, cfg := range configs {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
			t.Run(fmt.Sprintf("%s/%s", cfg.name, mode), func(t *testing.T) {
				var state button.UndoButtonState
				tt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(20),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						button.UndoButton(&state, "Archive", button.UndoButtonOptions{
							Style:    button.Style{Size: cfg.size, Variant: cfg.variant, IconOnly: cfg.iconOnly},
							Icon:     icons.Archive(),
							OnCommit: func(uint64) { t.Fatal("canceled undo committed") },
						})
					})
				}, testkit.WithSize(320, 120), testkit.WithMode(mode))
				tt.SetLocale("en")
				tt.Frame()
				r := tt.MustFind("Archive")
				tt.MustClick("Archive")
				// Move pointer off so hover does not perturb reservoir colors,
				// and advance to exact 50% (1250ms of 2500ms).
				tt.MoveTo(ui.Point{})
				tt.Advance(1250 * time.Millisecond)

				img := tt.Image()
				probeX := int(r.X + 4)
				yStart, yEnd := int(r.Y+3), int(r.Y+r.H-4)
				topPx := img.RGBAAt(probeX, yStart)
				botPx := img.RGBAAt(probeX, yEnd)
				topLum := theme.RelativeLuminance(s.RGB(topPx.R, topPx.G, topPx.B))
				botLum := theme.RelativeLuminance(s.RGB(botPx.R, botPx.G, botPx.B))
				if topPx == botPx {
					t.Fatalf("undo reservoir showed no vertical fill difference at 50%% (%v)", topPx)
				}
				increasing := botLum > topLum
				distinctMid := map[s.Color]struct{}{}
				prevLum := topLum
				const eps = 0.002
				for y := yStart; y <= yEnd; y++ {
					p := img.RGBAAt(probeX, y)
					c := s.RGB(p.R, p.G, p.B)
					lum := theme.RelativeLuminance(c)
					if increasing && lum < prevLum-eps {
						t.Fatalf("non-monotonic meniscus luminance dip at y=%d: %.4f -> %.4f (seam artifact)", y, prevLum, lum)
					}
					if !increasing && lum > prevLum+eps {
						t.Fatalf("non-monotonic meniscus luminance spike at y=%d: %.4f -> %.4f (seam artifact)", y, prevLum, lum)
					}
					prevLum = lum
					if p != topPx && p != botPx {
						distinctMid[c] = struct{}{}
					}
				}
				if len(distinctMid) < 3 {
					t.Fatalf("smoothstep meniscus had only %d intermediate rows between top (%v) and bottom (%v), want >= 3", len(distinctMid), topPx, botPx)
				}

				tt.MustClick("Undo Archive")
				tt.MoveTo(ui.Point{})
				tt.Advance(450 * time.Millisecond)
				if state.Phase() != button.UndoIdle || motionPending(tt) {
					t.Fatalf("unhovered cancel drain did not settle cleanly: phase=%v pending=%v", state.Phase(), motionPending(tt))
				}
			})
		}
	}
}

func TestHoldButtonNonReducedEdgeTransitions(t *testing.T) {
	t.Run("rapid-cancel-and-repress-mid-retract", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			button.HoldButton(confirmed, "Hold to delete", button.HoldButtonOptions{
				Duration:  600 * time.Millisecond,
				Style:     button.Style{Variant: button.Danger},
				OnConfirm: func() { calls++ },
			})
		}, testkit.WithSize(360, 120))
		r := tt.MustFind("Hold to delete")
		pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
		tt.Press(pt, 0)
		tt.Advance(360 * time.Millisecond)
		tt.Release(pt)
		// Interrupt retract mid-flight with a fresh press.
		tt.Advance(60 * time.Millisecond)
		if !motionPending(tt) {
			t.Fatal("expected active retract before re-press")
		}
		tt.Press(pt, 0)
		tt.Advance(400 * time.Millisecond)
		if confirmed.Peek() || calls != 0 {
			t.Fatalf("re-press mid-retract confirmed early: confirmed=%v calls=%d", confirmed.Peek(), calls)
		}
		tt.Advance(200 * time.Millisecond)
		if !confirmed.Peek() || calls != 1 {
			t.Fatalf("re-press mid-retract did not confirm at full 600ms: confirmed=%v calls=%d", confirmed.Peek(), calls)
		}
		tt.Release(pt)
		tt.Advance(400 * time.Millisecond)
		if motionPending(tt) {
			t.Fatal("settled hold button kept requesting frames")
		}
	})

	for _, interrupt := range []string{"disable", "hidden", "window-hidden", "reduce-motion"} {
		t.Run("interrupt-mid-retract/"+interrupt, func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			reduced := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Hidden(hidden).Children(func() {
					button.HoldButton(confirmed, "Hold to delete", button.HoldButtonOptions{
						Duration: 600 * time.Millisecond,
						Style: button.Style{
							Variant:          button.Danger,
							DisabledFunc:     disabled.Get,
							ReduceMotionFunc: reduced.Get,
						},
					})
				})
			}, testkit.WithSize(360, 120))
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(350 * time.Millisecond)
			tt.KeyRelease(0, ui.KeySpace)
			tt.Advance(40 * time.Millisecond)
			if !motionPending(tt) {
				t.Fatal("expected active retract frames before interruption")
			}
			switch interrupt {
			case "disable":
				disabled.Set(true)
			case "hidden":
				hidden.Set(true)
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "reduce-motion":
				reduced.Set(true)
			}
			tt.Frame()
			if interrupt == "hidden" {
				tt.Frame()
			}
			if tt.FrameRequested() || tt.Animating() {
				t.Fatalf("interrupt %s mid-retract left pending frames", interrupt)
			}
			tt.Advance(50 * time.Millisecond)
			if motionPending(tt) {
				t.Fatalf("interrupt %s mid-retract retained a pacer timer", interrupt)
			}
		})
	}

	for _, interrupt := range []string{"hidden", "window-hidden", "reduce-motion"} {
		t.Run("interrupt-mid-confirm-settle/"+interrupt, func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			reduced := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(16)).Hidden(hidden).Children(func() {
					button.HoldButton(confirmed, "Hold to delete", button.HoldButtonOptions{
						Duration: 600 * time.Millisecond,
						Style: button.Style{
							Variant:          button.Danger,
							ReduceMotionFunc: reduced.Get,
						},
					})
				})
			}, testkit.WithSize(360, 120))
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(600 * time.Millisecond)
			if !confirmed.Peek() || !motionPending(tt) {
				t.Fatalf("expected active confirm settle: confirmed=%v pending=%v", confirmed.Peek(), motionPending(tt))
			}
			switch interrupt {
			case "hidden":
				hidden.Set(true)
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "reduce-motion":
				reduced.Set(true)
			}
			tt.Frame()
			if interrupt == "hidden" {
				tt.Frame()
			}
			if tt.FrameRequested() || tt.Animating() {
				t.Fatalf("interrupt %s mid-confirm-settle left pending frames", interrupt)
			}
			tt.Advance(50 * time.Millisecond)
			if motionPending(tt) {
				t.Fatalf("interrupt %s mid-confirm-settle retained a pacer timer", interrupt)
			}
			tt.KeyRelease(0, ui.KeySpace)
		})
	}

	t.Run("sync-reset-in-onconfirm-skips-settle", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			button.HoldButton(confirmed, "Hold to trigger", button.HoldButtonOptions{
				Duration: 600 * time.Millisecond,
				Style:    button.Style{Variant: button.Danger},
				OnConfirm: func() {
					calls++
					confirmed.Set(false)
				},
			})
		}, testkit.WithSize(360, 120))
		tt.Key(0, ui.KeyTab)
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(600 * time.Millisecond)
		if confirmed.Peek() || calls != 1 {
			t.Fatalf("sync OnConfirm reset mismatch: confirmed=%v calls=%d", confirmed.Peek(), calls)
		}
		if motionPending(tt) {
			t.Fatal("sync OnConfirm reset should not start a confirm-settle animation")
		}
		tt.KeyRelease(0, ui.KeySpace)
	})
}
