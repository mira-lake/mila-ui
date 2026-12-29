package holdbutton_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/holdbutton"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHoldButtonLateDisableAtThreshold(t *testing.T) {
	const duration = 200 * time.Millisecond
	for _, target := range []string{"button", "parent"} {
		t.Run(target, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			confirmed := ui.NewSignal(false)
			calls := 0
			tt := testkit.New(t, func() {
				parent := ui.Box()
				if target == "parent" {
					parent.Disabled(disabled)
				}
				parent.Children(func() {
					b := holdbutton.Button(confirmed, "Hold", holdbutton.Options{
						Duration: duration, OnConfirm: func() { calls++ },
					})
					if target == "button" {
						b.Disabled(disabled)
					}
				})
			}, testkit.WithSize(200, 60))
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(duration - 42*time.Millisecond)
			disabled.Set(true)
			tt.Advance(duration)
			if calls != 0 || confirmed.Peek() {
				t.Fatalf("disabled threshold: calls=%d confirmed=%t", calls, confirmed.Peek())
			}
			tt.KeyRelease(0, ui.KeySpace)
			disabled.Set(false)
			tt.Frame()
			if !tt.Focused("Hold") {
				tt.Key(0, ui.KeyTab)
			}
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(duration)
			if calls != 1 || !confirmed.Peek() {
				t.Fatalf("fresh hold: calls=%d confirmed=%t", calls, confirmed.Peek())
			}
		})
	}
}

func TestInactiveWindowPausesHoldPaint(t *testing.T) {
	const duration = 2 * time.Second
	confirmed := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		holdbutton.Button(confirmed, "Action", holdbutton.Options{Duration: duration})
	}, testkit.WithSize(260, 80))
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(100 * time.Millisecond)
	tt.SetWindowActive(false)
	tt.Advance(50 * time.Millisecond)
	painted := tt.Stats().Painted
	inactiveSnap := bytes.Clone(tt.Image().Pix)
	tt.Advance(500 * time.Millisecond)
	if tt.FrameRequested() || tt.Stats().Painted != painted || !bytes.Equal(inactiveSnap, tt.Image().Pix) {
		t.Fatalf("inactive countdown: frameRequested=%t extra paints=%d", tt.FrameRequested(), tt.Stats().Painted-painted)
	}
	tt.SetWindowActive(true)
	painted = tt.Stats().Painted
	resumedSnap := bytes.Clone(tt.Image().Pix)
	tt.Advance(200 * time.Millisecond)
	if tt.Stats().Painted == painted || bytes.Equal(resumedSnap, tt.Image().Pix) {
		t.Fatal("active countdown did not resume painting")
	}
	tt.Advance(duration)
	if !confirmed.Peek() {
		t.Fatal("pausing paint discarded an enabled deadline")
	}
}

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
						holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
							Duration: 600 * time.Millisecond,
							Style:    button.Style{Variant: button.Danger},
							OnConfirm: func() {
								calls++
							},
						})
					})
				}, testkit.WithSize(400, 140), testkit.WithMode(mode), testkit.WithReduceMotion(reduced))
				r := tt.MustFind("Hold to delete")
				pt := ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}
				tt.MoveTo(pt)
				tt.Advance(250 * time.Millisecond)
				sampleAt := func(px, py int) s.Color {
					p := tt.Image().RGBAAt(px, py)
					return s.RGB(p.R, p.G, p.B)
				}
				rightX, topY := int(r.X+r.W-10), int(r.Y+4)
				hoverLum := theme.RelativeLuminance(sampleAt(rightX, topY))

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
				if testkit.MotionPending(tt) || confirmed.Peek() || calls != 0 {
					t.Fatalf("early release did not settle cleanly: pending=%v confirmed=%v calls=%d", testkit.MotionPending(tt), confirmed.Peek(), calls)
				}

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
					if testkit.MotionPending(tt) {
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
				if testkit.MotionPending(tt) {
					t.Fatal("pointer confirm settle did not stop scheduling frames")
				}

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
				if testkit.MotionPending(tt) {
					t.Fatal("keyboard confirm settle did not stop scheduling frames")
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
			holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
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
		tt.Advance(60 * time.Millisecond)
		if !testkit.MotionPending(tt) {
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
		if testkit.MotionPending(tt) {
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
					theme.WithReducedMotion(reduced, func() {
						holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
							Duration: 600 * time.Millisecond,
							Style:    button.Style{Variant: button.Danger},
						}).Disabled(disabled)
					})
				})
			}, testkit.WithSize(360, 120))
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(350 * time.Millisecond)
			tt.KeyRelease(0, ui.KeySpace)
			tt.Advance(40 * time.Millisecond)
			if !testkit.MotionPending(tt) {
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
			if testkit.MotionPending(tt) {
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
					theme.WithReducedMotion(reduced, func() {
						holdbutton.Button(confirmed, "Hold to delete", holdbutton.Options{
							Duration: 600 * time.Millisecond,
							Style:    button.Style{Variant: button.Danger},
						})
					})
				})
			}, testkit.WithSize(360, 120))
			tt.Key(0, ui.KeyTab)
			tt.KeyPress(0, ui.KeySpace)
			tt.Advance(600 * time.Millisecond)
			if !confirmed.Peek() || !testkit.MotionPending(tt) {
				t.Fatalf("expected active confirm settle: confirmed=%v pending=%v", confirmed.Peek(), testkit.MotionPending(tt))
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
			if testkit.MotionPending(tt) {
				t.Fatalf("interrupt %s mid-confirm-settle retained a pacer timer", interrupt)
			}
			tt.KeyRelease(0, ui.KeySpace)
		})
	}

	t.Run("sync-reset-in-onconfirm-skips-settle", func(t *testing.T) {
		confirmed := ui.NewSignal(false)
		calls := 0
		tt := testkit.New(t, func() {
			holdbutton.Button(confirmed, "Hold to trigger", holdbutton.Options{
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
		if testkit.MotionPending(tt) {
			t.Fatal("sync OnConfirm reset should not start a confirm-settle animation")
		}
		tt.KeyRelease(0, ui.KeySpace)
	})
}

func TestHoldDoneStateDistinctFromDisabled(t *testing.T) {
	renderHold := func(done, disabled bool) *image.RGBA {
		confirmed := ui.NewSignal(done)
		tt := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(12),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				holdbutton.Button(confirmed, "Delete", holdbutton.Options{
					Style: button.Style{Variant: button.Danger},
				}).Disabled(disabled)
			})
		}, testkit.WithSize(200, 64), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tt.Frame()
		return tt.SnapshotRGBA()
	}
	if bytes.Equal(renderHold(true, false).Pix, renderHold(false, true).Pix) {
		t.Fatal("Button Done state reused Disabled appearance instead of semantic completion styling")
	}
}

