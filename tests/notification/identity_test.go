package notification_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func TestNotificationReplacementDuringPress(t *testing.T) {
	for _, key := range []bool{false, true} {
		t.Run(fmt.Sprintf("keyboard=%t", key), func(t *testing.T) {
			var st notification.State
			h := testkit.New(t, func() { notification.Viewport(&st, notification.ViewportOptions{}) }, testkit.WithReduceMotion(true))
			var calls string
			n := notification.Notice{
				ID: "edit", Title: "Draft", Action: "Open", Duration: -1,
				OnClose:  func() { calls += "close" },
				OnAction: func() { calls += "old" },
			}
			st.Show(n)
			h.Frame()
			b, ok := h.AccessByRole(ui.RoleButton, "Open")
			if !ok {
				t.Fatal("missing action")
			}
			if key {
				h.Key(0, ui.KeyTab)
				if !h.Focused("Open") {
					t.Fatal("missing focus")
				}
				h.KeyPress(0, ui.KeySpace)
			} else {
				h.Press(b.Bounds.Center(), 0)
			}
			n.Action = "Edit"
			n.OnAction = func() { calls += "edit" }
			st.Show(n)
			h.Frame()
			if key {
				h.KeyRelease(0, ui.KeySpace)
			} else {
				h.Release(b.Bounds.Center())
			}
			h.Frame()
			if calls != "" || !h.HasText("Edit") {
				t.Fatalf("stale release: %q, %v", calls, h.Texts())
			}
			if err := h.Click("Edit"); err != nil || calls != "closeedit" {
				t.Fatalf("fresh click: %v, %q", err, calls)
			}
		})
	}
}

func TestNotificationRemountClock(t *testing.T) {
	for _, hidden := range []bool{false, true} {
		t.Run(fmt.Sprintf("hidden=%t", hidden), func(t *testing.T) {
			var st notification.State
			mounted := ui.NewSignal(true)
			h := testkit.New(t, func() {
				ui.Show(mounted, func() { notification.Viewport(&st, notification.ViewportOptions{}) })
			}, testkit.WithReduceMotion(true))
			st.Show(notification.Notice{
				Title: "First", Duration: time.Second,
				OnClose: func() { st.Show(notification.Notice{ID: "second", Title: "Renewed", Duration: -1}) },
			})
			st.Show(notification.Notice{ID: "second", Title: "Second", Duration: time.Second})
			h.Frame()
			mounted.Set(false)
			h.Frame()
			h.Advance(200 * time.Millisecond)
			if hidden {
				h.SetWindowHidden(true)
				h.Frame()
			}
			h.Advance(2 * time.Second)
			if hidden {
				h.SetWindowHidden(false)
				h.Frame()
			}
			mounted.Set(true)
			h.SettleFrames(3)
			if hidden {
				if !h.HasText("Second") {
					t.Fatalf("hidden time deducted: %v", h.Texts())
				}
				h.Advance(900 * time.Millisecond)
			}
			if !h.HasText("Renewed") {
				t.Fatalf("renewal lost: %v", h.Texts())
			}
		})
	}
}

func TestNotificationGeneratedIDSkipsActive(t *testing.T) {
	var st notification.State
	h := testkit.New(t, func() { notification.Viewport(&st, notification.ViewportOptions{}) })
	first := st.Show(notification.Notice{Title: "First"})
	reserved := strings.TrimSuffix(first, "-1") + "-2"
	st.Show(notification.Notice{ID: reserved, Title: "Reserved"})
	if got := st.Show(notification.Notice{Title: "Third"}); got == reserved {
		t.Fatal("duplicate ID", got)
	}
	st.Dismiss(reserved)
	h.Frame()
	if !h.HasText("Third") {
		t.Fatal("dismissed unrelated notice")
	}
}

