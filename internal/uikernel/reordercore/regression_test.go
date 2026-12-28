package reordercore

import (
	"fmt"
	"slices"
	"testing"
	"time"
	"unsafe"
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

func TestLiftClearsOtherRowSettlesAndDropGlow(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	if !BeginKeyboardMove(&drag, items, 0, KeyMoveDown, nil, idState.ItemIDs, listRect,
		func(i int) Rect { return rowRects[i] }, 6, 8, false, false, nil, nil) {
		t.Fatal("BeginKeyboardMove failed")
	}
	adopted := testItems(MoveSlice(items, 0, 1)) // ["b", "a", "c"]
	drag.Commit.Phase = PhaseReady
	drag.TryDeliverCommit(drag.Commit, true, true, nil, func(Move) {
		SyncItems(&idState, adopted, nil)
	})
	rec := ReconcileCommit(&drag, &idState, adopted, true, false, nil, nil, 6, 8, false, nil, now, 260*time.Millisecond)
	if rec.Outcome != ReconcileAccepted || len(drag.Settles) < 2 || drag.DropGlowID != "a" || drag.DropGlowUntil.IsZero() {
		t.Fatalf("initial keyboard reconcile = %+v settles=%+v glow=(%q, %v)", rec, drag.Settles, drag.DropGlowID, drag.DropGlowUntil)
	}

	// Interrupt before the first move's settles finish: press and lift row 1 ("a").
	ptrY := float32(74)
	step := func(sm SourceSample, esc bool) DragStepResult {
		return StepDrag(&drag, adopted, DragEnv{
			CanReorder:     true,
			DirectSource:   true,
			SourceIndex:    1,
			SourceSample:   sm,
			TopPad:         6,
			Gap:            8,
			ListBounds:     listRect,
			GestureIDs:     idState.ItemIDs,
			RowBounds:      func(i int) Rect { return rowRects[i] },
			EscapePressed:  func() bool { return esc },
			PointerY:       func() float32 { return ptrY },
			RootHasPointer: func() bool { return true },
		})
	}

	step(SourceSample{Pressed: true}, false)
	ptrY = 120
	step(SourceSample{Pressed: true, Dragging: true, DY: 46}, false)
	if !drag.Dragging() {
		t.Fatal("drag did not lift")
	}
	if len(drag.Settles) != 0 || drag.DropGlowID != "" || !drag.DropGlowUntil.IsZero() {
		t.Fatalf("Lift left stale settle/glow state: settles=%+v glow=(%q, %v)", drag.Settles, drag.DropGlowID, drag.DropGlowUntil)
	}

	// Cancel with Escape: only "a" should settle home, never replaying "b".
	res := step(SourceSample{Pressed: true, Dragging: true}, true)
	frame := PlanRowPoses(&drag, nil, adopted, res.VisualActive, res.ActiveIdx, res.TargetIdx, res.ActiveSlots, 8, false, now.Add(16*time.Millisecond))
	if frame.Poses[0].Kind == PoseTranslate && frame.Poses[0].OffsetY != 0 {
		t.Fatalf("sibling b replayed stale FLIP residual after cancel: %+v", frame.Poses[0])
	}
	if ord := drag.DisplayOrdinal("b", 1, false, false); ord != 1 {
		t.Fatalf("sibling b DisplayOrdinal flashed back to %d, want 1", ord)
	}
}

func TestDirectSourceUnrelatedEventPreservesCanceledPress(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)

	newDriver := func() (*IdentityState, *DragState, func(canReorder, scrollChanged bool, gestureIDs []string, srcIdx int, fromSurface bool, sm SourceSample, esc bool) DragStepResult) {
		var idState IdentityState
		var drag DragState
		SyncItems(&idState, items, nil)
		ptrY := float32(74)
		step := func(canReorder, scrollChanged bool, gestureIDs []string, srcIdx int, fromSurface bool, sm SourceSample, esc bool) DragStepResult {
			return StepDrag(&drag, items, DragEnv{
				CanReorder:        canReorder,
				AllowSurface:      true,
				ScrollChanged:     scrollChanged,
				DirectSource:      true,
				SourceIndex:       srcIdx,
				SourceFromSurface: fromSurface,
				SourceSample:      sm,
				TopPad:            6,
				Gap:               8,
				ListBounds:        listRect,
				GestureIDs:        gestureIDs,
				RowBounds:         func(i int) Rect { return rowRects[i] },
				EscapePressed:     func() bool { return esc },
				PointerY:          func() float32 { return ptrY },
				RootHasPointer:    func() bool { return true },
			})
		}
		return &idState, &drag, step
	}

	t.Run("after-escape", func(t *testing.T) {
		idState, drag, step := newDriver()
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
		if !drag.Dragging() {
			t.Fatal("drag did not lift")
		}
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true}, true)
		if !drag.Canceled || drag.PressID != "a" {
			t.Fatalf("Escape cancel failed: press=%q canceled=%v", drag.PressID, drag.Canceled)
		}
		// Unrelated row and unrelated surface events must not reset the canceled press.
		step(true, false, idState.ItemIDs, 1, false, SourceSample{Ended: true}, false)
		step(true, false, idState.ItemIDs, 0, true, SourceSample{Ended: true}, false)
		if drag.PressID != "a" || !drag.Canceled {
			t.Fatalf("unrelated direct source reset canceled press: press=%q canceled=%v", drag.PressID, drag.Canceled)
		}
		// Continuing to move the still-held row 0 must NOT resurrect the drag.
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
		if drag.Dragging() || !drag.Canceled || drag.PressID != "a" {
			t.Fatalf("canceled drag resurrected while held: dragging=%v canceled=%v press=%q", drag.Dragging(), drag.Canceled, drag.PressID)
		}
		// Releasing row 0 resets cleanly.
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Ended: true}, false)
		if drag.PressID != "" || drag.Canceled {
			t.Fatalf("release did not reset: press=%q canceled=%v", drag.PressID, drag.Canceled)
		}
	})

	t.Run("invalidated-by-scroll-on-unrelated-event", func(t *testing.T) {
		idState, drag, step := newDriver()
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
		res := step(true, true, idState.ItemIDs, 1, false, SourceSample{}, false)
		if drag.PressID != "a" || !drag.Canceled || drag.Lifted || !res.ClearTrackedScroll {
			t.Fatalf("invalidation via unrelated event misbehaved: press=%q canceled=%v lifted=%v res=%+v",
				drag.PressID, drag.Canceled, drag.Lifted, res)
		}
		// Row 0 still held cannot resurrect after scroll clears.
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
		if drag.Dragging() || !drag.Canceled {
			t.Fatalf("invalidated drag resurrected: dragging=%v canceled=%v", drag.Dragging(), drag.Canceled)
		}
	})

	t.Run("unavailable-unrelated-event", func(t *testing.T) {
		idState, drag, step := newDriver()
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
		// List becomes unavailable and receives an unrelated direct event.
		step(false, false, idState.ItemIDs, 1, false, SourceSample{}, false)
		if drag.PressID != "a" || !drag.Canceled || drag.Lifted {
			t.Fatalf("unavailable unrelated event reset active press: press=%q canceled=%v lifted=%v",
				drag.PressID, drag.Canceled, drag.Lifted)
		}
		// List becomes reorderable again while row 0 is still held: must not resurrect.
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
		if drag.Dragging() || !drag.Canceled {
			t.Fatalf("unavailable-canceled drag resurrected: dragging=%v canceled=%v", drag.Dragging(), drag.Canceled)
		}
	})

	t.Run("unavailable-removed-item-negative-source", func(t *testing.T) {
		idState, drag, step := newDriver()
		step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
		reducedItems := testItems{{ID: "b"}, {ID: "c"}}
		StepDrag(drag, reducedItems, DragEnv{
			CanReorder:   false,
			DirectSource: true,
			SourceIndex:  -1,
			SourceSample: SourceSample{Pressed: true},
		})
		if drag.PressID != "a" || !drag.Canceled {
			t.Fatalf("removed item held under !CanReorder did not stay canceled: press=%q canceled=%v", drag.PressID, drag.Canceled)
		}
		StepDrag(drag, reducedItems, DragEnv{
			CanReorder:   false,
			DirectSource: true,
			SourceIndex:  -1,
			SourceSample: SourceSample{Ended: true},
		})
		if drag.PressID != "" || drag.Canceled {
			t.Fatalf("removed item release under !CanReorder did not reset: press=%q canceled=%v", drag.PressID, drag.Canceled)
		}
	})

	t.Run("removed-item-unrelated-live-source", func(t *testing.T) {
		for _, canReorder := range []bool{true, false} {
			name := "reorderable"
			if !canReorder {
				name = "unavailable"
			}
			t.Run(name, func(t *testing.T) {
				idState, drag, step := newDriver()
				step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
				if !drag.Dragging() {
					t.Fatal("drag did not lift")
				}

				reducedItems := testItems{{ID: "b"}, {ID: "c"}}
				reducedIDs := []string{"b", "c"}
				reducedListRect, reducedRowRects := uniformRowRects(len(reducedItems), 40, 6, 8)
				stepReduced := func(srcIdx int, fromSurface bool, sm SourceSample) DragStepResult {
					return StepDrag(drag, reducedItems, DragEnv{
						CanReorder:        canReorder,
						AllowSurface:      true,
						DirectSource:      true,
						SourceIndex:       srcIdx,
						SourceFromSurface: fromSurface,
						SourceSample:      sm,
						TopPad:            6,
						Gap:               8,
						ListBounds:        reducedListRect,
						GestureIDs:        reducedIDs,
						RowBounds:         func(i int) Rect { return reducedRowRects[i] },
						PointerY:          func() float32 { return 74 },
						RootHasPointer:    func() bool { return true },
					})
				}

				// Unrelated live row events while active item "a" is absent must cancel, never reset.
				res := stepReduced(0, false, SourceSample{Ended: true})
				if drag.PressID != "a" || !drag.Canceled || drag.Lifted || !res.ClearTrackedScroll {
					t.Fatalf("live unrelated release reset removed press: press=%q canceled=%v lifted=%v res=%+v",
						drag.PressID, drag.Canceled, drag.Lifted, res)
				}
				stepReduced(0, false, SourceSample{})
				stepReduced(0, true, SourceSample{Ended: true})
				if drag.PressID != "a" || !drag.Canceled {
					t.Fatalf("subsequent unrelated live events reset removed press: press=%q canceled=%v", drag.PressID, drag.Canceled)
				}

				// Restoring "a" while still held must not resurrect the canceled drag.
				step(true, false, idState.ItemIDs, 0, false, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
				if drag.Dragging() || !drag.Canceled || drag.PressID != "a" {
					t.Fatalf("removed drag resurrected after item returned: dragging=%v canceled=%v press=%q",
						drag.Dragging(), drag.Canceled, drag.PressID)
				}

				// Releasing the original source resets cleanly.
				step(true, false, idState.ItemIDs, 0, false, SourceSample{Ended: true}, false)
				if drag.PressID != "" || drag.Canceled {
					t.Fatalf("release did not reset: press=%q canceled=%v", drag.PressID, drag.Canceled)
				}
			})
		}
	})

	t.Run("removed-item-mismatched-surface", func(t *testing.T) {
		for _, fromSurface := range []bool{false, true} {
			for _, canReorder := range []bool{true, false} {
				name := fmt.Sprintf("surface-%v-canReorder-%v", fromSurface, canReorder)
				t.Run(name, func(t *testing.T) {
					idState, drag, step := newDriver()
					step(true, false, idState.ItemIDs, 0, fromSurface, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
					if !drag.Dragging() {
						t.Fatal("drag did not lift")
					}

					reducedItems := testItems{{ID: "b"}, {ID: "c"}}
					reducedIDs := []string{"b", "c"}
					stepReduced := func(srcFromSurface bool, sm SourceSample) DragStepResult {
						return StepDrag(drag, reducedItems, DragEnv{
							CanReorder:        canReorder,
							AllowSurface:      true,
							DirectSource:      true,
							SourceIndex:       -1,
							SourceFromSurface: srcFromSurface,
							SourceSample:      sm,
							GestureIDs:        reducedIDs,
						})
					}

					// Opposite surface with SourceIndex=-1 must be treated as unrelated, never resetting.
					res := stepReduced(!fromSurface, SourceSample{Ended: true})
					if drag.PressID != "a" || !drag.Canceled || drag.Lifted || !res.ClearTrackedScroll {
						t.Fatalf("mismatched surface release reset removed press: press=%q canceled=%v lifted=%v res=%+v",
							drag.PressID, drag.Canceled, drag.Lifted, res)
					}
					stepReduced(!fromSurface, SourceSample{})
					if drag.PressID != "a" || !drag.Canceled {
						t.Fatalf("mismatched surface empty event reset removed press: press=%q canceled=%v", drag.PressID, drag.Canceled)
					}

					// Restoring "a" while still held on the originating surface must not resurrect.
					step(true, false, idState.ItemIDs, 0, fromSurface, SourceSample{Pressed: true, Dragging: true, DY: 48}, false)
					if drag.Dragging() || !drag.Canceled || drag.PressID != "a" {
						t.Fatalf("mismatched surface allowed drag resurrection: dragging=%v canceled=%v press=%q",
							drag.Dragging(), drag.Canceled, drag.PressID)
					}

					// Matching surface release while absent resets cleanly.
					stepReduced(fromSurface, SourceSample{Ended: true})
					if drag.PressID != "" || drag.Canceled {
						t.Fatalf("matching surface release did not reset: press=%q canceled=%v", drag.PressID, drag.Canceled)
					}
				})
			}
		}
	})
}

func TestStepDragAndPreviewIgnoreDeliveredCommit(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	ptrY := float32(122)
	envFor := func(curItems testItems, sm SourceSample) DragEnv {
		return DragEnv{
			CanReorder:     true,
			DirectSource:   true,
			SourceIndex:    0,
			SourceSample:   sm,
			TopPad:         6,
			Gap:            8,
			ListBounds:     listRect,
			GestureIDs:     idState.ItemIDs,
			RowBounds:      func(i int) Rect { return rowRects[i] },
			PointerY:       func() float32 { return ptrY },
			RootHasPointer: func() bool { return true },
		}
	}

	StepDrag(&drag, items, envFor(items, SourceSample{Pressed: true, Dragging: true, DY: 96}))
	StepDrag(&drag, items, envFor(items, SourceSample{Ended: true}))
	if drag.Commit == nil || drag.Commit.Move != (Move{ID: "a", From: 0, To: 2}) {
		t.Fatalf("drop commit = %+v", drag.Commit)
	}

	drag.Commit.Phase = PhaseReady
	drag.TryDeliverCommit(drag.Commit, true, true, nil, func(m Move) {
		items = MoveSlice(items, m.From, m.To) // ["b", "c", "a"]
		SyncItems(&idState, items, nil)
	})
	if drag.Commit.Phase != PhaseDelivered {
		t.Fatalf("commit phase = %v, want PhaseDelivered", drag.Commit.Phase)
	}

	// Stepping before ReconcileCommit must not report VisualActive or lift wrong row "b".
	res := StepDrag(&drag, items, envFor(items, SourceSample{}))
	if res.VisualActive || res.ActiveIdx != -1 || res.TargetIdx != -1 || res.ActiveSlots != nil {
		t.Fatalf("StepDrag reported VisualActive for PhaseDelivered commit: %+v", res)
	}
	frame := PlanRowPoses(&drag, nil, items, res.VisualActive, res.ActiveIdx, res.TargetIdx, res.ActiveSlots, 8, false, now)
	if frame.VisualActive || frame.LandingWell.Visible || frame.Poses[0].Lifted {
		t.Fatalf("PlanRowPoses lifted wrong row for PhaseDelivered commit: %+v", frame)
	}

	// PreviewVisualOrderMatching must ignore non-preview commits (e.g. Delivered/Keyboard)
	// and match StartSnapshot when an active lift exists.
	drag2 := DragState{
		Lifted:        true,
		FromIndex:     0,
		ToIndex:       2,
		StartSnapshot: []string{"a", "b", "c"},
		Commit: &MoveCommit{
			Phase:    PhaseDelivered,
			Snapshot: []string{"stale"},
		},
	}
	if active, from, to := drag2.PreviewVisualOrderMatching(3, []string{"a", "b", "c"}); !active || from != 0 || to != 2 {
		t.Fatalf("PreviewVisualOrderMatching used stale delivered commit snapshot: (%v, %d, %d)", active, from, to)
	}
}

func TestReconcileCommitClearsStaleSettlesAndSettleDeclined(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("keyboard-decline-clears-prior-settles", func(t *testing.T) {
		var idState IdentityState
		var drag DragState
		SyncItems(&idState, items, nil)

		BeginKeyboardMove(&drag, items, 0, KeyMoveDown, nil, idState.ItemIDs, listRect,
			func(i int) Rect { return rowRects[i] }, 6, 8, false, false, nil, nil)
		adopted := testItems(MoveSlice(items, 0, 1)) // ["b", "a", "c"]
		drag.Commit.Phase = PhaseReady
		drag.TryDeliverCommit(drag.Commit, true, true, nil, func(Move) {
			SyncItems(&idState, adopted, nil)
		})
		rec1 := ReconcileCommit(&drag, &idState, adopted, true, false, nil, nil, 6, 8, false, nil, now, 260*time.Millisecond)
		if rec1.Outcome != ReconcileAccepted || len(drag.Settles) < 2 {
			t.Fatalf("first move reconcile = %+v settles=%+v", rec1, drag.Settles)
		}

		// Second keyboard move is declined while move 1 settles are still pending.
		BeginKeyboardMove(&drag, adopted, 1, KeyMoveDown, nil, idState.ItemIDs, listRect,
			func(i int) Rect { return rowRects[i] }, 6, 8, false, false, nil, nil)
		drag.Commit.Phase = PhaseDelivered
		rec2 := ReconcileCommit(&drag, &idState, adopted, true, false, nil, nil, 6, 8, false, nil, now.Add(16*time.Millisecond), 260*time.Millisecond)
		if rec2.Outcome != ReconcileDeclined || len(drag.Settles) != 0 || drag.SettleDeclined {
			t.Fatalf("declined keyboard move left stale settles: rec=%+v settles=%+v declined=%v", rec2, drag.Settles, drag.SettleDeclined)
		}
	})

	t.Run("reduced-decline-and-done-clear-prior-settles", func(t *testing.T) {
		var idState IdentityState
		var drag DragState
		SyncItems(&idState, items, nil)
		drag.SetSettle("a", SettlePose{Residual: -48, FromOrd: 1, Primary: true, NeedBreak: true})
		drag.DropGlowID = "a"
		drag.DropGlowUntil = now.Add(200 * time.Millisecond)
		drag.Commit = &MoveCommit{
			Move:     Move{ID: "a", From: 0, To: 1},
			Phase:    PhaseDelivered,
			RowCount: len(items),
		}
		rec := ReconcileCommit(&drag, &idState, items, true, true, nil, nil, 6, 8, false, nil, now, 260*time.Millisecond)
		if rec.Outcome != ReconcileDeclined || len(drag.Settles) != 0 || drag.DropGlowID != "" || !drag.DropGlowUntil.IsZero() {
			t.Fatalf("reduced decline left stale settles/glow: rec=%+v settles=%+v glow=(%q,%v)", rec, drag.Settles, drag.DropGlowID, drag.DropGlowUntil)
		}

		// ReconcileDone (e.g. item disappeared into collapsed group) also clears stale settles.
		drag.SetSettle("b", SettlePose{Residual: 48, NeedBreak: true})
		drag.SettleDeclined = true
		drag.Commit = &MoveCommit{
			Move:     Move{ID: "a", From: 0, To: 1},
			Phase:    PhaseDelivered,
			RowCount: len(items),
		}
		recDone := ReconcileCommit(&drag, &idState, testItems{{ID: "b"}, {ID: "c"}}, true, false, nil, nil, 6, 8, false, nil, now, 260*time.Millisecond)
		if recDone.Outcome != ReconcileDone || len(drag.Settles) != 0 || drag.SettleDeclined {
			t.Fatalf("ReconcileDone left stale settles: rec=%+v settles=%+v declined=%v", recDone, drag.Settles, drag.SettleDeclined)
		}
	})

	t.Run("empty-settles-does-not-stick-settle-declined", func(t *testing.T) {
		var idState IdentityState
		var drag DragState
		SyncItems(&idState, items, nil)
		drag.Commit = &MoveCommit{
			Move:     Move{ID: "a", From: 0, To: 2},
			Phase:    PhaseDelivered,
			RowCount: len(items),
			VisualY:  6.2, // Within 0.5 DIP of slot 0 Y=6 -> no SettlePose added.
			Slots: []RowSlot{
				{ID: "a", Y: 6, H: 40},
				{ID: "b", Y: 54, H: 40},
				{ID: "c", Y: 102, H: 40},
			},
		}
		rec := ReconcileCommit(&drag, &idState, items, true, false, nil, nil, 6, 8, false, nil, now, 260*time.Millisecond)
		if rec.Outcome != ReconcileDeclined || !drag.SettleDeclined || len(drag.Settles) != 0 {
			t.Fatalf("expected declined with empty settles: rec=%+v declined=%v settles=%+v", rec, drag.SettleDeclined, drag.Settles)
		}
		// Frame 1 uses SpringDecline for returning neighbors and clears SettleDeclined.
		f1 := PlanRowPoses(&drag, nil, items, false, -1, -1, nil, 8, false, now)
		if f1.Poses[1].Spring != SpringDecline || drag.SettleDeclined {
			t.Fatalf("frame 1 spring=%v SettleDeclined=%v, want SpringDecline and false", f1.Poses[1].Spring, drag.SettleDeclined)
		}
		// Frame 2 returns to normal SpringNeighbor.
		f2 := PlanRowPoses(&drag, f1.Poses, items, false, -1, -1, nil, 8, false, now.Add(16*time.Millisecond))
		if f2.Poses[1].Spring != SpringNeighbor {
			t.Fatalf("frame 2 spring=%v, want SpringNeighbor", f2.Poses[1].Spring)
		}
	})
}

func TestDetectHostPermutationFLIPSkipsUnmeasuredRow(t *testing.T) {
	orig := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "d"}}
	listRect := Rect{X: 0, Y: 0, W: 240, H: 400}
	origBounds := []Rect{
		{X: 0, Y: 6, W: 240, H: 200},
		{X: 0, Y: 214, W: 240, H: 56},
		{X: 0, Y: 278, W: 240, H: 56},
		{X: 0, Y: 342, W: 240, H: 56},
	}
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, orig, nil)
	idState.RecordIdleOrder(listRect, len(orig), func(i int) Rect { return origBounds[i] })

	// Host swaps a and b, while row 1 ("a") has not yet been measured (zero Rect).
	permuted := testItems{{ID: "b"}, {ID: "a"}, {ID: "c"}, {ID: "d"}}
	SyncItems(&idState, permuted, nil)
	liveBounds := []Rect{origBounds[1], {}, origBounds[2], origBounds[3]}

	seeded := DetectHostPermutationFLIP(&drag, &idState, permuted, listRect,
		func(i int) Rect { return liveBounds[i] }, true, false, false, 6, 8, false, nil)
	if seeded || len(drag.Settles) != 0 || idState.LastIDs != nil {
		t.Fatalf("unmeasured row seeded spurious FLIP: seeded=%v settles=%+v lastIDs=%v", seeded, drag.Settles, idState.LastIDs)
	}
}

