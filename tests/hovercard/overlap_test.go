package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
)

func TestHoverCardPreservesTriggerClick(t *testing.T) {
	for _, c := range []struct {
		name              string
		w, h, height      float32
		interactive, show bool
	}{
		{"room", 500, 320, 80, true, true},
		{"constrained", 180, 138, 80, false, true},
		{"preview", 180, 52, 52, false, false},
		{"navigation", 180, 80, 80, true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			main, nav := 0, 0
			h := testkit.New(t, func() {
				ui.Column().Style(s.Align(s.Start)).Children(func() {
					b := ui.Button("Main").
						Style(s.Width(180), s.Height(c.height)).
						OnClick(func() { main++ })

					hovercard.HoverCard(b, hovercard.Options{
						Interactive: c.interactive,
					}, func() {
						if c.interactive {
							ui.Button("Navigate").OnClick(func() { nav++ })
						} else {
							ui.Text("Preview")
						}
					})
				})
			}, testkit.WithSize(c.w, c.h))

			p := h.MustAccessByRole(ui.RoleButton, "Main").Bounds.Center()
			h.MoveTo(p)
			h.Advance(time.Second)
			h.Advance(time.Second)

			role, label := ui.RoleTooltip, ""
			if c.interactive {
				role, label = ui.RoleButton, "Navigate"
			}
			target, shown := h.AccessByRole(role, label)
			if shown != c.show || shown && target.Bounds.Contains(p) {
				t.Errorf("panel shown=%v bounds=%v at trigger %v", shown, target.Bounds, p)
			}

			if c.name == "room" {
				h.Resize(180, 80)
				h.SettleFrames(3)
				if _, ok := h.AccessByRole(role, label); ok {
					t.Error("resize kept panel over anchor")
				}
			}
			h.Press(p, 0)
			h.Release(p)

			if main != 1 || nav != 0 {
				t.Error("anchor click did not reach Main alone")
			}
		})
	}
}
