package notification_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCollapsibleActionUnmount(t *testing.T) {
	for _, mode := range []string{"idle", "growing"} {
		t.Run(mode, func(t *testing.T) {
			var state notification.State
			mounted := ui.NewSignal(true)
			local := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Show(mounted, func() {
					theme.WithReducedMotion(local, func() {
						notification.Viewport(&state, notification.NotificationViewportOptions{Stack: notification.StackCollapsible})
					})
				})
			}, testkit.WithReduceMotion(false))
			h.SetLocale("en")
			actions, closes := 0, 0
			job := notification.Notice{ID: "job", Title: "Archive", Duration: -1, OnClose: func() { closes++ }}
			state.Show(job)
			h.Frame()
			testkit.Settle(t, h, 120)
			h.AssertZeroIdleRepaints(4)

			if mode == "growing" {
				job.Action = "Inspect"
				job.OnAction = func() { t.Error("stale action fired") }
				state.Show(job)
				h.Frame()
				if !h.Animating() || h.HasText(job.Action) {
					t.Fatal("expected an opening action row before unmount")
				}
			}
			mounted.Set(false)
			h.Frame()
			h.AssertZeroIdleRepaints(16)
			if h.HasText(job.Title) || closes != 0 {
				t.Fatal("unmount left a visible card or closed the notice")
			}

			job.Action = "Open"
			job.OnAction = func() { actions++ }
			state.Show(job)
			h.Frame()
			// Replacing the native toast entry can still run its own exit.
			// The old row must no longer change its bindings or layout.
			h.AssertBudget("unmounted action", testkit.Budget{Bindings: testkit.Zero, Arranged: testkit.Zero}, func() {
				h.SettleFrames(6)
			})
			mounted.Set(true)
			h.Frame()
			testkit.Settle(t, h, 120)
			h.Key(0, ui.KeyTab)
			if !h.Focused(job.Action) {
				t.Fatal("remounted card lost its action")
			}
			job.Action = ""
			state.Show(job)
			h.Frame()
			if !h.Focused("Close notification") || !h.Animating() {
				t.Fatal("removing the action should focus Close and collapse the row")
			}
			testkit.Settle(t, h, 120)
			job.Action = "Open"
			state.Show(job)
			h.Frame()
			if !h.Animating() || h.HasText(job.Action) {
				t.Fatal("remounted card did not start a new growth animation")
			}
			testkit.Settle(t, h, 120)
			h.Key(ui.Shift, ui.KeyTab)
			if !h.Focused(job.Action) {
				t.Fatal("remounted card lost focus handoff")
			}
			h.Key(0, ui.KeyEnter)
			if actions != 1 || closes != 1 {
				t.Fatalf("remounted notice: actions=%d closes=%d", actions, closes)
			}
		})
	}
}

func TestCollapsibleActionExit(t *testing.T) {
	// Exit fades and scales the same card in both runs. A label that never
	// reached the screen must have no effect on any of its exit pixels.
	record := func(label string) [][]byte {
		t.Helper()
		var frames [][]byte
		var state notification.State
		h := testkit.New(t, func() {
			notification.Viewport(&state, notification.NotificationViewportOptions{Stack: notification.StackCollapsible})
		}, testkit.WithSize(500, 280))
		actions, closes := 0, 0
		job := notification.Notice{ID: "job", Title: "Archive", Action: "Inspect", Duration: -1, OnAction: func() { actions++ }, OnClose: func() { closes++ }}
		state.Show(job)
		h.Frame()
		testkit.Settle(t, h, 120)
		button, ok := h.AccessByRole(ui.RoleButton, job.Action)
		if !ok {
			t.Fatal("initial action missing")
		}
		job.Action = ""
		state.Show(job)
		h.Frame()
		testkit.Settle(t, h, 120)
		job.Action = label
		state.Show(job)
		h.SettleFrames(2)
		if !h.Animating() || h.HasText(label) {
			t.Fatal("expected a hidden action during growth")
		}
		state.Dismiss(job.ID)
		h.Frame()
		if !h.Animating() || h.HasText(job.Title) {
			t.Fatal("expected an exiting card outside the live tree")
		}
		h.ClickAt(button.Bounds.Center())
		for h.Animating() {
			if len(frames) >= 20 {
				t.Fatal("exit did not settle")
			}
			frames = append(frames, h.Image().Pix)
			h.Frame()
		}
		if actions != 0 || closes != 1 {
			t.Fatalf("exit: actions=%d closes=%d", actions, closes)
		}
		h.AssertZeroIdleRepaints(12)
		return frames
	}
	first, second := record("Open"), record("Review details")
	if len(first) == 0 || !slices.EqualFunc(first, second, bytes.Equal) {
		t.Fatal("hidden action labels changed the card during exit")
	}
}

func TestCollapsibleActionScopedMotion(t *testing.T) {
	for _, mode := range []string{"initial", "during"} {
		t.Run(mode, func(t *testing.T) {
			var state notification.State
			local := ui.NewSignal(mode == "initial")
			h := testkit.New(t, func() {
				theme.WithReducedMotion(local, func() {
					notification.Viewport(&state, notification.NotificationViewportOptions{Stack: notification.StackCollapsible, Placement: notification.BottomEnd})
				})
			}, testkit.WithSize(520, 340), testkit.WithReduceMotion(false))
			job := notification.Notice{ID: "job", Title: "Archive", Duration: -1}
			state.Show(job)
			h.Frame()
			testkit.Settle(t, h, 120)
			actions := 0
			job.Action = "Open"
			job.OnAction = func() { actions++ }
			state.Show(job)
			if mode == "during" {
				h.SettleFrames(2)
				if !h.Animating() || h.HasText(job.Action) {
					t.Fatal("action did not start hidden")
				}
				local.Set(true)
			}
			h.Frame()
			b, ok := h.AccessByRole(ui.RoleButton, job.Action)
			if !ok || b.Offscreen || b.Bounds.H != theme.ControlHeightSmall || h.Animating() {
				t.Fatalf("scoped reduced motion deferred the action: visible=%v bounds=%v moving=%v", ok, b.Bounds, h.Animating())
			}
			h.ClickAt(b.Bounds.Center())
			if actions != 1 || h.HasText(job.Title) {
				t.Fatalf("action not clickable on first reduced frame: calls=%d", actions)
			}
		})
	}
}
