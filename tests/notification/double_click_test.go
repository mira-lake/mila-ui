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
				}, testkit.WithSize(720, 520), testkit.WithReduceMotion(reduced))
				h.SetLocale("en")

				show := func(id string) {
					state.Show(notification.Notice{
						ID: id, Title: id, Duration: -1, Action: action,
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

				for _, id := range []string{"A", "B", "C"} {
					show(id)
				}
				h.SettleFrames(2)
				h.Advance(500 * time.Millisecond)

				a := point("A", closeName)
				h.MoveTo(a)
				h.ClickAt(a)
				h.Advance(400 * time.Millisecond)

				show("D")
				h.SettleFrames(2)
				h.Advance(400 * time.Millisecond)
				b, c := point("B", target), point("C", target)
				h.MoveTo(b)
				h.ClickAt(b)
				h.Advance(180 * time.Millisecond)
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

func TestHoveredRefillsStayOnScreen(t *testing.T) {
	for _, mode := range []notification.StackMode{notification.StackExpanded, notification.StackCollapsible} {
		for _, place := range []notification.Placement{notification.TopEnd, notification.BottomEnd} {
			var state notification.State
			h := testkit.New(t, func() {
				notification.Viewport(&state, notification.ViewportOptions{Stack: mode, Placement: place})
			}, testkit.WithSize(720, 520), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			var step float32
			for i := range 13 {
				id := fmt.Sprint(i)
				state.Show(notification.Notice{ID: id, Title: id, Duration: -1})
				h.SettleFrames(2)
				if i < 2 {
					continue
				}
				h.MoveTo(cardBoundsByTitle(t, h, id).Center())
				h.Advance(time.Second)
				buttons := closeButtonsSortedByY(h)
				if i == 2 && len(buttons) == 3 {
					step = buttons[1].Y - buttons[0].Y
				}
				if len(buttons) != 3 || buttons[2].Y-buttons[0].Y > 3*step+1 {
					t.Fatalf("mode=%v place=%v round=%d buttons=%v", mode, place, i, buttons)
				}
				p := buttons[0].Center()
				if place == notification.BottomEnd {
					p = buttons[2].Center()
				}
				h.MoveTo(p)
				h.ClickAt(p)
				h.Advance(time.Second)
			}
		}
	}
}
