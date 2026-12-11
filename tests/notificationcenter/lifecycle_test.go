package notificationcenter_test

import (
	"fmt"
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProjectionChangeReturnsFocusToAll(t *testing.T) {
	s := notificationcenter.State{Open: ui.NewSignal(true)}
	items := []notificationcenter.Item{{ID: "read", Title: "Read item", Read: true}}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	labels := ui.NewSignal(notificationcenter.Labels{})
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		notificationcenter.Center(&s, notificationcenter.Options{LabelsFunc: labels.Get, ReduceMotion: true})
	}, 640, 720)
	click(t, tt, "Read item")
	s.UnreadOnly.Set(true)
	tt.Frame()
	if all, _ := tt.AccessByRole(ui.RoleButton, "全部"); !all.Focused {
		t.Fatal("externally filtered row lost focus without a fallback")
	}
	labels.Set(notificationcenter.Labels{All: "Everything"})
	tt.Frame()
	if all, _ := tt.AccessByRole(ui.RoleButton, labels.Peek().All); !all.Focused {
		t.Fatal("renaming the filter lost its focus")
	}
	labels.Set(notificationcenter.Labels{All: "Everything", Unread: "Everything"})
	tt.Frame()
}

func TestRefreshReturnsFocusFromDisabledRowAction(t *testing.T) {
	s := notificationcenter.State{Open: ui.NewSignal(true)}
	item := notificationcenter.Item{ID: "a", Title: "Alpha", Action: "View result"}
	if err := s.SetItems([]notificationcenter.Item{item}); err != nil {
		t.Fatal(err)
	}
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		notificationcenter.Center(&s, notificationcenter.Options{ReduceMotion: true, OnAction: func(string) {}})
	}, 640, 720)
	row, _ := tt.AccessByRole(ui.RoleButton, item.Title)
	tt.MoveTo(ui.Point{X: row.Bounds.X + 12, Y: row.Bounds.Y + row.Bounds.H/2})
	click(t, tt, item.Action)
	if view, _ := tt.AccessByRole(ui.RoleButton, item.Action); !view.Focused {
		t.Fatal("row action did not take focus")
	}
	item.Title = "Alpha refreshed"
	item.Action = ""
	if err := s.SetItems([]notificationcenter.Item{item}); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if row, _ := tt.AccessByRole(ui.RoleButton, item.Title); !row.Focused {
		t.Fatal("disabling a focused action did not return focus to its row")
	}
}

func TestOutsidePressAndTriggerRemountPreserveHostFocus(t *testing.T) {
	for _, dismiss := range []string{"outside press", "unmount"} {
		t.Run(dismiss, func(t *testing.T) {
			s := notificationcenter.State{Open: ui.NewSignal(true)}
			mounted := ui.NewSignal(true)
			value := ui.NewSignal("")
			tt := tester(t, func() {
				ui.Current().SetTheme(theme.Theme(false))
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill)).Style(st.Padding(24)).Children(func() {
					ui.TextInput(value).Label("Host input").Style(st.Size(200, 32))
					ui.Show(mounted, func() {
						notificationcenter.Center(&s, notificationcenter.Options{ReduceMotion: true})
					})
				})
			}, 640, 720)
			if dismiss == "unmount" {
				mounted.Set(false)
				tt.Frame()
				if s.Open.Peek() {
					t.Fatal("unmount did not close the center")
				}
			}
			if err := tt.Click("Host input"); err != nil {
				t.Fatal(err)
			}
			mounted.Set(true)
			tt.Frame()
			tt.Type("kept")
			if s.Open.Peek() || value.Peek() != "kept" {
				t.Fatalf("open=%v, host input=%q after typing", s.Open.Peek(), value.Peek())
			}
		})
	}
}

func TestDetailStaysSettledAfterEnablingMotion(t *testing.T) {
	s := notificationcenter.State{Open: ui.NewSignal(true)}
	if err := s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha", Detail: "Detail text"}}); err != nil {
		t.Fatal(err)
	}
	reduced := ui.NewSignal(false)
	tt := tester(t, func() {
		ui.Current().SetTheme(theme.Theme(false))
		notificationcenter.Center(&s, notificationcenter.Options{ReduceMotionFunc: reduced.Get})
	}, 640, 720)
	reduced.Set(true)
	tt.Frame()
	click(t, tt, "Alpha")
	before, _ := tt.AccessByRole(ui.RoleGroup, "Alpha")
	reduced.Set(false)
	tt.Frame()
	after, _ := tt.AccessByRole(ui.RoleGroup, "Alpha")
	if before.Bounds.H != after.Bounds.H || tt.FrameRequested() {
		t.Fatalf("completed disclosure replayed: row height %v to %v, pending=%v", before.Bounds.H, after.Bounds.H, tt.FrameRequested())
	}
}

