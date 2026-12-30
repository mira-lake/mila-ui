package reorderlist_test

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSurfaceVariantsAndCompactIconInAllAppearances(t *testing.T) {
	surfaces := []struct {
		name string
		sf   reorderlist.Surface
	}{
		{"cards", reorderlist.SurfaceCards},
		{"inset", reorderlist.SurfaceInset},
		{"flush", reorderlist.SurfaceFlush},
	}
	appearances := []theme.AppearanceOptions{
		{Mode: theme.AppearanceLight},
		{Mode: theme.AppearanceDark},
		{Mode: theme.AppearanceBlack},
		{Mode: theme.AppearanceBlack, HighContrast: true},
	}

	for _, surf := range surfaces {
		for _, app := range appearances {
			t.Run(fmt.Sprintf("%s/%s/contrast=%t", surf.name, app.Mode, app.HighContrast), func(t *testing.T) {
				tok := theme.Resolve(app.Mode, app.HighContrast)
				mark := tok.Selection.Mark.SRGB()
				wantMark := color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: 255}
				var state reorderlist.State
				entries := ui.NewSignalFunc([]modelEntry{
					{id: "a", title: "Alpha"},
					{id: "b", title: "Beta"},
					{id: "c", title: "Gamma"},
				}, nil)
				tt := testkit.New(t, func() {
					itemsFn := func() []reorderlist.Item {
						cur := entries.Get()
						items := make([]reorderlist.Item, len(cur))
						for i, e := range cur {
							items[i] = reorderlist.Item{
								ID:    e.id,
								Title: e.title,
								Icon:  icons.Sparkles(),
							}
						}
						return items
					}
					reorderlist.List(&state, itemsFn, reorderlist.Options{
						Surface:    surf.sf,
						Compact:    true,
						SelectedID: prop.Str("a"),
						OnReorder: func(m reorderlist.Move) {
							entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
						},
					})
				}, testkit.WithSize(420, 320), testkit.WithAppearanceOptions(app))
				tt.SetLocale("en")
				tt.Frame()

				gx0, gy0, _ := gripCenter(t, tt, "Alpha", 1, 3)
				img := tt.Image()
				marked := false
				for x := 0; x < int(gx0)-10; x++ {
					marked = marked || img.RGBAAt(x, int(gy0)) == wantMark
				}
				if !marked {
					t.Fatalf("selected row is missing its leading token mark %v", wantMark)
				}
				_, gy2, _ := gripCenter(t, tt, "Gamma", 3, 3)
				if app.Mode == theme.AppearanceBlack {
					sel := tok.Selection.Surface.SRGB()
					wantSel := color.RGBA{R: sel.R, G: sel.G, B: sel.B, A: 255}
					if px := img.RGBAAt(300, int(gy0)); px != wantSel {
						t.Fatalf("OLED selected row interior = %v, want %v", px, wantSel)
					}
					if px := img.RGBAAt(300, int(gy2)); px != (color.RGBA{A: 255}) {
						t.Fatalf("OLED unselected row interior = %v, want opaque black", px)
					}
				}
				tt.Press(ui.Point{X: gx0, Y: gy0}, 0)
				tt.MoveTo(ui.Point{X: gx0, Y: gy2 + 8})
				if !state.Dragging() || state.TargetIndex() != 2 {
					t.Fatalf("expected active drag on %s: dragging=%v target=%d", surf.name, state.Dragging(), state.TargetIndex())
				}
				tt.Release(ui.Point{X: gx0, Y: gy2 + 8})
				tt.Advance(600 * time.Millisecond)

				if !slices.Equal(entryIDs(entries.Peek()), []string{"b", "c", "a"}) {
					t.Fatalf("surface %s reorder failed: got %v", surf.name, entryIDs(entries.Peek()))
				}
				if tt.FrameRequested() || tt.Animating() {
					t.Fatalf("surface %s left pending frames after settle", surf.name)
				}
			})
		}
	}
}