func TestNotificationPersistentReplacementStopsRepaint(t *testing.T) {
	var st notification.State
	h := testkit.New(t, func() { notification.Viewport(&st, notification.ViewportOptions{}) }, testkit.WithReduceMotion(true))
	st.Show(notification.Notice{ID: "job", Title: "Saving", ShowProgress: true})
	h.SettleFrames(2)
	if h.Timers() < 2 {
		t.Fatal("missing progress timer")
	}
	st.Show(notification.Notice{ID: "job", Title: "Saved", Duration: -1})
	if h.Timers() != 0 {
		t.Fatal("stale timers", h.Timers())
	}
}

func TestNotificationHostFocusWins(t *testing.T) {
	for _, overlay := range []bool{false, true} {
		t.Run(fmt.Sprintf("overlay=%t", overlay), func(t *testing.T) {
			var st notification.State
			var host ui.Element
			h := testkit.New(t, func() {
				mountHost := func() { host = ui.Button("Host") }
				if overlay {
					ui.Overlay(mountHost)
				} else {
					mountHost()
				}
				notification.Viewport(&st, notification.ViewportOptions{})
			}, testkit.WithReduceMotion(true))
			st.Show(notification.Notice{ID: "first", Title: "First", Action: "Reply", Duration: -1, OnClose: func() { host.Focus() }})
			st.Show(notification.Notice{Title: "Second", Action: "Open", Duration: -1})
			h.Frame()
			for range 5 {
				h.Key(0, ui.KeyTab)
				if h.Focused("Reply") {
					break
				}
			}
			if !h.Focused("Reply") {
				t.Fatal("missing focus")
			}
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(3)
			if !h.Focused("Host") || !h.HasText("Second") {
				t.Fatalf("handoff stole host focus, remaining action focused=%t, texts=%v", h.Focused("Open"), h.Texts())
			}
		})
	}
}

func TestNotificationHoveredEviction(t *testing.T) {
	for _, source := range []string{"managed", "native", "nativeWithState"} {
		t.Run(source, func(t *testing.T) {
			var c *ui.Context
			st := new(notification.State)
			if source == "native" {
				st = nil
			}
			h := testkit.New(t, func() {
				c = ui.Current()
				notification.Viewport(st, notification.ViewportOptions{})
			}, testkit.WithReduceMotion(true), testkit.WithSize(640, 320))
			h.SetLocale("en")
			for i := range 12 {
				title := fmt.Sprint("Notice ", i)
				if source == "managed" {
					st.Show(notification.Notice{Title: title, Duration: -1})
				} else {
					c.AddToast(ui.Toast{Title: title, Timeout: -1})
				}
				h.Frame()
				if i == 2 {
					h.MustHover("Notice 0")
				}
			}
			if got := len(closeButtonsSortedByY(h)); got != 3 {
				t.Fatalf("visible close buttons: %d", got)
			}
		})
	}
}

func TestNotificationNativeReopenOrder(t *testing.T) {
	var c *ui.Context
	h := testkit.New(t, func() {
		c = ui.Current()
		notification.Viewport(nil, notification.ViewportOptions{Stack: notification.StackCollapsible})
	}, testkit.WithReduceMotion(true))
	show := func(id string) { c.AddToast(ui.Toast{ID: id, Title: id, Action: "Open " + id, Timeout: -1}); h.Frame() }
	show("A")
	show("B")
	c.CloseToast("A")
	h.SettleFrames(3)
	show("A")
	if _, ok := h.AccessByRole(ui.RoleButton, "Open A"); !ok {
		t.Fatal("reopened card tucked behind older card")
	}
}

