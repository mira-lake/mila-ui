package reorderlist_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGridActivationKeyboardAndCrossRowDrag(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.GridItem{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}, {ID: "d", Label: "D"}}, nil)
	selected := ui.NewSignal("")
	var opens []string
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{SelectedID: selected, MinWidth: 145, Height: 64,
			OnActivate: func(id string) { opens = append(opens, id) },
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(340, 220))
	rect := func(name string) ui.Rect {
		r, ok := h.Find(name)
		if !ok {
			t.Fatalf("missing %s", name)
		}
		return r
	}
	h.ClickRect(rect("A"))
	if len(opens) != 1 || opens[0] != "a" || selected.Peek() != "a" {
		t.Fatalf("click %v selection %q", opens, selected.Peek())
	}
	h.Key(ui.Alt, ui.KeyRight)
	h.Key(0, ui.KeyEnter)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 1}) || len(opens) != 2 || opens[1] != "a" {
		t.Fatalf("keyboard %v %v", moves, opens)
	}
	h.DragRectTo(rect("B"), ui.Point{X: 318, Y: 99}, 8)
	if len(moves) != 2 || moves[1] != (reorderlist.Move{ID: "b", From: 0, To: 3}) || len(opens) != 2 {
		t.Fatalf("drop %v openings %v", moves, opens)
	}
	h.Press(testkit.RectCenter(rect("A")), 0)
	h.MoveTo(ui.Point{X: 300, Y: 100})
	items.Set(items.Peek()[1:])
	h.Frame()
	h.Release(ui.Point{X: 300, Y: 100})
	if len(moves) != 2 || len(opens) != 2 {
		t.Fatalf("stale move or click %v %v", moves, opens)
	}
}

func TestHeaderOnlyDrag(t *testing.T) {
	var state reorderlist.State
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		reorderlist.List(&state, []reorderlist.Item{{ID: "one", Title: "One", Body: func() { ui.Text("Reading") }}, {ID: "two", Title: "Two", Detail: "Secondary"}, {ID: "three", Title: "Three"}}, reorderlist.Options{
			DragHandle: reorderlist.HandleHeader, Header: func(it reorderlist.Item) { ui.Text("Move " + it.Title) },
			OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		})
	}, testkit.WithSize(430, 350))
	drag := func(label string) {
		r, ok := h.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		h.DragRectTo(r, ui.Point{X: 130, Y: 200}, 8)
		h.Advance(500 * time.Millisecond)
	}
	drag("Reading")
	if len(moves) != 0 {
		t.Fatal("body initiated drag")
	}
	drag("Move One")
	if len(moves) != 1 || moves[0].ID != "one" || moves[0].To != 2 {
		t.Fatalf("header drag %v", moves)
	}
}

func TestGridPolicyAndUpdatedValuesDuringDrag(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.GridItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}, nil)
	moves := 0
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{MinWidth: 145, Height: 64, CanMove: func(m reorderlist.Move) bool { return m.To != 1 }, OnReorder: func(m reorderlist.Move) {
			if m.From != 0 || m.To != 2 || m.ID != "a" {
				t.Fatalf("unexpected move: %+v", m)
			}
			moves++
		}}).Style(s.Size(s.Fill))
	}, testkit.WithSize(500, 240))
	a, _ := h.Find("Alpha")
	h.ClickRect(a)
	h.Key(ui.Alt, ui.KeyRight)
	if moves != 0 {
		t.Fatal("policy did not veto keyboard move")
	}
	h.Press(testkit.RectCenter(a), 0)
	h.MoveTo(ui.Point{X: 270, Y: 36})
	next := append([]reorderlist.GridItem(nil), items.Peek()...)
	next[1].Detail = "Updated"
	items.Set(next)
	h.Frame()
	h.MoveTo(ui.Point{X: 460, Y: 36})
	h.Release(ui.Point{X: 460, Y: 36})
	if moves != 1 {
		t.Fatalf("value refresh broke drag: %d", moves)
	}
}

func TestGridCancelledAndDisabledDragsDoNotActivate(t *testing.T) {
	disabled := ui.NewSignal(false)
	events := 0
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
			reorderlist.Grid([]reorderlist.GridItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, reorderlist.GridOptions{
				OnActivate: func(string) { events++ },
				OnReorder:  func(reorderlist.Move) { events++ },
				Content:    func(item reorderlist.GridItem) { ui.Text("Card " + item.Label) },
			}).Style(s.Size(s.Fill))
		})
	}, testkit.WithSize(480, 220))
	a, ok := h.Find("Card Alpha")
	if !ok {
		t.Fatal("missing custom content")
	}
	end := ui.Point{X: 440, Y: 36}
	h.Press(testkit.RectCenter(a), 0)
	h.MoveTo(end)
	h.Key(0, ui.KeyEscape)
	h.Release(end)
	if events != 0 {
		t.Fatalf("escape delivered %d events", events)
	}
	h.Press(testkit.RectCenter(a), 0)
	h.MoveTo(end)
	disabled.Set(true)
	h.Frame()
	h.Release(end)
	h.ClickRect(a)
	h.Key(ui.Alt, ui.KeyRight)
	h.Key(0, ui.KeySpace)
	if events != 0 {
		t.Fatalf("disabled grid delivered %d events", events)
	}
}

func TestGridDragSuppressesTileTooltip(t *testing.T) {
	disabled := ui.NewSignal(false)
	var grid, other ui.Element
	h := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			other = ui.Button("Other")
			ui.Column().Disabled(disabled).Style(s.Grow(1)).Children(func() {
				grid = reorderlist.Grid([]reorderlist.GridItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta", Detail: "Second"}},
					reorderlist.GridOptions{OnReorder: func(reorderlist.Move) {}}).Style(s.Size(s.Fill))
			})
		})
	}, testkit.WithSize(380, 200))
	from := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds.Center()
	to := h.MustAccessByRole(ui.RoleText, "Second").Bounds.Center()
	h.Press(from, 0)
	h.MoveTo(to)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "Second"); ok {
		t.Fatal("target tooltip covered the dragged tile")
	}
	other.Focus()
	h.MoveTo(to)
	h.Advance(time.Second)
	if _, ok := h.AccessByRole(ui.RoleTooltip, "Second"); ok {
		t.Error("target tooltip appeared during drag after focus moved")
	}
	h.Key(0, ui.KeyEscape)
	h.Release(to)
	h.MoveTo(from)
	h.MoveTo(to)
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Second")
	grid.KeepFocus()
	h.Press(from, 0)
	h.MoveTo(to)
	disabled.Set(true)
	h.Frame()
	h.Release(to)
	disabled.Set(false)
	h.Frame()
	h.MoveTo(from)
	h.MoveTo(to)
	h.Advance(time.Second)
	h.MustAccessByRole(ui.RoleTooltip, "Second")
}

