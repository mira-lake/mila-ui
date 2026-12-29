package reorderlist_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestGridTransformedAncestorScaleAndTranslateDrag(t *testing.T) {
	cases := []struct {
		name string
		wrap func(child func())
	}{
		{
			name: "scaled",
			wrap: func(child func()) {
				ui.Box().Style(s.Size(s.Fill), s.Scale(0.6), s.Origin(0, 0)).Children(child)
			},
		},
		{
			name: "translated",
			wrap: func(child func()) {
				ui.Box().Style(s.Size(s.Fill), s.Translate(175, 0)).Children(child)
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items := ui.NewSignalFunc([]reorderlist.GridItem{
				{ID: "a", Label: "Tile A"},
				{ID: "b", Label: "Tile B"},
				{ID: "c", Label: "Tile C"},
				{ID: "d", Label: "Tile D"},
			}, nil)
			var moves []reorderlist.Move
			h := testkit.New(t, func() {
				tc.wrap(func() {
					reorderlist.Grid(items, reorderlist.GridOptions{
						MinWidth: 140,
						Height:   64,
						OnReorder: func(m reorderlist.Move) {
							moves = append(moves, m)
							items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
						},
					}).Style(s.Width(480), s.Height(220))
				})
			}, testkit.WithSize(760, 320))
			h.Frame()

			rA, ok := h.Find("Tile A")
			if !ok {
				t.Fatal("missing Tile A")
			}
			rC, ok := h.Find("Tile C")
			if !ok {
				t.Fatal("missing Tile C")
			}
			h.DragRectTo(rA, testkit.RectCenter(rC), 8)
			if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 2}) {
				t.Fatalf("%s drag got moves=%+v, want [{ID:a From:0 To:2}]", tc.name, moves)
			}
		})
	}
}

func TestGridCustomGapAndPaddingDeterministicDrop(t *testing.T) {
	for _, tc := range []struct {
		name string
		attr s.Attr
	}{
		{"custom-gap", s.Gap(60)},
		{"custom-padding", s.Padding(60)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var list []reorderlist.GridItem
			for i := range 9 {
				list = append(list, reorderlist.GridItem{
					ID:    fmt.Sprintf("t%d", i),
					Label: fmt.Sprintf("Tile %d", i),
				})
			}
			var gotTargets []int
			h := testkit.New(t, func() {
				reorderlist.Grid(list, reorderlist.GridOptions{
					MinWidth: 120,
					Height:   56,
					OnReorder: func(m reorderlist.Move) {
						gotTargets = append(gotTargets, m.To)
					},
				}).Style(s.Width(480), s.Height(360), tc.attr)
			}, testkit.WithSize(520, 400))
			h.Frame()

			r0, ok := h.Find("Tile 0")
			if !ok {
				t.Fatal("missing Tile 0")
			}
			r4, ok := h.Find("Tile 4")
			if !ok {
				t.Fatal("missing Tile 4")
			}
			for attempt := range 8 {
				h.DragRectTo(r0, testkit.RectCenter(r4), 6)
				if len(gotTargets) != attempt+1 || gotTargets[attempt] != 4 {
					t.Fatalf("%s attempt %d: targets=%v, want all 4", tc.name, attempt, gotTargets)
				}
			}
		})
	}
}

func TestGridHiddenParentHiddenAndClippedCancelDrag(t *testing.T) {
	var list []reorderlist.GridItem
	for i := range 48 {
		list = append(list, reorderlist.GridItem{
			ID:    fmt.Sprintf("g%02d", i),
			Label: fmt.Sprintf("Card %02d", i),
		})
	}

	t.Run("self-hidden", func(t *testing.T) {
		hidden := ui.NewSignal(false)
		moves := 0
		h := testkit.New(t, func() {
			reorderlist.Grid(list, reorderlist.GridOptions{
				MinWidth: 120,
				Height:   56,
				OnReorder: func(reorderlist.Move) {
					moves++
				},
			}).Hidden(hidden).Style(s.Width(420), s.Height(200))
		}, testkit.WithSize(460, 260))
		h.Frame()

		r0, ok := h.Find("Card 00")
		if !ok {
			t.Fatal("missing Card 00")
		}
		h.Press(testkit.RectCenter(r0), 0)
		h.MoveTo(ui.Point{X: r0.X + 40, Y: 192})
		hidden.Set(true)
		h.Frame()
		h.Advance(300 * time.Millisecond)
		h.Release(ui.Point{X: r0.X + 40, Y: 192})
		if moves != 0 {
			t.Fatalf("hidden grid committed %d moves", moves)
		}
	})

	t.Run("parent-hidden", func(t *testing.T) {
		parentHidden := ui.NewSignal(false)
		moves := 0
		h := testkit.New(t, func() {
			ui.Box().Hidden(parentHidden).Children(func() {
				reorderlist.Grid(list, reorderlist.GridOptions{
					MinWidth: 120,
					Height:   56,
					OnReorder: func(reorderlist.Move) {
						moves++
					},
				}).Style(s.Width(420), s.Height(200))
			})
		}, testkit.WithSize(460, 260))
		h.Frame()

		r0, ok := h.Find("Card 00")
		if !ok {
			t.Fatal("missing Card 00")
		}
		h.Press(testkit.RectCenter(r0), 0)
		h.MoveTo(ui.Point{X: r0.X + 40, Y: 192})
		parentHidden.Set(true)
		h.Frame()
		h.Advance(300 * time.Millisecond)
		h.Release(ui.Point{X: r0.X + 40, Y: 192})
		if moves != 0 {
			t.Fatalf("parent-hidden grid committed %d moves", moves)
		}
	})

	t.Run("window-hidden", func(t *testing.T) {
		moves := 0
		h := testkit.New(t, func() {
			reorderlist.Grid(list, reorderlist.GridOptions{
				MinWidth: 120,
				Height:   56,
				OnReorder: func(reorderlist.Move) {
					moves++
				},
			}).Style(s.Width(420), s.Height(200))
		}, testkit.WithSize(460, 260))
		h.Frame()

		r0, ok := h.Find("Card 00")
		if !ok {
			t.Fatal("missing Card 00")
		}
		h.Press(testkit.RectCenter(r0), 0)
		h.MoveTo(ui.Point{X: r0.X + 40, Y: 192})
		h.SetWindowHidden(true)
		h.Frame()
		h.Advance(300 * time.Millisecond)
		h.Release(ui.Point{X: r0.X + 40, Y: 192})
		if moves != 0 {
			t.Fatalf("window-hidden grid committed %d moves", moves)
		}
	})

	t.Run("parent-clipped-release", func(t *testing.T) {
		moves := 0
		h := testkit.New(t, func() {
			ui.Box().Style(s.Width(420), s.Height(110), s.Overflow(s.Clip)).Children(func() {
				reorderlist.Grid(list, reorderlist.GridOptions{
					MinWidth: 120,
					Height:   56,
					OnReorder: func(reorderlist.Move) {
						moves++
					},
				}).Style(s.Width(420), s.Height(260))
			})
		}, testkit.WithSize(460, 320))
		h.Frame()

		r0, ok := h.Find("Card 00")
		if !ok {
			t.Fatal("missing Card 00")
		}
		h.Press(testkit.RectCenter(r0), 0)
		// Move into the clipped-out region below parent's 110 DIP height.
		h.MoveTo(ui.Point{X: 220, Y: 180})
		h.Release(ui.Point{X: 220, Y: 180})
		if moves != 0 {
			t.Fatalf("release outside parent clip committed %d moves", moves)
		}
	})
}

func TestGridPointerGestureBlocksKeyboardActivateAndReorder(t *testing.T) {
	items := []reorderlist.GridItem{
		{ID: "a", Label: "Tile A"},
		{ID: "b", Label: "Tile B"},
		{ID: "c", Label: "Tile C"},
	}
	selected := ui.NewSignal("a")
	activates := 0
	var moves []reorderlist.Move
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			SelectedID: selected,
			MinWidth:   120,
			Height:     60,
			OnActivate: func(string) { activates++ },
			OnReorder:  func(m reorderlist.Move) { moves = append(moves, m) },
		}).Style(s.Width(440), s.Height(160))
	}, testkit.WithSize(480, 220))
	h.Frame()

	rA, _ := h.Find("Tile A")
	rC, _ := h.Find("Tile C")
	h.ClickRect(rA)
	activates = 0

	// During active pointer drag, Enter and Alt+Right must be ignored; release commits once.
	h.Press(testkit.RectCenter(rA), 0)
	h.MoveTo(testkit.RectCenter(rC))
	h.Key(0, ui.KeyEnter)
	h.Key(ui.Alt, ui.KeyRight)
	if activates != 0 || len(moves) != 0 {
		t.Fatalf("keyboard fired mid-drag: activates=%d moves=%+v", activates, moves)
	}
	h.Release(testkit.RectCenter(rC))
	if activates != 0 || len(moves) != 1 || moves[0].To != 2 {
		t.Fatalf("after drag release: activates=%d moves=%+v", activates, moves)
	}
}

func TestGridVirtualizedFloatUpdatesWhenSourceOffscreen(t *testing.T) {
	initItems := make([]reorderlist.GridItem, 90)
	for i := range initItems {
		initItems[i] = reorderlist.GridItem{
			ID:    fmt.Sprintf("item-%02d", i),
			Label: fmt.Sprintf("Old %02d", i),
		}
	}
	items := ui.NewSignalFunc(initItems, nil)
	scroll := ui.NewScrollState()
	var sourceEl ui.Element
	sourceMounted := false
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			MinWidth: 120,
			Height:   56,
			Content: func(it reorderlist.GridItem) {
				txt := ui.Text(it.Label)
				if it.ID == "item-00" && !sourceMounted {
					sourceMounted = true
					sourceEl = txt
				}
			},
			OnReorder: func(reorderlist.Move) {},
		}).TrackScroll(scroll).Style(s.Width(420), s.Height(160))
	}, testkit.WithSize(460, 220))
	h.Frame()

	gridRect := h.MustAccessByRole(ui.RoleList, "").Bounds
	r0, ok := h.Find("Old 00")
	if !ok {
		t.Fatal("missing Old 00")
	}
	from := testkit.RectCenter(r0)
	edgePt := ui.Point{X: gridRect.X + gridRect.W*0.5, Y: gridRect.Y + gridRect.H - 10}
	h.Press(from, 0)
	h.MoveTo(ui.Point{X: from.X, Y: from.Y + 20})
	h.MoveTo(edgePt)
	for range 80 {
		h.Advance(25 * time.Millisecond)
	}
	scrolledY := ui.Untrack(scroll.Y)
	sourceOffscreen := !sourceEl.Valid() || sourceEl.Bounds().Y+sourceEl.Bounds().H <= gridRect.Y
	if scrolledY < 400 || !sourceOffscreen {
		t.Fatalf("source cell did not scroll off-screen: scrollY=%.1f valid=%v bounds=%+v grid=%+v",
			scrolledY, sourceEl.Valid(), sourceEl.Bounds(), gridRect)
	}
	next := slices.Clone(items.Peek())
	next[0].Label = "Fresh 00"
	items.Set(next)
	h.Frame()
	freshR, ok := h.Find("Fresh 00")
	if !ok {
		t.Fatal("floating overlay did not update label while source cell was off-screen")
	}
	// Verify the found element is the lifted floating card near edgePt rather than the off-screen source cell.
	if freshR.Y < gridRect.Y+gridRect.H*0.5 {
		t.Fatalf("Fresh 00 found at Y=%.1f, expected floating overlay near pointer Y=%.1f", freshR.Y, edgePt.Y)
	}
	h.Key(0, ui.KeyEscape)
	h.Release(edgePt)
}