func TestDropGlowClearedWhenTargetRemovedOrInvalid(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("plan-row-poses-missing-target", func(t *testing.T) {
		var drag DragState
		drag.DropGlowID = "a"
		drag.DropGlowUntil = now.Add(260 * time.Millisecond)
		items := testItems{{ID: "b"}, {ID: "c"}}

		frame := PlanRowPoses(&drag, nil, items, false, -1, -1, nil, 8, false, now)
		if frame.DropGlowWait != 0 || drag.DropGlowID != "" || !drag.DropGlowUntil.IsZero() {
			t.Fatalf("missing drop-glow target retained wait/ID: wait=%v glow=(%q, %v)", frame.DropGlowWait, drag.DropGlowID, drag.DropGlowUntil)
		}
	})

	t.Run("prune-settles-clears-stale-drop-glow", func(t *testing.T) {
		var drag DragState
		drag.DropGlowID = "a"
		drag.DropGlowUntil = now.Add(260 * time.Millisecond)

		// Present and valid keeps glow.
		drag.PruneSettles(map[string]struct{}{"a": {}, "b": {}}, true)
		if drag.DropGlowID != "a" || drag.DropGlowUntil.IsZero() {
			t.Fatal("PruneSettles cleared valid drop glow")
		}
		// Absent clears glow.
		drag.PruneSettles(map[string]struct{}{"b": {}}, true)
		if drag.DropGlowID != "" || !drag.DropGlowUntil.IsZero() {
			t.Fatalf("PruneSettles kept absent drop glow: (%q, %v)", drag.DropGlowID, drag.DropGlowUntil)
		}
		// Invalid IDs clears glow even if key is in present.
		drag.DropGlowID = "a"
		drag.DropGlowUntil = now.Add(260 * time.Millisecond)
		drag.PruneSettles(map[string]struct{}{"a": {}}, false)
		if drag.DropGlowID != "" || !drag.DropGlowUntil.IsZero() {
			t.Fatalf("PruneSettles kept drop glow with idsValid=false: (%q, %v)", drag.DropGlowID, drag.DropGlowUntil)
		}
	})
}

