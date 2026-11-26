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

	// Silent batch at head pauses automatic dispatch and rejects steering, checkout, and merging.
	if _, ok := q.NextDispatchable(); ok {
		t.Fatal("silent batch at head must not be dispatchable")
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

	// Reordering moves user turn ahead of the silent batch cleanly.
	if !q.Reorder(turn.ID, 0) {
		t.Fatal("failed to reorder user turn ahead of batch")
	}
	if next, ok := q.PopNext(); !ok || next.ID != turn.ID {
		t.Fatalf("PopNext = (%+v, %v), want %q", next, ok, turn.ID)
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

	t.Run("barrier_and_checkout_fence", func(t *testing.T) {
		var q OrchestrationQueue
		u1 := q.EnqueueMessage(QueuedMessage{Text: "before barrier"})
		q.EnqueueBarrier("/compact")
		u2 := q.EnqueueMessage(QueuedMessage{Text: "after barrier"})
		cb := q.EnqueueMessageWithPolicy(QueuedMessage{Text: "cb after barrier"}, TurnSourceAgentCallback, QueuePriorityAgentFirst, false)
		// Callback inserts ahead of u2, NOT ahead of barrier or u1.
		if len(q.Blocks) != 4 || q.Blocks[0].ID != u1.ID || q.Blocks[1].Kind != TurnBlockBarrier || q.Blocks[2].ID != cb.ID || q.Blocks[3].ID != u2.ID {
			t.Fatalf("callback crossed barrier fence: %+v", q.Blocks)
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