func TestGridValidReleaseCallsCanMoveOnce(t *testing.T) {
	items := []reorderlist.GridItem{
		{ID: "a", Label: "Tile A"},
		{ID: "b", Label: "Tile B"},
		{ID: "c", Label: "Tile C"},
	}
	canMoveCalls := 0
	moves := 0
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			MinWidth: 120,
			Height:   60,
			CanMove: func(reorderlist.Move) bool {
				canMoveCalls++
				return true
			},
			OnReorder: func(reorderlist.Move) { moves++ },
		}).Style(s.Width(440), s.Height(160))
	}, testkit.WithSize(480, 220))
	h.Frame()

	rA, _ := h.Find("Tile A")
	rC, _ := h.Find("Tile C")
	h.Press(testkit.RectCenter(rA), 0)
	h.MoveTo(testkit.RectCenter(rC))
	canMoveCalls = 0
	h.Release(testkit.RectCenter(rC))
	if moves != 1 {
		t.Fatalf("moves = %d, want 1", moves)
	}
	if canMoveCalls != 1 {
		t.Fatalf("release invoked CanMove %d times, want 1", canMoveCalls)
	}
}

func TestListDeletingDraggedSourceRowAllowsImmediateKeyboardReorder(t *testing.T) {
	for _, handle := range []reorderlist.DragHandle{reorderlist.HandleGripOnly, reorderlist.HandleRow} {
		name := "grip"
		if handle == reorderlist.HandleRow {
			name = "row"
		}
		t.Run(name, func(t *testing.T) {
			var state reorderlist.State
			entries := ui.NewSignalFunc([]modelEntry{
				{id: "a", title: "Alpha"},
				{id: "b", title: "Beta"},
				{id: "c", title: "Gamma"},
			}, nil)
			var moves []reorderlist.Move
			tt := testkit.New(t, func() {
				itemsFn := func() []reorderlist.Item {
					cur := entries.Get()
					out := make([]reorderlist.Item, len(cur))
					for i, e := range cur {
						out[i] = reorderlist.Item{ID: e.id, Title: e.title}
					}
					return out
				}
				reorderlist.List(&state, itemsFn, reorderlist.Options{
					DragHandle: handle,
					OnReorder: func(m reorderlist.Move) {
						moves = append(moves, m)
						entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
					},
				})
			}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			var start ui.Point
			if handle == reorderlist.HandleGripOnly {
				gx, gy, _ := gripCenter(t, tt, "Alpha", 1, 3)
				start = ui.Point{X: gx, Y: gy}
			} else {
				rA, _ := tt.Find("Alpha")
				start = testkit.RectCenter(rA)
			}
			rC, _ := tt.Find("Gamma")
			tt.Press(start, 0)
			tt.MoveTo(ui.Point{X: start.X, Y: rC.Y + rC.H/2})
			if !state.Dragging() {
				t.Fatal("expected active drag before source deletion")
			}

			// Delete the dragged source row mid-drag.
			entries.Set([]modelEntry{
				{id: "b", title: "Beta"},
				{id: "c", title: "Gamma"},
			})
			tt.Frame()
			tt.Release(ui.Point{X: start.X, Y: rC.Y + rC.H/2})
			tt.Frame()

			// Keyboard reorder on the remaining rows must work immediately.
			state.FocusHandle("b")
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			tt.Advance(200 * time.Millisecond)
			if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "b", From: 0, To: 1}) {
				t.Fatalf("keyboard move after source deletion failed: moves=%+v", moves)
			}
		})
	}
}

func TestListLayoutChangeBeforeReleaseRecomputesTarget(t *testing.T) {
	t.Run("sibling-height-growth", func(t *testing.T) {
		var state reorderlist.State
		bodyH := ui.NewSignal[float32](30)
		var moves []reorderlist.Move
		tt := testkit.New(t, func() {
			items := []reorderlist.Item{
				{ID: "a", Title: "Alpha"},
				{
					ID:    "b",
					Title: "Beta",
					Body: func() {
						ui.Box().Style(s.Dynamic(func() s.Attr {
							return s.Of(s.Width(200), s.Height(bodyH.Get()))
						}))
					},
				},
				{ID: "c", Title: "Gamma"},
			}
			reorderlist.List(&state, items, reorderlist.Options{
				OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
			})
		}, testkit.WithSize(450, 600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		gxA, gyA, _ := gripCenter(t, tt, "Alpha", 1, 3)
		_, gyC, _ := gripCenter(t, tt, "Gamma", 3, 3)
		tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
		tt.MoveTo(ui.Point{X: gxA, Y: gyC})
		if state.TargetIndex() != 2 {
			t.Fatalf("initial target = %d, want 2", state.TargetIndex())
		}

		// Grow row B substantially while pointer stays stationary, then release.
		bodyH.Set(300)
		tt.Frame()
		tt.Frame()
		tt.Release(ui.Point{X: gxA, Y: gyC})
		tt.Advance(200 * time.Millisecond)
		if len(moves) != 0 {
			t.Fatalf("release committed stale target after row height grew: %+v", moves)
		}
	})

	t.Run("list-shifted-down", func(t *testing.T) {
		var state reorderlist.State
		topSpace := ui.NewSignal[float32](0)
		var moves []reorderlist.Move
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				ui.Box().Style(s.Dynamic(func() s.Attr { return s.Height(topSpace.Get()) }))
				reorderlist.List(&state, []reorderlist.Item{
					{ID: "a", Title: "Alpha"},
					{ID: "b", Title: "Beta"},
					{ID: "c", Title: "Gamma"},
					{ID: "d", Title: "Delta"},
				}, reorderlist.Options{
					Compact:   true,
					OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
				})
			})
		}, testkit.WithSize(450, 600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		gxA, gyA, _ := gripCenter(t, tt, "Alpha", 1, 4)
		_, gyD, _ := gripCenter(t, tt, "Delta", 4, 4)
		tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
		tt.MoveTo(ui.Point{X: gxA, Y: gyD})
		if state.TargetIndex() != 3 {
			t.Fatalf("initial target = %d, want 3", state.TargetIndex())
		}
		topSpace.Set(190)
		tt.Frame()
		tt.Frame()
		tt.Release(ui.Point{X: gxA, Y: gyD})
		tt.Advance(200 * time.Millisecond)
		if len(moves) != 0 {
			t.Fatalf("release committed stale target after list shifted down: %+v", moves)
		}
	})
}

