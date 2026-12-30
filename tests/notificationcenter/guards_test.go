package notificationcenter_test

import (
	"runtime"
	"testing"
	"time"
	"weak"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func tester(t testing.TB, view func(), width, height float32, reduced ...bool) *ui.Tester {
	t.Helper()
	return testkit.New(t, view, testkit.WithoutTheme(), testkit.WithSize(width, height), testkit.WithReduceMotion(len(reduced) > 0 && reduced[0])).Tester
}

func buttonPoint(t *testing.T, tt *ui.Tester, name string) ui.Point {
	t.Helper()
	b, ok := tt.AccessByRole(ui.RoleButton, name)
	if !ok || b.Offscreen || b.Disabled {
		t.Fatalf("missing available button %q", name)
	}
	return ui.Point{X: b.Bounds.X + b.Bounds.W/2, Y: b.Bounds.Y + b.Bounds.H/2}
}

func TestBellCaptureAndDisableDuringPress(t *testing.T) {
	disabled := ui.NewSignal(false)
	var a, b int
	tt := tester(t, func() {
		ui.Row().Children(func() {
			notificationcenter.BellButton(0, notificationcenter.BellButtonOptions{Label: prop.Str("First"), OnClick: func() { a++ }})
			notificationcenter.BellButton(0, notificationcenter.BellButtonOptions{Label: prop.Str("Second"), OnClick: func() { b++ }}).Disabled(disabled)
		})
	}, 400, 320)
	first, second := buttonPoint(t, tt, "First"), buttonPoint(t, tt, "Second")
	for _, other := range []int{1, 2} {
		tt.PressButton(first, 0, 1)
		tt.PressButton(second, other, 1)
		tt.ReleaseButton(second, 0)
		tt.ReleaseButton(second, other)
	}
	tt.Press(second, 0)
	disabled.Set(true)
	tt.Frame()
	tt.Release(second)
	disabled.Set(false)
	tt.Frame()
	if a != 0 || b != 0 {
		t.Fatalf("retired press dispatched to %d, %d", a, b)
	}
	tt.ClickAt(second)
	if a != 0 || b != 1 {
		t.Fatalf("fresh primary activation sent %d, %d", a, b)
	}
}

func TestBellRingsWithoutRebuildingAndStopsOnExit(t *testing.T) {
	count := ui.NewSignal(1)
	mounted := ui.NewSignal(true)
	tt := tester(t, func() {
		ui.Show(mounted, func() {
			notificationcenter.BellButton(count.Get, notificationcenter.BellButtonOptions{Label: prop.Str("Activity")})
		})
	}, 420, 360)
	count.Set(2)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	before := tt.Stats()
	tt.Advance(40 * time.Millisecond)
	after := tt.Stats()
	if !tt.FrameRequested() || before.Made != after.Made || before.Measured != after.Measured || before.Arranged != after.Arranged {
		t.Fatalf("bell motion changed layout or stopped early, before=%+v after=%+v", before, after)
	}
	mounted.Set(false)
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FrameRequested() || tt.Timers() != 0 {
		t.Fatalf("bell kept running with %d timers", tt.Timers())
	}
}

func TestCenterRepeatedEscapeDismissAndIdle(t *testing.T) {
	stState := notificationcenter.NewState()
	if err := stState.SetItems([]notificationcenter.Item{{ID: "one", Title: "First"}}); err != nil {
		t.Fatal(err)
	}
	stState.SetOpen(true)
	var intents int
	tt := tester(t, func() {
		notificationcenter.Center(stState, notificationcenter.Options{OnIntent: func(notificationcenter.Intent) { intents++ }})
	}, 640, 540)
	tt.ClickAt(buttonPoint(t, tt, "全部标为已读"))
	if intents != 1 {
		t.Fatalf("mark-all got %d intents", intents)
	}
	for range 5 {
		tt.Key(0, ui.KeyEscape)
		if stState.Open.Peek() {
			t.Fatal("Escape failed to dismiss")
		}
		stState.SetOpen(true)
		tt.Frame()
	}
	tt.Key(0, ui.KeyEscape)
	tt.MoveTo(ui.Point{X: 560, Y: 460})
	tt.Advance(time.Second)
	if tt.Timers() != 0 || tt.FrameRequested() || intents != 1 {
		t.Fatalf("dismissal left timers=%d intents=%d", tt.Timers(), intents)
	}
}

func TestInitiallyUnavailableCenterDoesNotReopen(t *testing.T) {
	for _, cause := range []string{"hidden", "clipped", "chained", "ancestor"} {
		t.Run(cause, func(t *testing.T) {
			hidden := ui.NewSignal(true)
			state := notificationcenter.NewState()
			state.Open.Set(true)
			tt := tester(t, func() {
				ui.Column().Style(st.Size(260, 160), st.Overflow(st.Clip)).Hidden(func() bool { return cause == "hidden" && hidden.Get() }).Disabled(func() bool { return cause == "ancestor" && hidden.Get() }).Children(func() {
					ui.Box().Style(st.Height(func() float32 {
						if cause == "clipped" && hidden.Get() {
							return 192
						}
						return 0
					}), st.NoShrink(true))
					notificationcenter.Center(state, notificationcenter.Options{}).Disabled(func() bool { return cause == "chained" && hidden.Get() })
				})
			}, 640, 540)
			tt.Frame()
			if state.Open.Peek() {
				t.Fatal("initially unavailable center stayed open")
			}
			hidden.Set(false)
			tt.Frame()
			if state.Open.Peek() {
				t.Fatal("restoring the trigger replayed the popover")
			}
			tt.ClickAt(buttonPoint(t, tt, "通知，0 条未读"))
			if !state.Open.Peek() {
				t.Fatal("fresh trigger click did not open the center")
			}
		})
	}
}

func TestRetiredNotificationReleasesItsContent(t *testing.T) {
	s := notificationcenter.NewState()
	s.Open.Set(true)
	icon := ui.MustParseSVG([]byte(`<svg viewBox="0 0 24 24"><path d="M1 1H23V23H1Z"/></svg>`))
	retired := weak.Make(icon)
	if err := s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Previous", Icon: icon}}); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() { notificationcenter.Center(s, notificationcenter.Options{}) }, 640, 540, true)
	for _, id := range []string{"b", "c"} {
		if err := s.SetItems([]notificationcenter.Item{{ID: id, Title: "Current"}}); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	tt.Advance(time.Second)
	runtime.GC()
	if retired.Value() != nil {
		t.Fatal("retired notification still holds its icon")
	}
	runtime.KeepAlive(tt)
}

func TestKeyboardActionConsumesHeldPress(t *testing.T) {
	f := newActionCenter(t, notificationcenter.Item{ID: "a", Title: "First"}, notificationcenter.Item{ID: "b", Title: "Second", Read: true})
	pt := buttonPoint(t, f.tester, "全部标为已读")
	f.tester.Press(pt, 0)
	f.tester.Key(0, ui.KeyEnter)
	f.tester.Release(pt)
	if len(f.intents) != 1 || !f.intents[0].Read {
		t.Fatalf("keyboard action replayed by release, got %+v", f.intents)
	}
	f.tester.ClickAt(pt)
	if len(f.intents) != 2 {
		t.Fatalf("next primary click delivered %d intents in total", len(f.intents))
	}
}

func TestNotificationCenterDisabledContract(t *testing.T) {
	t.Run("BellButton", func(t *testing.T) {
		count := ui.NewSignal(2)
		clicks := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				return notificationcenter.BellButton(count.Get, notificationcenter.BellButtonOptions{
					Label:   prop.Str("Bell"),
					OnClick: func() { clicks++ },
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				count.Set(3)
				h.Frame()
				count.Set(2)
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				_ = h.Click("Bell")
				h.Frame()
			},
			Fires: func() int { return clicks },
		})
	})

	t.Run("Center", func(t *testing.T) {
		states := []*notificationcenter.State{notificationcenter.NewState(), notificationcenter.NewState()}
		for _, st := range states {
			if err := st.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha"}}); err != nil {
				t.Fatal(err)
			}
		}
		buildIdx := 0
		var s *notificationcenter.State
		toggles := 0
		testkit.AssertDisabledContractWith(t, testkit.DisabledContractConfig{
			Build: func() ui.Element {
				s = states[buildIdx%len(states)]
				buildIdx++
				return notificationcenter.Center(s, notificationcenter.Options{
					Labels: notificationcenter.Labels{Title: prop.Str("Inbox")},
				})
			},
			ChurnInternal: func(h *testkit.Harness) {
				_ = s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha", Preview: "Updated"}})
				h.Frame()
				_ = s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha"}})
				h.Frame()
			},
			Trigger: func(h *testkit.Harness) {
				before := s.Open.Peek()
				for _, node := range h.AccessAll() {
					if node.Role == ui.RoleButton {
						h.ClickAt(node.Bounds.Center())
						break
					}
				}
				h.Frame()
				if s.Open.Peek() != before {
					toggles++
				}
			},
			Fires: func() int { return toggles },
		})
	})
}

func TestBellDismissDuringPress(t *testing.T) {
	st := notificationcenter.NewState()
	var bell ui.Element
	h := testkit.New(t, func() {
		bell = notificationcenter.Center(st, notificationcenter.Options{})
	}, testkit.WithSize(640, 720), testkit.WithReduceMotion(true))

	pt := bell.Bounds().Center()
	h.ClickAt(pt)
	h.Press(pt, 0)
	if !st.Open.Peek() {
		t.Fatal("setup")
	}

	h.Key(0, ui.KeyEscape)
	if st.Open.Peek() {
		t.Fatal("Escape")
	}

	h.Release(pt)
	if st.Open.Peek() {
		t.Fatal("release reopened popup")
	}
	h.ClickAt(pt)
	if !st.Open.Peek() {
		t.Fatal("fresh click did not open popup")
	}
	h.ClickAt(pt)
	if st.Open.Peek() {
		t.Fatal("second click did not close popup")
	}
}
