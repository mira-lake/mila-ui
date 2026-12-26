package card_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestExpandableCardDisclosureCallbacksValidateLiveState(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		mode := "animated"
		if reduced {
			mode = "reduced"
		}
		t.Run("expandable/"+mode, func(t *testing.T) {
			for _, tc := range []struct {
				name     string
				mutate   func(lateDisabled *ui.Signal[bool])
				wantOpen bool
			}{
				{
					name: "late-parent-disabled",
					mutate: func(lateDisabled *ui.Signal[bool]) {
						lateDisabled.Set(true)
					},
					wantOpen: false,
				},
				{
					name:     "normal-click-toggles-once",
					mutate:   func(_ *ui.Signal[bool]) {},
					wantOpen: true,
				},
			} {
				t.Run(tc.name, func(t *testing.T) {
					open := ui.NewSignal(false)
					lateDisabled := ui.NewSignal(false)
					var cardEl ui.Element
					h := testkit.New(t, func() {
						ui.Column().Style(s.Width(360), s.Padding(8)).Disabled(lateDisabled).Children(func() {
							theme.WithReducedMotion(ui.NewSignal(reduced), func() {
								cardEl = card.ExpandableCard(open, card.ExpandableCardOptions{
									Title: prop.Str("Panel"),
								}, func() { ui.Box().Style(s.Width(s.Fill), s.Height(80)) })
							})
						})
					}, testkit.WithSize(420, 220), testkit.WithMode(theme.AppearanceLight))
					tt := h.Tester
					tt.Frame()
					closedH := cardEl.Bounds().H

					trig, ok := tt.AccessByRole(ui.RoleDisclosure, "Panel")
					if !ok {
						t.Fatal("missing disclosure trigger")
					}
					pt := ui.Point{X: trig.Bounds.X + trig.Bounds.W/2, Y: trig.Bounds.Y + trig.Bounds.H/2}
					tt.Press(pt, 0)
					tc.mutate(lateDisabled)
					tt.Release(pt)

					if open.Peek() != tc.wantOpen {
						t.Fatalf("%s: open=%v (want %v)", tc.name, open.Peek(), tc.wantOpen)
					}
					if tc.name == "normal-click-toggles-once" && !reduced {
						tt.Advance(60 * time.Millisecond)
						tt.Frame()
						midH := cardEl.Bounds().H
						tt.Advance(time.Second)
						tt.Frame()
						openH := cardEl.Bounds().H
						if midH <= closedH+1 || midH >= openH-1 || tt.FrameRequested() || tt.Timers() != 0 {
							t.Fatalf("non-reduced ExpandableCard lost smooth native disclosure progress: closed=%.1f mid=%.1f open=%.1f req=%v timers=%d",
								closedH, midH, openH, tt.FrameRequested(), tt.Timers())
						}
					}
				})
			}
		})
	}
}
