package notification_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/notification"
)

func TestNoticeRefillPreservesHoveredSlot(t *testing.T) {
	const closeName = "Close notification"

	for _, target := range []string{closeName, "Undo"} {
		for _, reduced := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/reduced=%t", target, reduced), func(t *testing.T) {
				var state notification.State
				var closed, actions, action, want string

				if target == "Undo" {
					action, want = "Undo", "B"
				}

				h := testkit.New(t, func() {
					notification.Viewport(&state, notification.ViewportOptions{})
				}, testkit.WithSize(720, 520),
					testkit.WithReduceMotion(reduced))

				h.SetLocale("en")

				show := func(id string) {
					state.Show(notification.Notice{
						ID:       id,
						Title:    id,
						Duration: -1,
						Action:   action,
						OnClose:  func() { closed += id },
						OnAction: func() { actions += id },
					})
				}
				point := func(id, name string) ui.Point {
					t.Helper()
					card := cardBoundsByTitle(t, h, id)
					for _, el := range h.AccessAll() {
						if el.Role == ui.RoleButton && el.Name == name && !el.Offscreen && card.Contains(el.Bounds.Center()) {
							return el.Bounds.Center()
						}
					}
					t.Fatalf("missing %s on %s", name, id)
					return ui.Point{}
				}

				show("A")
				show("B")
				show("C")

				h.SettleFrames(2)
				h.Advance(500 * time.Millisecond)

				a := point("A", closeName)
				h.MoveTo(a)
				h.ClickAt(a)
				h.Advance(400 * time.Millisecond)

				show("D")

				h.SettleFrames(2)
				h.Advance(400 * time.Millisecond)

				b := point("B", target)
				c := point("C", target)

				h.MoveTo(b)
				h.ClickAt(b)
				h.Advance(180 * time.Millisecond)

				if closed != "AB" || actions != want {
					t.Fatalf("first click: closed=%q actions=%q", closed, actions)
				}

				h.PressButton(b, 0, 2)
				h.ReleaseButton(b, 0)
				if closed != "AB" || actions != want || point("C", target) != c {
					t.Fatalf("second click landed on another notice: closed=%q actions=%q", closed, actions)
				}
				h.MoveTo(c)
				h.ClickAt(c)
				if target == "Undo" {
					want += "C"
				}
				if closed != "ABC" || actions != want {
					t.Fatalf("fresh click on C: closed=%q actions=%q", closed, actions)
				}
			})
		}
	}
}
