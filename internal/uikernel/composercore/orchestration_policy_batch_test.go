package composercore

import "testing"

func TestOrchestrationBatchBlockSemantics(t *testing.T) {
	var q OrchestrationQueue
	batch := q.EnqueueBatch("Parallel audit", BatchProgress{
		Completed: 5,
		Total:     8,
		Status:    BatchSilent,
		Summary:   "5 of 8 done",
		Items:     []string{"worker-a", "worker-b"},
	})
	turn := q.EnqueueMessage(QueuedMessage{Text: "follow-up"})

	if q.BatchCount() != 1 || q.TurnCount() != 1 || q.Len() != 2 {
		t.Fatalf("counts: batches=%d turns=%d len=%d", q.BatchCount(), q.TurnCount(), q.Len())
	}
	if batch.Kind != TurnBlockBatch || batch.Batch == nil || batch.Batch.Completed != 5 || batch.Batch.Total != 8 {
		t.Fatalf("unexpected batch block: %+v", batch)
	}

	// Silent batch is skipped by automatic dispatch so ready turns behind it keep running,
	// while rejecting steering, checkout, and merging.
	if next, ok := q.NextDispatchable(); !ok || next.ID != turn.ID {
		t.Fatalf("NextDispatchable should skip silent batch and return ready turn: got (%+v, %v), want %q", next, ok, turn.ID)
	}
	if _, ok := q.SteerNow(batch.ID); ok {
		t.Fatal("silent batch must not be steerable")
	}
	if _, ok := q.BeginCheckout(batch.ID, DraftSnapshot{}); ok {
		t.Fatal("batch card must not be checked out into editor")
	}
	if ok, reason := q.CanMerge(turn.ID, batch.ID); ok || reason != "batch" {
		t.Fatalf("CanMerge(turn, batch) = (%v, %q), want (false, batch)", ok, reason)
	}

	// PopNext skips the silent batch and dispatches the ready user turn behind it.
	if next, ok := q.PopNext(); !ok || next.ID != turn.ID {
		t.Fatalf("PopNext = (%+v, %v), want %q", next, ok, turn.ID)
	}
	// With only the silent batch remaining, automatic dispatch pauses cleanly.
	if _, ok := q.NextDispatchable(); ok {
		t.Fatal("silent batch alone must not be dispatchable")
	}

	// Updating batch to BatchReady makes it dispatchable and steerable.
	updated, ok := q.UpdateBatch(batch.ID, BatchProgress{
		Completed: 8,
		Total:     8,
		Status:    BatchReady,
		Summary:   "all done",
	})
	if !ok || updated.Batch == nil || updated.Batch.Status != BatchReady || updated.Batch.Completed != 8 {
		t.Fatalf("UpdateBatch failed: %+v ok=%v", updated, ok)
	}
	if next, ok := q.NextDispatchable(); !ok || next.ID != batch.ID {
		t.Fatalf("ready batch should be dispatchable: %+v ok=%v", next, ok)
	}
	if popped, ok := q.PopNext(); !ok || popped.ID != batch.ID {
		t.Fatalf("PopNext ready batch failed: %+v ok=%v", popped, ok)
	}
}

