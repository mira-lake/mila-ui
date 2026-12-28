package notification_test

import (
	"fmt"
	"math"
	"sort"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func closeButtonsSortedByY(h *testkit.Harness) []ui.Rect {
	var out []ui.Rect
	for _, n := range h.AccessAll() {
		if n.Role == ui.RoleButton && n.Name == "Close notification" && !n.Offscreen && !n.Bounds.Empty() {
			out = append(out, n.Bounds)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Y < out[j].Y })
	return out
}

func cardBoundsByTitle(t *testing.T, h *testkit.Harness, title string) ui.Rect {
	t.Helper()
	card, ok := h.AccessByRole(ui.RoleStatus, title)
	if !ok || card.Offscreen || card.Bounds.Empty() {
		t.Fatalf("missing visible notification card %q", title)
	}
	return card.Bounds
}

func TestExpandedStackPointerCloseDefersReflowAndProtectsHitArea(t *testing.T) {
	for _, placement := range []notification.Placement{notification.TopEnd, notification.BottomEnd} {
		for _, reduced := range []bool{false, true} {
			name := "top-end"
			if placement == notification.BottomEnd {
				name = "bottom-end"
			}
			if reduced {
				name += "/reduced"
			} else {
				name += "/motion"
			}
			t.Run(name, func(t *testing.T) {
				var state notification.State
				closes := 0
				h := testkit.New(t, func() {
					notification.Viewport(&state, notification.ViewportOptions{
						Stack:     notification.StackExpanded,
						Placement: placement,
					})
				}, testkit.WithSize(720, 520), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")

				for _, item := range []struct {
					id, title, body string
				}{
					{"n1", "Notes exported", "workspace-notes.pdf"},
					{"n2", "Report ready", "See the changes in your project folder."},
					{"n3", "Workspace synced", ""},
				} {
					state.Show(notification.Notice{
						ID:          item.id,
						Title:       item.title,
						Description: item.body,
						Tone:        notification.Info,
						Duration:    8 * time.Second,
						OnClose:     func() { closes++ },
					})
				}
				h.Frame()
				away := ui.Point{X: 12, Y: 490}
				if placement == notification.BottomEnd {
					away = ui.Point{X: 12, Y: 20}
				}
				h.MoveTo(away)
				h.Advance(400 * time.Millisecond)

				r1Before := cardBoundsByTitle(t, h, "Notes exported")
				r2Before := cardBoundsByTitle(t, h, "Report ready")
				r3Before := cardBoundsByTitle(t, h, "Workspace synced")
				closeRects := closeButtonsSortedByY(h)
				if len(closeRects) != 3 {
					t.Fatalf("expected 3 close buttons, got %d", len(closeRects))
				}
				midClose := closeRects[1].Center()

				// Pointer click closes the middle card; pointer stays in place on the stack.
				h.MoveTo(midClose)
				h.Frame()
				h.ClickAt(midClose)
				h.Advance(250 * time.Millisecond)

				if h.HasText("Report ready") || closes != 1 {
					t.Fatalf("middle card did not close cleanly: closes=%d", closes)
				}
				r1Held := cardBoundsByTitle(t, h, "Notes exported")
				r3Held := cardBoundsByTitle(t, h, "Workspace synced")
				if math.Abs(float64(r1Held.Y-r1Before.Y)) > 0.5 || math.Abs(float64(r3Held.Y-r3Before.Y)) > 0.5 {
					t.Fatalf("surviving cards shifted while pointer remained on stack: n1 %.1f->%.1f, n3 %.1f->%.1f (n2 was %.1f)",
						r1Before.Y, r1Held.Y, r3Before.Y, r3Held.Y, r2Before.Y)
				}

				// Repeating a click at the exact same coordinates must not hit the next card's close button.
				h.ClickAt(midClose)
				h.Frame()
				if closes != 1 || !h.HasText("Notes exported") || !h.HasText("Workspace synced") {
					t.Fatalf("second click at same coordinates dismissed another card: closes=%d texts=%v", closes, h.Texts())
				}

				// Auto-dismiss timers stay paused while pointer lingers in the vacated slot.
				h.Advance(10 * time.Second)
				if closes != 1 || !h.HasText("Notes exported") || !h.HasText("Workspace synced") {
					t.Fatalf("hover pause broke while pointer stayed in vacated slot: closes=%d", closes)
				}

				// Moving pointer away releases the vacated slot.
				h.MoveTo(away)
				if reduced {
					h.Frame()
					h.Frame()
					if h.Animating() {
						t.Fatal("reduced motion should snap reflow directly without animation")
					}
				} else {
					h.Frame()
					h.Advance(60 * time.Millisecond)
					r1Mid := cardBoundsByTitle(t, h, "Notes exported")
					r3Mid := cardBoundsByTitle(t, h, "Workspace synced")
					if placement == notification.TopEnd {
						wantFinal := r1Before.Y + r1Before.H + 12
						if !(r3Mid.Y < r3Held.Y-1 && r3Mid.Y > wantFinal+1) {
							t.Fatalf("expected animated top-end reflow between %.1f and %.1f, got %.1f", wantFinal, r3Held.Y, r3Mid.Y)
						}
					} else {
						wantFinal := r3Before.Y - 12 - r1Before.H
						if !(r1Mid.Y > r1Held.Y+1 && r1Mid.Y < wantFinal-1) {
							t.Fatalf("expected animated bottom-end reflow between %.1f and %.1f, got %.1f", r1Held.Y, wantFinal, r1Mid.Y)
						}
					}
					h.Advance(600 * time.Millisecond)
				}

				r1Final := cardBoundsByTitle(t, h, "Notes exported")
				r3Final := cardBoundsByTitle(t, h, "Workspace synced")
				if placement == notification.TopEnd {
					wantY := r1Before.Y + r1Before.H + 12
					if math.Abs(float64(r1Final.Y-r1Before.Y)) > 0.5 || math.Abs(float64(r3Final.Y-wantY)) > 0.5 {
						t.Fatalf("top-end final reflow mismatch: n1=%.1f (want %.1f), n3=%.1f (want %.1f)", r1Final.Y, r1Before.Y, r3Final.Y, wantY)
					}
				} else {
					wantY := r3Before.Y - 12 - r1Before.H
					if math.Abs(float64(r3Final.Y-r3Before.Y)) > 0.5 || math.Abs(float64(r1Final.Y-wantY)) > 0.5 {
						t.Fatalf("bottom-end final reflow mismatch: n1=%.1f (want %.1f), n3=%.1f (want %.1f)", r1Final.Y, wantY, r3Final.Y, r3Before.Y)
					}
				}
				if h.Animating() || h.FrameRequested() {
					t.Fatalf("stack did not settle after collapse: anim=%v frame=%v", h.Animating(), h.FrameRequested())
				}

				// Countdown resumes after pointer leaves and expires remaining notices.
				h.Advance(9 * time.Second)
				h.Advance(300 * time.Millisecond)
				if closes != 3 || h.HasText("Notes exported") || h.HasText("Workspace synced") || h.Timers() != 0 {
					t.Fatalf("remaining notices did not expire after pointer left: closes=%d timers=%d", closes, h.Timers())
				}
			})
		}
	}
}

func TestExpandedStackSequentialTopClosesProtectHitArea(t *testing.T) {
	var state notification.State
	closes := 0
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{
			Stack:     notification.StackExpanded,
			Placement: notification.TopEnd,
		})
	}, testkit.WithSize(720, 520))
	h.SetLocale("en")

	for _, item := range []struct{ id, title string }{
		{"a", "First"},
		{"b", "Second"},
		{"c", "Third"},
	} {
		state.Show(notification.Notice{
			ID:       item.id,
			Title:    item.title,
			Duration: -1,
			OnClose:  func() { closes++ },
		})
	}
	h.Frame()
	away := ui.Point{X: 12, Y: 490}
	h.MoveTo(away)
	h.Advance(400 * time.Millisecond)

	rFirst := cardBoundsByTitle(t, h, "First")
	rSecond := cardBoundsByTitle(t, h, "Second")
	rThird := cardBoundsByTitle(t, h, "Third")
	btnRects := closeButtonsSortedByY(h)
	if len(btnRects) != 3 {
		t.Fatalf("expected 3 close buttons, got %d", len(btnRects))
	}

	// Close top card and click the same point again.
	p1 := btnRects[0].Center()
	h.MoveTo(p1)
	h.Frame()
	h.ClickAt(p1)
	h.Advance(250 * time.Millisecond)
	if closes != 1 || h.HasText("First") {
		t.Fatalf("top card close failed: closes=%d", closes)
	}
	if math.Abs(float64(cardBoundsByTitle(t, h, "Second").Y-rSecond.Y)) > 0.5 ||
		math.Abs(float64(cardBoundsByTitle(t, h, "Third").Y-rThird.Y)) > 0.5 {
		t.Fatal("lower cards shifted after top card pointer close")
	}
	h.ClickAt(p1)
	h.Frame()
	if closes != 1 || !h.HasText("Second") {
		t.Fatalf("repeat click at top slot hit second card: closes=%d", closes)
	}

	// Move to second card's close button and close it too; third card stays at its original Y.
	p2 := btnRects[1].Center()
	h.MoveTo(p2)
	h.Frame()
	h.ClickAt(p2)
	h.Advance(250 * time.Millisecond)
	if closes != 2 || h.HasText("Second") {
		t.Fatalf("second card close failed: closes=%d", closes)
	}
	if math.Abs(float64(cardBoundsByTitle(t, h, "Third").Y-rThird.Y)) > 0.5 {
		t.Fatal("third card shifted after sequential pointer closes")
	}
	h.ClickAt(p2)
	h.Frame()
	if closes != 2 || !h.HasText("Third") {
		t.Fatalf("repeat click at second slot hit third card: closes=%d", closes)
	}

	// Leaving the stack collapses both vacated slots and glides the third card to the top anchor.
	h.MoveTo(away)
	h.Advance(700 * time.Millisecond)
	if got := cardBoundsByTitle(t, h, "Third").Y; math.Abs(float64(got-rFirst.Y)) > 0.5 {
		t.Fatalf("third card did not collapse to top anchor: got %.1f, want %.1f", got, rFirst.Y)
	}
}