func TestHiddenWindowClosesCenterWithoutReopening(t *testing.T) {
	s := notificationcenter.State{Open: ui.NewSignal(true)}
	tt := tester(t, func() {
		notificationcenter.Center(&s, notificationcenter.Options{})
	}, 640, 720)
	tt.SetWindowHidden(true)
	if s.Open.Peek() {
		t.Fatal("hidden window retained the open panel")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RolePopup, "通知"); s.Open.Peek() || ok || tt.FrameRequested() {
		t.Fatal("shown window reopened the panel or retained animation work")
	}
}

func TestNotificationRowsRetireAcrossItemTurnover(t *testing.T) {
	s := notificationcenter.State{Open: ui.NewSignal(true)}
	setItems := func(revision int) {
		t.Helper()
		items := make([]notificationcenter.Item, 3)
		for i := range items {
			title := fmt.Sprintf("Update %d-%d", revision, i)
			items[i] = notificationcenter.Item{ID: title, Title: title}
		}
		if err := s.SetItems(items); err != nil {
			t.Fatal(err)
		}
	}
	setItems(0)

	tt := tester(t, func() {
		notificationcenter.Center(&s, notificationcenter.Options{ReduceMotion: true})
	}, 640, 720)
	tt.Frame()
	registered := func() int { return len(tt.AccessAll()) }
	want := registered()
	for i := 1; i <= 20; i++ {
		setItems(i)
		tt.Frame()
		if !tt.HasText(fmt.Sprintf("Update %d-2", i)) {
			t.Fatalf("replacement snapshot %d did not render", i)
		}
		if registered() != want {
			t.Fatalf("snapshot %d registered %d accessible nodes, want %d", i, registered(), want)
		}
	}
	s.Open.Set(false)
	tt.Frame()
	setItems(21)
	s.Open.Set(true)
	tt.Frame()
	if registered() != want || !tt.HasText("Update 21-2") {
		t.Fatalf("reopen after turnover registered %d accessible nodes, want %d", registered(), want)
	}
}

func TestUnmountClosesReplacementStateAtStableKey(t *testing.T) {
	first := notificationcenter.State{Open: ui.NewSignal(true)}
	next := notificationcenter.State{Open: ui.NewSignal(true)}
	owner := ui.NewSignal(&first)
	mounted := ui.NewSignal(true)
	var triggerID uint64
	tt := tester(t, func() {
		ui.Show(mounted, func() {
			triggerID = notificationcenter.Center(nil, notificationcenter.Options{StateFunc: owner.Get, ReduceMotion: true}).ID()
		})
	}, 640, 480)
	firstID := triggerID
	owner.Set(&next)
	tt.Frame()
	if firstID == 0 || triggerID != firstID || !next.Open.Peek() {
		t.Fatal("replacement did not mount open at the original trigger identity")
	}
	if first.Open.Peek() {
		t.Error("the replaced owner stayed open")
	}
	mounted.Set(false)
	tt.Frame()
	if next.Open.Peek() {
		t.Fatal("the replacement owner stayed open after unmount")
	}
}

func TestCenterRetiresUnavailableTrigger(t *testing.T) {
	for _, cause := range []string{"direct", "ancestor", "late ancestor", "hidden"} {
		t.Run(cause, func(t *testing.T) {
			s := notificationcenter.State{Open: ui.NewSignal(true)}
			unavailable := ui.NewSignal(false)
			tt := tester(t, func() {
				route := ui.Column().Style(st.Size(200, 70)).Disabled(func() bool { return unavailable.Get() && cause == "ancestor" }).
					Hidden(func() bool { return unavailable.Get() && cause == "hidden" })
				route.Children(func() {
					notificationcenter.Center(&s, notificationcenter.Options{
						DisabledFunc: func() bool { return unavailable.Get() && cause == "direct" }, ReduceMotion: true,
					})
				})
				if cause == "late ancestor" {
					route.Disabled(unavailable)
				}
			}, 640, 720)
			if !s.Open.Peek() {
				t.Fatal("initial panel did not open")
			}
			unavailable.Set(true)
			tt.Frame()
			if s.Open.Peek() {
				t.Fatal("unavailable trigger retained open state")
			}
			if cause != "hidden" {
				if trigger, ok := tt.AccessByRole(ui.RoleButton, "通知，0 条未读"); !ok || trigger.Expanded {
					t.Fatal("disabled notification trigger must be present and collapsed")
				}
			}
			unavailable.Set(false)
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RolePopup, "通知"); s.Open.Peek() || ok {
				t.Fatal("restoring the trigger reopened the discarded popup")
			}
		})
	}
}