func TestGroupsHandleRowDragWithoutOnSelect(t *testing.T) {
	var state reorderlist.State
	groups := ui.NewSignalFunc([]reorderlist.Group{
		{
			ID:    "g",
			Title: "Primary",
			Items: []reorderlist.Item{
				{ID: "a", Title: "Alpha", Actions: func() { button.Button("Act A", button.Options{}).OnClick(func() {}) }},
				{ID: "b", Title: "Beta"},
			},
		},
	}, nil)
	var moves []reorderlist.GroupMove
	actionClicks := 0
	tt := testkit.New(t, func() {
		itemsFn := func() []reorderlist.Group {
			cur := groups.Get()
			out := slices.Clone(cur)
			out[0].Items = slices.Clone(cur[0].Items)
			for i := range out[0].Items {
				if out[0].Items[i].ID == "a" {
					out[0].Items[i].Actions = func() {
						button.Button("Act A", button.Options{}).OnClick(func() { actionClicks++ })
					}
				}
			}
			return out
		}
		reorderlist.Groups(&state, itemsFn, reorderlist.GroupOptions{
			List: reorderlist.Options{DragHandle: reorderlist.HandleRow},
			OnMove: func(m reorderlist.GroupMove) {
				moves = append(moves, m)
				groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
			},
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Independent action button still clicks cleanly.
	actR, ok := tt.Find("Act A")
	if !ok {
		t.Fatal("missing Act A button")
	}
	tt.ClickRect(actR)
	if actionClicks != 1 {
		t.Fatalf("action clicks = %d, want 1", actionClicks)
	}

	rA, _ := tt.Find("Alpha")
	rB, _ := tt.Find("Beta")
	tt.Press(testkit.RectCenter(rA), 0)
	tt.MoveTo(testkit.RectCenter(rB))
	if !state.Dragging() {
		t.Fatal("Groups HandleRow without OnSelect failed to start drag")
	}
	tt.Release(testkit.RectCenter(rB))
	tt.Advance(200 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.GroupMove{ID: "a", FromGroup: "g", ToGroup: "g", From: 0, To: 1}) {
		t.Fatalf("Groups HandleRow moves = %+v", moves)
	}
}

func TestGroupsUpwardDragReachesPrecedingGroupTailBeforeEmptyOrCollapsedGroup(t *testing.T) {
	for _, tc := range []struct {
		name           string
		collapsed      bool
		rejectIncoming bool
	}{
		{"empty-rejecting", false, true},
		{"empty-accepting", false, false},
		{"collapsed-rejecting", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state reorderlist.State
			bItems := []reorderlist.Item(nil)
			if tc.collapsed {
				bItems = []reorderlist.Item{{ID: "hidden", Title: "Hidden"}}
			}
			groups := ui.NewSignalFunc([]reorderlist.Group{
				{ID: "A", Title: "Group A", Items: []reorderlist.Item{{ID: "a", Title: "Item A"}}},
				{ID: "B", Title: "Group B", Collapsed: tc.collapsed, RejectIncoming: tc.rejectIncoming, Items: bItems},
				{ID: "C", Title: "Group C", Items: []reorderlist.Item{{ID: "c", Title: "Item C"}}},
			}, nil)
			var moves []reorderlist.GroupMove
			tt := testkit.New(t, func() {
				reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
					List: reorderlist.Options{Compact: true},
					CanMove: func(m reorderlist.GroupMove) bool {
						return m.ToGroup == "A" && m.To == 1
					},
					OnMove: func(m reorderlist.GroupMove) {
						moves = append(moves, m)
						groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
					},
				})
			}, testkit.WithSize(420, 400), testkit.WithReduceMotion(true))
			tt.SetLocale("en")
			tt.Frame()

			gx, gy, _ := gripCenter(t, tt, "Item C", 2, 2)
			itemAR, ok := tt.Find("Item A")
			if !ok {
				t.Fatal("missing Item A")
			}
			hdrB, ok := tt.AccessByRole(ui.RoleHeading, fmt.Sprintf("Group B · %d", len(bItems)))
			if !ok {
				t.Fatal("missing Group B header")
			}

			// Scan upward between Item A and Group B header: there must be a reachable pointer position landing at A[1] (slot 2).
			tt.Press(ui.Point{X: gx, Y: gy}, 0)
			foundTail := false
			var tailY float32
			for y := hdrB.Bounds.Y + hdrB.Bounds.H/2; y >= itemAR.Y; y -= 2 {
				tt.MoveTo(ui.Point{X: gx, Y: y})
				if state.Dragging() && !state.TargetDisallowed() && state.TargetIndex() == 2 {
					foundTail = true
					tailY = y
					break
				}
			}
			if !foundTail {
				t.Fatalf("%s: upward drag never reached slot 2 (A tail) between Item A (y=%.1f..%.1f) and Group B header (y=%.1f..%.1f)",
					tc.name, itemAR.Y, itemAR.Y+itemAR.H, hdrB.Bounds.Y, hdrB.Bounds.Y+hdrB.Bounds.H)
			}
			tt.Release(ui.Point{X: gx, Y: tailY})
			tt.Advance(200 * time.Millisecond)
			if len(moves) != 1 || moves[0] != (reorderlist.GroupMove{ID: "c", FromGroup: "C", ToGroup: "A", From: 0, To: 1}) {
				t.Fatalf("%s: moves=%+v, want c -> A[1]", tc.name, moves)
			}
		})
	}
}

func TestInvalidIDFallbackIsolatesRowKeyAndRebuildsActionsClosures(t *testing.T) {
	t.Run("valid-idx-key-to-invalid", func(t *testing.T) {
		var clicked []string
		items := ui.NewSignalFunc([]reorderlist.Item{
			{
				ID:       "idx:0",
				Revision: 1,
				Title:    "Original",
				Actions: func() {
					button.Button("Run", button.Options{}).OnClick(func() { clicked = append(clicked, "original") })
				},
			},
			{ID: "b", Revision: 1, Title: "Second"},
		}, nil)
		var state reorderlist.State
		tt := testkit.New(t, func() {
			reorderlist.List(&state, items, reorderlist.Options{OnReorder: func(reorderlist.Move) {}})
		}, testkit.WithSize(420, 260))
		tt.Frame()

		// Switch to invalid duplicate IDs with same Revision:1 at index 0.
		items.Set([]reorderlist.Item{
			{
				ID:       "x",
				Revision: 1,
				Title:    "Replacement",
				Actions: func() {
					button.Button("Run", button.Options{}).OnClick(func() { clicked = append(clicked, "replacement") })
				},
			},
			{ID: "x", Revision: 1, Title: "Dup"},
		})
		tt.Frame()

		btn, ok := tt.Find("Run")
		if !ok {
			t.Fatal("missing Run button")
		}
		tt.ClickRect(btn)
		if !slices.Equal(clicked, []string{"replacement"}) {
			t.Fatalf("clicked = %v, want [replacement]", clicked)
		}
	})

	t.Run("consecutive-invalid-different-objects-same-revision", func(t *testing.T) {
		var clicked []string
		items := ui.NewSignalFunc([]reorderlist.Item{
			{
				ID:       "a",
				Revision: 1,
				Title:    "Alpha",
				Actions: func() {
					button.Button("Act", button.Options{}).OnClick(func() { clicked = append(clicked, "alpha") })
				},
			},
			{ID: "", Revision: 1, Title: "Broken"},
		}, nil)
		var state reorderlist.State
		tt := testkit.New(t, func() {
			reorderlist.List(&state, items, reorderlist.Options{OnReorder: func(reorderlist.Move) {}})
		}, testkit.WithSize(420, 260))
		tt.Frame()

		items.Set([]reorderlist.Item{
			{
				ID:       "c",
				Revision: 1,
				Title:    "Charlie",
				Actions: func() {
					button.Button("Act", button.Options{}).OnClick(func() { clicked = append(clicked, "charlie") })
				},
			},
			{ID: "", Revision: 1, Title: "Broken"},
		})
		tt.Frame()

		btn, ok := tt.Find("Act")
		if !ok {
			t.Fatal("missing Act button")
		}
		tt.ClickRect(btn)
		if !slices.Equal(clicked, []string{"charlie"}) {
			t.Fatalf("clicked = %v, want [charlie]", clicked)
		}
	})
}

func TestListAndGroupsPointerMoveCanMoveCallBudget(t *testing.T) {
	t.Run("groups-64-horizontal-micro-moves", func(t *testing.T) {
		initGroups := []reorderlist.Group{{ID: "g", Title: "Group"}}
		for i := range 64 {
			initGroups[0].Items = append(initGroups[0].Items, reorderlist.Item{
				ID:    fmt.Sprintf("item-%02d", i),
				Title: fmt.Sprintf("Item %02d", i),
			})
		}
		groups := ui.NewSignalFunc(initGroups, nil)
		var state reorderlist.State
		calls := 0
		tt := testkit.New(t, func() {
			reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
				List: reorderlist.Options{Height: 300, Compact: true},
				CanMove: func(m reorderlist.GroupMove) bool {
					calls++
					return m.ID == "item-00"
				},
				OnMove: func(reorderlist.GroupMove) {},
			})
		}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		gx, gy, _ := gripCenter(t, tt, "Item 00", 1, 64)
		tt.Press(ui.Point{X: gx, Y: gy}, 0)
		tt.MoveTo(ui.Point{X: gx, Y: gy + 62})
		if !state.Dragging() {
			t.Fatal("expected active drag")
		}
		calls = 0
		for step := 1; step <= 10; step++ {
			tt.MoveTo(ui.Point{X: gx + float32(step), Y: gy + 62})
		}
		moveCalls := calls
		tt.Release(ui.Point{X: gx + 10, Y: gy + 62})
		t.Logf("groups 64 items x 10 horizontal moves CanMove calls = %d (with release = %d)", moveCalls, calls)
		if moveCalls > 10 || calls > 15 {
			t.Fatalf("excessive CanMove calls during pointer micro-moves: move=%d total=%d", moveCalls, calls)
		}
	})

	t.Run("list-48-horizontal-micro-move", func(t *testing.T) {
		initItems := make([]reorderlist.Item, 48)
		for i := range initItems {
			initItems[i] = reorderlist.Item{
				ID:    fmt.Sprintf("r-%02d", i),
				Title: fmt.Sprintf("Row %02d", i),
			}
		}
		var state reorderlist.State
		calls := 0
		tt := testkit.New(t, func() {
			reorderlist.List(&state, initItems, reorderlist.Options{
				Height:  300,
				Compact: true,
				CanMove: func(m reorderlist.Move) bool {
					calls++
					return m.ID == "r-00"
				},
				OnReorder: func(reorderlist.Move) {},
			})
		}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		gx, gy, _ := gripCenter(t, tt, "Row 00", 1, 48)
		tt.Press(ui.Point{X: gx, Y: gy}, 0)
		tt.MoveTo(ui.Point{X: gx, Y: gy + 56})
		calls = 0
		tt.MoveTo(ui.Point{X: gx + 1, Y: gy + 56})
		moveCalls := calls
		tt.Release(ui.Point{X: gx + 1, Y: gy + 56})
		t.Logf("list 48 items x 1 horizontal move CanMove calls = %d (with release = %d)", moveCalls, calls)
		if moveCalls > 1 || calls > 4 {
			t.Fatalf("excessive CanMove calls on single micro-move: move=%d total=%d", moveCalls, calls)
		}
	})
}

func TestExternalScrollWithSiblingContentAutoScrolls(t *testing.T) {
	items := make([]reorderlist.Item, 24)
	for i := range items {
		items[i] = reorderlist.Item{
			ID:    fmt.Sprintf("e-%02d", i),
			Title: fmt.Sprintf("Entry %02d", i),
		}
	}
	scroll := ui.NewScrollState()
	var state reorderlist.State
	tt := testkit.New(t, func() {
		ui.ScrollView().TrackScroll(scroll).Style(s.Width(400), s.Height(200)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				reorderlist.List(&state, items, reorderlist.Options{
					Compact:   true,
					Scroll:    scroll,
					OnReorder: func(reorderlist.Move) {},
				})
				ui.Box().Style(s.Width(s.Fill), s.Height(120))
			})
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	gx, gy, _ := gripCenter(t, tt, "Entry 00", 1, 24)
	tt.Press(ui.Point{X: gx, Y: gy}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: 192})
	for range 20 {
		tt.Advance(20 * time.Millisecond)
	}
	scrolledY := scroll.Y()
	tt.Release(ui.Point{X: gx, Y: 192})
	if scrolledY <= 10 {
		t.Fatalf("external scroll with trailing sibling did not auto-scroll: Y=%.2f", scrolledY)
	}
}

func TestEmptyListPreservesFixedHeightAndBoundsMaxHeight(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.Item{{ID: "a", Title: "Alpha"}}, nil)
	var state reorderlist.State
	var rootEl ui.Element
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(450)).Children(func() {
			rootEl = reorderlist.List(&state, items, reorderlist.Options{
				Surface:   reorderlist.SurfaceFlush,
				Height:    240,
				OnReorder: func(reorderlist.Move) {},
			})
		})
	}, testkit.WithSize(460, 400))
	tt.Frame()
	h1 := rootEl.LayoutBounds().H
	if h1 != 240 {
		t.Fatalf("non-empty height = %.1f, want 240", h1)
	}
	items.Set(nil)
	tt.Frame()
	hEmpty := rootEl.LayoutBounds().H
	if hEmpty != 240 {
		t.Fatalf("empty height = %.1f, want 240", hEmpty)
	}
	items.Set([]reorderlist.Item{{ID: "a", Title: "Alpha"}})
	tt.Frame()
	h2 := rootEl.LayoutBounds().H
	if h2 != 240 {
		t.Fatalf("restored height = %.1f, want 240", h2)
	}

	// MaxHeight with long EmptyMessage stays within MaxHeight.
	var maxRoot ui.Element
	var maxState reorderlist.State
	ttMax := testkit.New(t, func() {
		ui.Column().Style(s.Width(200)).Children(func() {
			maxRoot = reorderlist.List(&maxState, []reorderlist.Item(nil), reorderlist.Options{
				MaxHeight:    60,
				EmptyMessage: prop.Str("A very long empty placeholder message that spans multiple lines inside a constrained viewport"),
			})
		})
	}, testkit.WithSize(240, 200))
	ttMax.Frame()
	if gotH := maxRoot.LayoutBounds().H; gotH > 60.5 {
		t.Fatalf("empty list exceeded MaxHeight=60: got %.1f", gotH)
	}
}

func TestWidthBreakpointSwitchPreservesCustomSlotLocalState(t *testing.T) {
	boxW := ui.NewSignal[float32](520)
	mounts := 0
	var localSig *ui.Signal[int]
	var state reorderlist.State
	items := []reorderlist.Item{
		{
			ID:       "a",
			Revision: 1,
			Title:    "Alpha",
			Actions: func() {
				mounts++
				sig := ui.NewSignal(0)
				localSig = sig
				button.Button("Bump", button.Options{}).OnClick(func() {
					sig.Set(sig.Peek() + 1)
				})
			},
		},
		{ID: "b", Revision: 1, Title: "Beta"},
	}
	tt := testkit.New(t, func() {
		ui.Box().Style(s.Dynamic(func() s.Attr { return s.Width(boxW.Get()) })).Children(func() {
			reorderlist.List(&state, items, reorderlist.Options{
				OnReorder: func(reorderlist.Move) {},
			})
		})
	}, testkit.WithSize(560, 320))
	tt.Frame()

	btn, ok := tt.Find("Bump")
	if !ok {
		t.Fatal("missing Bump button")
	}
	tt.ClickRect(btn)
	if mounts != 1 || localSig.Peek() != 1 {
		t.Fatalf("before shrink: mounts=%d local=%d", mounts, localSig.Peek())
	}

	boxW.Set(370)
	tt.Frame()
	tt.Frame()
	if mounts != 1 || localSig.Peek() != 1 {
		t.Fatalf("after crossing narrow breakpoint: mounts=%d local=%d, want 1 and 1", mounts, localSig.Peek())
	}
}

func TestRevealEmptyAndMissingIDCancelsPendingDeferredScroll(t *testing.T) {
	for _, cancelID := range []string{"", "absent"} {
		name := "empty"
		if cancelID != "" {
			name = "missing"
		}
		t.Run(name, func(t *testing.T) {
			var state reorderlist.State
			entries := ui.NewSignalFunc([]reorderlist.Item{
				{ID: "a", Title: "Alpha"},
				{ID: "b", Title: "Beta"},
				{ID: "c", Title: "Gamma"},
				{ID: "d", Title: "Delta"},
				{ID: "e", Title: "Epsilon"},
				{ID: "f", Title: "Zeta"},
			}, nil)
			tt := testkit.New(t, func() {
				reorderlist.List(&state, entries, reorderlist.Options{
					Height:    145,
					Compact:   true,
					OnReorder: func(reorderlist.Move) {},
				})
			}, testkit.WithSize(360, 200))
			tt.Frame()

			// Permute "a" to the bottom (triggers FLIP pose animation) and request Reveal("a").
			cur := entries.Peek()
			entries.Set(reorderlist.MoveSlice(cur, 0, len(cur)-1))
			tt.Frame()
			state.Reveal("a")
			tt.Frame()
			// Cancel pending deferred reveal before it fires.
			state.Reveal(cancelID)
			tt.Advance(600 * time.Millisecond)

			rA, ok := tt.Find("Alpha")
			if !ok {
				t.Fatal("missing Alpha")
			}
			// Without reveal scrolling, Alpha sits near the bottom of the list (Y > 180), outside the 145 DIP viewport.
			if rA.Y < 160 {
				t.Fatalf("Reveal(%q) failed to cancel deferred scroll: Alpha.Y=%.1f", cancelID, rA.Y)
			}
		})
	}
}