func TestStepDragPollingRespectsAllowSurfaceFalse(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)

	res := StepDrag(&drag, items, DragEnv{
		CanReorder:   true,
		AllowSurface: false,
		TopPad:       6,
		Gap:          8,
		ListBounds:   listRect,
		GestureIDs:   idState.ItemIDs,
		PollRow: func(i int, _, _ bool) RowSample {
			if i == 0 {
				return RowSample{Surface: SourceSample{Pressed: true, Dragging: true, DY: 12}}
			}
			return RowSample{}
		},
		RowBounds:      func(i int) Rect { return rowRects[i] },
		PointerY:       func() float32 { return 38 },
		RootHasPointer: func() bool { return true },
	})
	if res.PressStarted || res.VisualActive || drag.PressID != "" || drag.Dragging() {
		t.Fatalf("polling started surface drag with AllowSurface=false: res=%+v drag=(press:%q dragging:%v)",
			res, drag.PressID, drag.Dragging())
	}
}

func TestPrepareMovableFastPathNilEmptyAndAllDisabled(t *testing.T) {
	if m, anyM := PrepareMovable(nil, nil, nil, nil); m != nil || anyM {
		t.Fatalf("nil items fast path = (%v, %v), want (nil, false)", m, anyM)
	}
	if m, anyM := PrepareMovable(nil, testItems{}, nil, nil); m != nil || anyM {
		t.Fatalf("empty items fast path = (%v, %v), want (nil, false)", m, anyM)
	}
	allDisabled := testItems{{ID: "a", Disabled: true}, {ID: "b", Disabled: true}}
	if m, anyM := PrepareMovable(nil, allDisabled, nil, nil); m != nil || anyM {
		t.Fatalf("all-disabled fast path = (%v, %v), want (nil, false)", m, anyM)
	}
	someEnabled := testItems{{ID: "a", Disabled: true}, {ID: "b"}}
	if m, anyM := PrepareMovable(nil, someEnabled, nil, nil); m != nil || !anyM {
		t.Fatalf("partially-enabled fast path = (%v, %v), want (nil, true)", m, anyM)
	}
}

