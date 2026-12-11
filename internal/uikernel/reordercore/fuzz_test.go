package reordercore_test

import (
	"math"
	"testing"
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
)

func isFinite(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}

func FuzzIdentityAndGroupMoves(f *testing.F) {
	f.Add("a\x00b", "g1", "g2", "x", "y", byte(0), byte(1), int8(0), int8(1))
	f.Add("", "", "g2", "", "x", byte(7), byte(3), int8(-1), int8(5))
	f.Add("dup", "dup", "g3", "dup", "dup", byte(2), byte(4), int8(2), int8(-2))
	f.Add("g1", "g2", "g3", "a", "b", byte(5), byte(6), int8(0), int8(0))

	f.Fuzz(func(t *testing.T, id1, id2, id3, item1, item2 string, flags1, flags2 byte, fromIdx, toIdx int8) {
		groups := testGroups{
			{
				ID:             id1,
				Title:          "G1",
				RejectIncoming: flags1&1 != 0,
				Collapsed:      flags1&2 != 0,
				Items: []reordercore.ItemMeta{
					{ID: item1, Disabled: flags1&4 != 0},
					{ID: item2, Disabled: flags1&8 != 0},
				},
			},
			{
				ID:             id2,
				Title:          "G2",
				RejectIncoming: flags2&1 != 0,
				Collapsed:      flags2&2 != 0,
				Items: []reordercore.ItemMeta{
					{ID: id3, Disabled: flags2&4 != 0},
				},
			},
			{
				ID:             id3,
				Title:          "G3",
				RejectIncoming: flags2&8 != 0,
				Collapsed:      flags2&16 != 0,
			},
		}

		seen := make(map[string]bool, 8)
		valid := reordercore.ValidGroupIDs(groups, seen)
		if len(seen) != 0 {
			t.Fatalf("ValidGroupIDs did not clear reusable map: len=%d", len(seen))
		}

		layout := reordercore.BuildGroupLayout(nil, groups)
		if !reordercore.GroupsMatchSnapshot(groups, layout.FullSnapshot) {
			t.Fatal("GroupsMatchSnapshot returned false for freshly built layout")
		}
		n := len(layout.Rows)
		_ = layout.BuildStructuralMovable(nil)

		// Exercise arbitrary (possibly out-of-range) indices as a panic guard.
		for row := range n {
			_ = layout.GroupTitle(row)
			_ = layout.NormalizeTarget(row, int(toIdx))
			_, _ = layout.Position(row, true, int(fromIdx), int(toIdx))
			_ = layout.Ordinal(row, true, int(fromIdx), int(toIdx))
			_ = layout.GroupIDAt(row, true, int(fromIdx), int(toIdx))
			if m, ok := reordercore.GroupIntentLive(layout, groups, row, int(toIdx), nil); ok {
				if layout.IsHeader(row) {
					t.Fatalf("header row %d produced valid intent %+v", row, m)
				}
				edge := reordercore.GroupLandingEdge(row, int(toIdx))
				srcIdx := layout.Rows[layout.HeadAt[row]].GroupIdx
				dstIdx := layout.Rows[layout.HeadAt[edge]].GroupIdx
				if srcIdx != dstIdx && groups[dstIdx].RejectIncoming {
					t.Fatalf("cross-group intent entered RejectIncoming group[%d]: %+v", dstIdx, m)
				}
				if valid && m.FromGroup != m.ToGroup {
					for gi := range groups {
						if groups[gi].ID == m.ToGroup && groups[gi].RejectIncoming {
							t.Fatalf("cross-group intent entered RejectIncoming group %q: %+v", m.ToGroup, m)
						}
					}
				}
			}
		}
		_, _, _ = layout.ActiveGroupHighlights(true, int(fromIdx), int(toIdx), flags1&16 != 0, int(toIdx))

		// Verify valid preview group membership, position, and ordinal against an
		// independent post-move flat sequence.
		if n > 1 {
			pt := int(uint8(toIdx))%(n-1) + 1
			for pf := 1; pf < n; pf++ {
				if layout.Rows[pf].IsHeader {
					continue
				}
				moved := reordercore.MoveSlice(layout.Rows, pf, pt)
				curGroupID := ""
				curGroupOrd := 0
				visiblePos := 0
				for slot, r := range moved {
					if r.IsHeader {
						curGroupID = layout.Groups[r.GroupIdx].ID
						curGroupOrd = 0
						if got := layout.GroupIDAt(slot, true, pf, pt); got != curGroupID {
							t.Fatalf("preview(%d->%d) header slot %d GroupIDAt=%q want %q", pf, pt, slot, got, curGroupID)
						}
						continue
					}
					curGroupOrd++
					visiblePos++
					origRow := reordercore.MovedRowIndex(slot, pf, pt)
					if got := layout.GroupIDAt(slot, true, pf, pt); got != curGroupID {
						t.Fatalf("preview(%d->%d) slot %d GroupIDAt=%q want %q", pf, pt, slot, got, curGroupID)
					}
					if pos, tot := layout.Position(origRow, true, pf, pt); pos != visiblePos || tot != layout.TotalVisible {
						t.Fatalf("preview(%d->%d) row %d Position=(%d,%d) want (%d,%d)", pf, pt, origRow, pos, tot, visiblePos, layout.TotalVisible)
					}
					if ord := layout.Ordinal(origRow, true, pf, pt); ord != curGroupOrd {
						t.Fatalf("preview(%d->%d) row %d Ordinal=%d want %d", pf, pt, origRow, ord, curGroupOrd)
					}
				}
			}
		}

		// Test ResolveGroupMove invariants.
		cand := reordercore.GroupMove{
			ID:        item1,
			FromGroup: id1,
			ToGroup:   id2,
			From:      int(fromIdx),
			To:        int(toIdx),
		}
		if plan, ok := reordercore.ResolveGroupMove(groups, cand, seen); ok {
			if !valid {
				t.Fatalf("ResolveGroupMove succeeded on invalid group IDs: %+v", plan)
			}
			srcItem := groups[plan.FromGroupIdx].Items[plan.FromIdx]
			if srcItem.Disabled {
				t.Fatalf("ResolveGroupMove moved disabled item: %+v", srcItem)
			}
			if plan.FromGroupIdx != plan.ToGroupIdx && groups[plan.ToGroupIdx].RejectIncoming {
				t.Fatalf("ResolveGroupMove transferred into RejectIncoming group: %+v", plan)
			}
			moved := applyTestGroupMove(groups, plan)
			beforeCount, afterCount := 0, 0
			for i := range groups {
				beforeCount += len(groups[i].Items)
				afterCount += len(moved[i].Items)
			}
			if beforeCount != afterCount {
				t.Fatalf("item count changed: %d -> %d", beforeCount, afterCount)
			}
		}

		// Test ResolveMoveToGroup invariants.
		if plan, ok := reordercore.ResolveMoveToGroup(groups, item1, id2, int(toIdx), seen); ok {
			if !valid {
				t.Fatalf("ResolveMoveToGroup succeeded on invalid group IDs: %+v", plan)
			}
			if groups[plan.FromGroupIdx].Items[plan.FromIdx].Disabled {
				t.Fatalf("ResolveMoveToGroup moved disabled item: %+v", plan)
			}
			if plan.FromGroupIdx != plan.ToGroupIdx && groups[plan.ToGroupIdx].RejectIncoming {
				t.Fatalf("ResolveMoveToGroup entered RejectIncoming group: %+v", plan)
			}
		}

		// Test flat IdentityState & MoveSlice invariants.
		flat := testItems{{ID: item1, Disabled: flags1&4 != 0}, {ID: item2, Disabled: flags1&8 != 0}, {ID: id3}}
		var idState reordercore.IdentityState
		flatValid := reordercore.SyncItems(&idState, flat, nil)
		if flatValid {
			if item1 == "" || item2 == "" || id3 == "" || item1 == item2 || item1 == id3 || item2 == id3 {
				t.Fatalf("IdentityState accepted invalid flat IDs: %q, %q, %q", item1, item2, id3)
			}
		}
		movedFlat := reordercore.MoveSlice([]reordercore.ItemMeta(flat), int(fromIdx), int(toIdx))
		if len(movedFlat) != len(flat) {
			t.Fatalf("MoveSlice changed length: %d -> %d", len(flat), len(movedFlat))
		}
	})
}