func TestMoveToGroupRejectIncomingAllowsIntraGroupReorder(t *testing.T) {
	groups := []reorderlist.Group{
		{
			ID:             "locked",
			Title:          "Locked",
			RejectIncoming: true,
			Items:          []reorderlist.Item{{ID: "a", Title: "A"}, {ID: "b", Title: "B"}},
		},
		{
			ID:    "open",
			Title: "Open",
			Items: []reorderlist.Item{{ID: "c", Title: "C"}},
		},
	}
	same := reorderlist.MoveToGroup(groups, "a", "locked", -1)
	if same[0].Items[0].ID != "b" || same[0].Items[1].ID != "a" {
		t.Fatalf("intra-group MoveToGroup on RejectIncoming group failed: %+v", same[0].Items)
	}
	cross := reorderlist.MoveToGroup(groups, "c", "locked", -1)
	if len(cross[0].Items) != 2 || len(cross[1].Items) != 1 || cross[1].Items[0].ID != "c" {
		t.Fatalf("cross-group MoveToGroup entered RejectIncoming group: %+v", cross)
	}
}

func TestListTargetSwitchAllocationCount(t *testing.T) {
	items := make([]reorderlist.Item, 32)
	for i := range items {
		items[i] = reorderlist.Item{
			ID:    fmt.Sprintf("i-%02d", i),
			Title: fmt.Sprintf("Item %02d", i),
		}
	}
	var state reorderlist.State
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			Compact:     true,
			HideNumbers: true,
			OnReorder:   func(reorderlist.Move) {},
		})
	}, testkit.WithSize(400, 1800), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	gx, gy0, _ := gripCenter(t, tt, "Item 00", 1, 32)
	_, gy2, _ := gripCenter(t, tt, "Item 02", 3, 32)
	_, gy3, _ := gripCenter(t, tt, "Item 03", 4, 32)
	tt.Press(ui.Point{X: gx, Y: gy0}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: gy2})
	// Warm up.
	tt.MoveTo(ui.Point{X: gx, Y: gy3})
	tt.MoveTo(ui.Point{X: gx, Y: gy2})

	toggle := false
	allocs := testing.AllocsPerRun(10, func() {
		toggle = !toggle
		if toggle {
			tt.MoveTo(ui.Point{X: gx, Y: gy3})
		} else {
			tt.MoveTo(ui.Point{X: gx, Y: gy2})
		}
	})
	tt.Release(ui.Point{X: gx, Y: gy2})
	t.Logf("32-row target switch allocs/move = %.1f", allocs)
	if allocs > 120 {
		t.Fatalf("32-row target switch allocated %.1f allocs/move, want <= 120", allocs)
	}
}

func TestFlatSurfaceDividerUpdatesAcrossTargetChangesInReducedMotion(t *testing.T) {
	items := []reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
		{ID: "d", Title: "Delta"},
	}
	var state reorderlist.State
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			Surface:   reorderlist.SurfaceInset,
			Compact:   true,
			OnReorder: func(reorderlist.Move) {},
		})
	}, testkit.WithSize(400, 320), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	gx, gy0, _ := gripCenter(t, tt, "Alpha", 1, 4)
	_, gy1, gripBeta := gripCenter(t, tt, "Beta", 2, 4)
	_, gy3, gripDelta := gripCenter(t, tt, "Delta", 4, 4)
	tt.Press(ui.Point{X: gx, Y: gy0}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: gy1})
	tt.Frame()
	imgAt1 := tt.SnapshotRGBA()
	tt.MoveTo(ui.Point{X: gx, Y: gy3})
	tt.Frame()
	imgAt3 := tt.SnapshotRGBA()
	tt.Release(ui.Point{X: gx, Y: gy3})

	// Compact rows have 3 DIP top padding around the grip; sample strictly along
	// the 1px hairline band at the resting top edge of row 1 (Beta) and row 3 (Delta).
	sampleLineDiff := func(topY float32) int {
		yMin := max(imgAt1.Bounds().Min.Y, int(topY)-1)
		yMax := min(imgAt1.Bounds().Max.Y, int(topY)+2)
		xMin := max(imgAt1.Bounds().Min.X, 40)
		xMax := min(imgAt1.Bounds().Max.X, 340)
		diffs := 0
		for y := yMin; y < yMax; y++ {
			for x := xMin; x < xMax; x++ {
				if imgAt1.At(x, y) != imgAt3.At(x, y) {
					diffs++
				}
			}
		}
		return diffs
	}
	if dBeta, dDelta := sampleLineDiff(gripBeta.Y-3), sampleLineDiff(gripDelta.Y-3); dBeta == 0 || dDelta == 0 {
		t.Fatalf("expected hairline divider pixel changes on target rows: beta=%d delta=%d", dBeta, dDelta)
	}
}

func TestListCommitSettleTimingAndOrdinalRelease(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, entries, reorderlist.Options{
			Compact: true,
			OnReorder: func(m reorderlist.Move) {
				entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(360, 260))
	tt.SetLocale("en")
	tt.Frame()

	beforeA, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	beforeB, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("missing Beta")
	}
	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	// First layout frame after delivery: order is adopted, Alpha holds pre-move visual Y near beforeA and ordinal hold "01".
	tt.Frame()
	if entries.Peek()[1].ID != "a" {
		t.Fatalf("expected adopted order on delivery frame, got %+v", entries.Peek())
	}
	firstA, _ := tt.Find("Alpha")
	if firstA.Y > beforeB.Y-5 {
		t.Fatalf("Alpha jumped immediately to destination on launch frame: beforeA=%.1f firstA=%.1f beforeB=%.1f", beforeA.Y, firstA.Y, beforeB.Y)
	}
	// Advance a few frames: Alpha glides downward and ordinal releases from "01" to "02".
	tt.Advance(64 * time.Millisecond)
	midA, _ := tt.Find("Alpha")
	if midA.Y <= beforeA.Y {
		t.Fatalf("Alpha did not start gliding downward: beforeA=%.1f midA=%.1f", beforeA.Y, midA.Y)
	}
	tt.Advance(500 * time.Millisecond)
	afterA, _ := tt.Find("Alpha")
	if afterA.Y < beforeB.Y-2 {
		t.Fatalf("Alpha did not settle to slot 1: afterA=%.1f want ~%.1f", afterA.Y, beforeB.Y)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Alpha, item 2 of 3"); !ok {
		t.Fatal("expected settled accessible handle label for Alpha at position 2 of 3")
	}
}

func TestGridCancelAllowsImmediateKeyboardReorder(t *testing.T) {
	t.Run("pointer-cancel", func(t *testing.T) {
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Tile A"},
			{ID: "b", Label: "Tile B"},
			{ID: "c", Label: "Tile C"},
		}, nil)
		selected := ui.NewSignal("a")
		activates := 0
		var moves []reorderlist.Move
		h := testkit.New(t, func() {
			reorderlist.Grid(items, reorderlist.GridOptions{
				SelectedID: selected,
				MinWidth:   120,
				Height:     60,
				OnActivate: func(string) { activates++ },
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			}).Style(s.Width(440), s.Height(160))
		}, testkit.WithSize(480, 220))
		h.Frame()

		rA, _ := h.Find("Tile A")
		rC, _ := h.Find("Tile C")
		h.ClickRect(rA)
		activates = 0

		h.Press(testkit.RectCenter(rA), 0)
		h.MoveTo(testkit.RectCenter(rC))
		h.CancelPress()
		h.Frame()

		// Without pressing the mouse again, Alt+Right and Enter must work immediately.
		h.Key(ui.Alt, ui.KeyRight)
		h.Key(0, ui.KeyEnter)
		if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 1}) || activates != 1 {
			t.Fatalf("after PointerCancel: moves=%+v activates=%d, want 1 move and 1 activate", moves, activates)
		}
	})

	t.Run("window-deactivate", func(t *testing.T) {
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Tile A"},
			{ID: "b", Label: "Tile B"},
		}, nil)
		selected := ui.NewSignal("a")
		var moves []reorderlist.Move
		h := testkit.New(t, func() {
			reorderlist.Grid(items, reorderlist.GridOptions{
				SelectedID: selected,
				MinWidth:   120,
				Height:     60,
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			}).Style(s.Width(440), s.Height(160))
		}, testkit.WithSize(480, 220))
		h.Frame()

		rA, _ := h.Find("Tile A")
		h.ClickRect(rA)
		h.Press(testkit.RectCenter(rA), 0)
		h.SetWindowActive(false)
		h.Frame()
		h.SetWindowActive(true)
		h.Frame()

		h.Key(ui.Alt, ui.KeyRight)
		if len(moves) != 1 {
			t.Fatalf("after window deactivate/reactivate: moves=%+v, want 1", moves)
		}
	})

	t.Run("pre-threshold-source-delete", func(t *testing.T) {
		items := ui.NewSignalFunc([]reorderlist.GridItem{
			{ID: "a", Label: "Tile A"},
			{ID: "b", Label: "Tile B"},
			{ID: "c", Label: "Tile C"},
		}, nil)
		selected := ui.NewSignal("b")
		var moves []reorderlist.Move
		h := testkit.New(t, func() {
			reorderlist.Grid(items, reorderlist.GridOptions{
				SelectedID: selected,
				MinWidth:   120,
				Height:     60,
				OnReorder: func(m reorderlist.Move) {
					moves = append(moves, m)
					items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
				},
			}).Style(s.Width(440), s.Height(160))
		}, testkit.WithSize(480, 220))
		h.Frame()

		rA, _ := h.Find("Tile A")
		h.ClickRect(rA)
		// Press Tile A without crossing drag threshold, then delete it from items.
		h.Press(testkit.RectCenter(rA), 0)
		items.Set([]reorderlist.GridItem{{ID: "b", Label: "Tile B"}, {ID: "c", Label: "Tile C"}})
		selected.Set("b")
		h.Frame()

		h.Key(ui.Alt, ui.KeyRight)
		if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "b", From: 0, To: 1}) {
			t.Fatalf("after deleting pressed source tile: moves=%+v, want b 0->1", moves)
		}
	})
}

