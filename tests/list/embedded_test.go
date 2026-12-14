package list_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFlushListOwnsNoExtraGutterAndKeepsFocus(t *testing.T) {
	var state list.State
	flush := ui.NewSignal(false)
	expanded := ui.NewSignal(false)
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(0, 12)).Children(func() {
			ui.DynamicOn(flush.Get, func(isFlush bool) {
				list.List(&state, items, list.Options{
					Flush:            isFlush,
					Limit:            func() int { return 1 },
					Expanded:         expanded.Get,
					MoreLabel:        prop.Str("More"),
					OnExpandedChange: func(v bool) { expanded.Set(v) },
					OnActivate:       func(string) {},
				})
			})
		})
	}, testkit.WithSize(320, 120))
	before := h.MustAccessByRole(ui.RoleButton, "Alpha")
	flush.Set(true)
	h.Frame()
	after := h.MustAccessByRole(ui.RoleButton, "Alpha")
	if before.Bounds.X-after.Bounds.X != 6 {
		t.Fatalf("flush left repeated padding: before=%+v after=%+v", before, after)
	}
	h.ClickAt(ui.Point{X: after.Bounds.X + 10, Y: after.Bounds.Y + 10})
	if !h.Focused("Alpha") {
		t.Fatal("flush title button did not take focus")
	}
	h.MustClick("More")
	if !expanded.Peek() || !h.HasText("Beta") {
		t.Fatal("flush lost finite-window expansion")
	}
	beta := h.MustAccessByRole(ui.RoleButton, "Beta")
	if beta.Bounds.X != after.Bounds.X {
		t.Fatal("flush rows lost their shared leading column")
	}
}
