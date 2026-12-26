package reordercore

import (
	"slices"
	"testing"
	"time"
)

func TestReconcileCommitKeyboardUnmeasuredSiblingPreservesFocusAndAnnouncement(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect := Rect{X: 0, Y: 0, W: 240, H: 150}
	rowRects := []Rect{
		{X: 0, Y: 6, W: 240, H: 40},
		{X: 0, Y: 54, W: 240, H: 40},
		{}, // Unrelated sibling not yet measured.
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	for _, reduced := range []bool{false, true} {
		var idState IdentityState
		var drag DragState
		SyncItems(&idState, items, nil)

		ok := BeginKeyboardMove(
			&drag, items, 0, KeyMoveDown, nil, idState.ItemIDs,
			listRect, func(i int) Rect { return rowRects[i] },
			6, 8, reduced, false, nil, nil,
		)
		if !ok || drag.Commit == nil {
			t.Fatalf("reduced=%v: BeginKeyboardMove failed", reduced)
		}

		adopted := testItems(MoveSlice(items, 0, 1))
		drag.Commit.Phase = PhaseReady
		if !drag.TryDeliverCommit(drag.Commit, true, true, nil, func(Move) {
			SyncItems(&idState, adopted, nil)
		}) {
			t.Fatalf("reduced=%v: TryDeliverCommit failed", reduced)
		}

		rec := ReconcileCommit(&drag, &idState, adopted, true, reduced, nil, nil, 6, 8, false, nil, now, 150*time.Millisecond)
		if rec.Outcome != ReconcileAccepted || rec.MovedTo != 1 || rec.FocusID != "a" || !rec.Reveal {
			t.Fatalf("reduced=%v: ReconcileCommit = %+v, want Accepted with MovedTo=1 FocusID=a Reveal=true", reduced, rec)
		}
	}

	// Moving into a collapsed group makes the item disappear from visible rows: must exit cleanly.
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)
	BeginKeyboardMove(&drag, items, 0, KeyMoveDown, nil, idState.ItemIDs, listRect, func(i int) Rect { return rowRects[i] }, 6, 8, false, false, nil, nil)
	drag.Commit.Phase = PhaseDelivered
	hidden := testItems{{ID: "b"}, {ID: "c"}}
	rec := ReconcileCommit(&drag, &idState, hidden, true, false, nil, nil, 6, 8, false, nil, now, 150*time.Millisecond)
	if rec.Outcome != ReconcileDone || rec.MovedTo != -1 || rec.FocusID != "" {
		t.Fatalf("item hidden after move = %+v, want ReconcileDone", rec)
	}
}

func TestPrepareMovablePreservesEligibleAndShortInPlaceFilter(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	eligible := []bool{true, true, true}
	allowFirst := false
	got, anyM := PrepareMovable(nil, items, eligible, func(i int) bool {
		return i != 0 || allowFirst
	})
	if !anyM || !slices.Equal(got, []bool{false, true, true}) {
		t.Fatalf("first PrepareMovable = (%v, %v)", got, anyM)
	}
	if !slices.Equal(eligible, []bool{true, true, true}) {
		t.Fatalf("PrepareMovable mutated eligible slice: %v", eligible)
	}
	// Re-run with policy relaxed: reused eligible must still allow row 0.
	allowFirst = true
	got2, anyM2 := PrepareMovable(got, items, eligible, func(i int) bool {
		return i != 0 || allowFirst
	})
	if !anyM2 || !slices.Equal(got2, []bool{true, true, true}) {
		t.Fatalf("relaxed PrepareMovable = (%v, %v)", got2, anyM2)
	}

	// Short eligible sharing backing array with dst[:0] must not be wiped before read.
	buf := []bool{true, true, false}
	got3, anyM3 := PrepareMovable(buf[:0], items, buf[:2], nil)
	if !anyM3 || !slices.Equal(got3, []bool{true, true, false}) {
		t.Fatalf("short same-origin PrepareMovable = (%v, %v), want ([true true false], true)", got3, anyM3)
	}
}

