package tabs_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/tabs"
)

const expandedPlanTitle = "Plan and milestones for the next quarter"

func TestTabsDragAcrossResizedNeighbor(t *testing.T) {
	for _, tc := range []struct {
		name          string
		before, after string
		liftFirst     bool
	}{
		{"grow after press", "Plan", expandedPlanTitle, false},
		{"shrink after press", expandedPlanTitle, "Plan", false},
		{"grow after lift", "Plan", expandedPlanTitle, true},
		{"shrink after lift", expandedPlanTitle, "Plan", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			items := []tabs.TabItem{
				{ID: "notes", Label: "Notes"}, {ID: "plan", Label: tc.before},
				{ID: "files", Label: "Files"}, {ID: "history", Label: "History"},
			}
			selected := "files"
			var calls int
			tt := ui.NewTester(func(c *ui.Context) {
				tabs.Tabs(c, &selected, items, tabs.Options{
					Variant: tabs.TabsDeck, ReduceMotion: true,
					OnReorder: func(id string, to int) {
						if id != "notes" || to != 1 {
							t.Errorf("reorder = (%q, %d), want (notes, 1)", id, to)
						}
						calls++
					},
				})
			}, 800, 160)
			x, y, source := tabCenter(t, tt, "Notes")
			_, _, before := tabCenter(t, tt, tc.before)
			tt.Press(x, y)
			if tc.liftFirst {
				tt.Move(x+8, y)
			}
			items[1].Label = tc.after
			tt.Frame()
			_, _, after := tabCenter(t, tt, tc.after)
			if before.W == after.W {
				t.Fatal("neighbor width did not change")
			}
			_, _, files := tabCenter(t, tt, "Files")
			dropX := after.X + after.W - source.W/2
			tt.Move(dropX, y)
			_, _, neighbor := tabCenter(t, tt, tc.after)
			_, _, next := tabCenter(t, tt, "Files")
			if neighbor.X != source.X || next.X != files.X {
				t.Errorf("preview left edges = (%g, %g), want (%g, %g)", neighbor.X, next.X, source.X, files.X)
			}
			if calls != 0 {
				t.Errorf("reordered %d times before release", calls)
			}
			tt.Release(dropX, y)
			tt.Advance(time.Second)
			if calls != 1 || selected != "files" || tt.FramePending() {
				t.Fatalf("after release: calls=%d selected=%q pending=%v", calls, selected, tt.FramePending())
			}
		})
	}
}

func TestTabsReleaseAfterNeighborShrinksAtRest(t *testing.T) {
	items := []tabs.TabItem{
		{ID: "notes", Label: "Notes"}, {ID: "plan", Label: "Plan"}, {ID: "files", Label: "Files"},
	}
	selected := "notes"
	requests := 0
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.Options{
			Variant: tabs.TabsDeck, ReduceMotion: true,
			OnReorder: func(id string, to int) {
				requests++
				if id != "notes" || to != 1 {
					t.Fatalf("reorder = (%q, %d), want (notes, 1)", id, to)
				}
				items = moveSliceItem(items, 0, to)
			},
		})
	}, 800, 160)
	x, y, source := tabCenter(t, tt, "Notes")
	_, _, narrow := tabCenter(t, tt, "Plan")
	dropX := narrow.X + narrow.W - source.W/2
	items[1].Label = expandedPlanTitle
	tt.Frame()
	tt.Press(x, y)
	tt.Move(dropX, y)
	_, _, wide := tabCenter(t, tt, items[1].Label)
	if wide.W <= narrow.W || wide.X != narrow.X {
		t.Fatalf("expected the wide neighbor to remain in its original slot: narrow=%v wide=%v", narrow, wide)
	}
	items[1].Label = "Plan"
	tt.Frame()
	tt.Release(dropX, y)
	tt.Advance(time.Second)
	_, _, landed := tabCenter(t, tt, "Notes")
	if requests != 1 || selected != "notes" || landed.X+landed.W != narrow.X+narrow.W {
		t.Fatalf("after accepted release: requests=%d selected=%q landed=%v target=%v", requests, selected, landed, narrow)
	}
}

func TestTabsSettleAfterPrecedingTabResizes(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, end := range []string{"accept", "decline", "escape", "outside", "origin"} {
			t.Run(fmt.Sprintf("%s/rtl=%t", end, rtl), func(t *testing.T) {
				want := tabSettlePositions(t, end, rtl, false)
				got := tabSettlePositions(t, end, rtl, true)
				if got != want {
					t.Errorf("x at release, 50 ms and rest = %v, fresh drag = %v", got, want)
				}
			})
		}
	}
}

