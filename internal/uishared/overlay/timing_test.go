package overlay

import (
	"bytes"
	"runtime"
	"testing"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestLeaveGraceLifecycleAndScheduling(t *testing.T) {
	ui.TakeTurn(t)
	held := ui.NewSignal(true)
	open := ui.NewSignal(true)
	delay := HoverPanelCloseDelay
	var grace *LeaveGrace

	tt := ui.NewTester(func() {
		grace = NewLeaveGrace()
		ui.Watch(func() [2]bool {
			return [2]bool{open.Get(), held.Get()}
		}, func(st, _ [2]bool) {
			if !st[0] {
				grace.Reset()
				return
			}
			if st[1] {
				grace.Reset()
				return
			}
			grace.Start(delay, func() { open.Set(false) })
		})
	}, 200, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if grace.Active() || !open.Peek() || tt.Timers() != 0 {
		t.Fatalf("expected inactive grace while held: active=%v open=%v timers=%d",
			grace.Active(), open.Peek(), tt.Timers())
	}

	// Leaving starts the grace countdown and keeps open until the deadline.
	held.Set(false)
	tt.Frame()
	if !open.Peek() || !grace.Active() || tt.Timers() == 0 {
		t.Fatalf("expected active grace on leave: active=%v open=%v timers=%d",
			grace.Active(), open.Peek(), tt.Timers())
	}

	tt.Advance(delay - 50*time.Millisecond)
	if !open.Peek() || !grace.Active() {
		t.Fatalf("expired before delay: active=%v open=%v", grace.Active(), open.Peek())
	}

	// Returning before expiry cancels the timer cleanly.
	held.Set(true)
	tt.Frame()
	if !open.Peek() || grace.Active() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("reentry did not reset grace cleanly: active=%v open=%v timers=%d frameReq=%v",
			grace.Active(), open.Peek(), tt.Timers(), tt.FrameRequested())
	}
	tt.Advance(delay * 2)
	if !open.Peek() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("reentered state unexpectedly closed or left timers: open=%v timers=%d frameReq=%v",
			open.Peek(), tt.Timers(), tt.FrameRequested())
	}

	// Leaving for the full duration closes on deadline and leaves zero timers/frames.
	held.Set(false)
	tt.Advance(delay - 20*time.Millisecond)
	if !open.Peek() {
		t.Fatal("closed early")
	}
	tt.Advance(30 * time.Millisecond)
	if open.Peek() || grace.Active() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("did not close cleanly at deadline: active=%v open=%v timers=%d frameReq=%v",
			grace.Active(), open.Peek(), tt.Timers(), tt.FrameRequested())
	}
}

func TestLeaveGraceZeroAndNegativeDelay(t *testing.T) {
	now := time.Unix(100, 0)
	var g LeaveGrace
	if g.Hold(now, 0) || g.Active() {
		t.Fatal("zero delay should expire immediately")
	}
	if g.Hold(now, -10*time.Millisecond) || g.Active() {
		t.Fatal("negative delay should expire immediately")
	}
	if !g.Hold(now, HoverPreviewCloseDelay) || !g.Hold(now.Add(HoverPreviewCloseDelay-time.Millisecond), HoverPreviewCloseDelay) {
		t.Fatal("grace ended early")
	}
	if g.Hold(now.Add(HoverPreviewCloseDelay), HoverPreviewCloseDelay) || g.Active() {
		t.Fatal("grace did not expire at deadline")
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
	ui.TakeTurn(t)
	hovered := ui.NewSignal(false)
	open := ui.NewSignal(false)
	var dwell *HoverDwell
	fires := 0

	tt := ui.NewTester(func() {
		// Interactive hover dwell must NOT collapse to 0ms under ReduceMotion.
		motion.Adopt(motion.Policy{ReduceMotion: true})
		dwell = NewHoverDwell()
		ui.Watch(func() [2]bool {
			return [2]bool{open.Get(), hovered.Get()}
		}, func(st, _ [2]bool) {
			if st[0] {
				return
			}
			if !st[1] {
				dwell.Reset()
				return
			}
			dwell.Start(HoverOpenDelay, func() {
				fires++
				open.Set(true)
			})
		})
	}, 200, 120)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if dwell.Active() || open.Peek() || tt.Timers() != 0 {
		t.Fatalf("expected idle dwell: active=%v open=%v timers=%d", dwell.Active(), open.Peek(), tt.Timers())
	}

	// Hovering arms dwell and waits for HoverOpenDelay even with ReduceMotion active.
	hovered.Set(true)
	tt.Frame()
	if open.Peek() || !dwell.Active() || tt.Timers() == 0 {
		t.Fatalf("expected armed dwell on hover: active=%v open=%v timers=%d", dwell.Active(), open.Peek(), tt.Timers())
	}
	tt.Advance(HoverOpenDelay - 50*time.Millisecond)
	if open.Peek() || !dwell.Active() {
		t.Fatalf("opened early before HoverOpenDelay: active=%v open=%v", dwell.Active(), open.Peek())
	}

	// Leaving cancels the dwell and produces zero spurious wakeups past the old deadline.
	hovered.Set(false)
	tt.Frame()
	if open.Peek() || dwell.Active() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("leave did not reset dwell cleanly: active=%v open=%v timers=%d frameReq=%v",
			dwell.Active(), open.Peek(), tt.Timers(), tt.FrameRequested())
	}
	tt.Advance(HoverOpenDelay + 50*time.Millisecond)
	if fires != 0 || open.Peek() || dwell.Active() || tt.Timers() != 0 {
		t.Fatalf("canceled dwell fired spurious wakeup: fires=%d open=%v active=%v timers=%d",
			fires, open.Peek(), dwell.Active(), tt.Timers())
	}

	// Re-entering and waiting the full HoverOpenDelay opens cleanly with zero pending timers/frames.
	hovered.Set(true)
	tt.Advance(HoverOpenDelay - 20*time.Millisecond)
	if open.Peek() {
		t.Fatal("opened early")
	}
	tt.Advance(30 * time.Millisecond)
	if !open.Peek() || dwell.Active() || tt.Timers() != 0 || tt.FrameRequested() {
		t.Fatalf("did not open cleanly at deadline: active=%v open=%v timers=%d frameReq=%v",
			dwell.Active(), open.Peek(), tt.Timers(), tt.FrameRequested())
	}
}

