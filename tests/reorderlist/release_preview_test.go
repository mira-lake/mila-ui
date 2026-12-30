package reorderlist_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestDisallowedPreviewCannotBecomeMoveOnRelease(t *testing.T) {
	for _, kind := range []string{"list", "grid"} {
		for _, phase := range []string{"silent", "same frame", "micro move", "after preview", "flick"} {
			t.Run(kind+"/"+phase, func(t *testing.T) { testPreviewRelease(t, kind, phase) })
		}
	}
}

func testPreviewRelease(t *testing.T, kind, phase string) {
	var st reorderlist.State
	selected := ui.NewSignal("A")
	var moves []reorderlist.Move
	permit, rejected := false, false
	canMove := func(m reorderlist.Move) bool {
		if m.To == 1 && !permit && selected.Peek() != "B" {
			rejected = true
			return false
		}
		return true
	}
	onMove := func(m reorderlist.Move) { moves = append(moves, m) }
	h := testkit.New(t, func() {
		if kind == "grid" {
			reorderlist.Grid([]reorderlist.GridItem{
				{ID: "A", Label: "A"}, {ID: "B", Label: "B"}, {ID: "C", Label: "C"},
			}, reorderlist.GridOptions{SelectedID: selected, MinWidth: 120, CanMove: canMove, OnReorder: onMove}).Style(s.Size(s.Fill))
		} else {
			reorderlist.List(&st, []reorderlist.Item{
				{ID: "A", Title: "A"}, {ID: "B", Title: "B"}, {ID: "C", Title: "C"},
			}, reorderlist.Options{SelectedID: selected.Get, CanMove: canMove, OnReorder: onMove})
		}
	}, testkit.WithSize(420, 300))
	h.SetLocale("en")
	h.SetScale(1.25)
	var a, b, c ui.Point
	if kind == "grid" {
		a = h.MustAccessByRole(ui.RoleListItem, "A").Bounds.Center()
		b = h.MustAccessByRole(ui.RoleListItem, "B").Bounds.Center()
		c = h.MustAccessByRole(ui.RoleListItem, "C").Bounds.Center()
	} else {
		a = h.MustAccessByRole(ui.RoleButton, "A, item 1 of 3").Bounds.Center()
		b = h.MustAccessByRole(ui.RoleButton, "B, item 2 of 3").Bounds.Center()
		c = h.MustAccessByRole(ui.RoleButton, "C, item 3 of 3").Bounds.Center()
	}
	h.Press(a, 0)
	rejected = false
	h.MoveTo(b)
	if !rejected {
		t.Fatal("drag did not preview the blocked slot")
	}
	want := 0
	switch phase {
	case "silent":
		permit = true
	case "micro move":
		permit = true
		b.X += 0.01
		b.Y += 0.01
	case "same frame":
		selected.Set("B")
	case "after preview":
		selected.Set("B")
		h.Advance(time.Second)
		want = 1
	case "flick":
		b = c
		want = 2
	}
	h.Release(b)
	h.Advance(time.Second)
	if want == 0 && len(moves) != 0 || want != 0 && (len(moves) != 1 || moves[0].To != want) {
		t.Fatalf("want A at %d, got moves %+v", want, moves)
	}
}
