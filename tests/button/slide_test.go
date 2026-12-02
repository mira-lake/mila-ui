package button_test

import (
	"bytes"
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func slideHandleCenter(r ui.Rect, rtl bool) (x, y float32) {
	if rtl {
		return r.X + r.W - 28, r.Y + r.H/2
	}
	return r.X + 28, r.Y + r.H/2
}

func TestSlideConfirmPointerDragThresholdRetreatAndConfirmOnce(t *testing.T) {
	for _, pointer := range []ui.PointerType{ui.PointerMouse, ui.PointerTouch, ui.PointerPen} {
		t.Run(fmt.Sprintf("pointer-%d", pointer), func(t *testing.T) {
			confirmed, calls := false, 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(true))
				ui.Column(c).Padding(20).Children(func() {
					c.Key("slide-delete")
					button.SlideConfirm(c, &confirmed, "Slide to delete", button.SlideConfirmOptions{
						Variant:        button.SlideDanger,
						ArmedLabel:     "Release to delete",
						ConfirmedLabel: "Deleted",
						OnConfirm:      func() { calls++ },
					})
				})
			}, 420, 140)
			tt.SetLocale("en")
			tt.UsePointer(pointer, .5)

			if tt.FramePending() {
				t.Fatal("SlideConfirm left frames pending at rest")
			}

			info, ok := tt.AccessByRole(ui.RoleSlider, "Slide to delete")
			if !ok {
				t.Fatal("missing SlideConfirm slider role")
			}
			r := info.Bounds
			hx, hy := slideHandleCenter(r, false)

			// 1. Tapping the far destination end must NEVER confirm.
			tt.ClickAt(r.X+r.W-20, hy)
			tt.Advance(400 * time.Millisecond)
			if confirmed || calls != 0 {
				t.Fatal("clicking the destination end of the track confirmed")
			}

			// 2. Dragging halfway and releasing springs back without confirming.
			tt.Press(hx, hy)
			tt.Move(r.X+r.W*0.55, hy)
			tt.Release(r.X+r.W*0.55, hy)
			if confirmed || calls != 0 {
				t.Fatal("releasing below threshold confirmed")
			}
			tt.Advance(600 * time.Millisecond)
			if tt.FramePending() {
				t.Fatal("spring return did not settle to zero pending frames")
			}

			// 3. Dragging past threshold arms the control, but retreating before
			// release disarms cleanly without confirming.
			tt.Press(hx, hy)
			tt.Move(r.X+r.W-16, hy)
			if !tt.HasText("Release to delete") {
				t.Fatal("crossing threshold did not show armed label")
			}
			tt.Move(r.X+r.W*0.45, hy)
			tt.Release(r.X+r.W*0.45, hy)
			if confirmed || calls != 0 {
				t.Fatal("retreating below threshold before release still confirmed")
			}
			tt.Advance(500 * time.Millisecond)

			// 4. Dragging past threshold and releasing confirms exactly once.
			tt.Press(hx, hy)
			tt.Move(r.X+r.W-16, hy)
			tt.Release(r.X+r.W-16, hy)
			if !confirmed || calls != 1 {
				t.Fatalf("threshold release confirmed=%v calls=%d, want true / 1", confirmed, calls)
			}
			doneInfo, ok := tt.AccessByRole(ui.RoleSlider, "Deleted")
			if !ok || !doneInfo.Disabled {
				t.Fatalf("confirmed SlideConfirm did not latch disabled: %+v ok=%v", doneInfo, ok)
			}

			// 5. Re-dragging while confirmed cannot fire again, and it settles with zero frames.
			tt.Press(hx, hy)
			tt.Move(r.X+r.W-16, hy)
			tt.Release(r.X+r.W-16, hy)
			tt.Advance(800 * time.Millisecond)
			if calls != 1 || tt.FramePending() {
				t.Fatalf("latched state re-fired or kept ticking: calls=%d pending=%v", calls, tt.FramePending())
			}

			// 6. Explicit host reset rearms cleanly for another confirmation.
			confirmed = false
			tt.Frame()
			tt.Advance(500 * time.Millisecond)
			tt.Press(hx, hy)
			tt.Move(r.X+r.W-16, hy)
			tt.Release(r.X+r.W-16, hy)
			if !confirmed || calls != 2 {
				t.Fatalf("host reset did not rearm: confirmed=%v calls=%d", confirmed, calls)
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
			confirmedA, confirmedB := false, false
			activeConfirmed := &confirmedA
			targetKey := "item-a"
			disabled, ancDisabled, busy, hidden, removed := false, false, false, false, false
			calls := 0

			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Padding(20).Gap(12).Children(func() {
					ui.Column(c).Disabled(ancDisabled).Hidden(hidden).Children(func() {
						if removed {
							return
						}
						c.Key("slide")
						button.SlideConfirm(c, activeConfirmed, "Slide action", button.SlideConfirmOptions{
							TargetKey: targetKey,
							Disabled:  disabled,
							Busy:      busy,
							OnConfirm: func() { calls++ },
						})
					})
					ui.Button(c, "Other")
				})
			}, 420, 180)
			tt.SetLocale("en")

			info, ok := tt.AccessByRole(ui.RoleSlider, "Slide action")
			if !ok {
				t.Fatal("missing SlideConfirm")
			}
			r := info.Bounds
			hx, hy := slideHandleCenter(r, false)

			if mode == "key-blur" || mode == "key-target-key" {
				tt.Key(0, ui.KeyTab)
				tt.Key(0, ui.KeyEnd)
			} else {
				tt.Press(hx, hy)
				tt.Move(r.X+r.W-16, hy)
			}

			switch mode {
			case "escape":
				tt.Key(0, ui.KeyEscape)
			case "cancel-press":
				tt.CancelPress()
			case "pointer-blur", "key-blur":
				tt.Key(0, ui.KeyTab)
			case "disabled":
				disabled = true
			case "ancestor-disabled":
				ancDisabled = true
			case "busy":
				busy = true
			case "hidden":
				hidden = true
			case "window-hidden":
				tt.SetWindowHidden(true)
			case "removed":
				removed = true
			case "target-ptr":
				activeConfirmed = &confirmedB
			case "target-key", "key-target-key":
				targetKey = "item-b"
			}
			tt.Frame()

			if mode == "key-blur" || mode == "key-target-key" {
				tt.Key(0, ui.KeyEnter)
			} else {
				tt.Release(r.X+r.W-16, hy)
			}

			if confirmedA || confirmedB || calls != 0 {
				t.Fatalf("%s did not cancel confirmation: A=%v B=%v calls=%d", mode, confirmedA, confirmedB, calls)
			}

			disabled, ancDisabled, busy, hidden, removed = false, false, false, false, false
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Advance(800 * time.Millisecond)
			if tt.FramePending() {
				t.Fatalf("%s left frames pending after settle", mode)
			}
		})
	}
}