func TestHoverDwellStartOnCancelsImmediatelyBeforeDeadline(t *testing.T) {
	for _, cause := range []string{"hidden", "disabled-paint", "disabled-sync", "unmounted"} {
		t.Run(cause, func(t *testing.T) {
			ui.TakeTurn(t)
			hovered := ui.NewSignal(false)
			unavailable := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			var dwell *HoverDwell
			var anchor ui.Element
			var winCtx *ui.Context
			opened := 0

			tt := ui.NewTester(func() {
				winCtx = ui.Current()
				dwell = NewHoverDwell()
				route := ui.Column()
				if cause == "hidden" {
					route.Hidden(unavailable)
				}
				if cause == "disabled-paint" || cause == "disabled-sync" {
					route.Disabled(unavailable)
				}
				route.Children(func() {
					ui.Show(mounted, func() {
						anchor = BindAnchorLifecycle(ui.Button("Anchor"))
					})
				})
				var opts HoverDwellOptions
				if cause == "disabled-sync" {
					opts.Disabled = unavailable
				}
				ui.Watch(hovered.Get, func(in, _ bool) {
					if !in {
						dwell.Reset()
						return
					}
					dwell.StartOnWith(anchor, HoverOpenDelay, opts, func() { opened++ })
				})
			}, 240, 120)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			hovered.Set(true)
			tt.Frame()
			if tt.Timers() == 0 {
				t.Fatal("expected active dwell timer before deadline")
			}

			// Trigger hide/disable/unmount WELL BEFORE HoverOpenDelay expires (16ms << 160ms).
			if cause == "unmounted" {
				mounted.Set(false)
			} else {
				unavailable.Set(true)
			}
			tt.Frame()
			tt.Frame()
			// Assert timer is ALREADY canceled BEFORE the 160ms deadline arrives!
			if tt.Timers() != 0 || dwell.Active() || opened != 0 {
				t.Fatalf("%s did not cancel dwell timer before deadline: timers=%d active=%v opened=%d",
					cause, tt.Timers(), dwell.Active(), opened)
			}
			if got := probeCountFor(winCtx); got != 0 {
				t.Fatalf("%s left dangling probe count=%d, want 0", cause, got)
			}

			// Advancing past the old deadline must produce zero openings.
			tt.Advance(HoverOpenDelay + 40*time.Millisecond)
			if opened != 0 || tt.Timers() != 0 || tt.FrameRequested() {
				t.Fatalf("%s opened after cancellation: opened=%d timers=%d frameReq=%v",
					cause, opened, tt.Timers(), tt.FrameRequested())
			}

			// Restoring availability allows a fresh dwell to confirm and open cleanly.
			if cause == "unmounted" {
				mounted.Set(true)
			} else {
				unavailable.Set(false)
			}
			hovered.Set(false)
			tt.Frame()
			tt.Frame()
			hovered.Set(true)
			tt.Advance(HoverOpenDelay + 40*time.Millisecond)
			if opened != 1 || dwell.Active() || tt.Timers() != 0 {
				t.Fatalf("%s restored anchor did not open: opened=%d active=%v timers=%d",
					cause, opened, dwell.Active(), tt.Timers())
			}
		})
	}
}