func TestHandleRowDragSelectionAndActionIsolation(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "first", title: "First Setting", detail: "Drag anywhere on row"},
		{id: "second", title: "Second Setting", detail: "Select by clicking body"},
		{id: "third", title: "Third Setting", detail: "Keep actions independent"},
	}, nil)
	selected := ui.NewSignal("")
	actionClicks := 0
	var moves []reorderlist.Move

	tt := testkit.New(t, func() {
		itemsFn := func() []reorderlist.Item {
			cur := entries.Get()
			items := make([]reorderlist.Item, len(cur))
			for i, e := range cur {
				id := e.id
				items[i] = reorderlist.Item{
					ID:     id,
					Title:  e.title,
					Detail: e.detail,
					Actions: func() {
						button.IconButton("Run "+id, icons.Zap(), button.Style{
							Variant: button.Quiet,
							Size:    button.Small,
						}).OnClick(func() {
							actionClicks++
						})
					},
				}
			}
			return items
		}
		reorderlist.List(&state, itemsFn, reorderlist.Options{
			Surface:    reorderlist.SurfaceInset,
			DragHandle: reorderlist.HandleRow,
			SelectedID: selected.Get,
			OnSelect:   func(id string) { selected.Set(id) },
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(520, 360))
	tt.SetLocale("en")
	tt.Frame()

	// 1. Sub-threshold click on row title selects without reordering.
	title2, ok := tt.Find("Second Setting")
	if !ok {
		t.Fatal("missing Second Setting")
	}
	tt.Press(ui.Point{X: title2.X + 20, Y: title2.Y + title2.H/2}, 0)
	tt.Release(ui.Point{X: title2.X + 20, Y: title2.Y + title2.H/2})
	tt.Frame()
	if selected.Peek() != "second" || len(moves) != 0 {
		t.Fatalf("row tap did not select cleanly: selected=%q moves=%v", selected.Peek(), moves)
	}

	// 2. Clicking action button neither selects nor reorders.
	if err := tt.Click("Run third"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if actionClicks != 1 || selected.Peek() != "second" || len(moves) != 0 {
		t.Fatalf("action click leaked into selection or reorder: clicks=%d selected=%q moves=%v", actionClicks, selected.Peek(), moves)
	}

	// 3. Dragging from row body title (away from grip) reorders without changing selection.
	title1, ok := tt.Find("First Setting")
	if !ok {
		t.Fatal("missing First Setting")
	}
	title3, ok := tt.Find("Third Setting")
	if !ok {
		t.Fatal("missing Third Setting")
	}
	tt.Press(ui.Point{X: title1.X + 30, Y: title1.Y + title1.H/2}, 0)
	tt.MoveTo(ui.Point{X: title1.X + 30, Y: title3.Y + title3.H/2 + 10})
	if !state.Dragging() || state.ActiveID() != "first" {
		t.Fatalf("HandleRow body drag did not lift row: dragging=%v active=%q", state.Dragging(), state.ActiveID())
	}
	tt.Release(ui.Point{X: title1.X + 30, Y: title3.Y + title3.H/2 + 10})
	tt.Advance(600 * time.Millisecond)

	if len(moves) != 1 || !slices.Equal(entryIDs(entries.Peek()), []string{"second", "third", "first"}) {
		t.Fatalf("HandleRow body drag did not reorder: moves=%v order=%v", moves, entryIDs(entries.Peek()))
	}
	if selected.Peek() != "second" {
		t.Fatalf("completed HandleRow drag unexpectedly changed selection to %q", selected.Peek())
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("HandleRow drag left pending frames after settle")
	}
}

func TestCanMovePreValidationBlocksDropAndKeyboardSkipsDisallowedSlots(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "pinned", title: "Slot Zero"},
		{id: "a", title: "Item Alpha"},
		{id: "b", title: "Item Beta"},
		{id: "c", title: "Item Gamma"},
	}, nil)
	var moves []reorderlist.Move

	tt := testkit.New(t, func() {
		itemsFn := func() []reorderlist.Item {
			cur := entries.Get()
			items := make([]reorderlist.Item, len(cur))
			for i, e := range cur {
				items[i] = reorderlist.Item{ID: e.id, Title: e.title}
			}
			return items
		}
		reorderlist.List(&state, itemsFn, reorderlist.Options{
			CanMove: func(m reorderlist.Move) bool {
				return m.From != 0 && m.To != 0
			},
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(460, 360))
	tt.SetLocale("en")
	tt.Frame()

	// 1. Pointer drag onto disallowed slot 0 flags TargetDisallowed and commits no move.
	gx2, gy2, _ := gripCenter(t, tt, "Item Beta", 3, 4)
	_, gy0, _ := gripCenter(t, tt, "Slot Zero", 1, 4)
	tt.Press(ui.Point{X: gx2, Y: gy2}, 0)
	tt.MoveTo(ui.Point{X: gx2, Y: gy0})
	if !state.Dragging() || !state.TargetDisallowed() || state.TargetIndex() != 2 {
		t.Fatalf("expected disallowed drag target over slot 0: dragging=%v disallowed=%v target=%d", state.Dragging(), state.TargetDisallowed(), state.TargetIndex())
	}
	tt.Release(ui.Point{X: gx2, Y: gy0})
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 0 {
		t.Fatalf("disallowed drop emitted OnReorder: %+v", moves)
	}

	// 2. Keyboard Home from slot 3 skips disallowed slot 0 and lands on slot 1.
	state.FocusHandle("c")
	tt.Frame()
	tt.Key(0, ui.KeyHome)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "c", From: 3, To: 1}) {
		t.Fatalf("keyboard Home did not skip disallowed slot 0: moves=%+v order=%v", moves, entryIDs(entries.Peek()))
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("CanMove keyboard move left pending frames")
	}
}

func TestGroupsKeyboardSkipsRejectIncomingAndCustomCanMove(t *testing.T) {
	var state reorderlist.State
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{ID: "top", Title: "Locked Top", RejectIncoming: true, Items: []reorderlist.Item{{ID: "t1", Title: "Top One"}}},
		{ID: "mid-ok", Title: "Active", Items: []reorderlist.Item{{ID: "a1", Title: "Active One"}}},
		{ID: "mid-block", Title: "Blocked Mid", RejectIncoming: true, Items: []reorderlist.Item{{ID: "m1", Title: "Mid One"}}},
		{ID: "bot-ok", Title: "Queue", Items: []reorderlist.Item{{ID: "q1", Title: "Queue One"}}},
		{ID: "bot-block", Title: "Locked End", RejectIncoming: true, Items: []reorderlist.Item{{ID: "e1", Title: "End One"}}},
	}, nil)
	var moves []reorderlist.GroupMove

	tt := testkit.New(t, func() {
		reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			OnMove: func(m reorderlist.GroupMove) {
				moves = append(moves, m)
				groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
			},
		})
	}, testkit.WithSize(420, 620))
	tt.SetLocale("en")
	tt.Frame()

	// 1. ArrowUp from Queue (bot-ok) skips Blocked Mid (RejectIncoming) and lands in Active (mid-ok).
	state.FocusHandle("q1")
	tt.Frame()
	tt.Key(0, ui.KeyUp)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 1 || moves[0].ToGroup != "mid-ok" {
		t.Fatalf("ArrowUp was trapped by RejectIncoming middle group: moves=%+v", moves)
	}

	// 2. End skips Locked End (RejectIncoming) and lands in Queue (bot-ok).
	tt.Key(0, ui.KeyEnd)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 2 || moves[1].ToGroup != "bot-ok" {
		t.Fatalf("End failed to skip trailing RejectIncoming group: moves=%+v", moves)
	}

	// 3. Home skips Locked Top (RejectIncoming) and lands at start of Active (mid-ok).
	tt.Key(0, ui.KeyHome)
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 3 || moves[2].ToGroup != "mid-ok" || moves[2].To != 0 {
		t.Fatalf("Home failed to skip leading RejectIncoming group: moves=%+v", moves)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("grouped keyboard skip left pending frames")
	}

	// 4. Custom GroupOptions.CanMove blocks cross-group transfer into "b" and makes
	//    items with zero legal destinations expose an inert grip.
	var canState reorderlist.State
	canGroups := ui.NewSignalFunc([]reorderlist.Group{
		{ID: "a", Title: "Alpha", Items: []reorderlist.Item{{ID: "solo", Title: "Solo"}, {ID: "free", Title: "Free"}}},
		{ID: "b", Title: "Beta", Items: []reorderlist.Item{{ID: "b1", Title: "Beta One"}}},
	}, nil)
	canMoves := 0
	ttCan := testkit.New(t, func() {
		reorderlist.Groups(&canState, canGroups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			CanMove: func(m reorderlist.GroupMove) bool {
				if m.ID == "solo" {
					return false
				}
				return m.ToGroup != "b"
			},
			OnMove: func(m reorderlist.GroupMove) {
				canMoves++
				canGroups.Set(reorderlist.ApplyGroupMove(canGroups.Peek(), m))
			},
		})
	}, testkit.WithSize(420, 420))
	ttCan.SetLocale("en")
	ttCan.Frame()
	if g, ok := ttCan.AccessByRole(ui.RoleButton, "Solo, item 1 of 3"); !ok || !g.Disabled {
		t.Fatalf("item blocked by GroupOptions.CanMove for all destinations should expose inert grip: %+v", g)
	}
	canState.FocusHandle("free")
	ttCan.Frame()
	ttCan.Key(0, ui.KeyDown) // blocked from entering "b" by CanMove
	ttCan.Advance(500 * time.Millisecond)
	if canMoves != 0 {
		t.Fatalf("GroupOptions.CanMove allowed forbidden keyboard cross-group move: %d", canMoves)
	}
}

