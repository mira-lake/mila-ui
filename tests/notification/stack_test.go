package notification_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCollapsibleStackFoldExpandGapAndDismiss(t *testing.T) {
	for _, placement := range []notification.Placement{
		notification.TopEnd,
		notification.BottomEnd,
	} {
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
			for _, item := range []struct {
				id, title, body, action string
			}{
				{"n1", "Oldest evicted", "First item", ""},
				{"n2", "Member joined", "Can comment on files and review handoffs.", "Open profile"},
				{"n3", "Storage at 92%", "Exports pause once workspace storage reaches the limit.", ""},
				{"n4", "Payment declined", "Card ending 4242 needs verification.", "Retry"},
			} {
				state.Show(notification.Notice{
					ID:          item.id,
					Title:       item.title,
					Description: item.body,
					Action:      item.action,
					Duration:    -1,
					OnClose:     func() { closes++ },
				})
			}
			h.Frame()

			awayY := float32(490)
			if placement == notification.BottomEnd {
				awayY = 20
			}
			h.MoveTo(ui.Point{X: 12, Y: awayY})
			h.Advance(500 * time.Millisecond)

			if closes != 1 || h.HasText("Oldest evicted") {
				t.Fatalf("fourth notice should evict oldest: closes=%d", closes)
			}
			// Frontmost newest card is visible and operable; tucked cards hide controls from accessibility/input.
			if _, ok := h.AccessByRole(ui.RoleButton, "Retry"); !ok {
				t.Fatal("front card action button should be accessible while folded")
			}
			if _, ok := h.AccessByRole(ui.RoleButton, "Open profile"); ok {
				t.Fatal("tucked card action button must not be focusable or accessible while folded")
			}

			frontFolded, ok := h.Find("Payment declined")
			if !ok {
				t.Fatal("missing front card title")
			}

			// Hovering the front card expands all three cards without moving the front card off its anchor edge.
			h.MoveTo(ui.Point{X: frontFolded.X + 20, Y: frontFolded.Y + 8})
			h.Advance(80 * time.Millisecond)
			frontMid, _ := h.Find("Payment declined")
			if diff := frontMid.Y - frontFolded.Y; diff < -3 || diff > 3 {
				t.Fatalf("front card jumped during expansion: foldedY=%v midY=%v", frontFolded.Y, frontMid.Y)
			}
			h.Advance(500 * time.Millisecond)

			if _, ok := h.AccessByRole(ui.RoleButton, "Open profile"); !ok {
				t.Fatal("tucked card action button should become accessible when expanded")
			}
			rFront, ok1 := h.Find("Payment declined")
			rMid, ok2 := h.Find("Storage at 92%")
			rBack, ok3 := h.Find("Member joined")
			if !ok1 || !ok2 || !ok3 {
				t.Fatal("all three notices must be visible when expanded")
			}
			if placement == notification.TopEnd {
				if !(rFront.Y < rMid.Y && rMid.Y < rBack.Y) {
					t.Fatalf("expected top-end order front < mid < back, got %v, %v, %v", rFront.Y, rMid.Y, rBack.Y)
				}
			} else {
				if !(rBack.Y < rMid.Y && rMid.Y < rFront.Y) {
					t.Fatalf("expected bottom-end order back < mid < front, got %v, %v, %v", rBack.Y, rMid.Y, rFront.Y)
				}
			}

			// Moving pointer into the gap between expanded cards must NOT collapse the stack.
			gapY := (rFront.Y + rMid.Y) / 2
			h.MoveTo(ui.Point{X: rFront.X + 40, Y: gapY})
			h.Advance(400 * time.Millisecond)
			if _, ok := h.AccessByRole(ui.RoleButton, "Open profile"); !ok {
				t.Fatal("moving pointer across inter-card gap collapsed the stack")
			}

			// Keep the whole front action in view throughout collapse.
			front := h.MustAccessByRole(ui.RoleButton, "Retry").Bounds
			h.MoveTo(ui.Point{X: 12, Y: awayY})
			for range 12 {
				h.Advance(16 * time.Millisecond)
				btn := h.MustAccessByRole(ui.RoleButton, "Retry")
				if btn.Offscreen || btn.Bounds.W != front.W || btn.Bounds.H != front.H ||
					math.Abs(float64(btn.Bounds.Y-front.Y)) > 0.001 || btn.Bounds.X != front.X {
					t.Fatalf("front action clipped or displaced while folding: %v -> %v", front, btn.Bounds)
				}
			}
			h.MoveTo(rFront.Center())
			h.Advance(500 * time.Millisecond)

			// Dismissing the front card via its action button reflows remaining two cards and keeps stack expanded under pointer.
			if err := h.Click("Retry"); err != nil {
				t.Fatal(err)
			}
			h.Advance(500 * time.Millisecond)
			if h.HasText("Payment declined") || closes != 2 {
				t.Fatalf("front card should be dismissed: closes=%d", closes)
			}
			rMidAfter, _ := h.Find("Storage at 92%")
			h.MoveTo(ui.Point{X: rMidAfter.X + 20, Y: rMidAfter.Y + 8})
			h.Advance(300 * time.Millisecond)
			if _, ok := h.AccessByRole(ui.RoleButton, "Open profile"); !ok {
				t.Fatal("remaining stack should stay expanded while hovered after dismissal")
			}

			// Moving pointer away collapses the remaining two cards back into a folded stack.
			h.MoveTo(ui.Point{X: 12, Y: awayY})
			h.Advance(500 * time.Millisecond)
			if _, ok := h.AccessByRole(ui.RoleButton, "Open profile"); ok {
				t.Fatal("stack should refold after pointer leaves and no control has focus")
			}
		})
	}
}

