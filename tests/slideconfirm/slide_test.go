package slideconfirm_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/slideconfirm"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func slideHandleCenter(r ui.Rect, rtl bool) ui.Point {
	if rtl {
		return ui.Point{X: r.X + r.W - 28, Y: r.Y + r.H/2}
	}
	return ui.Point{X: r.X + 28, Y: r.Y + r.H/2}
}

func TestSlideConfirmPointerDragThresholdRetreatAndConfirmOnce(t *testing.T) {
	for _, pointer := range []ui.PointerType{ui.PointerMouse, ui.PointerTouch, ui.PointerPen} {
		t.Run(fmt.Sprintf("pointer-%d", pointer), func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			calls := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20)).Children(func() {
					slideconfirm.Confirm(confirmed, "Slide to delete", slideconfirm.Options{
						Variant:        slideconfirm.Danger,
						ArmedLabel:     prop.Str("Release to delete"),
						ConfirmedLabel: prop.Str("Deleted"),
						OnConfirm:      func() { calls++ },
					})
				})
			}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceDark))
			tt.SetLocale("en")
			tt.Frame()
			tt.UsePointer(pointer, .5)

			if testkit.MotionPending(tt) {
				t.Fatal("Confirm left frames pending at rest")
			}

			info := tt.MustAccessByRole(ui.RoleSlider, "Slide to delete")
			r := info.Bounds
			h := slideHandleCenter(r, false)

			// 1. Tapping the far destination end must NEVER confirm.
			tt.ClickAt(ui.Point{X: r.X + r.W - 20, Y: h.Y})
			tt.Advance(400 * time.Millisecond)
			if confirmed.Peek() || calls != 0 {
				t.Fatal("clicking the destination end of the track confirmed")
			}

			// 2. Dragging halfway and releasing springs back without confirming.
			tt.Press(h, 0)
			mid := ui.Point{X: r.X + r.W*0.55, Y: h.Y}
			tt.MoveTo(mid)
			tt.Release(mid)
			if confirmed.Peek() || calls != 0 {
				t.Fatal("releasing below threshold confirmed")
			}
			tt.Advance(600 * time.Millisecond)
			if testkit.MotionPending(tt) {
				t.Fatal("spring return did not settle to zero pending frames")
			}

			// 3. Dragging past threshold arms the control, but retreating before
			// release disarms cleanly without confirming.
			end := ui.Point{X: r.X + r.W - 16, Y: h.Y}
			tt.Press(h, 0)
			tt.MoveTo(end)
			if !tt.HasText("Release to delete") {
				t.Fatal("crossing threshold did not show armed label")
			}
			back := ui.Point{X: r.X + r.W*0.45, Y: h.Y}
			tt.MoveTo(back)
			tt.Release(back)
			if confirmed.Peek() || calls != 0 {
				t.Fatal("retreating below threshold before release still confirmed")
			}
			tt.Advance(500 * time.Millisecond)

			// 4. Dragging past threshold and releasing confirms exactly once.
			tt.Press(h, 0)
			tt.MoveTo(end)
			tt.Release(end)
			if !confirmed.Peek() || calls != 1 {
				t.Fatalf("threshold release confirmed=%v calls=%d, want true / 1", confirmed.Peek(), calls)
			}
			doneInfo := tt.MustAccessByRole(ui.RoleSlider, "Deleted")
			if !doneInfo.Disabled {
				t.Fatalf("confirmed slideconfirm did not latch disabled: %+v", doneInfo)
			}

			// 5. Re-dragging while confirmed cannot fire again, and it settles with zero frames.
			tt.Press(h, 0)
			tt.MoveTo(end)
			tt.Release(end)
			tt.Advance(800 * time.Millisecond)
			if calls != 1 || testkit.MotionPending(tt) {
				t.Fatalf("latched state re-fired or kept ticking: calls=%d pending=%v", calls, testkit.MotionPending(tt))
			}

			// 6. Explicit host reset rearms cleanly for another confirmation.
			confirmed.Set(false)
			tt.Frame()
			tt.Advance(500 * time.Millisecond)
			tt.Press(h, 0)
			tt.MoveTo(end)
			tt.Release(end)
			if !confirmed.Peek() || calls != 2 {
				t.Fatalf("host reset did not rearm: confirmed=%v calls=%d", confirmed.Peek(), calls)
			}
		})
	}
}