func TestHoverDwellConfirmAnchorSurvivesDelayedPaintBeyondOneMillisecond(t *testing.T) {
	ui.TakeTurn(t)
	var dwell *HoverDwell
	var anchor ui.Element
	var winCtx *ui.Context
	opened := 0
	earlyTimerFired := false

	tt := ui.NewTester(func() {
		winCtx = ui.Current()
		dwell = NewHoverDwell()
		anchor = ui.Button("Anchor").Style(s.Width(80), s.Height(28))
	}, 200, 100)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Schedule ConfirmAnchor alongside a 2ms timer (reproducing a 60Hz refresh
	// where >1ms elapses BEFORE the next display frame paints).
	var otherFired time.Time
	winCtx.Post(func() {
		dwell.ConfirmAnchorWith(anchor, HoverDwellOptions{}, func() { opened++ })
		// ConfirmAnchor must NOT arm a 1ms wall-clock timeout timer.
		if tt.Timers() != 0 {
			t.Errorf("ConfirmAnchor scheduled %d wall-clock timers, want 0", tt.Timers())
		}
		winCtx.After(2*time.Millisecond, func() {
			earlyTimerFired = true
			otherFired = winCtx.Now()
		})
	})

	// Advance 10ms so the 2ms timer fires well before a 16ms 60Hz paint interval.
	tt.Advance(10 * time.Millisecond)
	_ = otherFired
	if !earlyTimerFired {
		t.Fatal("expected 2ms timer to fire before confirmation finished")
	}
	// Run one frame to drain posted onReady after the paint confirmation.
	tt.Frame()
	if opened != 1 || dwell.Active() || tt.Timers() != 0 {
		t.Fatalf("visible anchor was falsely suppressed by delayed paint: opened=%d active=%v timers=%d",
			opened, dwell.Active(), tt.Timers())
	}
}

func TestHoverDwellLeafAnchorFailsClosedWithoutDisabledReader(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(true)
	trigger := ui.NewSignal(0)
	var dwellNoReader, dwellWithReader *HoverDwell
	var leaf ui.Element
	openedNoReader, openedWithReader := 0, 0

	tt := ui.NewTester(func() {
		dwellNoReader = NewHoverDwell()
		dwellWithReader = NewHoverDwell()
		ui.Column().Disabled(disabled).Children(func() {
			leaf = ui.Text("LeafLabel")
		})
		ui.Watch(trigger.Get, func(n, _ int) {
			if n == 0 {
				return
			}
			dwellNoReader.Reset()
			dwellWithReader.Reset()
			dwellNoReader.StartOn(leaf, HoverOpenDelay, func() { openedNoReader++ })
			dwellWithReader.StartOnWith(leaf, HoverOpenDelay, HoverDwellOptions{
				Disabled: disabled,
			}, func() { openedWithReader++ })
		})
	}, 200, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// While ancestor is disabled: BOTH must fail closed (never open on disabled leaf).
	trigger.Set(1)
	tt.Advance(HoverOpenDelay + 40*time.Millisecond)
	if openedNoReader != 0 || openedWithReader != 0 {
		t.Fatalf("disabled leaf opened preview: noReader=%d withReader=%d", openedNoReader, openedWithReader)
	}

	// Even when enabled, a leaf anchor WITHOUT a Disabled reader still fails closed
	// so it can never silently bypass ancestor disabled checks; WITH a Disabled reader it opens.
	disabled.Set(false)
	tt.Frame()
	trigger.Set(2)
	tt.Advance(HoverOpenDelay + 40*time.Millisecond)
	if openedNoReader != 0 {
		t.Fatalf("leaf anchor without Disabled reader bypassed fail-closed guard: opened=%d", openedNoReader)
	}
	if openedWithReader != 1 {
		t.Fatalf("enabled leaf anchor with Disabled reader did not open: opened=%d", openedWithReader)
	}
}

func TestHoverDwellStartOnOpensOnTimeDuringConcurrentAnimation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		paintRep bool
	}{
		{name: "frame-loop-animation", paintRep: false},
		{name: "paint-animation", paintRep: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			hovered := ui.NewSignal(false)
			var dwell *HoverDwell
			opened := 0

			tt := ui.NewTester(func() {
				dwell = NewHoverDwell()
				ui.Column().Children(func() {
					if tc.paintRep {
						ui.Box().Style(s.Width(16), s.Height(16)).Draw(func(p *ui.Painter, _ ui.Rect) {
							p.AnimationFrame()
						})
					} else {
						ui.OnFrame(func(ui.Frame) bool { return true })
					}
					anchor := ui.Button("Anchor")
					ui.Watch(hovered.Get, func(in, _ bool) {
						if !in {
							dwell.Reset()
							return
						}
						dwell.StartOn(anchor, HoverOpenDelay, func() { opened++ })
					})
				})
			}, 240, 120)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			hovered.Set(true)
			tt.Advance(HoverOpenDelay + 2*time.Millisecond)
			if opened != 1 || dwell.Active() {
				t.Fatalf("confirm delayed during concurrent %s: opened=%d active=%v",
					tc.name, opened, dwell.Active())
			}
		})
	}
}

func TestHoverDwellZeroAndNegativeDelay(t *testing.T) {
	var d HoverDwell
	for _, delay := range []time.Duration{0, -5 * time.Millisecond} {
		opened := 0
		if !d.Start(delay, func() { opened++ }) || d.Active() || opened != 1 {
			t.Errorf("delay %v did not open immediately", delay)
		}
	}
}

func TestHoverHubAndActionRevealCoexistWithNativeOnHoverInBothOrders(t *testing.T) {
	for _, order := range []string{"native-first", "shared-first"} {
		t.Run(order, func(t *testing.T) {
			ui.TakeTurn(t)
			var nativeLog []bool
			var visible ui.Reader[bool]

			tt := ui.NewTester(func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
					hover := NewHoverHub()
					ui.Box().OnHover(hover.Dispatch).Children(func() {
						row := ui.Row().Style(s.Width(200), s.Height(32), s.Align(s.Center))
						if order == "native-first" {
							row.OnHover(func(in bool) { nativeLog = append(nativeLog, in) })
						}
						row.Children(func() {
							ui.Text("Row").Style(s.Grow(1))
							actions := ui.Row().Style(s.NoShrink(true))
							actions.Children(func() {
								ui.Button("Act")
							})
							visible = ApplyActionReveal(row, actions, ActionRevealOptions{
								HoverHub: hover,
							})
						})
						if order == "shared-first" {
							row.OnHover(func(in bool) { nativeLog = append(nativeLog, in) })
						}
					})
				})
			}, 260, 120)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			btn, ok := tt.AccessByRole(ui.RoleButton, "Act")
			if !ok {
				t.Fatal("missing Act button")
			}
			center := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
			tt.MoveTo(center)
			if !visible.Peek() || len(nativeLog) != 1 || !nativeLog[0] {
				t.Fatalf("%s enter: visible=%v nativeLog=%v", order, visible.Peek(), nativeLog)
			}
			tt.MoveTo(ui.Point{X: 250, Y: 110})
			if visible.Peek() || len(nativeLog) != 2 || nativeLog[1] {
				t.Fatalf("%s leave: visible=%v nativeLog=%v", order, visible.Peek(), nativeLog)
			}
		})
	}
}