func TestListInvalidIDDowngradeAndRecoveryAllowsImmediateKeyboardReorder(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	var moves []reorderlist.Move
	tt := testkit.New(t, func() {
		reorderlist.List(&state, entries, reorderlist.Options{
			Compact: true,
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	gx, gyA, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, gyC, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(ui.Point{X: gx, Y: gyA}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: gyC})
	if !state.Dragging() {
		t.Fatal("expected active grip drag")
	}

	// Mutate to duplicate IDs while keeping "a" present: row key switches from item:a to idx:0, unmounting old grip.
	entries.Set([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "b", Title: "Beta Dup"},
	})
	tt.Frame()

	// Restore valid unique IDs without emitting another pointer release on the retired grip.
	entries.Set([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	})
	tt.Frame()

	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Advance(200 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "a", From: 0, To: 1}) {
		t.Fatalf("keyboard reorder blocked after invalid-ID downgrade/recovery: moves=%+v", moves)
	}
}

func TestListSelectedIDChangeRefreshesCanMoveMovability(t *testing.T) {
	var state reorderlist.State
	selected := ui.NewSignal("")
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	var moves []reorderlist.Move
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			Compact:    true,
			SelectedID: selected.Get,
			OnSelect:   func(id string) { selected.Set(id) },
			CanMove:    func(m reorderlist.Move) bool { return m.ID == selected.Peek() },
			OnReorder: func(m reorderlist.Move) {
				moves = append(moves, m)
				items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(420, 320), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// Initially nothing is selected so Beta's grip is disabled.
	rB, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("missing Beta")
	}
	tt.ClickRect(rB)
	tt.Frame()
	if selected.Peek() != "b" {
		t.Fatalf("selected = %q, want b", selected.Peek())
	}

	// Selecting Beta via OnSelect must invalidate cached movability and unlock Beta's handle
	// without calling FocusHandle or mutating items.
	if bNode := tt.MustAccessByRole(ui.RoleButton, "Beta, item 2 of 3"); bNode.Disabled {
		t.Fatal("Beta handle stayed disabled after SelectedID changed")
	}
	gxB, gyB, _ := gripCenter(t, tt, "Beta", 2, 3)
	_, gyC, _ := gripCenter(t, tt, "Gamma", 3, 3)
	tt.Press(ui.Point{X: gxB, Y: gyB}, 0)
	tt.MoveTo(ui.Point{X: gxB, Y: gyC})
	tt.Release(ui.Point{X: gxB, Y: gyC})
	tt.Advance(200 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "b", From: 1, To: 2}) {
		t.Fatalf("Beta remained locked after SelectedID changed: moves=%+v", moves)
	}
}

func TestAutoScrollStopsWhenMaxYZeroUnderClippedAncestor(t *testing.T) {
	t.Run("grid-top-clipped-nonscrollable", func(t *testing.T) {
		items := []reorderlist.GridItem{
			{ID: "a", Label: "Tile A"},
			{ID: "b", Label: "Tile B"},
			{ID: "c", Label: "Tile C"},
			{ID: "d", Label: "Tile D"},
		}
		canMoveCalls := 0
		h := testkit.New(t, func() {
			// Ancestor clips top 30 DIP of a non-scrollable Grid (MaxY == 0).
			ui.Box().Style(s.Width(420), s.Height(170), s.Overflow(s.Clip)).Children(func() {
				ui.Box().Style(s.MarginTop(-30)).Children(func() {
					reorderlist.Grid(items, reorderlist.GridOptions{
						MinWidth: 160,
						Height:   64,
						CanMove: func(reorderlist.Move) bool {
							canMoveCalls++
							return true
						},
						OnReorder: func(reorderlist.Move) {},
					}).Style(s.Width(420), s.Height(200))
				})
			})
		}, testkit.WithSize(460, 260))
		h.Frame()

		rA, _ := h.Find("Tile A")
		h.Press(testkit.RectCenter(rA), 0)
		// Hold stationary near bottom edge of the clipped viewport.
		h.MoveTo(ui.Point{X: rA.X + 40, Y: 160})
		h.Frame()
		canMoveCalls = 0
		for range 10 {
			h.Advance(20 * time.Millisecond)
		}
		spinCalls := canMoveCalls
		h.Release(ui.Point{X: rA.X + 40, Y: 160})
		if spinCalls != 0 {
			t.Fatalf("non-scrollable clipped Grid spun auto-scroll timer: %d extra CanMove calls", spinCalls)
		}
	})

	t.Run("list-external-scroll-maxy-zero-clipped", func(t *testing.T) {
		items := []reorderlist.Item{
			{ID: "a", Title: "Alpha"},
			{ID: "b", Title: "Beta"},
			{ID: "c", Title: "Gamma"},
			{ID: "d", Title: "Delta"},
		}
		scroll := ui.NewScrollState()
		var state reorderlist.State
		canMoveCalls := 0
		tt := testkit.New(t, func() {
			// External ScrollView is tall enough (MaxY == 0), while an inner ancestor clips the list.
			ui.ScrollView().TrackScroll(scroll).Style(s.Width(400), s.Height(360)).Children(func() {
				ui.Box().Style(s.Width(400), s.Height(150), s.Overflow(s.Clip)).Children(func() {
					reorderlist.List(&state, items, reorderlist.Options{
						Compact: true,
						Scroll:  scroll,
						CanMove: func(reorderlist.Move) bool {
							canMoveCalls++
							return true
						},
						OnReorder: func(reorderlist.Move) {},
					})
				})
			})
		}, testkit.WithSize(440, 400), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		gx, gyA, _ := gripCenter(t, tt, "Alpha", 1, 4)
		tt.Press(ui.Point{X: gx, Y: gyA}, 0)
		tt.MoveTo(ui.Point{X: gx, Y: 140})
		tt.Frame()
		canMoveCalls = 0
		for range 10 {
			tt.Advance(20 * time.Millisecond)
		}
		spinCalls := canMoveCalls
		tt.Release(ui.Point{X: gx, Y: 140})
		if spinCalls != 0 {
			t.Fatalf("non-scrollable clipped List spun auto-scroll timer: %d extra CanMove calls", spinCalls)
		}
	})
}

func TestKeyboardMoveSettleInterruptedByDragCancelDoesNotReplaySibling(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, entries, reorderlist.Options{
			Compact: true,
			OnReorder: func(m reorderlist.Move) {
				entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(360, 260))
	tt.SetLocale("en")
	tt.Frame()

	beforeA, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	beforeB, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("missing Beta")
	}

	// Move 1: keyboard move Alpha 0 -> 1 so Beta settles 1 -> 0 with FromOrd hold.
	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	if entries.Peek()[0].ID != "b" || entries.Peek()[1].ID != "a" {
		t.Fatalf("move 1 not adopted: %+v", entries.Peek())
	}

	// Before move 1's settle loop finishes, press Alpha's grip and lift past threshold.
	gxA, gyA, _ := gripCenter(t, tt, "Alpha", 2, 3)
	tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
	tt.MoveTo(ui.Point{X: gxA, Y: gyA + 28})
	if !state.Dragging() {
		t.Fatal("Alpha drag did not lift")
	}
	// Let Beta finish settling into its new top slot while Alpha stays lifted.
	tt.Advance(400 * time.Millisecond)
	duringDragB, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("missing Beta during drag")
	}
	if duringDragB.Y > beforeA.Y+2 {
		t.Fatalf("Beta did not reach top slot during drag: beforeA=%.1f duringDragB=%.1f", beforeA.Y, duringDragB.Y)
	}

	// Cancel Alpha's drag with Escape: Beta must remain resting at the top slot
	// without teleporting back down to beforeB.Y to replay move 1's FLIP animation.
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: gxA, Y: gyA + 28})
	afterB, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("missing Beta after cancel")
	}
	if afterB.Y > beforeA.Y+2 {
		t.Fatalf("Beta replayed stale move-1 FLIP residual after Alpha drag cancel: beforeA=%.1f beforeB=%.1f afterB=%.1f",
			beforeA.Y, beforeB.Y, afterB.Y)
	}
}

func TestKeyboardMoveSettleInterruptedBySameFrameDragDoesNotReplaySibling(t *testing.T) {
	cases := []struct {
		name       string
		sameSlot   bool
		rejectZero bool
	}{
		{name: "same-slot-drop", sameSlot: true},
		{name: "disallowed-slot-drop", rejectZero: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state reorderlist.State
			entries := ui.NewSignalFunc([]reorderlist.Item{
				{ID: "a", Title: "Alpha"},
				{ID: "b", Title: "Beta"},
				{ID: "c", Title: "Gamma"},
			}, nil)
			moves := 0
			tt := testkit.New(t, func() {
				reorderlist.List(&state, entries, reorderlist.Options{
					Compact: true,
					CanMove: func(m reorderlist.Move) bool {
						return !tc.rejectZero || m.To != 0
					},
					OnReorder: func(m reorderlist.Move) {
						moves++
						entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
					},
				})
			}, testkit.WithSize(360, 260))
			tt.SetLocale("en")
			tt.Frame()

			beforeA, ok := tt.Find("Alpha")
			if !ok {
				t.Fatal("missing Alpha")
			}
			beforeB, ok := tt.Find("Beta")
			if !ok {
				t.Fatal("missing Beta")
			}

			// Move 1: keyboard move Alpha 0 -> 1 so Beta settles 1 -> 0 with FromOrd hold.
			state.FocusHandle("a")
			tt.Frame()
			tt.Key(0, ui.KeyDown)
			tt.Frame()
			if moves != 1 || entries.Peek()[0].ID != "b" || entries.Peek()[1].ID != "a" {
				t.Fatalf("move 1 not adopted: moves=%d entries=%+v", moves, entries.Peek())
			}

			// In the same frame (before settleLoop's second frame clears FromOrd),
			// press Alpha's grip, lift past DragThreshold, and release without committing.
			gxA, gyA, _ := gripCenter(t, tt, "Alpha", 2, 3)
			dy := float32(10)
			if tc.sameSlot {
				dy = beforeB.Y - beforeA.Y
			}
			tt.Drag(ui.Point{X: gxA, Y: gyA}, ui.Point{X: gxA, Y: gyA + dy})
			if moves != 1 {
				t.Fatalf("expected non-commit drag, got moves=%d", moves)
			}

			// Lift must have cleared Beta's stale move-1 settle so release never
			// re-holds Beta at stale ordinal "02" (hiding "01") or jumps Beta back to beforeB.Y.
			afterA, ok := tt.Find("Alpha")
			if !ok {
				t.Fatal("missing Alpha after same-frame drag")
			}
			afterB, ok := tt.Find("Beta")
			if !ok {
				t.Fatal("missing Beta after same-frame drag")
			}
			ord01, ok := tt.AccessNamed("01")
			if !ok {
				t.Fatal("missing ordinal 01 after same-frame drag: sibling Beta retained stale move-1 FromOrd")
			}
			ord02, ok := tt.AccessNamed("02")
			if !ok {
				t.Fatal("missing ordinal 02 after same-frame drag")
			}
			abs32 := func(v float32) float32 {
				if v < 0 {
					return -v
				}
				return v
			}
			if abs32(ord01.Bounds.Y-afterB.Y) > 12 || abs32(ord02.Bounds.Y-afterA.Y) > 12 {
				t.Fatalf("same-frame drag held stale ordinals: alphaY=%.1f betaY=%.1f ord01Y=%.1f ord02Y=%.1f",
					afterA.Y, afterB.Y, ord01.Bounds.Y, ord02.Bounds.Y)
			}

			// Beta should continue gliding smoothly toward beforeA.Y rather than restarting from beforeB.Y.
			tt.Advance(48 * time.Millisecond)
			midB, ok := tt.Find("Beta")
			if !ok {
				t.Fatal("missing Beta mid-settle")
			}
			midPoint := (beforeA.Y + beforeB.Y) / 2
			if midB.Y >= midPoint {
				t.Fatalf("Beta restarted stale move-1 FLIP settle after same-frame drag: beforeA=%.1f beforeB=%.1f midB=%.1f",
					beforeA.Y, beforeB.Y, midB.Y)
			}

			tt.Advance(500 * time.Millisecond)
			finalB, ok := tt.Find("Beta")
			if !ok {
				t.Fatal("missing Beta after settle")
			}
			if finalB.Y > beforeA.Y+2 {
				t.Fatalf("Beta did not rest at top slot: beforeA=%.1f finalB=%.1f", beforeA.Y, finalB.Y)
			}
			if tt.FrameRequested() || tt.Animating() {
				t.Fatal("list did not settle idle after same-frame drag")
			}
		})
	}
}