func TestGroupsCollapseEmptyPlaceholderShowNumbersHeaderActionsAndMoveToGroup(t *testing.T) {
	var state reorderlist.State
	headerActionClicks := 0
	var moves []reorderlist.GroupMove
	addAction := func() {
		button.Button("Add", button.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small},
		}).OnClick(func() { headerActionClicks++ })
	}
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{ID: "active", Title: "Active", HeaderActions: addAction, Items: []reorderlist.Item{{ID: "a1", Title: "First"}, {ID: "a2", Title: "Second"}}},
		{ID: "archived", Title: "Archived", Collapsed: true, Items: []reorderlist.Item{{ID: "x1", Title: "Hidden One"}}},
		{ID: "inbox", Title: "Inbox", EmptyMessage: "Drop items here"},
	}, nil)

	tt := testkit.New(t, func() {
		reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
			List:        reorderlist.Options{Compact: true},
			ShowNumbers: true,
			OnToggleCollapse: func(groupID string, collapsed bool) {
				next := slices.Clone(groups.Peek())
				for i := range next {
					if next[i].ID == groupID {
						next[i].Collapsed = collapsed
					}
				}
				groups.Set(next)
			},
			OnMove: func(m reorderlist.GroupMove) {
				moves = append(moves, m)
				groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
			},
		})
	}, testkit.WithSize(440, 520))
	tt.SetLocale("en")
	tt.Frame()

	// Collapsed group hides its items, empty group shows EmptyMessage, ShowNumbers shows 01/02.
	if tt.HasText("Hidden One") {
		t.Fatal("collapsed group rendered its hidden item")
	}
	if !tt.HasText("Drop items here") {
		t.Fatal("empty group did not render EmptyMessage placeholder")
	}
	if !tt.HasText("01") || !tt.HasText("02") {
		t.Fatalf("ShowNumbers did not render per-group ordinals: %v", tt.Texts())
	}

	// HeaderActions button works independently.
	if err := tt.Click("Add"); err != nil {
		t.Fatal(err)
	}
	if headerActionClicks != 1 || len(moves) != 0 {
		t.Fatalf("HeaderActions failed: clicks=%d moves=%v", headerActionClicks, moves)
	}

	// Dragging an item onto the collapsed group header drops it into that group.
	gx, gy, _ := gripCenter(t, tt, "Second", 2, 2)
	archHdr, ok := tt.AccessByRole(ui.RoleHeading, "Archived · 1")
	if !ok {
		t.Fatal("missing collapsed group heading")
	}
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: archHdr.Bounds.Y + 10})
	tt.Release(ui.Point{X: gx, Y: archHdr.Bounds.Y + 10})
	tt.Advance(600 * time.Millisecond)
	if len(moves) != 1 || moves[0].ToGroup != "archived" || len(groups.Peek()[1].Items) != 2 {
		t.Fatalf("drop onto collapsed group header failed: moves=%+v archived=%d", moves, len(groups.Peek()[1].Items))
	}

	// Clicking collapse toggle expands Archived and reveals both items.
	if err := tt.Click("Expand group Archived"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if groups.Peek()[1].Collapsed || !tt.HasText("Hidden One") || !tt.HasText("Second") {
		t.Fatalf("expanding collapsed group failed: collapsed=%v texts=%v", groups.Peek()[1].Collapsed, tt.Texts())
	}

	// Verify MoveToGroup helper (append with -1, insert at 0, immutable input).
	cur := groups.Peek()
	beforeLen := len(cur[2].Items)
	moved := reorderlist.MoveToGroup(cur, "a1", "inbox", -1)
	if len(cur[2].Items) != beforeLen || len(moved[2].Items) != 1 || moved[2].Items[0].ID != "a1" {
		t.Fatalf("MoveToGroup append failed: before=%d moved=%+v", beforeLen, moved[2].Items)
	}
}