func TestExpandedStackLastCardExitsAndReopens(t *testing.T) {
	const title = "Export ready"
	var state notification.State
	closes := 0
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{})
	}, testkit.WithSize(640, 480), testkit.WithMode(theme.AppearanceDark))

	px, py := 600, 42
	background := h.Image().RGBAAt(px, py)
	state.Show(notification.Notice{ID: "export", Title: title, Duration: -1, OnClose: func() { closes++ }})
	h.Frame()
	h.AssertBudget("enter animation is pure paint", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(300 * time.Millisecond)
	})
	if !h.HasText(title) || h.Image().RGBAAt(px, py) == background {
		t.Fatal("notice did not paint before dismissal")
	}

	state.Dismiss("export")
	h.Frame()
	h.AssertBudget("exit animation is pure paint", testkit.Budget{
		Made:     testkit.Zero,
		Measured: testkit.Zero,
	}, func() {
		h.Advance(45 * time.Millisecond)
	})
	if closes != 1 || h.HasText(title) || h.Image().RGBAAt(px, py) == background {
		t.Fatalf("last card should be inert while its exit still paints: closes=%d live=%t painted=%t", closes, h.HasText(title), h.Image().RGBAAt(px, py) != background)
	}

	state.Show(notification.Notice{ID: "export", Title: title, Duration: -1, OnClose: func() { closes++ }})
	h.Frame()
	h.Advance(300 * time.Millisecond)
	if !h.HasText(title) || closes != 1 || h.FrameRequested() || h.Animating() {
		t.Fatalf("reopened ID failed to settle independently: closes=%d live=%t frame=%t anim=%t", closes, h.HasText(title), h.FrameRequested(), h.Animating())
	}
}

func TestCollapsibleStackKeyboardFocusHandoffAndPause(t *testing.T) {
	var state notification.State
	actions := 0
	h := testkit.New(t, func() {
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			button.Button("Trigger", button.Options{}).OnClick(func() {
				state.Show(notification.Notice{
					ID:             "back",
					Title:          "Older notice",
					Action:         "Review",
					Duration:       time.Second,
					NoPauseOnHover: true,
					OnAction:       func() { actions++ },
				})
				state.Show(notification.Notice{
					ID:             "front",
					Title:          "Newest notice",
					Action:         "Open",
					Duration:       time.Second,
					NoPauseOnHover: true,
					OnAction:       func() { actions += 10 },
				})
			})
		})
		notification.Viewport(&state, notification.ViewportOptions{
			Stack:     notification.StackCollapsible,
			Placement: notification.BottomEnd,
		})
	}, testkit.WithSize(640, 420))

	if err := h.Click("Trigger"); err != nil {
		t.Fatal(err)
	}
	h.MoveTo(ui.Point{X: 8, Y: 20})
	h.Advance(400 * time.Millisecond)

	// Tabbing from Trigger enters the frontmost notice's Action button and expands the stack.
	h.Key(0, ui.KeyTab)
	h.Advance(400 * time.Millisecond)
	if a, ok := h.AccessByRole(ui.RoleButton, "Open"); !ok || !a.Focused {
		t.Fatalf("expected front notice action to receive Tab focus: ok=%v %+v", ok, a)
	}
	if _, ok := h.AccessByRole(ui.RoleButton, "Review"); !ok {
		t.Fatal("keyboard focus inside stack must expand deeper notices")
	}

	// Keyboard focus must pause even NoPauseOnHover notices.
	h.Advance(2 * time.Second)
	if !h.HasText("Newest notice") || !h.HasText("Older notice") {
		t.Fatal("keyboard focus must pause all notices even with NoPauseOnHover")
	}

	// Dismissing the focused front notice with Escape hands focus to the remaining notice's Action button.
	h.Key(0, ui.KeyEscape)
	h.Advance(400 * time.Millisecond)
	if h.HasText("Newest notice") {
		t.Fatal("Escape should dismiss focused front notice")
	}
	if a, ok := h.AccessByRole(ui.RoleButton, "Review"); !ok || !a.Focused {
		t.Fatalf("closing focused notice should hand focus to remaining notice control: ok=%v %+v", ok, a)
	}

	// Pressing Enter activates the newly focused notice's action and dismisses the last card cleanly.
	h.Key(0, ui.KeyEnter)
	h.Advance(400 * time.Millisecond)
	if h.HasText("Older notice") || actions != 1 {
		t.Fatalf("expected remaining action to fire once: actions=%d", actions)
	}
}

func TestCollapsibleStackSameIDUpdateCountdownAndIdleSettle(t *testing.T) {
	var state notification.State
	closes := 0
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{
			Stack:     notification.StackCollapsible,
			Placement: notification.TopEnd,
		})
	}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceDark))
	state.Show(notification.Notice{
		ID:           "bg",
		Title:        "Background sync",
		Description:  "Paused on hover.",
		Duration:     1200 * time.Millisecond,
		ShowProgress: true,
		OnClose:      func() { closes++ },
	})
	state.Show(notification.Notice{
		ID:          "job",
		Title:       "Indexing release notes",
		Description: "Preparing searchable archive across 14 packages.",
		Tone:        notification.Info,
		Action:      "Details",
		Duration:    -1,
		OnClose:     func() { closes++ },
	})
	h.Frame()

	h.MoveTo(ui.Point{X: 10, Y: 400})
	h.Advance(400 * time.Millisecond)

	// Same-ID update replaces copy, removes Action, starts 1s hover-independent timer, without calling OnClose.
	state.Show(notification.Notice{
		ID:             "job",
		Title:          "Archive ready",
		Description:    "All 14 packages indexed.",
		Tone:           notification.Success,
		Duration:       time.Second,
		ShowProgress:   true,
		NoPauseOnHover: true,
		OnClose:        func() { closes++ },
	})
	h.Frame()
	if closes != 0 || !h.HasText("Archive ready") || h.HasText("Indexing release notes") {
		t.Fatalf("same-ID update failed in collapsible stack: closes=%d", closes)
	}

	// Hover the stack: "bg" pauses on hover, while "job" (NoPauseOnHover) continues counting and expires.
	front, _ := h.Find("Archive ready")
	h.MoveTo(ui.Point{X: front.X + 20, Y: front.Y + 10})
	h.Advance(1400 * time.Millisecond)
	if h.HasText("Archive ready") || !h.HasText("Background sync") || closes != 1 {
		t.Fatalf("hover policy mismatch in expanded collapsible stack: closes=%d", closes)
	}

	// Leave stack so "bg" finishes remaining time and verify zero idle frames/timers once empty.
	h.MoveTo(ui.Point{X: 10, Y: 400})
	h.Advance(2 * time.Second)
	if h.HasText("Background sync") || closes != 2 {
		t.Fatalf("expected second notice to expire after pointer leave: closes=%d", closes)
	}
	h.Advance(500 * time.Millisecond)
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatalf("empty collapsible stack did not settle: frame=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
	}
	settledFrames := h.Stats().Frames
	h.Advance(2 * time.Second)
	if h.Stats().Frames != settledFrames {
		t.Fatalf("empty collapsible stack rendered idle frames: before=%d after=%d", settledFrames, h.Stats().Frames)
	}
}