func TestApplyActionRevealHoverFocusDisabledReducedMotionAndCoexistence(t *testing.T) {
	ui.TakeTurn(t)
	disabled := ui.NewSignal(false)
	reduced := ui.NewSignal(false)
	mounted := ui.NewSignal(true)
	var visible, visibleSecond ui.Reader[bool]
	var winCtx *ui.Context
	calls := 0

	tt := ui.NewTester(func() {
		winCtx = ui.Current()
		ui.Show(mounted, func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
				ui.Button("Before")
				hover := NewHoverHub()
				ui.Box().OnHover(hover.Dispatch).Children(func() {
					row := ui.Row().Style(
						s.Width(220), s.Height(32), s.Padding(0, 8), s.Align(s.Center),
					).Disabled(disabled)
					row.Children(func() {
						ui.Text("Item").Style(s.Grow(1))
						actions := ui.Row().Style(s.NoShrink(true))
						actions.Children(func() {
							ui.Button("Inspect").OnClick(func() { calls++ })
						})
						visible = ApplyActionReveal(row, actions, ActionRevealOptions{
							HoverHub:           hover,
							ReduceMotionReader: reduced,
						})
						// A second action slot sharing the same host coexists cleanly via HoverHub.
						extra := ui.Row().Style(s.NoShrink(true))
						extra.Children(func() {
							ui.Box().Style(s.Width(12), s.Height(12))
						})
						visibleSecond = ApplyActionReveal(row, extra, ActionRevealOptions{
							HoverHub:              hover,
							IgnoreInputWhenHidden: true,
							ReduceMotionReader:    reduced,
						})
					})
				})
				ui.Button("After")
			})
		})
	}, 320, 160)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	if visible.Peek() || visibleSecond.Peek() || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("resting action should start hidden without pending frames: v1=%v v2=%v anim=%v frameReq=%v",
			visible.Peek(), visibleSecond.Peek(), tt.Animating(), tt.FrameRequested())
	}

	// Direct unhovered pointer press on concealed action hits the pointer shield, not Inspect.
	btn, ok := tt.AccessByRole(ui.RoleButton, "Inspect")
	if !ok {
		t.Fatal("missing Inspect button")
	}
	center := ui.Point{X: btn.Bounds.X + btn.Bounds.W/2, Y: btn.Bounds.Y + btn.Bounds.H/2}
	tt.Press(center, 0)
	tt.Release(center)
	if calls != 0 {
		t.Fatalf("concealed action fired on direct unhovered press: calls=%d", calls)
	}
	// Move pointer away and let the reveal settle back to concealed before Tab testing.
	tt.MoveTo(ui.Point{X: 300, Y: 150})
	tt.Advance(ActionRevealDuration + 30*time.Millisecond)
	if visible.Peek() || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("pointer leave did not return actions to resting hidden state: visible=%v anim=%v frameReq=%v",
			visible.Peek(), tt.Animating(), tt.FrameRequested())
	}

	// Keyboard Tab reaches resting action directly when IgnoreInputWhenHidden is false.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Inspect") || !visible.Peek() {
		t.Fatalf("Tab did not focus and reveal action: focused=%v visible=%v", tt.Focused("Inspect"), visible.Peek())
	}
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("focused revealed action did not activate: calls=%d", calls)
	}
	beforeFade := tt.Stats()
	tt.Advance(ActionRevealDuration + 30*time.Millisecond)
	afterFade := tt.Stats()
	if got := afterFade.Made - beforeFade.Made; got != 0 {
		t.Errorf("action reveal opacity fade made %d nodes, want 0", got)
	}
	if got := afterFade.Measured - beforeFade.Measured; got != 0 {
		t.Errorf("action reveal opacity fade measured %d nodes, want 0", got)
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("revealed action fade did not settle")
	}

	// Tabbing away hides again and settles under ReduceMotion immediately.
	reduced.Set(true)
	tt.Key(0, ui.KeyTab)
	if visible.Peek() || tt.Animating() || tt.FrameRequested() {
		t.Fatalf("ReduceMotion did not snap hidden immediately: visible=%v anim=%v frameReq=%v",
			visible.Peek(), tt.Animating(), tt.FrameRequested())
	}

	// Disabled ancestor suppresses hover reveal cleanly.
	disabled.Set(true)
	tt.Frame()
	tt.Frame()
	tt.MoveTo(center)
	if visible.Peek() || visibleSecond.Peek() || tt.Animating() {
		t.Fatalf("disabled host revealed actions on hover: v1=%v v2=%v anim=%v",
			visible.Peek(), visibleSecond.Peek(), tt.Animating())
	}

	// Hover reveals BOTH coexisting slots on enabled host, click activates Inspect,
	// and WindowHidden snaps fade immediately.
	disabled.Set(false)
	reduced.Set(false)
	tt.MoveTo(ui.Point{X: 300, Y: 150})
	tt.Frame()
	tt.Frame()
	tt.MoveTo(center)
	if !visible.Peek() || !visibleSecond.Peek() {
		t.Fatalf("hover did not reveal both coexisting action slots: v1=%v v2=%v",
			visible.Peek(), visibleSecond.Peek())
	}
	if err := tt.Click("Inspect"); err != nil {
		t.Fatalf("hovered revealed action rejected click: %v", err)
	}
	if calls != 2 {
		t.Fatalf("hovered revealed action click count = %d, want 2", calls)
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.Animating() || tt.FrameRequested() {
		t.Fatalf("WindowHidden left reveal fade pending: anim=%v frameReq=%v", tt.Animating(), tt.FrameRequested())
	}

	// Unmounting cleans up all probes immediately.
	mounted.Set(false)
	tt.Frame()
	if got := probeCountFor(winCtx); got != 0 {
		t.Fatalf("probeCountFor after unmount = %d, want 0", got)
	}
}

