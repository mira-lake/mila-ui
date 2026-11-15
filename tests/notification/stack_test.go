package notification_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCollapsibleStackFoldExpandGapAndDismiss(t *testing.T) {
	for _, placement := range []notification.NotificationPlacement{
		notification.NotificationTopEnd,
		notification.NotificationBottomEnd,
	} {
		name := "top-end"
		if placement == notification.NotificationBottomEnd {
			name = "bottom-end"
		}
		t.Run(name, func(t *testing.T) {
			var state notification.NotificationState
			closes := 0
			openBatch := true
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				if openBatch {
					openBatch = false
					for _, item := range []struct {
						id, title, body, action string
					}{
						{"n1", "Oldest evicted", "First item", ""},
						{"n2", "Member joined", "Can comment on files and review handoffs.", "Open profile"},
						{"n3", "Storage at 92%", "Exports pause once workspace storage reaches the limit.", ""},
						{"n4", "Payment declined", "Card ending 4242 needs verification.", "Retry"},
					} {
						state.Show(c, notification.NotificationOptions{
							ID:          item.id,
							Title:       item.title,
							Description: item.body,
							Action:      item.action,
							Duration:    -1,
							OnClose:     func() { closes++ },
						})
					}
				}
				notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{
					Stack:     notification.NotificationStackCollapsible,
					Placement: placement,
				})
			}, 720, 520)

			awayY := float32(490)
			if placement == notification.NotificationBottomEnd {
				awayY = 20
			}
			tt.Move(12, awayY)
			tt.Advance(500 * time.Millisecond)

			if closes != 1 || tt.HasText("Oldest evicted") {
				t.Fatalf("fourth notice should evict oldest: closes=%d", closes)
			}
			// Frontmost newest card is visible and operable; tucked cards hide controls from accessibility/input.
			if _, ok := tt.AccessByRole(ui.RoleButton, "Retry"); !ok {
				t.Fatal("front card action button should be accessible while folded")
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open profile"); ok {
				t.Fatal("tucked card action button must not be focusable or accessible while folded")
			}

			frontFolded, ok := tt.Find("Payment declined")
			if !ok {
				t.Fatal("missing front card title")
			}

			// Hovering the front card expands all three cards without moving the front card off its anchor edge.
			tt.Move(frontFolded.X+20, frontFolded.Y+8)
			tt.Advance(80 * time.Millisecond)
			frontMid, _ := tt.Find("Payment declined")
			if diff := frontMid.Y - frontFolded.Y; diff < -3 || diff > 3 {
				t.Fatalf("front card jumped during expansion: foldedY=%v midY=%v", frontFolded.Y, frontMid.Y)
			}
			tt.Advance(500 * time.Millisecond)

			if _, ok := tt.AccessByRole(ui.RoleButton, "Open profile"); !ok {
				t.Fatal("tucked card action button should become accessible when expanded")
			}
			rFront, ok1 := tt.Find("Payment declined")
			rMid, ok2 := tt.Find("Storage at 92%")
			rBack, ok3 := tt.Find("Member joined")
			if !ok1 || !ok2 || !ok3 {
				t.Fatal("all three notices must be visible when expanded")
			}
			if placement == notification.NotificationTopEnd {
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
			tt.Move(rFront.X+40, gapY)
			tt.Advance(400 * time.Millisecond)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open profile"); !ok {
				t.Fatal("moving pointer across inter-card gap collapsed the stack")
			}

			// Dismissing the front card via its action button reflows remaining two cards and keeps stack expanded under pointer.
			if err := tt.Click("Retry"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(500 * time.Millisecond)
			if tt.HasText("Payment declined") || closes != 2 {
				t.Fatalf("front card should be dismissed: closes=%d", closes)
			}
			rMidAfter, _ := tt.Find("Storage at 92%")
			tt.Move(rMidAfter.X+20, rMidAfter.Y+8)
			tt.Advance(300 * time.Millisecond)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open profile"); !ok {
				t.Fatal("remaining stack should stay expanded while hovered after dismissal")
			}

			// Moving pointer away collapses the remaining two cards back into a folded stack.
			tt.Move(12, awayY)
			tt.Advance(500 * time.Millisecond)
			if _, ok := tt.AccessByRole(ui.RoleButton, "Open profile"); ok {
				t.Fatal("stack should refold after pointer leaves and no control has focus")
			}
		})
	}
}

