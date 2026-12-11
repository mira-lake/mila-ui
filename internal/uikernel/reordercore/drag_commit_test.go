package reordercore_test

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
)

func uniformRowRects(n int, h, topPad, gap float32) (reordercore.Rect, []reordercore.Rect) {
	rects := make([]reordercore.Rect, n)
	y := topPad
	for i := range n {
		rects[i] = reordercore.Rect{X: 0, Y: y, W: 240, H: h}
		y += h + gap
	}
	return reordercore.Rect{X: 0, Y: 0, W: 240, H: y}, rects
}

func TestPointerDragCommitAcceptDeclineAndCancelLifecycle(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	var idState reordercore.IdentityState
	var drag reordercore.DragState
	reordercore.SyncItems(&idState, items, nil)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	var samples []reordercore.RowSample
	ptrY := float32(26)
	escape := false
	rootHasPtr := true
	autoScrolled := 0
	var allowFn func(int, int) bool

	makeEnv := func(canReorder, reduced, allowSurface, scrollChanged bool, onSelect func(string)) reordercore.DragEnv {
		return reordercore.DragEnv{
			CanReorder:    canReorder,
			Reduced:       reduced,
			AllowSurface:  allowSurface,
			ScrollChanged: scrollChanged,
			HasScroll:     true,
			TopPad:        6,
			Gap:           8,
			ListBounds:    listRect,
			GestureIDs:    idState.ItemIDs,
			PollRow: func(i int, _, _ bool) reordercore.RowSample {
				if i < len(samples) {
					return samples[i]
				}
				return reordercore.RowSample{}
			},
			PollActiveOnly: func(i int, fromSurface bool) reordercore.SourceSample {
				if i >= len(samples) {
					return reordercore.SourceSample{}
				}
				if fromSurface {
					return samples[i].Surface
				}
				return samples[i].Grip
			},
			RowBounds:      func(i int) reordercore.Rect { return rowRects[i] },
			EscapePressed:  func() bool { return escape },
			PointerY:       func() float32 { return ptrY },
			RootHasPointer: func() bool { return rootHasPtr },
			AutoScroll:     func() { autoScrolled++ },
			AllowMove:      allowFn,
			OnSelect:       onSelect,
		}
	}

	// 1. Press grip on row 0 (sub-threshold: active but not yet lifted).
	samples = make([]reordercore.RowSample, len(items))
	samples[0].Grip = reordercore.SourceSample{Pressed: true}
	res := reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	if !res.PressStarted || drag.ActiveID() != "a" || drag.Dragging() || drag.TargetIndex() != -1 {
		t.Fatalf("press start state = active:%q drag:%v target:%d", drag.ActiveID(), drag.Dragging(), drag.TargetIndex())
	}

	// 2. Drag down past threshold to row 2 (slot 2).
	ptrY = 122
	samples[0].Grip = reordercore.SourceSample{Pressed: true, Dragging: true, DY: 96}
	res = reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	if !drag.Dragging() || drag.TargetIndex() != 2 || !res.VisualActive || !res.NeedInvalidate || autoScrolled != 1 {
		t.Fatalf("lifted drag state = drag:%v target:%d vis:%v inv:%v scroll:%d",
			drag.Dragging(), drag.TargetIndex(), res.VisualActive, res.NeedInvalidate, autoScrolled)
	}
	if active, from, to := drag.PreviewVisualOrder(len(items)); !active || from != 0 || to != 2 {
		t.Fatalf("PreviewVisualOrder = (%v, %d, %d)", active, from, to)
	}
	if active, _, _ := drag.PreviewVisualOrderMatching(len(items), []string{"a", "b", "c"}); !active {
		t.Fatal("PreviewVisualOrderMatching failed for matching snapshot")
	}
	if active, _, _ := drag.PreviewVisualOrderMatching(len(items), []string{"b", "c", "a"}); active {
		t.Fatal("PreviewVisualOrderMatching matched stale snapshot")
	}

	// 3. Policy blocks target slot 2 -> TargetDisallowed=true, target falls back to 0.
	allowFn = func(_, to int) bool { return to != 2 }
	samples[0].Grip = reordercore.SourceSample{Pressed: true, Dragging: true, DY: 0}
	res = reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	if !drag.TargetDisallowed() || drag.TargetIndex() != 0 {
		t.Fatalf("disallowed target state = dis:%v target:%d", drag.TargetDisallowed(), drag.TargetIndex())
	}

	// 4. Policy allows slot 2 again, then release cleanly: AllowMove observes idle state
	//    and Cancel() inside release AllowMove does not wipe the saved commit slots.
	allowFn = nil
	reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	releaseSawIdle := false
	allowFn = func(from, to int) bool {
		releaseSawIdle = !drag.Dragging() && drag.ActiveID() == "" && drag.TargetIndex() == -1
		drag.Cancel()
		return from == 0 && to == 2
	}
	samples[0].Grip = reordercore.SourceSample{Ended: true, EndVelY: float32(math.Inf(1))}
	res = reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	allowFn = nil
	if !releaseSawIdle {
		t.Fatal("release AllowMove did not observe idle state")
	}
	if drag.Commit == nil || drag.Commit.Move != (reordercore.Move{ID: "a", From: 0, To: 2}) ||
		len(drag.Commit.Slots) != len(items) ||
		drag.Commit.Velocity != reordercore.MaxReleaseVelocity || !res.VisualActive {
		t.Fatalf("drop commit = %+v vis=%v", drag.Commit, res.VisualActive)
	}

	// 5. Commit verification pipeline: WaitForLayout -> Verify -> Ready -> Deliver -> Reconcile Accepted.
	commit := drag.Commit
	// Pending non-keyboard commit keeps PreviewVisualOrder active.
	if active, from, to := drag.PreviewVisualOrder(len(items)); !active || from != 0 || to != 2 {
		t.Fatalf("pending commit PreviewVisualOrder = (%v, %d, %d)", active, from, to)
	}
	if active, _, _ := drag.PreviewVisualOrderMatching(len(items), []string{"a", "b", "c"}); !active {
		t.Fatal("pending commit PreviewVisualOrderMatching failed")
	}
	if !reordercore.CommitValidFor(commit, items, nil, func(snap []string) bool { return len(snap) == 3 }) {
		t.Fatal("CommitValidFor custom matchSnapshot failed")
	}
	if reordercore.CommitValidFor(commit, items, func(int) bool { return false }, nil) {
		t.Fatal("CommitValidFor ignored movableAt=false")
	}
	if rec := reordercore.ReconcileCommit(&drag, &idState, items, true, false, nil, nil, 6, 8, false, nil, now, 150*time.Millisecond); rec.Outcome != reordercore.ReconcilePending {
		t.Fatalf("WaitForLayout reconcile = %+v", rec)
	}
	if !drag.ObserveCommitPaint(commit, false, true, true) || commit.Phase != reordercore.PhaseVerify {
		t.Fatalf("ObserveCommitPaint 1 phase = %v", commit.Phase)
	}
	if !drag.ObserveCommitPaint(commit, true, true, true) || commit.Phase != reordercore.PhaseReady {
		t.Fatalf("ObserveCommitPaint 2 phase = %v", commit.Phase)
	}
	rec := reordercore.ReconcileCommit(&drag, &idState, items, true, false, nil, nil, 6, 8, false, nil, now, 150*time.Millisecond)
	if rec.Outcome != reordercore.ReconcileScheduleDelivery || rec.Commit != commit {
		t.Fatalf("Ready reconcile = %+v", rec)
	}
	// TryDeliverCommit with wrong phase or stale commit returns false.
	if drag.TryDeliverCommit(&reordercore.MoveCommit{}, true, true, nil, nil) {
		t.Fatal("mismatched commit delivered")
	}
	// TryDeliverCommit rejection clears commit and requests invalidate.
	rejCommit := &reordercore.MoveCommit{Move: reordercore.Move{ID: "a", From: 0, To: 2}, Phase: reordercore.PhaseReady}
	drag.Commit = rejCommit
	if !drag.TryDeliverCommit(rejCommit, true, true, func(reordercore.Move) bool { return false }, nil) || drag.Commit != nil {
		t.Fatal("canMove rejection did not clear commit")
	}
	// Restore commit and deliver cleanly.
	drag.Commit = commit
	var delivered []reordercore.Move
	if !drag.TryDeliverCommit(commit, true, true, nil, func(m reordercore.Move) {
		delivered = append(delivered, m)
		items = reordercore.MoveSlice(items, m.From, m.To)
		reordercore.SyncItems(&idState, items, nil)
	}) {
		t.Fatal("TryDeliverCommit returned false")
	}
	if len(delivered) != 1 || commit.Phase != reordercore.PhaseDelivered {
		t.Fatalf("delivered=%+v phase=%v", delivered, commit.Phase)
	}
	rec = reordercore.ReconcileCommit(&drag, &idState, items, true, false, nil, nil, 6, 8, false, nil, now, 150*time.Millisecond)
	if rec.Outcome != reordercore.ReconcileAccepted || rec.MovedTo != 2 || drag.DropGlowID != "a" || len(drag.Settles) == 0 {
		t.Fatalf("Accepted reconcile = %+v glow=%q settles=%d", rec, drag.DropGlowID, len(drag.Settles))
	}
	// PruneSettles removes absent IDs and resets SettleDeclined when empty.
	drag.SettleDeclined = true
	drag.PruneSettles(map[string]struct{}{"b": {}}, true)
	if _, exists := drag.Settles["a"]; exists {
		t.Fatal("PruneSettles kept absent ID")
	}
	drag.PruneSettles(map[string]struct{}{}, false)
	if len(drag.Settles) != 0 || drag.SettleDeclined {
		t.Fatal("PruneSettles with idsValid=false did not clear all settles")
	}

	// 6. Host decline settles back with SettleDeclined=true.
	drag.Commit = &reordercore.MoveCommit{
		Move:    reordercore.Move{ID: "b", From: 0, To: 2},
		Phase:   reordercore.PhaseDelivered,
		VisualY: 110,
		Slots: []reordercore.RowSlot{
			{ID: "b", Y: 6, H: 40},
			{ID: "c", Y: 54, H: 40},
			{ID: "a", Y: 102, H: 40},
		},
	}
	rec = reordercore.ReconcileCommit(&drag, &idState, items, true, false, nil, nil, 6, 8, false, nil, now, 150*time.Millisecond)
	if rec.Outcome != reordercore.ReconcileDeclined || !drag.SettleDeclined || drag.Settles["b"].Declined != true {
		t.Fatalf("Declined reconcile = %+v settleDeclined=%v settles=%+v", rec, drag.SettleDeclined, drag.Settles)
	}

	// 7. Escape cancels active lifted drag and stays canceled while pointer stays held.
	drag.ResetAll()
	samples = make([]reordercore.RowSample, len(items))
	ptrY = 120
	samples[0].Grip = reordercore.SourceSample{Pressed: true, Dragging: true, DY: 80}
	reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	if !drag.Dragging() {
		t.Fatal("same-frame drag past threshold did not lift")
	}
	escape = true
	reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	if drag.Dragging() || drag.ActiveID() != "" || !drag.Canceled || len(drag.Settles) == 0 {
		t.Fatalf("Escape did not cancel cleanly: drag=%v active=%q canceled=%v settles=%d",
			drag.Dragging(), drag.ActiveID(), drag.Canceled, len(drag.Settles))
	}
	escape = false
	// Still held: stays canceled (cannot resurrect).
	reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	if drag.Dragging() || !drag.Canceled {
		t.Fatal("canceled press resurrected while still held")
	}
	// Released: resets cleanly.
	samples[0].Grip = reordercore.SourceSample{Ended: true}
	reordercore.StepDrag(&drag, items, makeEnv(true, false, false, false, nil))
	if drag.PressID != "" || drag.Canceled || drag.Commit != nil {
		t.Fatalf("release after cancel did not reset: %+v", drag)
	}
}