func TestNotificationKeyboardAndNoPointerCloseReflowImmediately(t *testing.T) {
	t.Run("keyboard_close_while_hovered", func(t *testing.T) {
		var state notification.State
		h := testkit.New(t, func() {
			notification.Viewport(&state, notification.ViewportOptions{
				Stack:     notification.StackExpanded,
				Placement: notification.TopEnd,
			})
		}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		state.Show(notification.Notice{ID: "n1", Title: "First", Duration: -1})
		state.Show(notification.Notice{ID: "n2", Title: "Second", Duration: -1})
		state.Show(notification.Notice{ID: "n3", Title: "Third", Duration: -1})
		h.Frame()

		r1 := cardBoundsByTitle(t, h, "First")
		r2 := cardBoundsByTitle(t, h, "Second")
		// Rest pointer over the first card so stack is hovered while dismissing the second with keyboard.
		h.MoveTo(r1.Center())
		h.Frame()

		// Tab to first close button, then second close button, then dismiss with Space.
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeySpace)
		h.Frame()

		if h.HasText("Second") {
			t.Fatal("keyboard Space did not close focused second card")
		}
		r3After := cardBoundsByTitle(t, h, "Third")
		if math.Abs(float64(r3After.Y-r2.Y)) > 0.5 {
			t.Fatalf("keyboard close deferred reflow instead of collapsing: n3.Y=%.1f want %.1f", r3After.Y, r2.Y)
		}
	})

	t.Run("programmatic_dismiss_without_pointer", func(t *testing.T) {
		for _, reduced := range []bool{false, true} {
			var state notification.State
			h := testkit.New(t, func() {
				notification.Viewport(&state, notification.ViewportOptions{
					Stack:     notification.StackExpanded,
					Placement: notification.TopEnd,
				})
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(reduced))
			h.SetLocale("en")

			state.Show(notification.Notice{ID: "n1", Title: "First", Duration: -1})
			state.Show(notification.Notice{ID: "n2", Title: "Second", Duration: -1})
			state.Show(notification.Notice{ID: "n3", Title: "Third", Duration: -1})
			h.Frame()
			h.MoveTo(ui.Point{X: 12, Y: 490})
			h.Advance(400 * time.Millisecond)

			r1 := cardBoundsByTitle(t, h, "First")
			r2 := cardBoundsByTitle(t, h, "Second")
			r3Before := cardBoundsByTitle(t, h, "Third")
			state.Dismiss("n2")
			if reduced {
				h.Frame()
				if h.Animating() {
					t.Fatal("reduced motion programmatic dismiss animated reflow")
				}
			} else {
				h.Frame()
				h.Advance(60 * time.Millisecond)
				r3Mid := cardBoundsByTitle(t, h, "Third")
				want := r1.Y + r1.H + 12
				if !(r3Mid.Y < r3Before.Y-1 && r3Mid.Y > want+1) {
					t.Fatalf("expected smooth reflow on non-pointer dismiss between %.1f and %.1f, got %.1f", want, r3Before.Y, r3Mid.Y)
				}
				h.Advance(600 * time.Millisecond)
			}
			if got := cardBoundsByTitle(t, h, "Third").Y; math.Abs(float64(got-r2.Y)) > 0.5 {
				t.Fatalf("reduced=%v: non-pointer dismiss did not collapse to %.1f, got %.1f", reduced, r2.Y, got)
			}
		}
	})
}

func TestCollapsibleStackPointerCloseDefersReflowAndProtectsHitArea(t *testing.T) {
	for _, placement := range []notification.Placement{notification.TopEnd, notification.BottomEnd} {
		name := "top-end"
		if placement == notification.BottomEnd {
			name = "bottom-end"
		}
		t.Run(name, func(t *testing.T) {
			var state notification.State
			closes := 0
			h := testkit.New(t, func() {
				notification.Viewport(&state, notification.ViewportOptions{
					Stack:     notification.StackCollapsible,
					Placement: placement,
				})
			}, testkit.WithSize(720, 520))
			h.SetLocale("en")

			state.Show(notification.Notice{ID: "n1", Title: "Oldest", Duration: -1, OnClose: func() { closes++ }})
			state.Show(notification.Notice{ID: "n2", Title: "Middle", Duration: -1, OnClose: func() { closes++ }})
			state.Show(notification.Notice{ID: "n3", Title: "Newest", Duration: -1, OnClose: func() { closes++ }})
			h.Frame()

			away := ui.Point{X: 12, Y: 490}
			if placement == notification.BottomEnd {
				away = ui.Point{X: 12, Y: 20}
			}
			h.MoveTo(away)
			h.Advance(500 * time.Millisecond)

			// Hover front card to expand all three cards.
			front := cardBoundsByTitle(t, h, "Newest")
			h.MoveTo(front.Center())
			h.Advance(500 * time.Millisecond)

			rOldBefore := cardBoundsByTitle(t, h, "Oldest")
			rNewBefore := cardBoundsByTitle(t, h, "Newest")
			closeRects := closeButtonsSortedByY(h)
			if len(closeRects) != 3 {
				t.Fatalf("expected 3 visible close buttons when expanded, got %d", len(closeRects))
			}
			midClose := closeRects[1].Center()

			h.MoveTo(midClose)
			h.Frame()
			h.ClickAt(midClose)
			h.Advance(300 * time.Millisecond)

			if h.HasText("Middle") || closes != 1 {
				t.Fatalf("middle collapsible card did not close: closes=%d", closes)
			}
			rOldHeld := cardBoundsByTitle(t, h, "Oldest")
			rNewHeld := cardBoundsByTitle(t, h, "Newest")
			if math.Abs(float64(rOldHeld.Y-rOldBefore.Y)) > 0.5 || math.Abs(float64(rNewHeld.Y-rNewBefore.Y)) > 0.5 {
				t.Fatalf("collapsible siblings shifted while pointer remained in stack: old %.1f->%.1f, new %.1f->%.1f",
					rOldBefore.Y, rOldHeld.Y, rNewBefore.Y, rNewHeld.Y)
			}

			// Repeat click at same point must not dismiss another card.
			h.ClickAt(midClose)
			h.Frame()
			if closes != 1 || !h.HasText("Oldest") || !h.HasText("Newest") {
				t.Fatalf("repeat click in collapsible stack dismissed another card: closes=%d", closes)
			}

			// Moving away collapses and refolds the remaining two cards cleanly.
			h.MoveTo(away)
			h.Advance(600 * time.Millisecond)
			if len(closeButtonsSortedByY(h)) != 1 {
				t.Fatalf("remaining collapsible stack did not refold after pointer leave: buttons=%d", len(closeButtonsSortedByY(h)))
			}
			if h.Animating() || h.FrameRequested() {
				t.Fatalf("collapsible stack did not settle after refold: anim=%v frame=%v", h.Animating(), h.FrameRequested())
			}
		})
	}
}

func TestCollapsibleStackTwoToOnePointerCloseDefersReflow(t *testing.T) {
	for _, placement := range []notification.Placement{notification.TopEnd, notification.BottomEnd} {
		name := "top-end"
		if placement == notification.BottomEnd {
			name = "bottom-end"
		}
		t.Run(name, func(t *testing.T) {
			var state notification.State
			closes := 0
			h := testkit.New(t, func() {
				notification.Viewport(&state, notification.ViewportOptions{
					Stack:     notification.StackCollapsible,
					Placement: placement,
				})
			}, testkit.WithSize(720, 520))
			h.SetLocale("en")

			state.Show(notification.Notice{ID: "old", Title: "Older", Duration: -1, OnClose: func() { closes++ }})
			state.Show(notification.Notice{ID: "new", Title: "Newer", Duration: -1, OnClose: func() { closes++ }})
			h.Frame()

			away := ui.Point{X: 12, Y: 490}
			if placement == notification.BottomEnd {
				away = ui.Point{X: 12, Y: 20}
			}
			h.MoveTo(away)
			h.Advance(500 * time.Millisecond)

			front := cardBoundsByTitle(t, h, "Newer")
			h.MoveTo(front.Center())
			h.Advance(500 * time.Millisecond)

			oldBefore := cardBoundsByTitle(t, h, "Older")
			newBefore := cardBoundsByTitle(t, h, "Newer")
			btns := closeButtonsSortedByY(h)
			if len(btns) != 2 {
				t.Fatalf("expected 2 close buttons when expanded, got %d", len(btns))
			}
			frontClose := btns[0].Center()
			if placement == notification.BottomEnd {
				frontClose = btns[1].Center()
			}

			h.MoveTo(frontClose)
			h.Frame()
			h.ClickAt(frontClose)
			h.Advance(300 * time.Millisecond)
			if h.HasText("Newer") || closes != 1 {
				t.Fatalf("front card did not close: closes=%d", closes)
			}
			oldHeld := cardBoundsByTitle(t, h, "Older")
			if math.Abs(float64(oldHeld.Y-oldBefore.Y)) > 0.5 {
				t.Fatalf("remaining card shifted while pointer stayed over vacated slot: %.1f -> %.1f", oldBefore.Y, oldHeld.Y)
			}

			// Repeat click at the same point must not dismiss the remaining card.
			h.ClickAt(frontClose)
			h.Frame()
			if closes != 1 || !h.HasText("Older") {
				t.Fatalf("repeat click dismissed remaining card: closes=%d", closes)
			}

			// Leaving the stack glides the single remaining card smoothly to the anchor edge.
			h.MoveTo(away)
			h.Frame()
			h.Advance(60 * time.Millisecond)
			oldMid := cardBoundsByTitle(t, h, "Older")
			if placement == notification.TopEnd {
				if !(oldMid.Y < oldHeld.Y-1 && oldMid.Y > newBefore.Y+1) {
					t.Fatalf("expected animated top-end collapse between %.1f and %.1f, got %.1f", newBefore.Y, oldHeld.Y, oldMid.Y)
				}
			} else {
				wantY := newBefore.Y + newBefore.H - oldBefore.H
				if !(oldMid.Y > oldHeld.Y+1 && oldMid.Y < wantY-1) {
					t.Fatalf("expected animated bottom-end collapse between %.1f and %.1f, got %.1f", oldHeld.Y, wantY, oldMid.Y)
				}
			}
			h.Advance(500 * time.Millisecond)
			oldFinal := cardBoundsByTitle(t, h, "Older")
			wantY := newBefore.Y
			if placement == notification.BottomEnd {
				wantY = newBefore.Y + newBefore.H - oldBefore.H
			}
			if math.Abs(float64(oldFinal.Y-wantY)) > 0.5 || h.Animating() || h.FrameRequested() {
				t.Fatalf("lone remaining card did not settle at anchor %.1f: got %.1f anim=%v frame=%v", wantY, oldFinal.Y, h.Animating(), h.FrameRequested())
			}
		})
	}
}

func TestExpandedStackNoPauseOnHoverExpiresWhileVacatedSlotHoldsHover(t *testing.T) {
	var state notification.State
	closes := 0
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{
			Stack:     notification.StackExpanded,
			Placement: notification.TopEnd,
		})
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	state.Show(notification.Notice{ID: "p", Title: "Paused on hover", Duration: time.Second, OnClose: func() { closes++ }})
	state.Show(notification.Notice{ID: "m", Title: "Dismissed middle", Duration: -1, OnClose: func() { closes++ }})
	state.Show(notification.Notice{ID: "r", Title: "No pause", Duration: time.Second, NoPauseOnHover: true, OnClose: func() { closes++ }})
	h.Frame()

	btns := closeButtonsSortedByY(h)
	if len(btns) != 3 {
		t.Fatalf("expected 3 close buttons, got %d", len(btns))
	}
	midClose := btns[1].Center()
	h.MoveTo(midClose)
	h.Frame()
	h.ClickAt(midClose)
	h.Frame()

	// While pointer stays in the vacated slot, NoPauseOnHover expires while Paused stays open.
	h.Advance(1500 * time.Millisecond)
	if h.HasText("No pause") || !h.HasText("Paused on hover") || closes != 2 {
		t.Fatalf("hover pause policy failed in vacated slot: texts=%v closes=%d", h.Texts(), closes)
	}
	// Leaving resumes the remaining paused notice.
	h.MoveTo(ui.Point{X: 12, Y: 490})
	h.Advance(1500 * time.Millisecond)
	if h.HasText("Paused on hover") || closes != 3 || h.Timers() != 0 {
		t.Fatalf("paused notice did not expire after pointer left: texts=%v closes=%d timers=%d", h.Texts(), closes, h.Timers())
	}
}