func TestCollapsibleStackSmallViewportAndNativeToastCoexistence(t *testing.T) {
	var state notification.State
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		notification.Viewport(&state, notification.ViewportOptions{
			Stack:     notification.StackCollapsible,
			Placement: notification.TopEnd,
		})
	}, testkit.WithSize(320, 180))
	ctx.Toast("Saved locally")
	state.Show(notification.Notice{
		ID:          "long",
		Title:       " Configuration snapshot exported",
		Description: "Wrapped multi-line copy stays reachable inside compact windows without clipping the close control.",
		Action:      "Open folder",
		Duration:    -1,
	})
	h.Frame()

	h.Advance(400 * time.Millisecond)
	r, ok := h.Find("Open folder")
	if !ok || r.X < 0 || r.X+r.W > 320 {
		t.Fatalf("front card control clipped horizontally in 320x180 window: ok=%v %+v", ok, r)
	}
	h.MoveTo(ui.Point{X: r.X + 4, Y: r.Y + 4})
	h.Advance(400 * time.Millisecond)
	if !h.HasText("Saved locally") {
		t.Fatal("native c.Toast notice should share collapsible viewport")
	}
}

func TestViewportMarginOffsetsAndFits(t *testing.T) {
	for _, mode := range []notification.StackMode{
		notification.StackExpanded,
		notification.StackCollapsible,
	} {
		var state notification.State
		marginSig := ui.NewSignal(notification.Insets{})
		var viewport ui.Element
		h := testkit.New(t, func() {
			ui.DynamicOn(marginSig.Get, func(m notification.Insets) {
				viewport = notification.Viewport(&state, notification.ViewportOptions{
					Stack:  mode,
					Margin: m,
				})
			})
		}, testkit.WithSize(320, 240))
		state.Show(notification.Notice{Title: "Margin notice", Action: "Review", Duration: -1})
		h.Frame()
		if !viewport.Valid() {
			t.Fatalf("mode %v: expected valid viewport element", mode)
		}
		h.Advance(600 * time.Millisecond)
		before, _ := h.Find("Review")
		marginSig.Set(notification.Insets{Top: 52, Right: 20, Bottom: 10, Left: 8})
		h.Frame()
		h.Advance(600 * time.Millisecond)
		after, ok := h.Find("Review")
		if !ok || after.Y-before.Y != 52 || after.X < 24 || after.X+after.W > 284 || after.Y+after.H > 214 {
			t.Fatalf("mode %v: margin offset or bounds incorrect: before=%+v after=%+v", mode, before, after)
		}
	}
}

func TestCollapsibleStackRemountAndIdle(t *testing.T) {
	var state notification.State
	mounted := ui.NewSignal(true)
	closes := 0
	h := testkit.New(t, func() {
		ui.Show(mounted, func() {
			notification.Viewport(&state, notification.ViewportOptions{
				Stack: notification.StackCollapsible,
			})
		})
	}, testkit.WithSize(500, 320))
	state.Show(notification.Notice{
		ID:           "transient",
		Title:        "Transient",
		Duration:     time.Second,
		ShowProgress: true,
		OnClose:      func() { closes++ },
	})
	state.Show(notification.Notice{
		ID:       "persistent",
		Title:    "Persistent",
		Action:   "Inspect",
		Duration: -1,
	})
	h.Frame()

	h.MoveTo(ui.Point{X: 2, Y: 300})
	h.Advance(300 * time.Millisecond)
	mounted.Set(false)
	h.Frame()
	if h.Timers() != 0 {
		t.Fatalf("unmounted viewport leaked %d active timers", h.Timers())
	}
	h.Advance(2 * time.Second)
	mounted.Set(true)
	h.Frame()
	h.Advance(500 * time.Millisecond)
	if h.HasText("Transient") || !h.HasText("Persistent") || closes != 1 {
		t.Fatalf("remount should reconcile elapsed time and preserve persistent notices: closes=%d", closes)
	}
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatalf("persistent stack did not settle after remount: frame=%v anim=%v timers=%d", h.FrameRequested(), h.Animating(), h.Timers())
	}
	before := h.Stats().Frames
	h.Advance(time.Second)
	if h.Stats().Frames != before {
		t.Fatalf("persistent stack rendered idle frames after remount: %d -> %d", before, h.Stats().Frames)
	}
	h.Key(0, ui.KeyTab)
	if !h.Focused("Inspect") {
		t.Fatal("remounted persistent notice lost keyboard access")
	}
}

