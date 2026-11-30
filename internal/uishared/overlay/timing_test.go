package overlay

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLeaveGraceLifecycleAndScheduling(t *testing.T) {
	var grace LeaveGrace
	held := true
	open := true
	delay := HoverPanelCloseDelay

	tt := ui.NewTester(func(c *ui.Context) {
		if !open {
			return
		}
		if held {
			grace.Reset()
			return
		}
		if !grace.Hold(c, c.Now(), delay) {
			open = false
		}
	}, 200, 120)

	if grace.Active() || !open {
		t.Fatalf("expected inactive grace while held: active=%v open=%v", grace.Active(), open)
	}

	// Leaving starts the grace countdown and keeps open until the deadline.
	held = false
	tt.Frame()
	if !open || !grace.Active() {
		t.Fatalf("expected active grace on leave: active=%v open=%v", grace.Active(), open)
	}

	tt.Advance(delay - 10*time.Millisecond)
	if !open || !grace.Active() {
		t.Fatalf("expired before delay: active=%v open=%v", grace.Active(), open)
	}

	// Returning before expiry resets the countdown cleanly.
	held = true
	tt.Frame()
	if !open || grace.Active() {
		t.Fatalf("reentry did not reset grace: active=%v open=%v", grace.Active(), open)
	}
	tt.Advance(delay * 2)
	if !open || tt.FramePending() {
		t.Fatalf("reentered state unexpectedly closed or kept frames pending: open=%v pending=%v", open, tt.FramePending())
	}

	// Leaving for the full duration closes on deadline and stops scheduling frames.
	held = false
	tt.Frame()
	tt.Advance(delay - time.Millisecond)
	if !open {
		t.Fatal("closed 1ms early")
	}
	tt.Advance(2 * time.Millisecond)
	if open || grace.Active() {
		t.Fatalf("did not close cleanly at deadline: active=%v open=%v", grace.Active(), open)
	}
	if tt.FramePending() {
		t.Fatal("settled close left a frame pending")
	}
}

func TestLeaveGraceZeroAndNegativeDelay(t *testing.T) {
	now := time.Unix(100, 0)
	var g LeaveGrace
	if g.Hold(nil, now, 0) || g.Active() {
		t.Fatal("zero delay should expire immediately")
	}
	if g.Hold(nil, now, -10*time.Millisecond) || g.Active() {
		t.Fatal("negative delay should expire immediately")
	}
	if g.Expired(now, HoverPreviewCloseDelay) {
		t.Fatal("inactive grace reported expired")
	}
	if !g.Hold(nil, now, HoverPreviewCloseDelay) {
		t.Fatal("positive delay should hold")
	}
	if g.Expired(now.Add(HoverPreviewCloseDelay-time.Millisecond), HoverPreviewCloseDelay) {
		t.Fatal("reported expired before delay")
	}
	if !g.Expired(now.Add(HoverPreviewCloseDelay), HoverPreviewCloseDelay) {
		t.Fatal("did not report expired at delay")
	}
}

func TestUnifiedTimingHierarchy(t *testing.T) {
	if HoverPreviewCloseDelay >= HoverPanelCloseDelay {
		t.Fatalf("read-only preview grace (%v) must be shorter than enterable panel grace (%v)",
			HoverPreviewCloseDelay, HoverPanelCloseDelay)
	}
	if HoverOpenDelay <= 0 || HoverWarmWindow <= HoverOpenDelay || ExitDuration <= 0 {
		t.Fatalf("unexpected timing baseline: open=%v warm=%v exit=%v",
			HoverOpenDelay, HoverWarmWindow, ExitDuration)
	}
	if HoverSlowOpenDelay <= HoverOpenDelay || HoverSlowWarmDelay <= 0 || HoverSlowWarmDelay >= HoverOpenDelay {
		t.Fatalf("unexpected slow hover timing: slowOpen=%v slowWarm=%v open=%v",
			HoverSlowOpenDelay, HoverSlowWarmDelay, HoverOpenDelay)
	}
	if HoverSwapDuration <= 0 || HoverSwapDuration >= HoverWarmEnterDuration || ActionRevealDuration <= 0 {
		t.Fatalf("unexpected reveal/handoff durations: swap=%v warmEnter=%v reveal=%v",
			HoverSwapDuration, HoverWarmEnterDuration, ActionRevealDuration)
	}
	if EnterEase == nil {
		t.Fatal("EnterEase must be initialized")
	}
}