func TestNativeToastPointerCloseHoldsSlotFromFirstFrameAndDuringExit(t *testing.T) {
	for _, stack := range []notification.StackMode{notification.StackExpanded, notification.StackCollapsible} {
		for _, placement := range []notification.Placement{notification.TopEnd, notification.BottomEnd} {
			for _, reduced := range []bool{false, true} {
				name := "expanded"
				if stack == notification.StackCollapsible {
					name = "collapsible"
				}
				if placement == notification.TopEnd {
					name += "/top-end"
				} else {
					name += "/bottom-end"
				}
				if reduced {
					name += "/reduced"
				} else {
					name += "/motion"
				}
				t.Run(name, func(t *testing.T) {
					var state notification.State
					var ctx *ui.Context
					closes := 0
					actions := 0
					h := testkit.New(t, func() {
						ctx = ui.Current()
						notification.Viewport(&state, notification.ViewportOptions{
							Stack:     stack,
							Placement: placement,
						})
					}, testkit.WithSize(720, 520), testkit.WithReduceMotion(reduced))
					h.SetLocale("en")

					for _, item := range []struct{ id, title, action string }{
						{"n1", "Native first", ""},
						{"n2", "Native middle", "Run"},
						{"n3", "Native third", ""},
					} {
						ctx.AddToast(ui.Toast{
							ID:       item.id,
							Title:    item.title,
							Action:   item.action,
							Timeout:  -1,
							OnAction: func() { actions++ },
							OnClose:  func() { closes++ },
						})
					}
					h.Frame()
					away := ui.Point{X: 12, Y: 490}
					if placement == notification.BottomEnd {
						away = ui.Point{X: 12, Y: 20}
					}
					h.MoveTo(away)
					h.Advance(500 * time.Millisecond)

					if stack == notification.StackCollapsible {
						front := cardBoundsByTitle(t, h, "Native third")
						h.MoveTo(front.Center())
						h.Advance(500 * time.Millisecond)
					}

					r1Before := cardBoundsByTitle(t, h, "Native first")
					r3Before := cardBoundsByTitle(t, h, "Native third")
					btns := closeButtonsSortedByY(h)
					if len(btns) != 3 {
						t.Fatalf("expected 3 close buttons, got %d", len(btns))
					}
					midClose := btns[1].Center()

					h.MoveTo(midClose)
					h.Frame()
					h.ClickAt(midClose)

					// Check on the close frame itself, mid-exit animation, and after exit settles.
					for _, step := range []struct {
						label string
						dt    time.Duration
					}{
						{"frame0", 0},
						{"mid-exit-40ms", 40 * time.Millisecond},
						{"mid-exit-90ms", 50 * time.Millisecond},
						{"post-exit-260ms", 170 * time.Millisecond},
					} {
						if step.dt > 0 {
							h.Advance(step.dt)
						}
						if h.HasText("Native middle") || closes != 1 {
							t.Fatalf("%s: middle native toast did not close: closes=%d", step.label, closes)
						}
						r1Now := cardBoundsByTitle(t, h, "Native first")
						r3Now := cardBoundsByTitle(t, h, "Native third")
						if math.Abs(float64(r1Now.Y-r1Before.Y)) > 0.5 || math.Abs(float64(r3Now.Y-r3Before.Y)) > 0.5 {
							t.Fatalf("%s: sibling moved during native toast exit while hovered: n1 %.1f->%.1f, n3 %.1f->%.1f",
								step.label, r1Before.Y, r1Now.Y, r3Before.Y, r3Now.Y)
						}
						// Repeat click at the exact closed button coordinates must never hit another card.
						h.ClickAt(midClose)
						h.Frame()
						if closes != 1 || !h.HasText("Native first") || !h.HasText("Native third") {
							t.Fatalf("%s: repeat click at same point dismissed sibling: closes=%d", step.label, closes)
						}
					}

					// Leaving the stack collapses (and refolds for collapsible) cleanly.
					h.MoveTo(away)
					if reduced {
						h.Frame()
						h.Frame()
						if h.Animating() {
							t.Fatal("reduced motion native toast reflow animated after leave")
						}
					} else {
						h.Advance(600 * time.Millisecond)
					}
					if stack == notification.StackExpanded {
						r1Final := cardBoundsByTitle(t, h, "Native first")
						r3Final := cardBoundsByTitle(t, h, "Native third")
						if placement == notification.TopEnd {
							want := r1Before.Y + r1Before.H + 12
							if math.Abs(float64(r3Final.Y-want)) > 0.5 {
								t.Fatalf("top-end native collapse mismatch: got %.1f want %.1f", r3Final.Y, want)
							}
						} else {
							want := r3Before.Y - 12 - r1Before.H
							if math.Abs(float64(r1Final.Y-want)) > 0.5 {
								t.Fatalf("bottom-end native collapse mismatch: got %.1f want %.1f", r1Final.Y, want)
							}
						}
					} else if len(closeButtonsSortedByY(h)) != 1 {
						t.Fatalf("collapsible native stack did not refold after leave: buttons=%d", len(closeButtonsSortedByY(h)))
					}
					if actions != 0 || h.Animating() || h.FrameRequested() {
						t.Fatalf("native toast stack did not settle: actions=%d anim=%v frame=%v", actions, h.Animating(), h.FrameRequested())
					}
				})
			}
		}
	}
}