func TestSlideConfirmBusyHostOwnershipAndNoAutoReset(t *testing.T) {
	confirmed, busy, calls := false, false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("slide-busy")
			button.SlideConfirm(c, &confirmed, "Slide to purge", button.SlideConfirmOptions{
				Busy:           busy,
				BusyLabel:      "Purging…",
				ConfirmedLabel: "Purged",
				OnConfirm: func() {
					calls++
					busy = true
				},
			})
		})
	}, 420, 140)
	tt.SetLocale("en")

	info, _ := tt.AccessByRole(ui.RoleSlider, "Slide to purge")
	hx, hy := slideHandleCenter(info.Bounds, false)
	tt.Press(hx, hy)
	tt.Move(info.Bounds.X+info.Bounds.W-16, hy)
	tt.Release(info.Bounds.X+info.Bounds.W-16, hy)

	if !confirmed || !busy || calls != 1 {
		t.Fatalf("post-confirm state confirmed=%v busy=%v calls=%d", confirmed, busy, calls)
	}
	busyInfo, ok := tt.AccessByRole(ui.RoleSlider, "Purging…")
	if !ok || !busyInfo.Busy || !busyInfo.Disabled {
		t.Fatalf("expected busy disabled slider: %+v ok=%v", busyInfo, ok)
	}

	// Advancing a long time must NEVER auto-clear Busy or confirmed.
	tt.Advance(10 * time.Second)
	if !confirmed || !busy || calls != 1 {
		t.Fatalf("control mutated host state autonomously: confirmed=%v busy=%v calls=%d", confirmed, busy, calls)
	}

	// Host marks job done (still confirmed, never auto-resets).
	busy = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Purged"); !ok {
		t.Fatal("missing ConfirmedLabel after host cleared Busy")
	}

	// Host resets confirmed to allow another cycle.
	confirmed = false
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleSlider, "Slide to purge"); !ok {
		t.Fatal("host reset did not return to ready label")
	}

	// Nil confirmed pointer renders safely disabled.
	nilTester := ui.NewTester(func(c *ui.Context) {
		button.SlideConfirm(c, nil, "Nil target", button.SlideConfirmOptions{})
	}, 400, 100)
	if ni, ok := nilTester.AccessByRole(ui.RoleSlider, "Nil target"); !ok || !ni.Disabled {
		t.Fatalf("nil confirmed did not disable SlideConfirm: %+v ok=%v", ni, ok)
	}
}