func TestHoldButtonQuietDoneRemainsBorderless(t *testing.T) {
	var tok *theme.Tokens
	renderQuiet := func(done, disabled bool) (*image.RGBA, ui.Rect) {
		confirmed := ui.NewSignal(done)
		tt := testkit.New(t, func() {
			tokens := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(16),
				s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
			).Children(func() {
				holdbutton.Button(confirmed, "Archive", holdbutton.Options{
					Style: button.Style{Variant: button.Quiet},
				}).Disabled(disabled)
			})
		}, testkit.WithSize(200, 72), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
		tok = tt.Tokens().Peek()
		tt.Frame()
		btn := tt.MustAccessByRole(ui.RoleButton, "")
		return tt.SnapshotRGBA(), btn.Bounds
	}

	doneImg, doneBounds := renderQuiet(true, false)
	disabledImg, _ := renderQuiet(false, true)
	if bytes.Equal(doneImg.Pix, disabledImg.Pix) {
		t.Fatal("Quiet Button Done state looks identical to Disabled")
	}

	edgePix := doneImg.RGBAAt(int(doneBounds.X+doneBounds.W/2), int(doneBounds.Y))
	interiorPix := doneImg.RGBAAt(int(doneBounds.X+doneBounds.W/2), int(doneBounds.Y+4))
	borderRGBA := color.RGBA{R: tok.Status.Success.Border.R, G: tok.Status.Success.Border.G, B: tok.Status.Success.Border.B, A: 255}
	diff := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	if edgePix == borderRGBA || diff(edgePix.R, interiorPix.R)+diff(edgePix.G, interiorPix.G)+diff(edgePix.B, interiorPix.B) > 3 {
		t.Fatalf("completed Quiet Button gained unexpected border: top-edge=%v interior=%v (border=%v)", edgePix, interiorPix, borderRGBA)
	}
}