func TestNativeToastActionAndEscapeSyncReflowWithoutCleanupJump(t *testing.T) {
	t.Run("pointer_action_holds_from_frame0", func(t *testing.T) {
		var state notification.State
		var ctx *ui.Context
		actions, closes := 0, 0
		h := testkit.New(t, func() {
			ctx = ui.Current()
			notification.Viewport(&state, notification.ViewportOptions{
				Stack:     notification.StackExpanded,
				Placement: notification.TopEnd,
			})
		}, testkit.WithSize(720, 520))
		h.SetLocale("en")

		ctx.AddToast(ui.Toast{ID: "a", Title: "Alpha", Timeout: -1, OnClose: func() { closes++ }})
		ctx.AddToast(ui.Toast{ID: "b", Title: "Beta", Action: "Undo", Timeout: -1, OnAction: func() { actions++ }, OnClose: func() { closes++ }})
		ctx.AddToast(ui.Toast{ID: "c", Title: "Gamma", Action: "Open", Timeout: -1, OnAction: func() { actions += 10 }, OnClose: func() { closes++ }})
		h.Frame()
		h.MoveTo(ui.Point{X: 12, Y: 490})
		h.Advance(400 * time.Millisecond)

		rGammaBefore := cardBoundsByTitle(t, h, "Gamma")
		undoBtn, ok := h.AccessByRole(ui.RoleButton, "Undo")
		if !ok {
			t.Fatal("missing Undo action button")
		}
		pt := undoBtn.Bounds.Center()
		h.MoveTo(pt)
		h.Frame()
		h.ClickAt(pt)

		// Frame 0 and during exit: Gamma stays put; clicking same point again must not trigger Gamma's action.
		for _, dt := range []time.Duration{0, 45 * time.Millisecond, 120 * time.Millisecond, 200 * time.Millisecond} {
			if dt > 0 {
				h.Advance(dt)
			}
			rGammaNow := cardBoundsByTitle(t, h, "Gamma")
			if math.Abs(float64(rGammaNow.Y-rGammaBefore.Y)) > 0.5 {
				t.Fatalf("after %v: Gamma moved during native Action close while hovered: %.1f -> %.1f", dt, rGammaBefore.Y, rGammaNow.Y)
			}
			h.ClickAt(pt)
			h.Frame()
			if actions != 1 || closes != 1 || !h.HasText("Gamma") {
				t.Fatalf("after %v: repeat click at Action point hit sibling: actions=%d closes=%d", dt, actions, closes)
			}
		}
	})

	t.Run("keyboard_escape_collapses_once_without_late_cleanup_bounce", func(t *testing.T) {
		var state notification.State
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			notification.Viewport(&state, notification.ViewportOptions{
				Stack:     notification.StackExpanded,
				Placement: notification.TopEnd,
			})
		}, testkit.WithSize(720, 520))
		h.SetLocale("en")

		ctx.AddToast(ui.Toast{ID: "a", Title: "Alpha", Timeout: -1})
		ctx.AddToast(ui.Toast{ID: "b", Title: "Beta", Timeout: -1})
		ctx.AddToast(ui.Toast{ID: "c", Title: "Gamma", Timeout: -1})
		h.Frame()
		h.MoveTo(ui.Point{X: 12, Y: 490})
		h.Advance(400 * time.Millisecond)

		rBeta := cardBoundsByTitle(t, h, "Beta")
		rGammaBefore := cardBoundsByTitle(t, h, "Gamma")

		// Tab to Beta's close button and press Escape while pointer hovers Alpha.
		h.MoveTo(cardBoundsByTitle(t, h, "Alpha").Center())
		h.Frame()
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEscape)

		if h.HasText("Beta") {
			t.Fatal("Escape did not dismiss focused native toast")
		}
		// Gamma must glide monotonically upward from rGammaBefore.Y to rBeta.Y with no backwards jump at exit cleanup (~150ms).
		prevY := rGammaBefore.Y
		for step := 1; step <= 25; step++ {
			h.Advance(16 * time.Millisecond)
			curY := cardBoundsByTitle(t, h, "Gamma").Y
			if curY > prevY+0.5 {
				t.Fatalf("step %d (%dms): Gamma jumped backwards during/after Escape exit cleanup: prevY=%.1f curY=%.1f",
					step, step*16, prevY, curY)
			}
			prevY = curY
		}
		if math.Abs(float64(prevY-rBeta.Y)) > 0.5 || h.Animating() || h.FrameRequested() {
			t.Fatalf("Gamma did not settle at %.1f after Escape: got %.1f anim=%v frame=%v", rBeta.Y, prevY, h.Animating(), h.FrameRequested())
		}
	})

	t.Run("keyboard_enter_close_collapses_once_without_late_cleanup_bounce", func(t *testing.T) {
		var state notification.State
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			notification.Viewport(&state, notification.ViewportOptions{
				Stack:     notification.StackExpanded,
				Placement: notification.TopEnd,
			})
		}, testkit.WithSize(720, 520))
		h.SetLocale("en")

		ctx.AddToast(ui.Toast{ID: "a", Title: "Alpha", Timeout: -1})
		ctx.AddToast(ui.Toast{ID: "b", Title: "Beta", Timeout: -1})
		ctx.AddToast(ui.Toast{ID: "c", Title: "Gamma", Timeout: -1})
		h.Frame()
		h.MoveTo(ui.Point{X: 12, Y: 490})
		h.Advance(400 * time.Millisecond)

		rBeta := cardBoundsByTitle(t, h, "Beta")
		rGammaBefore := cardBoundsByTitle(t, h, "Gamma")

		// Hover Alpha, Tab to Beta's close button, and activate via Enter.
		h.MoveTo(cardBoundsByTitle(t, h, "Alpha").Center())
		h.Frame()
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyTab)
		h.Key(0, ui.KeyEnter)

		if h.HasText("Beta") {
			t.Fatal("Enter did not dismiss focused native toast")
		}
		prevY := rGammaBefore.Y
		for step := 1; step <= 25; step++ {
			h.Advance(16 * time.Millisecond)
			curY := cardBoundsByTitle(t, h, "Gamma").Y
			if curY > prevY+0.5 {
				t.Fatalf("step %d (%dms): Gamma jumped backwards during/after Enter exit cleanup: prevY=%.1f curY=%.1f",
					step, step*16, prevY, curY)
			}
			prevY = curY
		}
		if math.Abs(float64(prevY-rBeta.Y)) > 0.5 || h.Animating() || h.FrameRequested() {
			t.Fatalf("Gamma did not settle at %.1f after Enter: got %.1f anim=%v frame=%v", rBeta.Y, prevY, h.Animating(), h.FrameRequested())
		}
	})
}

