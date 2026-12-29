package reorderlist_test

import (
	"context"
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