func TestHeaderSlotRevisionAndSelection(t *testing.T) {
	rows := ui.NewSignalFunc([]reorderlist.Item{{ID: "a", Title: "Alpha", Detail: "Readout"}, {ID: "b", Title: "Beta"}}, nil)
	var activated []string
	h := testkit.New(t, func() {
		reorderlist.List(nil, rows, reorderlist.Options{
			DragHandle: reorderlist.HandleHeader,
			Header:     func(it reorderlist.Item) { ui.Text("Drag " + it.Title) },
			OnSelect:   func(id string) { activated = append(activated, id) },
			OnReorder:  func(reorderlist.Move) {},
		})
	}, testkit.WithSize(430, 290))
	if !h.HasExactText("Drag Alpha") || h.HasExactText("Alpha") {
		t.Fatalf("custom header did not replace the title: %v", h.Texts())
	}
	next := append([]reorderlist.Item(nil), rows.Peek()...)
	next[0].Title = "Updated"
	rows.Set(next)
	h.Frame()
	if !h.HasExactText("Drag Updated") || h.HasExactText("Drag Alpha") {
		t.Fatalf("stale header: %v", h.Texts())
	}
	for _, label := range []string{"Readout", "Drag Updated"} {
		r, ok := h.Find(label)
		if !ok {
			t.Fatalf("missing %s", label)
		}
		h.ClickRect(r)
	}
	if len(activated) != 1 || activated[0] != "a" {
		t.Fatalf("header-only selection = %v", activated)
	}
}

func TestGridRejectsTemporaryReorderBeforeDragThreshold(t *testing.T) {
	original := []reorderlist.GridItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}
	items := ui.NewSignalFunc(original, nil)
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			MinWidth: 145, Height: 64,
			OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(500, 240))
	a, ok := h.Find("Alpha")
	if !ok {
		t.Fatal("missing first grid item")
	}
	h.Press(testkit.RectCenter(a), 0)
	items.Set(reorderlist.MoveSlice(original, 0, 1))
	h.Frame()
	h.MoveTo(ui.Point{X: 295, Y: 34})
	items.Set(original)
	h.Frame()
	end := ui.Point{X: 475, Y: 34}
	h.MoveTo(end)
	h.Release(end)
	if len(moves) > 0 {
		t.Fatalf("drag after a temporary order change moved %v", moves)
	}
	h.DragRectTo(a, end, 8)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 2}) {
		t.Fatalf("next drag on restored order: %v", moves)
	}
}

func TestGridKeyboardKeepsTargetInReadingOrder(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.GridItem{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "Gamma"}}, nil)
	var moves []reorderlist.Move
	var opened string
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			OnActivate: func(id string) { opened = id },
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(380, 220))
	b, ok := h.Find("Beta")
	if !ok {
		t.Fatal("missing Beta")
	}
	h.ClickRect(b)
	opened = ""
	for _, key := range []ui.Key{ui.KeyDown, ui.KeyRight, ui.KeyLeft, ui.KeyUp, ui.KeyLeft, ui.KeyRight} {
		h.Key(ui.Alt, key)
		h.Frame()
	}
	want := []int{2, 1, 0, 1}
	if len(moves) != len(want) || opened != "" {
		t.Fatalf("keyboard moves: %v, activation: %q", moves, opened)
	}
	for i, to := range want {
		if m := moves[i]; m.ID != "b" || m.To != to {
			t.Fatalf("step %d: %v", i, m)
		}
	}
	h.Key(0, ui.KeySpace)
	if opened != "b" {
		t.Fatalf("space activated %q after reordering", opened)
	}
}

func TestDefaultHeaderExcludesDetailFromDrag(t *testing.T) {
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		reorderlist.List(nil, []reorderlist.Item{
			{ID: "a", Title: "Alpha", Detail: "Selectable note"},
			{ID: "b", Title: "Beta"},
			{ID: "c", Title: "Gamma"},
		}, reorderlist.Options{
			DragHandle: reorderlist.HandleHeader,
			OnReorder:  func(m reorderlist.Move) { moves = append(moves, m) },
		})
	}, testkit.WithSize(420, 320))
	for _, text := range []string{"Selectable note", "Alpha"} {
		r, ok := h.Find(text)
		if !ok {
			t.Fatalf("missing %s", text)
		}
		h.DragRectTo(r, ui.Point{X: 135, Y: 200}, 9)
		h.Advance(time.Second)
		if text == "Selectable note" && len(moves) != 0 {
			t.Fatal("dragged the row from the detail text")
		}
	}
	if len(moves) != 1 || moves[0].ID != "a" || moves[0].To != 2 {
		t.Fatalf("header moves %v", moves)
	}
}

