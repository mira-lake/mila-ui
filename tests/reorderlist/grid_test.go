package reorderlist_test

import (
	"fmt"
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