func TestSyncItemsEmptyListValidityIsConsistent(t *testing.T) {
	var freshNil IdentityState
	if !SyncItems(&freshNil, nil, nil) || !freshNil.IDsValid {
		t.Fatalf("fresh nil ItemList IDsValid = %v, want true", freshNil.IDsValid)
	}

	var freshEmpty IdentityState
	if !SyncItems(&freshEmpty, testItems{}, nil) || !freshEmpty.IDsValid {
		t.Fatalf("fresh empty ItemList IDsValid = %v, want true", freshEmpty.IDsValid)
	}
	pruneCalls := 0
	if !SyncItems(&freshEmpty, testItems{}, func(map[string]struct{}, bool) { pruneCalls++ }) || pruneCalls != 0 {
		t.Fatalf("repeated empty sync unexpectedly triggered prune: calls=%d", pruneCalls)
	}

	var cleared IdentityState
	SyncItems(&cleared, testItems{{ID: "a"}}, nil)
	if !SyncItems(&cleared, testItems{}, nil) || !cleared.IDsValid {
		t.Fatalf("cleared empty ItemList IDsValid = %v, want true", cleared.IDsValid)
	}
}

func TestGroupIntentLiveMatchesResolveGroupMoveAndDeliverValidatesCommit(t *testing.T) {
	groups := testGroups{
		{ID: "A", Items: []ItemMeta{{ID: "a"}}},
		{ID: "B"},
		{ID: "C", Items: []ItemMeta{{ID: "c"}}},
	}
	layout := BuildGroupLayout(nil, groups)

	// Mutate live by removing A's only item: stale layout query 4->2 must be rejected.
	live := testGroups{
		{ID: "A"},
		{ID: "B"},
		{ID: "C", Items: []ItemMeta{{ID: "c"}}},
	}
	if intent, ok := GroupIntentLive(layout, live, 4, 2, nil); ok {
		t.Fatalf("stale layout produced invalid live intent %+v", intent)
	}

	// DeliverGroupMove rejects nil Commit or mismatched Move ID.
	var drag DragState
	delivered := 0
	if DeliverGroupMove(&drag, layout, groups, Move{ID: "c", From: 4, To: 1}, nil, func(GroupMove) { delivered++ }) {
		t.Fatal("DeliverGroupMove succeeded with nil Commit")
	}
	drag.Commit = &MoveCommit{Move: Move{ID: "other", From: 4, To: 1}, Phase: PhaseDelivered}
	if DeliverGroupMove(&drag, layout, groups, Move{ID: "c", From: 4, To: 1}, nil, func(GroupMove) { delivered++ }) {
		t.Fatal("DeliverGroupMove succeeded with mismatched Move")
	}
	if delivered != 0 {
		t.Fatalf("unexpected deliveries: %d", delivered)
	}
}