func TestSlideConfirmCancellationMatrix(t *testing.T) {
	modes := []string{
		"escape", "cancel-press", "pointer-blur", "key-blur",
		"disabled", "ancestor-disabled", "busy",
		"hidden", "window-hidden", "removed",
		"target-ptr", "target-key", "key-target-key",
	}
	for _, mode := range modes {
		t.Run(mode, func(t *testing.T) {
			confirmedA := ui.NewSignal(false)
			confirmedB := ui.NewSignal(false)
			activeConfirmed := ui.NewSignal[*ui.Signal[bool]](confirmedA)
			targetKey := ui.NewSignal("item-a")
			disabled := ui.NewSignal(false)
			ancDisabled := ui.NewSignal(false)
			busy := ui.NewSignal(false)
			hidden := ui.NewSignal(false)
			removed := ui.NewSignal(false)
			calls := 0

			tt := testkit.New(t, func() {
				ui.Column().Style(s.Padding(20), s.Gap(12)).Children(func() {
					ui.Column().Disabled(ancDisabled).Hidden(hidden).Children(func() {
						ui.Show(func() bool { return !removed.Get() }, func() {
							type targetBind struct {
								sig *ui.Signal[bool]
								key string
							}
							ui.DynamicOn(func() targetBind {
								return targetBind{sig: activeConfirmed.Get(), key: targetKey.Get()}
							}, func(tb targetBind) {
								slideconfirm.Confirm(tb.sig, "Slide action", slideconfirm.Options{
									Busy:      busy.Get,
									OnConfirm: func() { calls++ },
								}).Disabled(disabled)
							})
						})
					})
					ui.Button("Other")
				})
			}, testkit.WithSize(420, 180))
			tt.SetLocale("en")
			tt.Frame()

			info := tt.MustAccessByRole(ui.RoleSlider, "Slide action")
			r := info.Bounds
			h := slideHandleCenter(r, false)
			end := ui.Point{X: r.X + r.W - 16, Y: h.Y}

			if mode == "key-blur" || mode == "key-target-key" {
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnd)
			} else {
				tt.Press(h, 0)
				tt.MoveTo(end)
			}

			switch mode {
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "cancel-press":
				tt.CancelPress()
			case "pointer-blur", "key-blur":
				tt.Key(0, ui.KeyTab)
			case "disabled":
				disabled.Set(true)
			case "ancestor-disabled":
				ancDisabled.Set(true)
			case "busy":
				busy.Set(true)
			case "hidden":
				hidden.Set(true)
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "removed":
				removed.Set(true)
			case "target-ptr":
				activeConfirmed.Set(confirmedB)
			case "target-key", "key-target-key":
				targetKey.Set("item-b")
			}
			tt.Frame()

			if mode == "key-blur" || mode == "key-target-key" {
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Release(end)
			}

			if confirmedA.Peek() || confirmedB.Peek() || calls != 0 {
				t.Fatalf("%s did not cancel confirmation: A=%v B=%v calls=%d", mode, confirmedA.Peek(), confirmedB.Peek(), calls)
			}

			disabled.Set(false)
			ancDisabled.Set(false)
			busy.Set(false)
			hidden.Set(false)
			removed.Set(false)
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Advance(800 * time.Millisecond)
			if testkit.MotionPending(tt) {
				t.Fatalf("%s left frames pending after settle", mode)
			}
		})
	}
}