func TestCollapsibleStackRemountDoesNotRestoreDismissedFocus(t *testing.T) {
	var state notification.State
	mounted := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Button("Mount").OnClick(func() { mounted.Set(true) })
		ui.Shortcut(0, ui.KeyF8, func() { state.Dismiss("newer") })
		ui.Show(mounted, func() {
			notification.Viewport(&state, notification.ViewportOptions{
				Stack: notification.StackCollapsible,
			})
		})
	}, testkit.WithSize(500, 320), testkit.WithReduceMotion(true))
	state.Show(notification.Notice{Title: "Older", Duration: -1, Action: "Inspect"})
	state.Show(notification.Notice{
		ID:       "newer",
		Title:    "Newer",
		Duration: -1,
		Action:   "Review",
		OnClose:  func() { mounted.Set(false) },
	})
	h.Frame()

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	if !h.Focused("Review") {
		t.Fatal("front notice did not receive keyboard focus")
	}
	h.Key(0, ui.KeyF8)
	if mounted.Peek() || h.HasText("Newer") {
		t.Fatal("closing the front notice did not unmount the viewport")
	}
	if err := h.Click("Mount"); err != nil {
		t.Fatal(err)
	}
	if !mounted.Peek() || !h.Focused("Mount") || !h.HasText("Older") {
		t.Fatal("viewport remount should keep focus on the host control")
	}
}

