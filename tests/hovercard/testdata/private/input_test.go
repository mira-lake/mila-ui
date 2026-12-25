package hovercard

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func TestHoverCardSharesAnchorInputInBothOrders(t *testing.T) {
	for _, kind := range []string{"leaf", "container"} {
		for _, order := range []string{"caller-before", "caller-after"} {
			t.Run(kind+"/"+order, func(t *testing.T) {
				ui.TakeTurn(t)
				var scope Scope
				var target ui.Element
				var presses, releases, clicks int
				observe := func(ev ui.InputEvent) {
					switch ev.Kind {
					case ui.InputPointerDown:
						presses++
					case ui.InputPointerUp:
						releases++
					}
				}
				tt := ui.NewTester(func() {
					ui.Column().Style(s.Padding(20)).Children(func() {
						var anchor ui.Element
						if kind == "leaf" {
							anchor = ui.Text("Anchor")
							target = anchor
						} else {
							anchor = ui.Row().Children(func() {
								target = ui.Button("Action").OnClick(func() { clicks++ })
							})
						}
						if order == "caller-before" {
							mount.ObserveInput(anchor, observe)
						}
						HoverCard(anchor, Options{ID: kind, Scope: &scope, OpenDelay: -1}, func() {
							ui.Text("Preview")
						})
						if order == "caller-after" {
							mount.ObserveInput(anchor, observe)
						}
					})
				}, 400, 240)
				defer tt.Close()

				pt := target.Bounds().Center()
				tt.MoveTo(pt)
				if !scope.IsOpen() {
					t.Fatal("hover did not open preview")
				}
				tt.Press(pt, 0)
				if scope.IsOpen() {
					t.Error("preview still open on pointer down")
				}
				tt.Release(pt)
				if presses != 1 || releases != 1 {
					t.Errorf("caller got %d presses and %d releases, want one each", presses, releases)
				}
				if kind == "container" && clicks != 1 {
					t.Errorf("child clicks = %d, want 1", clicks)
				}
			})
		}
	}
}
