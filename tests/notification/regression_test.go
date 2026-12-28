package notification_test

import (
	"fmt"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func TestNotificationPreMountSameIDUpdateAndMountHandoff(t *testing.T) {
	t.Run("default card uses updated text and callbacks", func(t *testing.T) {
		var state notification.State
		var oldAct, newAct, oldClose, newClose int
		h := testkit.New(t, func() {
			ui.Button("Open old").OnClick(func() {
				state.Show(notification.Notice{
					ID:          "sync",
					Title:       "Old title",
					Description: "Old detail",
					Action:      "Old action",
					Duration:    -1,
					OnAction:    func() { oldAct++ },
					OnClose:     func() { oldClose++ },
				})
			})
			ui.Button("Open new").OnClick(func() {
				state.Show(notification.Notice{
					ID:          "sync",
					Title:       "New title",
					Description: "New detail",
					Action:      "New action",
					Duration:    -1,
					OnAction:    func() { newAct++ },
					OnClose:     func() { newClose++ },
				})
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

		if err := h.Click("Open old"); err != nil {
			t.Fatal(err)
		}
		if err := h.Click("Open new"); err != nil {
			t.Fatal(err)
		}
		if h.HasText("Old title") || h.HasText("Old detail") || h.HasText("Old action") {
			t.Fatalf("stale pre-mount text remained visible: %v", h.Texts())
		}
		if !h.HasText("New title") || !h.HasText("New detail") || !h.HasText("New action") {
			t.Fatalf("updated pre-mount text missing: %v", h.Texts())
		}
		if oldClose != 0 || newClose != 0 {
			t.Fatalf("in-place pre-mount replacement fired OnClose: old=%d new=%d", oldClose, newClose)
		}
		if err := h.Click("New action"); err != nil {
			t.Fatal(err)
		}
		if oldAct != 0 || newAct != 1 || oldClose != 0 || newClose != 1 {
			t.Fatalf("pre-mount action/close mismatch: oldAct=%d newAct=%d oldClose=%d newClose=%d",
				oldAct, newAct, oldClose, newClose)
		}
	})

	t.Run("mount keeps updated notice remaining duration and focus-preserving updates", func(t *testing.T) {
		var state notification.State
		mountViewport := ui.NewSignal(false)
		var v1Act, v2Act, v3Act, closed int
		h := testkit.New(t, func() {
			ui.Button("Host").OnClick(func() {})
			ui.Button("Show v1").OnClick(func() {
				state.Show(notification.Notice{
					ID:             "job",
					Title:          "Job v1",
					Action:         "Inspect",
					Duration:       2 * time.Second,
					NoPauseOnHover: true,
					OnAction:       func() { v1Act++ },
					OnClose:        func() { closed++ },
				})
			})
			ui.Button("Show v2").OnClick(func() {
				state.Show(notification.Notice{
					ID:             "job",
					Title:          "Job v2",
					Action:         "Inspect",
					Duration:       2 * time.Second,
					NoPauseOnHover: true,
					OnAction:       func() { v2Act++ },
					OnClose:        func() { closed++ },
				})
			})
			ui.Button("Show v3").OnClick(func() {
				state.Show(notification.Notice{
					ID:             "job",
					Title:          "Job v3",
					Tone:           notification.Success,
					Action:         "Inspect",
					Duration:       1 * time.Second,
					NoPauseOnHover: true,
					OnAction:       func() { v3Act++ },
					OnClose:        func() { closed++ },
				})
			})
			ui.Show(mountViewport, func() {
				notification.Viewport(&state, notification.ViewportOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

		if err := h.Click("Show v1"); err != nil {
			t.Fatal(err)
		}
		h.Advance(300 * time.Millisecond)
		if err := h.Click("Show v2"); err != nil {
			t.Fatal(err)
		}
		// 700ms elapses before NotificationViewport mounts; remaining time is ~1.3s.
		h.Advance(700 * time.Millisecond)
		mountViewport.Set(true)
		h.Frame()

		if !h.HasText("Job v2") || h.HasText("Job v1") {
			t.Fatalf("mounted viewport should display latest pre-mount update: %v", h.Texts())
		}
		// Remaining duration (~1.3s): still alive after 900ms, expires within another 600ms.
		h.Advance(900 * time.Millisecond)
		if !h.HasText("Job v2") || closed != 0 {
			t.Fatalf("notice expired too early after mount: texts=%v closed=%d", h.Texts(), closed)
		}
		h.Advance(600 * time.Millisecond)
		if h.HasText("Job v2") || closed != 1 {
			t.Fatalf("notice did not preserve remaining duration across mount: texts=%v closed=%d", h.Texts(), closed)
		}

		// Now verify post-mount focus-preserving in-place update and latest action callback.
		if err := h.Click("Show v2"); err != nil {
			t.Fatal(err)
		}
		// Tab through host buttons until Inspect is focused.
		for i := 0; i < 8 && !h.Focused("Inspect"); i++ {
			h.Key(0, ui.KeyTab)
		}
		if !h.Focused("Inspect") {
			t.Fatal("mounted notice action did not receive focus")
		}
		h.AssertBudget("post-mount same-ID update mounts zero elements", testkit.Budget{
			Made: testkit.Zero,
		}, func() {
			state.Show(notification.Notice{
				ID:             "job",
				Title:          "Job v3",
				Tone:           notification.Success,
				Action:         "Inspect",
				Duration:       time.Second,
				NoPauseOnHover: true,
				OnAction:       func() { v3Act++ },
				OnClose:        func() { closed++ },
			})
			h.Frame()
		})
		if !h.Focused("Inspect") || !h.HasText("Job v3") {
			t.Fatalf("post-mount same-ID update lost focus or text: texts=%v", h.Texts())
		}
		h.Key(0, ui.KeyEnter)
		if v1Act != 0 || v2Act != 0 || v3Act != 1 || closed != 2 {
			t.Fatalf("callback mismatch after mounted update: v1=%d v2=%d v3=%d closed=%d", v1Act, v2Act, v3Act, closed)
		}
	})
}

func TestNotificationNativeToastSameIDIsolation(t *testing.T) {
	var state notification.State
	var ctx *ui.Context
	var managedAct, nativeAct, managedClose, nativeClose int

	h := testkit.New(t, func() {
		ctx = ui.Current()
		notification.Viewport(&state, notification.ViewportOptions{})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

	// Show managed and native toasts with the exact same business ID "sync".
	gotID := state.Show(notification.Notice{
		ID:             "sync",
		Title:          "Managed v1",
		Action:         "Managed action",
		Duration:       1 * time.Second,
		NoPauseOnHover: true,
		OnAction:       func() { managedAct++ },
		OnClose:        func() { managedClose++ },
	})
	if gotID != "sync" {
		t.Fatalf("Show returned %q, want %q", gotID, "sync")
	}
	ctx.AddToast(ui.Toast{
		ID:       "sync",
		Title:    "Native v1",
		Action:   "Native action",
		Timeout:  3 * time.Second,
		OnAction: func() { nativeAct++ },
		OnClose:  func() { nativeClose++ },
	})
	h.Frame()

	if !h.HasText("Managed v1") || !h.HasText("Native v1") {
		t.Fatalf("expected both managed and native sync toasts: %v", h.Texts())
	}

	// Updating native "sync" must not hijack managed "sync".
	ctx.AddToast(ui.Toast{
		ID:       "sync",
		Title:    "Native v2",
		Action:   "Native action",
		Timeout:  3 * time.Second,
		OnAction: func() { nativeAct++ },
		OnClose:  func() { nativeClose++ },
	})
	h.Frame()
	if !h.HasText("Managed v1") || !h.HasText("Native v2") || managedClose != 0 {
		t.Fatalf("native update interfered with managed toast: texts=%v managedClose=%d", h.Texts(), managedClose)
	}

	// Updating managed "sync" must not overwrite native "sync".
	state.Show(notification.Notice{
		ID:             "sync",
		Title:          "Managed v2",
		Action:         "Managed action",
		Duration:       600 * time.Millisecond,
		NoPauseOnHover: true,
		OnAction:       func() { managedAct++ },
		OnClose:        func() { managedClose++ },
	})
	h.Frame()
	if !h.HasText("Managed v2") || !h.HasText("Native v2") {
		t.Fatalf("managed update interfered with native toast: %v", h.Texts())
	}

	// Managed expiry must only close the managed toast, leaving native intact.
	h.Advance(800 * time.Millisecond)
	if h.HasText("Managed v2") || managedClose != 1 {
		t.Fatalf("managed toast did not expire cleanly: texts=%v managedClose=%d", h.Texts(), managedClose)
	}
	if !h.HasText("Native v2") || nativeClose != 0 {
		t.Fatalf("managed expiry closed colliding native toast: texts=%v nativeClose=%d", h.Texts(), nativeClose)
	}

	// Re-open managed "sync" and verify native CloseToast("sync") only closes native.
	state.Show(notification.Notice{
		ID:             "sync",
		Title:          "Managed v3",
		Action:         "Managed action",
		Duration:       -1,
		NoPauseOnHover: true,
		OnAction:       func() { managedAct++ },
		OnClose:        func() { managedClose++ },
	})
	h.Frame()

	ctx.CloseToast("sync")
	h.Frame()
	if h.HasText("Native v2") || nativeClose != 1 {
		t.Fatalf("CloseToast(sync) did not close native toast: texts=%v nativeClose=%d", h.Texts(), nativeClose)
	}
	if !h.HasText("Managed v3") || managedClose != 1 {
		t.Fatalf("CloseToast(sync) closed managed toast: texts=%v managedClose=%d", h.Texts(), managedClose)
	}

	// Re-open native "sync" and verify state.Dismiss("sync") only closes managed.
	ctx.AddToast(ui.Toast{
		ID:       "sync",
		Title:    "Native v3",
		Action:   "Native action",
		Timeout:  -1,
		OnAction: func() { nativeAct++ },
		OnClose:  func() { nativeClose++ },
	})
	h.Frame()

	state.Dismiss("sync")
	h.Frame()
	if h.HasText("Managed v3") || managedClose != 2 {
		t.Fatalf("state.Dismiss(sync) did not close managed toast: texts=%v managedClose=%d", h.Texts(), managedClose)
	}
	if !h.HasText("Native v3") || nativeClose != 1 {
		t.Fatalf("state.Dismiss(sync) closed native toast: texts=%v nativeClose=%d", h.Texts(), nativeClose)
	}

	// Native action still invokes native callback.
	if err := h.Click("Native action"); err != nil {
		t.Fatal(err)
	}
	if nativeAct != 1 || managedAct != 0 || nativeClose != 2 {
		t.Fatalf("callback cross-talk: nativeAct=%d managedAct=%d nativeClose=%d", nativeAct, managedAct, nativeClose)
	}
}

func TestNotificationPushedOutCardPreservesOrderAfterChurn(t *testing.T) {
	var state notification.State
	var ctx *ui.Context

	h := testkit.New(t, func() {
		ctx = ui.Current()
		notification.Viewport(&state, notification.ViewportOptions{
			Stack: notification.StackExpanded,
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))

	// Keep one sticky notice open and churn transient notices first.
	state.Show(notification.Notice{ID: "sticky", Title: "Sticky", Duration: -1})
	h.Frame()
	for i := 0; i < 40; i++ {
		id := fmt.Sprintf("churn-%d", i)
		state.Show(notification.Notice{ID: id, Title: id, Duration: -1})
		h.Frame()
		state.Dismiss(id)
		h.Frame()
	}

	// Push "Sticky" out of the visible 3-card window with 3 native toasts, then close the newest native toast.
	ctx.AddToast(ui.Toast{ID: "n1", Title: "Native 1", Timeout: -1})
	ctx.AddToast(ui.Toast{ID: "n2", Title: "Native 2", Timeout: -1})
	ctx.AddToast(ui.Toast{ID: "n3", Title: "Native 3", Timeout: -1})
	h.Frame()
	if h.HasText("Sticky") {
		t.Fatal("expected Sticky to be temporarily pushed behind 3 newer native toasts")
	}
	ctx.CloseToast("n3")
	h.Frame()

	stickyBox, ok := h.Find("Sticky")
	if !ok {
		t.Fatal("Sticky did not reappear after newest native toast closed")
	}
	n1Box, ok := h.Find("Native 1")
	if !ok {
		t.Fatal("Native 1 missing")
	}
	// Expanded top-end column places older cards above newer cards (smaller Y).
	if !(stickyBox.Y < n1Box.Y) {
		t.Fatalf("re-shown Sticky lost chronological order: sticky.Y=%v native1.Y=%v", stickyBox.Y, n1Box.Y)
	}

	// Verify collapsible stack mode also preserves chronological depth order
	// (older Sticky tucked behind newer Native cards, Native 2 in front).
	var st2 notification.State
	var ctx2 *ui.Context
	h2 := testkit.New(t, func() {
		ctx2 = ui.Current()
		notification.Viewport(&st2, notification.ViewportOptions{
			Stack: notification.StackCollapsible,
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))

	st2.Show(notification.Notice{ID: "sticky", Title: "Sticky", Duration: -1})
	h2.Frame()
	for i := 0; i < 40; i++ {
		id := fmt.Sprintf("c-%d", i)
		st2.Show(notification.Notice{ID: id, Title: id, Duration: -1})
		h2.Frame()
		st2.Dismiss(id)
		h2.Frame()
	}
	ctx2.AddToast(ui.Toast{ID: "n1", Title: "Native 1", Timeout: -1})
	ctx2.AddToast(ui.Toast{ID: "n2", Title: "Native 2", Timeout: -1})
	ctx2.AddToast(ui.Toast{ID: "n3", Title: "Native 3", Timeout: -1})
	h2.Frame()
	ctx2.CloseToast("n3")
	h2.Frame()

	// Folded top-end collapsible stack keeps newest ("Native 2") in front (smallest Y)
	// and tucks older "Sticky" behind (larger Y).
	frontBox, ok := h2.Find("Native 2")
	if !ok {
		t.Fatal("Native 2 missing in collapsible stack")
	}
	backBox, ok := h2.Find("Sticky")
	if !ok {
		t.Fatal("Sticky did not reappear in collapsible stack")
	}
	if !(frontBox.Y < backBox.Y) {
		t.Fatalf("re-shown Sticky jumped ahead of newer Native 2 in collapsible stack: front.Y=%v sticky.Y=%v", frontBox.Y, backBox.Y)
	}
}

func TestNotificationReplacePauseResumeNearExpiry(t *testing.T) {
	var state notification.State
	closed := 0
	h := testkit.New(t, func() {
		notification.Viewport(&state, notification.ViewportOptions{})
	}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

	state.Show(notification.Notice{
		ID:             "exp",
		Title:          "Initial",
		Duration:       200 * time.Millisecond,
		NoPauseOnHover: false,
		OnClose:        func() { closed++ },
	})
	h.Frame()
	h.MoveTo(ui.Point{X: 2, Y: 390})
	h.Advance(150 * time.Millisecond)

	// Hover to pause right near expiry, then replace same ID with a longer deadline.
	r, ok := h.Find("Initial")
	if !ok {
		t.Fatal("initial notice missing before pause")
	}
	h.MoveTo(r.Center())
	h.Frame()
	state.Show(notification.Notice{
		ID:             "exp",
		Title:          "Extended",
		Duration:       time.Second,
		NoPauseOnHover: true,
		OnClose:        func() { closed++ },
	})
	h.Frame()
	h.MoveTo(ui.Point{X: 2, Y: 390})
	h.Advance(400 * time.Millisecond)
	if !h.HasText("Extended") || closed != 0 {
		t.Fatalf("extended notice closed early: texts=%v closed=%d", h.Texts(), closed)
	}
	h.Advance(700 * time.Millisecond)
	if h.HasText("Extended") || closed != 1 {
		t.Fatalf("extended notice failed to expire at new deadline: texts=%v closed=%d", h.Texts(), closed)
	}
}

func TestNotificationUnmountReleasesElementHandlesAndGuardsSameIDRemount(t *testing.T) {
	t.Run("unmount releases context strongly held by actionEl and closeEl", func(t *testing.T) {
		var state notification.State
		var weakCtx weak.Pointer[ui.Context]

		t.Run("window", func(t *testing.T) {
			shown := ui.NewSignal(true)
			h := testkit.New(t, func() {
				weakCtx = weak.Make(ui.Current())
				ui.Show(shown, func() {
					notification.Viewport(&state, notification.ViewportOptions{})
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

			state.Show(notification.Notice{
				ID:           "retain-check",
				Title:        "Retain check",
				Action:       "Undo",
				Duration:     5 * time.Second,
				ShowProgress: true,
			})
			h.Frame()
			if !h.HasText("Undo") {
				t.Fatal("notification action button did not mount")
			}

			shown.Set(false)
			h.Frame()
		})

		testkit.WaitUntil(t, nil, 500*time.Millisecond, func() bool {
			runtime.GC()
			return weakCtx.Value() == nil
		})
		runtime.KeepAlive(&state)
	})

	t.Run("same-ID card remount preserves newer handles on stale cleanup", func(t *testing.T) {
		var state notification.State
		gen := ui.NewSignal(0)
		h := testkit.New(t, func() {
			ui.DynamicOn(gen.Get, func(int) {
				notification.Viewport(&state, notification.ViewportOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
		h.SetLocale("en")

		state.Show(notification.Notice{
			ID:       "keep",
			Title:    "Keep notice",
			Action:   "Retry",
			Duration: -1,
		})
		state.Show(notification.Notice{
			ID:       "close-me",
			Title:    "Close notice",
			Action:   "DismissMe",
			Duration: -1,
		})
		h.Frame()

		// Remount viewport so new cards mount for the same IDs and stale card cleanups run.
		gen.Set(1)
		h.Frame()
		if !h.HasText("Retry") || !h.HasText("Close notice") {
			t.Fatalf("remounted cards missing: texts=%v", h.Texts())
		}

		// Tab to "Close notice"'s action button and dismiss via Escape;
		// focus handoff must land on "keep"'s new "Retry" actionEl handle.
		for range 6 {
			h.Key(0, ui.KeyTab)
			if h.Focused("DismissMe") {
				break
			}
		}
		if !h.Focused("DismissMe") {
			t.Fatal("failed to focus Close notice action button after viewport remount")
		}
		h.Key(0, ui.KeyEscape)
		h.Frame()
		h.Frame()
		if h.HasText("Close notice") {
			t.Fatal("Close notice was not dismissed")
		}
		if !h.Focused("Retry") {
			t.Fatal("focus handoff after same-ID remount did not focus new Retry actionEl (clobbered by stale cleanup)")
		}
	})
}

func TestNotificationPreFirstMountWindowHiddenClockAccounting(t *testing.T) {
	t.Run("hidden interval before first mount is not deducted", func(t *testing.T) {
		var state notification.State
		mountViewport := ui.NewSignal(false)
		closed := 0
		h := testkit.New(t, func() {
			ui.Button("Show").OnClick(func() {
				state.Show(notification.Notice{
					ID:             "pre",
					Title:          "Pre-mount notice",
					Duration:       2 * time.Second,
					NoPauseOnHover: true,
					OnClose:        func() { closed++ },
				})
			})
			ui.Show(mountViewport, func() {
				notification.Viewport(&state, notification.ViewportOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))

		if err := h.Click("Show"); err != nil {
			t.Fatal(err)
		}
		h.Advance(300 * time.Millisecond)
		h.SetWindowHidden(true)
		h.Frame()
		h.Advance(3 * time.Second)
		h.SetWindowHidden(false)
		h.Frame()

		mountViewport.Set(true)
		h.Frame()
		if !h.HasText("Pre-mount notice") || closed != 0 {
			t.Fatalf("hidden time before first mount expired notice prematurely: closed=%d texts=%v", closed, h.Texts())
		}
		h.Advance(1200 * time.Millisecond)
		if !h.HasText("Pre-mount notice") || closed != 0 {
			t.Fatalf("notice expired too early after first mount: closed=%d texts=%v", closed, h.Texts())
		}
		h.Advance(700 * time.Millisecond)
		if h.HasText("Pre-mount notice") || closed != 1 {
			t.Fatalf("notice did not expire on remaining time after first mount: closed=%d texts=%v", closed, h.Texts())
		}
	})

	t.Run("visible interval after unhide before first mount is deducted", func(t *testing.T) {
		var state notification.State
		mountViewport := ui.NewSignal(false)
		closed := 0
		var ctx *ui.Context
		h := testkit.New(t, func() {
			ctx = ui.Current()
			ui.Show(mountViewport, func() {
				notification.Viewport(&state, notification.ViewportOptions{})
			})
		}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
		_ = ctx

		h.SetWindowHidden(true)
		h.Frame()
		ctx.Post(func() {
			state.Show(notification.Notice{
				ID:             "pre-hidden",
				Title:          "Started hidden",
				Duration:       time.Second,
				NoPauseOnHover: true,
				OnClose:        func() { closed++ },
			})
		})
		h.Frame()
		h.Advance(2 * time.Second)
		h.SetWindowHidden(false)
		h.Frame()
		h.Advance(700 * time.Millisecond)

		mountViewport.Set(true)
		h.Frame()
		if !h.HasText("Started hidden") || closed != 0 {
			t.Fatalf("notice should still have ~300ms left on mount: closed=%d texts=%v", closed, h.Texts())
		}
		h.Advance(450 * time.Millisecond)
		if h.HasText("Started hidden") || closed != 1 {
			t.Fatalf("visible time after unhide before first mount was ignored: closed=%d texts=%v", closed, h.Texts())
		}
	})

	t.Run("closing window with pre-mount timed notice releases context", func(t *testing.T) {
		var state notification.State
		var weakCtx weak.Pointer[ui.Context]
		t.Run("window", func(t *testing.T) {
			h := testkit.New(t, func() {
				weakCtx = weak.Make(ui.Current())
				ui.Button("Show").OnClick(func() {
					state.Show(notification.Notice{
						ID:       "leak-check",
						Title:    "Pre-mount timed",
						Duration: 5 * time.Second,
					})
				})
			}, testkit.WithSize(640, 400), testkit.WithReduceMotion(true))
			if err := h.Click("Show"); err != nil {
				t.Fatal(err)
			}
			h.Frame()
		})
		testkit.WaitUntil(t, nil, 500*time.Millisecond, func() bool {
			runtime.GC()
			return weakCtx.Value() == nil
		})
		runtime.KeepAlive(&state)
	})
}
