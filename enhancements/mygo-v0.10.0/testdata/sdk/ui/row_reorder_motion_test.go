package ui

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"
)

func TestCollectionRowReorderMotion(t *testing.T) {
	for _, kind := range []string{"List", "Table", "OutlineTable"} {
		t.Run(kind, func(t *testing.T) {
			order := []string{"A", "B", "C", "D"}
			animation := Animation{Duration: 200 * time.Millisecond, Ease: Linear}
			selection := Selection[string]{}
			selection.Add("B")
			state := ListState{Selection: &selection, KeepOffset: true, ReorderAnimation: &animation}
			outline := OutlineState[string]{}
			nodes := map[string]*node{}
			tt, now := clockTester(func(c *context) {
				state.Key = func(i int) any { return order[i] }
				cell := func(id string) {
					for n := c.parent; n != nil; n = n.parent {
						if n.listRow {
							nodes[id] = n
							break
						}
					}
					coreText(c, id).Height(30)
				}
				switch kind {
				case "List":
					coreList(c, &state, len(order), func(i int) { cell(order[i]) }).Fill()
				case "Table":
					coreTable(c, &state, []TableColumn{{Title: "Name"}}, len(order), func(i, col int) { cell(order[i]) }).Fill()
				default:
					outline.List.Selection, outline.List.KeepOffset, outline.List.ReorderAnimation = &selection, true, &animation
					coreOutlineTable(c, &outline, []TableColumn{{Title: "Name"}}, order, func(string) []string { return nil }, func(id string, col int) { cell(id) }).Fill()
				}
			}, 400, 350)
			before := nodes["A"].y
			id := nodes["A"].id
			slices.Reverse(order)
			tt.Frame()
			*now = now.Add(100 * time.Millisecond)
			tt.Frame()
			n := nodes["A"]
			target := tt.rt.trans[n.id].target.y
			if n.id != id || n.y <= before || n.y >= target {
				t.Fatalf("row did not move between endpoints: before=%v current=%v target=%v", before, n.y, target)
			}
			if !selection.Has("B") || selection.Len() != 1 {
				t.Fatal("selection lost its original key")
			}
			// Hit testing follows the moving whole row, not its destination.
			bounds := n.Bounds()
			tt.ClickAt(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
			if !selection.Has("A") || selection.Len() != 1 {
				t.Fatal("pointer hit did not follow the moving row")
			}
			// Reverse again while moving. The next frame begins from the current pose.
			moving := n.y
			slices.Reverse(order)
			tt.Frame()
			if math.Abs(float64(nodes["A"].y-moving)) > .1 {
				t.Fatal("reversal jumped")
			}
			*now = now.Add(time.Second)
			tt.Frame()
			tt.Frame()
			if nodes["A"].y != before || nodes["A"].Transitioning() {
				t.Fatal("motion did not settle")
			}
			if tt.FramePending() {
				t.Fatal("settled rows keep requesting frames")
			}
		})
	}
}

func TestCollectionRowMotionScrollAndVirtualization(t *testing.T) {
	animation := Animation{Duration: 200 * time.Millisecond, Ease: Linear}
	state := ListState{KeepOffset: true, ReorderAnimation: &animation, Key: func(i int) any { return i }}
	built := 0
	tt, now := clockTester(func(c *context) {
		built = 0
		coreTable(c, &state, []TableColumn{{Title: "Name"}}, 10000, func(i, col int) { built++; coreText(c, fmt.Sprint(i)).Height(30) }).Fill()
	}, 400, 300)
	if built > 100 {
		t.Fatalf("materialized %d of 10000 rows", built)
	}
	state.ScrollTo(5000, Start)
	tt.Frame()
	for _, r := range tt.rt.trans {
		if r.moving != 0 {
			t.Fatalf("programmatic scrolling animated row %d", r.elem.rowIndex)
		}
	}
	*now = now.Add(time.Second)
	tt.Frame()
	if built > 100 {
		t.Fatalf("scroll materialized %d rows", built)
	}
	tt.Scroll(100, 150, 0, 120)
	for _, r := range tt.rt.trans {
		if r.moving != 0 {
			t.Fatal("wheel scrolling animated rows")
		}
	}
}

func TestCollectionRowMotionReducedAndDisable(t *testing.T) {
	order := []string{"A", "B", "C"}
	state := ListState{KeepOffset: true, ReorderAnimation: &Snappy, Key: func(i int) any { return order[i] }}
	tt, _ := clockTester(func(c *context) {
		coreList(c, &state, len(order), func(i int) { coreText(c, order[i]).Height(30) }).Fill()
	}, 300, 300)
	slices.Reverse(order)
	tt.Frame()
	tt.SetPreferences(Preferences{ReduceMotion: true})
	tt.Frame()
	for _, r := range tt.rt.trans {
		if r.moving != 0 {
			t.Fatal("reduced motion kept moving")
		}
	}
	state.ReorderAnimation = nil
	tt.Frame()
	if len(tt.rt.trans) != 0 {
		t.Fatal("disabled row motion retains transitions")
	}
}

func BenchmarkCollectionRowMotion(b *testing.B) {
	for _, enabled := range []bool{false, true} {
		b.Run(fmt.Sprint(enabled), func(b *testing.B) {
			state := ListState{Key: func(i int) any { return i }, KeepOffset: true}
			if enabled {
				state.ReorderAnimation = &Snappy
			}
			tt := coreNewTester(func(c *context) {
				coreTable(c, &state, []TableColumn{{Title: "Name"}}, 10000, func(i, col int) { coreText(c, fmt.Sprint(i)) }).Fill()
			}, 600, 400)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Frame()
			}
		})
	}
}

