package tabs_test

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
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
			items := ui.NewSignalFunc([]tabs.Item{
				{ID: "notes", Label: "Notes"},
				{ID: "plan", Label: tc.before},
				{ID: "files", Label: "Files"},
				{ID: "history", Label: "History"},
			}, nil)
			selected := ui.NewSignal("files")
			var calls int
			h := testkit.New(t, func() {
				tabs.Tabs(selected, items, tabs.Options{
					Variant: tabs.Deck,
					OnReorder: func(id string, to int) {
						if id != "notes" || to != 1 {
							t.Errorf("reorder = (%q, %d), want (notes, 1)", id, to)
						}
						calls++
					},
				})
			}, testkit.WithSize(800, 160), testkit.WithReduceMotion(true))
			x, y, source := tabCenter(t, h, "Notes")
			_, _, before := tabCenter(t, h, tc.before)
			h.Press(pt(x, y), 0)
			if tc.liftFirst {
				h.MoveTo(pt(x+8, y))
			}
			cur := slices.Clone(items.Peek())
			cur[1].Label = tc.after
			items.Set(cur)
			h.Frame()
			_, _, after := tabCenter(t, h, tc.after)
			if before.W == after.W {
				t.Fatal("neighbor width did not change")
			}
			_, _, files := tabCenter(t, h, "Files")
			dropX := after.X + after.W - source.W/2
			h.MoveTo(pt(dropX, y))
			_, _, neighbor := tabCenter(t, h, tc.after)
			_, _, next := tabCenter(t, h, "Files")
			if neighbor.X != source.X || next.X != files.X {
				t.Errorf("preview left edges = (%g, %g), want (%g, %g)", neighbor.X, next.X, source.X, files.X)
			}
			if calls != 0 {
				t.Errorf("reordered %d times before release", calls)
			}
			h.Release(pt(dropX, y))
			h.Advance(time.Second)
			if calls != 1 || selected.Peek() != "files" || h.MotionPending() {
				t.Fatalf("after release: calls=%d selected=%q pending=%v", calls, selected.Peek(), h.MotionPending())
			}
		})
	}
}