func TestSlideConfirmBusyHostOwnershipAndNoAutoReset(t *testing.T) {
	confirmed := ui.NewSignal(false)
	busy := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			slideconfirm.Confirm(confirmed, "Slide to purge", slideconfirm.Options{
				Busy:           busy.Get,
				BusyLabel:      prop.Str("Purging…"),
				ConfirmedLabel: prop.Str("Purged"),
				OnConfirm: func() {
					calls++
					busy.Set(true)
				},
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")
	tt.Frame()

	info := tt.MustAccessByRole(ui.RoleSlider, "Slide to purge")
	h := slideHandleCenter(info.Bounds, false)
	end := ui.Point{X: info.Bounds.X + info.Bounds.W - 16, Y: h.Y}
	tt.Press(h, 0)
	tt.MoveTo(end)
	tt.Release(end)

	if !confirmed.Peek() || !busy.Peek() || calls != 1 {
		t.Fatalf("post-confirm state confirmed=%v busy=%v calls=%d", confirmed.Peek(), busy.Peek(), calls)
	}
	busyInfo := tt.MustAccessByRole(ui.RoleSlider, "Purging…")
	if !busyInfo.Busy || !busyInfo.Disabled {
		t.Fatalf("expected busy disabled slider: %+v", busyInfo)
	}

	// Advancing a long time must NEVER auto-clear Busy or confirmed.
	tt.Advance(10 * time.Second)
	if !confirmed.Peek() || !busy.Peek() || calls != 1 {
		t.Fatalf("control mutated host state autonomously: confirmed=%v busy=%v calls=%d", confirmed.Peek(), busy.Peek(), calls)
	}

	// Host marks job done (still confirmed, never auto-resets).
	busy.Set(false)
	tt.Frame()
	tt.MustAccessByRole(ui.RoleSlider, "Purged")

	// Host resets confirmed to allow another cycle.
	confirmed.Set(false)
	tt.Frame()
	tt.MustAccessByRole(ui.RoleSlider, "Slide to purge")

	// Nil confirmed signal renders safely disabled.
	nilTester := testkit.New(t, func() {
		slideconfirm.Confirm(nil, "Nil target", slideconfirm.Options{})
	}, testkit.WithSize(400, 100))
	if ni, ok := nilTester.AccessByRole(ui.RoleSlider, "Nil target"); !ok || !ni.Disabled {
		t.Fatalf("nil confirmed did not disable Confirm: %+v ok=%v", ni, ok)
	}
}

func TestSlideConfirmKeyboardPathAndAutoRepeatBlocked(t *testing.T) {
	confirmed := ui.NewSignal(false)
	keyArmedLabel := ui.NewSignal("")
	calls, hostEscapes := 0, 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).OnShortcut(0, ui.KeyEscape, func() { hostEscapes++ }).Children(func() {
			slideconfirm.Confirm(confirmed, "Slide to deploy", slideconfirm.Options{
				Variant:       slideconfirm.Primary,
				Icon:          icons.Rocket,
				ArmedLabel:    prop.Str("Release to deploy"),
				KeyArmedLabel: keyArmedLabel.Get,
				OnConfirm:     func() { calls++ },
			})
		})
	}, testkit.WithSize(420, 140))
	tt.SetLocale("en")
	tt.Frame()

	// Pointer drag past threshold shows pointer ArmedLabel, not keyboard copy.
	info := tt.MustAccessByRole(ui.RoleSlider, "Slide to deploy")
	h := slideHandleCenter(info.Bounds, false)
	end := ui.Point{X: info.Bounds.X + info.Bounds.W - 16, Y: h.Y}
	tt.Press(h, 0)
	tt.MoveTo(end)
	if !tt.HasText("Release to deploy") || tt.HasText("Press Enter or Space to confirm") {
		t.Fatal("pointer armed state did not show ArmedLabel exclusively")
	}
	tt.MoveTo(h)
	tt.Release(h)
	tt.Advance(500 * time.Millisecond)

	// Pressing Enter or Space at 0% must NEVER confirm.
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if confirmed.Peek() || calls != 0 {
		t.Fatal("Enter/Space confirmed at 0% before arming")
	}

	// Step forward via Right arrow 4 times; auto-repeat must be ignored.
	tt.Key(0, ui.KeyRight) // 25%
	tt.KeyRepeat(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight) // 50%
	tt.Key(0, ui.KeyLeft)  // back to 25%
	tt.Key(0, ui.KeyRight) // 50%
	tt.Key(0, ui.KeyRight) // 75%
	if confirmed.Peek() || calls != 0 {
		t.Fatal("arrow stepping confirmed before Enter/Space")
	}

	// Escape cancels partial keyboard progress and still reaches host Escape handler.
	tt.Key(0, ui.KeyEscape)
	if hostEscapes != 1 {
		t.Fatalf("host Escape handler count = %d, want 1", hostEscapes)
	}
	tt.Key(0, ui.KeyEnter)
	if confirmed.Peek() || calls != 0 {
		t.Fatal("Enter confirmed after Escape canceled keyboard progress")
	}

	// Jump to armed detent with End -> shows keyboard prompt even when ArmedLabel is set.
	tt.Key(0, ui.KeyEnd)
	if confirmed.Peek() || !tt.HasText("Press Enter or Space to confirm") || tt.HasText("Release to deploy") {
		t.Fatal("End showed pointer ArmedLabel or missed keyboard armed prompt")
	}

	// Explicit KeyArmedLabel overrides the keyboard prompt cleanly.
	keyArmedLabel.Set("Hit Enter to launch")
	tt.Frame()
	if !tt.HasText("Hit Enter to launch") {
		t.Fatal("custom KeyArmedLabel did not override keyboard armed prompt")
	}

	// Repeated Enter must not commit.
	tt.KeyRepeat(0, ui.KeyEnter)
	if confirmed.Peek() || calls != 0 {
		t.Fatal("repeated Enter confirmed")
	}
	// Explicit non-repeated Space commits once.
	tt.Key(0, ui.KeySpace)
	if !confirmed.Peek() || calls != 1 {
		t.Fatalf("Space commit confirmed=%v calls=%d, want true / 1", confirmed.Peek(), calls)
	}
	// Repeated Space cannot re-confirm.
	tt.KeyRepeat(0, ui.KeySpace)
	if calls != 1 {
		t.Fatalf("repeated Space re-confirmed: %d", calls)
	}
}

