package reorderlist_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestGridStationaryDragTracksGeometry(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		for _, change := range []string{"none", "translate", "gap", "row gap", "padding"} {
			t.Run(fmt.Sprintf("%s/reduced=%t", change, reduced), func(t *testing.T) {
				var data []reorderlist.GridItem
				for _, id := range []string{"A", "B", "C", "D", "E", "F", "G", "H"} {
					data = append(data, reorderlist.GridItem{ID: id, Label: id})
				}
				items := ui.NewSignalFunc(data, nil)
				dy, gap, pad := ui.NewSignal[float32](0),
					ui.NewSignal[float32](6), ui.NewSignal[float32](0)
				rowGap := ui.NewSignal[float32](6)
				var last ui.Element
				var moves []reorderlist.Move
				h := testkit.New(t, func() {
					ui.Box().Style(s.Size(s.Fill), s.Dynamic(func() s.Attr {
						return s.Translate(0, dy.Get())
					})).Children(func() {
						reorderlist.Grid(items, reorderlist.GridOptions{MinWidth: 120, Height: 64,
							Content: func(it reorderlist.GridItem) {
								el := ui.Box().Style(s.Size(s.Fill)).Children(func() {
									ui.Text(it.Label)
								})
								if it.ID == "H" {
									last = el
								}
							},
							OnReorder: func(m reorderlist.Move) {
								moves = append(moves, m)
								items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
							},
						}).Style(s.Size(s.Fill), s.GapX(gap.Get),
							s.GapY(rowGap.Get), s.PaddingTop(pad.Get))
					})
				}, testkit.WithSize(420, 248), testkit.WithReduceMotion(reduced))
				if !last.Valid() || last.Bounds().X != last.LayoutBounds().X {
					t.Fatal("H not at rest")
				}
				p := ui.Point{X: 220, Y: 150}
				h.Press(h.MustAccessByRole(ui.RoleListItem, "A").Bounds.Center(), 0)
				h.MoveTo(p)
				h.Advance(time.Second)
				dx := func() float32 {
					if !last.Valid() {
						t.Fatal("H missing")
					}
					return last.Bounds().X - last.LayoutBounds().X
				}
				if dx() > -100 {
					t.Fatalf("initial H dx=%g", dx())
				}
				want := 4
				switch change {
				case "none":
					want = 7
				case "row gap":
					rowGap.Set(40)
				case "translate":
					dy.Set(58)
				case "gap":
					gap.Set(50)
					want = 5
				case "padding":
					pad.Set(44)
				}
				h.Advance(time.Second)
				shift := dx()
				h.Release(p)
				h.Advance(time.Second)
				if len(moves) != 1 || moves[0].ID != "A" ||
					items.Peek()[moves[0].To].ID != "A" {
					t.Fatalf("moves=%+v", moves)
				}
				if (shift < -100) != (want == 7) || moves[0].To != want {
					t.Fatalf("H dx=%.1f adopted=%+v", shift, moves[0])
				}
			})
		}
	}
}

func TestGridStationaryDragTracksBothRows(t *testing.T) {
	for _, height := range []float32{248, 72} {
		t.Run(fmt.Sprint(height), func(t *testing.T) {
			var data []reorderlist.GridItem
			for _, id := range []string{"A", "B", "C", "D", "E", "F", "G", "H"} {
				data = append(data, reorderlist.GridItem{ID: id, Label: id})
			}
			gap, pad := ui.NewSignal[float32](40), ui.NewSignal[float32](0)
			var moves []reorderlist.Move
			checks := 0
			h := testkit.New(t, func() {
				reorderlist.Grid(data, reorderlist.GridOptions{
					MinWidth: 120, Height: 64,
					CanMove:   func(reorderlist.Move) bool { checks++; return true },
					OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
				}).Style(s.Size(s.Fill), s.GapX(6), s.GapY(gap.Get), s.PaddingTop(pad.Get))
			}, testkit.WithSize(420, height), testkit.WithReduceMotion(true))
			p := ui.Point{X: 220, Y: 86}
			if height == 72 {
				p.Y = 32
			}
			h.Press(h.MustAccessByRole(ui.RoleListItem, "A").Bounds.Center(), 0)
			h.MoveTo(p)
			h.Advance(time.Second)
			if checks == 0 {
				t.Fatal("missing preview")
			}
			checks = 0
			if height == 72 {
				gap.Set(20)
			} else {
				gap.Set(6)
				pad.Set(34)
			}
			h.Advance(time.Second)
			refreshed := checks
			h.Release(p)
			if refreshed == 0 || len(moves) != 1 || moves[0].To != 1 {
				t.Fatalf("refreshed=%d moves=%+v", refreshed, moves)
			}
		})
	}
}

func TestGridStationaryDragSteadyFrame(t *testing.T) {
	items := make([]reorderlist.GridItem, 600)
	for i := range items {
		id := fmt.Sprint(i)
		items[i] = reorderlist.GridItem{ID: id, Label: id}
	}
	var moves []reorderlist.Move
	var preview int
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			MinWidth: 120, Height: 64,
			CanMove:   func(m reorderlist.Move) bool { preview = m.To; return true },
			OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(420, 248))
	p := ui.Point{X: 220, Y: 150}
	h.Press(h.MustAccessByRole(ui.RoleListItem, "0").Bounds.Center(), 0)
	h.MoveTo(p)
	h.Advance(time.Second)
	if n := testing.AllocsPerRun(50, func() { h.Frame() }); n != 0 {
		t.Fatalf("steady drag frame allocations = %v", n)
	}
	p.Y = 238
	h.MoveTo(p)
	h.Advance(400 * time.Millisecond)
	want := preview
	h.Release(p)
	if want <= 10 || len(moves) != 1 || moves[0].To != want {
		t.Fatalf("auto-scroll preview=%d moves=%+v", want, moves)
	}
}