func TestApplyActionRevealOffscreenSnapsWithoutAnimation(t *testing.T) {
	ui.TakeTurn(t)
	revealed := ui.NewSignal(false)
	var visible ui.Reader[bool]

	tt := ui.NewTester(func() {
		ui.ScrollView().Style(s.Width(200), s.Height(80)).Children(func() {
			// Push the row well below the 80-DIP viewport so actions are offscreen.
			ui.Box().Style(s.Width(180), s.Height(400))
			row := ui.Row().Style(s.Width(180), s.Height(32))
			row.Children(func() {
				ui.Text("Offscreen").Style(s.Grow(1))
				actions := ui.Row().Style(s.NoShrink(true))
				actions.Children(func() {
					ui.Button("HiddenAct")
				})
				visible = ApplyActionReveal(row, actions, ActionRevealOptions{
					RevealedReader: revealed,
				})
			})
		})
	}, 200, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	// Toggling RevealedReader while offscreen must snap with zero ongoing animation.
	revealed.Set(true)
	tt.Frame()
	if !visible.Peek() {
		t.Fatal("offscreen revealed signal did not become true")
	}
	if tt.Animating() {
		t.Fatal("offscreen ApplyActionReveal started opacity animation instead of snapping")
	}
	revealed.Set(false)
	tt.Frame()
	if visible.Peek() || tt.Animating() {
		t.Fatalf("offscreen hide left visible=%v anim=%v", visible.Peek(), tt.Animating())
	}
}

func TestProbeCleanupAcrossStaggeredHostAndSubscriptionTeardown(t *testing.T) {
	ui.TakeTurn(t)
	showHost := ui.NewSignal(true)
	showSub := ui.NewSignal(true)
	armDwell := ui.NewSignal(false)
	var winCtx *ui.Context

	tt := ui.NewTester(func() {
		winCtx = ui.Current()
		ui.Show(showHost, func() {
			host := ui.Row().Style(s.Width(160), s.Height(32))
			host.Children(func() {
				ui.Text("Host")
				ui.Show(showSub, func() {
					dwell := NewHoverDwell()
					actions := ui.Row()
					actions.Children(func() { ui.Button("Do") })
					ApplyActionReveal(host, actions, ActionRevealOptions{})
					WatchAnchor(host, ui.NewSignal(true), nil)
					ui.Watch(armDwell.Get, func(on, _ bool) {
						if on {
							dwell.StartOn(host, HoverOpenDelay, func() {})
						} else {
							dwell.Reset()
						}
					})
				})
			})
		})
	}, 200, 80)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	for cycle := range 5 {
		showHost.Set(true)
		showSub.Set(true)
		tt.Frame()
		// Arm dwell then Reset early; subscription unmounts frames BEFORE host.
		armDwell.Set(true)
		tt.Frame()
		armDwell.Set(false)
		tt.Frame()
		showSub.Set(false)
		tt.Frame()
		if got := probeCountFor(winCtx); got != 0 {
			t.Fatalf("cycle %d: probeCountFor after sub unmount (host still live) = %d, want 0", cycle, got)
		}
		// Stagger host removal 3 frames later.
		tt.Frame()
		tt.Frame()
		tt.Frame()
		showHost.Set(false)
		tt.Frame()
		if got := probeCountFor(winCtx); got != 0 {
			t.Fatalf("cycle %d: probeCountFor after staggered host unmount = %d, want 0", cycle, got)
		}
	}
}

func TestHoverDelayScalesAndClampsTheNativeWait(t *testing.T) {
	for _, test := range []struct{ native, want time.Duration }{
		{0, 160 * time.Millisecond}, {-1, 80 * time.Millisecond}, {time.Millisecond, 80 * time.Millisecond},
		{300 * time.Millisecond, 80 * time.Millisecond}, {900 * time.Millisecond, 240 * time.Millisecond}, {time.Hour, 320 * time.Millisecond},
	} {
		if got := HoverDelayFor(test.native, HoverOpenDelay, 80*time.Millisecond); got != test.want {
			t.Errorf("HoverDelayFor(%s) = %s, want %s", test.native, got, test.want)
		}
		ui.TakeTurn(t)
		var got time.Duration
		tt := ui.NewTester(func() {
			c := ui.Current()
			th := *ui.Untrack(c.Theme)
			th.TooltipDelay = test.native
			c.SetTheme(&th)
			got = ui.Untrack(func() time.Duration {
				return HoverDelay(HoverOpenDelay, 80*time.Millisecond)
			})
		}, 16, 16)
		internaltest.AssertClean(t, tt)
		tt.Close()
		if got != test.want {
			t.Errorf("HoverDelay native=%s: got %s, want %s", test.native, got, test.want)
		}
	}
}

func TestHoverDwellActiveUntilPostedCallback(t *testing.T) {
	ui.TakeTurn(t)
	var dwell *HoverDwell
	var probe *anchorProbe
	var anchor ui.Element
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		anchor = ui.Box().Style(s.Width(40), s.Height(40))
		dwell = NewHoverDwell()
		probe = ensureAnchorProbe(c, anchor)
	}, 100, 100)
	defer tt.Close()
	opened := 0
	c.Post(func() {
		dwell.ConfirmAnchorWith(anchor, HoverDwellOptions{}, func() { opened++ })
		probe.notify(false)
		if !dwell.Active() {
			t.Error("queued confirmation reported idle")
		}
		dwell.Reset()
	})
	tt.Frame()
	tt.Frame()
	if opened != 0 || dwell.Active() {
		t.Fatalf("reset left opened=%d active=%v", opened, dwell.Active())
	}
	internaltest.AssertClean(t, tt)
}

func TestHoverDwellReleasesResetConfirmations(t *testing.T) {
	ui.TakeTurn(t)
	var retired []weak.Pointer[ui.FrameLoop]
	ready := 0
	tt := ui.NewTester(func() {
		anchor := ui.Button("Anchor")
		for _, d := range []*HoverDwell{NewHoverDwell(), {}} {
			d.ConfirmAnchorWith(anchor, HoverDwellOptions{}, func() { t.Error("reset confirmation ran") })
			ui.Current().Post(func() {
				if d.confirmLoop == nil {
					t.Error("confirmation loop did not start")
				}
				retired = append(retired, weak.Make(d.confirmLoop))
				d.Reset()
				if d.Active() {
					t.Error("reset left an active confirmation")
				}
				d.ConfirmAnchorWith(anchor, HoverDwellOptions{}, func() { ready++ })
			})
		}
	}, 140, 70)
	defer tt.Close()
	tt.Advance(time.Second)
	if ready != 2 {
		t.Errorf("fresh confirmations = %d, want 2", ready)
	}
	runtime.GC()
	for _, loop := range retired {
		if loop.Value() != nil {
			t.Error("owner retained a canceled frame loop")
		}
	}
}

