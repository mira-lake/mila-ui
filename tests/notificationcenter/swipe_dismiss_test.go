package notificationcenter_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	nc "github.com/mira-lake/mila-ui/ui/notificationcenter"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestSwipeDismiss(t *testing.T) {
	for _, mode := range []string{"delete", "title", "longSwipe", "tallTitle"} {
		t.Run(mode, func(t *testing.T) {
			st := nc.NewState()
			items := unreadSnapshot(26)
			if mode == "tallTitle" {
				items[2].Title = strings.Repeat("some text ", 58) + "end"
			}
			title := items[2].Title
			if err := st.SetItems(items); err != nil {
				t.Fatal(err)
			}
			st.SetOpen(true)

			var ids []string
			h := testkit.New(t, func() {
				nc.Center(st, nc.Options{
					Labels: nc.Labels{Dismiss: prop.Str("Delete")},
					OnIntent: func(a nc.Intent) {
						if a.Remove {
							ids = append(ids, a.IDs...)
						}
					},
				})
			}, testkit.WithSize(360, 420))
			h.Advance(time.Second)
			btn := func(s string) ui.AccessInfo {
				return h.MustAccessByRole(ui.RoleButton, s)
			}

			p := btn(title).Bounds.Center()
			h.FingerDown(p)
			h.FingerUp(p)
			h.Advance(time.Second)

			b := btn(title)
			if !b.Expanded || b.Offscreen || len(ids) != 0 {
				t.Fatal("tap failed")
			}
			if mode == "delete" || mode == "longSwipe" {
				b = btn("Delete")
			}

			p = b.Bounds.Center()
			p.Y += 9
			y := btn(items[1].Title).UnclippedBounds.Y
			n := 4
			if mode == "longSwipe" {
				n = 20
			}

			h.FingerDown(p)
			for range n {
				p.Y -= 4.5
				h.FingerMove(p)
			}
			dy := y - btn(items[1].Title).UnclippedBounds.Y
			h.FingerUp(p)
			h.Advance(time.Second)

			after := btn(title)
			if len(ids) > 0 || !after.Expanded || dy < 1 {
				t.Errorf("scroll=%g removed=%v expanded=%t", dy, ids, after.Expanded)
			}
		})
	}
}