func TestDeclinedKeyboardMoveDoesNotReplayPreviousSettle(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	adopt := true
	moves := 0
	tt := testkit.New(t, func() {
		reorderlist.List(&state, entries, reorderlist.Options{
			Compact: true,
			OnReorder: func(m reorderlist.Move) {
				moves++
				if adopt {
					entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
				}
			},
		})
	}, testkit.WithSize(360, 260))
	tt.SetLocale("en")
	tt.Frame()

	beforeA, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha")
	}
	beforeB, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("missing Beta")
	}

	// Move 1: adopted (Alpha 0 -> 1, Beta 1 -> 0).
	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	if moves != 1 || entries.Peek()[1].ID != "a" {
		t.Fatalf("move 1 failed: moves=%d entries=%+v", moves, entries.Peek())
	}

	// Move 2: declined immediately while move 1's FromOrd settle entries are still pending.
	adopt = false
	tt.Key(0, ui.KeyDown)
	if moves != 2 {
		t.Fatalf("move 2 not delivered: moves=%d", moves)
	}

	// Declining move 2 must clear move 1's FromOrd hold rather than replaying
	// move 1's FLIP jump and holding Beta at stale ordinal "02" / Alpha at "01".
	afterMove2A, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha after declined move 2")
	}
	afterMove2B, ok := tt.Find("Beta")
	if !ok {
		t.Fatal("missing Beta after declined move 2")
	}
	ord01, ok := tt.AccessNamed("01")
	if !ok {
		t.Fatal("missing ordinal 01 after declined move 2")
	}
	ord02, ok := tt.AccessNamed("02")
	if !ok {
		t.Fatal("missing ordinal 02 after declined move 2")
	}
	abs32 := func(v float32) float32 {
		if v < 0 {
			return -v
		}
		return v
	}
	if abs32(ord01.Bounds.Y-afterMove2B.Y) > 12 || abs32(ord02.Bounds.Y-afterMove2A.Y) > 12 {
		t.Fatalf("declined keyboard move held stale move-1 ordinals: alphaY=%.1f betaY=%.1f ord01Y=%.1f ord02Y=%.1f",
			afterMove2A.Y, afterMove2B.Y, ord01.Bounds.Y, ord02.Bounds.Y)
	}
	// Advance 48ms: rows must continue gliding past the midpoint rather than restarting
	// a delayed replay from beforeA / beforeB, and settle cleanly afterward.
	tt.Advance(48 * time.Millisecond)
	midA, _ := tt.Find("Alpha")
	midB, _ := tt.Find("Beta")
	midPoint := (beforeA.Y + beforeB.Y) / 2
	if midB.Y >= midPoint || midA.Y <= midPoint {
		t.Fatalf("declined keyboard move restarted move-1 FLIP settle: before=(A:%.1f B:%.1f) mid48ms=(A:%.1f B:%.1f)",
			beforeA.Y, beforeB.Y, midA.Y, midB.Y)
	}
	tt.Advance(500 * time.Millisecond)
	if tt.FrameRequested() || tt.Animating() {
		t.Fatal("list did not settle idle after declined keyboard move")
	}
}

func TestKeyboardReorderRevealOutOfViewportWithDeferredFLIP(t *testing.T) {
	makeItems := func() []reorderlist.Item {
		out := make([]reorderlist.Item, 10)
		for i := range out {
			out[i] = reorderlist.Item{ID: fmt.Sprintf("item-%d", i), Title: fmt.Sprintf("Row %d", i)}
		}
		return out
	}

	t.Run("bounded-list", func(t *testing.T) {
		var state reorderlist.State
		entries := ui.NewSignalFunc(makeItems(), nil)
		tt := testkit.New(t, func() {
			reorderlist.List(&state, entries, reorderlist.Options{
				Height: 200,
				OnReorder: func(m reorderlist.Move) {
					entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
				},
			})
		}, testkit.WithSize(400, 320))
		tt.SetLocale("en")
		tt.Frame()

		listBounds := tt.MustAccessByRole(ui.RoleList, "").Bounds
		state.FocusHandle("item-0")
		tt.Frame()
		tt.Key(0, ui.KeyEnd)
		tt.Advance(800 * time.Millisecond)

		if entries.Peek()[9].ID != "item-0" {
			t.Fatalf("item-0 did not move to end: last=%q", entries.Peek()[9].ID)
		}
		moved, ok := tt.Find("Row 0")
		if !ok {
			t.Fatal("missing Row 0 after keyboard End move")
		}
		if moved.H <= 0 || moved.Y < listBounds.Y-1 || moved.Y+moved.H > listBounds.Y+listBounds.H+1 {
			t.Fatalf("moved row slid out of bounded viewport instead of being revealed: moved=%+v list=%+v", moved, listBounds)
		}
	})

	t.Run("external-scroll", func(t *testing.T) {
		var state reorderlist.State
		entries := ui.NewSignalFunc(makeItems(), nil)
		extScroll := ui.NewScrollState()
		var scroller ui.Element
		tt := testkit.New(t, func() {
			scroller = ui.ScrollView().TrackScroll(extScroll).Style(s.Width(400), s.Height(200)).Children(func() {
				reorderlist.List(&state, entries, reorderlist.Options{
					Scroll: extScroll,
					OnReorder: func(m reorderlist.Move) {
						entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
					},
				})
			})
		}, testkit.WithSize(420, 320))
		tt.SetLocale("en")
		tt.Frame()

		viewBounds := scroller.Bounds()
		state.FocusHandle("item-0")
		tt.Frame()
		tt.Key(0, ui.KeyEnd)
		tt.Advance(800 * time.Millisecond)

		if entries.Peek()[9].ID != "item-0" {
			t.Fatalf("item-0 did not move to end: last=%q", entries.Peek()[9].ID)
		}
		if ui.Untrack(extScroll.Y) <= 0 {
			t.Fatalf("external scroll did not advance to reveal moved row: scrollY=%.1f", ui.Untrack(extScroll.Y))
		}
		moved, ok := tt.Find("Row 0")
		if !ok {
			t.Fatal("missing Row 0 after external-scroll End move")
		}
		if moved.H <= 0 || moved.Y < viewBounds.Y-1 || moved.Y+moved.H > viewBounds.Y+viewBounds.H+1 {
			t.Fatalf("moved row not visible in external scroll viewport: moved=%+v view=%+v scrollY=%.1f",
				moved, viewBounds, ui.Untrack(extScroll.Y))
		}
	})
}

func TestPointerPressWithoutLiftDuringKeyboardOrdinalHoldDoesNotReplayFLIP(t *testing.T) {
	var state reorderlist.State
	entries := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
		{ID: "c", Title: "Gamma"},
	}, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, entries, reorderlist.Options{
			Compact: true,
			OnReorder: func(m reorderlist.Move) {
				entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
			},
		})
	}, testkit.WithSize(360, 260))
	tt.SetLocale("en")
	tt.Frame()

	beforeA := tt.MustFind("Alpha")
	beforeB := tt.MustFind("Beta")

	// Move Alpha 0 -> 2 so Beta/Gamma settle upward with FromOrd hold.
	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Frame()
	if entries.Peek()[2].ID != "a" {
		t.Fatalf("move to end not adopted: %+v", entries.Peek())
	}

	// Press Alpha's grip WITHOUT lifting before settleLoop frame 2 clears FromOrd.
	gxA, gyA, _ := gripCenter(t, tt, "Alpha", 3, 3)
	tt.Press(ui.Point{X: gxA, Y: gyA}, 0)

	// Pressing must clear stale FromOrd settles instead of re-jumping Beta/Gamma
	// back to their initial residuals and holding stale ordinal "02" on Beta.
	afterB := tt.MustFind("Beta")
	ord01, ok := tt.AccessNamed("01")
	if !ok {
		t.Fatal("missing ordinal 01 after sub-threshold press during keyboard settle")
	}
	abs32 := func(v float32) float32 {
		if v < 0 {
			return -v
		}
		return v
	}
	if abs32(ord01.Bounds.Y-afterB.Y) > 12 {
		t.Fatalf("sub-threshold press re-held stale ordinal on Beta: betaY=%.1f ord01Y=%.1f", afterB.Y, ord01.Bounds.Y)
	}
	tt.Release(ui.Point{X: gxA, Y: gyA})
	tt.Advance(48 * time.Millisecond)
	midB := tt.MustFind("Beta")
	midPoint := (beforeA.Y + beforeB.Y) / 2
	if midB.Y >= midPoint {
		t.Fatalf("Beta replayed stale move-1 FLIP after sub-threshold press: beforeA=%.1f beforeB=%.1f midB=%.1f",
			beforeA.Y, beforeB.Y, midB.Y)
	}
}