func TestTabsReleaseAfterNeighborShrinksAtRest(t *testing.T) {
	items := ui.NewSignalFunc([]tabs.Item{
		{ID: "notes", Label: "Notes"},
		{ID: "plan", Label: "Plan"},
		{ID: "files", Label: "Files"},
	}, nil)
	selected := ui.NewSignal("notes")
	requests := 0
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Variant: tabs.Deck,
			OnReorder: func(id string, to int) {
				requests++
				if id != "notes" || to != 1 {
					t.Fatalf("reorder = (%q, %d), want (notes, 1)", id, to)
				}
				items.Set(moveSliceItem(items.Peek(), 0, to))
			},
		})
	}, testkit.WithSize(800, 160), testkit.WithReduceMotion(true))
	x, y, source := tabCenter(t, h, "Notes")
	_, _, narrow := tabCenter(t, h, "Plan")
	dropX := narrow.X + narrow.W - source.W/2
	cur := slices.Clone(items.Peek())
	cur[1].Label = expandedPlanTitle
	items.Set(cur)
	h.Frame()
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(dropX, y))
	_, _, wide := tabCenter(t, h, expandedPlanTitle)
	if wide.W <= narrow.W || wide.X != narrow.X {
		t.Fatalf("expected the wide neighbor to remain in its original slot: narrow=%v wide=%v", narrow, wide)
	}
	cur = slices.Clone(items.Peek())
	cur[1].Label = "Plan"
	items.Set(cur)
	h.Frame()
	h.Release(pt(dropX, y))
	h.Advance(time.Second)
	_, _, landed := tabCenter(t, h, "Notes")
	if requests != 1 || selected.Peek() != "notes" || landed.X+landed.W != narrow.X+narrow.W {
		t.Fatalf("after accepted release: requests=%d selected=%q landed=%v target=%v", requests, selected.Peek(), landed, narrow)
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
	items := ui.NewSignalFunc([]tabs.Item{
		{ID: "plan", Label: expandedPlanTitle},
		{ID: "files", Label: "Files"},
		{ID: "notes", Label: "Notes"},
		{ID: "history", Label: "History"},
	}, nil)
	selected := ui.NewSignal("files")
	calls := 0
	h := testkit.New(t, func() {
		tabs.Tabs(selected, items, tabs.Options{
			Variant: tabs.Deck,
			OnReorder: func(id string, to int) {
				calls++
				if id != "files" || to != 2 {
					t.Errorf("reorder = (%q, %d), want (files, 2)", id, to)
					return
				}
				if end == "accept" {
					items.Set(moveSliceItem(items.Peek(), 1, to))
				}
			},
		})
	}, testkit.WithSize(800, 160))
	if rtl {
		h.SetDirection(ui.RightToLeft)
	}
	_, _, home := tabCenter(t, h, "Files")
	_, _, notes := tabCenter(t, h, "Notes")
	landing, offset := notes.X+notes.W-home.W, float32(12)
	if rtl {
		landing, offset = notes.X, -offset
	}
	if resize {
		cur := slices.Clone(items.Peek())
		cur[0].Label = "Plan"
		items.Set(cur)
		h.Frame()
	}
	_, y, source := tabCenter(t, h, "Files")
	const grip = 9
	h.Press(pt(source.X+grip, y), 0)
	cur := slices.Clone(items.Peek())
	cur[0].Label = expandedPlanTitle
	items.Set(cur)
	h.Frame()
	dropX := landing + offset + grip
	if end == "origin" {
		dropX = home.X + offset + grip
	}
	h.MoveTo(pt(dropX, y))
	h.Advance(300 * time.Millisecond)
	_, _, held := tabCenter(t, h, "Files")
	if held.X != dropX-grip {
		t.Fatalf("grab moved after preceding tab resized: tab x=%g pointer x=%g", held.X, dropX)
	}
	switch end {
	case "escape":
		h.Key(0, ui.KeyEscape)
	case "outside":
		y += held.H * 2
	}
	h.Release(pt(dropX, y))
	_, _, released := tabCenter(t, h, "Files")
	h.Advance(50 * time.Millisecond)
	_, _, midway := tabCenter(t, h, "Files")
	h.Advance(time.Second)
	_, _, settled := tabCenter(t, h, "Files")
	wantX, wantCalls := home.X, 0
	if end == "accept" {
		wantX, wantCalls = landing, 1
	} else if end == "decline" {
		wantCalls = 1
	}
	if wantCalls > 0 && (released.X != held.X || midway.X <= min(held.X, wantX) || midway.X >= max(held.X, wantX)) {
		t.Errorf("settle x: held=%g released=%g midway=%g settled=%g want=%g", held.X, released.X, midway.X, settled.X, wantX)
	}
	if settled.X != wantX || calls != wantCalls || selected.Peek() != "files" || h.MotionPending() {
		t.Fatalf("after settle: x=%g want=%g calls=%d want=%d selected=%q pending=%t", settled.X, wantX, calls, wantCalls, selected.Peek(), h.MotionPending())
	}
	return [3]float32{released.X, midway.X, settled.X}
}

func TestTabsZeroWidthAutoScrollDoesNotProduceNaN(t *testing.T) {
	items := make([]tabs.Item, 10)
	for i := range items {
		items[i] = tabs.Item{ID: fmt.Sprintf("tab-%d", i), Label: fmt.Sprintf("Long Tab %d", i)}
	}
	selected := ui.NewSignal(items[0].ID)
	stripW := ui.NewSignal[float32](220)
	h := testkit.New(t, func() {
		ui.Box().Style(s.Dynamic(func() s.Attr {
			return s.Width(stripW.Get())
		})).Children(func() {
			tabs.Tabs(selected, items, tabs.Options{
				Variant:   tabs.Deck,
				OnReorder: func(string, int) {},
			})
		})
	}, testkit.WithSize(320, 120), testkit.WithReduceMotion(true))

	x, y, _ := tabCenter(t, h, "Long Tab 0")
	h.Press(pt(x, y), 0)
	h.MoveTo(pt(x+12, y))

	// Collapse the strip to zero width while dragging; edge auto-scroll must not divide by zero.
	stripW.Set(0)
	h.Frame()
	h.MoveTo(pt(x+16, y))
	h.Advance(32 * time.Millisecond)

	// Restore width and finish drag cleanly; tab bounds must stay finite.
	stripW.Set(220)
	h.Frame()
	h.Release(pt(x+16, y))
	h.Advance(time.Second)

	_, _, after := tabCenter(t, h, "Long Tab 0")
	if math.IsNaN(float64(after.X)) || math.IsInf(float64(after.X), 0) {
		t.Fatalf("tab bounds became non-finite after zero-width drag: %+v", after)
	}
}