func TestGridRTLAltArrowsAndKeyRepeatGuarded(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.GridItem{
		{ID: "a", Label: "A"},
		{ID: "b", Label: "B"},
		{ID: "c", Label: "C"},
	}, nil)
	selected := ui.NewSignal("b")
	var opens []string
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			SelectedID: selected,
			MinWidth:   120,
			Height:     64,
			OnActivate: func(id string) { opens = append(opens, id) },
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(420, 180))
	h.SetDirection(ui.RightToLeft)
	h.Frame()

	// Focus grid on "b" (index 1).
	h.Key(0, ui.KeyTab)
	h.Frame()

	// In RTL, reading order advances left (+1) and retreats right (-1).
	h.Key(ui.Alt, ui.KeyLeft)
	h.Frame()
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "b", From: 1, To: 2}) {
		t.Fatalf("RTL Alt+Left got moves %+v, want b 1->2", moves)
	}
	h.Key(ui.Alt, ui.KeyRight)
	h.Frame()
	if len(moves) != 2 || moves[1] != (reorderlist.Move{ID: "b", From: 2, To: 1}) {
		t.Fatalf("RTL Alt+Right got moves %+v, want b 2->1", moves)
	}

	// Auto-repeat Enter/Space must not fire OnActivate repeatedly.
	h.KeyPress(0, ui.KeyEnter)
	h.KeyRepeat(0, ui.KeyEnter)
	h.KeyRelease(0, ui.KeyEnter)
	h.KeyPress(0, ui.KeySpace)
	h.KeyRepeat(0, ui.KeySpace)
	h.KeyRelease(0, ui.KeySpace)
	if len(opens) != 2 {
		t.Fatalf("auto-repeat fired extra activations: opens=%v (want 2)", opens)
	}
}

func TestGridMidDragSingleLiftedCardAndTargetYields(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.GridItem{
		{ID: "aurora", Label: "Aurora", Detail: "$128.50"},
		{ID: "atlas", Label: "Atlas", Detail: "$86.00"},
		{ID: "orbit", Label: "Orbit", Detail: "$240.16"},
		{ID: "relay", Label: "Relay", Detail: "$42.75"},
		{ID: "prism", Label: "Prism", Detail: "$15.20"},
		{ID: "edge", Label: "Edge", Detail: "$103.40"},
	}, nil)
	selected := ui.NewSignal("")
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			SelectedID: selected,
			MinWidth:   156,
			Height:     72,
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		}).Style(s.Size(s.Fill))
	}, testkit.WithSize(560, 200), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	auroraSlot := h.MustAccessByRole(ui.RoleListItem, "Aurora").Bounds
	atlasRest := h.MustFind("Atlas")
	prismSlot := h.MustAccessByRole(ui.RoleListItem, "Prism").Bounds
	prismRest := h.MustFind("Prism")

	from := auroraSlot.Center()
	to := prismSlot.Center()
	h.Press(from, 0)
	for step := 1; step <= 8; step++ {
		frac := float32(step) / 8
		h.MoveTo(ui.Point{
			X: from.X + (to.X-from.X)*frac,
			Y: from.Y + (to.Y-from.Y)*frac,
		})
	}
	h.Frame()

	// Neighbor tiles must shift in reading order to vacate the target slot.
	atlasMid := h.MustFind("Atlas")
	prismMid := h.MustFind("Prism")
	if atlasMid.X >= atlasRest.X-40 {
		t.Fatalf("Atlas did not shift left into vacated source slot: rest=%+v mid=%+v", atlasRest, atlasMid)
	}
	if prismMid.X >= prismRest.X-40 {
		t.Fatalf("Prism did not yield out of target slot: rest=%+v mid=%+v", prismRest, prismMid)
	}

	// Source slot must not retain a duplicate solid accent card while dragging.
	img := h.Image()
	bluePixels := 0
	for y := int(auroraSlot.Y) + 8; y < int(auroraSlot.Y)+16; y++ {
		for x := int(auroraSlot.X) + 16; x < int(auroraSlot.X+auroraSlot.W)-16; x++ {
			px := img.RGBAAt(x, y)
			if int(px.B)-int(px.R) > 60 {
				bluePixels++
			}
		}
	}
	if bluePixels > 10 {
		t.Fatalf("source slot kept duplicate solid accent card during drag: bluePixels=%d slot=%+v", bluePixels, auroraSlot)
	}

	h.Release(to)
	h.Frame()
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "aurora", From: 0, To: 4}) {
		t.Fatalf("drop moves = %+v, want [{aurora 0 4}]", moves)
	}
}

func TestGridDragReleaseOutsideDoesNotCommit(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.GridItem{
		{ID: "aurora", Label: "Aurora"},
		{ID: "atlas", Label: "Atlas"},
		{ID: "orbit", Label: "Orbit"},
		{ID: "relay", Label: "Relay"},
		{ID: "prism", Label: "Prism"},
		{ID: "edge", Label: "Edge"},
	}, nil)
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(40)).Children(func() {
			reorderlist.Grid(items, reorderlist.GridOptions{
				MinWidth: 120,
				Height:   64,
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			}).Style(s.Width(420), s.Height(160))
		})
	}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
	h.Frame()

	gridRect := h.MustAccessByRole(ui.RoleList, "").Bounds
	auroraSlot := h.MustAccessByRole(ui.RoleListItem, "Aurora").Bounds
	from := auroraSlot.Center()
	outside := ui.Point{X: gridRect.X + gridRect.W + 80, Y: gridRect.Y + gridRect.H + 80}

	h.Press(from, 0)
	h.MoveTo(ui.Point{X: from.X + 40, Y: from.Y + 40})
	h.MoveTo(outside)
	h.Frame()
	h.Release(outside)
	h.Frame()

	if len(moves) != 0 {
		t.Fatalf("releasing outside grid bounds committed move: moves=%+v", moves)
	}
}