func TestPendingFocusRetryDoesNotStealLaterFocus(t *testing.T) {
	t.Run("list-focus-after-flush", func(t *testing.T) {
		var state reorderlist.State
		entries := ui.NewSignalFunc([]reorderlist.Item{
			{ID: "a", Title: "Alpha", Disabled: true},
			{ID: "b", Title: "Beta"},
		}, nil)
		tt := testkit.New(t, func() {
			ui.Column().Children(func() {
				ui.Button("EnableAlpha").OnClick(func() {
					entries.Set([]reorderlist.Item{
						{ID: "a", Title: "Alpha", Disabled: false},
						{ID: "b", Title: "Beta"},
					})
					state.FocusHandle("a")
					ui.Flush()
					state.FocusHandle("b")
				})
				reorderlist.List(&state, entries, reorderlist.Options{
					Compact:   true,
					OnReorder: func(reorderlist.Move) {},
				})
			})
		}, testkit.WithSize(360, 240))
		tt.SetLocale("en")
		tt.Frame()

		tt.ClickRect(tt.MustFind("EnableAlpha"))
		tt.Frame()
		tt.Frame()

		gripB, ok := tt.AccessByRole(ui.RoleButton, "Beta, item 2 of 2")
		if !ok {
			t.Fatal("missing Beta grip")
		}
		if !gripB.Focused {
			gripA, _ := tt.AccessByRole(ui.RoleButton, "Alpha, item 1 of 2")
			t.Fatalf("stale FocusHandle retry stole focus from Beta: betaFocused=%v alphaFocused=%v", gripB.Focused, gripA.Focused)
		}
	})

	t.Run("external-focus-after-flush", func(t *testing.T) {
		var state reorderlist.State
		var otherBtn ui.Element
		entries := ui.NewSignalFunc([]reorderlist.Item{
			{ID: "a", Title: "Alpha", Disabled: true},
			{ID: "b", Title: "Beta"},
		}, nil)
		tt := testkit.New(t, func() {
			ui.Column().Children(func() {
				otherBtn = ui.Button("OtherTarget")
				ui.Button("EnableAlpha").OnClick(func() {
					entries.Set([]reorderlist.Item{
						{ID: "a", Title: "Alpha", Disabled: false},
						{ID: "b", Title: "Beta"},
					})
					state.FocusHandle("a")
					ui.Flush()
					otherBtn.Focus()
				})
				reorderlist.List(&state, entries, reorderlist.Options{
					Compact:   true,
					OnReorder: func(reorderlist.Move) {},
				})
			})
		}, testkit.WithSize(360, 240))
		tt.SetLocale("en")
		tt.Frame()

		tt.ClickRect(tt.MustFind("EnableAlpha"))
		tt.Frame()
		tt.Frame()

		otherAcc, ok := tt.AccessByRole(ui.RoleButton, "OtherTarget")
		if !ok {
			t.Fatal("missing OtherTarget button")
		}
		if !otherAcc.Focused {
			gripA, _ := tt.AccessByRole(ui.RoleButton, "Alpha, item 1 of 2")
			t.Fatalf("deferred FocusHandle retry stole focus from external OtherTarget: otherFocused=%v alphaFocused=%v",
				otherAcc.Focused, gripA.Focused)
		}
	})

	t.Run("enable-alpha-only-succeeds", func(t *testing.T) {
		var state reorderlist.State
		entries := ui.NewSignalFunc([]reorderlist.Item{
			{ID: "a", Title: "Alpha", Disabled: true},
			{ID: "b", Title: "Beta"},
		}, nil)
		tt := testkit.New(t, func() {
			ui.Column().Children(func() {
				ui.Button("EnableAlpha").OnClick(func() {
					entries.Set([]reorderlist.Item{
						{ID: "a", Title: "Alpha", Disabled: false},
						{ID: "b", Title: "Beta"},
					})
					state.FocusHandle("a")
				})
				reorderlist.List(&state, entries, reorderlist.Options{
					Compact:   true,
					OnReorder: func(reorderlist.Move) {},
				})
			})
		}, testkit.WithSize(360, 240))
		tt.SetLocale("en")
		tt.Frame()

		tt.ClickRect(tt.MustFind("EnableAlpha"))
		tt.Frame()
		tt.Frame()

		gripA, ok := tt.AccessByRole(ui.RoleButton, "Alpha, item 1 of 2")
		if !ok {
			t.Fatal("missing Alpha grip")
		}
		if !gripA.Focused {
			t.Fatalf("enabling Alpha with FocusHandle did not focus Alpha grip")
		}
	})

	t.Run("sibling-watcher-external-focus-same-flush", func(t *testing.T) {
		var state reorderlist.State
		var otherBtn ui.Element
		entries := ui.NewSignalFunc([]reorderlist.Item{
			{ID: "a", Title: "Alpha", Disabled: true},
			{ID: "b", Title: "Beta"},
		}, nil)
		stealFocus := ui.NewSignal(false)
		tt := testkit.New(t, func() {
			ui.Column().Children(func() {
				otherBtn = ui.Button("OtherTarget")
				ui.Button("EnableAndSteal").OnClick(func() {
					entries.Set([]reorderlist.Item{
						{ID: "a", Title: "Alpha", Disabled: false},
						{ID: "b", Title: "Beta"},
					})
					state.FocusHandle("a")
					stealFocus.Set(true)
				})
				reorderlist.List(&state, entries, reorderlist.Options{
					Compact:   true,
					OnReorder: func(reorderlist.Move) {},
				})
				// Sibling watcher registered after List runs at parent owner depth
				// (after List's central watch, before row-level grip bindings).
				ui.Watch(stealFocus.Get, func(on, prev bool) {
					if on && !prev && otherBtn.Valid() {
						otherBtn.Focus()
					}
				})
			})
		}, testkit.WithSize(360, 240))
		tt.SetLocale("en")
		tt.Frame()

		state.FocusHandle("b")
		tt.Frame()
		gripB, ok := tt.AccessByRole(ui.RoleButton, "Beta, item 2 of 2")
		if !ok || !gripB.Focused {
			t.Fatalf("expected Beta grip focused initially: ok=%v focused=%v", ok, gripB.Focused)
		}

		tt.ClickRect(tt.MustFind("EnableAndSteal"))
		tt.Frame()
		tt.Frame()

		otherAcc, ok := tt.AccessByRole(ui.RoleButton, "OtherTarget")
		if !ok {
			t.Fatal("missing OtherTarget button")
		}
		if !otherAcc.Focused {
			gripA, _ := tt.AccessByRole(ui.RoleButton, "Alpha, item 1 of 2")
			t.Fatalf("same-flush focus retry stole focus from sibling watcher OtherTarget: otherFocused=%v alphaFocused=%v",
				otherAcc.Focused, gripA.Focused)
		}
	})

	t.Run("keyboard-move-restore-does-not-steal-external-focus", func(t *testing.T) {
		var state reorderlist.State
		var otherBtn ui.Element
		entries := ui.NewSignalFunc([]reorderlist.Item{
			{ID: "a", Title: "Alpha"},
			{ID: "b", Title: "Beta"},
		}, nil)
		tt := testkit.New(t, func() {
			ui.Column().Children(func() {
				otherBtn = ui.Button("ExternalAfterReorder")
				reorderlist.List(&state, entries, reorderlist.Options{
					Compact: true,
					OnReorder: func(m reorderlist.Move) {
						entries.Set(reorderlist.MoveSlice(entries.Peek(), m.From, m.To))
						if otherBtn.Valid() {
							otherBtn.Focus()
						}
					},
				})
			})
		}, testkit.WithSize(360, 240), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		state.FocusHandle("a")
		tt.Frame()
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		tt.Frame()

		if entries.Peek()[0].ID != "b" || entries.Peek()[1].ID != "a" {
			t.Fatalf("keyboard move not adopted: %+v", entries.Peek())
		}
		otherAcc, ok := tt.AccessByRole(ui.RoleButton, "ExternalAfterReorder")
		if !ok {
			t.Fatal("missing ExternalAfterReorder button")
		}
		if !otherAcc.Focused {
			gripA, _ := tt.AccessByRole(ui.RoleButton, "Alpha, item 2 of 2")
			t.Fatalf("post-reorder focus restoration stole focus from external control focused in OnReorder: otherFocused=%v alphaFocused=%v",
				otherAcc.Focused, gripA.Focused)
		}
	})
}

func TestGroupsAsyncSelectedIDPendingDoesNotCorruptLayout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var state reorderlist.State
		groups := ui.NewSignalFunc([]reorderlist.Group{
			{ID: "g1", Title: "One", Items: []reorderlist.Item{{ID: "a1", Title: "A1"}, {ID: "a2", Title: "A2"}}},
			{ID: "g2", Title: "Two", Items: []reorderlist.Item{{ID: "b1", Title: "B1"}, {ID: "b2", Title: "B2"}}},
		}, nil)
		ready := make(chan struct{})
		tt := testkit.New(t, func() {
			asyncSel := ui.NewAsync(func() int { return 1 }, func(ctx context.Context, _ int) (string, error) {
				select {
				case <-ready:
					return "a1", nil
				case <-ctx.Done():
					return "", ctx.Err()
				}
			})
			reorderlist.Groups(&state, groups, reorderlist.GroupOptions{
				List: reorderlist.Options{
					Compact:    true,
					SelectedID: asyncSel.Get,
				},
				OnMove: func(m reorderlist.GroupMove) {
					groups.Set(reorderlist.ApplyGroupMove(groups.Peek(), m))
				},
			})
		}, testkit.WithSize(400, 340))
		tt.SetLocale("en")
		synctest.Wait()
		tt.Frame()
		if !tt.HasText("B2") {
			t.Fatal("initial grouped list did not render")
		}

		// While SelectedID has not landed its first value (notReady), shrink groups from
		// 2 groups (6 flat rows) to 1 group (2 flat rows). The watch sample must abort
		// before mutating st.groupLayout so rendered items stay consistent with layout.
		groups.Set([]reorderlist.Group{
			{ID: "g1", Title: "One", Items: []reorderlist.Item{{ID: "a1", Title: "A1"}}},
		})
		synctest.Wait()
		tt.Frame()

		// Pressing and dragging B2 (still rendered at flat index 5) while SelectedID is
		// pending must not encounter a mutated 2-row st.groupLayout.
		gx, gy, _ := gripCenter(t, tt, "B2", 4, 4)
		_, gyA1, _ := gripCenter(t, tt, "A1", 1, 4)
		tt.Press(ui.Point{X: gx, Y: gy}, 0)
		tt.MoveTo(ui.Point{X: gx, Y: gyA1})
		if !state.Dragging() || state.TargetDisallowed() || state.TargetIndex() != 1 {
			t.Fatalf("corrupted groupLayout broke drag preview while async SelectedID was pending: dragging=%v disallowed=%v target=%d",
				state.Dragging(), state.TargetDisallowed(), state.TargetIndex())
		}
		tt.Key(0, ui.KeyEscape)
		tt.Release(ui.Point{X: gx, Y: gyA1})

		close(ready)
		synctest.Wait()
		tt.Frame()
		if tt.HasText("B2") || !tt.HasText("A1") {
			t.Fatalf("groups did not reconcile after async SelectedID resolved: texts=%v", tt.Texts())
		}
	})
}

func TestListTranslatedAndRowHeightChangedMidDragReprojectsPreview(t *testing.T) {
	t.Run("list-translated-down", func(t *testing.T) {
		var state reorderlist.State
		topSpace := ui.NewSignal[float32](0)
		var moves []reorderlist.Move
		tt := testkit.New(t, func() {
			ui.Column().Style(s.Size(s.Fill)).Children(func() {
				ui.Box().Style(s.Dynamic(func() s.Attr { return s.Height(topSpace.Get()) }))
				reorderlist.List(&state, []reorderlist.Item{
					{ID: "a", Title: "Alpha"},
					{ID: "b", Title: "Beta"},
					{ID: "c", Title: "Gamma"},
					{ID: "d", Title: "Delta"},
				}, reorderlist.Options{
					Compact:   true,
					OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
				})
			})
		}, testkit.WithSize(450, 600), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		gxA, gyA, _ := gripCenter(t, tt, "Alpha", 1, 4)
		_, gyB, _ := gripCenter(t, tt, "Beta", 2, 4)
		_, gyD, _ := gripCenter(t, tt, "Delta", 4, 4)
		step := gyB - gyA

		tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
		tt.MoveTo(ui.Point{X: gxA, Y: gyD})
		if state.TargetIndex() != 3 {
			t.Fatalf("initial target = %d, want 3", state.TargetIndex())
		}
		liftedBefore := tt.MustFind("Alpha")

		// Translate the list downward by exactly one row while keeping pointer stationary.
		topSpace.Set(step)
		tt.Frame()
		tt.Frame()

		if state.TargetIndex() != 2 {
			t.Fatalf("preview target did not reproject after list translation: got %d, want 2", state.TargetIndex())
		}
		liftedAfter := tt.MustFind("Alpha")
		diffY := liftedAfter.Y - liftedBefore.Y
		if diffY < 0 {
			diffY = -diffY
		}
		if diffY > 2 {
			t.Fatalf("lifted row drifted away from stationary pointer after translation: before=%.1f after=%.1f",
				liftedBefore.Y, liftedAfter.Y)
		}

		tt.Release(ui.Point{X: gxA, Y: gyD})
		tt.Frame()
		if len(moves) != 1 || moves[0].To != 2 {
			t.Fatalf("committed move %+v did not match reprojected preview target 2", moves)
		}
	})

	t.Run("bounded-row-height-changed", func(t *testing.T) {
		var state reorderlist.State
		tallBeta := ui.NewSignal(false)
		var moves []reorderlist.Move
		tt := testkit.New(t, func() {
			reorderlist.List(&state, []reorderlist.Item{
				{ID: "a", Title: "Alpha"},
				{
					ID:    "b",
					Title: "Beta",
					Body: func() {
						ui.Column().Style(s.Dynamic(func() s.Attr {
							if tallBeta.Get() {
								return s.Height(140)
							}
							return s.Height(20)
						})).Children(func() { ui.Text("Beta") })
					},
				},
				{ID: "c", Title: "Gamma"},
				{ID: "d", Title: "Delta"},
			}, reorderlist.Options{
				Height:    320,
				OnReorder: func(m reorderlist.Move) { moves = append(moves, m) },
			})
		}, testkit.WithSize(450, 400), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		gxA, gyA, _ := gripCenter(t, tt, "Alpha", 1, 4)
		_, gyD, _ := gripCenter(t, tt, "Delta", 4, 4)
		tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
		tt.MoveTo(ui.Point{X: gxA, Y: gyD})
		if state.TargetIndex() != 3 {
			t.Fatalf("initial target = %d, want 3", state.TargetIndex())
		}

		// Grow Beta inside the fixed-height bounded list without changing list size or IDs.
		tallBeta.Set(true)
		tt.Frame()
		tt.Frame()

		previewTarget := state.TargetIndex()
		if previewTarget == 3 {
			t.Fatalf("preview target stayed stale at 3 after Beta grew inside fixed-height list")
		}
		tt.Release(ui.Point{X: gxA, Y: gyD})
		tt.Frame()
		if previewTarget == 0 {
			if len(moves) != 0 {
				t.Fatalf("release committed %+v despite preview target 0", moves)
			}
		} else if len(moves) != 1 || moves[0].To != previewTarget {
			t.Fatalf("committed move %+v did not match reprojected preview target %d", moves, previewTarget)
		}
	})
}

func TestInvalidIDFallbackPressAcrossSourceSwapDoesNotSelectReplacement(t *testing.T) {
	items := ui.NewSignalFunc([]reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "", Title: "Broken"},
	}, nil)
	var selected []string
	var state reorderlist.State
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{
			OnSelect: func(id string) { selected = append(selected, id) },
		})
	}, testkit.WithSize(400, 240))
	tt.Frame()

	alphaRect := tt.MustFind("Alpha")
	pt := testkit.RectCenter(alphaRect)
	tt.Press(pt, 0)

	// Swap source while pointer is held down under invalid-ID index-key fallback.
	items.Set([]reorderlist.Item{
		{ID: "c", Title: "Charlie"},
		{ID: "", Title: "Broken"},
	})
	tt.Frame()
	tt.Release(pt)
	tt.Frame()
	if len(selected) != 0 {
		t.Fatalf("releasing after source swap in invalid-ID fallback selected replacement: %v", selected)
	}

	// A fresh full click on the replacement row must still select it.
	charlieRect := tt.MustFind("Charlie")
	tt.ClickRect(charlieRect)
	if !slices.Equal(selected, []string{"c"}) {
		t.Fatalf("fresh click after swap selected %v, want [c]", selected)
	}
}