func TestSlideConfirmKeyboardPathAndAutoRepeatBlocked(t *testing.T) {
	confirmed, calls, hostEscapes := false, 0, 0
	keyArmedLabel := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(20).Children(func() {
			c.OnShortcut(0, ui.KeyEscape, func() { hostEscapes++ })
			c.Key("kbd-slide")
			button.SlideConfirm(c, &confirmed, "Slide to deploy", button.SlideConfirmOptions{
				Variant:       button.SlidePrimary,
				Icon:          icons.Rocket(),
				ArmedLabel:    "Release to deploy",
				KeyArmedLabel: keyArmedLabel,
				OnConfirm:     func() { calls++ },
			})
		})
	}, 420, 140)
	tt.SetLocale("en")

	// Pointer drag past threshold shows pointer ArmedLabel, not keyboard copy.
	info, _ := tt.AccessByRole(ui.RoleSlider, "Slide to deploy")
	hx, hy := slideHandleCenter(info.Bounds, false)
	tt.Press(hx, hy)
	tt.Move(info.Bounds.X+info.Bounds.W-16, hy)
	if !tt.HasText("Release to deploy") || tt.HasText("Press Enter or Space to confirm") {
		t.Fatal("pointer armed state did not show ArmedLabel exclusively")
	}
	tt.Move(hx, hy)
	tt.Release(hx, hy)
	tt.Advance(500 * time.Millisecond)

	// Pressing Enter or Space at 0% must NEVER confirm.
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if confirmed || calls != 0 {
		t.Fatal("Enter/Space confirmed at 0% before arming")
	}

	// Step forward via Right arrow 4 times; auto-repeat must be ignored.
	tt.Key(0, ui.KeyRight) // 25%
	tt.KeyRepeat(0, ui.KeyRight)
	tt.Key(0, ui.KeyRight) // 50%
	tt.Key(0, ui.KeyLeft)  // back to 25%
	tt.Key(0, ui.KeyRight) // 50%
	tt.Key(0, ui.KeyRight) // 75%
	if confirmed || calls != 0 {
		t.Fatal("arrow stepping confirmed before Enter/Space")
	}

	// Escape cancels partial keyboard progress and still reaches host Escape handler.
	tt.Key(0, ui.KeyEscape)
	if hostEscapes != 1 {
		t.Fatalf("host Escape handler count = %d, want 1", hostEscapes)
	}
	tt.Key(0, ui.KeyEnter)
	if confirmed || calls != 0 {
		t.Fatal("Enter confirmed after Escape canceled keyboard progress")
	}

	// Jump to armed detent with End -> shows keyboard prompt even when ArmedLabel is set.
	tt.Key(0, ui.KeyEnd)
	if confirmed || !tt.HasText("Press Enter or Space to confirm") || tt.HasText("Release to deploy") {
		t.Fatal("End showed pointer ArmedLabel or missed keyboard armed prompt")
	}

	// Explicit KeyArmedLabel overrides the keyboard prompt cleanly.
	keyArmedLabel = "Hit Enter to launch"
	tt.Frame()
	if !tt.HasText("Hit Enter to launch") {
		t.Fatal("custom KeyArmedLabel did not override keyboard armed prompt")
	}

	// Repeated Enter must not commit.
	tt.KeyRepeat(0, ui.KeyEnter)
	if confirmed || calls != 0 {
		t.Fatal("repeated Enter confirmed")
	}
	// Explicit non-repeated Space commits once.
	tt.Key(0, ui.KeySpace)
	if !confirmed || calls != 1 {
		t.Fatalf("Space commit confirmed=%v calls=%d, want true / 1", confirmed, calls)
	}
	// Repeated Space cannot re-confirm.
	tt.KeyRepeat(0, ui.KeySpace)
	if calls != 1 {
		t.Fatalf("repeated Space re-confirmed: %d", calls)
	}
}