func TestSlideConfirmIgnoresSecondaryButtonReleaseDuringPrimaryDrag(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			slideconfirm.Confirm(confirmed, "Slide to wipe", slideconfirm.Options{
				ArmedLabel: prop.Str("Release to wipe"),
				OnConfirm:  func() { calls++ },
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")
	tt.Frame()

	info := tt.MustAccessByRole(ui.RoleSlider, "Slide to wipe")
	r := info.Bounds
	h := slideHandleCenter(r, false)
	end := ui.Point{X: r.X + r.W - 16, Y: h.Y}

	for _, secondaryBtn := range []int{1, 2} {
		confirmed.Set(false)
		calls = 0
		tt.Frame()
		tt.Advance(500 * time.Millisecond)

		tt.PressButton(end, secondaryBtn, 1)
		tt.Press(h, 0)
		tt.MoveTo(end)
		if !tt.HasText("Release to wipe") {
			t.Fatalf("btn=%d: primary drag past threshold did not arm", secondaryBtn)
		}
		// Native single-button capture clears on secondary button release; the
		// active drag must cancel cleanly rather than staying armed or firing.
		tt.ReleaseButton(end, secondaryBtn)
		if confirmed.Peek() || calls != 0 {
			t.Fatalf("btn=%d: secondary button release falsely confirmed: confirmed=%v calls=%d", secondaryBtn, confirmed.Peek(), calls)
		}
		if tt.HasText("Release to wipe") {
			t.Fatalf("btn=%d: drag stayed armed after secondary button release ended capture", secondaryBtn)
		}
		// Release primary button outside the track, then move back and click
		// near the destination end: progress must remain reset and OnConfirm 0.
		outside := ui.Point{X: r.X + r.W + 24, Y: r.Y + r.H + 24}
		tt.MoveTo(outside)
		tt.Release(outside)
		tt.MoveTo(end)
		tt.ClickAt(end)
		if confirmed.Peek() || calls != 0 {
			t.Fatalf("btn=%d: stale drag survived outside primary release: confirmed=%v calls=%d", secondaryBtn, confirmed.Peek(), calls)
		}
		tt.Advance(500 * time.Millisecond)
		if info := tt.MustAccessByRole(ui.RoleSlider, "Slide to wipe"); info.Now != 0 {
			t.Fatalf("btn=%d: slider progress did not reset to 0 after cancel, got %v", secondaryBtn, info.Now)
		}
		// A fresh primary drag must confirm cleanly.
		tt.Press(h, 0)
		tt.MoveTo(end)
		tt.Release(end)
		if !confirmed.Peek() || calls != 1 {
			t.Fatalf("btn=%d: fresh drag after canceled secondary-release gesture failed: confirmed=%v calls=%d", secondaryBtn, confirmed.Peek(), calls)
		}
	}
}

func TestSlideConfirmKeyboardCommitSyncResetClearsProgress(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			slideconfirm.Confirm(confirmed, "Slide to rotate key", slideconfirm.Options{
				OnConfirm: func() {
					calls++
					confirmed.Set(false)
				},
			})
		})
	}, testkit.WithSize(420, 140))
	tt.SetLocale("en")
	tt.Frame()

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if confirmed.Peek() || calls != 1 {
		t.Fatalf("initial sync-reset confirm failed: confirmed=%v calls=%d", confirmed.Peek(), calls)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("synchronous reset kept animation frames pending")
	}
	tt.Advance(50 * time.Millisecond)
	if testkit.MotionPending(tt) {
		t.Fatal("synchronous reset retained a pacer timer")
	}

	tt.Key(0, ui.KeyRight)
	info := tt.MustAccessByRole(ui.RoleSlider, "Slide to rotate key")
	if info.Now != 25 {
		t.Fatalf("after sync reset + 1 Right step, now=%v, want 25", info.Now)
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("stale keyProgress allowed single-step bypass: calls=%d, want 1", calls)
	}

	tt.Key(0, ui.KeyRight) // 50%
	tt.Key(0, ui.KeyRight) // 75%
	tt.Key(0, ui.KeyRight) // 100%
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("full 4-step second keyboard confirmation failed: calls=%d, want 2", calls)
	}
}