func TestHoverDwellLifecycleAndScheduling(t *testing.T) {
	var dwell HoverDwell
	hovered := false
	open := false
	builds := 0

	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		if open {
			return
		}
		if !hovered {
			dwell.Reset()
			return
		}
		if dwell.Ready(c, c.Now(), HoverOpenDelay) {
			open = true
		}
	}, 200, 120)

	if dwell.Active() || open {
		t.Fatalf("expected idle dwell: active=%v open=%v", dwell.Active(), open)
	}

	// Hovering arms dwell and waits for HoverOpenDelay.
	hovered = true
	tt.Frame()
	if open || !dwell.Active() {
		t.Fatalf("expected armed dwell on hover: active=%v open=%v", dwell.Active(), open)
	}
	tt.Advance(HoverOpenDelay - 10*time.Millisecond)
	if open || !dwell.Active() {
		t.Fatalf("opened early before HoverOpenDelay: active=%v open=%v", dwell.Active(), open)
	}

	// Leaving cancels the dwell and produces zero spurious wakeups past the old deadline.
	hovered = false
	tt.Frame()
	if open || dwell.Active() || tt.FramePending() {
		t.Fatalf("leave did not reset dwell cleanly: active=%v open=%v pending=%v", dwell.Active(), open, tt.FramePending())
	}
	afterLeave := builds
	tt.Advance(HoverOpenDelay + 50*time.Millisecond)
	if builds != afterLeave || open || dwell.Active() || tt.FramePending() {
		t.Fatalf("cancelled dwell fired spurious wakeups: builds %d -> %d open=%v active=%v pending=%v",
			afterLeave, builds, open, dwell.Active(), tt.FramePending())
	}

	// Re-entering and waiting the full HoverOpenDelay opens cleanly with zero pending frames.
	hovered = true
	tt.Frame()
	tt.Advance(HoverOpenDelay - time.Millisecond)
	if open {
		t.Fatal("opened 1ms early")
	}
	tt.Advance(2 * time.Millisecond)
	if !open || dwell.Active() || tt.FramePending() {
		t.Fatalf("did not open cleanly at deadline: active=%v open=%v pending=%v", dwell.Active(), open, tt.FramePending())
	}
}

func TestHoverDwellReadyOnCancelsOnSameBuildRouteHide(t *testing.T) {
	var dwell HoverDwell
	hovered := false
	hidden := false
	opened := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Hidden(hidden).Children(func() {
			anchor := ui.Button(c, "Anchor")
			if !hovered {
				dwell.Reset()
				return
			}
			if dwell.ReadyOn(c, anchor, HoverOpenDelay) {
				opened++
			}
		})
	}, 240, 120)

	hovered = true
	tt.Frame()
	tt.Advance(HoverOpenDelay - 10*time.Millisecond)
	if opened != 0 {
		t.Fatalf("opened early: %d", opened)
	}
	// Hide the route before the deadline matures; ConfirmAnchor must cancel silently.
	hidden = true
	tt.Advance(30 * time.Millisecond)
	if opened != 0 || dwell.Active() || tt.FramePending() {
		t.Fatalf("same-build route hide still committed open: opened=%d active=%v pending=%v",
			opened, dwell.Active(), tt.FramePending())
	}

	// Restoring visibility allows a fresh dwell to confirm and open cleanly.
	hidden = false
	hovered = false
	tt.Frame()
	hovered = true
	tt.Frame()
	tt.Advance(HoverOpenDelay + time.Millisecond)
	if opened != 1 || dwell.Active() {
		t.Fatalf("visible anchor did not confirm and open: opened=%d active=%v", opened, dwell.Active())
	}
}

func TestHoverDwellReadyOnOpensOnTimeDuringConcurrentAnimation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		paintRep bool
	}{
		{name: "view-animation", paintRep: false},
		{name: "paint-animation", paintRep: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var dwell HoverDwell
			hovered := false
			opened := 0

			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Children(func() {
					if tc.paintRep {
						ui.Box(c).Size(16, 16).Draw(func(p *ui.Painter, _ ui.Rect) {
							p.AnimationFrame()
						})
					} else {
						c.AnimationFrame()
					}
					anchor := ui.Button(c, "Anchor")
					if !hovered {
						dwell.Reset()
						return
					}
					if dwell.ReadyOn(c, anchor, HoverOpenDelay) {
						opened++
					}
				})
			}, 240, 120)

			hovered = true
			tt.Frame()
			tt.Advance(HoverOpenDelay + time.Millisecond)
			if opened != 1 || dwell.Active() {
				t.Fatalf("confirm delayed past HoverOpenDelay+1ms during concurrent %s: opened=%d active=%v",
					tc.name, opened, dwell.Active())
			}
		})
	}
}