func TestSlideConfirmIgnoresSecondaryButtonReleaseDuringPrimaryDrag(t *testing.T) {
	confirmed, calls := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("slide-secondary")
			button.SlideConfirm(c, &confirmed, "Slide to wipe", button.SlideConfirmOptions{
				ArmedLabel: "Release to wipe",
				OnConfirm:  func() { calls++ },
			})
		})
	}, 420, 140)
	tt.SetLocale("en")

	info, ok := tt.AccessByRole(ui.RoleSlider, "Slide to wipe")
	if !ok {
		t.Fatal("missing SlideConfirm slider")
	}
	r := info.Bounds
	hx, hy := slideHandleCenter(r, false)
	endX := r.X + r.W - 16

	// Hold secondary button while dragging primary button past threshold;
	// releasing the secondary button must not confirm or drop primary capture.
	for _, secondaryBtn := range []int{1, 2} {
		confirmed, calls = false, 0
		tt.Frame()
		tt.Advance(500 * time.Millisecond)

		tt.PressButton(secondaryBtn, endX, hy)
		tt.Press(hx, hy)
		tt.Move(endX, hy)
		if !tt.HasText("Release to wipe") {
			t.Fatalf("btn=%d: primary drag past threshold did not arm", secondaryBtn)
		}
		tt.ReleaseButton(secondaryBtn, endX, hy)
		if confirmed || calls != 0 {
			t.Fatalf("btn=%d: secondary button release falsely confirmed: confirmed=%v calls=%d", secondaryBtn, confirmed, calls)
		}
		// Primary capture must stay intact: retreating disarms, advancing re-arms, primary release confirms once.
		tt.Move(r.X+r.W*0.40, hy)
		if tt.HasText("Release to wipe") {
			t.Fatalf("btn=%d: primary drag capture was lost after secondary button release", secondaryBtn)
		}
		tt.Move(endX, hy)
		tt.Release(endX, hy)
		if !confirmed || calls != 1 {
			t.Fatalf("btn=%d: primary release after secondary release failed: confirmed=%v calls=%d", secondaryBtn, confirmed, calls)
		}
	}
}

