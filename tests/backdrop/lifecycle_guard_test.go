package backdrop_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHexagonInactiveWindowStopsTrailFrames(t *testing.T) {
	h := renderBackdrop(t, theme.AppearanceDark, false, backdrop.HexagonOptions{
		CellSize:     72,
		CellGap:      3,
		FadeDuration: time.Second,
	}, nil)

	// Light one cell and move to a neighbor so the first cell begins fading.
	h.MoveTo(ui.Point{X: 200, Y: 180})
	h.MoveTo(ui.Point{X: 290, Y: 180})
	if !backdropScheduled(h) {
		t.Fatal("expected active fade trail before window deactivation")
	}

	h.SetWindowActive(false)
	h.Frame()
	if backdropScheduled(h) {
		t.Fatalf("Hexagon kept scheduling trail frames while inactive: frameRequested=%v timers=%d",
			h.FrameRequested(), h.Timers())
	}
	h.Advance(120 * time.Millisecond)
	if backdropScheduled(h) {
		t.Fatalf("Hexagon scheduled trail work during inactive advance: frameRequested=%v timers=%d",
			h.FrameRequested(), h.Timers())
	}

	// Reactivating resumes and finishes the fade cleanly with zero lingering timers.
	h.SetWindowActive(true)
	h.Frame()
	h.Advance(1200 * time.Millisecond)
	drainBackdropPacer(h)
	if backdropScheduled(h) {
		t.Fatalf("Hexagon did not settle after window reactivation: frameRequested=%v timers=%d",
			h.FrameRequested(), h.Timers())
	}
}