func FuzzDragGeometryAndAutoScroll(f *testing.F) {
	nan := float32(math.NaN())
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))

	f.Add(float32(0), float32(40), float32(60), float32(40), float32(10), float32(25), float32(100), float32(500), int64(16), uint8(0), uint8(1))
	f.Add(nan, posInf, negInf, float32(0), nan, posInf, negInf, nan, int64(-10), uint8(1), uint8(2))
	f.Add(float32(-1e30), float32(1e30), float32(1e30), float32(-5), float32(1e38), float32(-1e38), float32(0), float32(0), int64(1000), uint8(2), uint8(0))

	f.Fuzz(func(t *testing.T, y0, h0, h1, h2, ptrX, ptrY, scrollY, maxScroll float32, dtMs int64, fromB, curB uint8) {
		slots := []reordercore.RowSlot{
			{ID: "a", X: 0, Y: y0, W: 200, H: h0},
			{ID: "b", X: 0, Y: y0 + h0 + 8, W: 200, H: h1},
			{ID: "c", X: 0, Y: y0 + h0 + h1 + 16, W: 200, H: h2},
		}
		from := int(fromB % 3)
		cur := int(curB % 3)

		minY, maxBot := reordercore.RowSlotsSpan(slots)
		if !isFinite(minY) || !isFinite(maxBot) {
			t.Fatalf("non-finite span: (%v, %v)", minY, maxBot)
		}
		for to := range slots {
			if ly := reordercore.SlotLandingY(slots, from, to); !isFinite(ly) {
				t.Fatalf("non-finite SlotLandingY(%d, %d) = %v", from, to, ly)
			}
		}
		visY := reordercore.ClampDragVisualY(slots, from, ptrY, h0*0.5)
		if !isFinite(visY) {
			t.Fatalf("non-finite ClampDragVisualY = %v", visY)
		}
		grab := reordercore.ComputeGrabOffsetY(ptrY, y0, minY, h0)
		if !isFinite(grab) {
			t.Fatalf("non-finite ComputeGrabOffsetY = %v", grab)
		}
		vel := reordercore.ClampVelocity(ptrY, reordercore.MaxReleaseVelocity)
		if !isFinite(vel) {
			t.Fatalf("non-finite ClampVelocity = %v", vel)
		}
		shift := reordercore.NeighborShift(cur, from, (from+1)%3, h0+8)
		if !isFinite(shift) {
			t.Fatalf("non-finite NeighborShift = %v", shift)
		}
		nearest := reordercore.NearestLandingSlotY(slots, from, cur, ptrY)
		if nearest < 0 || nearest >= len(slots) {
			t.Fatalf("NearestLandingSlotY out of range: %d", nearest)
		}
		target, raw, _ := reordercore.AllowedLandingSlot(slots, from, cur, ptrY, nil, func(f, dst int) bool { return dst != 1 })
		if target < 0 || target >= len(slots) || raw < 0 || raw >= len(slots) {
			t.Fatalf("AllowedLandingSlot out of range: target=%d raw=%d", target, raw)
		}
		topA, botA, fadeH, _ := reordercore.ScrollEdgeFade(
			reordercore.Rect{X: 0, Y: 0, W: 300, H: h1},
			reordercore.Rect{X: 0, Y: y0, W: 300, H: h2},
		)
		if !isFinite(topA) || !isFinite(botA) || !isFinite(fadeH) {
			t.Fatalf("non-finite ScrollEdgeFade: (%v, %v, %v)", topA, botA, fadeH)
		}

		// Auto-scroll must never emit NaN/Inf or panic under arbitrary timing/coordinates.
		cfg := reordercore.DefaultAutoScrollConfig(16*time.Millisecond, 40*time.Millisecond)
		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		var last time.Time
		if dtMs%2 == 0 {
			last = base
		}
		clampedMs := max(int64(-10000), min(int64(10000), dtMs))
		res := reordercore.StepAutoScroll(&last, reordercore.AutoScrollInput{
			Viewport:      reordercore.Rect{X: 0, Y: 0, W: 300, H: h1},
			ListBounds:    reordercore.Rect{X: 0, Y: y0, W: 300, H: h2},
			ScrollY:       scrollY,
			MaxScrollY:    maxScroll,
			PointerLocalX: ptrX,
			PointerLocalY: ptrY,
			Now:           base.Add(time.Duration(clampedMs) * time.Millisecond),
		}, cfg)
		if !isFinite(res.NextScrollY) {
			t.Fatalf("non-finite StepAutoScroll.NextScrollY = %v", res.NextScrollY)
		}
	})
}