func TestSlideConfirmKeyboardCommitSyncResetClearsProgress(t *testing.T) {
	confirmed, calls := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(20).Children(func() {
			c.Key("slide-sync-reset")
			button.SlideConfirm(c, &confirmed, "Slide to rotate key", button.SlideConfirmOptions{
				OnConfirm: func() {
					calls++
					// Synchronously reset confirmed inside OnConfirm (e.g. validation failure or retry).
					confirmed = false
				},
			})
		})
	}, 420, 140)
	tt.SetLocale("en")

	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if confirmed || calls != 1 {
		t.Fatalf("initial sync-reset confirm failed: confirmed=%v calls=%d", confirmed, calls)
	}
	if tt.FramePending() {
		t.Fatal("synchronous reset kept animation frames pending")
	}

	// Single Right press must advance from 0% to 25% only; Enter MUST NOT confirm.
	tt.Key(0, ui.KeyRight)
	info, ok := tt.AccessByRole(ui.RoleSlider, "Slide to rotate key")
	if !ok || info.Now != 25 {
		t.Fatalf("after sync reset + 1 Right step, now=%v ok=%v, want 25", info.Now, ok)
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("stale keyProgress allowed single-step bypass: calls=%d, want 1", calls)
	}

	// Completing the remaining 3 steps reaches 100% and confirms cleanly on Enter.
	tt.Key(0, ui.KeyRight) // 50%
	tt.Key(0, ui.KeyRight) // 75%
	tt.Key(0, ui.KeyRight) // 100%
	tt.Key(0, ui.KeyEnter)
	if calls != 2 {
		t.Fatalf("full 4-step second keyboard confirmation failed: calls=%d, want 2", calls)
	}
}

func TestSlideConfirmMidReturnRegrabCatchesVisiblePuck(t *testing.T) {
	confirmed, calls := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(20).Children(func() {
			c.Key("slide-regrab")
			button.SlideConfirm(c, &confirmed, "Slide to commit", button.SlideConfirmOptions{
				ArmedLabel: "Release to commit",
				OnConfirm:  func() { calls++ },
			})
		})
	}, 420, 140)
	tt.SetLocale("en")

	info, ok := tt.AccessByRole(ui.RoleSlider, "Slide to commit")
	if !ok {
		t.Fatal("missing SlideConfirm slider")
	}
	r := info.Bounds
	hx, hy := slideHandleCenter(r, false)

	// Drag to ~74% (below 88% threshold) and release so the handle springs back.
	midX := r.X + r.W*0.74
	tt.Press(hx, hy)
	tt.Move(midX, hy)
	tt.Release(midX, hy)
	if confirmed || !tt.FramePending() {
		t.Fatalf("expected active return spring: confirmed=%v pending=%v", confirmed, tt.FramePending())
	}

	// Advance 40ms into the return animation: the visible puck is still far from
	// home (~55-68% along the track), well outside the resting home hit box.
	tt.Advance(40 * time.Millisecond)
	catchX := r.X + r.W*0.60
	tt.Press(catchX, hy)
	tt.Move(r.X+r.W-16, hy)
	if !tt.HasText("Release to commit") {
		t.Fatal("pressing the visibly returning puck mid-flight did not re-grab it")
	}
	tt.Release(r.X+r.W-16, hy)
	if !confirmed || calls != 1 {
		t.Fatalf("mid-return re-grab did not confirm on release: confirmed=%v calls=%d", confirmed, calls)
	}

	// Host reset starts the puck returning from 100%; tapping the destination
	// end immediately after reset must NOT accidentally re-confirm.
	confirmed = false
	tt.Frame()
	tt.ClickAt(r.X+r.W-20, hy)
	if confirmed || calls != 1 {
		t.Fatalf("tapping destination immediately after host reset re-confirmed: confirmed=%v calls=%d", confirmed, calls)
	}
}