func TestNativeToastSameIDUpdateWhileHoveredCreatesNoPhantomGap(t *testing.T) {
	for _, stack := range []notification.StackMode{notification.StackExpanded, notification.StackCollapsible} {
		for _, placement := range []notification.Placement{notification.TopEnd, notification.BottomEnd} {
			for _, reduced := range []bool{false, true} {
				name := "expanded"
				if stack == notification.StackCollapsible {
					name = "collapsible"
				}
				if placement == notification.TopEnd {
					name += "/top-end"
				} else {
					name += "/bottom-end"
				}
				if reduced {
					name += "/reduced"
				} else {
					name += "/motion"
				}
				t.Run(name, func(t *testing.T) {
					var state notification.State
					var ctx *ui.Context
					h := testkit.New(t, func() {
						ctx = ui.Current()
						notification.Viewport(&state, notification.ViewportOptions{
							Stack:     stack,
							Placement: placement,
						})
					}, testkit.WithSize(720, 520), testkit.WithReduceMotion(reduced))
					h.SetLocale("en")

					ctx.AddToast(ui.Toast{ID: "n1", Title: "First card", Timeout: -1})
					ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v1", Timeout: -1})
					ctx.AddToast(ui.Toast{ID: "n3", Title: "Third card", Timeout: -1})
					h.Frame()
					away := ui.Point{X: 12, Y: 490}
					if placement == notification.BottomEnd {
						away = ui.Point{X: 12, Y: 20}
					}
					h.MoveTo(away)
					h.Advance(500 * time.Millisecond)

					if stack == notification.StackCollapsible {
						h.MoveTo(cardBoundsByTitle(t, h, "Third card").Center())
						h.Advance(500 * time.Millisecond)
					}

					rMidBefore := cardBoundsByTitle(t, h, "Middle v1")
					r1Before := cardBoundsByTitle(t, h, "First card")
					r3Before := cardBoundsByTitle(t, h, "Third card")

					// Hover the middle card, then replace its content using the same ID.
					h.MoveTo(rMidBefore.Center())
					h.Frame()
					ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v2", Timeout: -1})
					h.Frame()

					// Check immediately, during exit of old row, and after exit settles:
					// siblings must never shift and no phantom empty slot may appear.
					for _, dt := range []time.Duration{0, 50 * time.Millisecond, 150 * time.Millisecond, 250 * time.Millisecond} {
						if dt > 0 {
							h.Advance(dt)
						}
						r1Now := cardBoundsByTitle(t, h, "First card")
						rMidNow := cardBoundsByTitle(t, h, "Middle v2")
						r3Now := cardBoundsByTitle(t, h, "Third card")
						if math.Abs(float64(r1Now.Y-r1Before.Y)) > 0.5 || math.Abs(float64(r3Now.Y-r3Before.Y)) > 0.5 {
							t.Fatalf("after %v: same-ID update shifted sibling while hovered: n1 %.1f->%.1f, mid %.1f->%.1f, n3 %.1f->%.1f",
								dt, r1Before.Y, r1Now.Y, rMidBefore.Y, rMidNow.Y, r3Before.Y, r3Now.Y)
						}
						if reduced && math.Abs(float64(rMidNow.Y-rMidBefore.Y)) > 0.5 {
							t.Fatalf("after %v: reduced same-ID update shifted replaced card: mid %.1f->%.1f",
								dt, rMidBefore.Y, rMidNow.Y)
						}
					}
					if !reduced {
						h.Advance(200 * time.Millisecond)
						rMidSettled := cardBoundsByTitle(t, h, "Middle v2")
						if math.Abs(float64(rMidSettled.Y-rMidBefore.Y)) > 0.5 {
							t.Fatalf("same-ID update settled with phantom gap: mid %.1f->%.1f", rMidBefore.Y, rMidSettled.Y)
						}
					}
					// Leaving the stack must not reveal any hidden hold space.
					h.MoveTo(away)
					if reduced {
						h.Frame()
						h.Frame()
					} else {
						h.Advance(500 * time.Millisecond)
					}
					if stack == notification.StackExpanded {
						r1After := cardBoundsByTitle(t, h, "First card")
						rMidAfter := cardBoundsByTitle(t, h, "Middle v2")
						r3After := cardBoundsByTitle(t, h, "Third card")
						if math.Abs(float64(r1After.Y-r1Before.Y)) > 0.5 ||
							math.Abs(float64(rMidAfter.Y-rMidBefore.Y)) > 0.5 ||
							math.Abs(float64(r3After.Y-r3Before.Y)) > 0.5 {
							t.Fatalf("leave after same-ID update shifted cards: n1 %.1f->%.1f, mid %.1f->%.1f, n3 %.1f->%.1f",
								r1Before.Y, r1After.Y, rMidBefore.Y, rMidAfter.Y, r3Before.Y, r3After.Y)
						}
					}
				})
			}
		}
	}

	for _, reduced := range []bool{false, true} {
		mode := "motion"
		if reduced {
			mode = "reduced"
		}
		t.Run("preserves_prior_held_space_without_doubling/"+mode, func(t *testing.T) {
			var state notification.State
			var ctx *ui.Context
			h := testkit.New(t, func() {
				ctx = ui.Current()
				notification.Viewport(&state, notification.ViewportOptions{
					Stack:     notification.StackExpanded,
					Placement: notification.TopEnd,
				})
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(reduced))
			h.SetLocale("en")

			ctx.AddToast(ui.Toast{ID: "n1", Title: "First card", Timeout: -1})
			ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v1", Timeout: -1})
			ctx.AddToast(ui.Toast{ID: "n3", Title: "Third card", Timeout: -1})
			h.Frame()
			away := ui.Point{X: 12, Y: 490}
			h.MoveTo(away)
			if !reduced {
				h.Advance(500 * time.Millisecond)
			} else {
				h.Frame()
			}

			r1Before := cardBoundsByTitle(t, h, "First card")
			rMidBefore := cardBoundsByTitle(t, h, "Middle v1")
			r3Before := cardBoundsByTitle(t, h, "Third card")
			btns := closeButtonsSortedByY(h)
			if len(btns) != 3 {
				t.Fatalf("expected 3 close buttons, got %d", len(btns))
			}
			// Close top card while hovered so n2 holds n1's slot.
			topClose := btns[0].Center()
			h.MoveTo(topClose)
			h.Frame()
			h.ClickAt(topClose)
			h.Frame()

			// Hover n2 and replace its content with the same ID: n2 must keep n1's held slot without doubling it.
			h.MoveTo(rMidBefore.Center())
			h.Frame()
			ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v2", Timeout: -1})
			h.Frame()

			for _, dt := range []time.Duration{0, 50 * time.Millisecond, 150 * time.Millisecond, 300 * time.Millisecond} {
				if dt > 0 {
					h.Advance(dt)
				}
				r3Held := cardBoundsByTitle(t, h, "Third card")
				if math.Abs(float64(r3Held.Y-r3Before.Y)) > 0.5 {
					t.Fatalf("after %v: same-ID update broke held space for sibling n3: %.1f->%.1f", dt, r3Before.Y, r3Held.Y)
				}
				if reduced || dt >= 250*time.Millisecond {
					rMidHeld := cardBoundsByTitle(t, h, "Middle v2")
					if math.Abs(float64(rMidHeld.Y-rMidBefore.Y)) > 0.5 {
						t.Fatalf("after %v: same-ID update lost or doubled held space: mid %.1f->%.1f", dt, rMidBefore.Y, rMidHeld.Y)
					}
				}
			}

			// Leaving collapses n2 up to n1's former anchor Y.
			h.MoveTo(away)
			if reduced {
				h.Frame()
				h.Frame()
			} else {
				h.Advance(600 * time.Millisecond)
			}
			rMidCollapsed := cardBoundsByTitle(t, h, "Middle v2")
			if math.Abs(float64(rMidCollapsed.Y-r1Before.Y)) > 0.5 || h.Animating() || h.FrameRequested() {
				t.Fatalf("replaced card did not collapse to top anchor %.1f: got %.1f anim=%v frame=%v",
					r1Before.Y, rMidCollapsed.Y, h.Animating(), h.FrameRequested())
			}
		})
	}

	t.Run("preserves_prior_held_space_across_quiet_removal_and_remount", func(t *testing.T) {
		var state notification.State
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			notification.Viewport(&state, notification.ViewportOptions{
				Stack:     notification.StackExpanded,
				Placement: notification.TopEnd,
			})
		}, testkit.WithSize(720, 520), testkit.WithReduceMotion(false))
		h.SetLocale("en")

		ctx.AddToast(ui.Toast{ID: "n1", Title: "First card", Timeout: -1})
		ctx.AddToast(ui.Toast{ID: "n2", Title: "Second v1", Timeout: -1})
		h.Frame()
		away := ui.Point{X: 12, Y: 490}
		h.MoveTo(away)
		h.Advance(500 * time.Millisecond)

		r1Before := cardBoundsByTitle(t, h, "First card")
		r2Before := cardBoundsByTitle(t, h, "Second v1")
		btns := closeButtonsSortedByY(h)
		if len(btns) != 2 {
			t.Fatalf("expected 2 close buttons, got %d", len(btns))
		}
		// Close n1 while hovered so n2 holds n1's vacated slot.
		topClose := btns[0].Center()
		h.MoveTo(topClose)
		h.Frame()
		h.ClickAt(topClose)
		h.Frame()

		// Update n2, then close and re-add the same ID before the new row lays out so
		// cleanupCard runs removeCardQuietly (with cardHasExit=true) ahead of registerCard.
		h.MoveTo(r2Before.Center())
		h.Frame()
		ctx.AddToast(ui.Toast{ID: "n2", Title: "Second v2", Timeout: -1})
		ctx.CloseToast("n2")
		ctx.AddToast(ui.Toast{ID: "n2", Title: "Second v3", Timeout: -1})
		h.Frame()
		h.Advance(300 * time.Millisecond)

		r2Held := cardBoundsByTitle(t, h, "Second v3")
		if math.Abs(float64(r2Held.Y-r2Before.Y)) > 0.5 {
			t.Fatalf("quiet removal before same-ID remount lost held space: want %.1f got %.1f", r2Before.Y, r2Held.Y)
		}

		// Leaving collapses n2 smoothly to n1's former top anchor.
		h.MoveTo(away)
		h.Advance(600 * time.Millisecond)
		r2Collapsed := cardBoundsByTitle(t, h, "Second v3")
		if math.Abs(float64(r2Collapsed.Y-r1Before.Y)) > 0.5 || h.Animating() || h.FrameRequested() {
			t.Fatalf("remounted card did not collapse cleanly to %.1f: got %.1f anim=%v frame=%v",
				r1Before.Y, r2Collapsed.Y, h.Animating(), h.FrameRequested())
		}
	})

	t.Run("same_batch_close_and_readd_same_id_cancels_hold", func(t *testing.T) {
		var state notification.State
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			notification.Viewport(&state, notification.ViewportOptions{
				Stack:     notification.StackExpanded,
				Placement: notification.TopEnd,
			})
		}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		ctx.AddToast(ui.Toast{ID: "n1", Title: "First card", Timeout: -1})
		ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v1", Timeout: -1})
		ctx.AddToast(ui.Toast{ID: "n3", Title: "Third card", Timeout: -1})
		h.Frame()

		r1Before := cardBoundsByTitle(t, h, "First card")
		rMidBefore := cardBoundsByTitle(t, h, "Middle v1")
		h.MoveTo(rMidBefore.Center())
		h.Frame()

		ctx.CloseToast("n2")
		ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v2", Timeout: -1})
		h.Frame()

		r1Now := cardBoundsByTitle(t, h, "First card")
		r3Now := cardBoundsByTitle(t, h, "Third card")
		rMidNow := cardBoundsByTitle(t, h, "Middle v2")
		wantN3Y := r1Now.Y + r1Now.H + 12
		wantMidY := r3Now.Y + r3Now.H + 12
		if math.Abs(float64(r1Now.Y-r1Before.Y)) > 0.5 ||
			math.Abs(float64(r3Now.Y-wantN3Y)) > 0.5 ||
			math.Abs(float64(rMidNow.Y-wantMidY)) > 0.5 {
			t.Fatalf("same-batch CloseToast+AddToast left phantom gap: n1=%.1f n3=%.1f(want %.1f) n2=%.1f(want %.1f)",
				r1Now.Y, r3Now.Y, wantN3Y, rMidNow.Y, wantMidY)
		}
	})
}

