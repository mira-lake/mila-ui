package notificationcenter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestProjectionChangeReturnsFocusToAll(t *testing.T) {
	s := notificationcenter.State{Open: true}
	items := []notificationcenter.Item{{ID: "read", Title: "Read item", Read: true}}
	if err := s.SetItems(items); err != nil {
		t.Fatal(err)
	}
	var labels notificationcenter.Labels
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		notificationcenter.Center(c, &s, notificationcenter.Options{Labels: labels, ReduceMotion: true})
	}, 640, 720)
	click(t, tt, "Read item")
	s.UnreadOnly = true
	tt.Frame()
	if all, _ := tt.AccessByRole(ui.RoleButton, "All"); !all.Focused {
		t.Fatal("externally filtered row lost focus without a fallback")
	}
	labels.All = "Everything"
	tt.Frame()
	if all, _ := tt.AccessByRole(ui.RoleButton, labels.All); !all.Focused {
		t.Fatal("renaming the filter lost its focus")
	}
	labels.Unread = labels.All
	tt.Frame()
}

func TestRefreshReturnsFocusFromDisabledRowAction(t *testing.T) {
	s := notificationcenter.State{Open: true}
	item := notificationcenter.Item{ID: "a", Title: "Alpha", Action: "View result"}
	if err := s.SetItems([]notificationcenter.Item{item}); err != nil {
		t.Fatal(err)
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		notificationcenter.Center(c, &s, notificationcenter.Options{ReduceMotion: true, OnAction: func(string) {}})
	}, 640, 720)
	row, _ := tt.AccessByRole(ui.RoleButton, item.Title)
	tt.Move(row.Bounds.X+12, row.Bounds.Y+row.Bounds.H/2)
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
			s := notificationcenter.State{Open: true}
			mounted := true
			var value string
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).Fill().Padding(24).Children(func() {
					ui.TextInput(c, &value).Label("Host input").Size(200, 32)
					if mounted {
						notificationcenter.Center(c, &s, notificationcenter.Options{ReduceMotion: true})
					}
				})
			}, 640, 720)
			if dismiss == "unmount" {
				mounted = false
				tt.Frame()
				if s.Open {
					t.Fatal("unmount did not close the center")
				}
			}
			if err := tt.Click("Host input"); err != nil {
				t.Fatal(err)
			}
			mounted = true
			tt.Frame()
			tt.Type("kept")
			if s.Open || value != "kept" {
				t.Fatalf("open=%v, host input=%q after typing", s.Open, value)
			}
		})
	}
}

func TestDetailStaysSettledAfterEnablingMotion(t *testing.T) {
	s := notificationcenter.State{Open: true}
	if err := s.SetItems([]notificationcenter.Item{{ID: "a", Title: "Alpha", Detail: "Detail text"}}); err != nil {
		t.Fatal(err)
	}
	var reduced bool
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		notificationcenter.Center(c, &s, notificationcenter.Options{ReduceMotion: reduced})
	}, 640, 720)
	reduced = true
	tt.Frame()
	click(t, tt, "Alpha")
	before, _ := tt.AccessByRole(ui.RoleGroup, "Alpha")
	reduced = false
	tt.Frame()
	after, _ := tt.AccessByRole(ui.RoleGroup, "Alpha")
	if before.Bounds.H != after.Bounds.H || tt.FramePending() {
		t.Fatalf("completed disclosure replayed: row height %v to %v, pending=%v", before.Bounds.H, after.Bounds.H, tt.FramePending())
	}
}

func TestHiddenWindowClosesCenterWithoutReopening(t *testing.T) {
	s := notificationcenter.State{Open: true}
	tt := ui.NewTester(func(c *ui.Context) {
		notificationcenter.Center(c, &s, notificationcenter.Options{})
	}, 640, 720)
	tt.SetWindowHidden(true)
	if s.Open {
		t.Fatal("hidden window retained the open panel")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RolePopup, "Notifications"); s.Open || ok || tt.FramePending() {
		t.Fatal("shown window reopened the panel or retained animation work")
	}
}