func TestCollapsibleStackKeyboardFocusHandoffAndPause(t *testing.T) {
	var state notification.NotificationState
	actions := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		button.Button(c, "Trigger", button.ButtonOptions{Style: button.ButtonStyle{ReduceMotion: true}}).OnClick(func() {
			state.Show(c, notification.NotificationOptions{
				ID:             "back",
				Title:          "Older notice",
				Action:         "Review",
				Duration:       time.Second,
				NoPauseOnHover: true,
				OnAction:       func() { actions++ },
			})
			state.Show(c, notification.NotificationOptions{
				ID:             "front",
				Title:          "Newest notice",
				Action:         "Open",
				Duration:       time.Second,
				NoPauseOnHover: true,
				OnAction:       func() { actions += 10 },
			})
		})
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{
			Stack:     notification.NotificationStackCollapsible,
			Placement: notification.NotificationBottomEnd,
		})
	}, 640, 420)

	if err := tt.Click("Trigger"); err != nil {
		t.Fatal(err)
	}
	tt.Move(8, 20)
	tt.Advance(400 * time.Millisecond)

	// Tabbing from Trigger enters the frontmost notice's Action button and expands the stack.
	tt.Key(0, ui.KeyTab)
	tt.Advance(400 * time.Millisecond)
	if a, ok := tt.AccessByRole(ui.RoleButton, "Open"); !ok || !a.Focused {
		t.Fatalf("expected front notice action to receive Tab focus: ok=%v %+v", ok, a)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Review"); !ok {
		t.Fatal("keyboard focus inside stack must expand deeper notices")
	}

	// Keyboard focus must pause even NoPauseOnHover notices.
	tt.Advance(2 * time.Second)
	if !tt.HasText("Newest notice") || !tt.HasText("Older notice") {
		t.Fatal("keyboard focus must pause all notices even with NoPauseOnHover")
	}

	// Dismissing the focused front notice with Escape hands focus to the remaining notice's Action button.
	tt.Key(0, ui.KeyEscape)
	tt.Advance(400 * time.Millisecond)
	if tt.HasText("Newest notice") {
		t.Fatal("Escape should dismiss focused front notice")
	}
	if a, ok := tt.AccessByRole(ui.RoleButton, "Review"); !ok || !a.Focused {
		t.Fatalf("closing focused notice should hand focus to remaining notice control: ok=%v %+v", ok, a)
	}

	// Pressing Enter activates the newly focused notice's action and dismisses the last card cleanly.
	tt.Key(0, ui.KeyEnter)
	tt.Advance(400 * time.Millisecond)
	if tt.HasText("Older notice") || actions != 1 {
		t.Fatalf("expected remaining action to fire once: actions=%d", actions)
	}
}