func TestAutoScrollVerticalOvershootAndExternalScrollState(t *testing.T) {
	// 1. Bounded viewport continues auto-scrolling when pointer overshoots slightly past bottom edge,
	//    and stops when pointer moves far outside (> 96 DIP).
	var state reorderlist.State
	many := make([]reorderlist.Item, 20)
	for i := range many {
		many[i] = reorderlist.Item{ID: fmt.Sprintf("r-%d", i), Title: fmt.Sprintf("Row %02d", i)}
	}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(10)).Children(func() {
			reorderlist.List(&state, many, reorderlist.Options{
				Height:    200,
				OnReorder: func(reorderlist.Move) {},
			})
		})
	}, testkit.WithSize(420, 400), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	sx0, sy0, _ := gripCenter(t, tt, "Row 00", 1, 20)
	_, beforeY, _ := gripCenter(t, tt, "Row 18", 19, 20)
	tt.Press(ui.Point{X: sx0, Y: sy0}, 0)
	// Overshoot 30 DIP below the 10..210 viewport (y = 240): continues auto-scrolling.
	tt.MoveTo(ui.Point{X: sx0, Y: 240})
	tt.Advance(400 * time.Millisecond)
	_, afterOvershootY, _ := gripCenter(t, tt, "Row 18", 19, 20)
	if beforeY-afterOvershootY < 100 {
		t.Fatalf("vertical overshoot past viewport edge failed to auto-scroll: delta=%v", beforeY-afterOvershootY)
	}
	// Move far outside (> 96 DIP below viewport, y = 340): auto-scroll must stop.
	tt.MoveTo(ui.Point{X: sx0, Y: 340})
	tt.Advance(50 * time.Millisecond)
	_, pausedY, _ := gripCenter(t, tt, "Row 18", 19, 20)
	tt.Advance(300 * time.Millisecond)
	_, stillY, _ := gripCenter(t, tt, "Row 18", 19, 20)
	if abs := stillY - pausedY; abs < -.5 || abs > .5 {
		t.Fatalf("auto-scroll continued far outside viewport: %v -> %v", pausedY, stillY)
	}
	tt.Release(ui.Point{X: sx0, Y: 340})
	tt.Frame()

	// 2. Unbounded list with external Options.Scroll auto-scrolls parent scroll container.
	outerScroll := ui.NewScrollState()
	var extState reorderlist.State
	var moves []reorderlist.Move
	ttExt := testkit.New(t, func() {
		ui.ScrollView().Scrollbars(false).Style(s.Width(s.Fill), s.Height(200)).TrackScroll(outerScroll).Children(func() {
			reorderlist.List(&extState, many, reorderlist.Options{
				Scroll:    outerScroll,
				OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
			})
		})
	}, testkit.WithSize(420, 260), testkit.WithReduceMotion(true))
	ttExt.SetLocale("en")
	ttExt.Frame()

	ex0, ey0, _ := gripCenter(t, ttExt, "Row 00", 1, 20)
	ttExt.Press(ui.Point{X: ex0, Y: ey0}, 0)
	ttExt.MoveTo(ui.Point{X: ex0, Y: 195})
	ttExt.Advance(400 * time.Millisecond)
	if outerScroll.Y() < 80 {
		t.Fatalf("external Options.Scroll did not auto-scroll during drag: scroll.Y=%v", outerScroll.Y())
	}
	preview := extState.TargetIndex()
	ttExt.Release(ui.Point{X: ex0, Y: 195})
	if len(moves) != 1 || moves[0].To != preview {
		t.Fatalf("auto-scroll preview=%d moves=%+v", preview, moves)
	}
	ttExt.Frame()
	if ttExt.FrameRequested() || ttExt.Animating() || ttExt.Timers() != 0 {
		t.Fatal("external scroll drag left pending frames or timers")
	}
}

