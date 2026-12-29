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
		t.Run(kind, func(t *testing.T) {
			var st reorderlist.State
			permit, rejected := false, false
			canMove := func(m reorderlist.Move) bool {
				if m.To == 1 && !permit {
					rejected = true
					return false
				}
				return true
			}
			onMove := func(m reorderlist.Move) { t.Fatalf("committed blocked preview: %+v", m) }
			h := testkit.New(t, func() {
				if kind == "grid" {
					reorderlist.Grid([]reorderlist.GridItem{
						{ID: "A", Label: "A"}, {ID: "B", Label: "B"}, {ID: "C", Label: "C"},
					}, reorderlist.GridOptions{MinWidth: 120, CanMove: canMove, OnReorder: onMove}).Style(s.Size(s.Fill))
				} else {
					reorderlist.List(&st, []reorderlist.Item{
						{ID: "A", Title: "A"}, {ID: "B", Title: "B"}, {ID: "C", Title: "C"},
					}, reorderlist.Options{CanMove: canMove, OnReorder: onMove})
				}
			}, testkit.WithSize(420, 300))
			h.SetLocale("en")
			var a, b ui.Point
			if kind == "grid" {
				a = h.MustAccessByRole(ui.RoleListItem, "A").Bounds.Center()
				b = h.MustAccessByRole(ui.RoleListItem, "B").Bounds.Center()
			} else {
				a = h.MustAccessByRole(ui.RoleButton, "A, item 1 of 3").Bounds.Center()
				b = h.MustAccessByRole(ui.RoleButton, "B, item 2 of 3").Bounds.Center()
			}
			h.Press(a, 0)
			rejected = false
			h.MoveTo(b)
			if !rejected {
				t.Fatal("drag did not preview the blocked slot")
			}
			// A policy change without a new preview can veto a move but cannot create one.
			permit = true
			h.Release(b)
			h.Advance(time.Second)
		})
	}
}