func FuzzDragCommitAndMutationSequence(f *testing.F) {
	f.Add([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15})
	f.Add([]byte{1, 2, 2, 6, 8, 9, 10, 11, 12, 4, 2, 5, 7, 0})
	f.Add([]byte{3, 14, 2, 15, 6, 11, 12, 13, 1, 4, 5, 10})

	f.Fuzz(func(t *testing.T, ops []byte) {
		items := testItems{
			{ID: "a"},
			{ID: "b"},
			{ID: "c", Disabled: false},
			{ID: "d"},
		}
		var idState reordercore.IdentityState
		var drag reordercore.DragState
		reordercore.SyncItems(&idState, items, nil)
		now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

		canReorder := true
		reduced := false
		allowSurface := true
		scrollChanged := false
		rootHasPtr := true
		blockSlot0 := false
		ptrY := float32(26)
		poseScratch := make([]reordercore.RowPose, 0, 8)

		for stepIdx, op := range ops {
			if stepIdx >= 64 {
				break
			}
			now = now.Add(16 * time.Millisecond)
			n := len(items)
			listRect, rowRects := uniformRowRects(n, 40, 6, 8)
			samples := make([]reordercore.RowSample, n)
			escape := false

			allowFn := func(from, to int) bool {
				if blockSlot0 && to == 0 {
					return false
				}
				return from != to && from >= 0 && from < len(items) && to >= 0 && to < len(items)
			}

			switch op % 16 {
			case 0: // Press grip on item 0..n-1
				if n > 0 {
					idx := int(op/16) % n
					samples[idx].Grip = reordercore.SourceSample{Pressed: true}
				}
			case 1: // Press surface
				if n > 0 {
					idx := int(op/16) % n
					samples[idx].Surface = reordercore.SourceSample{Pressed: true, Dragging: true, DY: 10}
					ptrY = float32(idx*48 + 36)
				}
			case 2: // Drag active item downward/upward
				if cur := reordercore.ItemIndexByID(items, drag.PressID); cur >= 0 {
					dy := float32((int(op/16)%5 - 2) * 32)
					ptrY += dy
					sm := reordercore.SourceSample{Pressed: true, Dragging: true, DY: dy}
					if drag.FromSurface {
						samples[cur].Surface = sm
					} else {
						samples[cur].Grip = sm
					}
				}
			case 3: // Drag with NaN/Inf deltas
				if cur := reordercore.ItemIndexByID(items, drag.PressID); cur >= 0 {
					ptrY = float32(math.NaN())
					sm := reordercore.SourceSample{Pressed: true, Dragging: true, DX: float32(math.Inf(1)), DY: float32(math.NaN())}
					if drag.FromSurface {
						samples[cur].Surface = sm
					} else {
						samples[cur].Grip = sm
					}
				}
			case 4: // Escape while held
				if cur := reordercore.ItemIndexByID(items, drag.PressID); cur >= 0 {
					escape = true
					sm := reordercore.SourceSample{Pressed: true, Dragging: true}
					if drag.FromSurface {
						samples[cur].Surface = sm
					} else {
						samples[cur].Grip = sm
					}
				}
			case 5: // Release active item
				if cur := reordercore.ItemIndexByID(items, drag.PressID); cur >= 0 {
					vel := float32((int(op/16)%5 - 2) * 500)
					if op/16 == 0 {
						vel = float32(math.NaN())
					}
					sm := reordercore.SourceSample{Ended: true, EndVelY: vel, Clicked: true}
					if drag.FromSurface {
						samples[cur].Surface = sm
					} else {
						samples[cur].Grip = sm
					}
				}
			case 6: // Keyboard move
				if n > 0 {
					idx := int(op/16) % n
					dir := reordercore.KeyMoveDir((op/16)%4 + 1)
					if !items[idx].Disabled {
						reordercore.BeginKeyboardMove(&drag, items, idx, dir, allowFn, idState.ItemIDs, listRect,
							func(i int) reordercore.Rect { return rowRects[i] }, 6, 8, reduced, false, nil, nil)
					}
				}
			case 7: // Host mutates items mid-drag (shuffle or disable or duplicate ID)
				if n >= 2 {
					switch (op / 16) % 4 {
					case 0:
						items[0], items[1] = items[1], items[0]
					case 1:
						items[0].Disabled = !items[0].Disabled
					case 2:
						items[n-1].ID = ""
					case 3:
						items[n-1].ID = "d"
					}
					reordercore.SyncItems(&idState, items, drag.PruneSettles)
				}
			case 8: // Advance commit paint observation
				if p := drag.Commit; p != nil {
					verifying := p.Phase == reordercore.PhaseVerify
					valid := reordercore.CommitValidFor(p, items, nil, nil)
					drag.ObserveCommitPaint(p, verifying, canReorder && idState.IDsValid, valid)
				}
			case 9: // Reconcile and deliver commit if ready
				rec := reordercore.ReconcileCommit(&drag, &idState, items, canReorder && idState.IDsValid, reduced,
					nil, nil, 6, 8, false, nil, now, 150*time.Millisecond)
				if rec.Outcome == reordercore.ReconcileScheduleDelivery && rec.Commit != nil {
					p := rec.Commit
					valid := reordercore.CommitValidFor(p, items, nil, nil)
					drag.TryDeliverCommit(p, canReorder && idState.IDsValid, valid, func(m reordercore.Move) bool {
						return allowFn(m.From, m.To)
					}, func(m reordercore.Move) {
						if m.From < 0 || m.From >= len(items) || m.To < 0 || m.To >= len(items) || m.From == m.To {
							t.Fatalf("invalid move delivered: %+v for len=%d", m, len(items))
						}
						if items[m.From].ID != m.ID || items[m.From].Disabled {
							t.Fatalf("stale or disabled item delivered: move=%+v item=%+v", m, items[m.From])
						}
						if op&32 == 0 {
							items = reordercore.MoveSlice(items, m.From, m.To)
							reordercore.SyncItems(&idState, items, drag.PruneSettles)
						}
					})
				}
			case 10: // Toggle flags
				canReorder = !canReorder
			case 11:
				reduced = !reduced
			case 12:
				allowSurface = !allowSurface
			case 13:
				scrollChanged = !scrollChanged
			case 14:
				blockSlot0 = !blockSlot0
				rootHasPtr = !rootHasPtr
			case 15:
				drag.Cancel()
			}

			idsValid := reordercore.SyncItems(&idState, items, drag.PruneSettles)
			res := reordercore.StepDrag(&drag, items, reordercore.DragEnv{
				CanReorder:    canReorder && idsValid && len(items) > 1,
				Reduced:       reduced,
				AllowSurface:  allowSurface,
				ScrollChanged: scrollChanged,
				TopPad:        6,
				Gap:           8,
				ListBounds:    listRect,
				GestureIDs:    idState.ItemIDs,
				PollRow:       func(i int, _, _ bool) reordercore.RowSample { return samples[i] },
				PollActiveOnly: func(i int, fromSurface bool) reordercore.SourceSample {
					if fromSurface {
						return samples[i].Surface
					}
					return samples[i].Grip
				},
				RowBounds:      func(i int) reordercore.Rect { return rowRects[i] },
				EscapePressed:  func() bool { return escape },
				PointerY:       func() float32 { return ptrY },
				RootHasPointer: func() bool { return rootHasPtr },
				AllowMove:      allowFn,
				OnSelect:       func(string) {},
			})

			frame := reordercore.PlanRowPoses(&drag, poseScratch, items, res.VisualActive, res.ActiveIdx, res.TargetIdx, res.ActiveSlots, 8, reduced, now)
			poseScratch = frame.Poses
			for _, p := range frame.Poses {
				if !isFinite(p.OffsetY) || !isFinite(p.Velocity) {
					t.Fatalf("non-finite pose produced: %+v", p)
				}
			}
			if frame.LandingWell.Visible {
				r := frame.LandingWell.Rect
				if !isFinite(r.X) || !isFinite(r.Y) || !isFinite(r.W) || !isFinite(r.H) {
					t.Fatalf("non-finite landing well: %+v", r)
				}
			}
			if drag.Dragging() {
				ti := drag.TargetIndex()
				if ti < 0 || ti >= len(items) {
					t.Fatalf("TargetIndex out of bounds while dragging: %d (len=%d)", ti, len(items))
				}
			}
		}

		// Zero idle spin invariant: once idle (no drag, no commit, glow expired),
		// settling must finish within 4 frames with NeedInvalidate=false.
		drag.ResetActive()
		drag.Commit = nil
		idleTime := now.Add(time.Second)
		converged := false
		for range 5 {
			fr := reordercore.PlanRowPoses(&drag, poseScratch, items, false, -1, -1, nil, 8, false, idleTime)
			poseScratch = fr.Poses
			if !fr.NeedInvalidate && fr.DropGlowWait == 0 && len(drag.Settles) == 0 {
				converged = true
				break
			}
		}
		if !converged {
			t.Fatalf("settles failed to converge to idle: settles=%+v", drag.Settles)
		}
	})
}