func TestHexagonHiddenAndOffscreenExitZeroTimerLeak(t *testing.T) {
	t.Run("dismiss-while-hidden", func(t *testing.T) {
		hidden := ui.NewSignal(true)
		dismissed := ui.NewSignal(false)
		completed := 0

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{
					Dismissed:      dismissed.Get,
					ExitDuration:   340 * time.Millisecond,
					OnExitComplete: func() { completed++ },
				}, nil)
			})
		}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceDark))

		dismissed.Set(true)
		h.Frame()
		if backdropScheduled(h) {
			t.Fatalf("dismissing Hidden(true) Hexagon leaked exit timer/frame: frameRequested=%v timers=%d",
				h.FrameRequested(), h.Timers())
		}
		if completed != 0 {
			t.Fatalf("OnExitComplete fired while hidden: %d", completed)
		}

		hidden.Set(false)
		h.SettleFrames(2)
		if completed != 1 || backdropScheduled(h) {
			t.Fatalf("after unhiding: completed=%d scheduled=%v, want 1 and false", completed, backdropScheduled(h))
		}
	})

	t.Run("hide-mid-exit", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		dismissed := ui.NewSignal(false)
		completed := 0

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{
					Dismissed:      dismissed.Get,
					ExitDuration:   340 * time.Millisecond,
					OnExitComplete: func() { completed++ },
				}, nil)
			})
		}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceDark))

		dismissed.Set(true)
		h.Frame()
		if !backdropScheduled(h) {
			t.Fatal("expected active exit before hiding")
		}

		hidden.Set(true)
		h.Frame()
		if backdropScheduled(h) {
			t.Fatalf("hiding Hexagon mid-exit leaked timers/frames: frameRequested=%v timers=%d",
				h.FrameRequested(), h.Timers())
		}
		if completed != 0 {
			t.Fatalf("OnExitComplete fired while hidden mid-exit: %d", completed)
		}

		hidden.Set(false)
		h.SettleFrames(2)
		if completed != 1 || backdropScheduled(h) {
			t.Fatalf("after unhiding mid-exit: completed=%d scheduled=%v, want 1 and false", completed, backdropScheduled(h))
		}
	})

	t.Run("offscreen-mid-exit", func(t *testing.T) {
		dismissed := ui.NewSignal(false)
		completed := 0
		var sc ui.Element

		h := testkit.New(t, func() {
			sc = ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(s.Fill))
			sc.Children(func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(240)).Children(func() {
						backdrop.Hexagon(backdrop.HexagonOptions{
							Dismissed:      dismissed.Get,
							ExitDuration:   340 * time.Millisecond,
							OnExitComplete: func() { completed++ },
						}, nil)
					})
					ui.Box().Style(s.Width(s.Fill), s.Height(600))
				})
			})
		}, testkit.WithSize(400, 240), testkit.WithMode(theme.AppearanceDark))

		dismissed.Set(true)
		h.Frame()
		sc.ScrollTo(0, 480)
		h.Frame()
		if backdropScheduled(h) {
			t.Fatalf("scrolling Hexagon offscreen mid-exit leaked timers/frames: frameRequested=%v timers=%d",
				h.FrameRequested(), h.Timers())
		}
		if completed != 0 {
			t.Fatalf("OnExitComplete fired while offscreen: %d", completed)
		}

		sc.ScrollTo(0, 0)
		h.SettleFrames(2)
		if completed != 1 || backdropScheduled(h) {
			t.Fatalf("after scrolling back into view: completed=%d scheduled=%v, want 1 and false", completed, backdropScheduled(h))
		}
	})

	t.Run("inactive-mid-exit", func(t *testing.T) {
		dismissed := ui.NewSignal(false)
		completed := 0

		h := renderBackdrop(t, theme.AppearanceDark, false, backdrop.HexagonOptions{
			Dismissed:      dismissed.Get,
			ExitDuration:   340 * time.Millisecond,
			OnExitComplete: func() { completed++ },
		}, nil)

		dismissed.Set(true)
		h.Frame()
		h.SetWindowActive(false)
		h.Frame()
		if backdropScheduled(h) {
			t.Fatalf("deactivating window mid-exit leaked timers/frames: frameRequested=%v timers=%d",
				h.FrameRequested(), h.Timers())
		}
		if completed != 1 {
			t.Fatalf("expected immediate exit completion on inactive visible backdrop, got %d", completed)
		}
	})

	t.Run("same-frame-hide-and-deactivate", func(t *testing.T) {
		for _, flushBetween := range []bool{false, true} {
			name := "without-flush"
			if flushBetween {
				name = "with-flush"
			}
			t.Run(name, func(t *testing.T) {
				hidden := ui.NewSignal(false)
				dismissed := ui.NewSignal(false)
				completed := 0

				h := testkit.New(t, func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Children(func() {
						backdrop.Hexagon(backdrop.HexagonOptions{
							Dismissed:      dismissed.Get,
							ExitDuration:   340 * time.Millisecond,
							OnExitComplete: func() { completed++ },
						}, nil)
					})
				}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceDark))

				dismissed.Set(true)
				h.Frame()
				if !backdropScheduled(h) || completed != 0 {
					t.Fatalf("expected active exit before hide+deactivate: scheduled=%v completed=%d", backdropScheduled(h), completed)
				}

				hidden.Set(true)
				if flushBetween {
					ui.Flush()
				}
				h.SetWindowActive(false)
				h.Frame()
				if completed != 0 {
					t.Fatalf("OnExitComplete fired prematurely while hidden in same frame as deactivate: %d", completed)
				}
				if backdropScheduled(h) {
					t.Fatalf("same-frame hide+deactivate leaked timers/frames: frameRequested=%v timers=%d",
						h.FrameRequested(), h.Timers())
				}

				// Revealing the backdrop delivers OnExitComplete exactly once.
				hidden.Set(false)
				h.SettleFrames(2)
				if completed != 1 || backdropScheduled(h) {
					t.Fatalf("after unhiding: completed=%d scheduled=%v, want 1 and false", completed, backdropScheduled(h))
				}
			})
		}
	})

	t.Run("same-frame-hide-deactivate-then-cancel-or-disable", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		disabled := ui.NewSignal(false)
		dismissed := ui.NewSignal(false)
		completed := 0

		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Hidden(hidden).Disabled(disabled).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{
					Dismissed:      dismissed.Get,
					ExitDuration:   340 * time.Millisecond,
					OnExitComplete: func() { completed++ },
				}, nil)
			})
		}, testkit.WithSize(400, 300), testkit.WithMode(theme.AppearanceDark))

		// Cancel dismissed while hidden after hide+deactivate -> never fires on unhide.
		dismissed.Set(true)
		h.Frame()
		hidden.Set(true)
		ui.Flush()
		h.SetWindowActive(false)
		h.Frame()
		if completed != 0 {
			t.Fatalf("fired while hidden: %d", completed)
		}
		dismissed.Set(false)
		h.Frame()
		hidden.Set(false)
		h.SetWindowActive(true)
		h.SettleFrames(2)
		if completed != 0 || backdropScheduled(h) {
			t.Fatalf("cancelled dismissal after hide+deactivate fired stale callback: completed=%d scheduled=%v", completed, backdropScheduled(h))
		}

		// Disable while hidden after hide+deactivate -> deferred until re-enabled.
		dismissed.Set(true)
		h.Frame()
		hidden.Set(true)
		ui.Flush()
		h.SetWindowActive(false)
		h.Frame()
		disabled.Set(true)
		hidden.Set(false)
		h.SettleFrames(2)
		if completed != 0 {
			t.Fatalf("fired while disabled after unhide: %d", completed)
		}
		disabled.Set(false)
		h.SettleFrames(2)
		if completed != 1 || backdropScheduled(h) {
			t.Fatalf("after re-enable: completed=%d scheduled=%v, want 1 and false", completed, backdropScheduled(h))
		}
	})
}