func TestSlideConfirmMidReturnRegrabCatchesVisiblePuck(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(20)).Children(func() {
			slideconfirm.Confirm(confirmed, "Slide to commit", slideconfirm.Options{
				ArmedLabel: prop.Str("Release to commit"),
				OnConfirm:  func() { calls++ },
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")
	tt.Frame()

	info := tt.MustAccessByRole(ui.RoleSlider, "Slide to commit")
	r := info.Bounds
	h := slideHandleCenter(r, false)

	mid := ui.Point{X: r.X + r.W*0.74, Y: h.Y}
	tt.Press(h, 0)
	tt.MoveTo(mid)
	tt.Release(mid)
	if confirmed.Peek() || !testkit.MotionPending(tt) {
		t.Fatalf("expected active return spring: confirmed=%v pending=%v", confirmed.Peek(), testkit.MotionPending(tt))
	}

	tt.Advance(8 * time.Millisecond)
	catch := ui.Point{X: r.X + r.W*0.60, Y: h.Y}
	end := ui.Point{X: r.X + r.W - 16, Y: h.Y}
	tt.Press(catch, 0)
	tt.MoveTo(end)
	if !tt.HasText("Release to commit") {
		t.Fatal("pressing the visibly returning puck mid-flight did not re-grab it")
	}
	tt.Release(end)
	if !confirmed.Peek() || calls != 1 {
		t.Fatalf("mid-return re-grab did not confirm on release: confirmed=%v calls=%d", confirmed.Peek(), calls)
	}

	confirmed.Set(false)
	tt.Frame()
	tt.ClickAt(ui.Point{X: r.X + r.W - 20, Y: h.Y})
	if confirmed.Peek() || calls != 1 {
		t.Fatalf("tapping destination immediately after host reset re-confirmed: confirmed=%v calls=%d", confirmed.Peek(), calls)
	}
}

func TestSlideConfirmRTLReducedMotionNarrowAndThemes(t *testing.T) {
	confirmed := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(200)).Children(func() {
			slideconfirm.Confirm(confirmed, "Slide RTL confirm", slideconfirm.Options{
				Variant:   slideconfirm.Neutral,
				OnConfirm: func() { calls++ },
			})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()

	info := tt.MustAccessByRole(ui.RoleSlider, "Slide RTL confirm")
	if info.Bounds.W > 200 {
		t.Fatalf("narrow RTL Confirm bounds invalid: %+v", info.Bounds)
	}
	h := slideHandleCenter(info.Bounds, true)
	end := ui.Point{X: info.Bounds.X + 12, Y: h.Y}
	tt.Press(h, 0)
	tt.MoveTo(end)
	tt.Release(end)
	if !confirmed.Peek() || calls != 1 {
		t.Fatalf("RTL ReducedMotion drag failed: confirmed=%v calls=%d", confirmed.Peek(), calls)
	}
	if testkit.MotionPending(tt) {
		t.Fatal("ReducedMotion left frames pending after confirm")
	}

	confirmed.Set(false)
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	for range 4 {
		tt.Key(0, ui.KeyLeft)
	}
	tt.Key(0, ui.KeyEnter)
	if !confirmed.Peek() || calls != 2 {
		t.Fatalf("RTL keyboard Left*4 + Enter failed: confirmed=%v calls=%d", confirmed.Peek(), calls)
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, variant := range []slideconfirm.Variant{slideconfirm.Danger, slideconfirm.Primary, slideconfirm.Neutral} {
			t.Run(fmt.Sprintf("%v/%v", mode, variant), func(t *testing.T) {
				c1 := ui.NewSignal(false)
				c2 := ui.NewSignal(true)
				vt := testkit.New(t, func() {
					tokens := theme.TokensOf()
					ui.Column().Style(
						s.Width(s.Fill), s.Height(s.Fill),
						s.Padding(16),
						s.Gap(10),
						s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					).Children(func() {
						slideconfirm.Confirm(c1, "Ready", slideconfirm.Options{
							Variant: variant,
							Size:    theme.ControlLarge,
						})
						theme.WithReducedMotion(ui.NewSignal(true), func() {
							slideconfirm.Confirm(c2, "Done", slideconfirm.Options{
								Variant: variant,
								Size:    theme.ControlSmall,
								Busy:    prop.True,
							})
						})
					})
				}, testkit.WithSize(400, 180), testkit.WithMode(mode))
				vt.SetLocale("en")
				vt.Frame()

				idleInfo := vt.MustAccessByRole(ui.RoleSlider, "Ready")
				if math.Abs(float64(idleInfo.Bounds.H-64)) > 1 {
					t.Fatalf("Large Confirm height=%v, want 64", idleInfo.Bounds.H)
				}
				if mode == theme.AppearanceBlack {
					hasPureBlack := false
					ySample := int(idleInfo.Bounds.Y + 8)
					xStart := int(idleInfo.Bounds.X + idleInfo.Bounds.W*0.60)
					for dx := 0; dx < 24; dx++ {
						px := vt.Image().RGBAAt(xStart+dx, ySample)
						if px.R == 0 && px.G == 0 && px.B == 0 {
							hasPureBlack = true
							break
						}
					}
					if !hasPureBlack {
						t.Fatal("OLED resting track interior missing pure #000000 canvas fill")
					}
				}
				snap0 := bytes.Clone(vt.Image().Pix)
				vt.Advance(300 * time.Millisecond)
				if !bytes.Equal(snap0, vt.Image().Pix) {
					t.Fatal("ReducedMotion Busy animated pixels across 300ms")
				}
			})
		}
	}
}

func TestSlideConfirmChecksParentOnRelease(t *testing.T) {
	confirmed := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		parent := ui.Column().Disabled(disabled)
		parent.Children(func() {
			slideconfirm.Confirm(confirmed, "Confirm", slideconfirm.Options{
				OnConfirm: func() { calls++ },
			})
		})
	}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))
	row := tt.MustAccessByRole(ui.RoleSlider, "Confirm")
	h := slideHandleCenter(row.Bounds, false)
	end := ui.Point{X: row.Bounds.X + row.Bounds.W - 16, Y: h.Y}
	tt.Press(h, 0)
	tt.MoveTo(end)
	disabled.Set(true)
	tt.Release(end)
	disabled.Set(false)
	tt.Frame()
	if confirmed.Peek() || calls != 0 {
		t.Fatalf("disabled release confirmed=%v calls=%d", confirmed.Peek(), calls)
	}
	tt.Press(h, 0)
	tt.MoveTo(end)
	tt.Release(end)
	if !confirmed.Peek() || calls != 1 {
		t.Fatalf("fresh release confirmed=%v calls=%d", confirmed.Peek(), calls)
	}
}

func slideHasOuterRing(tt *testkit.Harness, r ui.Rect) bool {
	img := tt.Image()
	bg := img.RGBAAt(4, 4)
	// Check focus ring band 2..5 DIP above the horizontal center of the capsule track.
	cx := int(r.X + r.W/2)
	for dy := 2; dy <= 5; dy++ {
		px := img.RGBAAt(cx, int(r.Y)-dy)
		dr := int(px.R) - int(bg.R)
		dg := int(px.G) - int(bg.G)
		db := int(px.B) - int(bg.B)
		if dr*dr+dg*dg+db*db > 30*30 {
			return true
		}
	}
	return false
}

func TestSlideConfirmPointerToKeyboardFocusRing(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			calls := 0
			var slider ui.Element
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					slider = slideconfirm.Confirm(confirmed, "Slide to authorize", slideconfirm.Options{
						Variant:   slideconfirm.Neutral,
						OnConfirm: func() { calls++ },
					})
					ui.Button("Other")
				})
			}, testkit.WithSize(440, 180), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			row := tt.MustAccessByRole(ui.RoleSlider, "Slide to authorize")
			h := slideHandleCenter(row.Bounds, false)

			// 1. Pointer click on grip gives focus without a keyboard focus ring.
			tt.ClickAt(h)
			if slider.FocusVisible() || slideHasOuterRing(tt, row.Bounds) {
				t.Fatal("pointer click painted an unexpected keyboard focus ring")
			}

			// 2. Switching to keyboard (End) after pointer click must restore native FocusVisible and the focus ring.
			tt.Key(0, ui.KeyEnd)
			if !slider.FocusVisible() || !slideHasOuterRing(tt, row.Bounds) {
				t.Fatalf("pressing End after pointer click did not paint a keyboard focus ring: focusVisible=%v", slider.FocusVisible())
			}

			// 3. Returning to pointer click on the empty left track clears the restored keyboard focus ring without confirming.
			tt.ClickAt(h)
			if confirmed.Peek() || calls != 0 {
				t.Fatalf("empty-track click unexpectedly confirmed: confirmed=%v calls=%d", confirmed.Peek(), calls)
			}
			if slider.FocusVisible() || slideHasOuterRing(tt, row.Bounds) {
				t.Fatal("subsequent pointer press did not clear the keyboard focus ring")
			}

			// 4. Reset to rest with Home, clear focus visibility with a pointer click on the grip,
			// then verify stepping with Right arrow restores the ring and blur clears it.
			tt.Key(0, ui.KeyHome)
			tt.ClickAt(h)
			if slider.FocusVisible() || slideHasOuterRing(tt, row.Bounds) {
				t.Fatal("pointer click on resting grip after Home painted an unexpected keyboard focus ring")
			}
			tt.Key(0, ui.KeyRight)
			if !slider.FocusVisible() || !slideHasOuterRing(tt, row.Bounds) {
				t.Fatalf("pressing Right after pointer click did not paint a keyboard focus ring: focusVisible=%v", slider.FocusVisible())
			}
			tt.Key(0, ui.KeyTab)
			if slider.FocusVisible() || slideHasOuterRing(tt, row.Bounds) {
				t.Fatal("focus ring remained after focus moved away")
			}

			// 5. Pointer click -> End -> Enter still shows focus ring while armed and confirms once.
			tt.ClickAt(h)
			tt.Key(0, ui.KeyEnd)
			if !slider.FocusVisible() || !slideHasOuterRing(tt, row.Bounds) {
				t.Fatalf("re-arming with End after pointer click did not show focus ring: focusVisible=%v", slider.FocusVisible())
			}
			tt.Key(0, ui.KeyEnter)
			if !confirmed.Peek() || calls != 1 {
				t.Fatalf("keyboard confirm after pointer click: confirmed=%v calls=%d", confirmed.Peek(), calls)
			}
			if slideHasOuterRing(tt, row.Bounds) {
				t.Fatal("confirmed state kept focus ring painted")
			}
		})
	}
}