func TestMidDragMutationSourceSwitchSurfaceTapAndOutsideRelease(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	var idState reordercore.IdentityState
	var drag reordercore.DragState
	reordercore.SyncItems(&idState, items, nil)

	samples := make([]reordercore.RowSample, len(items))
	ptrY := float32(26)
	rootHasPtr := true
	var selected []string
	envFor := func(canReorder, rootDisabled, allowSurface, withSelect, scrollChanged bool) reordercore.DragEnv {
		var onSelect func(string)
		if withSelect {
			onSelect = func(id string) { selected = append(selected, id) }
		}
		return reordercore.DragEnv{
			CanReorder:    canReorder,
			RootDisabled:  rootDisabled,
			AllowSurface:  allowSurface,
			ScrollChanged: scrollChanged,
			TopPad:        6,
			Gap:           8,
			ListBounds:    listRect,
			GestureIDs:    idState.ItemIDs,
			PollRow: func(i int, _, _ bool) reordercore.RowSample {
				if i < len(samples) {
					return samples[i]
				}
				return reordercore.RowSample{}
			},
			PollActiveOnly: func(i int, fromSurface bool) reordercore.SourceSample {
				if i >= len(samples) {
					return reordercore.SourceSample{}
				}
				if fromSurface {
					return samples[i].Surface
				}
				return samples[i].Grip
			},
			RowBounds:      func(i int) reordercore.Rect { return rowRects[i] },
			PointerY:       func() float32 { return ptrY },
			RootHasPointer: func() bool { return rootHasPtr },
			OnSelect:       onSelect,
		}
	}

	// 1. Same-frame multi-row body surface clicks fire OnSelect for both IDs in order.
	samples[0].Surface = reordercore.SourceSample{Clicked: true}
	samples[2].Surface = reordercore.SourceSample{Clicked: true}
	res := reordercore.StepDrag(&drag, items, envFor(true, false, true, true, false))
	if !slices.Equal(selected, []string{"a", "c"}) || drag.PressID != "" {
		t.Fatalf("same-frame multi-row click selected=%v res=%+v", selected, res)
	}

	// 2. Multi-frame surface tap (travel < 4 DIP) fires OnSelect on release.
	selected = nil
	samples = make([]reordercore.RowSample, len(items))
	samples[1].Surface = reordercore.SourceSample{Pressed: true, Dragging: true, DX: 1, DY: 1}
	reordercore.StepDrag(&drag, items, envFor(true, false, true, true, false))
	samples[1].Surface = reordercore.SourceSample{Clicked: true}
	res = reordercore.StepDrag(&drag, items, envFor(true, false, true, true, false))
	if !slices.Equal(selected, []string{"b"}) || drag.Commit != nil {
		t.Fatalf("sub-threshold surface tap selected=%v commit=%+v", selected, drag.Commit)
	}

	// 3. Horizontal swipe (>= 4 DIP DX, 0 DY) suppresses OnSelect.
	selected = nil
	samples = make([]reordercore.RowSample, len(items))
	samples[1].Surface = reordercore.SourceSample{Pressed: true, Dragging: true, DX: 10, DY: 0}
	reordercore.StepDrag(&drag, items, envFor(true, false, true, true, false))
	samples[1].Surface = reordercore.SourceSample{Clicked: true}
	res = reordercore.StepDrag(&drag, items, envFor(true, false, true, true, false))
	if len(selected) != 0 || drag.Commit != nil {
		t.Fatalf("horizontal swipe leaked select=%v commit=%+v", selected, drag.Commit)
	}

	// 4. Mid-drag host item mutation cancels press; restoring items while held never resurrects.
	samples = make([]reordercore.RowSample, len(items))
	ptrY = 120
	samples[0].Grip = reordercore.SourceSample{Pressed: true, Dragging: true, DY: 80}
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))
	if !drag.Dragging() {
		t.Fatal("drag did not lift")
	}
	items[1].ID = "mutated"
	reordercore.SyncItems(&idState, items, nil)
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))
	if drag.Dragging() || !drag.Canceled {
		t.Fatal("mid-drag mutation did not cancel gesture")
	}
	items[1].ID = "b"
	reordercore.SyncItems(&idState, items, nil)
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))
	if drag.Dragging() || !drag.Canceled {
		t.Fatal("restoring items resurrected canceled gesture")
	}
	samples[0].Grip = reordercore.SourceSample{Ended: true}
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))

	// 5. Release outside root window returns home without commit.
	samples = make([]reordercore.RowSample, len(items))
	samples[0].Grip = reordercore.SourceSample{Pressed: true, Dragging: true, DY: 80}
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))
	rootHasPtr = false
	samples[0].Grip = reordercore.SourceSample{Ended: true}
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))
	if drag.Commit != nil || len(drag.Settles) == 0 {
		t.Fatalf("outside release should return home without commit: commit=%+v settles=%d", drag.Commit, len(drag.Settles))
	}
	rootHasPtr = true

	// 6. Drop back onto original slot settles home without commit.
	drag.ResetAll()
	ptrY = 30
	samples[0].Grip = reordercore.SourceSample{Pressed: true, Dragging: true, DY: 10}
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))
	samples[0].Grip = reordercore.SourceSample{Ended: true, EndVelY: 50}
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))
	if drag.Commit != nil {
		t.Fatalf("same-slot release created commit: %+v", drag.Commit)
	}

	// 7. Unavailability (!CanReorder) cancels held press and skips poses when disabled.
	drag.ResetAll()
	ptrY = 120
	samples[0].Grip = reordercore.SourceSample{Pressed: true, Dragging: true, DY: 80}
	reordercore.StepDrag(&drag, items, envFor(true, false, false, false, false))
	res = reordercore.StepDrag(&drag, items, envFor(false, true, false, false, false))
	if !res.NeedInvalidate || !res.SkipRowPoses || !drag.Canceled {
		t.Fatalf("disabled unavailable teardown = %+v canceled=%v", res, drag.Canceled)
	}
	// Release while unavailable clears active press cleanly.
	samples[0].Grip = reordercore.SourceSample{}
	res = reordercore.StepDrag(&drag, items, envFor(false, false, false, false, false))
	if drag.PressID != "" || res.SkipRowPoses {
		t.Fatalf("released unavailable state = press:%q skip:%v", drag.PressID, res.SkipRowPoses)
	}
}