func TestCaptureRowSlotsZeroWidthShrinkAndOrderMismatch(t *testing.T) {
	items3 := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rects3 := uniformRowRects(3, 40, 6, 8)
	slots := CaptureRowSlots(nil, false, listRect, 3,
		func(i int) string { return items3[i].ID },
		func(i int) Rect { return rects3[i] },
		6, 8)
	if len(slots) != 3 {
		t.Fatalf("initial capture len=%d", len(slots))
	}

	// Zero-width list with different count must not return stale 3-slot slice.
	got := CaptureRowSlots(slots, true, Rect{}, 2,
		func(i int) string { return items3[i].ID },
		func(i int) Rect { return rects3[i] },
		6, 8)
	if len(got) != 0 {
		t.Fatalf("zero-width count change returned len=%d, want 0", len(got))
	}

	// Shrinking clears tail string references in the reused backing array.
	slots = CaptureRowSlots(nil, false, listRect, 3,
		func(i int) string { return items3[i].ID },
		func(i int) Rect { return rects3[i] },
		6, 8)
	backing := slots[:cap(slots)]
	shrunk := CaptureRowSlots(slots, true, listRect, 2,
		func(i int) string { return items3[i].ID },
		func(i int) Rect { return rects3[i] },
		6, 8)
	if len(shrunk) != 2 || backing[2].ID != "" {
		t.Fatalf("shrunk len=%d tail ID=%q, want 2 and empty", len(shrunk), backing[2].ID)
	}

	// Equal-length reordered items with an unmeasured row must not reuse old ID.
	slots = CaptureRowSlots(nil, false, listRect, 3,
		func(i int) string { return items3[i].ID },
		func(i int) Rect { return rects3[i] },
		6, 8)
	reordered := testItems{{ID: "c"}, {ID: "b"}, {ID: "a"}}
	gotReordered := CaptureRowSlots(slots, true, listRect, 3,
		func(i int) string { return reordered[i].ID },
		func(i int) Rect {
			if i == 0 {
				return Rect{}
			}
			return rects3[i]
		},
		6, 8)
	if len(gotReordered) != 0 {
		t.Fatalf("equal-length reorder reused stale unmeasured slot: %+v", gotReordered)
	}
}

func TestValidGroupIDsNilInputClearsSeen(t *testing.T) {
	seen := map[string]bool{"old": true}
	if !ValidGroupIDs(nil, seen) {
		t.Fatal("ValidGroupIDs(nil, seen) returned false")
	}
	if len(seen) != 0 {
		t.Fatalf("ValidGroupIDs(nil, seen) did not clear seen: %+v", seen)
	}
}

func TestPlanRowPosesInvalidTargetAndReducedBufferReuse(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	slots := []RowSlot{
		{ID: "a", X: 0, Y: 6, W: 200, H: 40},
		{ID: "b", X: 0, Y: 54, W: 200, H: 40},
		{ID: "c", X: 0, Y: 102, W: 200, H: 40},
	}
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var drag DragState
	drag.DragVisualY = 100

	for _, badTarget := range []int{-1, len(items)} {
		for _, reduced := range []bool{false, true} {
			frame := PlanRowPoses(&drag, nil, items, true, 2, badTarget, slots, 8, reduced, now)
			if frame.VisualActive || frame.LandingWell.Visible {
				t.Fatalf("badTarget=%d reduced=%v produced active visual frame: %+v", badTarget, reduced, frame)
			}
		}
	}

	// Reusing the same pose buffer from a long drag to a shorter drag in reduced motion must leave no stale row poses.
	buf := make([]RowPose, len(items))
	f1 := PlanRowPoses(&drag, buf, items, true, 0, 2, slots, 8, false, now)
	f2 := PlanRowPoses(&drag, f1.Poses, items, true, 0, 1, slots, 8, true, now)
	if f2.Poses[2] != (RowPose{}) {
		t.Fatalf("stale row pose remained in reduced buffer reuse: %+v", f2.Poses[2])
	}
}