func TestNotificationResizeAfterShrink(t *testing.T) {
	var st notification.State
	h := testkit.New(t, func() { notification.Viewport(&st, notification.ViewportOptions{}) }, testkit.WithSize(640, 580))
	st.Show(notification.Notice{Title: "Summary", Description: strings.Repeat("Description ", 8), Duration: -1})
	id := st.Show(notification.Notice{Title: "Last", Duration: -1})
	h.Frame()
	testkit.Settle(t, h, 120)
	st.Dismiss(id)
	h.Frame()
	testkit.Settle(t, h, 120)
	before := cardBoundsByTitle(t, h, "Summary")
	h.Resize(230, 580)
	h.SettleFrames(2)
	if cardBoundsByTitle(t, h, "Summary").H <= before.H {
		t.Fatal("expected description to wrap")
	}
	if h.Animating() {
		t.Fatal("unrelated resize still animates after dismissal")
	}
}

func TestNotificationActionTooltipTracksTruncation(t *testing.T) {
	for _, tc := range []struct {
		width int
		label string
		cut   bool
	}{{640, strings.Repeat("i", 22), false}, {180, strings.Repeat("W", 18), true}} {
		t.Run(fmt.Sprint(tc.width), func(t *testing.T) {
			var st notification.State
			h := testkit.New(t, func() { notification.Viewport(&st, notification.ViewportOptions{}) }, testkit.WithReduceMotion(true), testkit.WithSize(float32(tc.width), 400))
			st.Show(notification.Notice{Title: "Draft", Action: tc.label, Duration: -1})
			h.SettleFrames(3)
			b, ok := h.AccessByRole(ui.RoleButton, tc.label)
			if !ok {
				t.Fatal("missing action")
			}
			h.MoveTo(b.Bounds.Center())
			h.Advance(time.Second)
			if _, ok := h.AccessByRole(ui.RoleTooltip, tc.label); ok != tc.cut {
				t.Fatalf("tooltip present = %t, want %t", ok, tc.cut)
			}
		})
	}
}

func TestNotificationNativeHandoffUsesCurrentContent(t *testing.T) {
	var st notification.State
	native := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.DynamicOn(native.Get, func(on bool) {
			if on {
				ui.ToastViewport(func(ui.Element) {})
			} else {
				notification.Viewport(&st, notification.ViewportOptions{})
			}
		})
	}, testkit.WithReduceMotion(true))
	st.Show(notification.Notice{ID: "draft", Title: "Draft", Action: "Open", Duration: -1})
	h.Frame()
	st.Show(notification.Notice{ID: "draft", Title: "Saved", Action: "Edit", Duration: -1})
	h.Frame()
	native.Set(true)
	h.SettleFrames(2)
	if h.HasText("Open") || !h.HasText("Edit") {
		t.Fatalf("native handoff: %v", h.Texts())
	}
}

func BenchmarkNotificationCountdown(b *testing.B) {
	var st notification.State
	tt := ui.NewTester(func() { notification.Viewport(&st, notification.ViewportOptions{}) }, 640, 400)
	defer tt.Close()
	for range 3 {
		st.Show(notification.Notice{Title: "Saving", Tone: notification.Info, Duration: time.Hour, ShowProgress: true})
	}
	tt.Advance(time.Second)
	b.ReportAllocs()
	for b.Loop() {
		tt.Frame()
		tt.Frame()
	}
}