func TestHostDrivenPermutationFLIPAndCustomBody(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "a", title: "Alpha"},
		{id: "b", title: "Beta"},
		{id: "c", title: "Gamma"},
	}, nil)

	tt := testkit.New(t, func() {
		itemsFn := func() []reorderlist.Item {
			cur := entries.Get()
			items := make([]reorderlist.Item, len(cur))
			for i, e := range cur {
				title := e.title
				items[i] = reorderlist.Item{
					ID:    e.id,
					Title: title,
					Body: func() {
						ui.Text("Custom: " + title)
					},
				}
			}
			return items
		}
		reorderlist.List(&state, itemsFn, reorderlist.Options{
			OnReorder: func(m reorderlist.Move) {
				entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(420, 320))
	tt.SetLocale("en")
	tt.Frame()

	if !tt.HasText("Custom: Alpha") {
		t.Fatal("custom Item.Body did not render")
	}
	_, _, alphaBefore := gripCenter(t, tt, "Alpha", 1, 3)

	// Host reverses order programmatically without user drag: FLIP starts smoothly and settles cleanly.
	rev := slices.Clone(entries.Peek())
	slices.Reverse(rev)
	entries.Set(rev)
	tt.Frame()
	_, _, alphaImmediate := gripCenter(t, tt, "Alpha", 3, 3)
	// On the first frame after programmatic reversal, FLIP holds Alpha near its old Y before gliding down.
	if alphaImmediate.Y-alphaBefore.Y > 10 {
		t.Fatalf("host-driven reorder snapped immediately instead of FLIPing: before=%v immediate=%v", alphaBefore.Y, alphaImmediate.Y)
	}
	// Steady animation frames during FLIP must incur Made == 0, Measured == 0.
	tt.AssertBudget("host-flip-pure-paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Frame()
		tt.Frame()
	})
	tt.Advance(700 * time.Millisecond)
	_, _, alphaSettled := gripCenter(t, tt, "Alpha", 3, 3)
	if alphaSettled.Y <= alphaBefore.Y+80 {
		t.Fatalf("FLIP did not settle Alpha into slot 3: before=%v settled=%v", alphaBefore.Y, alphaSettled.Y)
	}
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("host-driven FLIP left pending frames after settle")
	}
}

func TestHandleRowWidthSwitchDoesNotPrematurelyCommitAndDisableDoesNotResurrect(t *testing.T) {
	// Shrinking container across the 440 DIP narrow breakpoint mid-body-drag must NOT commit while held.
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "a", title: "Alpha"},
		{id: "b", title: "Beta"},
		{id: "c", title: "Gamma"},
	}, nil)
	boxW := ui.NewSignal[float32](520)
	moves := 0
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Dynamic(func() s.Attr { return s.Width(boxW.Get()) })).Children(func() {
			itemsFn := func() []reorderlist.Item {
				cur := entries.Get()
				items := make([]reorderlist.Item, len(cur))
				for i, e := range cur {
					items[i] = reorderlist.Item{
						ID:       e.id,
						Title:    e.title,
						Disabled: e.disabled,
						Actions: func() {
							ui.Text("Tag")
						},
					}
				}
				return items
			}
			reorderlist.List(&state, itemsFn, reorderlist.Options{
				DragHandle: reorderlist.HandleRow,
				OnReorder: func(m reorderlist.Move) {
					moves++
					entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
				},
			})
		})
	}, testkit.WithSize(560, 420))
	tt.SetLocale("en")
	tt.Frame()

	tA, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	tC, ok := tt.Find("Gamma")
	if !ok {
		t.Fatal("missing Gamma")
	}
	tt.Press(ui.Point{X: tA.X + 20, Y: tA.Y + tA.H/2}, 0)
	tt.MoveTo(ui.Point{X: tA.X + 20, Y: tC.Y + tC.H/2 + 6})
	if !state.Dragging() {
		t.Fatal("expected active HandleRow drag before width switch")
	}
	// Shrink across narrow breakpoint while pointer is still held.
	boxW.Set(370)
	tt.Frame()
	tt.Frame()
	if moves != 0 {
		t.Fatalf("width breakpoint switch mid-drag prematurely committed move: moves=%d order=%v", moves, entryIDs(entries.Peek()))
	}
	tt.Release(ui.Point{X: tA.X + 20, Y: tC.Y + tC.H/2 + 6})
	tt.Advance(500 * time.Millisecond)
	if moves != 0 {
		t.Fatalf("lost source node after width switch committed on release: moves=%d", moves)
	}

	// Disabling and re-enabling the active item mid-press must NOT resurrect the canceled gesture.
	boxW.Set(520)
	tt.Frame()
	tt.Frame()
	gxA, gyA, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, gyC, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
	tt.MoveTo(ui.Point{X: gxA, Y: gyC})
	next := slices.Clone(entries.Peek())
	next[0].disabled = true
	entries.Set(next)
	tt.Frame()
	if state.Dragging() {
		t.Fatal("disabling active item did not cancel drag")
	}
	// Re-enable before releasing pointer: same press must stay canceled.
	next2 := slices.Clone(entries.Peek())
	next2[0].disabled = false
	entries.Set(next2)
	tt.Frame()
	tt.MoveTo(ui.Point{X: gxA, Y: gyC + 10})
	if state.Dragging() {
		t.Fatal("re-enabling disabled item mid-press resurrected canceled gesture")
	}
	tt.Release(ui.Point{X: gxA, Y: gyC + 10})
	tt.Advance(500 * time.Millisecond)
	if moves != 0 {
		t.Fatalf("resurrected gesture emitted move: %d", moves)
	}
}