func TestNotificationReflowUnmountMidAnimationSettlesCleanly(t *testing.T) {
	for _, phase := range []string{"while-held", "mid-collapse"} {
		t.Run(phase, func(t *testing.T) {
			var state notification.State
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					notification.Viewport(&state, notification.ViewportOptions{
						Stack:     notification.StackExpanded,
						Placement: notification.TopEnd,
					})
				})
			}, testkit.WithSize(720, 520))
			h.SetLocale("en")

			state.Show(notification.Notice{ID: "n1", Title: "First", Duration: -1})
			state.Show(notification.Notice{ID: "n2", Title: "Second", Duration: -1})
			state.Show(notification.Notice{ID: "n3", Title: "Third", Duration: -1})
			h.Frame()
			h.MoveTo(ui.Point{X: 12, Y: 490})
			h.Advance(400 * time.Millisecond)

			btns := closeButtonsSortedByY(h)
			if len(btns) != 3 {
				t.Fatalf("expected 3 close buttons, got %d", len(btns))
			}
			midClose := btns[1].Center()
			h.MoveTo(midClose)
			h.Frame()
			h.ClickAt(midClose)
			if phase == "while-held" {
				// Unmount right in the middle of the exit animation while the vacated slot is held.
				h.Advance(40 * time.Millisecond)
			} else {
				// Let exit finish, leave stack so reflow animation starts, then unmount mid-glide.
				h.Advance(250 * time.Millisecond)
				h.MoveTo(ui.Point{X: 12, Y: 490})
				h.Frame()
				h.Advance(48 * time.Millisecond)
				if !h.Animating() {
					t.Fatal("expected active reflow animation before unmount")
				}
			}

			mounted.Set(false)
			h.Frame()
			h.Advance(400 * time.Millisecond)
			if h.Animating() || h.FrameRequested() || h.Timers() != 0 {
				t.Fatalf("unmount mid-%s left activity: anim=%v frame=%v timers=%d", phase, h.Animating(), h.FrameRequested(), h.Timers())
			}
			h.AssertZeroIdleRepaints(12)

			// Remounting shows the two surviving cards cleanly packed with no leftover gap.
			mounted.Set(true)
			h.Frame()
			h.Advance(400 * time.Millisecond)
			r1 := cardBoundsByTitle(t, h, "First")
			r3 := cardBoundsByTitle(t, h, "Third")
			wantY := r1.Y + r1.H + 12
			if math.Abs(float64(r3.Y-wantY)) > 0.5 || h.Animating() || h.FrameRequested() {
				t.Fatalf("remount after %s left stale gap or animation: n1=%+v n3=%+v anim=%v frame=%v", phase, r1, r3, h.Animating(), h.FrameRequested())
			}
		})
	}
}