func TestOrchestrationQueuePriorityAndAutoMerge(t *testing.T) {
	t.Run("agent_first_and_auto_merge", func(t *testing.T) {
		var q OrchestrationQueue
		u1 := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "user 1"}, TurnSourceUser, QueuePriorityAgentFirst, true)
		u2 := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "user 2"}, TurnSourceUser, QueuePriorityAgentFirst, true)
		if q.Len() != 2 || len(q.Blocks[0].Messages) != 1 {
			t.Fatalf("user turns must never auto-merge: %+v", q.Blocks)
		}
		cb1 := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb 1"}, TurnSourceAgentCallback, QueuePriorityAgentFirst, true)
		if q.Blocks[0].ID != cb1.ID || q.Blocks[1].ID != u1.ID || q.Blocks[2].ID != u2.ID {
			t.Fatalf("agent callback did not jump ahead of user turns: %+v", q.Blocks)
		}
		// Second adjacent agent callback auto-merges into cb1.
		cbMerged := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb 2"}, TurnSourceAgentCallback, QueuePriorityAgentFirst, true)
		if cbMerged.ID != cb1.ID || len(cbMerged.Messages) != 2 || q.Len() != 3 {
			t.Fatalf("adjacent agent callback did not auto-merge: %+v len=%d", cbMerged, q.Len())
		}
	})

	t.Run("agent_first_jumps_to_front_ahead_of_barriers", func(t *testing.T) {
		var q OrchestrationQueue
		u1 := q.EnqueueMessage(QueuedMessage{Text: "before barrier"})
		q.EnqueueBarrier("/compact")
		u2 := q.EnqueueMessage(QueuedMessage{Text: "after barrier"})
		cb1 := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb 1"}, TurnSourceAgentCallback, QueuePriorityAgentFirst, false)
		// Under QueuePriorityAgentFirst, program callbacks jump directly to the front
		// ahead of pending user turns and queued /compact barriers.
		if len(q.Blocks) != 4 || q.Blocks[0].ID != cb1.ID || q.Blocks[1].ID != u1.ID || q.Blocks[2].Kind != TurnBlockBarrier || q.Blocks[3].ID != u2.ID {
			t.Fatalf("callback did not jump to front: %+v", q.Blocks)
		}
		// A second unmerged callback stays right after existing front callbacks.
		cb2 := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb 2"}, TurnSourceAgentCallback, QueuePriorityAgentFirst, false)
		if len(q.Blocks) != 5 || q.Blocks[0].ID != cb1.ID || q.Blocks[1].ID != cb2.ID || q.Blocks[2].ID != u1.ID {
			t.Fatalf("second front callback misplaced: %+v", q.Blocks)
		}
	})

	t.Run("agent_first_respects_checked_out_head", func(t *testing.T) {
		var q OrchestrationQueue
		u1 := q.EnqueueMessage(QueuedMessage{Text: "head editing"})
		if _, ok := q.BeginCheckout(u1.ID, DraftSnapshot{}); !ok {
			t.Fatal("failed to check out head user turn")
		}
		cb := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb"}, TurnSourceAgentCallback, QueuePriorityAgentFirst, false)
		if len(q.Blocks) != 2 || q.Blocks[0].ID != u1.ID || q.Blocks[1].ID != cb.ID {
			t.Fatalf("callback displaced checked-out head: %+v", q.Blocks)
		}
	})

	t.Run("system_protection_and_clear_user_blocks", func(t *testing.T) {
		var q OrchestrationQueue
		u1 := q.EnqueueMessage(QueuedMessage{Text: "user 1"})
		cb := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb"}, TurnSourceAgentCallback, QueuePriorityAgentFirst, false)
		batch := q.EnqueueBatch("Audit", BatchProgress{Completed: 3, Total: 5, Status: BatchSilent})
		q.EnqueueBarrier("/compact")

		if !cb.IsSystemManaged() || !batch.IsSystemManaged() || u1.IsSystemManaged() {
			t.Fatal("unexpected IsSystemManaged classification")
		}
		if _, ok := q.BeginCheckout(cb.ID, DraftSnapshot{}); ok {
			t.Fatal("system callback must not be checked out for editing")
		}
		if ok, reason := q.CanMerge(u1.ID, cb.ID); ok || reason != "system" {
			t.Fatalf("CanMerge(user, callback) = (%v, %q), want (false, system)", ok, reason)
		}
		if ok, reason := q.CanMerge(cb.ID, u1.ID); ok || reason != "system" {
			t.Fatalf("CanMerge(callback, user) = (%v, %q), want (false, system)", ok, reason)
		}

		// ClearUserBlocks removes user turns and barriers while preserving system callbacks and batches.
		q.ClearUserBlocks()
		if len(q.Blocks) != 2 || q.Blocks[0].ID != cb.ID || q.Blocks[1].ID != batch.ID {
			t.Fatalf("ClearUserBlocks did not preserve system blocks: %+v", q.Blocks)
		}
	})

	t.Run("merge_range_and_split_protect_system_blocks", func(t *testing.T) {
		var q OrchestrationQueue
		u1 := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "user A"}, TurnSourceUser, QueuePriorityFIFO, true)
		cb := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb 1"}, TurnSourceAgentCallback, QueuePriorityFIFO, true)
		cbMerged := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb 2"}, TurnSourceAgentCallback, QueuePriorityFIFO, true)
		u2 := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "user B"}, TurnSourceUser, QueuePriorityFIFO, true)
		batch := q.EnqueueBatch("Audit", BatchProgress{Completed: 2, Total: 4, Status: BatchSilent})

		if cbMerged.ID != cb.ID || len(cbMerged.Messages) != 2 {
			t.Fatalf("expected auto-merged callback, got %+v", cbMerged)
		}
		// MergeRange must reject spans containing a selected system callback or work batch.
		if q.MergeRange([]string{u1.ID, cb.ID, u2.ID}) {
			t.Fatal("MergeRange must reject selected system callback")
		}
		if q.MergeRange([]string{u1.ID, batch.ID, u2.ID}) {
			t.Fatal("MergeRange must reject selected work batch")
		}
		// Split must reject system-managed callback blocks.
		if _, ok := q.Split(cb.ID); ok {
			t.Fatal("Split must reject system-managed callback block")
		}

		// ClearUserBlocks must zero truncated tail elements so large user payloads are GC-eligible.
		bigPayload := make([]byte, 1024)
		uBig := q.EnqueueMessage(QueuedMessage{
			Text:        "big user turn",
			Attachments: []QueuedAttachment{{ID: "big-1", Kind: "file", Name: "big.bin", Content: bigPayload}},
		})
		_ = uBig
		capBefore := cap(q.Blocks)
		q.ClearUserBlocks()
		if len(q.Blocks) != 2 || q.Blocks[0].ID != cb.ID || q.Blocks[1].ID != batch.ID {
			t.Fatalf("ClearUserBlocks unexpected remaining blocks: %+v", q.Blocks)
		}
		if capBefore > len(q.Blocks) {
			tail := q.Blocks[:capBefore][len(q.Blocks):]
			for i, cleared := range tail {
				if cleared.ID != "" || len(cleared.Messages) != 0 || cleared.Batch != nil {
					t.Fatalf("ClearUserBlocks left stale tail element at %d: %+v", i, cleared)
				}
			}
		}
	})

	t.Run("user_first", func(t *testing.T) {
		var q OrchestrationQueue
		cb := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb"}, TurnSourceAgentCallback, QueuePriorityUserFirst, false)
		u := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "user"}, TurnSourceUser, QueuePriorityUserFirst, false)
		if q.Blocks[0].ID != u.ID || q.Blocks[1].ID != cb.ID {
			t.Fatalf("user turn did not jump ahead of callback: %+v", q.Blocks)
		}
	})
}