func TestSlideConfirmRTLReducedMotionNarrowAndThemes(t *testing.T) {
	// RTL drag (right-to-left) and RTL keyboard (Left arrow advances).
	confirmed, calls := false, 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(16).Width(200).Children(func() {
			c.Key("rtl-slide")
			button.SlideConfirm(c, &confirmed, "Slide RTL confirm", button.SlideConfirmOptions{
				Variant:      button.SlideNeutral,
				ReduceMotion: true,
				OnConfirm:    func() { calls++ },
			})
		})
	}, 240, 120)
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)

	info, ok := tt.AccessByRole(ui.RoleSlider, "Slide RTL confirm")
	if !ok || info.Bounds.W > 200 {
		t.Fatalf("narrow RTL SlideConfirm bounds invalid: %+v ok=%v", info.Bounds, ok)
	}
	// Under ReduceMotion, dragging MUST remain completely functional.
	hx, hy := slideHandleCenter(info.Bounds, true)
	tt.Press(hx, hy)
	// Moving left to destination end in RTL confirms on release.
	tt.Move(info.Bounds.X+12, hy)
	tt.Release(info.Bounds.X+12, hy)
	if !confirmed || calls != 1 {
		t.Fatalf("RTL ReducedMotion drag failed: confirmed=%v calls=%d", confirmed, calls)
	}
	if tt.FramePending() {
		t.Fatal("ReducedMotion left frames pending after confirm")
	}

	// Reset and verify RTL keyboard (KeyLeft steps forward 4 times -> Enter confirms).
	confirmed = false
	tt.Frame()
	tt.Key(0, ui.KeyTab)
	for range 4 {
		tt.Key(0, ui.KeyLeft)
	}
	tt.Key(0, ui.KeyEnter)
	if !confirmed || calls != 2 {
		t.Fatalf("RTL keyboard Left*4 + Enter failed: confirmed=%v calls=%d", confirmed, calls)
	}

	// Verify Light, Dark, OLED Pure Black variants, heights, and ReducedMotion static Busy.
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, variant := range []button.SlideVariant{button.SlideDanger, button.SlidePrimary, button.SlideNeutral} {
			t.Run(fmt.Sprintf("%v/%v", mode, variant), func(t *testing.T) {
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
				c1, c2 := false, true
				busy := true
				vt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(16).Gap(10).Background(a.Theme.Background).Children(func() {
						c.Key("idle")
						button.SlideConfirm(c, &c1, "Ready", button.SlideConfirmOptions{
							Variant: variant,
							Size:    button.Large,
						})
						c.Key("busy")
						button.SlideConfirm(c, &c2, "Done", button.SlideConfirmOptions{
							Variant:      variant,
							Size:         button.Small,
							Busy:         busy,
							ReduceMotion: true,
						})
					})
				}, 400, 180)
				vt.SetLocale("en")

				idleInfo, ok := vt.AccessByRole(ui.RoleSlider, "Ready")
				if !ok || math.Abs(float64(idleInfo.Bounds.H-64)) > 1 {
					t.Fatalf("Large SlideConfirm height=%v, want 64", idleInfo.Bounds.H)
				}
				if mode == theme.AppearanceBlack {
					// Interior of resting OLED track stays pure #000000 (between any etched rail stripes).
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
						t.Fatalf("OLED resting track interior missing pure #000000 canvas fill")
					}
				}
				// ReducedMotion Busy must render statically across time.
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
	var confirmed, disabled bool
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		parent := ui.Column(c)
		parent.Children(func() {
			button.SlideConfirm(c, &confirmed, "Confirm", button.SlideConfirmOptions{ReduceMotion: true, OnConfirm: func() { calls++ }})
		})
		parent.Disabled(disabled)
	}, 420, 140)
	row, ok := tt.AccessByRole(ui.RoleSlider, "Confirm")
	if !ok {
		t.Fatal("missing slider")
	}
	x, y := slideHandleCenter(row.Bounds, false)
	end := row.Bounds.X + row.Bounds.W - 16
	tt.Press(x, y)
	tt.Move(end, y)
	disabled = true
	tt.Release(end, y)
	disabled = false
	tt.Frame()
	if confirmed || calls != 0 {
		t.Fatalf("disabled release confirmed=%v calls=%d", confirmed, calls)
	}
	tt.Press(x, y)
	tt.Move(end, y)
	tt.Release(end, y)
	if !confirmed || calls != 1 {
		t.Fatalf("fresh release confirmed=%v calls=%d", confirmed, calls)
	}
}