func TestCollectionHeightResizePresentsRowsImmediately(t *testing.T) {
	for _, kind := range []string{"List", "Table", "OutlineTable"} {
		t.Run(kind, func(t *testing.T) {
			order := make([]int, 100)
			for i := range order {
				order[i] = i
			}
			animation := Animation{Duration: 200 * time.Millisecond, Ease: Linear}
			s := ListState{KeepOffset: true, RevealRows: true, ReorderAnimation: &animation}
			outline := OutlineState[int]{List: s}
			tt, now := clockTester(func(c *context) {
				s.Key = func(i int) any { return order[i] }
				cell := func(id int) { coreText(c, fmt.Sprintf("row %d", id)).Height(30) }
				switch kind {
				case "List":
					coreList(c, &s, len(order), func(i int) { cell(order[i]) }).Fill()
				case "Table":
					coreTable(c, &s, []TableColumn{{Title: "Name"}}, len(order), func(i, _ int) { cell(order[i]) }).Fill()
				case "OutlineTable":
					coreOutlineTable(c, &outline, []TableColumn{{Title: "Name"}}, order, func(int) []int { return nil }, func(id, _ int) { cell(id) }).Fill()
				}
			}, 300, 120)
			*now = now.Add(time.Second)
			tt.Frame()
			if tt.HasText("row 6") {
				t.Fatal("row 6 should start outside the viewport")
			}
			tt.h.h = 360
			tt.Frame()
			if !tt.HasText("row 6") {
				t.Fatal("height-only growth did not materialize row 6")
			}
			for _, r := range tt.rt.trans {
				if r.t.Enter != nil || r.entering != 0 || r.ghost != nil {
					t.Fatal("height-only growth animated virtual rows")
				}
			}

			// A data removal still animates at a stable size. The next
			// height-only shrink must remove any active exit copies.
			tt.Frame()
			order = slices.Delete(order, 1, 2)
			tt.Frame()
			ghost := false
			for _, r := range tt.rt.trans {
				ghost = ghost || r.ghost != nil
			}
			if !ghost {
				t.Fatal("data removal at a stable size did not animate its exit")
			}
			tt.h.h = 120
			tt.Frame()
			for _, r := range tt.rt.trans {
				if r.moving != 0 || r.ghost != nil {
					t.Fatal("height-only shrink retained row motion")
				}
			}
		})
	}
}