func TestUserFirstOnlyPassesTrailingCallbacks(t *testing.T) {
	var q OrchestrationQueue
	for _, id := range []string{"first", "user", "last"} {
		source := TurnSourceAgentCallback
		if id == "user" {
			source = TurnSourceUser
		}
		q.EnqueueMessageWithPolicy(QueuedMessage{ID: id}, source, QueuePriorityFIFO, false)
	}
	q.EnqueueMessageWithPolicy(QueuedMessage{ID: "new"}, TurnSourceUser, QueuePriorityUserFirst, false)
	for i, want := range []string{"first", "user", "new", "last"} {
		if got := q.Blocks[i].Messages[0].ID; got != want {
			t.Errorf("position %d = %q, want %q", i, got, want)
		}
	}
}

func TestSplitSkipsReservedTurnIDs(t *testing.T) {
	q := OrchestrationQueue{Blocks: []TurnBlock{{ID: "tb-1", Kind: TurnBlockMessage, Messages: []QueuedMessage{{ID: "tb-2"}, {ID: "tb-4"}, {ID: "other"}}}}}
	got, ok := q.Split("tb-1")
	if !ok || len(got) != 3 || got[1].ID != "tb-3" || got[2].ID != "tb-5" {
		t.Fatalf("split = %+v", got)
	}
}