func TestGridEdgeAutoScrollCrossScreenDrag(t *testing.T) {
	initial := make([]reorderlist.GridItem, 24)
	for i := range initial {
		initial[i] = reorderlist.GridItem{
			ID:    fmt.Sprintf("tile-%02d", i),
			Label: fmt.Sprintf("Tile %02d", i),
		}
	}
	items := ui.NewSignalFunc(initial, nil)
	scroll := ui.NewScrollState()
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			MinWidth: 140,
			Height:   64,
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		}).TrackScroll(scroll).Style(s.Width(480), s.Height(210))
	}, testkit.WithSize(520, 260), testkit.WithReduceMotion(true))
	h.Frame()

	gridRect := h.MustAccessByRole(ui.RoleList, "").Bounds
	firstSlot := h.MustAccessByRole(ui.RoleListItem, "Tile 00").Bounds
	from := firstSlot.Center()
	edgePt := ui.Point{X: gridRect.X + gridRect.W*0.5, Y: gridRect.Y + gridRect.H - 12}

	h.Press(from, 0)
	h.MoveTo(ui.Point{X: from.X, Y: from.Y + 20})
	h.MoveTo(edgePt)
	for range 60 {
		h.Advance(25 * time.Millisecond)
	}
	scrolledY := ui.Untrack(scroll.Y)
	if scrolledY < 100 {
		t.Fatalf("dragging near bottom edge did not auto-scroll multi-screen grid: scrollY=%.1f", scrolledY)
	}
	dropPt := ui.Point{X: gridRect.X + gridRect.W*0.5, Y: gridRect.Y + gridRect.H*0.5}
	h.MoveTo(dropPt)
	h.Frame()
	h.Release(dropPt)
	h.Frame()

	if len(moves) != 1 || moves[0].From != 0 || moves[0].To < 9 {
		t.Fatalf("cross-screen auto-scroll drag did not commit far target move: moves=%+v scrollY=%.1f", moves, scrolledY)
	}
}

func TestGridOrderChangeDuringScrollWatchCancelsWithoutGhostWellOrOOBCanMove(t *testing.T) {
	initial := make([]reorderlist.GridItem, 24)
	for i := range initial {
		initial[i] = reorderlist.GridItem{
			ID:    fmt.Sprintf("tile-%02d", i),
			Label: fmt.Sprintf("Tile %02d", i),
		}
	}
	items := ui.NewSignalFunc(initial, nil)
	hostScroll := ui.NewScrollState()
	var badCanMove []reorderlist.Move
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		ui.Watch(hostScroll.Y, func(y, _ float32) {
			if y > 20 && len(items.Peek()) > 4 {
				items.Set(slices.Clone(items.Peek()[:4]))
			}
		})
		reorderlist.Grid(items, reorderlist.GridOptions{
			MinWidth: 140,
			Height:   64,
			CanMove: func(m reorderlist.Move) bool {
				cur := items.Peek()
				if m.ID == "" || m.From < 0 || m.From >= len(cur) || m.To < 0 || m.To >= len(cur) {
					badCanMove = append(badCanMove, m)
					return false
				}
				return true
			},
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
			},
		}).TrackScroll(hostScroll).Style(s.Width(480), s.Height(210))
	}, testkit.WithSize(520, 260), testkit.WithReduceMotion(true))
	h.Frame()

	rest0 := h.MustFind("Tile 00")
	rest1 := h.MustFind("Tile 01")
	tile5 := h.MustAccessByRole(ui.RoleListItem, "Tile 05").Bounds
	from := tile5.Center()
	liftPt := ui.Point{X: from.X, Y: from.Y + 20}

	h.Press(from, 0)
	h.MoveTo(liftPt)
	// Trigger a small non-autoscroll scroll (> 20 DIP so host Watch(hostScroll.Y) shrinks items
	// while rows 0..1 remain visible in the viewport) so gridDragState's Watch(scroll.Y) runs
	// refreshDragTarget in the same flush.
	hostScroll.ScrollTo(0, 24)
	h.Frame()
	if len(items.Peek()) != 4 {
		t.Fatalf("host scroll watch did not shrink items: len=%d scrollY=%.1f", len(items.Peek()), ui.Untrack(hostScroll.Y))
	}
	h.Release(liftPt)
	h.Advance(300 * time.Millisecond)

	if len(badCanMove) > 0 {
		t.Fatalf("CanMove received out-of-bounds or empty-ID move after order change: %+v", badCanMove)
	}
	if len(moves) != 0 {
		t.Fatalf("unexpected commit after scroll-triggered order change: %+v", moves)
	}
	after0 := h.MustFind("Tile 00")
	after1 := h.MustFind("Tile 01")
	if after0.X != rest0.X || after0.Y != rest0.Y || after1.X != rest1.X || after1.Y != rest1.Y {
		t.Fatalf("tiles remained displaced after canceled drag: rest0=%+v after0=%+v rest1=%+v after1=%+v",
			rest0, after0, rest1, after1)
	}
}

func TestGridSingleVisibleRowMultiRowDrag(t *testing.T) {
	t.Run("top-row-visible", func(t *testing.T) {
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
			{ID: "d", Label: "Delta"},
		}, nil)
		var moves []reorderlist.Move
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Align(s.Start)).Children(func() {
				reorderlist.Grid(items, reorderlist.GridOptions{
					MinWidth: 140,
					Height:   72,
					OnReorder: func(m reorderlist.Move) {
						moves = append(moves, m)
						items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
					},
				}).Style(s.Width(360), s.Height(78))
			})
		}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
		h.Frame()

		slotA := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds
		slotB := h.MustAccessByRole(ui.RoleListItem, "Beta").Bounds
		h.DragRectTo(slotA, slotB.Center(), 6)
		h.Frame()
		if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 1}) {
			t.Fatalf("single-visible-row multi-row grid drag failed: moves=%+v", moves)
		}
	})

	t.Run("partial-last-row-visible", func(t *testing.T) {
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
			{ID: "d", Label: "Delta"},
			{ID: "e", Label: "Epsilon"},
		}, nil)
		scroll := ui.NewScrollState()
		var moves []reorderlist.Move
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill), s.Align(s.Start)).Children(func() {
				reorderlist.Grid(items, reorderlist.GridOptions{
					MinWidth: 140,
					Height:   72,
					OnReorder: func(m reorderlist.Move) {
						moves = append(moves, m)
						items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
					},
				}).TrackScroll(scroll).Style(s.Width(360), s.Height(84))
			})
		}, testkit.WithSize(400, 140), testkit.WithReduceMotion(true))
		h.Frame()

		scroll.ScrollTo(0, ui.Untrack(scroll.MaxY))
		h.Frame()
		h.Frame()

		gridRect := h.MustAccessByRole(ui.RoleList, "").Bounds
		slotE := h.MustAccessByRole(ui.RoleListItem, "Epsilon").Bounds
		from := slotE.Center()
		topEdge := ui.Point{X: gridRect.X + gridRect.W*0.25, Y: gridRect.Y + 6}
		h.Press(from, 0)
		h.MoveTo(ui.Point{X: from.X + 16, Y: from.Y})
		h.MoveTo(topEdge)
		for range 25 {
			h.Advance(25 * time.Millisecond)
		}
		h.Release(topEdge)
		h.Frame()
		if len(moves) != 1 || moves[0].ID != "e" || moves[0].To >= 4 {
			t.Fatalf("partial last row single-visible-row drag failed: moves=%+v scrollY=%.1f", moves, ui.Untrack(scroll.Y))
		}
	})
}

