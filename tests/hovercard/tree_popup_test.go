package hovercard_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/hovercard"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCardOwnsTreePopup(t *testing.T) {
	for _, mode := range []string{"single", "multi"} {
		for _, action := range []string{"select", "dismiss"} {
			t.Run(mode+"/"+action, func(t *testing.T) {
				var scope hovercard.Scope
				var state picker.TreeSelectState
				single := ui.NewSignal("")
				multi := ui.NewSignalFunc([]string{}, nil)
				changes, closed := 0, 0
				top := ui.NewSignal(float32(48))
				h := testkit.New(t, func() {
					ui.Column().Style(s.Dynamic(func() s.Attr { return s.Padding(top.Get(), 24) }), s.Align(s.Start)).Children(func() {
						hovercard.HoverCard(ui.Button("Details"), hovercard.Options{
							Interactive: true, Scope: &scope, OnOpenChange: func(open bool) {
								if !open {
									closed++
								}
							},
						}, func() {
							nodes := []picker.TreeSelectNode{{ID: "a", Label: "Alpha", Selectable: true}}
							opts := picker.TreeSelectOptions{Label: prop.Str("Go to"), OnChange: func() { changes++ }}
							if mode == "multi" {
								picker.TreeMultiSelect(multi, &state, nodes, picker.TreeMultiSelectOptions{TreeSelectOptions: opts})
							} else {
								picker.TreeSelect(single, &state, nodes, opts)
							}
						})
					})
				}, testkit.WithSize(800, 600), testkit.WithReduceMotion(false))
				h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Details").Bounds.Center())
				h.Advance(time.Second)
				h.Advance(time.Second)
				h.ClickRect(h.MustAccessByRole(ui.RolePopUpButton, "Go to").Bounds)
				h.SettleFrames(2)
				if !h.Focused("Alpha") {
					t.Fatal("tree item not focused")
				}
				if action == "dismiss" {
					// Moving the anchor in view requests a normal animated close.
					top.Set(24)
					h.SettleFrames(3)
					if closed != 1 || scope.Open() {
						t.Fatalf("close notifications = %d, open = %t", closed, scope.Open())
					}
					h.Key(0, ui.KeyEnter)
					if changes != 0 || single.Peek() != "" || len(multi.Peek()) != 0 {
						t.Fatal("dismissed tree accepted input")
					}
					return
				}
				h.MoveTo(ui.Point{X: 780, Y: 570})
				h.Advance(160 * time.Millisecond)
				if !scope.Open() {
					t.Fatal("card closed while its tree had focus")
				}
				h.Key(0, ui.KeyEnter)
				if changes != 1 || (mode == "single" && single.Peek() != "a") || (mode == "multi" && (len(multi.Peek()) != 1 || multi.Peek()[0] != "a")) {
					t.Fatalf("changes=%d single=%q multi=%v", changes, single.Peek(), multi.Peek())
				}
			})
		}
	}
}
