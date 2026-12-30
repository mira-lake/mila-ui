package reorderlist_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestGroupsStationaryDragTracksIncomingPolicy(t *testing.T) {
	for _, phase := range []string{"same frame", "after preview"} {
		t.Run(phase, func(t *testing.T) { testGroupPolicyRelease(t, phase == "same frame") })
	}
}

func testGroupPolicyRelease(t *testing.T, immediate bool) {
	var st reorderlist.State
	var moves []reorderlist.GroupMove
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{
			ID:    "g1",
			Title: "First",
			Items: []reorderlist.Item{
				{ID: "A", Title: "A"},
				{ID: "B", Title: "B"},
			},
		},
		{ID: "g2", Title: "Second", RejectIncoming: true},
	}, nil)
	h := testkit.New(t, func() {
		reorderlist.Groups(&st, groups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			OnMove: func(m reorderlist.GroupMove) {
				moves = append(moves, m)
				groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
			},
		})
	}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	a := h.MustAccessByRole(ui.RoleButton,
		"A, item 1 of 2").Bounds.Center()
	p := ui.Point{
		X: a.X,
		Y: h.MustAccessByRole(ui.RoleHeading, "Second · 0").Bounds.Y + 22,
	}
	h.Press(a, 0)
	h.MoveTo(p)
	if !st.Dragging() || !st.TargetDisallowed() {
		t.Fatalf("initial dragging=%t denied=%t target=%d",
			st.Dragging(), st.TargetDisallowed(), st.TargetIndex())
	}
	next := slices.Clone(groups.Peek())
	next[1].RejectIncoming = false
	groups.Set(next)
	if immediate {
		h.Release(p)
		h.Advance(time.Second)
		if len(moves) != 0 {
			t.Fatalf("committed blocked group preview: %+v", moves)
		}
		return
	}
	h.Advance(time.Second)
	if !st.Dragging() {
		t.Fatal("lost drag")
	}
	denied, to := st.TargetDisallowed(), st.TargetIndex()
	h.Release(p)
	h.Advance(time.Second)
	if denied || len(moves) != 1 || moves[0].ToGroup != "g2" || moves[0].ID != "A" {
		t.Fatalf("denied=%t target=%d moves=%+v",
			denied, to, moves)
	}
}