func TestGridElementDirectionOverrideAlignsOverlayCard(t *testing.T) {
	cases := []struct {
		name     string
		winDir   ui.Direction
		gridDir  ui.Direction
		ancestor bool
		dragDX   float32
	}{
		{name: "ltr-window-rtl-ancestor", winDir: ui.LeftToRight, gridDir: ui.RightToLeft, ancestor: true, dragDX: -16},
		{name: "ltr-window-rtl-element", winDir: ui.LeftToRight, gridDir: ui.RightToLeft, ancestor: false, dragDX: -16},
		{name: "rtl-window-ltr-element", winDir: ui.RightToLeft, gridDir: ui.LeftToRight, ancestor: false, dragDX: 16},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items := ui.NewSignalFunc([]reorderlist.GridItem{
				{ID: "a", Label: "Alpha", Detail: "v1"},
				{ID: "b", Label: "Beta", Detail: "v2"},
				{ID: "c", Label: "Gamma", Detail: "v3"},
				{ID: "d", Label: "Delta", Detail: "v4"},
			}, nil)
			h := testkit.New(t, func() {
				wrap := ui.Box().Style(s.Size(s.Fill), s.Align(s.Start))
				if tc.ancestor {
					wrap.Direction(tc.gridDir)
				}
				wrap.Children(func() {
					g := reorderlist.Grid(items, reorderlist.GridOptions{
						MinWidth:  156,
						Height:    72,
						OnReorder: func(reorderlist.Move) {},
					}).Style(s.Width(360), s.Height(200))
					if !tc.ancestor {
						g.Direction(tc.gridDir)
					}
				})
			}, testkit.WithSize(760, 240), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetDirection(tc.winDir)
			h.Frame()

			slotA := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds
			baseline := h.SnapshotRGBA()

			from := slotA.Center()
			to := ui.Point{X: from.X + tc.dragDX, Y: from.Y}
			h.Press(from, 0)
			h.MoveTo(to)
			h.Frame()

			// The floating card must paint near slotA + dragDX, not mirrored across the 760-DIP window.
			expectedCard := ui.Rect{X: slotA.X + tc.dragDX, Y: slotA.Y, W: slotA.W, H: slotA.H}
			mirroredCard := ui.Rect{X: 760 - (slotA.X + tc.dragDX) - slotA.W, Y: slotA.Y, W: slotA.W, H: slotA.H}
			after := h.SnapshotRGBA()
			expectedDiff := testkit.DiffPixels(testkit.CropRGBA(baseline, expectedCard), testkit.CropRGBA(after, expectedCard))
			mirroredDiff := testkit.DiffPixels(testkit.CropRGBA(baseline, mirroredCard), testkit.CropRGBA(after, mirroredCard))
			h.Key(0, ui.KeyEscape)
			h.Release(to)
			if expectedDiff == 0 || mirroredDiff != 0 {
				t.Fatalf("floating overlay card mirrored away from pointer: slotA=%+v expectedCard=%+v(diff=%d) mirroredCard=%+v(diff=%d)",
					slotA, expectedCard, expectedDiff, mirroredCard, mirroredDiff)
			}
		})
	}
}

func TestGridDetachedTileRebuildOutsideReleaseAndNextClickDoesNotCommit(t *testing.T) {
	runCancelCase := func(t *testing.T, mode string, checkBeforeClick bool) {
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Alpha", Detail: "v1"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}, nil)
		var moves []reorderlist.Move
		var opens []string
		h := testkit.New(t, func() {
			reorderlist.Grid(items, reorderlist.GridOptions{
				MinWidth:   140,
				Height:     64,
				OnActivate: func(id string) { opens = append(opens, id) },
				OnReorder:  func(m reorderlist.Move) { moves = append(moves, m) },
			}).Style(s.Size(s.Fill))
		}, testkit.WithSize(500, 220), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()

		slotA := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds
		slotC := h.MustAccessByRole(ui.RoleListItem, "Gamma").Bounds
		from := slotA.Center()
		liftedPt := ui.Point{X: from.X + 20, Y: from.Y}
		h.Press(from, 0)
		h.MoveTo(liftedPt)
		h.Frame()

		// Updating the dragged item's Detail while lifted must keep pointer capture intact.
		next := slices.Clone(items.Peek())
		next[0].Detail = "v2"
		items.Set(next)
		h.Frame()

		outside := ui.Point{X: -10, Y: from.Y}
		switch mode {
		case "outside-move-then-release":
			h.MoveTo(outside)
			h.Release(outside)
		case "direct-outside-release":
			h.Release(outside)
		case "pointer-cancel":
			h.CancelPress()
		default:
			t.Fatalf("unknown mode %q", mode)
		}
		h.Frame()

		// Live updated Detail must render on Alpha once the drag ends, before any click.
		if !h.HasText("v2") {
			t.Fatalf("mode %s did not refresh updated Detail v2 on grid after drag ended", mode)
		}

		if checkBeforeClick {
			// Verify before any subsequent click that no floating overlay pixels
			// remain to be cleared by Escape.
			beforeEsc := h.SnapshotRGBA()
			h.Key(0, ui.KeyEscape)
			h.Frame()
			afterEsc := h.SnapshotRGBA()
			checkRect := ui.Rect{X: 0, Y: 0, W: 500, H: 220}
			if diff := testkit.DiffPixels(testkit.CropRGBA(beforeEsc, checkRect), testkit.CropRGBA(afterEsc, checkRect)); diff != 0 {
				t.Fatalf("mode %s left floating overlay pixels before first click (diff=%d)", mode, diff)
			}
			return
		}

		// Click Gamma directly with NO intervening Escape: the overlay must already
		// be gone so the very first click activates Gamma without committing.
		h.ClickRect(slotC)
		h.Frame()
		if len(moves) != 0 {
			t.Fatalf("abandoned drag committed move on subsequent click in mode %s: moves=%+v", mode, moves)
		}
		if len(opens) != 1 || opens[0] != "c" {
			t.Fatalf("first click on Gamma did not activate without Escape after %s: opens=%v", mode, opens)
		}
	}

	for _, mode := range []string{"outside-move-then-release", "direct-outside-release", "pointer-cancel"} {
		t.Run(mode, func(t *testing.T) { runCancelCase(t, mode, false) })
		t.Run("overlay-gone-before-click/"+mode, func(t *testing.T) { runCancelCase(t, mode, true) })
	}

	t.Run("same-order-detail-update-still-commits-in-window-drop", func(t *testing.T) {
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Alpha", Detail: "v1"},
			{ID: "b", Label: "Beta"},
			{ID: "c", Label: "Gamma"},
		}, nil)
		var moves []reorderlist.Move
		h := testkit.New(t, func() {
			reorderlist.Grid(items, reorderlist.GridOptions{
				MinWidth: 140,
				Height:   64,
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			}).Style(s.Size(s.Fill))
		}, testkit.WithSize(500, 220), testkit.WithReduceMotion(true))
		h.Frame()

		slotA := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds
		slotC := h.MustAccessByRole(ui.RoleListItem, "Gamma").Bounds
		h.Press(slotA.Center(), 0)
		h.MoveTo(ui.Point{X: slotA.Center().X + 20, Y: slotA.Center().Y})

		next := slices.Clone(items.Peek())
		next[0].Detail = "v2"
		items.Set(next)
		h.Frame()

		h.MoveTo(slotC.Center())
		h.Release(slotC.Center())
		h.Frame()
		if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 2}) {
			t.Fatalf("same-order Detail update broke in-window drop commit: moves=%+v", moves)
		}
		if !h.HasText("v2") {
			t.Fatal("updated Detail v2 missing after committed drop")
		}
	})
}