func BenchmarkNotificationStackAfterChurn(b *testing.B) {
	for _, tc := range []struct {
		name    string
		history int
	}{{"fresh", 0}, {"after_4096", 4096}} {
		b.Run(tc.name, func(b *testing.B) {
			var state notification.State
			modeSig := ui.NewSignal(notification.StackExpanded)
			tt := ui.NewTesterWith(func() {
				ui.DynamicOn(modeSig.Get, func(mode notification.StackMode) {
					notification.Viewport(&state, notification.ViewportOptions{
						Stack: mode,
					})
				})
			}, 240, 120, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
			defer tt.Close()
			for i := 0; i < tc.history; i++ {
				state.Show(notification.Notice{ID: "notice", Title: "Ready", Action: "Open", Duration: -1})
				tt.Frame()
				state.Dismiss("notice")
				tt.Frame()
			}
			modeSig.Set(notification.StackCollapsible)
			tt.Frame()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestViewportStateReplacementRetiresOldCountdown(t *testing.T) {
	for _, mode := range []notification.StackMode{
		notification.StackExpanded,
		notification.StackCollapsible,
	} {
		var a, b notification.State
		stateSig := ui.NewSignal(&a)
		closedA, closedB, actions := 0, 0, 0
		h := testkit.New(t, func() {
			ui.Button("Start new timer").OnClick(func() {
				b.Show(notification.Notice{
					Title:          "New notice",
					Duration:       600 * time.Millisecond,
					NoPauseOnHover: true,
					OnClose:        func() { closedB++ },
				})
			})
			ui.DynamicOn(stateSig.Get, func(st *notification.State) {
				notification.Viewport(st, notification.ViewportOptions{
					Stack: mode,
				})
			})
		}, testkit.WithSize(640, 400))
		a.Show(notification.Notice{
			Title:    "Old notice",
			Duration: time.Second,
			Action:   "Old action",
			OnAction: func() { actions++ },
			OnClose:  func() { closedA++ },
		})
		h.Frame()

		stateSig.Set(&b)
		h.Frame()
		if closedA != 1 || h.HasText("Old notice") || h.HasText("Old action") {
			t.Fatalf("mode %v: old owner was not retired: closes=%d, texts=%v", mode, closedA, h.Texts())
		}
		if err := h.Click("Start new timer"); err != nil {
			t.Fatal(err)
		}
		h.Advance(350 * time.Millisecond)
		if !h.HasText("New notice") || closedB != 0 {
			t.Fatal("new countdown expired too early")
		}
		h.Advance(600 * time.Millisecond)
		if h.HasText("New notice") || closedA != 1 || closedB != 1 || actions != 0 {
			t.Fatalf("countdowns crossed owners: old closes=%d, new closes=%d, actions=%d", closedA, closedB, actions)
		}
	}
}

func TestNotificationNonFiniteMarginsUseDefault(t *testing.T) {
	var state notification.State
	marginSig := ui.NewSignal(notification.Insets{})
	h := testkit.New(t, func() {
		ui.DynamicOn(marginSig.Get, func(m notification.Insets) {
			notification.Viewport(&state, notification.ViewportOptions{
				Margin: m,
			})
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	state.Show(notification.Notice{Title: "Notice", Duration: -1})
	h.Frame()

	want, ok := h.Find("Notice")
	if !ok {
		t.Fatal("missing initial notice")
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		f := float32(v)
		marginSig.Set(notification.Insets{Top: f, Right: f, Bottom: f, Left: f})
		h.Frame()
		got, ok := h.Find("Notice")
		if !ok || got != want {
			t.Fatalf("margin %v moved the notice: got %+v want %+v", v, got, want)
		}
	}
}

func TestCountdownDoesNotRepaintOutsideScrollClip(t *testing.T) {
	var state notification.State
	bottomSig := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		ui.DynamicOn(bottomSig.Get, func(bottom float32) {
			notification.Viewport(&state, notification.ViewportOptions{
				Margin: notification.Insets{Bottom: bottom},
			})
		})
	}, testkit.WithSize(640, 400))
	state.Show(notification.Notice{
		Title:          "Clipped countdown",
		Duration:       5 * time.Second,
		ShowProgress:   true,
		NoPauseOnHover: true,
	})
	h.Frame()

	h.Advance(400 * time.Millisecond)
	card, ok := h.AccessByRole(ui.RoleStatus, "")
	if !ok {
		t.Fatal("missing countdown card")
	}
	// The 2.5 DIP strip ends at the card's 1 DIP border. Put the
	// viewport bottom one DIP above the top of the strip.
	barTop := card.Bounds.Y + card.Bounds.H - 1 - 2.5
	bottom := 400 - 2 - (barTop - 1)
	bottomSig.Set(bottom)
	h.Frame()
	if !h.HasText("Clipped countdown") {
		t.Fatal("clip fixture hid the whole card")
	}
	// Allow any already-scheduled paint to finish; once clipped, countdown must not schedule extra paints.
	h.Advance(70 * time.Millisecond)
	before := h.Stats().Frames
	h.Advance(150 * time.Millisecond)
	if h.Stats().Frames != before {
		t.Fatalf("off-clip countdown requested %d extra frames", h.Stats().Frames-before)
	}

	bottomSig.Set(bottom - 2)
	h.Frame()
	before = h.Stats().Frames
	h.Advance(150 * time.Millisecond)
	if h.Stats().Frames == before {
		t.Fatal("partially visible countdown failed to repaint")
	}
}

func TestNotificationViewportToggleReduceMotionMidRunAndButtons(t *testing.T) {
	var state notification.State
	reduceMotion := ui.NewSignal(false)
	h := testkit.New(t, func() {
		motion.Adopt(func() motion.Policy {
			return motion.Policy{ReduceMotion: reduceMotion.Get()}
		})
		notification.Viewport(&state, notification.ViewportOptions{})
	}, testkit.WithSize(640, 400))
	h.SetLocale("en")
	state.Show(notification.Notice{
		ID:       "n-rm",
		Title:    "Build finished",
		Action:   "Inspect",
		Duration: -1,
	})
	h.Frame()
	h.Advance(time.Second)
	if !h.HasText("Build finished") {
		t.Fatal("missing initial toast")
	}

	// Switching ReduceMotion from false to true while mounted must not trigger
	// an exit ghost or frame request on the viewport or card.
	reduceMotion.Set(true)
	h.Frame()
	if h.FrameRequested() || h.Animating() {
		t.Fatal("toggling ReduceMotion=true mid-run scheduled unexpected toast animation")
	}
	if !h.HasText("Build finished") {
		t.Fatal("mounted toast disappeared after toggling ReduceMotion=true")
	}

	// Pressing the toast Action button under ReduceMotion=true must not schedule
	// button press animation frames.
	actBtn, ok := h.AccessByRole(ui.RoleButton, "Inspect")
	if !ok {
		t.Fatal("missing toast Action button")
	}
	h.Press(ui.Point{X: actBtn.Bounds.X + actBtn.Bounds.W/2, Y: actBtn.Bounds.Y + actBtn.Bounds.H/2}, 0)
	h.Frame()
	if h.FrameRequested() || h.Animating() {
		t.Fatal("toast Action button press animated despite ViewportOptions.ReduceMotion=true")
	}
	// Release outside the Action button so the toast remains open for the Close check.
	h.Release(ui.Point{X: 4, Y: 4})
	h.Frame()

	// Dismissing under ReduceMotion=true must also clear immediately without exit ghosts.
	closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close notification")
	if !ok {
		t.Fatal("missing toast Close button")
	}
	h.Press(ui.Point{X: closeBtn.Bounds.X + closeBtn.Bounds.W/2, Y: closeBtn.Bounds.Y + closeBtn.Bounds.H/2}, 0)
	h.Frame()
	if h.FrameRequested() || h.Animating() {
		t.Fatal("toast Close button press animated despite ViewportOptions.ReduceMotion=true")
	}
	h.Release(ui.Point{X: closeBtn.Bounds.X + closeBtn.Bounds.W/2, Y: closeBtn.Bounds.Y + closeBtn.Bounds.H/2})
	h.Frame()
	if h.FrameRequested() || h.Animating() || h.Timers() != 0 {
		t.Fatal("dismissing toast under ReduceMotion=true scheduled exit animation or leaked timers")
	}
	if h.HasText("Build finished") {
		t.Fatal("dismissed toast remained visible under ReduceMotion=true")
	}
}

func TestNotificationStaticOptionsZeroStaticEffects(t *testing.T) {
	var state notification.State
	h := testkit.New(t, func() {
		theme.WithReducedMotion(ui.NewSignal(true), func() {
			notification.Viewport(&state, notification.ViewportOptions{
				Stack:     notification.StackCollapsible,
				Placement: notification.BottomEnd,
				Margin:    notification.Insets{Top: 4},
			})
		})
	}, testkit.WithSize(400, 300))
	state.Show(notification.Notice{Title: "Static options", Duration: -1})
	h.Frame()

	if !h.HasText("Static options") {
		t.Fatal("missing notification with static options")
	}
}

func TestCollapsibleStackTuckedCardsStayWithinFrontBoundsAndKeepRetryStable(t *testing.T) {
	for _, placement := range []notification.Placement{
		notification.BottomEnd,
		notification.TopEnd,
	} {
		name := "bottom-end"
		if placement == notification.TopEnd {
			name = "top-end"
		}
		t.Run(name, func(t *testing.T) {
			var state notification.State
			const winW, winH = 720, 520
			h := testkit.New(t, func() {
				notification.Viewport(&state, notification.ViewportOptions{
					Stack:     notification.StackCollapsible,
					Placement: placement,
				})
			}, testkit.WithSize(winW, winH), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			state.Show(notification.Notice{ID: "n1", Title: "Member joined", Description: "Can comment on files.", Action: "Open profile", Duration: -1})
			state.Show(notification.Notice{ID: "n2", Title: "Storage at 92%", Description: "Exports pause at limit.", Duration: -1})
			state.Show(notification.Notice{ID: "n3", Title: "Payment declined", Description: "Card ending 4242 declined.", Action: "Retry", Duration: -1})
			h.Frame()

			awayY := float32(20)
			if placement == notification.TopEnd {
				awayY = winH - 20
			}
			h.MoveTo(ui.Point{X: 12, Y: awayY})
			h.Frame()

			checkStack := func(expanded bool) ui.Rect {
				t.Helper()
				retry, ok := h.AccessByRole(ui.RoleButton, "Retry")
				if !ok {
					t.Fatal("missing Retry action")
				}
				if _, visible := h.AccessByRole(ui.RoleButton, "Open profile"); visible != expanded {
					t.Fatalf("rear action visible=%t, expanded=%t", visible, expanded)
				}
				if !expanded {
					front, ok := h.AccessByRole(ui.RoleStatus, "Payment declined")
					if !ok {
						t.Fatal("missing front card")
					}
					f := front.Bounds
					var prev float32
					for _, title := range []string{"Storage at 92%", "Member joined"} {
						card, ok := h.AccessByRole(ui.RoleStatus, title)
						r := card.Bounds
						left, right := r.X-f.X, f.X+f.W-r.X-r.W
						if !ok || r.W <= 0 || r.X < 0 || r.X+r.W > winW || min(left, right) <= prev || math.Abs(float64(left-right)) > 1.5 {
							t.Fatalf("%s: expected increasing symmetric insets above %.2f, rear=%+v front=%+v", title, prev, r, f)
						}
						prev = min(left, right)
					}
				}
				return retry.Bounds
			}
			before := checkStack(false)
			for _, expanded := range []bool{true, false} {
				point := ui.Point{X: 12, Y: awayY}
				if expanded {
					point = ui.Point{X: before.X + before.W/2, Y: before.Y + before.H/2}
				}
				h.MoveTo(point)
				h.Frame()
				after := checkStack(expanded)
				if math.Abs(float64(after.X-before.X)) > 1 || math.Abs(float64(after.Y-before.Y)) > 1 {
					t.Fatalf("Retry shifted with expanded=%t: before=%+v after=%+v", expanded, before, after)
				}
			}
		})
	}
}

func TestExpandedStackDismissMiddleDoesNotClipReflowCard(t *testing.T) {
	var state notification.State
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{})
	}, testkit.WithSize(640, 480), testkit.WithMode(theme.AppearanceDark))

	state.Show(notification.Notice{ID: "n1", Title: "Notes exported", Description: "workspace-notes.pdf", Tone: notification.Info, Duration: -1})
	state.Show(notification.Notice{ID: "n2", Title: "Report ready", Description: "See the changes in your project folder.", Tone: notification.Info, Duration: -1})
	state.Show(notification.Notice{ID: "n3", Title: "Workspace synced", Tone: notification.Info, Duration: -1})
	h.Frame()
	h.Advance(300 * time.Millisecond)

	card3, ok := h.AccessByRole(ui.RoleStatus, "Workspace synced")
	if !ok {
		t.Fatal("missing third notification")
	}
	origH := card3.Bounds.H
	bg := h.Image().RGBAAt(10, 10)
	if before := h.Image().RGBAAt(int(card3.Bounds.X+20), int(card3.Bounds.Y+card3.Bounds.H-8)); before == bg {
		t.Fatalf("expected third card to paint before dismissal, got background %v", bg)
	}

	state.Dismiss("n2")
	h.Frame()

	checkUnclipped := func(step string) {
		t.Helper()
		now, found := h.AccessByRole(ui.RoleStatus, "Workspace synced")
		if !found || now.Offscreen || now.Bounds.H < origH-1 {
			t.Fatalf("%s: third card clipped during middle-card dismissal reflow: found=%t offscreen=%t h=%.1f want>=%.1f bounds=%+v",
				step, found, now.Offscreen, now.Bounds.H, origH-1, now.Bounds)
		}
		sx := int(now.Bounds.X + 20)
		sy := int(now.Bounds.Y + now.Bounds.H - 8)
		if px := h.Image().RGBAAt(sx, sy); px == bg {
			t.Fatalf("%s: third card bottom pixels clipped at (%d,%d) (got background %v, bounds=%+v)", step, sx, sy, bg, now.Bounds)
		}
	}

	checkUnclipped("t=0ms")
	for _, step := range []struct {
		label string
		dt    time.Duration
	}{
		{"t=16ms", 16 * time.Millisecond},
		{"t=48ms", 32 * time.Millisecond},
		{"t=96ms", 48 * time.Millisecond},
	} {
		h.Advance(step.dt)
		checkUnclipped(step.label)
	}

	h.Advance(300 * time.Millisecond)
	if h.Animating() || h.FrameRequested() {
		t.Fatalf("expanded stack failed to settle after dismissal: anim=%t frame=%t", h.Animating(), h.FrameRequested())
	}
	// Adding a new notice after a shrink must grow immediately without clipping the entering card.
	state.Show(notification.Notice{ID: "n4", Title: "Upload complete", Description: "Archive stored.", Tone: notification.Success, Duration: -1})
	h.Frame()
	h.Advance(250 * time.Millisecond)
	card4, ok := h.AccessByRole(ui.RoleStatus, "Upload complete")
	if !ok {
		t.Fatal("missing newly added fourth notification")
	}
	if px := h.Image().RGBAAt(int(card4.Bounds.X+20), int(card4.Bounds.Y+card4.Bounds.H-8)); px == bg {
		t.Fatalf("newly added card after shrink was clipped at bottom: got background %v", bg)
	}
}

func TestViewportStateSwitchOnCloseShowsOnNewState(t *testing.T) {
	var a, b notification.State
	stateSig := ui.NewSignal(&a)
	closedA, closedB := 0, 0
	h := testkit.New(t, func() {
		ui.DynamicOn(stateSig.Get, func(st *notification.State) {
			notification.Viewport(st, notification.ViewportOptions{})
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

	a.Show(notification.Notice{
		Title:    "Old notice",
		Duration: -1,
		OnClose: func() {
			closedA++
			b.Show(notification.Notice{
				Title:          "Next",
				Duration:       600 * time.Millisecond,
				NoPauseOnHover: true,
				OnClose:        func() { closedB++ },
			})
		},
	})
	h.Frame()

	stateSig.Set(&b)
	h.Frame()
	if closedA != 1 || !h.HasText("Next") || h.HasText("Old notice") {
		t.Fatalf("state switch did not mount Next cleanly: closedA=%d texts=%v", closedA, h.Texts())
	}
	h.Advance(300 * time.Millisecond)
	if !h.HasText("Next") || closedB != 0 {
		t.Fatalf("Next expired too early: closedB=%d texts=%v", closedB, h.Texts())
	}
	h.Advance(500 * time.Millisecond)
	if h.HasText("Next") || closedB != 1 {
		t.Fatalf("Next did not expire normally: closedB=%d texts=%v", closedB, h.Texts())
	}
}

func TestViewportStateSwitchOldOnCloseDoesNotLeakIntoNewViewport(t *testing.T) {
	var a, b notification.State
	stateSig := ui.NewSignal(&a)
	closedFromA := 0
	h := testkit.New(t, func() {
		ui.DynamicOn(stateSig.Get, func(st *notification.State) {
			notification.Viewport(st, notification.ViewportOptions{})
		})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

	a.Show(notification.Notice{
		ID:       "old-a",
		Title:    "Old A",
		Duration: -1,
		OnClose: func() {
			a.Show(notification.Notice{
				ID:             "from-a",
				Title:          "From A",
				Duration:       600 * time.Millisecond,
				NoPauseOnHover: true,
				OnClose:        func() { closedFromA++ },
			})
		},
	})
	h.Frame()

	stateSig.Set(&b)
	h.Frame()
	if h.HasText("From A") {
		t.Fatalf("old state notice opened during handoff leaked into new state viewport: texts=%v", h.Texts())
	}
	// Switching back to A should present the deferred notice and expire it cleanly.
	stateSig.Set(&a)
	h.Frame()
	if !h.HasText("From A") {
		t.Fatalf("switching back to old state lost deferred notice: texts=%v", h.Texts())
	}
	h.Advance(800 * time.Millisecond)
	if h.HasText("From A") || closedFromA != 1 {
		t.Fatalf("deferred notice on restored state did not expire: closedFromA=%d texts=%v", closedFromA, h.Texts())
	}
}

func TestNotificationWindowInactiveKeepsFocusedNoticePaused(t *testing.T) {
	var state notification.State
	closed := 0
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

	state.Show(notification.Notice{
		ID:             "focused-job",
		Title:          "Focused job",
		Action:         "Review",
		Duration:       time.Second,
		NoPauseOnHover: true,
		OnClose:        func() { closed++ },
	})
	h.Frame()
	h.MoveTo(ui.Point{X: 8, Y: 390})
	h.Key(0, ui.KeyTab)
	if !h.Focused("Review") {
		t.Fatal("action button did not receive keyboard focus")
	}

	h.SetWindowActive(false)
	if !h.Focused("Review") {
		t.Fatal("SetWindowActive(false) unexpectedly cleared button focus")
	}
	h.Advance(2 * time.Second)
	if !h.HasText("Focused job") || closed != 0 {
		t.Fatalf("inactive window appearance expired a focused notice: closed=%d texts=%v", closed, h.Texts())
	}

	h.SetWindowActive(true)
	h.Advance(2 * time.Second)
	if !h.HasText("Focused job") || closed != 0 {
		t.Fatalf("restoring active window appearance lost focus pause: closed=%d texts=%v", closed, h.Texts())
	}
}

func TestNotificationSameIDUpdateAnnouncesOnceWithScreenReader(t *testing.T) {
	var state notification.State
	var ctx *ui.Context
	h := testkit.New(t, func() {
		ctx = ui.Current()
		notification.Viewport(&state, notification.ViewportOptions{})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.UseScreenReader()
	h.Frame()
	_ = h.Announcements()

	state.Show(notification.Notice{ID: "job", Title: "Saving", Duration: -1})
	h.Frame()
	initial := h.Announcements()
	if len(initial) != 1 || initial[0] != "Saving" {
		t.Fatalf("initial show announcements = %q, want [Saving]", initial)
	}

	state.Show(notification.Notice{ID: "job", Title: "Saved", Duration: -1})
	h.Frame()
	h.Advance(150 * time.Millisecond)
	updated := h.Announcements()
	if len(updated) != 1 || !strings.Contains(updated[0], "Saved") {
		t.Fatalf("same-ID update announcements = %q, want 1 announcement containing Saved", updated)
	}

	// An unmounted/queued notice pushed behind 3 native toasts still announces on update.
	ctx.AddToast(ui.Toast{ID: "n1", Title: "Native 1", Timeout: -1})
	ctx.AddToast(ui.Toast{ID: "n2", Title: "Native 2", Timeout: -1})
	ctx.AddToast(ui.Toast{ID: "n3", Title: "Native 3", Timeout: -1})
	h.Frame()
	h.Advance(150 * time.Millisecond)
	_ = h.Announcements()

	state.Show(notification.Notice{ID: "job", Title: "Archived", Duration: -1})
	h.Frame()
	h.Advance(150 * time.Millisecond)
	queued := h.Announcements()
	if len(queued) != 1 || queued[0] != "Archived" {
		t.Fatalf("unshown queued same-ID update announcements = %q, want [Archived]", queued)
	}
}

func TestViewportStateSwitchReplacingPendingNoticeDoesNotLeakNativeCard(t *testing.T) {
	t.Run("restore", func(t *testing.T) {
		var a, b notification.State
		stateSig := ui.NewSignal(&a)
		oldYClosed, newYClosed := 0, 0

		h := testkit.New(t, func() {
			ui.DynamicOn(stateSig.Get, func(cur *notification.State) {
				notification.Viewport(cur, notification.ViewportOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

		a.Show(notification.Notice{
			ID:       "x",
			Title:    "Notice X",
			Duration: -1,
			OnClose: func() {
				a.Show(notification.Notice{
					ID:             "y",
					Title:          "New Y",
					Duration:       600 * time.Millisecond,
					NoPauseOnHover: true,
					OnClose:        func() { newYClosed++ },
				})
			},
		})
		a.Show(notification.Notice{
			ID:       "y",
			Title:    "Old Y",
			Duration: -1,
			OnClose:  func() { oldYClosed++ },
		})
		h.Frame()

		stateSig.Set(&b)
		h.Frame()
		if h.HasText("Old Y") || h.HasText("New Y") {
			t.Fatalf("replacing pending notice during handoff leaked into new viewport: texts=%v", h.Texts())
		}
		if oldYClosed != 0 || newYClosed != 0 {
			t.Fatalf("unexpected close callbacks during handoff: old=%d new=%d", oldYClosed, newYClosed)
		}

		stateSig.Set(&a)
		h.Frame()
		if !h.HasText("New Y") || h.HasText("Old Y") {
			t.Fatalf("restored old state should show only New Y: texts=%v", h.Texts())
		}
		h.Advance(800 * time.Millisecond)
		if h.HasText("New Y") || newYClosed != 1 || oldYClosed != 0 {
			t.Fatalf("restored replacement notice did not expire cleanly: old=%d new=%d texts=%v", oldYClosed, newYClosed, h.Texts())
		}
	})

	t.Run("dismiss_before_restore", func(t *testing.T) {
		var a, b notification.State
		stateSig := ui.NewSignal(&a)
		oldYClosed, newYClosed := 0, 0

		h := testkit.New(t, func() {
			ui.DynamicOn(stateSig.Get, func(cur *notification.State) {
				notification.Viewport(cur, notification.ViewportOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

		a.Show(notification.Notice{
			ID:       "x",
			Title:    "Notice X",
			Duration: -1,
			OnClose: func() {
				a.Show(notification.Notice{
					ID:       "y",
					Title:    "New Y",
					Duration: -1,
					OnClose:  func() { newYClosed++ },
				})
			},
		})
		a.Show(notification.Notice{
			ID:       "y",
			Title:    "Old Y",
			Duration: -1,
			OnClose:  func() { oldYClosed++ },
		})
		h.Frame()

		stateSig.Set(&b)
		h.Frame()
		if h.HasText("Old Y") || h.HasText("New Y") {
			t.Fatalf("new viewport leaked notice y: texts=%v", h.Texts())
		}

		a.Dismiss("y")
		h.Frame()
		if newYClosed != 1 || oldYClosed != 0 {
			t.Fatalf("dismiss before restore: old=%d new=%d, want old=0 new=1", oldYClosed, newYClosed)
		}
		if h.HasText("Old Y") || h.HasText("New Y") {
			t.Fatalf("new viewport retained stale card after old state dismiss: texts=%v", h.Texts())
		}

		stateSig.Set(&a)
		h.Frame()
		if h.HasText("Old Y") || h.HasText("New Y") || newYClosed != 1 || oldYClosed != 0 {
			t.Fatalf("restoring dismissed state revived notice: old=%d new=%d texts=%v", oldYClosed, newYClosed, h.Texts())
		}
	})
}

func TestNotificationCollapsibleTuckedDualFieldUpdateAnnouncesTitleAndDescription(t *testing.T) {
	setup := func(t *testing.T) (*testkit.Harness, *notification.State) {
		t.Helper()
		var state notification.State
		h := testkit.New(t, func() {
			notification.Viewport(&state, notification.ViewportOptions{Stack: notification.StackCollapsible})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		h.UseScreenReader()
		h.Frame()
		_ = h.Announcements()

		state.Show(notification.Notice{ID: "job", Title: "Processing", Duration: -1})
		state.Show(notification.Notice{ID: "other", Title: "Other", Duration: -1})
		h.Frame()
		h.Advance(150 * time.Millisecond)
		_ = h.Announcements()
		return h, &state
	}

	assertSingleTitleAndDesc := func(t *testing.T, got []string) {
		t.Helper()
		titleHits, descHits := 0, 0
		for _, msg := range got {
			titleHits += strings.Count(msg, "Failed")
			descHits += strings.Count(msg, "Sign in again to retry")
		}
		if titleHits != 1 || descHits != 1 {
			t.Fatalf("announcements = %q (titleHits=%d descHits=%d), want 1 each", got, titleHits, descHits)
		}
	}

	t.Run("stays_tucked", func(t *testing.T) {
		h, state := setup(t)
		state.Show(notification.Notice{
			ID:          "job",
			Title:       "Failed",
			Description: "Sign in again to retry",
			Duration:    -1,
		})
		h.Frame()
		h.Advance(150 * time.Millisecond)
		assertSingleTitleAndDesc(t, h.Announcements())
	})

	t.Run("revealed_same_frame", func(t *testing.T) {
		h, state := setup(t)
		state.Show(notification.Notice{
			ID:          "job",
			Title:       "Failed",
			Description: "Sign in again to retry",
			Duration:    -1,
		})
		state.Dismiss("other")
		h.Frame()
		h.Advance(150 * time.Millisecond)
		assertSingleTitleAndDesc(t, h.Announcements())
	})
}