func TestGroupsUpwardDragOntoCollapsedOrFirstHeaderAndHiddenMutationCancel(t *testing.T) {
	// Dragging UP from Open onto collapsed RejectIncoming middle header marks
	// TargetDisallowed and must NOT drop into Previous.
	var state reorderlist.State
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{ID: "prev", Title: "Previous", Items: []reorderlist.Item{{ID: "p1", Title: "Prev One"}}},
		{ID: "restricted", Title: "Restricted", Collapsed: true, RejectIncoming: true, Items: []reorderlist.Item{{ID: "r1", Title: "Hidden R1"}, {ID: "r2", Title: "Hidden R2"}}},
		{ID: "open", Title: "Open", Items: []reorderlist.Item{{ID: "o1", Title: "Open One"}}},
	}, nil)
	var moves []reorderlist.GroupMove
	tt := testkit.New(t, func() {
		reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			OnMove: func(m reorderlist.GroupMove) {
				moves = append(moves, m)
				groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
			},
		})
	}, testkit.WithSize(420, 460))
	tt.SetLocale("en")
	tt.Frame()

	gx, gy, _ := gripCenter(t, tt, "Open One", 2, 2)
	restrHdr, ok := tt.AccessByRole(ui.RoleHeading, "Restricted · 2")
	if !ok {
		t.Fatal("missing Restricted header")
	}
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: restrHdr.Bounds.Y + restrHdr.Bounds.H/2})
	if !state.Dragging() || !state.TargetDisallowed() {
		t.Fatalf("dragging upward onto collapsed RejectIncoming header should flag disallowed: dragging=%v disallowed=%v target=%d", state.Dragging(), state.TargetDisallowed(), state.TargetIndex())
	}
	tt.Release(ui.Point{X: gx, Y: restrHdr.Bounds.Y + restrHdr.Bounds.H/2})
	tt.Advance(500 * time.Millisecond)
	if len(moves) != 0 || len(groups.Peek()[0].Items) != 1 {
		t.Fatalf("upward drop onto collapsed RejectIncoming header leaked into Previous: moves=%+v prev=%+v", moves, groups.Peek()[0].Items)
	}

	// Dragging UP onto collapsed ACCEPTING FIRST group header drops into Group 0.
	var firstState reorderlist.State
	firstGroups := ui.NewSignalFunc([]reorderlist.Group{
		{ID: "first", Title: "First", Collapsed: true, Items: []reorderlist.Item{{ID: "f1", Title: "First Hidden"}, {ID: "f2", Title: "Second Hidden"}}},
		{ID: "open", Title: "Open", Items: []reorderlist.Item{{ID: "o1", Title: "Open Item"}}},
	}, nil)
	var firstMoves []reorderlist.GroupMove
	ttFirst := testkit.New(t, func() {
		reorderlist.Groups(&firstState, firstGroups, reorderlist.GroupOptions{
			List: reorderlist.Options{Compact: true},
			OnMove: func(m reorderlist.GroupMove) {
				firstMoves = append(firstMoves, m)
				firstGroups.Set(reorderlist.ApplyGroupMove(firstGroups.Peek(), m))
			},
		})
	}, testkit.WithSize(420, 360))
	ttFirst.SetLocale("en")
	ttFirst.Frame()

	fx, fy, _ := gripCenter(t, ttFirst, "Open Item", 1, 1)
	firstHdr, ok := ttFirst.AccessByRole(ui.RoleHeading, "First · 2")
	if !ok {
		t.Fatal("missing First header")
	}
	// Mutating hidden items inside collapsed First mid-drag cancels the gesture.
	ttFirst.Press(ui.Point{X: fx, Y: fy}, 0)
	ttFirst.MoveTo(ui.Point{X: fx, Y: firstHdr.Bounds.Y + firstHdr.Bounds.H/2})
	if !firstState.Dragging() || firstState.TargetDisallowed() {
		t.Fatalf("upward drag onto accepting collapsed first header failed: dragging=%v disallowed=%v", firstState.Dragging(), firstState.TargetDisallowed())
	}
	mut := slices.Clone(firstGroups.Peek())
	mut[0].Items = slices.Clone(mut[0].Items)
	mut[0].Items[0], mut[0].Items[1] = mut[0].Items[1], mut[0].Items[0]
	firstGroups.Set(mut)
	ttFirst.Frame()
	if firstState.Dragging() {
		t.Fatal("mutating hidden items inside collapsed group did not cancel active gesture")
	}
	ttFirst.Release(ui.Point{X: fx, Y: firstHdr.Bounds.Y + firstHdr.Bounds.H/2})
	ttFirst.Advance(500 * time.Millisecond)
	if len(firstMoves) != 0 {
		t.Fatalf("stale gesture after collapsed-group mutation emitted move: %+v", firstMoves)
	}

	// Clean upward drop onto accepting collapsed first header commits into "first".
	fx, fy, _ = gripCenter(t, ttFirst, "Open Item", 1, 1)
	ttFirst.Press(ui.Point{X: fx, Y: fy}, 0)
	ttFirst.MoveTo(ui.Point{X: fx, Y: firstHdr.Bounds.Y + firstHdr.Bounds.H/2})
	ttFirst.Release(ui.Point{X: fx, Y: firstHdr.Bounds.Y + firstHdr.Bounds.H/2})
	ttFirst.Advance(500 * time.Millisecond)
	if len(firstMoves) != 1 || firstMoves[0].ToGroup != "first" || len(firstGroups.Peek()[0].Items) != 3 {
		t.Fatalf("upward drop onto accepting collapsed first header failed: moves=%+v len=%d", firstMoves, len(firstGroups.Peek()[0].Items))
	}
}