func TestHoldButtonDisabledContract(t *testing.T) {
	confirmed := ui.NewSignal(false)
	fires := 0
	testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
		Build: func() ui.Element {
			return holdbutton.Button(confirmed, "Hold", holdbutton.Options{
				Duration: 150 * time.Millisecond,
				OnConfirm: func() {
					fires++
					confirmed.Set(false)
				},
			})
		},
		Trigger: func(h *testkit.Harness) {
			info := h.MustAccessByRole(ui.RoleButton, "Hold")
			pt := testkit.AccessCenter(info)
			h.Press(pt, 0)
			h.Advance(200 * time.Millisecond)
			h.Release(pt)
		},
		Fires: func() int { return fires },
	})
}

func TestHoldButtonCancelsOnCrossButtonCaptureSteal(t *testing.T) {
	confirmed := ui.NewSignal(false)
	confirms := 0
	tt := testkit.New(t, func() {
		ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
			holdbutton.Button(confirmed, "Hold Delete", holdbutton.Options{
				Duration:  400 * time.Millisecond,
				OnConfirm: func() { confirms++ },
			})
			ui.Button("Other")
		})
	}, testkit.WithSize(320, 100), testkit.WithReduceMotion(true))

	r := tt.MustFind("Hold Delete")
	center := r.Center()
	tt.Press(center, 0)
	tt.Advance(150 * time.Millisecond)
	tt.Press(center, 1)
	tt.ReleaseButton(center, 1)
	tt.ReleaseButton(center, 0)
	tt.Advance(600 * time.Millisecond)

	if confirmed.Peek() || confirms != 0 {
		t.Fatalf("cross-button capture steal still confirmed hold: confirmed=%t confirms=%d", confirmed.Peek(), confirms)
	}
}