func tabSettlePositions(t *testing.T, end string, rtl, resize bool) [3]float32 {
	t.Helper()
	items := []tabs.TabItem{
		{ID: "plan", Label: expandedPlanTitle}, {ID: "files", Label: "Files"},
		{ID: "notes", Label: "Notes"}, {ID: "history", Label: "History"},
	}
	selected, calls := "files", 0
	tt := ui.NewTester(func(c *ui.Context) {
		tabs.Tabs(c, &selected, items, tabs.Options{Variant: tabs.TabsDeck, OnReorder: func(id string, to int) {
			calls++
			if id != "files" || to != 2 {
				t.Errorf("reorder = (%q, %d), want (files, 2)", id, to)
				return
			}
			if end == "accept" {
				items = moveSliceItem(items, 1, to)
			}
		}})
	}, 800, 160)
	if rtl {
		tt.SetDirection(ui.RightToLeft)
	}
	_, _, home := tabCenter(t, tt, "Files")
	_, _, notes := tabCenter(t, tt, "Notes")
	landing, offset := notes.X+notes.W-home.W, float32(12)
	if rtl {
		landing, offset = notes.X, -offset
	}
	if resize {
		items[0].Label = "Plan"
		tt.Frame()
	}
	_, y, source := tabCenter(t, tt, "Files")
	const grip = 9
	tt.Press(source.X+grip, y)
	items[0].Label = expandedPlanTitle
	tt.Frame()
	dropX := landing + offset + grip
	if end == "origin" {
		dropX = home.X + offset + grip
	}
	tt.Move(dropX, y)
	tt.Advance(300 * time.Millisecond)
	_, _, held := tabCenter(t, tt, "Files")
	if held.X != dropX-grip {
		t.Fatalf("grab moved after preceding tab resized: tab x=%g pointer x=%g", held.X, dropX)
	}
	switch end {
	case "escape":
		tt.Key(0, ui.KeyEscape)
	case "outside":
		y += held.H * 2
	}
	tt.Release(dropX, y)
	_, _, released := tabCenter(t, tt, "Files")
	tt.Advance(50 * time.Millisecond)
	_, _, midway := tabCenter(t, tt, "Files")
	tt.Advance(time.Second)
	_, _, settled := tabCenter(t, tt, "Files")
	wantX, wantCalls := home.X, 0
	if end == "accept" {
		wantX, wantCalls = landing, 1
	} else if end == "decline" {
		wantCalls = 1
	}
	if wantCalls > 0 && (released.X != held.X || midway.X <= min(held.X, wantX) || midway.X >= max(held.X, wantX)) {
		t.Errorf("settle x: held=%g released=%g midway=%g settled=%g want=%g", held.X, released.X, midway.X, settled.X, wantX)
	}
	if settled.X != wantX || calls != wantCalls || selected != "files" || tt.FramePending() {
		t.Fatalf("after settle: x=%g want=%g calls=%d want=%d selected=%q pending=%t", settled.X, wantX, calls, wantCalls, selected, tt.FramePending())
	}
	return [3]float32{released.X, midway.X, settled.X}
}

func TestTabsZeroWidthAutoScrollDoesNotProduceNaN(t *testing.T) {
	items := make([]tabs.TabItem, 10)
	for i := range items {
		items[i] = tabs.TabItem{ID: fmt.Sprintf("tab-%d", i), Label: fmt.Sprintf("Long Tab %d", i)}
	}
	selected := items[0].ID
	stripW := float32(220)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Width(stripW).Children(func() {
			tabs.Tabs(c, &selected, items, tabs.Options{
				Variant:      tabs.TabsDeck,
				ReduceMotion: true,
				OnReorder:    func(string, int) {},
			})
		})
	}, 320, 120)

	x, y, _ := tabCenter(t, tt, "Long Tab 0")
	tt.Press(x, y)
	tt.Move(x+12, y)

	// Collapse the strip to zero width while dragging; edge auto-scroll must not divide by zero.
	stripW = 0
	tt.Frame()
	tt.Move(x+16, y)
	tt.Advance(32 * time.Millisecond)

	// Restore width and finish drag cleanly; tab bounds must stay finite.
	stripW = 220
	tt.Frame()
	tt.Release(x+16, y)
	tt.Advance(time.Second)

	_, _, after := tabCenter(t, tt, "Long Tab 0")
	if math.IsNaN(float64(after.X)) || math.IsInf(float64(after.X), 0) {
		t.Fatalf("tab bounds became non-finite after zero-width drag: %+v", after)
	}
}