func TestSlideConfirmHostFocusNoRing(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			confirmed := ui.NewSignal(false)
			var slider ui.Element
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(24), s.Gap(16),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
				).Children(func() {
					slider = slideconfirm.Confirm(confirmed, "Slide to authorize", slideconfirm.Options{
						Variant: slideconfirm.Neutral,
					})
					ui.Button("Other")
				})
			}, testkit.WithSize(440, 180), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			row := tt.MustAccessByRole(ui.RoleSlider, "Slide to authorize")
			h := slideHandleCenter(row.Bounds, false)

			tt.ClickAt(h)
			tt.Key(0, ui.KeyEnd)
			if !slider.FocusVisible() || !slideHasOuterRing(tt, row.Bounds) {
				t.Fatalf("pressing End after pointer click did not paint a keyboard focus ring: focusVisible=%v", slider.FocusVisible())
			}

			slider.Focus(ui.FocusOptions{NoRing: true})
			tt.Frame()
			if !slider.Focused() {
				t.Fatal("host Focus(NoRing: true) dropped focus from the slider")
			}
			if slider.FocusVisible() || slideHasOuterRing(tt, row.Bounds) {
				t.Fatalf("host Focus(NoRing: true) kept focus ring visible: focusVisible=%v", slider.FocusVisible())
			}
		})
	}
}