func TestMyGo1HoldButtonContracts(t *testing.T) {
	t.Run("NilAndTypedNilSafe", func(t *testing.T) {
		var nilStrSig *ui.Signal[string]
		var nilBoolSig *ui.Signal[bool]
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12), s.Gap(6)).Children(func() {
				holdbutton.Button(nil, nilStrSig, holdbutton.Options{})
				holdbutton.Button(nilBoolSig, "HoldTypedNil", holdbutton.Options{})
			})
		}, testkit.WithSize(300, 140), testkit.WithReduceMotion(true))
		tt.Frame()
		tt.Advance(50 * time.Millisecond)
		if testkit.MotionPending(tt) {
			t.Fatalf("nil holdbutton left pending motion: frameReq=%v anim=%v timers=%d",
				tt.FrameRequested(), tt.Animating(), tt.Timers())
		}
	})

	t.Run("LiveThemeSwitch", func(t *testing.T) {
		lightNative := theme.Resolve(theme.AppearanceLight, false).Native
		darkNative := theme.Resolve(theme.AppearanceDark, false).Native
		blackNative := theme.Resolve(theme.AppearanceBlack, false).Native
		hcNative := theme.Resolve(theme.AppearanceLight, true).Native
		customNative := *darkNative
		customNative.Accent = s.Hex("#E11D48")
		customNative.Surface = s.Hex("#14101A")
		subTheme := ui.NewSignal[*ui.Theme](lightNative)
		confirmed := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Themed(subTheme).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					holdbutton.Button(confirmed, "Hold", holdbutton.Options{Style: button.Style{Variant: button.Danger}})
				})
			})
		}, testkit.WithSize(300, 100), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))

		snapshots := make(map[string][]byte)
		for _, step := range []struct {
			name string
			fn   func()
		}{
			{"light", func() { tt.SetMode(theme.AppearanceLight); subTheme.Set(lightNative) }},
			{"dark", func() { tt.SetMode(theme.AppearanceDark); subTheme.Set(darkNative) }},
			{"black", func() { tt.SetMode(theme.AppearanceBlack); subTheme.Set(blackNative) }},
			{"high-contrast", func() {
				tt.SetPreferences(ui.Preferences{HighContrast: true})
				tt.SetMode(theme.AppearanceLight)
				subTheme.Set(hcNative)
			}},
			{"unregistered-themed", func() {
				tt.SetPreferences(ui.Preferences{})
				tt.SetMode(theme.AppearanceDark)
				subTheme.Set(&customNative)
			}},
		} {
			step.fn()
			tt.Frame()
			pix := bytes.Clone(tt.Image().Pix)
			for prevName, prevPix := range snapshots {
				if bytes.Equal(prevPix, pix) {
					t.Errorf("theme %q rendered identical pixels to %q", step.name, prevName)
				}
			}
			snapshots[step.name] = pix
		}
	})

	t.Run("PurePaintAnimationBudgets", func(t *testing.T) {
		zeroLayout := testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}
		confirmed := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			holdbutton.Button(confirmed, "Hold", holdbutton.Options{Duration: 600 * time.Millisecond})
		}, testkit.WithSize(220, 80))
		tt.Key(0, ui.KeyTab)
		tt.KeyPress(0, ui.KeySpace)
		tt.Advance(100 * time.Millisecond)
		tt.AssertBudget("hold fill steady paint", zeroLayout, func() {
			tt.Advance(200 * time.Millisecond)
		})
		tt.KeyRelease(0, ui.KeySpace)
		tt.Advance(40 * time.Millisecond)
		tt.AssertBudget("hold retract steady paint", zeroLayout, func() {
			tt.Advance(120 * time.Millisecond)
		})
	})

	t.Run("NonClobberingCallerSlots", func(t *testing.T) {
		var drawCalls, drawOverCalls, hoverCalls, observeCalls int
		confirmedHold := ui.NewSignal(false)
		var holdEl ui.Element
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Padding(12)).Children(func() {
				holdEl = holdbutton.Button(confirmedHold, "HoldSlot", holdbutton.Options{Duration: 200 * time.Millisecond})
				holdEl.Draw(func(*ui.Painter, ui.Rect) { drawCalls++ })
				holdEl.DrawOver(func(*ui.Painter, ui.Rect) { drawOverCalls++ })
				holdEl.OnHover(func(bool) { hoverCalls++ })
				holdEl.ObserveInput(func(ui.InputEvent) { observeCalls++ })
			})
		}, testkit.WithSize(300, 100))
		tt.Frame()
		if drawCalls == 0 || drawOverCalls == 0 {
			t.Fatalf("caller Draw/DrawOver slots were clobbered: draw=%d drawOver=%d", drawCalls, drawOverCalls)
		}
		hr := tt.MustAccessByRole(ui.RoleButton, "HoldSlot").Bounds
		tt.MoveTo(hr.Center())
		tt.Press(hr.Center(), 0)
		tt.Release(hr.Center())
		if hoverCalls == 0 || observeCalls == 0 {
			t.Fatalf("caller OnHover/ObserveInput slots were clobbered: hover=%d observe=%d", hoverCalls, observeCalls)
		}
		secondHover := 0
		holdEl.Draw(nil).DrawOver(nil).OnHover(func(bool) { secondHover++ }).ObserveInput(nil)
		before := hoverCalls
		tt.MoveTo(ui.Point{X: -1, Y: -1})
		tt.MoveTo(hr.Center())
		if secondHover == 0 || hoverCalls-before != secondHover {
			t.Fatalf("hover listeners received %d and %d events", hoverCalls-before, secondHover)
		}
		tt.Frame()
		tt.Press(hr.Center(), 0)
		tt.Advance(240 * time.Millisecond)
		tt.Release(hr.Center())
		if !confirmedHold.Peek() {
			t.Fatal("clearing caller slots broke holdbutton")
		}
	})
}