func TestActionRevealStartsWithExistingDisabledProbe(t *testing.T) {
	ui.TakeTurn(t)
	mount := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		host := ui.Row().Style(s.Size(120, 32)).Disabled(true)
		WatchAnchorLayout(host)
		actions := ui.Button("Action")
		ui.Show(mount, func() {
			reveal := ApplyActionReveal(host, actions, ActionRevealOptions{Revealed: true})
			if reveal.Peek() {
				t.Error("action revealed on a painted disabled host")
			}
		})
	}, 180, 110)
	defer tt.Close()
	mount.Set(true)
	tt.Frame()
}

func TestLabelTipOptionalCallbacks(t *testing.T) {
	ui.TakeTurn(t)
	hover := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		anchor := ui.Button("Anchor")
		tip := LabelTip{Text: func() string { return "Hint" }}
		tip.Mount(anchor, hover)
		LabelTip{}.Mount(anchor, hover)
		tip.Mount(anchor, nil)
		tip.Mount(ui.Element{}, hover)
	}, 180, 90)
	defer tt.Close()
	tt.Key(0, ui.KeyTab)
	if !tt.HasText("Hint") {
		t.Fatal("missing focus-visible label tip")
	}
}

func TestHoverDwellPaintBeforeFrameRegistration(t *testing.T) {
	ui.TakeTurn(t)
	var anchor ui.Element
	var probe *anchorProbe
	var dwell *HoverDwell
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		anchor = ui.Button("Preview")
		probe = ensureAnchorProbe(c, anchor)
		dwell = NewHoverDwell()
	}, 180, 60)
	defer tt.Close()
	opened := 0
	c.Post(func() {
		dwell.ConfirmAnchorWith(anchor, HoverDwellOptions{}, func() {
			opened++
			if dwell.Active() || dwell.confirmLoop != nil {
				t.Error("completed confirmation started another frame loop")
			}
		})
		probe.notify(false)
	})
	tt.Frame()
	if opened != 1 {
		t.Fatalf("opened=%d", opened)
	}
}

func TestConfirmationReleasesWatchAfterPaint(t *testing.T) {
	for _, state := range []string{"enabled", "disabled"} {
		t.Run(state, func(t *testing.T) {
			ui.TakeTurn(t)
			disabled := state == "disabled"
			var c *ui.Context
			var anchor ui.Element
			var dwell *HoverDwell
			calls := 0
			tt := ui.NewTester(func() {
				c = ui.Current()
				anchor = ui.Box().Style(s.Size(40)).Disabled(disabled)
				dwell = NewHoverDwell()
				probe := ensureAnchorProbe(c, anchor)
				ui.Watch(dwell.watchRev.Get, func(_, _ uint64) {
					if probe.dispatching {
						t.Error("confirmation flushed a watch during paint")
					}
				})
			}, 100, 100)
			defer tt.Close()
			c.Post(func() {
				dwell.ConfirmAnchorWith(anchor, HoverDwellOptions{}, func() { calls++ })
			})
			tt.Frame()
			if dwell.watchRev.Peek() != 1 || dwell.watchState.gen != 0 || dwell.confirmLoop != nil || dwell.unlistenProbe != nil {
				t.Error("paint must detach the armed confirmation without publishing its release")
			}
			if calls != 0 || dwell.Active() == disabled || dwell.suppressed != disabled {
				t.Error("unexpected pending confirmation state")
			}
			tt.Frame()
			want := 1
			if disabled {
				want = 0
			}
			if dwell.watchRev.Peek() != 2 || dwell.Active() || calls != want {
				t.Errorf("after release: revision=%d active=%v calls=%d", dwell.watchRev.Peek(), dwell.Active(), calls)
			}
			internaltest.AssertClean(t, tt)
		})
	}
}

func BenchmarkConfirmationPaint(b *testing.B) {
	ui.TakeTurn(b)
	var tt *ui.Tester
	var c *ui.Context
	var anchor ui.Element
	var dwell *HoverDwell
	var start, bindings int
	tt = ui.NewTester(func() {
		c = ui.Current()
		dwell = NewHoverDwell()
		anchor = ui.Box().Style(s.Size(40)).Draw(func(*ui.Painter, ui.Rect) {
			if tt != nil {
				start = tt.Stats().Bindings
			}
		}).DrawOver(func(*ui.Painter, ui.Rect) {
			if tt != nil {
				bindings += tt.Stats().Bindings - start
			}
		})
	}, 100, 100)
	defer tt.Close()
	confirm := func() { dwell.ConfirmAnchorWith(anchor, HoverDwellOptions{}, nil) }
	for b.Loop() {
		c.Post(confirm)
		tt.Frame()
		tt.Frame()
	}
	b.ReportMetric(float64(bindings)/float64(b.N), "paint-bindings/op")
}