func TestKeyboardCommitObserveLateSuppressGroupDeliveryAndHostFLIP(t *testing.T) {
	items := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	listRect, rowRects := uniformRowRects(len(items), 40, 6, 8)
	var idState reordercore.IdentityState
	var drag reordercore.DragState
	reordercore.SyncItems(&idState, items, nil)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// 1. Keyboard move records pre-move ordinals and reconciles focus + reveal + FLIP.
	ok := reordercore.BeginKeyboardMove(
		&drag, items, 0, reordercore.KeyMoveDown, nil, idState.ItemIDs,
		listRect, func(i int) reordercore.Rect { return rowRects[i] },
		6, 8, false, false, nil, nil,
	)
	if !ok || drag.Commit == nil || !drag.Commit.Keyboard || drag.Commit.Move != (reordercore.Move{ID: "a", From: 0, To: 1}) {
		t.Fatalf("BeginKeyboardMove = %v commit=%+v", ok, drag.Commit)
	}
	if drag.Commit.Slots[0].Ordinal != 1 || drag.Commit.Slots[1].Ordinal != 2 {
		t.Fatalf("slot ordinals not captured: %+v", drag.Commit.Slots)
	}
	// Duplicate keyboard move while commit pending is ignored.
	if reordercore.BeginKeyboardMove(&drag, items, 1, reordercore.KeyMoveDown, nil, idState.ItemIDs, listRect, nil, 6, 8, false, false, nil, nil) {
		t.Fatal("duplicate keyboard move allowed while commit pending")
	}

	// Late suppression: painting while PhaseReady retires commit without replay.
	commit := drag.Commit
	commit.Phase = reordercore.PhaseReady
	if !drag.ObserveCommitPaint(commit, false, true, true) || drag.Commit != nil {
		t.Fatalf("PhaseReady paint did not retire suppressed commit: %+v", drag.Commit)
	}
	// Unavailability during ObserveCommitPaint cancels active state.
	drag.PressID = "a"
	if !drag.ObserveCommitPaint(nil, false, false, false) || !drag.Canceled {
		t.Fatal("unavailable ObserveCommitPaint did not cancel")
	}
	// Invalid verify during ObserveCommitPaint clears commit.
	drag.ResetAll()
	commit2 := &reordercore.MoveCommit{Move: reordercore.Move{ID: "a", From: 0, To: 1}, Phase: reordercore.PhaseVerify}
	drag.Commit = commit2
	if !drag.ObserveCommitPaint(commit2, true, true, false) || drag.Commit != nil {
		t.Fatal("invalid verify did not clear commit")
	}

	// Keyboard commit accepted sets FocusID, Reveal=true, and FromOrd on SettlePose.
	drag.ResetAll()
	reordercore.BeginKeyboardMove(
		&drag, items, 0, reordercore.KeyMoveDown, nil, idState.ItemIDs,
		listRect, func(i int) reordercore.Rect { return rowRects[i] },
		6, 8, false, false, nil, nil,
	)
	drag.Commit.Phase = reordercore.PhaseReady
	drag.TryDeliverCommit(drag.Commit, true, true, nil, func(m reordercore.Move) {
		items = reordercore.MoveSlice(items, m.From, m.To)
		reordercore.SyncItems(&idState, items, nil)
	})
	rec := reordercore.ReconcileCommit(&drag, &idState, items, true, false, nil, nil, 6, 8, false, nil, now, 150*time.Millisecond)
	if rec.Outcome != reordercore.ReconcileAccepted || rec.FocusID != "a" || !rec.Reveal || drag.Settles["a"].FromOrd != 1 {
		t.Fatalf("keyboard accepted reconcile = %+v settles=%+v", rec, drag.Settles)
	}

	// 2. DeliverGroupMove respects cancel-in-policy and live RejectIncoming.
	groups := testGroups{
		{ID: "g1", Items: []reordercore.ItemMeta{{ID: "a"}}},
		{ID: "g2", Items: []reordercore.ItemMeta{{ID: "b"}}},
	}
	layout := reordercore.BuildGroupLayout(nil, groups)
	drag.ResetAll()
	drag.Commit = &reordercore.MoveCommit{Move: reordercore.Move{ID: "a", From: 1, To: 3}, Phase: reordercore.PhaseDelivered}
	delivered := 0
	if reordercore.DeliverGroupMove(&drag, layout, groups, drag.Commit.Move, func(reordercore.GroupMove) bool {
		drag.Cancel()
		return true
	}, func(reordercore.GroupMove) { delivered++ }) {
		t.Fatal("cancel-in-policy returned true")
	}
	if delivered != 0 {
		t.Fatalf("cancel-in-policy still delivered %d moves", delivered)
	}
	drag.Commit = &reordercore.MoveCommit{Move: reordercore.Move{ID: "a", From: 1, To: 3}, Phase: reordercore.PhaseDelivered}
	if !reordercore.DeliverGroupMove(&drag, layout, groups, drag.Commit.Move, nil, func(m reordercore.GroupMove) {
		delivered++
		if m.FromGroup != "g1" || m.ToGroup != "g2" || m.To != 1 {
			t.Fatalf("unexpected group move: %+v", m)
		}
	}) || delivered != 1 {
		t.Fatalf("valid DeliverGroupMove failed: delivered=%d", delivered)
	}

	// 3. Host-driven permutation FLIP detection: normal vs reduced vs listDisabled,
	//    each starting from identical fresh prior order and reversed bounds.
	origItems := testItems{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	swapped := testItems{{ID: "c"}, {ID: "b"}, {ID: "a"}}
	oldBounds := []reordercore.Rect{rowRects[2], rowRects[1], rowRects[0]}
	for _, tc := range []struct {
		name         string
		reduced      bool
		listDisabled bool
		wantSeeded   bool
	}{
		{"normal", false, false, true},
		{"reduced", true, false, false},
		{"listDisabled", false, true, false},
	} {
		var freshID reordercore.IdentityState
		var freshDrag reordercore.DragState
		reordercore.SyncItems(&freshID, origItems, nil)
		freshID.RecordIdleOrder(listRect, len(origItems), func(i int) reordercore.Rect { return rowRects[i] })
		reordercore.SyncItems(&freshID, swapped, nil)

		got := reordercore.DetectHostPermutationFLIP(&freshDrag, &freshID, swapped, listRect,
			func(i int) reordercore.Rect { return oldBounds[i] },
			true, tc.reduced, tc.listDisabled, 6, 8, false, nil)
		if got != tc.wantSeeded {
			t.Fatalf("FLIP %s: got=%v want=%v", tc.name, got, tc.wantSeeded)
		}
		if tc.wantSeeded {
			if !freshDrag.SkipNeighborPose || freshDrag.Settles["c"].Residual != 96 || freshDrag.Settles["a"].Residual != -96 {
				t.Fatalf("FLIP %s settles = %+v skip=%v", tc.name, freshDrag.Settles, freshDrag.SkipNeighborPose)
			}
		} else if len(freshDrag.Settles) != 0 || freshDrag.SkipNeighborPose {
			t.Fatalf("FLIP %s unexpectedly seeded settles=%+v skip=%v", tc.name, freshDrag.Settles, freshDrag.SkipNeighborPose)
		}
	}

	// 4. Nil safety checks.
	var nilDrag *reordercore.DragState
	nilDrag.ResetActive()
	nilDrag.CancelActive()
	nilDrag.ResetAll()
	nilDrag.Cancel()
	nilDrag.ClearSettles()
	nilDrag.SetSettle("a", reordercore.SettlePose{Residual: 10})
	nilDrag.PruneSettles(nil, true)
	nilDrag.Lift()
	nilDrag.UpdateLanding(0, 10, nil, nil)
	if nilDrag.Dragging() || nilDrag.ActiveID() != "" || nilDrag.TargetIndex() != -1 || nilDrag.TargetDisallowed() {
		t.Fatal("nil DragState query failed")
	}
	var nilCommit *reordercore.MoveCommit
	if reordercore.CommitValidFor(nilCommit, items, nil, nil) {
		t.Fatal("nil MoveCommit reported valid")
	}
	reordercore.SettleCommitRows(nilCommit, &drag, items, 6, 8, false, nil)
}