func TestStepDragReleaseRecomputesLandingOnLayoutChangeAndReusesSlots(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(3, 40, 6, 8)
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)

	samples := make([]RowSample, 3)
	ptrY := float32(26)
	makeEnv := func() DragEnv {
		return DragEnv{
			CanReorder:     true,
			TopPad:         6,
			Gap:            8,
			ListBounds:     listRect,
			GestureIDs:     idState.ItemIDs,
			PollRow:        func(i int, _, _ bool) RowSample { return samples[i] },
			RowBounds:      func(i int) Rect { return rowRects[i] },
			PointerY:       func() float32 { return ptrY },
			RootHasPointer: func() bool { return true },
		}
	}

	// Drag item a to slot 2 (y=122).
	samples[0].Grip = SourceSample{Pressed: true}
	StepDrag(&drag, items, makeEnv())
	ptrY = 122
	samples[0].Grip = SourceSample{Pressed: true, Dragging: true, DY: 96}
	StepDrag(&drag, items, makeEnv())
	if drag.TargetIndex() != 2 {
		t.Fatalf("initial target = %d, want 2", drag.TargetIndex())
	}

	// Row b grows from 40 to 260 while pointer stays at y=122: slot 2 is now far below, so release must not commit 0->2.
	rowRects[1].H = 260
	rowRects[2].Y = 6 + 40 + 8 + 260 + 8
	listRect.H = rowRects[2].Y + 40
	samples[0].Grip = SourceSample{Ended: true}
	StepDrag(&drag, items, makeEnv())
	if drag.Commit != nil && drag.Commit.Move.To == 2 {
		t.Fatalf("release committed stale target 2 after row height changed: %+v", drag.Commit.Move)
	}

	// Non-commit release (same-slot drop) preserves reusable slot capacity.
	drag.ResetAll()
	listRect, rowRects = uniformRowRects(3, 40, 6, 8)
	ptrY = 26
	samples[0].Grip = SourceSample{Pressed: true}
	StepDrag(&drag, items, makeEnv())
	origCap := cap(drag.Slots)
	samples[0].Grip = SourceSample{Ended: true}
	StepDrag(&drag, items, makeEnv())
	if cap(drag.Slots) < origCap || len(drag.Slots) != 0 {
		t.Fatalf("non-commit release discarded slot capacity: len=%d cap=%d want cap>=%d", len(drag.Slots), cap(drag.Slots), origCap)
	}
}

func TestDirectSourceSkipsFullTablePollingAndHandlesCancelAndSwitch(t *testing.T) {
	const count = 10000
	items := make(testItems, count)
	for i := range count {
		items[i] = ItemMeta{ID: string(rune('a'+(i%26))) + "-" + string(rune('0'+(i/26)%10)) + string(rune('0'+(i/260)%10)) + string(rune('0'+(i/2600)%10))}
	}
	listRect := Rect{X: 0, Y: 0, W: 240, H: float32(count * 48)}
	rowBounds := func(i int) Rect {
		return Rect{X: 0, Y: 6 + float32(i)*48, W: 240, H: 40}
	}

	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)

	pollCalls := 0
	ptrY := 6 + float32(count-1)*48 + 20
	step := func(srcIdx int, sm SourceSample, esc bool) DragStepResult {
		return StepDrag(&drag, items, DragEnv{
			CanReorder:     true,
			DirectSource:   true,
			SourceIndex:    srcIdx,
			SourceSample:   sm,
			TopPad:         6,
			Gap:            8,
			ListBounds:     listRect,
			GestureIDs:     idState.ItemIDs,
			PollRow:        func(int, bool, bool) RowSample { pollCalls++; return RowSample{} },
			RowBounds:      rowBounds,
			EscapePressed:  func() bool { return esc },
			PointerY:       func() float32 { return ptrY },
			RootHasPointer: func() bool { return true },
		})
	}

	// Press last row, drag up one row: PollRow must never be invoked.
	step(count-1, SourceSample{Pressed: true}, false)
	ptrY -= 48
	step(count-1, SourceSample{Pressed: true, Dragging: true, DY: -48}, false)
	if pollCalls != 0 {
		t.Fatalf("DirectSource invoked PollRow %d times, want 0", pollCalls)
	}
	if !drag.Dragging() || drag.TargetIndex() != count-2 {
		t.Fatalf("DirectSource drag state = dragging:%v target:%d, want true and %d", drag.Dragging(), drag.TargetIndex(), count-2)
	}

	// Unrelated source release must not end active press.
	step(0, SourceSample{Ended: true}, false)
	if drag.PressID == "" {
		t.Fatal("unrelated source event ended active drag")
	}

	// Escape cancels while held; releasing active source clears cleanly.
	step(count-1, SourceSample{Pressed: true, Dragging: true}, true)
	if drag.Dragging() || !drag.Canceled {
		t.Fatalf("Escape cancel failed: dragging=%v canceled=%v", drag.Dragging(), drag.Canceled)
	}
	step(count-1, SourceSample{Ended: true}, false)
	if drag.PressID != "" || drag.Canceled {
		t.Fatalf("release after cancel did not reset: %+v", drag)
	}
}