func TestConfirmationCancelsWithoutPaint(t *testing.T) {
	for _, reason := range []string{"hidden", "disabled"} {
		t.Run(reason, func(t *testing.T) {
			ui.TakeTurn(t)
			disabled := ui.NewSignal(false)
			var c *ui.Context
			var dwell *HoverDwell
			var anchor ui.Element
			calls := 0
			tt := ui.NewTester(func() {
				c = ui.Current()
				anchor = ui.Button("Anchor")
				dwell = NewHoverDwell()
			}, 180, 90)
			defer tt.Close()
			c.Post(func() {
				dwell.ConfirmAnchorWith(anchor, HoverDwellOptions{Disabled: disabled}, func() { calls++ })
				c.Post(func() {
					if reason == "disabled" {
						disabled.Set(true)
					} else {
						tt.SetWindowHidden(true)
					}
					ui.Flush()
					if dwell.Active() || probeCountFor(c) != 0 {
						t.Error("confirmation survived cancellation")
					}
				})
			})
			tt.Frame()
			disabled.Set(false)
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Frame()
			if calls != 0 {
				t.Error("stale confirmation opened")
			}
		})
	}
}

func TestTipLifetime(t *testing.T) {
	ui.TakeTurn(t)
	mounted := ui.NewSignal(true)
	var el ui.Element
	var c *ui.Context
	tt := ui.NewTester(func() {
		c = ui.Current()
		el = ui.Button("anchor")
		ui.Show(mounted, func() { LabelTip{Text: func() string { return "hint" }}.Mount(el, ui.NewSignal(false)) })
	}, 180, 90)
	defer tt.Close()
	for range 3 {
		if n := scopeKeyEntryCount(c, el); n != 1 {
			t.Fatalf("active key subscriptions = %d", n)
		}
		mounted.Set(false)
		tt.Frame()
		if n := scopeKeyEntryCount(c, el); n != 0 {
			t.Fatalf("retired key subscriptions = %d", n)
		}
		mounted.Set(true)
		tt.Frame()
	}
}

func TestTipAvailability(t *testing.T) {
	ui.TakeTurn(t)
	text := ui.NewSignal("hint")
	hover, disabled := ui.NewSignal(false), ui.NewSignal(false)
	tt := ui.NewTester(func() {
		el := ui.Button("anchor").Disabled(disabled)
		LabelTip{Text: text.Get, Dynamic: true}.Mount(el, hover)
	}, 180, 90)
	defer tt.Close()
	tt.Key(0, ui.KeyTab)
	if !tt.HasText("hint") {
		t.Fatal("no focus tip")
	}
	tt.SetWindowActive(false)
	if tt.HasText("hint") {
		t.Error("inactive tip")
	}
	tt.SetWindowActive(true)
	text.Set("")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Error("empty tip")
	}
	disabled.Set(true)
	text.Set("hint")
	hover.Set(true)
	tt.Advance(2 * time.Second)
	if tt.HasText("hint") {
		t.Error("disabled tip")
	}
}

func TestConcealedDisabledActions(t *testing.T) {
	ui.TakeTurn(t)
	hover, disabled := ui.NewSignal(false), ui.NewSignal(true)
	var visible ui.Reader[bool]
	tt := ui.NewTester(func() {
		host := ui.Row().Style(s.Size(160, 40))
		host.Children(func() {
			actions := ui.Box().Style(s.Size(80, 40)).Disabled(disabled)
			visible = ApplyActionReveal(host, actions, ActionRevealOptions{HoveredReader: hover})
		})
	}, 180, 80)
	defer tt.Close()
	hover.Set(true)
	ui.Flush()
	if visible.Peek() {
		t.Error("revealed disabled slot")
	}
	disabled.Set(false)
	tt.Frame()
	tt.Frame()
	if !visible.Peek() {
		t.Error("enabled slot remained concealed")
	}
}

func TestActionRevealReenableSnapsInOneFrameUnderReduceMotion(t *testing.T) {
	cases := []struct {
		name         string
		useReader    bool
		ignoreHidden bool
	}{
		{name: "with_disabled_reader_ignore_hidden", useReader: true, ignoreHidden: true},
		{name: "with_disabled_reader_shield", useReader: true, ignoreHidden: false},
		{name: "hover_enter_same_turn", useReader: false, ignoreHidden: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			hover := ui.NewSignal(false)
			disabled := ui.NewSignal(true)
			var visible ui.Reader[bool]
			tt := ui.NewTester(func() {
				host := ui.Row().Style(s.Size(180, 40), s.Align(s.Center))
				host.Children(func() {
					actions := ui.Row().Style(s.NoShrink(true)).Disabled(disabled)
					actions.Children(func() {
						ui.Button("Copy").Style(s.Size(44, 24))
					})
					opts := ActionRevealOptions{
						HoveredReader:         hover,
						IgnoreInputWhenHidden: tc.ignoreHidden,
						ReduceMotion:          true,
					}
					if tc.useReader {
						opts.DisabledReader = disabled
					}
					visible = ApplyActionReveal(host, actions, opts)
				})
			}, 220, 80)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			actionPixels := func() []byte {
				t.Helper()
				action, ok := tt.AccessByRole(ui.RoleButton, "Copy")
				if !ok {
					t.Fatal("missing Copy action")
				}
				b := action.Bounds
				img := tt.Image()
				var pix []byte
				for y := int(b.Y); y < int(b.Y+b.H); y++ {
					pix = append(pix, img.Pix[img.PixOffset(int(b.X), y):img.PixOffset(int(b.X+b.W), y)]...)
				}
				return pix
			}

			restPix := actionPixels()
			if tc.useReader {
				hover.Set(true)
				tt.Frame()
				if visible.Peek() || !bytes.Equal(restPix, actionPixels()) || tt.FrameRequested() || tt.Animating() {
					t.Fatalf("disabled slot revealed on hover: visible=%v pending=%v animating=%v",
						visible.Peek(), tt.FrameRequested(), tt.Animating())
				}
			}

			disabled.Set(false)
			if !tc.useReader {
				hover.Set(true)
			}
			if !visible.Peek() {
				t.Fatal("re-enabled slot stayed concealed before frame")
			}
			tt.Frame()

			frame1Pix := actionPixels()
			samePixels := bytes.Equal(restPix, frame1Pix)
			if !visible.Peek() || samePixels || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("re-enabled slot did not settle in one frame: visible=%v samePixels=%v pending=%v animating=%v",
					visible.Peek(), samePixels, tt.FrameRequested(), tt.Animating())
			}
			tt.Frame()
			if !bytes.Equal(frame1Pix, actionPixels()) || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("second frame changed settled pixels: pending=%v animating=%v",
					tt.FrameRequested(), tt.Animating())
			}

			if tc.useReader {
				disabled.Set(true)
				tt.Frame()
				if visible.Peek() || !bytes.Equal(restPix, actionPixels()) || tt.FrameRequested() || tt.Animating() {
					t.Fatalf("re-disabled slot did not snap concealed in one frame: visible=%v pending=%v animating=%v",
						visible.Peek(), tt.FrameRequested(), tt.Animating())
				}
			}
		})
	}

	t.Run("singular_ancestor_fallback", func(t *testing.T) {
		ui.TakeTurn(t)
		hover := ui.NewSignal(true)
		disabled := ui.NewSignal(true)
		var visible ui.Reader[bool]
		tt := ui.NewTester(func() {
			ui.Box().Style(s.Size(180, 40), s.Skew(45, 45)).Children(func() {
				host := ui.Row().Style(s.Size(180, 40))
				host.Children(func() {
					actions := ui.Box().Style(s.Size(80, 40)).Disabled(disabled)
					visible = ApplyActionReveal(host, actions, ActionRevealOptions{
						HoveredReader: hover,
						ReduceMotion:  true,
					})
				})
			})
		}, 220, 80)
		t.Cleanup(func() {
			internaltest.AssertClean(t, tt)
			tt.Close()
		})

		tt.Frame()
		if visible.Peek() {
			t.Fatal("disabled slot revealed under singular ancestor")
		}
		disabled.Set(false)
		tt.Frame()
		tt.Frame()
		if !visible.Peek() {
			t.Fatal("enabled slot stayed concealed under singular ancestor")
		}
	})
}