func TestHoverDwellZeroAndNegativeDelay(t *testing.T) {
	now := time.Unix(200, 0)
	var d HoverDwell
	if !d.Ready(nil, now, 0) || d.Active() {
		t.Fatal("zero delay should be ready immediately")
	}
	if !d.Ready(nil, now, -5*time.Millisecond) || d.Active() {
		t.Fatal("negative delay should be ready immediately")
	}
	if d.Ready(nil, now, HoverOpenDelay) || !d.Active() {
		t.Fatal("positive delay should wait and remain active")
	}
	if !d.Ready(nil, now.Add(HoverOpenDelay), HoverOpenDelay) || d.Active() {
		t.Fatal("should become ready and inactive at deadline")
	}
}

func TestApplyActionRevealHoverFocusDisabledAndReducedMotion(t *testing.T) {
	disabled := false
	reduced := false
	ignoreWhenHidden := false
	visible := false
	calls := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(12).Children(func() {
			ui.Button(c, "Before")
			row := ui.Row(c).Width(220).Height(32).Padding(0, 8).AlignItems(ui.Center).Disabled(disabled)
			row.Children(func() {
				ui.Text(c, "Item").Grow(1)
				actions := ui.Row(c).Shrink(0)
				actions.Children(func() {
					ui.Button(c, "Inspect").OnClick(func() { calls++ })
				})
				visible = ApplyActionReveal(c, row, actions, ActionRevealOptions{
					IgnoreInputWhenHidden: ignoreWhenHidden,
					ReduceMotion:          reduced,
				})
			})
			ui.Button(c, "After")
		})
	}, 320, 160)

	if visible || tt.FramePending() {
		t.Fatalf("resting action should start hidden without pending frames: visible=%v pending=%v", visible, tt.FramePending())
	}

	// Keyboard Tab reaches resting action directly when IgnoreInputWhenHidden is false.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Inspect") || !visible {
		t.Fatalf("Tab did not focus and reveal action: focused=%v visible=%v", tt.Focused("Inspect"), visible)
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("focused revealed action did not activate: calls=%d", calls)
	}
	tt.Advance(ActionRevealDuration + 20*time.Millisecond)
	if tt.FramePending() {
		t.Fatal("revealed action fade did not settle")
	}

	// Tabbing away hides again and settles under ReduceMotion immediately.
	reduced = true
	tt.Key(0, ui.KeyTab)
	if visible || tt.FramePending() {
		t.Fatalf("ReduceMotion did not snap hidden immediately: visible=%v pending=%v", visible, tt.FramePending())
	}

	// Disabled ancestor suppresses hover reveal cleanly.
	disabled = true
	tt.Frame()
	btn, _ := tt.AccessByRole(ui.RoleButton, "Inspect")
	tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	if visible || tt.FramePending() {
		t.Fatalf("disabled host revealed actions on hover: visible=%v pending=%v", visible, tt.FramePending())
	}

	// WindowHidden snaps an in-flight fade immediately.
	disabled, reduced = false, false
	tt.Move(300, 150)
	tt.Frame()
	tt.Move(btn.Bounds.X+btn.Bounds.W/2, btn.Bounds.Y+btn.Bounds.H/2)
	if !visible {
		t.Fatal("hover did not reveal enabled action")
	}
	tt.SetWindowHidden(true)
	if tt.FramePending() {
		t.Fatal("WindowHidden left reveal fade pending")
	}
}

func TestHoverDelayScalesAndClampsTheNativeWait(t *testing.T) {
	for _, test := range []struct{ native, want time.Duration }{
		{0, 160 * time.Millisecond}, {-1, 80 * time.Millisecond}, {time.Millisecond, 80 * time.Millisecond},
		{300 * time.Millisecond, 80 * time.Millisecond}, {900 * time.Millisecond, 240 * time.Millisecond}, {time.Hour, 320 * time.Millisecond},
	} {
		ui.NewTester(func(c *ui.Context) {
			th := *c.Theme()
			th.TooltipDelay = test.native
			c.SetTheme(&th)
			if got := HoverDelay(c, HoverOpenDelay, 80*time.Millisecond); got != test.want {
				t.Errorf("native delay %s: got %s, want %s", test.native, got, test.want)
			}
		}, 4, 4)
	}
}