func TestNormalizeTargetDistinguishesPrecedingTailFromEmptyAndCollapsedHeaders(t *testing.T) {
	groups := testGroups{
		{ID: "A", Title: "A", Items: []ItemMeta{{ID: "a"}}},
		{ID: "B", Title: "B", RejectIncoming: true},
		{ID: "D", Title: "D"},
		{ID: "C", Title: "C", Items: []ItemMeta{{ID: "c"}}},
	}
	layout := BuildGroupLayout(nil, groups)
	// Flat rows: [hdrA(0), a(1), hdrB(2), hdrD(3), hdrC(4), c(5)].
	_, slotsRects := uniformRowRects(len(layout.Rows), 40, 6, 8)
	slots := make([]RowSlot, len(layout.Rows))
	for i, r := range slotsRects {
		slots[i] = RowSlot{ID: layout.Rows[i].ID, X: r.X, Y: r.Y, W: r.W, H: r.H}
	}

	// Dragging c(5) upward:
	// - Above hdrB splitY (midPrev=(54+102)/2=78, splitY=(78+102)/2=90): keeps rawSlot=2 (A tail).
	if got := layout.NormalizeTarget(slots, 5, 2, 82); got != 2 {
		t.Fatalf("dragTop above empty header B = %d, want 2 (A tail)", got)
	}
	// - Onto hdrB (>= splitY=90): enters B (slot 3).
	if got := layout.NormalizeTarget(slots, 5, 2, 98); got != 3 {
		t.Fatalf("dragTop onto empty header B = %d, want 3 (enter B)", got)
	}
	// - Onto consecutive empty header D: enters D (slot 4).
	if got := layout.NormalizeTarget(slots, 5, 3, 146); got != 4 {
		t.Fatalf("dragTop onto empty header D = %d, want 4 (enter D)", got)
	}
	// - Onto leading header A (slot 0): always enters A (slot 1).
	if got := layout.NormalizeTarget(slots, 5, 0, 6); got != 1 {
		t.Fatalf("dragTop onto leading header A = %d, want 1", got)
	}
}

func TestReconcileCommitUnmeasuredRowSkipsSpuriousFLIPResidual(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	listRect := Rect{X: 0, Y: 0, W: 240, H: 400}
	// Rows a(200), b(56), c(56), d(unmeasured 0): CaptureRowSlots drops slots,
	// while CaptureRowVisualYs still records {a, b, c}.
	rowRects := []Rect{
		{X: 0, Y: 6, W: 240, H: 200},
		{X: 0, Y: 214, W: 240, H: 56},
		{X: 0, Y: 278, W: 240, H: 56},
		{},
	}
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if !BeginKeyboardMove(&drag, items, 0, KeyMoveDown, nil, idState.ItemIDs, listRect, func(i int) Rect { return rowRects[i] }, 6, 8, false, false, nil, nil) {
		t.Fatal("BeginKeyboardMove failed")
	}
	adopted := testItems(MoveSlice(items, 0, 1))
	drag.Commit.Phase = PhaseReady
	drag.TryDeliverCommit(drag.Commit, true, true, nil, func(Move) {
		SyncItems(&idState, adopted, nil)
	})
	rec := ReconcileCommit(&drag, &idState, adopted, true, false, nil, nil, 6, 8, false, nil, now, 150*time.Millisecond)
	if rec.Outcome != ReconcileAccepted || rec.FocusID != "a" || !rec.Reveal {
		t.Fatalf("ReconcileCommit = %+v, want Accepted with focus and reveal", rec)
	}
	if _, spurious := drag.Settles["c"]; spurious {
		t.Fatalf("unchanged row c received spurious FLIP residual with incomplete slots: %+v", drag.Settles)
	}
}