func BenchmarkNotificationStackRotation(b *testing.B) {
	var st notification.State
	tt := ui.NewTesterWith(func() {
		notification.Viewport(&st, notification.ViewportOptions{Stack: notification.StackCollapsible, Placement: notification.BottomEnd})
	}, 640, 400, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	defer tt.Close()
	b.ReportAllocs()
	for b.Loop() {
		st.Show(notification.Notice{Title: "Ready", Duration: -1})
		tt.Frame()
	}
}

func TestNotificationCloseReplacementDuringPress(t *testing.T) {
	for _, key := range []bool{false, true} {
		t.Run(fmt.Sprintf("keyboard=%t", key), func(t *testing.T) {
			var st notification.State
			h := testkit.New(t, func() { notification.Viewport(&st, notification.ViewportOptions{}) }, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			var oldCloses, newCloses int
			st.Show(notification.Notice{
				ID:       "job",
				Title:    "Draft",
				Duration: -1,
				OnClose:  func() { oldCloses++ },
			})
			h.Frame()

			closeBtn, ok := h.AccessByRole(ui.RoleButton, "Close notification")
			if !ok {
				t.Fatal("missing close button")
			}
			if key {
				h.Key(0, ui.KeyTab)
				if !h.Focused("Close notification") {
					t.Fatal("close button did not receive focus")
				}
				h.KeyPress(0, ui.KeySpace)
			} else {
				h.Press(closeBtn.Bounds.Center(), 0)
			}

			st.Show(notification.Notice{
				ID:       "job",
				Title:    "Published",
				Duration: -1,
				OnClose:  func() { newCloses++ },
			})
			h.Frame()

			if key {
				h.KeyRelease(0, ui.KeySpace)
			} else {
				h.Release(closeBtn.Bounds.Center())
			}
			h.Frame()

			if oldCloses != 0 || newCloses != 0 || !h.HasText("Published") {
				t.Fatalf("cross-generation close release dismissed replaced notice: old=%d new=%d texts=%v", oldCloses, newCloses, h.Texts())
			}
			if err := h.Click("Close notification"); err != nil || newCloses != 1 || h.HasText("Published") {
				t.Fatalf("fresh close click failed: err=%v new=%d texts=%v", err, newCloses, h.Texts())
			}
		})
	}
}

func TestNotificationCanceledPressDoesNotSwallowNextDirectActivation(t *testing.T) {
	for _, mode := range []string{"outside_release", "pointer_cancel"} {
		t.Run(mode, func(t *testing.T) {
			var st notification.State
			h := testkit.New(t, func() { notification.Viewport(&st, notification.ViewportOptions{}) }, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			oldAct, newAct := 0, 0
			st.Show(notification.Notice{
				ID:       "job",
				Title:    "Draft",
				Action:   "Open",
				Duration: -1,
				OnAction: func() { oldAct++ },
			})
			h.Frame()

			btn, ok := h.AccessByRole(ui.RoleButton, "Open")
			if !ok {
				t.Fatal("missing action button")
			}
			h.Press(btn.Bounds.Center(), 0)
			if mode == "pointer_cancel" {
				h.CancelPress()
			} else {
				h.Release(ui.Point{X: 2, Y: 2})
			}
			h.Frame()

			st.Show(notification.Notice{
				ID:       "job",
				Title:    "Published",
				Action:   "Edit",
				Duration: -1,
				OnAction: func() { newAct++ },
			})
			h.Frame()

			// Ensure button is focused and trigger direct activation without a new
			// pointer/Space press (same engine activate() path as assistive tech Press).
			if !h.Focused("Edit") {
				if err := h.Focus("Edit"); err != nil {
					t.Fatal(err)
				}
			}
			h.KeyRepeat(0, ui.KeyEnter)
			h.Frame()
			if oldAct != 0 || newAct != 1 || h.HasText("Published") {
				t.Fatalf("canceled press swallowed first direct activation: oldAct=%d newAct=%d texts=%v", oldAct, newAct, h.Texts())
			}
		})
	}
}

func TestNotificationFocusFollowsInPlaceUpdate(t *testing.T) {
	var st notification.State
	h := testkit.New(t, func() { notification.Viewport(&st, notification.ViewportOptions{}) }, testkit.WithReduceMotion(true))
	next := notification.Notice{ID: "next", Title: "Second", Action: "Open", Duration: -1}
	st.Show(notification.Notice{
		ID: "first", Title: "First", Action: "Reply", Duration: -1,
		OnClose: func() {
			next.Title = "Updated"
			st.Show(next)
		},
	})
	st.Show(next)
	h.Frame()
	h.MustFocus("Reply")
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(3)
	if !h.Focused("Open") || !h.HasText("Updated") {
		t.Fatal("updated notice lost handoff")
	}
}