func TestGridSyncDisableAndHideBeforeReleaseDoesNotCommit(t *testing.T) {
	t.Run("sync-hidden-ancestor-before-release", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, nil)
		var moves []reorderlist.Move
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Hidden(hidden).Children(func() {
				reorderlist.Grid(items, reorderlist.GridOptions{
					MinWidth:  140,
					Height:    64,
					OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
				}).Style(s.Size(s.Fill))
			})
		}, testkit.WithSize(400, 180), testkit.WithReduceMotion(true))
		h.Frame()

		slotA := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds
		slotB := h.MustAccessByRole(ui.RoleListItem, "Beta").Bounds
		h.Press(slotA.Center(), 0)
		h.MoveTo(slotB.Center())

		// Hide synchronously before release (no intervening frame).
		hidden.Set(true)
		h.Release(slotB.Center())
		h.Frame()
		if len(moves) != 0 {
			t.Fatalf("synchronously hidden Grid committed on release: moves=%+v", moves)
		}
		// Unhiding later must not deliver a stale queued move.
		hidden.Set(false)
		h.Frame()
		h.Frame()
		if len(moves) != 0 {
			t.Fatalf("unhiding Grid delivered stale canceled commit: moves=%+v", moves)
		}
	})

	t.Run("sync-disabled-ancestor-before-release", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		initial := make([]reorderlist.GridItem, 24)
		for i := range initial {
			initial[i] = reorderlist.GridItem{
				ID:    fmt.Sprintf("tile-%02d", i),
				Label: fmt.Sprintf("Tile %02d", i),
			}
		}
		items := ui.NewSignalFunc(initial, nil)
		scroll := ui.NewScrollState()
		var moves []reorderlist.Move
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Disabled(disabled).Children(func() {
				reorderlist.Grid(items, reorderlist.GridOptions{
					MinWidth:  140,
					Height:    64,
					OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
				}).TrackScroll(scroll).Style(s.Width(480), s.Height(210))
			})
		}, testkit.WithSize(520, 260), testkit.WithReduceMotion(true))
		h.Frame()

		gridRect := h.MustAccessByRole(ui.RoleList, "").Bounds
		firstSlot := h.MustAccessByRole(ui.RoleListItem, "Tile 00").Bounds
		h.Press(firstSlot.Center(), 0)
		h.MoveTo(ui.Point{X: firstSlot.Center().X, Y: firstSlot.Center().Y + 20})
		scroll.ScrollTo(0, 320)
		h.Frame()
		h.Frame()

		dropPt := ui.Point{X: gridRect.X + gridRect.W*0.5, Y: gridRect.Y + gridRect.H*0.5}
		h.MoveTo(dropPt)
		disabled.Set(true)
		h.Release(dropPt)
		h.Frame()
		if len(moves) != 0 {
			t.Fatalf("synchronously disabled Grid committed on release: moves=%+v", moves)
		}
	})
}