func TestHandleRowHorizontalSwipeOutsideReleaseAndReadOnlyFLIP(t *testing.T) {
	// Horizontal swipe (20 DIP) and releasing outside row body must NOT fire OnSelect.
	var state reorderlist.State
	entries := ui.NewSignalFunc([]modelEntry{
		{id: "a", title: "Alpha"},
		{id: "b", title: "Beta"},
	}, nil)
	selects := 0
	tt := testkit.New(t, func() {
		itemsFn := func() []reorderlist.Item {
			cur := entries.Get()
			items := make([]reorderlist.Item, len(cur))
			for i, e := range cur {
				items[i] = reorderlist.Item{ID: e.id, Title: e.title}
			}
			return items
		}
		reorderlist.List(&state, itemsFn, reorderlist.Options{
			Surface:    reorderlist.SurfaceInset,
			DragHandle: reorderlist.HandleRow,
			OnSelect:   func(string) { selects++ },
			OnReorder:  func(m reorderlist.Move) { entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To)) },
		})
	}, testkit.WithSize(420, 260))
	tt.SetLocale("en")
	tt.Frame()

	tA, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	// Horizontal 20 DIP swipe within row -> must NOT select.
	tt.Press(ui.Point{X: tA.X + 10, Y: tA.Y + tA.H/2}, 0)
	tt.MoveTo(ui.Point{X: tA.X + 30, Y: tA.Y + tA.H/2})
	tt.Release(ui.Point{X: tA.X + 30, Y: tA.Y + tA.H/2})
	tt.Frame()
	if selects != 0 {
		t.Fatalf("horizontal 20 DIP swipe falsely fired OnSelect: %d", selects)
	}
	// Press on row, move outside window/row, release -> must NOT select.
	tt.Press(ui.Point{X: tA.X + 10, Y: tA.Y + tA.H/2}, 0)
	tt.MoveTo(ui.Point{X: -20, Y: tA.Y + tA.H/2})
	tt.Release(ui.Point{X: -20, Y: tA.Y + tA.H/2})
	tt.Frame()
	if selects != 0 {
		t.Fatalf("releasing outside row falsely fired OnSelect: %d", selects)
	}

	// Read-only list (OnReorder == nil) still animates host-driven FLIP and consecutive reversals smoothly.
	var roState reorderlist.State
	roEntries := ui.NewSignalFunc([]modelEntry{
		{id: "a", title: "Alpha"},
		{id: "b", title: "Beta"},
		{id: "c", title: "Gamma"},
	}, nil)
	ttRO := testkit.New(t, func() {
		itemsFn := func() []reorderlist.Item {
			cur := roEntries.Get()
			items := make([]reorderlist.Item, len(cur))
			for i, e := range cur {
				items[i] = reorderlist.Item{ID: e.id, Title: e.title}
			}
			return items
		}
		reorderlist.List(&roState, itemsFn, reorderlist.Options{
			Surface: reorderlist.SurfaceFlush,
		})
	}, testkit.WithSize(420, 300))
	ttRO.SetLocale("en")
	ttRO.Frame()

	_, _, beforeA := gripCenter(t, ttRO, "Alpha", 1, 3)
	rev := slices.Clone(roEntries.Peek())
	slices.Reverse(rev)
	roEntries.Set(rev)
	ttRO.Frame()
	_, _, immA := gripCenter(t, ttRO, "Alpha", 3, 3)
	if immA.Y-beforeA.Y > 10 {
		t.Fatalf("read-only list skipped FLIP and snapped immediately: before=%v immediate=%v", beforeA.Y, immA.Y)
	}
	// Mid-flight reverse back while Alpha is still gliding down: stays continuous and settles cleanly.
	ttRO.Advance(80 * time.Millisecond)
	_, _, midA := gripCenter(t, ttRO, "Alpha", 3, 3)
	rev2 := slices.Clone(roEntries.Peek())
	slices.Reverse(rev2)
	roEntries.Set(rev2)
	ttRO.Frame()
	_, _, revImmA := gripCenter(t, ttRO, "Alpha", 1, 3)
	if diff := revImmA.Y - midA.Y; diff < -12 || diff > 12 {
		t.Fatalf("consecutive mid-flight host reorder jumped discontinuously: mid=%v immediate=%v", midA.Y, revImmA.Y)
	}
	ttRO.Advance(700 * time.Millisecond)
	if ttRO.FrameRequested() || ttRO.Animating() {
		t.Fatal("read-only consecutive FLIP left pending frames")
	}
}

func TestFlatSurfaceLiftPreservesRowContentWidth(t *testing.T) {
	// Lifting a row on SurfaceInset / SurfaceFlush paints an overlay stroke
	// rather than adding a layout Border(1), preserving exact inner content width.
	for _, surf := range []reorderlist.Surface{reorderlist.SurfaceInset, reorderlist.SurfaceFlush} {
		var state reorderlist.State
		items := []reorderlist.Item{
			{ID: "a", Title: "Wrapped row title that measures inner layout width"},
			{ID: "b", Title: "Second row"},
		}
		tt := testkit.New(t, func() {
			reorderlist.List(&state, items, reorderlist.Options{
				Surface:   surf,
				Wrap:      true,
				OnReorder: func(reorderlist.Move) {},
			})
		}, testkit.WithSize(360, 260))
		tt.SetLocale("en")
		tt.Frame()

		titleRest, ok := tt.Find(items[0].Title)
		if !ok {
			t.Fatal("missing title at rest")
		}
		gx, gy, _ := gripCenter(t, tt, items[0].Title, 1, 2)
		tt.Press(ui.Point{X: gx, Y: gy}, 0)
		tt.MoveTo(ui.Point{X: gx, Y: gy + 24})
		tt.Frame()
		titleLifted, ok := tt.Find(items[0].Title)
		if !ok {
			t.Fatal("missing title while lifted")
		}
		if diff := titleLifted.W - titleRest.W; diff < -0.5 || diff > 0.5 {
			t.Fatalf("surface %d changed inner title width on lift: rest=%v lifted=%v", surf, titleRest.W, titleLifted.W)
		}
		tt.Release(ui.Point{X: gx, Y: gy + 24})
		tt.Advance(500 * time.Millisecond)
	}
}

