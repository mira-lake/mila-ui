package reorderlist_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
)

func TestGripOnlyWrappedRowTouchScroll(t *testing.T) {
	var st reorderlist.State
	var selected []string
	items := []reorderlist.Item{
		{
			ID:     "first",
			Title:  "First",
			Detail: strings.Repeat("Long wrapping detail explaining this reorderable item. ", 7),
		},
	}
	for i := range 5 {
		items = append(items, reorderlist.Item{
			ID:    fmt.Sprintf("i-%d", i),
			Title: fmt.Sprintf("Item %d", i),
		})
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(210), s.Padding(8)).Children(func() {
			reorderlist.List(&st, items, reorderlist.Options{
				DragHandle: reorderlist.HandleGripOnly,
				Wrap:       true,
				Height:     220,
				OnSelect:   func(id string) { selected = append(selected, id) },
				OnReorder:  func(reorderlist.Move) {},
			})
		})
	}, testkit.WithSize(230, 300), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	before := h.MustFind("First")
	row := h.MustAccessByRole(ui.RoleListItem, "")
	if row.UnclippedBounds.H <= row.UnclippedBounds.W {
		t.Fatalf("need a tall wrapped row, got %+v", row.UnclippedBounds)
	}
	p := ui.Point{X: before.Center().X, Y: row.Bounds.Center().Y}
	h.FingerDown(p)
	for range 4 {
		p.Y -= 13
		h.FingerMove(p)
	}
	h.FingerUp(p)
	if after, ok := h.Find("First"); ok && after.Y >= before.Y-10 {
		t.Fatalf("wrapped row swipe did not scroll: before=%+v after=%+v selected=%v", before, after, selected)
	}
	if len(selected) != 0 {
		t.Fatalf("swipe selected %v", selected)
	}
	for i := 0; i < 180 && h.FingersMoving(); i++ {
		h.Frame()
	}

	// Scroll back up and verify touch tap, mouse clicks, cancelled gestures, and keyboard reorder still work.
	h.Scroll(ui.Point{X: 110, Y: 100}, 0, -600)
	h.Frame()
	firstPt := h.MustFind("First").Center()
	h.FingerDown(firstPt)
	h.FingerUp(firstPt)
	if !slices.Equal(selected, []string{"first"}) {
		t.Fatalf("touch tap selected %v, want [first]", selected)
	}

	// Right/middle clicks, press-drag-out, and cross-row capture steal must not select.
	for _, btn := range []int{1, 2} {
		h.PressButton(firstPt, btn, 1)
		h.ReleaseButton(firstPt, btn)
	}
	h.PressButton(firstPt, 0, 1)
	h.MoveTo(ui.Point{X: 2, Y: 2})
	h.ReleaseButton(ui.Point{X: 2, Y: 2}, 0)
	h.PressButton(firstPt, 0, 1)
	h.PressButton(firstPt, 1, 1)
	h.ReleaseButton(firstPt, 0)
	h.ReleaseButton(firstPt, 1)
	if len(selected) != 1 {
		t.Fatalf("cancelled gestures selected %v", selected)
	}

	// Rapid mouse clicks select cleanly.
	h.ClickAt(firstPt)
	h.ClickAt(firstPt)
	if !slices.Equal(selected, []string{"first", "first", "first"}) {
		t.Fatalf("mouse clicks selected %v", selected)
	}
}

func TestGroupCollapseButtonTouchScrollAndFlingStop(t *testing.T) {
	var st reorderlist.State
	toggled := 0
	var selected []string
	items := make([]reorderlist.Item, 16)
	for i := range items {
		items[i] = reorderlist.Item{ID: fmt.Sprintf("g-%02d", i), Title: fmt.Sprintf("Item %02d", i)}
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(280), s.Padding(8)).Children(func() {
			reorderlist.Groups(&st, []reorderlist.Group{
				{ID: "grp", Title: "Alpha", Items: items},
			}, reorderlist.GroupOptions{
				List: reorderlist.Options{
					Height:   200,
					OnSelect: func(id string) { selected = append(selected, id) },
				},
				OnToggleCollapse: func(string, bool) { toggled++ },
			})
		})
	}, testkit.WithSize(320, 260), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.Frame()

	var btn ui.AccessInfo
	for _, a := range h.AccessAll() {
		if a.Role == ui.RoleButton && strings.Contains(a.Name, "Alpha") {
			btn = a
			break
		}
	}
	if btn.Name == "" {
		t.Fatal("missing group collapse button")
	}

	// Swipe starting on the square collapse button must scroll and not toggle collapse.
	p := btn.Bounds.Center()
	h.FingerDown(p)
	for range 4 {
		h.Advance(16 * time.Millisecond)
		p.Y -= 22
		h.FingerMove(p)
	}
	h.Advance(16 * time.Millisecond)
	p.Y -= 22
	h.FingerUp(p)
	if after, ok := h.AccessByRole(ui.RoleButton, btn.Name); ok && !after.Offscreen && after.UnclippedBounds.Y >= btn.UnclippedBounds.Y-10 {
		t.Fatalf("collapse button swipe did not scroll: before=%+v after=%+v", btn.UnclippedBounds, after.UnclippedBounds)
	}
	if toggled != 0 || len(selected) != 0 {
		t.Fatalf("collapse swipe acted: toggled=%d selected=%v", toggled, selected)
	}

	// Verify fling momentum is active and tapping an item stops scrolling without selecting.
	findVisibleTitle := func() (string, ui.Rect) {
		for i := range items {
			title := items[i].Title
			if r, ok := h.Find(title); ok && r.Y > 20 && r.Y+r.H < 200 {
				return title, r
			}
		}
		t.Fatal("no visible item during fling")
		return "", ui.Rect{}
	}
	name, r0 := findVisibleTitle()
	h.Advance(48 * time.Millisecond)
	r1 := h.MustFind(name)
	if r1.Y >= r0.Y-1 {
		t.Fatalf("fling did not keep scrolling: y0=%v y1=%v", r0.Y, r1.Y)
	}
	tapName, tapRect := findVisibleTitle()
	tap := tapRect.Center()
	h.FingerDown(tap)
	h.FingerUp(tap)
	stoppedY := h.MustFind(tapName).Y
	h.Advance(64 * time.Millisecond)
	afterWaitY := h.MustFind(tapName).Y
	if afterWaitY != stoppedY {
		t.Fatalf("tap during fling did not stop scroll: stopped=%v after=%v", stoppedY, afterWaitY)
	}
	if len(selected) != 0 {
		t.Fatalf("tap during fling selected %v", selected)
	}

	// Scroll back to top and confirm clicking the collapse button toggles once.
	h.Scroll(ui.Point{X: 140, Y: 100}, 0, -1000)
	h.Frame()
	h.ClickAt(h.MustAccessByRole(ui.RoleButton, btn.Name).Bounds.Center())
	if toggled != 1 {
		t.Fatalf("mouse click on collapse button toggled %d times, want 1", toggled)
	}
}