func TestExpandedStackRehoverMidCollapseFreezesPositionAndProtectsHitArea(t *testing.T) {
	for _, tc := range []struct {
		name      string
		reduced   bool
		rehoverOn string
	}{
		{name: "motion/rehover_card", reduced: false, rehoverOn: "card"},
		{name: "motion/rehover_gap", reduced: false, rehoverOn: "gap"},
		{name: "reduced", reduced: true, rehoverOn: "card"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state notification.State
			closes := 0
			h := testkit.New(t, func() {
				notification.Viewport(&state, notification.ViewportOptions{
					Stack:     notification.StackExpanded,
					Placement: notification.TopEnd,
				})
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(tc.reduced))
			h.SetLocale("en")

			state.Show(notification.Notice{ID: "n1", Title: "Notes exported", Description: "workspace-notes.pdf", Duration: -1, OnClose: func() { closes++ }})
			state.Show(notification.Notice{
				ID:          "n2",
				Title:       "Report ready",
				Description: "All generated summaries, audit tables, and exported artifacts are ready in your project folder.",
				Action:      "Open folder",
				Duration:    -1,
				OnClose:     func() { closes++ },
			})
			state.Show(notification.Notice{ID: "n3", Title: "Workspace synced", Duration: -1, OnClose: func() { closes++ }})
			h.Frame()
			away := ui.Point{X: 12, Y: 490}
			h.MoveTo(away)
			if !tc.reduced {
				h.Advance(500 * time.Millisecond)
			} else {
				h.Frame()
			}

			r1Before := cardBoundsByTitle(t, h, "Notes exported")
			r2Before := cardBoundsByTitle(t, h, "Report ready")
			r3Before := cardBoundsByTitle(t, h, "Workspace synced")
			btns := closeButtonsSortedByY(h)
			if len(btns) != 3 {
				t.Fatalf("expected 3 close buttons, got %d", len(btns))
			}
			midClose := btns[1].Center()

			// Close middle card with pointer; bottom card holds its slot while hovered.
			h.MoveTo(midClose)
			h.Frame()
			h.ClickAt(midClose)
			if tc.reduced {
				h.Frame()
			} else {
				h.Advance(250 * time.Millisecond)
			}
			if h.HasText("Report ready") || closes != 1 {
				t.Fatalf("middle card did not close: closes=%d", closes)
			}

			// Leave the stack to start collapsing, then re-hover after ~48ms (MoveTo runs 16ms frame + 32ms).
			h.MoveTo(away)
			h.Advance(32 * time.Millisecond)

			r3AtRehover := cardBoundsByTitle(t, h, "Workspace synced")
			if tc.reduced {
				wantSettled := r1Before.Y + r1Before.H + 12
				if math.Abs(float64(r3AtRehover.Y-wantSettled)) > 0.5 || h.Animating() {
					t.Fatalf("reduced motion did not snap immediately on leave: got %.1f want %.1f anim=%v",
						r3AtRehover.Y, wantSettled, h.Animating())
				}
				h.MoveTo(r1Before.Center())
				h.Frame()
				h.Advance(250 * time.Millisecond)
				r3After := cardBoundsByTitle(t, h, "Workspace synced")
				if math.Abs(float64(r3After.Y-wantSettled)) > 0.5 || h.Animating() || h.FrameRequested() {
					t.Fatalf("reduced motion moved or animated on re-hover: got %.1f want %.1f anim=%v frame=%v",
						r3After.Y, wantSettled, h.Animating(), h.FrameRequested())
				}
				return
			}

			if !(r3AtRehover.Y > r2Before.Y+1 && r3AtRehover.Y < r3Before.Y-1) {
				t.Fatalf("expected active mid-collapse position between %.1f and %.1f at 48ms, got %.1f",
					r2Before.Y, r3Before.Y, r3AtRehover.Y)
			}

			target := r1Before.Center()
			if tc.rehoverOn == "gap" {
				// Point strictly inside the open gap between n1 and the partially collapsed n3.
				target = ui.Point{X: r1Before.Center().X, Y: r1Before.Y + r1Before.H + (r3AtRehover.Y-(r1Before.Y+r1Before.H))/2}
			}
			h.MoveTo(target)
			h.Frame()
			r3Frozen := cardBoundsByTitle(t, h, "Workspace synced")
			if math.Abs(float64(r3Frozen.Y-r3AtRehover.Y)) > 0.5 {
				t.Fatalf("re-hover (%s) drifted on re-hover frame: %.1f -> %.1f", tc.rehoverOn, r3AtRehover.Y, r3Frozen.Y)
			}

			// While pointer stays hovered, n3 must stay frozen instead of finishing collapse.
			h.Advance(300 * time.Millisecond)
			r3Held := cardBoundsByTitle(t, h, "Workspace synced")
			if math.Abs(float64(r3Held.Y-r3AtRehover.Y)) > 0.5 || h.Animating() || h.FrameRequested() {
				t.Fatalf("re-hover (%s) did not freeze mid-collapse reflow: %.1f -> %.1f anim=%v frame=%v",
					tc.rehoverOn, r3AtRehover.Y, r3Held.Y, h.Animating(), h.FrameRequested())
			}

			// Clicking the original closed button coordinates must not dismiss n3.
			h.ClickAt(midClose)
			h.Frame()
			if closes != 1 || !h.HasText("Workspace synced") {
				t.Fatalf("click at closed slot coordinates dismissed n3 after re-hover freeze: closes=%d", closes)
			}

			// Leaving again resumes collapse cleanly to r2Before.Y.
			h.MoveTo(away)
			h.Advance(600 * time.Millisecond)
			r3Final := cardBoundsByTitle(t, h, "Workspace synced")
			if math.Abs(float64(r3Final.Y-r2Before.Y)) > 0.5 || h.Animating() || h.FrameRequested() {
				t.Fatalf("leaving after re-hover freeze did not collapse to %.1f: got %.1f anim=%v frame=%v",
					r2Before.Y, r3Final.Y, h.Animating(), h.FrameRequested())
			}
		})
	}
}

