package reorderlist_test

import (
	"context"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestListOffscreenCancelsDragDuringAsyncSelection(t *testing.T) {
	for _, mode := range []string{"plain", "pending"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var st reorderlist.State
				var visible ui.Reader[bool]
				var moves []reorderlist.Move
				rows := ui.NewSignalFunc([]reorderlist.Item{
					{ID: "A", Title: "A"},
					{ID: "B", Title: "B"},
					{ID: "C", Title: "C"},
				}, nil)
				sc := ui.NewScrollState()
				ready := make(chan struct{})
				h := testkit.New(t, func() {
					opt := reorderlist.Options{OnReorder: func(m reorderlist.Move) {
						moves = append(moves, m)
						rows.Set(reorderlist.MoveSlice(rows.Peek(), m.From, m.To))
					}}
					if mode == "pending" {
						opt.SelectedID = ui.NewAsync(
							func() int { return 1 },
							func(ctx context.Context, _ int) (string, error) {
								select {
								case <-ready:
									return "C", nil
								case <-ctx.Done():
									return "", ctx.Err()
								}
							},
						).Get
					}
					ui.ScrollView().TrackScroll(sc).
						Style(s.Width(s.Fill), s.Height(290)).
						Children(func() {
							ui.Column().Style(s.Width(s.Fill)).Children(func() {
								visible = reorderlist.List(&st, rows, opt).
									InView(ui.InViewOptions{})
								ui.Box().Style(s.Height(760))
							})
						})
				}, testkit.WithSize(420, 290), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				synctest.Wait()
				h.Frame()
				a := h.MustAccessByRole(ui.RoleButton,
					"A, item 1 of 3").Bounds.Center()
				p := h.MustAccessByRole(ui.RoleButton,
					"C, item 3 of 3").Bounds.Center()
				h.Press(a, 0)
				h.MoveTo(p)
				if !visible.Peek() || !st.Dragging() || st.TargetIndex() != 2 {
					t.Fatal("no visible A to C drag")
				}
				sc.ScrollTo(0, 420)
				h.Advance(time.Second)
				if sc.Y() != 420 || visible.Peek() {
					t.Fatalf("scroll=%g visible=%t", sc.Y(), visible.Peek())
				}
				held := st.Dragging()
				h.Release(p)
				h.Advance(2 * time.Second)
				before := len(moves)
				if visible.Peek() {
					t.Fatal("list already visible")
				}
				sc.ScrollTo(0, 0)
				h.Advance(time.Second)
				if !visible.Peek() {
					t.Fatal("not restored")
				}
				restored := len(moves)
				close(ready)
				synctest.Wait()
				h.Frame()
				if held || before != 0 || len(moves) != 0 {
					t.Fatalf(
						"offscreen dragging=%t before=%d restored=%d moves=%+v order=%s%s%s",
						held, before, restored, moves,
						rows.Peek()[0].ID, rows.Peek()[1].ID, rows.Peek()[2].ID,
					)
				}
			})
		})
	}
}

func TestPendingSelectionDoesNotSuspendDragCancellation(t *testing.T) {
	for _, change := range []string{"hide", "replace", "disable"} {
		t.Run(change, func(t *testing.T) {
			var st reorderlist.State
			rows := ui.NewSignalFunc([]reorderlist.Item{{ID: "A", Title: "A"}, {ID: "B", Title: "B"}, {ID: "C", Title: "C"}}, nil)
			var moves []reorderlist.Move
			h := testkit.New(t, func() {
				selected, _ := ui.NewAsyncSource[string]()
				reorderlist.List(&st, rows, reorderlist.Options{SelectedID: selected.Get, OnReorder: func(m reorderlist.Move) { moves = append(moves, m) }})
			}, testkit.WithSize(420, 300))
			h.SetLocale("en")
			h.Press(h.MustAccessByRole(ui.RoleButton, "A, item 1 of 3").Bounds.Center(), 0)
			p := h.MustAccessByRole(ui.RoleButton, "C, item 3 of 3").Bounds.Center()
			h.MoveTo(p)
			if !st.Dragging() || st.TargetIndex() != 2 {
				t.Fatal("drag did not reach C")
			}
			switch change {
			case "hide":
				h.SetWindowHidden(true)
			case "replace":
				rows.Set([]reorderlist.Item{{ID: "C", Title: "C"}, {ID: "B", Title: "B"}, {ID: "A", Title: "A"}})
			case "disable":
				next := slices.Clone(rows.Peek())
				next[0].Disabled = true
				rows.Set(next)
			}
			h.Frame()
			held := st.Dragging()
			h.SetWindowHidden(false)
			h.Frame()
			h.Release(p)
			h.Advance(time.Second)
			if held || len(moves) != 0 {
				t.Fatalf("dragging=%t moves=%+v", held, moves)
			}
		})
	}
}

func TestPendingRowsDoNotSuspendWindowCancellation(t *testing.T) {
	var st reorderlist.State
	loading := ui.NewSignal(false)
	h := testkit.New(t, func() {
		pending, _ := ui.NewAsyncSource[[]reorderlist.Item]()
		reorderlist.List(&st, func() []reorderlist.Item {
			if loading.Get() {
				return pending.Get()
			}
			return []reorderlist.Item{{ID: "A", Title: "A"}, {ID: "B", Title: "B"}}
		}, reorderlist.Options{OnReorder: func(m reorderlist.Move) { t.Errorf("unexpected move %+v", m) }})
	}, testkit.WithSize(420, 300))
	h.SetLocale("en")
	h.Press(h.MustAccessByRole(ui.RoleButton, "A, item 1 of 2").Bounds.Center(), 0)
	p := h.MustAccessByRole(ui.RoleButton, "B, item 2 of 2").Bounds.Center()
	h.MoveTo(p)
	if !st.Dragging() {
		t.Fatal("missing drag")
	}
	loading.Set(true)
	h.Frame()
	h.SetWindowHidden(true)
	h.Frame()
	if st.Dragging() {
		t.Error("hidden window retained drag with pending rows")
	}
	h.SetWindowHidden(false)
	h.Frame()
	h.Release(p)
}
