package searchresults_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

func TestSearchMarkAncestorDirection(t *testing.T) {
	var st searchresults.State
	rows := hits(t, searchresults.NewDocument("note", "initial", "notes", "file", "hit\nhit"), "hit")
	st.Apply(st.Begin("hit"), searchresults.Batch{Results: rows, Complete: true})
	var parent ui.Element
	h := testkit.New(t, func() {
		parent = ui.Column().Style(s.Size(s.Fill))
		parent.Children(func() { searchresults.Panel(&st, searchresults.Options{Width: 800}) })
	}, testkit.WithSize(820, 510), testkit.WithReduceMotion(true))
	h.SettleFrames(3)

	for _, dir := range []ui.Direction{ui.RightToLeft, ui.LeftToRight} {
		parent.Direction(dir)
		h.SettleFrames(3)
		r := h.MustFind("notes · file · 1:1")

		want := testkit.ColorFromStyle(h.Tokens().Peek().Selection.Mark)
		x := int(r.X) + 4
		if dir == ui.RightToLeft {
			x = int(r.X+r.W) - 5
		}
		if got := h.Image().RGBAAt(x, int(r.Y+20)); got != want {
			t.Fatalf("%v leading mark at %d in %v = %v, want %v", dir, x, r, got, want)
		}

	}
}