func TestHoldButtonDisableMidHoldResetsVisualAndRetractState(t *testing.T) {
	const duration = 200 * time.Millisecond
	disabled := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	confirmed := ui.NewSignal(false)
	calls := 0
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Row().Style(s.Padding(12), s.Gap(12)).Disabled(disabled).Children(func() {
			holdbutton.Button(confirmed, "Delete", holdbutton.Options{
				Duration:  duration,
				Style:     button.Style{Variant: button.Danger, Busy: busy.Get},
				OnConfirm: func() { calls++ },
			})
		})
	}, testkit.WithSize(360, 80), testkit.WithMode(theme.AppearanceLight))

	// 1. Disabling mid-hold must clear active motion and settle back to idle after re-enable.
	idlePix := bytes.Clone(tt.Image().Pix)
	tt.Key(0, ui.KeyTab)
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(duration / 2)
	disabled.Set(true)
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	if testkit.MotionPending(tt) {
		t.Fatalf("mid-hold disable left motion pending: frame=%t anim=%t timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	if !bytes.Equal(idlePix, tt.Image().Pix) {
		t.Fatal("re-enabling after mid-hold disable retained stale active hold visual")
	}

	// 2. Canceling the confirm turn via Busy on the exact deadline tick must not
	// leave firedThisTurn stuck and suppress subsequent retract animations.
	tt.Key(0, ui.KeyTab)
	startAt := ctx.Now()
	tt.KeyPress(0, ui.KeySpace)
	if rem := startAt.Add(duration).Sub(ctx.Now()); rem > 0 {
		ctx.After(rem, func() { busy.Set(true) })
	} else {
		busy.Set(true)
	}
	tt.Advance(duration)
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	if calls != 0 || confirmed.Peek() {
		t.Fatalf("expected busy confirm to cancel cleanly: calls=%d confirmed=%v", calls, confirmed.Peek())
	}

	busy.Set(false)
	tt.Frame()
	if !tt.Focused("Delete") {
		tt.Key(0, ui.KeyTab)
	}
	tt.KeyPress(0, ui.KeySpace)
	tt.Advance(duration / 2)
	tt.KeyRelease(0, ui.KeySpace)
	tt.Frame()
	retractPrev := bytes.Clone(tt.Image().Pix)
	retractSteps := 0
	for range 6 {
		tt.Advance(time.Second / 60)
		if !bytes.Equal(retractPrev, tt.Image().Pix) {
			retractSteps++
			copy(retractPrev, tt.Image().Pix)
		}
	}
	if retractSteps < 2 {
		t.Fatalf("retract animation was suppressed after canceled confirm turn: changing frames=%d", retractSteps)
	}
}

func TestHoldButtonInterruptedGesture(t *testing.T) {
	for _, mode := range []string{"escape", "capture", "escape then capture", "focus", "key focus"} {
		t.Run(mode, func(t *testing.T) {
			var b, other ui.Element
			var c *ui.Context
			shown := ui.NewSignal(false)
			calls, presses := 0, 0
			h := testkit.New(t, func() {
				c = ui.Current()
				ui.Row().Style(s.Gap(10)).Children(func() {
					b = holdbutton.Button(ui.NewSignal(false), "Hold", holdbutton.Options{Duration: 400 * time.Millisecond, OnConfirm: func() { calls++ }})
					b.ObserveInput(func(ui.InputEvent) {}).OnPressOutside(func() {})
					other = ui.Button("Other")
					ui.Show(shown, func() {
						ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).KeepFocus().OnPointer(func(ev ui.PointerEvent) {
							if ev.Kind == ui.PointerPress {
								presses++
							}
						})
					})
				})
			}, testkit.WithSize(320, 100))
			p := h.MustFind("Hold").Center()
			if mode == "key focus" {
				h.MustFocus("Hold")
				h.KeyPress(0, ui.KeySpace)
			} else {
				h.Press(p, 0)
			}
			h.Advance(100 * time.Millisecond)
			switch mode {
			case "escape":
				h.Key(0, ui.KeyEscape)
			case "capture", "escape then capture":
				if mode == "escape then capture" {
					h.Key(0, ui.KeyEscape)
				}
				shown.Set(true)
				h.Frame()
				h.PressButton(p, 1, 1)
				h.ReleaseButton(p, 1)
				h.ReleaseButton(p, 0)
				if presses != 1 || !h.Focused("Hold") {
					t.Fatal("capture did not transfer with focus retained")
				}
			default:
				c.Post(func() { other.Focus(); b.Focus() })
				h.Frame()
			}
			h.Advance(500 * time.Millisecond)
			if calls != 0 {
				t.Fatal("interrupted hold confirmed")
			}
			switch mode {
			case "key focus":
				h.KeyRelease(0, ui.KeySpace)
			case "capture", "escape then capture":
				shown.Set(false)
				h.Frame()
			default:
				h.Release(p)
			}
			h.KeyPress(0, ui.KeySpace)
			h.Advance(500 * time.Millisecond)
			h.KeyRelease(0, ui.KeySpace)
			if calls != 1 {
				t.Fatalf("fresh keyboard hold confirmed %d times", calls)
			}
		})
	}
}
