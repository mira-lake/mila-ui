package notificationcenter_test

import (
	"testing"
	"time"

	st "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notificationcenter"
)

func TestRowActionDoubleClickDoesNotActOnReplacement(t *testing.T) {
	for _, tc := range []struct {
		name       string
		unreadOnly bool
		button     string
		remove     bool
	}{
		{name: "mark_read_in_unread", unreadOnly: true, button: "标为已读", remove: false},
		{name: "dismiss_in_unread", unreadOnly: true, button: "移除通知", remove: true},
		{name: "dismiss_in_all", unreadOnly: false, button: "移除通知", remove: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := []notificationcenter.Item{
				{ID: "a", Title: "Alpha", Preview: "First"},
				{ID: "b", Title: "Beta", Preview: "Second"},
				{ID: "c", Title: "Gamma", Preview: "Third"},
			}
			s := notificationcenter.NewState()
			if err := s.SetItems(items); err != nil {
				t.Fatal(err)
			}
			s.SetOpen(true)
			s.SetUnreadOnly(tc.unreadOnly)
			var intents []notificationcenter.Intent

			tt := tester(t, func() {
				ui.Column().Style(st.Width(st.Fill), st.Height(st.Fill), st.Padding(24)).Children(func() {
					notificationcenter.Center(s, notificationcenter.Options{
						OnIntent: func(in notificationcenter.Intent) {
							intents = append(intents, in)
							next := make([]notificationcenter.Item, 0, len(items))
							for _, it := range items {
								matched := false
								for _, id := range in.IDs {
									if it.ID == id {
										matched = true
										break
									}
								}
								if matched {
									if in.Remove {
										continue
									}
									it.Read = in.Read
								}
								next = append(next, it)
							}
							items = next
							if err := s.SetItems(items); err != nil {
								t.Fatal(err)
							}
						},
					})
				})
			}, 640, 720)
			tt.Advance(time.Second)

			rowA, ok := tt.AccessByRole(ui.RoleButton, "Alpha")
			if !ok {
				t.Fatal("missing Alpha row")
			}
			tt.MoveTo(rowA.Bounds.Center())
			tt.Frame()
			pt := buttonPoint(t, tt, tc.button)

			// Native double-click at the same point 115ms apart: first acts on Alpha,
			// second lands on Beta which shifted into Alpha's slot and must be ignored.
			tt.PressButton(pt, 0, 1)
			tt.ReleaseButton(pt, 0)
			tt.Advance(115 * time.Millisecond)
			tt.ClickCount(pt, 2)
			tt.Frame()

			if len(intents) != 1 || len(intents[0].IDs) != 1 || intents[0].IDs[0] != "a" {
				t.Fatalf("second click of double-click acted on replacement row: intents=%+v", intents)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Beta"); !ok {
				t.Fatal("Beta should remain untouched after stationary double-click")
			}

			// Positive check: pausing and clicking fresh at the same point acts on Beta.
			tt.Advance(600 * time.Millisecond)
			tt.ClickAt(pt)
			tt.Frame()
			if len(intents) != 2 || intents[1].IDs[0] != "b" {
				t.Fatalf("fresh click after pause did not act on Beta: intents=%+v", intents)
			}

			// Positive check: keyboard Enter still works immediately on Gamma.
			if err := tt.Focus("Third"); err != nil {
				t.Fatal(err)
			}
			for range 4 {
				tt.Key(0, ui.KeyTab)
				if b, ok := tt.AccessByRole(ui.RoleButton, tc.button); ok && b.Focused {
					break
				}
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if len(intents) != 3 || intents[2].IDs[0] != "c" {
				t.Fatalf("keyboard Enter did not act on Gamma: intents=%+v", intents)
			}
		})
	}

	// Positive check: double-clicking mark-read in All tab keeps the same row in place
	// and toggles it back on the second click.
	t.Run("same_row_toggle_in_all", func(t *testing.T) {
		items := []notificationcenter.Item{
			{ID: "a", Title: "Alpha"},
			{ID: "b", Title: "Beta"},
		}
		s := notificationcenter.NewState()
		if err := s.SetItems(items); err != nil {
			t.Fatal(err)
		}
		s.SetOpen(true)
		var intents []notificationcenter.Intent
		tt := tester(t, func() {
			notificationcenter.Center(s, notificationcenter.Options{
				OnIntent: func(in notificationcenter.Intent) {
					intents = append(intents, in)
					for i := range items {
						if items[i].ID == in.IDs[0] {
							items[i].Read = in.Read
						}
					}
					_ = s.SetItems(items)
				},
			})
		}, 640, 720, true)
		rowA, _ := tt.AccessByRole(ui.RoleButton, "Alpha")
		tt.MoveTo(rowA.Bounds.Center())
		tt.Frame()
		pt := buttonPoint(t, tt, "标为已读")
		tt.ClickAt(pt)
		tt.Advance(100 * time.Millisecond)
		tt.ClickCount(pt, 2)
		if len(intents) != 2 || !intents[0].Read || intents[1].Read {
			t.Fatalf("same-row toggle double-click failed: intents=%+v", intents)
		}
	})
}