func TestBeginKeyboardMoveRejectsDisabledItem(t *testing.T) {
	items := testItems{{ID: "a", Disabled: true}, {ID: "b"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)

	ok := BeginKeyboardMove(&drag, items, 0, KeyMoveDown, nil, idState.ItemIDs,
		listRect, func(i int) Rect { return rowRects[i] }, 6, 8, false, false, nil, nil)
	if ok || drag.Commit != nil {
		t.Fatalf("BeginKeyboardMove accepted disabled item: ok=%v commit=%+v", ok, drag.Commit)
	}
}

func TestGeometryZeroWidthOrderMismatchAndViewportGuards(t *testing.T) {
	items3 := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rects3 := uniformRowRects(3, 40, 6, 8)
	slots := CaptureRowSlots(nil, false, listRect, 3,
		func(i int) string { return items3[i].ID },
		func(i int) Rect { return rects3[i] }, 6, 8)

	// Equal-length reordered items under zero-width listBounds must not preserve mismatched IDs.
	reordered := testItems{{ID: "c"}, {ID: "b"}, {ID: "a"}}
	got := CaptureRowSlots(slots, true, Rect{}, 3,
		func(i int) string { return reordered[i].ID },
		func(i int) Rect { return rects3[i] }, 6, 8)
	if len(got) != 0 {
		t.Fatalf("zero-width CaptureRowSlots preserved mismatched IDs: %+v", got)
	}

	// StepAutoScroll must not scroll or schedule timers on a zero-width viewport.
	cfg := DefaultAutoScrollConfig(16*time.Millisecond, 40*time.Millisecond)
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var last time.Time
	res := StepAutoScroll(&last, AutoScrollInput{
		Viewport:      Rect{X: 0, Y: 0, W: 0, H: 200},
		ListBounds:    Rect{X: 0, Y: -100, W: 200, H: 800},
		ScrollY:       100,
		MaxScrollY:    600,
		PointerLocalX: 10,
		PointerLocalY: 290,
		Now:           t0,
	}, cfg)
	if res.Scrolled || res.Schedule {
		t.Fatalf("zero-width viewport triggered auto-scroll: %+v", res)
	}
}

func TestGroupIntentLiveRejectsTargetCollapseAndResolveGroupMoveRejectsNoOp(t *testing.T) {
	groups := testGroups{
		{ID: "src", Items: []ItemMeta{{ID: "s1"}}},
		{ID: "dst", Items: []ItemMeta{{ID: "d1"}, {ID: "d2"}, {ID: "d3"}}},
	}
	layout := BuildGroupLayout(nil, groups)
	// Flat rows: hdr(src)=0, s1=1, hdr(dst)=2, d1=3, d2=4, d3=5.
	// Move s1(1) -> d2(4): in expanded layout, edge=4 -> dst index 2.
	if _, ok := GroupIntentLive(layout, groups, 1, 4, nil); !ok {
		t.Fatal("baseline expanded GroupIntentLive failed")
	}
	// Live collapses dst while keeping ID and ItemCount unchanged.
	liveCollapsed := slices.Clone(groups)
	liveCollapsed[1].Collapsed = true
	if intent, ok := GroupIntentLive(layout, liveCollapsed, 1, 4, nil); ok {
		t.Fatalf("GroupIntentLive accepted stale layout after target group collapsed: %+v", intent)
	}

	// ResolveGroupMove rejects same-group From == To no-op.
	if plan, ok := ResolveGroupMove(groups, GroupMove{ID: "d1", FromGroup: "dst", ToGroup: "dst", From: 0, To: 0}, nil); ok {
		t.Fatalf("ResolveGroupMove accepted same-group no-op: %+v", plan)
	}
}

type negativeCountGroups struct {
	groupCount int
	itemCount  int
}

func (g negativeCountGroups) GroupCount() int { return g.groupCount }
func (g negativeCountGroups) GroupMeta(int) GroupMeta {
	return GroupMeta{ID: "g", Title: "G", ItemCount: g.itemCount}
}
func (g negativeCountGroups) GroupItemMeta(int, int) ItemMeta { return ItemMeta{ID: "x"} }

func TestGroupListNegativeCountsDoNotPanic(t *testing.T) {
	negGroupCount := negativeCountGroups{groupCount: -1, itemCount: 0}
	if ValidGroupIDs(negGroupCount, nil) {
		t.Fatal("ValidGroupIDs accepted negative GroupCount")
	}
	if GroupsMatchSnapshot(negGroupCount, nil) {
		t.Fatal("GroupsMatchSnapshot accepted negative GroupCount")
	}
	layout1 := BuildGroupLayout(nil, negGroupCount)
	if len(layout1.Groups) != 0 || len(layout1.Rows) != 0 || layout1.TotalVisible != 0 {
		t.Fatalf("unexpected layout for negative GroupCount: %+v", layout1)
	}

	negItemCount := negativeCountGroups{groupCount: 1, itemCount: -2}
	if ValidGroupIDs(negItemCount, nil) {
		t.Fatal("ValidGroupIDs accepted negative ItemCount")
	}
	if GroupsMatchSnapshot(negItemCount, []string{"\x00open:g"}) {
		t.Fatal("GroupsMatchSnapshot accepted negative ItemCount")
	}
	layout2 := BuildGroupLayout(nil, negItemCount)
	if len(layout2.Groups) != 1 || len(layout2.Rows) != 1 || layout2.TotalVisible != 0 {
		t.Fatalf("unexpected layout for negative ItemCount: %+v", layout2)
	}
}

func TestTryDeliverCommitReentrantPolicyPreservesReplacementCommit(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	var idState IdentityState
	var drag DragState
	SyncItems(&idState, items, nil)

	p1 := &MoveCommit{Move: Move{ID: "a", From: 0, To: 1}, Phase: PhaseReady}
	drag.Commit = p1
	var p2 *MoveCommit
	drag.TryDeliverCommit(p1, true, true, func(Move) bool {
		drag.Cancel()
		if !BeginKeyboardMove(&drag, items, 2, KeyMoveUp, nil, idState.ItemIDs, listRect,
			func(i int) Rect { return rowRects[i] }, 6, 8, false, false, nil, nil) {
			t.Fatal("replacement BeginKeyboardMove failed")
		}
		p2 = drag.Commit
		return false
	}, nil)
	if p2 == nil || drag.Commit != p2 {
		t.Fatalf("TryDeliverCommit wiped replacement commit: got=%p want=%p", drag.Commit, p2)
	}
}

func makeBenchmarkGroups(groupCount, itemsPerGroup int) testGroups {
	gs := make(testGroups, groupCount)
	for g := range groupCount {
		items := make([]ItemMeta, itemsPerGroup)
		for i := range itemsPerGroup {
			items[i] = ItemMeta{ID: fmt.Sprintf("g%d-i%d", g, i)}
		}
		gs[g] = testGroup{
			ID:    fmt.Sprintf("g%d", g),
			Title: fmt.Sprintf("Group %d", g),
			Items: items,
		}
	}
	return gs
}

func TestReusableContainersShrinkAfterHighWaterSpike(t *testing.T) {
	large := makeBenchmarkGroups(10, 100) // 1010 rows / snapshot entries
	small := makeBenchmarkGroups(1, 2)    // 3 rows / snapshot entries

	var layout GroupLayout
	BuildGroupLayout(&layout, large)
	if cap(layout.Rows) < 1010 || cap(layout.FullSnapshot) < 1010 || cap(layout.HeadAt) < 1010 {
		t.Fatalf("large layout cap unexpected: rows=%d snap=%d head=%d", cap(layout.Rows), cap(layout.FullSnapshot), cap(layout.HeadAt))
	}

	// Steady-state rebuild of large groups remains zero allocations.
	if allocs := testing.AllocsPerRun(50, func() {
		BuildGroupLayout(&layout, &large)
	}); allocs != 0 {
		t.Fatalf("steady-state large BuildGroupLayout allocated %.1f times/op, want 0", allocs)
	}

	// Shrinking far below high-water mark releases oversized backing arrays.
	BuildGroupLayout(&layout, small)
	if cap(layout.Rows) > 256 || cap(layout.FullSnapshot) > 256 || cap(layout.HeadAt) > 256 {
		t.Fatalf("oversized GroupLayout slices not shrunk: rows=%d snap=%d head=%d",
			cap(layout.Rows), cap(layout.FullSnapshot), cap(layout.HeadAt))
	}

	// Rebuilding empty after spike drops slices to nil.
	BuildGroupLayout(&layout, large)
	BuildGroupLayout(&layout, testGroups(nil))
	if cap(layout.Groups) != 0 || cap(layout.Rows) != 0 || cap(layout.FullSnapshot) != 0 || cap(layout.HeadAt) != 0 {
		t.Fatalf("empty GroupLayout after spike retained capacity: g=%d r=%d s=%d h=%d",
			cap(layout.Groups), cap(layout.Rows), cap(layout.FullSnapshot), cap(layout.HeadAt))
	}

	// DragState.Settles shrinks to nil after high-water spike (> 256) on ClearSettles and PruneSettles,
	// while keeping small maps reused.
	var drag DragState
	for i := range 8 {
		drag.SetSettle(fmt.Sprintf("s%d", i), SettlePose{Residual: 10})
	}
	drag.ClearSettles()
	if drag.Settles == nil {
		t.Fatal("small Settles map was unnecessarily dropped")
	}

	for i := range 512 {
		drag.SetSettle(fmt.Sprintf("id-%d", i), SettlePose{Residual: 10})
	}
	drag.ClearSettles()
	if drag.Settles != nil {
		t.Fatal("oversized Settles map was not released by ClearSettles")
	}

	for i := range 512 {
		drag.SetSettle(fmt.Sprintf("id-%d", i), SettlePose{Residual: 10})
	}
	drag.PruneSettles(map[string]struct{}{}, true)
	if drag.Settles != nil {
		t.Fatal("oversized Settles map was not released by PruneSettles")
	}

	// DragState.Slots shrinks to nil after high-water spike (> 256) on all
	// non-commit pointer release paths while retaining capacity on small lists.
	makeFlatItems := func(n int) (testItems, []string, Rect, []Rect) {
		its := make(testItems, n)
		ids := make([]string, n)
		for i := range n {
			id := fmt.Sprintf("row-%d", i)
			its[i] = ItemMeta{ID: id}
			ids[i] = id
		}
		lr, rrs := uniformRowRects(n, 40, 6, 8)
		return its, ids, lr, rrs
	}

	smallItems, smallIDs, smallLR, smallRRs := makeFlatItems(8)
	var slotDrag DragState
	smallEnv := func(sm SourceSample) DragEnv {
		return DragEnv{
			CanReorder:     true,
			AllowSurface:   true,
			DirectSource:   true,
			SourceIndex:    0,
			SourceSample:   sm,
			TopPad:         6,
			Gap:            8,
			ListBounds:     smallLR,
			GestureIDs:     smallIDs,
			RowBounds:      func(i int) Rect { return smallRRs[i] },
			PointerY:       func() float32 { return 26 },
			RootHasPointer: func() bool { return true },
		}
	}
	StepDrag(&slotDrag, smallItems, smallEnv(SourceSample{Pressed: true}))
	StepDrag(&slotDrag, smallItems, smallEnv(SourceSample{Ended: true}))
	if len(slotDrag.Slots) != 0 || cap(slotDrag.Slots) < len(smallItems) {
		t.Fatalf("small DragState.Slots lost reusable capacity: len=%d cap=%d", len(slotDrag.Slots), cap(slotDrag.Slots))
	}

	largeItems, largeIDs, largeLR, largeRRs := makeFlatItems(512)
	runLargeNonCommit := func(name string, fromSurface, lift, rootHasPtr bool, allowMove func(from, to int) bool, releaseSample SourceSample, releasePtrY float32) {
		t.Run("slots-"+name, func(t *testing.T) {
			var d DragState
			ptrY := float32(26)
			envFor := func(sm SourceSample, hasPtr bool) DragEnv {
				return DragEnv{
					CanReorder:        true,
					AllowSurface:      true,
					DirectSource:      true,
					SourceIndex:       0,
					SourceFromSurface: fromSurface,
					SourceSample:      sm,
					TopPad:            6,
					Gap:               8,
					ListBounds:        largeLR,
					GestureIDs:        largeIDs,
					RowBounds:         func(i int) Rect { return largeRRs[i] },
					PointerY:          func() float32 { return ptrY },
					RootHasPointer:    func() bool { return hasPtr },
					AllowMove:         allowMove,
				}
			}
			StepDrag(&d, largeItems, envFor(SourceSample{Pressed: true}, true))
			if cap(d.Slots) < len(largeItems) {
				t.Fatalf("press did not grow Slots to high-water mark: cap=%d", cap(d.Slots))
			}
			if lift {
				ptrY = releasePtrY
				StepDrag(&d, largeItems, envFor(SourceSample{Pressed: true, Dragging: true, DY: releasePtrY - 26}, true))
				if !d.Dragging() {
					t.Fatal("drag did not lift")
				}
			}
			ptrY = releasePtrY
			StepDrag(&d, largeItems, envFor(releaseSample, rootHasPtr))
			if d.Commit != nil {
				t.Fatalf("expected non-commit release, got commit=%+v", d.Commit)
			}
			if cap(d.Slots) != 0 || len(d.Slots) != 0 {
				t.Fatalf("oversized DragState.Slots retained after %s: len=%d cap=%d", name, len(d.Slots), cap(d.Slots))
			}
		})
	}
	runLargeNonCommit("surface-tap", true, false, true, nil, SourceSample{Ended: true, Clicked: true}, 26)
	runLargeNonCommit("same-slot-drop", false, true, true, nil, SourceSample{Ended: true}, 36)
	runLargeNonCommit("disallowed-drop", false, true, true, func(int, int) bool { return false }, SourceSample{Ended: true}, 122)
	runLargeNonCommit("outside-release", false, true, false, nil, SourceSample{Ended: true}, 122)
	runLargeNonCommit("sys-cancel", false, true, true, nil, SourceSample{SysCanceled: true}, 122)
}

func BenchmarkContainerHighWaterShrink(b *testing.B) {
	small := makeBenchmarkGroups(4, 8)
	large := makeBenchmarkGroups(10, 100)
	tiny := makeBenchmarkGroups(1, 2)

	b.Run("GroupLayoutSteadySmall", func(b *testing.B) {
		var layout GroupLayout
		BuildGroupLayout(&layout, &small)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			BuildGroupLayout(&layout, &small)
		}
	})

	b.Run("GroupLayoutSteadyLarge", func(b *testing.B) {
		var layout GroupLayout
		BuildGroupLayout(&layout, &large)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			BuildGroupLayout(&layout, &large)
		}
	})

	b.Run("GroupLayoutSpikeThenSmall", func(b *testing.B) {
		var layout GroupLayout
		var retainedBytes int64
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			BuildGroupLayout(&layout, &large)
			BuildGroupLayout(&layout, &tiny)
			retainedBytes = int64(cap(layout.Groups))*int64(unsafe.Sizeof(GroupMeta{})) +
				int64(cap(layout.Rows))*int64(unsafe.Sizeof(FlatRow{})) +
				int64(cap(layout.HeadAt))*int64(unsafe.Sizeof(int(0))) +
				int64(cap(layout.FullSnapshot))*int64(unsafe.Sizeof(""))
		}
		b.ReportMetric(float64(retainedBytes), "retained-B")
		b.ReportMetric(float64(cap(layout.Rows)), "retained-row-cap")
	})

	b.Run("DragSettlesSpikeThenClear", func(b *testing.B) {
		ids := make([]string, 512)
		for i := range ids {
			ids[i] = fmt.Sprintf("id-%d", i)
		}
		var drag DragState
		retainedMap := 0.0
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			for _, id := range ids {
				drag.SetSettle(id, SettlePose{Residual: 48})
			}
			drag.ClearSettles()
			if drag.Settles != nil {
				retainedMap = 1
			} else {
				retainedMap = 0
			}
		}
		b.ReportMetric(retainedMap, "retained-map")
	})

	b.Run("DragSlotsSteadySmall", func(b *testing.B) {
		items := make(testItems, 8)
		ids := make([]string, 8)
		for i := range items {
			id := fmt.Sprintf("s-%d", i)
			items[i] = ItemMeta{ID: id}
			ids[i] = id
		}
		lr, rrs := uniformRowRects(len(items), 40, 6, 8)
		var drag DragState
		pressEnv := DragEnv{
			CanReorder:     true,
			DirectSource:   true,
			SourceIndex:    0,
			SourceSample:   SourceSample{Pressed: true},
			TopPad:         6,
			Gap:            8,
			ListBounds:     lr,
			GestureIDs:     ids,
			RowBounds:      func(i int) Rect { return rrs[i] },
			PointerY:       func() float32 { return 26 },
			RootHasPointer: func() bool { return true },
		}
		releaseEnv := pressEnv
		releaseEnv.SourceSample = SourceSample{Ended: true}
		StepDrag(&drag, items, pressEnv)
		StepDrag(&drag, items, releaseEnv)
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			StepDrag(&drag, items, pressEnv)
			StepDrag(&drag, items, releaseEnv)
		}
		b.ReportMetric(float64(cap(drag.Slots)), "retained-slot-cap")
	})

	b.Run("DragSlotsSpikeThenNonCommitRelease", func(b *testing.B) {
		items := make(testItems, 512)
		ids := make([]string, 512)
		for i := range items {
			id := fmt.Sprintf("id-%d", i)
			items[i] = ItemMeta{ID: id}
			ids[i] = id
		}
		lr, rrs := uniformRowRects(len(items), 40, 6, 8)
		var drag DragState
		pressEnv := DragEnv{
			CanReorder:     true,
			DirectSource:   true,
			SourceIndex:    0,
			SourceSample:   SourceSample{Pressed: true},
			TopPad:         6,
			Gap:            8,
			ListBounds:     lr,
			GestureIDs:     ids,
			RowBounds:      func(i int) Rect { return rrs[i] },
			PointerY:       func() float32 { return 26 },
			RootHasPointer: func() bool { return true },
		}
		releaseEnv := pressEnv
		releaseEnv.SourceSample = SourceSample{Ended: true}
		var retainedBytes int64
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			StepDrag(&drag, items, pressEnv)
			StepDrag(&drag, items, releaseEnv)
			retainedBytes = int64(cap(drag.Slots)) * int64(unsafe.Sizeof(RowSlot{}))
		}
		b.ReportMetric(float64(retainedBytes), "retained-B")
		b.ReportMetric(float64(cap(drag.Slots)), "retained-slot-cap")
	})
}
