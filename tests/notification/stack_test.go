package notification_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCollapsibleStackFoldExpandGapAndDismiss(t *testing.T) {
	for _, placement := range []notification.Placement{
		notification.NotificationTopEnd,
		notification.NotificationBottomEnd,
	} {
		name := "top-end"
		if placement == notification.NotificationBottomEnd {
			name = "bottom-end"
		}
		t.Run(name, func(t *testing.T) {
			var state notification.State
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
						state.Show(c, notification.Options{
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

func TestExpandedStackLastCardExitsAndReopens(t *testing.T) {
	const title = "Export ready"
	var state notification.State
	show, closeNotice := false, false
	closes := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		if show {
			show = false
			state.Show(c, notification.Options{ID: "export", Title: title, Duration: -1, OnClose: func() { closes++ }})
		}
		if closeNotice {
			closeNotice = false
			state.Dismiss(c, "export")
		}
		notification.NotificationViewport(c, &state)
	}, 640, 480)
	px, py := 600, 42
	background := tt.Image().RGBAAt(px, py)
	show = true
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText(title) || tt.Image().RGBAAt(px, py) == background {
		t.Fatal("notice did not paint before dismissal")
	}
	closeNotice = true
	tt.Frame()
	tt.Advance(45 * time.Millisecond)
	if closes != 1 || tt.HasText(title) || tt.Image().RGBAAt(px, py) == background {
		t.Fatalf("last card should be inert while its exit still paints: closes=%d live=%t painted=%t", closes, tt.HasText(title), tt.Image().RGBAAt(px, py) != background)
	}
	show = true
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText(title) || closes != 1 || tt.FramePending() {
		t.Fatalf("reopened ID failed to settle independently: closes=%d live=%t pending=%t", closes, tt.HasText(title), tt.FramePending())
	}
}

func TestCollapsibleStackKeyboardFocusHandoffAndPause(t *testing.T) {
	var state notification.State
	actions := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		button.Button(c, "Trigger", button.Options{Style: button.Style{ReduceMotion: true}}).OnClick(func() {
			state.Show(c, notification.Options{
				ID:             "back",
				Title:          "Older notice",
				Action:         "Review",
				Duration:       time.Second,
				NoPauseOnHover: true,
				OnAction:       func() { actions++ },
			})
			state.Show(c, notification.Options{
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
	var state notification.State
	builds, closes := 0, 0
	seed, morph := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		if seed {
			seed = false
			state.Show(c, notification.Options{
				ID:           "bg",
				Title:        "Background sync",
				Description:  "Paused on hover.",
				Duration:     1200 * time.Millisecond,
				ShowProgress: true,
				OnClose:      func() { closes++ },
			})
			state.Show(c, notification.Options{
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
			state.Show(c, notification.Options{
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
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{
			Stack:     notification.NotificationStackCollapsible,
			Placement: notification.NotificationTopEnd,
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
	var state notification.State
	seed := true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		if seed {
			seed = false
			c.Toast("Saved locally")
			state.Show(c, notification.Options{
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
		var state notification.State
		var margin notification.NotificationInsets
		seed := true
		var viewport ui.Handle
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(theme.Theme(false))
			if seed {
				seed = false
				state.Show(c, notification.Options{Title: "Margin notice", Action: "Review", Duration: -1})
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

func TestCollapsibleStackRemountAndIdle(t *testing.T) {
	var state notification.State
	mounted, seed := true, true
	builds, closes := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if seed {
			seed = false
			state.Show(c, notification.Options{ID: "transient", Title: "Transient", Duration: time.Second, ShowProgress: true, OnClose: func() { closes++ }})
			state.Show(c, notification.Options{ID: "persistent", Title: "Persistent", Action: "Inspect", Duration: -1})
		}
		if mounted {
			notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{Stack: notification.NotificationStackCollapsible})
		}
	}, 500, 320)
	tt.Move(2, 300)
	tt.Advance(300 * time.Millisecond)
	mounted = false
	tt.Frame()
	tt.Advance(2 * time.Second)
	mounted = true
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if tt.HasText("Transient") || !tt.HasText("Persistent") || closes != 1 {
		t.Fatalf("remount should reconcile elapsed time and preserve persistent notices: closes=%d", closes)
	}
	before := builds
	tt.Advance(time.Second)
	if builds != before || tt.FramePending() {
		t.Fatalf("persistent stack did not settle after remount: builds %d -> %d", before, builds)
	}
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Inspect") {
		t.Fatal("remounted persistent notice lost keyboard access")
	}
}

func TestCollapsibleStackRemountDoesNotRestoreDismissedFocus(t *testing.T) {
	var state notification.State
	mounted, seed := true, true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Mount").OnClick(func() { mounted = true })
		c.OnShortcut(0, ui.KeyF8, func() { state.Dismiss(c, "newer") })
		if seed {
			seed = false
			state.Show(c, notification.Options{Title: "Older", Duration: -1, Action: "Inspect"})
			state.Show(c, notification.Options{ID: "newer", Title: "Newer", Duration: -1, Action: "Review", OnClose: func() { mounted = false }})
		}
		if mounted {
			notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{Stack: notification.NotificationStackCollapsible})
		}
	}, 500, 320)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Review") {
		t.Fatal("front notice did not receive keyboard focus")
	}
	tt.Key(0, ui.KeyF8)
	if mounted || tt.HasText("Newer") {
		t.Fatal("closing the front notice did not unmount the viewport")
	}
	if err := tt.Click("Mount"); err != nil {
		t.Fatal(err)
	}
	if !mounted || !tt.Focused("Mount") || !tt.HasText("Older") {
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
			show, closeNotice := false, false
			mode := notification.NotificationStackExpanded
			tt := ui.NewTester(func(c *ui.Context) {
				if show {
					show = false
					state.Show(c, notification.Options{ID: "notice", Title: "Ready", Action: "Open", Duration: -1})
				}
				if closeNotice {
					closeNotice = false
					state.Dismiss(c, "notice")
				}
				notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{Stack: mode})
			}, 240, 120)
			tt.SetPreferences(ui.Preferences{ReduceMotion: true})
			for i := 0; i < tc.history; i++ {
				show = true
				tt.Frame()
				closeNotice = true
				tt.Frame()
			}
			// Churn in the non-animated viewport to isolate historical focus
			// registrations from retained exit layers in the measured frames.
			mode = notification.NotificationStackCollapsible
			tt.Frame()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestViewportStateReplacementRetiresOldCountdown(t *testing.T) {
	for _, mode := range []notification.NotificationStackMode{notification.NotificationStackExpanded, notification.NotificationStackCollapsible} {
		var a, b notification.State
		state := &a
		closedA, closedB, actions := 0, 0, 0
		seed := true
		tt := ui.NewTester(func(c *ui.Context) {
			if seed {
				seed = false
				state.Show(c, notification.Options{
					Title: "Old notice", Duration: time.Second, Action: "Old action",
					OnAction: func() { actions++ }, OnClose: func() { closedA++ },
				})
			}
			ui.Button(c, "Start new timer").OnClick(func() {
				b.Show(c, notification.Options{Title: "New notice", Duration: 600 * time.Millisecond, NoPauseOnHover: true, OnClose: func() { closedB++ }})
			})
			notification.NotificationViewportWithOptions(c, state, notification.NotificationViewportOptions{Stack: mode})
		}, 640, 400)
		state = &b
		tt.Frame()
		if closedA != 1 || tt.HasText("Old notice") || tt.HasText("Old action") {
			t.Fatalf("mode %v: old owner was not retired: closes=%d, texts=%v", mode, closedA, tt.Texts())
		}
		if err := tt.Click("Start new timer"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(350 * time.Millisecond)
		if !tt.HasText("New notice") || closedB != 0 {
			t.Fatal("new countdown expired too early")
		}
		tt.Advance(600 * time.Millisecond)
		if tt.HasText("New notice") || closedA != 1 || closedB != 1 || actions != 0 {
			t.Fatalf("countdowns crossed owners: old closes=%d, new closes=%d, actions=%d", closedA, closedB, actions)
		}
	}
}

func TestNotificationNonFiniteMarginsUseDefault(t *testing.T) {
	var state notification.State
	var margin float32
	show := true
	tt := ui.NewTesterWith(func(c *ui.Context) {
		if show {
			show = false
			state.Show(c, notification.Options{Title: "Notice", Duration: -1})
		}
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{
			Margin: notification.NotificationInsets{Top: margin, Right: margin, Bottom: margin, Left: margin},
		})
	}, 640, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	want, ok := tt.Find("Notice")
	if !ok {
		t.Fatal("missing initial notice")
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		margin = float32(v)
		tt.Frame()
		got, ok := tt.Find("Notice")
		if !ok || got != want {
			t.Fatalf("margin %v moved the notice: got %+v want %+v", v, got, want)
		}
	}
}

func TestCountdownDoesNotRepaintOutsideScrollClip(t *testing.T) {
	var state notification.State
	var bottom float32
	paints := 0
	seed := true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(20, 20).Draw(func(p *ui.Painter, _ ui.Rect) {
			paints++
			// Keep this callback in MyGo's partial-paint list without
			// scheduling a repaint during the assertion interval.
			p.After(time.Hour)
		})
		if seed {
			seed = false
			state.Show(c, notification.Options{
				Title: "Clipped countdown", Duration: 5 * time.Second, ShowProgress: true, NoPauseOnHover: true,
			})
		}
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{
			Margin: notification.NotificationInsets{Bottom: bottom},
		})
	}, 640, 400)
	tt.Advance(400 * time.Millisecond)
	card, ok := tt.AccessByRole(ui.RoleStatus, "")
	if !ok {
		t.Fatal("missing countdown card")
	}
	// The 2.5 DIP strip ends at the card's 1 DIP border. Put the
	// viewport bottom one DIP above the top of the strip.
	barTop := card.Bounds.Y + card.Bounds.H - 1 - 2.5
	bottom = 400 - 2 - (barTop - 1)
	tt.Frame()
	if !tt.HasText("Clipped countdown") {
		t.Fatal("clip fixture hid the whole card")
	}
	// Allow the last already-scheduled paint to run.
	tt.Advance(70 * time.Millisecond)
	before := paints
	tt.Advance(150 * time.Millisecond)
	if paints != before {
		t.Fatalf("off-clip countdown requested %d extra paints", paints-before)
	}
	bottom -= 2
	tt.Frame()
	before = paints
	tt.Advance(150 * time.Millisecond)
	if paints == before {
		t.Fatal("partially visible countdown failed to repaint")
	}
}

func TestNotificationViewportToggleReduceMotionMidRunAndButtons(t *testing.T) {
	var state notification.State
	reduceMotion := false
	sent := false
	tt := ui.NewTester(func(c *ui.Context) {
		if !sent {
			sent = true
			state.Show(c, notification.Options{
				ID:       "n-rm",
				Title:    "Build finished",
				Action:   "Inspect",
				Duration: -1,
			})
		}
		notification.NotificationViewportWithOptions(c, &state, notification.NotificationViewportOptions{
			ReduceMotion: reduceMotion,
		})
	}, 640, 400)
	tt.SetLocale("en")
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Build finished") {
		t.Fatal("missing initial toast")
	}

	// Switching ReduceMotion from false to true while mounted must not trigger
	// an exit ghost on the scroll container or card.
	reduceMotion = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("toggling ReduceMotion=true mid-run scheduled unexpected toast exit animation")
	}
	if !tt.HasText("Build finished") {
		t.Fatal("mounted toast disappeared after toggling ReduceMotion=true")
	}

	// Pressing the toast Action button under ReduceMotion=true must not schedule
	// button press animation frames.
	actBtn, ok := tt.AccessByRole(ui.RoleButton, "Inspect")
	if !ok {
		t.Fatal("missing toast Action button")
	}
	tt.Press(actBtn.Bounds.X+actBtn.Bounds.W/2, actBtn.Bounds.Y+actBtn.Bounds.H/2)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("toast Action button press animated despite NotificationViewportOptions.ReduceMotion=true")
	}
	// Release outside the Action button so the toast remains open for the Close check.
	tt.Release(4, 4)
	tt.Frame()

	// Dismissing under ReduceMotion=true must also clear immediately without exit ghosts.
	closeBtn, ok := tt.AccessByRole(ui.RoleButton, "Close notification")
	if !ok {
		t.Fatal("missing toast Close button")
	}
	tt.Press(closeBtn.Bounds.X+closeBtn.Bounds.W/2, closeBtn.Bounds.Y+closeBtn.Bounds.H/2)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("toast Close button press animated despite NotificationViewportOptions.ReduceMotion=true")
	}
	tt.Release(closeBtn.Bounds.X+closeBtn.Bounds.W/2, closeBtn.Bounds.Y+closeBtn.Bounds.H/2)
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("dismissing toast under ReduceMotion=true scheduled exit animation")
	}
	if tt.HasText("Build finished") {
		t.Fatal("dismissed toast remained visible under ReduceMotion=true")
	}
}