func TestActionRevealRoundTripDisableBeforeFrameConceals(t *testing.T) {
	cases := []struct {
		name         string
		reduceMotion bool
		viaTimer     bool
	}{
		{name: "same_gap_reduce_motion", reduceMotion: true},
		{name: "same_gap_animated", reduceMotion: false},
		{name: "timer_before_layout", reduceMotion: true, viaTimer: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			hover := ui.NewSignal(false)
			disabled := ui.NewSignal(true)
			var visible ui.Reader[bool]
			var c *ui.Context
			tt := ui.NewTester(func() {
				c = ui.Current()
				host := ui.Row().Style(s.Size(180, 40), s.Align(s.Center))
				host.Children(func() {
					actions := ui.Row().Style(s.NoShrink(true)).Disabled(disabled)
					actions.Children(func() {
						ui.Button("Copy").Style(s.Size(44, 24))
					})
					visible = ApplyActionReveal(host, actions, ActionRevealOptions{
						HoveredReader: hover,
						ReduceMotion:  tc.reduceMotion,
					})
				})
			}, 220, 80)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			actionPixels := func() []byte {
				t.Helper()
				action, ok := tt.AccessByRole(ui.RoleButton, "Copy")
				if !ok {
					t.Fatal("missing Copy action")
				}
				b := action.Bounds
				img := tt.Image()
				var pix []byte
				for y := int(b.Y); y < int(b.Y+b.H); y++ {
					pix = append(pix, img.Pix[img.PixOffset(int(b.X), y):img.PixOffset(int(b.X+b.W), y)]...)
				}
				return pix
			}

			restPix := actionPixels()

			// Enable and hover before the next frame, then disable again before layout runs.
			disabled.Set(false)
			ui.Flush()
			hover.Set(true)
			ui.Flush()
			if !visible.Peek() {
				t.Fatal("synchronously re-enabled slot did not become visible before frame")
			}
			if tc.viaTimer {
				c.After(time.Millisecond, func() { disabled.Set(true) })
			} else {
				disabled.Set(true)
				ui.Flush()
			}

			tt.Frame()
			if !tc.viaTimer {
				if visible.Peek() || !bytes.Equal(restPix, actionPixels()) || tt.FrameRequested() || tt.Animating() {
					t.Fatalf("same-gap round-trip flashed on first frame: visible=%v samePixels=%v pending=%v animating=%v",
						visible.Peek(), bytes.Equal(restPix, actionPixels()), tt.FrameRequested(), tt.Animating())
				}
			}
			tt.Frame()

			if visible.Peek() || !bytes.Equal(restPix, actionPixels()) || tt.FrameRequested() || tt.Animating() {
				t.Fatalf("round-trip disabled slot stayed revealed: visible=%v samePixels=%v pending=%v animating=%v",
					visible.Peek(), bytes.Equal(restPix, actionPixels()), tt.FrameRequested(), tt.Animating())
			}
		})
	}
}

func TestTipAllowsTouchScrollOnMenuTrigger(t *testing.T) {
	ui.TakeTurn(t)
	var trigger ui.Element
	tt := ui.NewTester(func() {
		ui.ScrollView().Style(s.Size(180, 140)).Children(func() {
			trigger = ui.MenuBase(ui.NewSignal(false)).Trigger.Style(s.Size(160, 100))
			LabelTip{Text: func() string { return "hint" }}.Mount(trigger, ui.NewSignal(false))
			ui.Box().Style(s.Size(160, 400))
		})
	}, 220, 180)
	defer tt.Close()
	tt.FingerDown(ui.Point{X: 60, Y: 90})
	tt.FingerMove(ui.Point{X: 60, Y: 60})
	tt.FingerMove(ui.Point{X: 60, Y: 20})
	tt.FingerUp(ui.Point{X: 60, Y: 20})
	if trigger.Bounds().Y >= 0 {
		t.Error("menu trigger consumed finger pan")
	}
}