func TestFlatSurfaceDragKeepsSelectionMark(t *testing.T) {
	for _, surface := range []reorderlist.Surface{reorderlist.SurfaceInset, reorderlist.SurfaceFlush} {
		for _, direction := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
			t.Run(fmt.Sprintf("surface=%d/direction=%d", surface, direction), func(t *testing.T) {
				tok := theme.Resolve(theme.AppearanceBlack, false)
				mark := tok.Selection.Mark.SRGB()
				ink := color.RGBA{R: mark.R, G: mark.G, B: mark.B, A: mark.A}
				var state reorderlist.State
				selected := ui.NewSignal("a")
				items := []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}}
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Padding(16)).Children(func() {
						reorderlist.List(&state, items, reorderlist.Options{
							Surface:    surface,
							SelectedID: selected.Get,
							OnReorder:  func(reorderlist.Move) {},
						})
					})
				}, testkit.WithSize(420, 260), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
				tt.SetDirection(direction)
				x, y, _ := gripCenter(t, tt, "Alpha", 1, 2)
				tt.Press(ui.Point{X: x, Y: y}, 0)
				tt.MoveTo(ui.Point{X: x, Y: y + 18})
				if !state.Dragging() || state.ActiveID() != "a" {
					t.Fatal("Alpha did not lift")
				}
				row, ok := tt.AccessByRole(ui.RoleListItem, "")
				if !ok || !row.Selected {
					t.Fatalf("could not read the selected lifted row: %+v", row)
				}
				r := row.Bounds
				markX := int(r.X) + 2
				if direction == ui.RightToLeft {
					markX = int(r.X+r.W) - 3
				}
				markY := int(r.Y + r.H/2)
				img := tt.Image()
				if got := img.RGBAAt(int(r.X+r.W/2), int(r.Y)); got != ink {
					t.Errorf("lifted row outline = %v, want %v", got, ink)
				}
				if got := img.RGBAAt(markX, markY); got != ink {
					t.Errorf("lifted row selection mark = %v, want %v", got, ink)
				}
				selected.Set("")
				tt.Frame()
				if got := tt.Image().RGBAAt(markX, markY); got == ink {
					t.Fatal("unselected lifted row still paints the mark")
				}
				tt.Release(ui.Point{X: x, Y: y + 18})
			})
		}
	}
}

func TestGroupDisclosureGlyphFollowsReadingDirection(t *testing.T) {
	var state reorderlist.State
	groupSig := ui.NewSignalFunc([]reorderlist.Group{{ID: "work", Title: "Work", Collapsed: true}}, nil)
	tt := testkit.New(t, func() {
		reorderlist.Groups(&state, groupSig, reorderlist.GroupOptions{
			OnToggleCollapse: func(string, bool) {},
		})
	}, testkit.WithSize(460, 160), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	glyph := func(label string) [12][12]int {
		t.Helper()
		btn, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		img := tt.Image()
		x0, y0 := int(btn.Bounds.X+(btn.Bounds.W-12)/2), int(btn.Bounds.Y+(btn.Bounds.H-12)/2)
		background := int(img.RGBAAt(x0, y0).R)
		var ink [12][12]int
		for y := range ink {
			for x := range ink[y] {
				ink[y][x] = max(0, background-int(img.RGBAAt(x0+x, y0+y).R))
			}
		}
		return ink
	}
	for _, collapsed := range []bool{true, false} {
		groupSig.Set([]reorderlist.Group{{ID: "work", Title: "Work", Collapsed: collapsed}})
		label := "Collapse group Work"
		if collapsed {
			label = "Expand group Work"
		}
		tt.SetDirection(ui.LeftToRight)
		tt.Frame()
		ltr := glyph(label)
		tt.SetDirection(ui.RightToLeft)
		tt.Frame()
		rtl := glyph(label)
		var difference, mirroredDifference, total int
		for y := range ltr {
			for x, ink := range ltr[y] {
				total += ink
				d := ink - rtl[y][x]
				difference += max(d, -d)
				d = ink - rtl[y][len(ltr[y])-1-x]
				mirroredDifference += max(d, -d)
			}
		}
		if total < 100 || collapsed && !(mirroredDifference < difference/2) || !collapsed && difference > total/4 {
			t.Fatalf("collapsed=%t: glyph ink=%d, same direction delta=%d, reflected delta=%d", collapsed, total, difference, mirroredDifference)
		}
	}
}

func TestInactiveListSkipsHostMovePolicy(t *testing.T) {
	items := make([]reorderlist.Item, 32)
	for i := range items {
		items[i] = reorderlist.Item{ID: fmt.Sprint(i), Title: fmt.Sprint(i)}
	}
	for _, grouped := range []bool{false, true} {
		for _, mode := range []string{"readonly", "disabled", "ancestor", "hidden", "enabled"} {
			t.Run(fmt.Sprintf("grouped=%t/%s", grouped, mode), func(t *testing.T) {
				var state reorderlist.State
				itemsSig := ui.NewSignalFunc(items, nil)
				calls := 0
				tt := testkit.New(t, func() {
					ui.Column().Disabled(mode == "ancestor").Children(func() {
						o := reorderlist.Options{}
						if grouped {
							options := reorderlist.GroupOptions{
								List: o,
								CanMove: func(reorderlist.GroupMove) bool {
									calls++
									return false
								},
							}
							if mode != "readonly" {
								options.OnMove = func(reorderlist.GroupMove) {}
							}
							el := reorderlist.Groups(&state, func() []reorderlist.Group {
								return []reorderlist.Group{{ID: "queue", Items: itemsSig.Get()}}
							}, options)
							if mode == "disabled" {
								el.Disabled(true)
							}
						} else {
							o.CanMove = func(reorderlist.Move) bool {
								calls++
								return false
							}
							if mode != "readonly" {
								o.OnReorder = func(reorderlist.Move) {}
							}
							el := reorderlist.List(&state, itemsSig, o)
							if mode == "disabled" {
								el.Disabled(true)
							}
						}
					})
				}, testkit.WithSize(360, 600), testkit.WithReduceMotion(true))
				if mode == "hidden" {
					tt.SetWindowHidden(true)
				}
				// Settle initial mount paint so ancestor Disabled probe is observed.
				tt.Frame()
				tt.Frame()
				calls = 0
				itemsSig.Set(items)
				tt.Frame()
				if mode == "enabled" {
					if calls != len(items)*(len(items)-1) {
						t.Errorf("enabled policy calls = %d, want %d", calls, len(items)*(len(items)-1))
					}
				} else if calls != 0 {
					t.Errorf("%s policy calls = %d, want 0", mode, calls)
				}
			})
		}
	}
}