func TestCollapsibleStackSameIDUpdateCountdownAndIdleSettle(t *testing.T) {
	var state notification.NotificationState
	builds, closes := 0, 0
	seed, morph := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		if seed {
			seed = false
			state.Show(c, notification.NotificationOptions{
				ID:           "bg",
				Title:        "Background sync",
				Description:  "Paused on hover.",
				Duration:     1200 * time.Millisecond,
				ShowProgress: true,
				OnClose:      func() { closes++ },
			})
			state.Show(c, notification.NotificationOptions{
				ID:          "job",
				Title:       "Indexing release notes",
				Description: "Preparing searchable archive across 14 packages.",
				Tone:        notification.NotificationInfo,
				Action:      "Details",
				Duration:    -1,
				OnClose:     func() { closes++ },
			})
		}
		if morph {
			morph = false
			state.Show(c, notification.NotificationOptions{
				ID:             "job",
				Title:          "Archive ready",
				Description:    "All 14 packages indexed.",
				Tone:           notification.NotificationSuccess,
				Duration:       time.Second,
				ShowProgress:   true,
				NoPauseOnHover: true,
				OnClose:        func() { closes++ },
			})
		}
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceDark, OverlayOpacity: .85})
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{
			Stack:      notification.NotificationStackCollapsible,
			Placement:  notification.NotificationTopEnd,
			Appearance: app,
		})
	}, 640, 420)

	tt.Move(10, 400)
	tt.Advance(400 * time.Millisecond)

	// Same-ID update replaces copy, removes Action, starts 1s hover-independent timer, without calling OnClose.
	morph = true
	tt.Frame()
	if closes != 0 || !tt.HasText("Archive ready") || tt.HasText("Indexing release notes") {
		t.Fatalf("same-ID update failed in collapsible stack: closes=%d", closes)
	}

	// Hover the stack: "bg" pauses on hover, while "job" (NoPauseOnHover) continues counting and expires!
	front, _ := tt.Find("Archive ready")
	tt.Move(front.X+20, front.Y+10)
	tt.Advance(1400 * time.Millisecond)
	if tt.HasText("Archive ready") || !tt.HasText("Background sync") || closes != 1 {
		t.Fatalf("hover policy mismatch in expanded collapsible stack: closes=%d", closes)
	}

	// Leave stack so "bg" finishes remaining time and verify zero idle rebuilds once empty.
	tt.Move(10, 400)
	tt.Advance(2 * time.Second)
	if tt.HasText("Background sync") || closes != 2 {
		t.Fatalf("expected second notice to expire after pointer leave: closes=%d", closes)
	}
	tt.Advance(500 * time.Millisecond)
	settledBuilds := builds
	tt.Advance(2 * time.Second)
	if builds != settledBuilds {
		t.Fatalf("empty collapsible stack must not rebuild when idle: before=%d after=%d", settledBuilds, builds)
	}
}

func TestCollapsibleStackSmallViewportAndNativeToastCoexistence(t *testing.T) {
	var state notification.NotificationState
	seed := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		if seed {
			seed = false
			c.Toast("Saved locally")
			state.Show(c, notification.NotificationOptions{
				ID:          "long",
				Title:       " Configuration snapshot exported",
				Description: "Wrapped multi-line copy stays reachable inside compact windows without clipping the close control.",
				Action:      "Open folder",
				Duration:    -1,
			})
		}
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{
			Stack:     notification.NotificationStackCollapsible,
			Placement: notification.NotificationTopEnd,
		})
	}, 320, 180)

	tt.Advance(400 * time.Millisecond)
	r, ok := tt.Find("Open folder")
	if !ok || r.X < 0 || r.X+r.W > 320 {
		t.Fatalf("front card control clipped horizontally in 320x180 window: ok=%v %+v", ok, r)
	}
	tt.Move(r.X+4, r.Y+4)
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("Saved locally") {
		t.Fatal("native c.Toast notice should share collapsible viewport")
	}
}

func TestViewportMarginOffsetsAndFits(t *testing.T) {
	for _, mode := range []notification.NotificationStackMode{notification.NotificationStackExpanded, notification.NotificationStackCollapsible} {
		var state notification.NotificationState
		var margin notification.NotificationInsets
		seed := true
		var viewport ui.Handle
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			if seed {
				seed = false
				state.Show(c, notification.NotificationOptions{Title: "Margin notice", Action: "Review", Duration: -1})
			}
			notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{Stack: mode, Margin: margin}).Bind(&viewport)
		}, 320, 240)
		tt.Advance(400 * time.Millisecond)
		before, _ := tt.Find("Review")
		margin = notification.NotificationInsets{Top: 52, Right: 20, Bottom: 10, Left: 8}
		tt.Frame()
		tt.Advance(400 * time.Millisecond)
		after, ok := tt.Find("Review")
		if !ok || after.Y-before.Y != 52 || after.X < 24 || after.X+after.W > 284 || after.Y+after.H > 214 {
			t.Fatalf("mode %v: margin offset or bounds incorrect: before=%+v after=%+v", mode, before, after)
		}
	}
}