func TestSlideConfirmStationaryPointerAfterLayoutShift(t *testing.T) {
	left := ui.NewSignal(float32(300))
	done := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.Row().Children(func() {
			ui.Box().Style(s.Width(left))
			slideconfirm.Confirm(done, "Commit", slideconfirm.Options{})
		})
	}, testkit.WithSize(700, 100))
	p := slideHandleCenter(tt.MustAccessByRole(ui.RoleSlider, "Commit").Bounds, false)
	tt.Press(p, 0)
	left.Set(50)
	tt.Frame()
	if got := tt.MustAccessByRole(ui.RoleSlider, "Commit").Bounds.X; got != 50 {
		t.Fatalf("track moved to x=%v", got)
	}
	tt.Release(p)
	if done.Peek() {
		t.Fatal("moving the track confirmed without pointer movement")
	}
}

func TestSlideConfirmKeyboardRetreatTap(t *testing.T) {
	done := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		slideconfirm.Confirm(done, "Commit", slideconfirm.Options{})
	}, testkit.WithSize(400, 100))
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Advance(time.Second)
	tt.Key(0, ui.KeyLeft)
	info := tt.MustAccessByRole(ui.RoleSlider, "Commit")
	if info.Now != 75 {
		t.Fatalf("progress after retreat = %v", info.Now)
	}
	p := slideHandleCenter(info.Bounds, true)
	tt.Press(p, 0)
	if got := tt.MustAccessByRole(ui.RoleSlider, "Commit").Now; got != 75 {
		t.Errorf("grab after retreat = %v, want 75", got)
	}
	tt.Release(p)
	if done.Peek() {
		t.Fatal("tap confirmed using residual animation progress")
	}
}

func TestSlideConfirmNarrowTrack(t *testing.T) {
	for _, tc := range []struct {
		size   theme.ControlSize
		height float32
	}{{theme.ControlSmall, 48}, {theme.ControlMedium, 56}, {theme.ControlLarge, 64}} {
		done := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			slideconfirm.Confirm(done, "Commit", slideconfirm.Options{Size: tc.size}).Style(s.Width(tc.height + 1))
		}, testkit.WithSize(160, 100))
		p := tt.MustAccessByRole(ui.RoleSlider, "Commit").Bounds.Center()
		tt.Press(p, 0)
		p.X++
		tt.Release(p)
		if done.Peek() {
			t.Errorf("one DIP confirmed at height %v", tc.height)
			continue
		}
		tt.Key(0, ui.KeyEnd)
		tt.Key(0, ui.KeyEnter)
		if !done.Peek() {
			t.Errorf("keyboard confirmation failed at height %v", tc.height)
		}
	}
}

func TestSlideConfirmInDraggableAncestor(t *testing.T) {
	done := ui.NewSignal(false)
	parentPress := false
	h := testkit.New(t, func() {
		ui.Box().DragAxis(s.Horizontal).OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerPress {
				parentPress = true
			}
		}).Children(func() {
			slideconfirm.Confirm(done, "Commit", slideconfirm.Options{})
		})
	}, testkit.WithSize(400, 100))
	r := h.MustAccessByRole(ui.RoleSlider, "Commit").Bounds
	end := slideHandleCenter(r, true)
	h.Press(slideHandleCenter(r, false), 0)
	h.MoveTo(end)
	h.Release(end)
	if !done.Peek() || parentPress {
		t.Fatalf("confirmed=%t, parent pressed=%t", done.Peek(), parentPress)
	}
}

