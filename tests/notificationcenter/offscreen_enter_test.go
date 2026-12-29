package notificationcenter_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	nc "github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestOffscreenEnter(t *testing.T) {
	for _, mode := range []string{"reorder", "filter"} {
		t.Run(mode, func(t *testing.T) {
			st := nc.NewState()
			items := unreadSnapshot(26)
			if err := st.SetItems(items); err != nil {
				t.Fatal(err)
			}
			st.SetOpen(true)
			var removed []string
			h := testkit.New(t, func() {
				nc.Center(st, nc.Options{
					Labels: nc.Labels{Dismiss: prop.Str("Delete")},
					OnIntent: func(a nc.Intent) {
						if a.Remove {
							removed = append(removed, a.IDs...)
						}
					},
				})
			}, testkit.WithSize(360, 420))
			h.Advance(time.Second)
			target := items[0]
			if mode == "filter" {
				target = items[len(items)-1]
			}
			for i := 0; i < 90 && !h.Focused(target.Title); i++ {
				h.Key(0, ui.KeyTab)
			}
			if !h.Focused(target.Title) {
				t.Fatal("Tab missed", target.Title)
			}
			h.Key(0, ui.KeyTab)
			h.Key(0, ui.KeyTab)
			h.Advance(time.Second)
			if a := h.MustAccessByRole(ui.RoleButton, "Delete"); !a.Focused || a.Offscreen {
				t.Fatal("delete button not focused in view")
			}
			if mode == "reorder" {
				if err := st.SetItems(append(items[1:], items[0])); err != nil {
					t.Fatal(err)
				}
			} else {
				st.SetUnreadOnly(true)
			}
			h.Advance(time.Second)
			h.Key(0, ui.KeyEnter)
			if len(removed) != 0 {
				t.Fatalf("Enter removed %v after %s", removed, mode)
			}
		})
	}
}