func TestGridMidDragDirectionFlipWhileStationaryReprojectsAndMatchesDrop(t *testing.T) {
	runFlip := func(t *testing.T, holdOnSecondCol bool) {
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Alpha"},
			{ID: "b", Label: "Beta"},
		}, nil)
		var gridEl ui.Element
		var moves []reorderlist.Move
		var markerEl ui.Element
		var overlayMarker ui.Element
		var liftedPhase bool
		h := testkit.New(t, func() {
			gridEl = reorderlist.Grid(items, reorderlist.GridOptions{
				MinWidth: 140,
				Height:   64,
				Content: func(it reorderlist.GridItem) {
					ui.Row().Style(s.Size(s.Fill), s.Align(s.Center), s.Padding(4)).Children(func() {
						m := ui.Box().Style(s.Width(14), s.Height(14), s.NoShrink(true))
						if it.ID == "a" {
							if liftedPhase {
								overlayMarker = m
							} else {
								markerEl = m
							}
						}
						ui.Text(it.Label)
					})
				},
				OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
			}).Style(s.Width(340), s.Height(180))
		}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
		h.Frame()
		_ = markerEl

		slotA := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds
		slotB := h.MustAccessByRole(ui.RoleListItem, "Beta").Bounds
		if slotB.X <= slotA.X {
			t.Fatalf("expected 2-column LTR layout, got slotA=%+v slotB=%+v", slotA, slotB)
		}
		var holdPt ui.Point
		if holdOnSecondCol {
			holdPt = slotB.Center()
		} else {
			holdPt = ui.Point{X: slotA.Center().X + 12, Y: slotA.Center().Y}
		}

		liftedPhase = true
		h.Press(slotA.Center(), 0)
		h.MoveTo(holdPt)
		h.Frame()
		if !overlayMarker.Valid() {
			t.Fatal("missing floating card marker element")
		}
		cardMidBefore := holdPt.X
		if overlayMarker.Bounds().X >= cardMidBefore {
			t.Fatalf("expected LTR floating card marker on left half: marker=%+v cardMidX=%.1f", overlayMarker.Bounds(), cardMidBefore)
		}

		// Flip element direction in place while container bounds, shown rect, window size, and pointer stay fixed.
		gridEl.Direction(ui.RightToLeft)
		h.Frame()
		h.Frame()

		betaMid := h.MustAccessByRole(ui.RoleListItem, "Beta").Bounds
		markerAfter := overlayMarker.Bounds()
		if markerAfter.X+markerAfter.W/2 <= holdPt.X {
			t.Fatalf("floating card internal direction did not flip to RTL: marker=%+v holdPt=%+v", markerAfter, holdPt)
		}

		// Verify preview matches what releasing at stationary holdPt will commit.
		if holdOnSecondCol {
			// In RTL, right column (holdPt) is now slot 0 (Alpha's own slot), so Beta must sit undisplaced at left column.
			if betaMid.X != slotA.X {
				t.Fatalf("Beta did not return to resting RTL left column after stationary direction flip: betaMid=%+v slotA=%+v slotB=%+v",
					betaMid, slotA, slotB)
			}
			h.Release(holdPt)
			h.Frame()
			if len(moves) != 0 {
				t.Fatalf("stationary release after LTR->RTL flip onto slot 0 committed move: moves=%+v", moves)
			}
		} else {
			// In RTL, left column (holdPt) is now slot 1 (Beta's slot), so Beta must yield to right column (slot 0) and release must commit To=1.
			if betaMid.X != slotB.X {
				t.Fatalf("Beta did not yield to RTL slot 0 (right column) after stationary direction flip: betaMid=%+v slotA=%+v slotB=%+v",
					betaMid, slotA, slotB)
			}
			h.Release(holdPt)
			h.Frame()
			if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 1}) {
				t.Fatalf("stationary release after LTR->RTL flip onto slot 1 mismatch: moves=%+v", moves)
			}
		}
	}

	t.Run("flip-turns-target-back-to-source", func(t *testing.T) { runFlip(t, true) })
	t.Run("flip-turns-source-into-other-slot", func(t *testing.T) { runFlip(t, false) })
}

