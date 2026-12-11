package list_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/list"
)

func TestFlushListOwnsNoExtraGutterAndKeepsFocus(t *testing.T) {
	var state list.State
	flush := ui.NewSignal(false)
	expanded := ui.NewSignal(false)
	items := []list.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(300), s.Padding(0, 12)).Children(func() {
			list.List(&state, items, list.Options{
				FlushFunc:        flush.Get,
				Limit:            1,
				ExpandedFunc:     expanded.Get,
				MoreLabel:        "More",
				OnExpandedChange: func(v bool) { expanded.Set(v) },
				OnActivate:       func(string) {},
			})
		})
	}, testkit.WithSize(320, 120))
	before := h.MustAccessByRole(ui.RoleButton, "Alpha")
	h.ClickAt(ui.Point{X: before.Bounds.X + 10, Y: before.Bounds.Y + 10})
	flush.Set(true)
	h.Frame()
	after := h.MustAccessByRole(ui.RoleButton, "Alpha")
	if !after.Focused || before.Bounds.X-after.Bounds.X != 6 {
		t.Fatalf("flush changed keyed focus or left repeated padding: before=%+v after=%+v", before, after)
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
