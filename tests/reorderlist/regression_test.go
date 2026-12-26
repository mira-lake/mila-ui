package reorderlist_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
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
	h := testkit.New(t, func() {
		reorderlist.Grid(items, reorderlist.GridOptions{
			MinWidth:  120,
			Height:    56,
			OnReorder: func(reorderlist.Move) {},
		}).Style(s.Width(420), s.Height(200))
	}, testkit.WithSize(460, 260))
	h.Frame()

	r0, ok := h.Find("Old 00")
	if !ok {
		t.Fatal("missing Old 00")
	}
	h.Press(testkit.RectCenter(r0), 0)
	// Hold near bottom edge long enough to scroll source tile off-screen.
	h.MoveTo(ui.Point{X: r0.X + 20, Y: 192})
	for range 30 {
		h.Advance(32 * time.Millisecond)
	}
	if _, stillVisible := h.Find("Old 00"); stillVisible {
		// Floating overlay itself shows "Old 00"; update label and verify overlay reflects new label.
	}
	next := slices.Clone(items.Peek())
	next[0].Label = "Fresh 00"
	items.Set(next)
	h.Frame()
	if _, ok := h.Find("Fresh 00"); !ok {
		t.Fatal("floating overlay did not update label while source cell was off-screen")
	}
	h.Key(0, ui.KeyEscape)
	h.Release(ui.Point{X: r0.X + 20, Y: 192})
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
	_, gy1, _ := gripCenter(t, tt, "Beta", 2, 4)
	_, gy3, _ := gripCenter(t, tt, "Delta", 4, 4)
	tt.Press(ui.Point{X: gx, Y: gy0}, 0)
	tt.MoveTo(ui.Point{X: gx, Y: gy1})
	tt.Frame()
	imgAt1 := tt.SnapshotRGBA()
	tt.MoveTo(ui.Point{X: gx, Y: gy3})
	tt.Frame()
	imgAt3 := tt.SnapshotRGBA()
	tt.Release(ui.Point{X: gx, Y: gy3})

	// Moving target from slot 1 to slot 3 in reduced motion must repaint affected rows (including hairline dividers).
	diff := 0
	b := imgAt1.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if imgAt1.At(x, y) != imgAt3.At(x, y) {
				diff++
			}
		}
	}
	if diff == 0 {
		t.Fatal("dragging across targets in reduced motion produced zero pixel updates")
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
	state.FocusHandle("a")
	tt.Frame()
	tt.Key(0, ui.KeyDown)
	tt.Frame()
	// After advancing several frames, Alpha glides to slot 1 and releases its pre-move ordinal hold to "02".
	tt.Advance(500 * time.Millisecond)
	afterA, ok := tt.Find("Alpha")
	if !ok {
		t.Fatal("missing Alpha after keyboard move")
	}
	if afterA.Y <= beforeA.Y+10 {
		t.Fatalf("Alpha did not settle downward: before=%.1f after=%.1f", beforeA.Y, afterA.Y)
	}
	if entries.Peek()[1].ID != "a" {
		t.Fatalf("order = %+v", entries.Peek())
	}
}