func TestSlideConfirmTouchInVerticalScroll(t *testing.T) {
	for _, vertical := range []bool{true, false} {
		done := ui.NewSignal(false)
		var scroll *ui.ScrollState
		h := testkit.New(t, func() {
			scroll = ui.NewScrollState()
			ui.ScrollView().TrackScroll(scroll).Style(s.Size(380, 200)).Children(func() {
				ui.Column().Style(s.Height(640), s.PaddingTop(90)).Children(func() {
					slideconfirm.Confirm(done, "Commit", slideconfirm.Options{})
				})
			})
		}, testkit.WithSize(400, 240))
		r := h.MustAccessByRole(ui.RoleSlider, "Commit").Bounds
		start := slideHandleCenter(r, false)
		h.FingerDown(start)
		if vertical {
			h.FingerMove(ui.Point{X: start.X + 4, Y: start.Y - 25})
			end := ui.Point{X: start.X + 6, Y: start.Y - 80}
			h.FingerMove(end)
			h.FingerUp(end)
			if scroll.Y() <= 0 || done.Peek() {
				t.Fatalf("vertical touch: scroll=%v confirmed=%t", scroll.Y(), done.Peek())
			}
		} else {
			h.FingerMove(ui.Point{X: start.X + 24, Y: start.Y - 16})
			end := slideHandleCenter(r, true)
			h.FingerMove(end)
			h.FingerUp(end)
			if scroll.Y() != 0 || !done.Peek() {
				t.Fatalf("diagonal slide: scroll=%v confirmed=%t", scroll.Y(), done.Peek())
			}
		}
	}
}

func TestSlideConfirmActivationKeysDuringDrag(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		done := ui.NewSignal(false)
		var track ui.Element
		h := testkit.New(t, func() {
			track = slideconfirm.Confirm(done, "Commit", slideconfirm.Options{})
		}, testkit.WithSize(400, 100))
		p := slideHandleCenter(track.Bounds(), false)
		h.Press(p, 0)
		h.KeyPress(0, key)
		if track.FocusVisible() {
			t.Errorf("%v showed the keyboard ring during drag", key)
		}
		h.Release(p)
		h.Key(0, ui.KeyEnd)
		h.KeyRelease(0, key)
		if done.Peek() {
			t.Errorf("releasing %v armed during drag confirmed", key)
		}
	}
}

func TestSlideConfirmFollowsShallowArc(t *testing.T) {
	done := ui.NewSignal(false)
	calls := 0
	h := testkit.New(t, func() {
		slideconfirm.Confirm(done, "Delete", slideconfirm.Options{
			OnConfirm: func() { calls++ },
		})
	}, testkit.WithSize(420, 240))
	r := h.MustAccessByRole(ui.RoleSlider, "Delete").Bounds
	h.Press(slideHandleCenter(r, false), 0)
	h.MoveTo(ui.Point{X: r.Center().X, Y: r.Y + 1.5*r.H})
	end := slideHandleCenter(r, true)
	end.Y = r.Y + 1.25*r.H
	h.MoveTo(end)
	h.Release(end)
	h.Frame()
	if !done.Peek() || calls != 1 {
		t.Fatalf("curved drag confirmed=%v calls=%d", done.Peek(), calls)
	}
}

func TestSlideConfirmLeavingTrackCancelsDrag(t *testing.T) {
	for _, path := range []string{"detour", "release", "shift"} {
		t.Run(path, func(t *testing.T) {
			top := ui.NewSignal(float32(100))
			done := ui.NewSignal(false)
			calls := 0
			h := testkit.New(t, func() {
				ui.Box().Style(s.Position(s.Absolute), s.Top(top.Get)).Children(func() {
					slideconfirm.Confirm(done, "Delete", slideconfirm.Options{
						ArmedLabel: prop.Str("Release"), OnConfirm: func() { calls++ },
					})
				})
			}, testkit.WithSize(420, 240))
			r := h.MustAccessByRole(ui.RoleSlider, "Delete").Bounds
			start := slideHandleCenter(r, false)
			end := slideHandleCenter(r, true)
			h.Press(start, 0)
			switch path {
			case "detour":
				h.MoveTo(ui.Point{X: start.X, Y: r.Y - 1.25*r.H})
				h.MoveTo(end)
				if h.HasText("Release") {
					t.Error("returning to the track rearmed a canceled drag")
				}
			case "release":
				h.MoveTo(end)
				end.Y = r.Y + 2.25*r.H
			case "shift":
				h.MoveTo(end)
				top.Set(0)
				h.Frame()
			}
			h.Release(end)
			h.Frame()
			if done.Peek() || calls != 0 {
				t.Fatalf("off-track drag confirmed=%v calls=%d", done.Peek(), calls)
			}
		})
	}
}