func TestExpandedStackHoveredRotationBoundsWhitespace(t *testing.T) {
	var state notification.State
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{
			Stack:     notification.StackExpanded,
			Placement: notification.TopEnd,
		})
	}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	state.Show(notification.Notice{ID: "a", Title: "Card A", Duration: -1})
	state.Show(notification.Notice{ID: "b", Title: "Card B", Duration: -1})
	state.Show(notification.Notice{ID: "c", Title: "Card C", Duration: -1})
	h.Frame()

	rA := cardBoundsByTitle(t, h, "Card A")
	rB := cardBoundsByTitle(t, h, "Card B")
	slotStep := rB.Y - rA.Y

	// Keep pointer continuously hovered over Card A across 12 rounds of middle-card churn.
	h.MoveTo(rA.Center())
	h.Frame()

	middleID := "b"
	tailID := "c"
	tailTitle := "Card C"
	for round := range 12 {
		state.Dismiss(middleID)
		newID := fmt.Sprintf("rot-%d", round)
		newTitle := fmt.Sprintf("Card %d", round)
		state.Show(notification.Notice{ID: newID, Title: newTitle, Duration: -1})
		h.Frame()

		middleID, tailID, tailTitle = tailID, newID, newTitle
	}

	rTail, ok := h.AccessByRole(ui.RoleStatus, tailTitle)
	if !ok || rTail.Offscreen {
		t.Fatalf("after 12 hovered rotation rounds, tail card %q was pushed offscreen: ok=%v offscreen=%v bounds=%+v",
			tailTitle, ok, rTail.Offscreen, rTail.Bounds)
	}
	rMidTitle := "Card 10"
	rMid, ok := h.AccessByRole(ui.RoleStatus, rMidTitle)
	if !ok || rMid.Offscreen {
		t.Fatalf("after 12 hovered rotation rounds, middle card %q was pushed offscreen: ok=%v offscreen=%v bounds=%+v",
			rMidTitle, ok, rMid.Offscreen, rMid.Bounds)
	}
	gapBelowA := rMid.Bounds.Y - (rA.Y + rA.H)
	if gapBelowA > slotStep+12+1 {
		t.Fatalf("hovered rotation accumulated unbounded whitespace below A: gap=%.1f, slotStep=%.1f", gapBelowA, slotStep)
	}
}