func TestLocalReducedMotionMidDragSnapsNeighborsImmediately(t *testing.T) {
	var state reorderlist.State
	localReduced := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		theme.WithReducedMotion(localReduced, func() {
			reorderlist.List(&state, []reorderlist.Item{
				{ID: "a", Title: "Alpha"},
				{ID: "b", Title: "Beta"},
				{ID: "c", Title: "Gamma"},
			}, reorderlist.Options{
				Compact:   true,
				OnReorder: func(reorderlist.Move) {},
			})
		})
	}, testkit.WithSize(360, 260))
	tt.SetLocale("en")
	tt.Frame()

	beforeA := tt.MustFind("Alpha")
	gxA, gyA, _ := gripCenter(t, tt, "Alpha", 1, 3)
	_, gyC, _ := gripCenter(t, tt, "Gamma", 3, 3)

	tt.Press(ui.Point{X: gxA, Y: gyA}, 0)
	tt.MoveTo(ui.Point{X: gxA, Y: gyC})
	if !state.Dragging() || state.TargetIndex() != 2 {
		t.Fatalf("drag did not lift to slot 2: dragging=%v target=%d", state.Dragging(), state.TargetIndex())
	}
	// Beta should still be mid-spring on the first frame after crossing.
	midB := tt.MustFind("Beta")
	if midB.Y <= beforeA.Y+2 {
		t.Fatalf("expected Beta to be mid-spring before toggling reduced motion: beforeA=%.1f midB=%.1f", beforeA.Y, midB.Y)
	}

	// Toggle local reduced motion on while keeping pointer stationary and list size unchanged.
	localReduced.Set(true)
	tt.Frame()
	snappedB := tt.MustFind("Beta")
	if !state.Dragging() {
		t.Fatal("toggling local reduced motion unexpectedly canceled drag")
	}
	if snappedB.Y > beforeA.Y+1.5 || snappedB.Y < beforeA.Y-1.5 {
		t.Fatalf("Beta did not snap immediately to displaced slot on local reduced motion: beforeA=%.1f snappedB=%.1f",
			beforeA.Y, snappedB.Y)
	}
	tt.Frame()
	if tt.Animating() {
		t.Fatal("neighbor spring kept animating after local reduced motion toggled on mid-drag")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Release(ui.Point{X: gxA, Y: gyC})
}

func TestListItemSelectableMatchesSelectionConfiguration(t *testing.T) {
	items := []reorderlist.Item{
		{ID: "a", Title: "Alpha"},
		{ID: "b", Title: "Beta"},
	}
	cases := []struct {
		name           string
		opts           reorderlist.Options
		wantSelectable bool
		wantSelected   []bool
	}{
		{
			name:           "display-only",
			opts:           reorderlist.Options{},
			wantSelectable: false,
			wantSelected:   []bool{false, false},
		},
		{
			name:           "reorder-only",
			opts:           reorderlist.Options{OnReorder: func(reorderlist.Move) {}},
			wantSelectable: false,
			wantSelected:   []bool{false, false},
		},
		{
			name:           "on-select-callback",
			opts:           reorderlist.Options{OnSelect: func(string) {}},
			wantSelectable: true,
			wantSelected:   []bool{false, false},
		},
		{
			name:           "host-selected-id",
			opts:           reorderlist.Options{SelectedID: prop.Str("a")},
			wantSelectable: true,
			wantSelected:   []bool{true, false},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := testkit.New(t, func() {
				reorderlist.List(nil, items, tc.opts)
			}, testkit.WithSize(360, 200))
			tt.Frame()
			var rows []ui.AccessInfo
			for _, node := range tt.AccessAll() {
				if node.Role == ui.RoleListItem {
					rows = append(rows, node)
				}
			}
			if len(rows) != 2 {
				t.Fatalf("got %d RoleListItem nodes, want 2", len(rows))
			}
			for i, r := range rows {
				if r.Selectable != tc.wantSelectable || r.Selected != tc.wantSelected[i] {
					t.Fatalf("row %d access = (selectable:%v selected:%v), want (selectable:%v selected:%v)",
						i, r.Selectable, r.Selected, tc.wantSelectable, tc.wantSelected[i])
				}
			}
		})
	}
}

func TestListRebuildDuringDragReleasesState(t *testing.T) {
	var state reorderlist.State
	rebuilt := ui.NewSignal(false)
	var moves []reorderlist.Move
	tt := testkit.New(t, func() {
		ui.DynamicOn(rebuilt.Get, func(next bool) {
			items := []reorderlist.Item{{ID: "a", Title: "Alpha", Disabled: next}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}
			reorderlist.List(&state, items, reorderlist.Options{OnReorder: func(m reorderlist.Move) { moves = append(moves, m) }})
		})
	}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
	end := ui.Point{X: x, Y: y + 60}
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.MoveTo(end)
	if !state.Dragging() {
		t.Fatal("drag did not start")
	}
	rebuilt.Set(true)
	tt.Frame()
	tt.Release(end)
	state.FocusHandle("b")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Advance(200 * time.Millisecond)
	if len(moves) != 1 || moves[0] != (reorderlist.Move{ID: "b", From: 1, To: 2}) {
		t.Fatalf("moves after rebuild = %+v", moves)
	}
}

func TestListTranslationBeforeLiftDoesNotDrag(t *testing.T) {
	var state reorderlist.State
	top := ui.NewSignal[float32](48)
	moves := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.PaddingTop(top)).Children(func() {
			reorderlist.List(&state, []reorderlist.Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}, {ID: "c", Title: "Gamma"}}, reorderlist.Options{OnReorder: func(reorderlist.Move) { moves++ }})
		})
	}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	x, y, _ := gripCenter(t, tt, "Alpha", 1, 3)
	tt.Press(ui.Point{X: x, Y: y}, 0)
	top.Set(0)
	tt.Frame()
	end := ui.Point{X: x + 1, Y: y}
	tt.MoveTo(end)
	lifted := state.Dragging()
	tt.Release(end)
	tt.Advance(200 * time.Millisecond)
	if lifted || moves != 0 {
		t.Fatalf("layout shift lifted=%v moves=%d", lifted, moves)
	}
}

func TestListKeyboardCommitRespectsHostRequests(t *testing.T) {
	var state reorderlist.State
	rows := make([]reorderlist.Item, 12)
	for i := range rows {
		id := fmt.Sprintf("Row %d", i)
		rows[i] = reorderlist.Item{ID: id, Title: id}
	}
	items := ui.NewSignalFunc(rows, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{Height: 144, OnReorder: func(m reorderlist.Move) {
			items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			state.FocusHandle("Row 2")
			state.Reveal("Row 11")
		}})
	}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	state.FocusHandle("Row 0")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Advance(250 * time.Millisecond)
	if items.Peek()[1].ID != "Row 0" {
		t.Fatal("keyboard move failed")
	}
	if !tt.Focused("Row 2, item 3 of 12") {
		t.Error("explicit focus request lost")
	}
	if last, ok := tt.Find("Row 11"); !ok || last.Y >= 144 {
		t.Errorf("explicit reveal lost: last row %v", last)
	}
}

func TestListKeyboardCommitCanCancelReveal(t *testing.T) {
	var state reorderlist.State
	rows := make([]reorderlist.Item, 10)
	for i := range rows {
		id := fmt.Sprintf("Row %d", i)
		rows[i] = reorderlist.Item{ID: id, Title: id}
	}
	items := ui.NewSignalFunc(rows, nil)
	tt := testkit.New(t, func() {
		reorderlist.List(&state, items, reorderlist.Options{Height: 200, OnReorder: func(m reorderlist.Move) {
			items.Set(reorderlist.MoveSlice(items.Peek(), m.From, m.To))
			state.Reveal("")
		}})
	}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
	state.FocusHandle("Row 0")
	tt.Frame()
	tt.Key(0, ui.KeyEnd)
	tt.Advance(800 * time.Millisecond)
	if items.Peek()[9].ID != "Row 0" {
		t.Fatal("keyboard move failed")
	}
	if row, ok := tt.Find("Row 0"); !ok || row.Y < 200 {
		t.Fatalf("automatic reveal overrode cancellation: %v", row)
	}
}

func TestMoveKeepsRequestedHandleVisible(t *testing.T) {
	var st reorderlist.State
	rows := make([]reorderlist.Item, 10)
	for i := range rows {
		id := fmt.Sprintf("Row %d", i)
		rows[i] = reorderlist.Item{ID: id, Title: id}
	}
	src := ui.NewSignalFunc(rows, nil)
	moves := 0
	h := testkit.New(t, func() {
		reorderlist.List(&st, src, reorderlist.Options{
			Height: 180,
			OnReorder: func(m reorderlist.Move) {
				moves++
				src.Set(reorderlist.MoveSlice(src.Peek(), m.From, m.To))
				// Keep focus at the top.
				st.FocusHandle("Row 1")
			},
		})
	}, testkit.WithSize(420, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	st.FocusHandle("Row 0")
	h.Frame()
	h.Key(0, ui.KeyEnd)
	h.Advance(800 * time.Millisecond)
	if moves != 1 || src.Peek()[9].ID != "Row 0" {
		t.Fatal("expected one move to the end")
	}
	a := h.MustAccessByRole(ui.RoleButton, "Row 1, item 1 of 10")
	if !a.Focused || a.Offscreen || a.Bounds.Empty() || a.Bounds.Y < 0 || a.Bounds.Y >= 180 {
		t.Fatalf("focused=%t offscreen=%t bounds=%v", a.Focused, a.Offscreen, a.Bounds)
	}
}
