package reorderlist_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestListStationaryDragTracksSelectionPolicy(t *testing.T) {
	for _, start := range []string{"A", "B"} {
		t.Run("selected_"+start, func(t *testing.T) {
			var st reorderlist.State
			var moves []reorderlist.Move
			sel := ui.NewSignal(start)
			rows := ui.NewSignalFunc([]reorderlist.Item{
				{ID: "A", Title: "A"},
				{ID: "B", Title: "B"},
				{ID: "C", Title: "C"},
			}, nil)
			h := testkit.New(t, func() {
				reorderlist.List(&st, rows, reorderlist.Options{
					SelectedID: sel.Get,
					CanMove: func(m reorderlist.Move) bool {
						return m.To != 1 || sel.Peek() == "B"
					},
					OnReorder: func(m reorderlist.Move) {
						moves = append(moves, m)
						rows.Set(reorderlist.MoveSlice(rows.Peek(), m.From, m.To))
					},
				})
			}, testkit.WithSize(420, 300), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			a := h.MustAccessByRole(ui.RoleButton,
				"A, item 1 of 3").Bounds.Center()
			p := h.MustAccessByRole(ui.RoleButton,
				"B, item 2 of 3").Bounds.Center()
			h.Press(a, 0)
			h.MoveTo(p)
			if !st.Dragging() || st.TargetDisallowed() != (start == "A") {
				t.Fatal("initial preview")
			}
			if start == "A" {
				sel.Set("B")
			} else {
				sel.Set("A")
			}
			h.Advance(time.Second)
			if !st.Dragging() {
				t.Fatal("lost drag")
			}
			denied, to := st.TargetDisallowed(), st.TargetIndex()
			h.Release(p)
			h.Advance(time.Second)
			order := rows.Peek()[0].ID +
				rows.Peek()[1].ID + rows.Peek()[2].ID
			if denied != (sel.Peek() != "B") || (denied && len(moves) != 0) || (!denied && (to != 1 || order != "BAC")) {
				t.Fatalf("selected=%s denied=%t target=%d moves=%+v order=%s",
					sel.Peek(), denied, to, moves, order)
			}
		})
	}
}