func TestGridColumnResizeRetiresOffscreenSourceCancelsOverlayWithoutResidual(t *testing.T) {
	runCase := func(t *testing.T, finishMode string, checkPixelsBeforeClick bool) {
		initial := make([]reorderlist.GridItem, 120)
		for i := range initial {
			initial[i] = reorderlist.GridItem{
				ID:     fmt.Sprintf("tile-%03d", i),
				Label:  fmt.Sprintf("Tile %03d", i),
				Detail: "v1",
			}
		}
		items := ui.NewSignalFunc(initial, nil)
		scroll := ui.NewScrollState()
		gridW := ui.NewSignal[float32](180)
		var moves []reorderlist.Move
		var opens []string
		var tile91CellEl ui.Element
		var floatCardEl ui.Element
		var lifting bool

		h := testkit.New(t, func() {
			ui.Box().Style(s.Size(s.Fill), s.Align(s.Start)).Children(func() {
				reorderlist.Grid(items, reorderlist.GridOptions{
					MinWidth: 140,
					Height:   64,
					Content: func(it reorderlist.GridItem) {
						row := ui.Row().Style(s.Size(s.Fill), s.Align(s.Center), s.Padding(4))
						if it.ID == "tile-091" {
							if !lifting {
								tile91CellEl = row
							} else {
								floatCardEl = row
							}
						}
						row.Children(func() {
							ui.Text(it.Label)
							if it.Detail != "" {
								ui.Text(it.Detail)
							}
						})
					},
					OnActivate: func(id string) { opens = append(opens, id) },
					OnReorder:  func(m reorderlist.Move) { moves = append(moves, m) },
				}).TrackScroll(scroll).Style(s.Dynamic(func() s.Attr {
					return s.Of(s.Width(gridW.Get()), s.Height(220))
				}))
			})
		}, testkit.WithSize(540, 280), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()

		// Scroll down to row 91 in 1-column layout so Tile 091 mounts near viewport center.
		scroll.ScrollTo(0, 91*70)
		h.Frame()
		h.Frame()

		tile91 := h.MustAccessByRole(ui.RoleListItem, "Tile 091").Bounds
		if !tile91CellEl.Valid() {
			t.Fatal("failed to capture mounted Tile 091 cell element")
		}
		from := tile91.Center()
		midPt := ui.Point{X: from.X, Y: from.Y + 12}

		lifting = true
		h.Press(from, 0)
		h.MoveTo(midPt)
		h.Frame()
		if !floatCardEl.Valid() {
			t.Fatal("floating overlay card content element did not mount while lifted")
		}

		// Update Tile 091 detail while lifted to also ensure press freeze releases cleanly on retire.
		next := slices.Clone(items.Peek())
		next[91].Detail = "v2"
		items.Set(next)
		h.Frame()
		if !floatCardEl.Valid() {
			t.Fatal("floating overlay card content element was not valid after detail update")
		}

		// Scroll back to top while holding pointer stationary at midPt.
		// SDK retains the pressed row while column count is unchanged.
		scroll.ScrollTo(0, 0)
		h.Frame()
		h.Frame()
		if !tile91CellEl.Valid() {
			t.Fatal("expected SDK to keep pressed row mounted across plain single-column scroll")
		}

		// Expand from 1 column (180 DIP) to 3 columns (480 DIP): old row key 91 no longer
		// exists among 3-column row keys (0, 3, 6, ...) and row 30 is off-screen, so GridView
		// retires the capturing source cell and clears engine press capture.
		gridW.Set(480)
		h.Frame()
		h.Frame()
		if tile91CellEl.Valid() {
			t.Fatal("column-count change did not retire off-screen source cell Tile 091")
		}

		switch finishMode {
		case "direct-outside-release":
			h.Release(ui.Point{X: -10, Y: midPt.Y})
			h.Frame()
		case "pointer-cancel":
			h.CancelPress()
			h.Frame()
		case "no-pointer-event":
			// Overlay must already be gone solely from source retirement.
		default:
			t.Fatalf("unknown finishMode %q", finishMode)
		}

		// Before any click or Escape, the floating overlay card must already be unmounted.
		if floatCardEl.Valid() {
			t.Fatalf("floating overlay card remained mounted before first click in %s", finishMode)
		}

		if checkPixelsBeforeClick {
			beforeEsc := h.SnapshotRGBA()
			h.Key(0, ui.KeyEscape)
			h.Frame()
			afterEsc := h.SnapshotRGBA()
			checkRect := ui.Rect{X: 0, Y: 0, W: 540, H: 280}
			if diff := testkit.DiffPixels(testkit.CropRGBA(beforeEsc, checkRect), testkit.CropRGBA(afterEsc, checkRect)); diff != 0 {
				t.Fatalf("lingering overlay pixels changed on Escape before first click in %s (diff=%d)", finishMode, diff)
			}
			return
		}

		// Without sending Escape, verify the very first click on Tile 000 activates immediately.
		tile0 := h.MustAccessByRole(ui.RoleListItem, "Tile 000").Bounds
		h.ClickRect(tile0)
		h.Frame()
		if len(moves) != 0 {
			t.Fatalf("retired source drag committed move in %s: moves=%+v", finishMode, moves)
		}
		if len(opens) != 1 || opens[0] != "tile-000" {
			t.Fatalf("first click on Tile 000 was blocked by stale overlay in %s: opens=%v", finishMode, opens)
		}

		// Scroll back to Tile 091 (row 30 in 3-column layout) to verify press freeze released
		// and the updated Detail "v2" is rendered.
		lifting = false
		scroll.ScrollTo(0, 30*70)
		h.Frame()
		h.Frame()
		if !h.HasText("v2") {
			t.Fatalf("Tile 091 did not show unfrozen Detail v2 after source retirement in %s", finishMode)
		}
	}

	t.Run("retire-then-direct-outside-release", func(t *testing.T) { runCase(t, "direct-outside-release", false) })
	t.Run("retire-then-pointer-cancel", func(t *testing.T) { runCase(t, "pointer-cancel", false) })
	t.Run("retire-alone-unmounts-overlay", func(t *testing.T) { runCase(t, "no-pointer-event", false) })
	t.Run("retire-alone-overlay-pixels-gone-before-click", func(t *testing.T) { runCase(t, "no-pointer-event", true) })
}

func TestGridResizeWhileLiftedReprojectsPreview(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.GridItem{
		{ID: "a", Label: "Alpha"},
		{ID: "b", Label: "Beta"},
		{ID: "c", Label: "Gamma"},
		{ID: "d", Label: "Delta"},
		{ID: "e", Label: "Epsilon"},
		{ID: "f", Label: "Zeta"},
	}, nil)
	gridW := ui.NewSignal[float32](480)
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		ui.Box().Style(s.Size(s.Fill), s.Align(s.Start)).Children(func() {
			reorderlist.Grid(items, reorderlist.GridOptions{
				MinWidth:  140,
				Height:    64,
				OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
			}).Style(s.Dynamic(func() s.Attr { return s.Of(s.Width(gridW.Get()), s.Height(260)) }))
		})
	}, testkit.WithSize(520, 300), testkit.WithReduceMotion(true))
	h.Frame()

	// Start in 3-column layout: drag Alpha over Beta (slot 1) so Beta shifts to slot 0, Gamma stays at col 2.
	slotA := h.MustAccessByRole(ui.RoleListItem, "Alpha").Bounds
	slotB := h.MustAccessByRole(ui.RoleListItem, "Beta").Bounds
	slotC := h.MustAccessByRole(ui.RoleListItem, "Gamma").Bounds
	holdPt := slotC.Center()
	h.Press(slotA.Center(), 0)
	h.MoveTo(holdPt)
	h.Frame()
	if slotB.X <= slotA.X {
		t.Fatalf("unexpected 3-column initial layout: slotA=%+v slotB=%+v slotC=%+v", slotA, slotB, slotC)
	}

	// Shrink container width from 480 (3 cols) to 320 (2 cols) while pointer stays stationary at holdPt
	// (now outside the 320-DIP grid width!). Without resize reprojection, Gamma stays displaced and
	// landing well remains visible until the next pointer move.
	gridW.Set(320)
	h.Frame()
	h.Frame()

	// After shrinking to 320, holdPt is outside the 2-column grid, so Gamma (now row 1 col 0) must sit
	// at its resting X (no stale 3-column horizontal displacement).
	gammaBounds := h.MustAccessByRole(ui.RoleListItem, "Gamma").Bounds
	deltaBounds := h.MustAccessByRole(ui.RoleListItem, "Delta").Bounds
	h.Key(0, ui.KeyEscape)
	h.Release(holdPt)
	h.Frame()
	gammaRest := h.MustAccessByRole(ui.RoleListItem, "Gamma").Bounds
	if gammaBounds.X != gammaRest.X || gammaBounds.Y != gammaRest.Y {
		t.Fatalf("Grid did not reproject preview on container resize while pointer stayed stationary: mid=%+v rest=%+v delta=%+v",
			gammaBounds, gammaRest, deltaBounds)
	}
}
