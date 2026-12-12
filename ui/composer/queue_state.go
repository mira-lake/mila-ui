package composer

import "github.com/mira-lake/mila-ui/internal/uikernel/composercore"

// EnqueueBlock appends a single-message turn block to the orchestration queue
// and returns a copy of the created block.
func (s *State) EnqueueBlock(text string, refs []Reference, atts []QueuedAttachment) TurnBlock {
	defer s.queueChanged()
	if s == nil {
		return TurnBlock{}
	}
	tracked := restoreTrackedReferences(text, refs)
	created := s.orch.orchestration.EnqueueMessage(composercore.QueuedMessage{
		Text:        text,
		References:  tracked,
		Attachments: toCoreAttachments(atts),
	})
	return snapshotTurnBlock(created)
}

// EnqueueBlockWithPolicy inserts a message turn according to source, priority,
// and optional adjacent agent-callback auto-merging. Under
// QueuePriorityAgentFirst, agent callbacks jump to the front of the queue
// (stopping only behind a checked-out head or earlier front callbacks);
// user turns never auto-merge and stay behind queued barriers.
func (s *State) EnqueueBlockWithPolicy(
	text string,
	refs []Reference,
	atts []QueuedAttachment,
	source TurnBlockSource,
	priority QueuePriority,
	autoMergeCallbacks bool,
) TurnBlock {
	defer s.queueChanged()
	if s == nil {
		return TurnBlock{}
	}
	tracked := restoreTrackedReferences(text, refs)
	created := s.orch.orchestration.EnqueueMessageWithPolicy(
		composercore.QueuedMessage{
			Text:        text,
			References:  tracked,
			Attachments: toCoreAttachments(atts),
		},
		toCoreSource(source),
		toCorePriority(priority),
		autoMergeCallbacks,
	)
	return snapshotTurnBlock(created)
}

// EnqueueBarrier appends a hard barrier block (defaulting blank labels to
// "/compact") to the orchestration queue and returns it.
func (s *State) EnqueueBarrier(label string) TurnBlock {
	defer s.queueChanged()
	if s == nil {
		return TurnBlock{}
	}
	return snapshotTurnBlock(s.orch.orchestration.EnqueueBarrier(label))
}

// EnqueueBatch appends a work batch progress card to the orchestration queue
// and returns a copy of the created block.
func (s *State) EnqueueBatch(label string, progress BatchProgress) TurnBlock {
	defer s.queueChanged()
	if s == nil {
		return TurnBlock{}
	}
	return snapshotTurnBlock(s.orch.orchestration.EnqueueBatch(label, toCoreBatch(progress)))
}

// UpdateBatch updates an existing TurnBlockBatch card's progress in place and
// returns the updated block snapshot.
func (s *State) UpdateBatch(blockID string, progress BatchProgress) (TurnBlock, bool) {
	defer s.queueChanged()
	if s == nil {
		return TurnBlock{}, false
	}
	updated, ok := s.orch.orchestration.UpdateBatch(blockID, toCoreBatch(progress))
	if !ok {
		return TurnBlock{}, false
	}
	return snapshotTurnBlock(updated), true
}

// HasActiveCheckout reports whether a queued turn block is currently checked
// out into the main composer editor for in-place modification.
func (s *State) HasActiveCheckout() bool {
	return s != nil && s.orch.orchestration.Checkout != nil
}

// CheckedOutBlockID returns the ID of the block currently being edited in the
// main composer, or "" when no checkout is active.
func (s *State) CheckedOutBlockID() string {
	if s == nil || s.orch.orchestration.Checkout == nil {
		return ""
	}
	return s.orch.orchestration.Checkout.BlockID
}

// HasStashedDraft reports whether an active checkout automatically stashed an
// unsent main composer draft that will be restored on commit or cancel.
func (s *State) HasStashedDraft() bool {
	return s.HasActiveCheckout() &&
		(s.orch.orchestration.Checkout.StashedDraft != nil || s.orch.checkoutFileStash.count() > 0)
}

// MergeBlocks merges srcID into dstID when both are message turns on the same
// side of any barrier and neither is currently checked out.
func (s *State) MergeBlocks(srcID, dstID string) bool {
	defer s.queueChanged()
	if s == nil {
		return false
	}
	ok := s.orch.orchestration.Merge(srcID, dstID)
	if ok {
		delete(s.orch.orchSelectedIDs, srcID)
	}
	return ok
}

// MergeBlockRange merges two or more selected same-side message turns into the
// earliest selected block in queue order.
func (s *State) MergeBlockRange(ids []string) bool {
	defer s.queueChanged()
	if s == nil {
		return false
	}
	ok := s.orch.orchestration.MergeRange(ids)
	if ok {
		s.orch.orchSelectedIDs = nil
	}
	return ok
}

// SplitBlock unmerges a multi-message turn block into consecutive single-message
// turn blocks in place.
func (s *State) SplitBlock(blockID string) bool {
	defer s.queueChanged()
	if s == nil {
		return false
	}
	_, ok := s.orch.orchestration.Split(blockID)
	return ok
}

// ReorderBlock moves blockID to insertIdx in the pre-move queue.
func (s *State) ReorderBlock(blockID string, insertIdx int) bool {
	defer s.queueChanged()
	if s == nil {
		return false
	}
	return s.orch.orchestration.Reorder(blockID, insertIdx)
}

// RemoveBlock removes blockID from the orchestration queue. If blockID was
// checked out, any stashed main draft is automatically restored first so unsent
// work is never lost.
func (s *State) RemoveBlock(blockID string) (TurnBlock, bool) {
	defer s.queueChanged()
	if s == nil {
		return TurnBlock{}, false
	}
	var stashed *composercore.DraftSnapshot
	checkedOut := s.orch.orchestration.IsCheckedOut(blockID)
	if checkedOut {
		stashed = s.orch.orchestration.Checkout.StashedDraft
	}
	removed, ok := s.orch.orchestration.Remove(blockID)
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orch.orchSelectedIDs, blockID)
	if checkedOut {
		s.tray.draftBox.editorEpoch++
		s.restoreDraftAfterCheckout(stashed)
	}
	return snapshotTurnBlock(removed), true
}

// SteerBlock pops blockID for immediate host execution. Checked-out blocks
// cannot be steered while actively edited.
func (s *State) SteerBlock(blockID string) (TurnBlock, bool) {
	defer s.queueChanged()
	if s == nil {
		return TurnBlock{}, false
	}
	popped, ok := s.orch.orchestration.SteerNow(blockID)
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orch.orchSelectedIDs, blockID)
	return snapshotTurnBlock(popped), true
}

// CheckoutBlock withdraws blockID into the main composer editor while pinning
// its original queue slot. If the editor already holds unsent text, references,
// or attachments, they are automatically stashed and restored when CommitCheckout
// or CancelCheckout finishes.
func (s *State) CheckoutBlock(blockID string) bool {
	defer s.queueChanged()
	if s == nil {
		return false
	}
	if s.orch.orchestration.IsCheckedOut(blockID) {
		return true
	}
	if files := s.draftFiles(); files != nil && files.PendingAsync() {
		return false
	}
	firstCheckout := !s.HasActiveCheckout()
	// Pre-check checkout eligibility before stashing live files so a rejected
	// checkout (for example on a barrier, batch, or system callback) leaves the
	// active draft and uploads untouched.
	idx := s.orch.orchestration.IndexOf(blockID)
	if idx < 0 {
		return false
	}
	target := s.orch.orchestration.Blocks[idx]
	if target.Kind != composercore.TurnBlockMessage || target.IsSystemManaged() {
		return false
	}
	curSlot := s.tray.draftBox.active
	attReset := s.att.attachmentResetEpoch
	current, fileStash, ok := s.captureDraftSnapshot(firstCheckout)
	if !ok {
		return false
	}
	block, ok := s.orch.orchestration.BeginCheckout(blockID, current)
	if !ok {
		s.abortStashedSelection(fileStash.files, fileStash, curSlot, attReset, !firstCheckout)
		return false
	}
	if firstCheckout {
		s.orch.checkoutFileStash.discard()
		s.orch.checkoutFileStash = fileStash
		s.orch.checkoutPendingText = s.att.pendingTextAnchors
		s.orch.checkoutPendingFile = s.att.pendingFileAnchors
		s.att.pendingTextAnchors = nil
		s.att.pendingFileAnchors = nil
	}
	s.tray.draftBox.editorEpoch++
	s.applyDraftSnapshot(composercore.BlockToDraft(block))
	s.ed.pendingFocusEditor = true
	return true
}

// CommitCheckout writes the current composer draft back into the checked-out
// block's exact original queue slot and restores any automatically stashed main
// draft into the editor.
func (s *State) CommitCheckout() bool {
	defer s.queueChanged()
	if s == nil || s.orch.orchestration.Checkout == nil ||
		(s.draftFiles() != nil && s.draftFiles().PendingAsync()) {
		return false
	}
	edited, _, ok := s.captureDraftSnapshot(false)
	if !ok {
		return false
	}
	restored, ok := s.orch.orchestration.CommitCheckout(edited)
	if !ok {
		return false
	}
	s.tray.draftBox.editorEpoch++
	s.restoreDraftAfterCheckout(restored)
	s.ed.pendingFocusEditor = true
	return true
}

// CancelCheckout discards edits to the checked-out block, restores the original
// block verbatim in its queue slot, and restores any automatically stashed main
// draft into the editor.
func (s *State) CancelCheckout() bool {
	defer s.queueChanged()
	if s == nil || s.orch.orchestration.Checkout == nil {
		return false
	}
	restored, ok := s.orch.orchestration.CancelCheckout()
	if !ok {
		return false
	}
	s.tray.draftBox.editorEpoch++
	s.restoreDraftAfterCheckout(restored)
	s.ed.pendingFocusEditor = true
	return true
}

// NextDispatchableBlock returns a copy of the first dispatchable block in queue
// order, skipping in-flight BatchSilent work batch cards. When the first
// dispatchable block is currently checked out, dispatch pauses and returns false.
func (s *State) NextDispatchableBlock() (TurnBlock, bool) {
	if s == nil {
		return TurnBlock{}, false
	}
	b, ok := s.orch.orchestration.NextDispatchable()
	if !ok {
		return TurnBlock{}, false
	}
	return snapshotTurnBlock(b), true
}

// PopNextBlock pops and returns the first dispatchable block in queue order,
// skipping in-flight BatchSilent work batch cards. A checked-out dispatchable
// head pauses dispatch and returns false.
func (s *State) PopNextBlock() (TurnBlock, bool) {
	defer s.queueChanged()
	if s == nil {
		return TurnBlock{}, false
	}
	b, ok := s.orch.orchestration.PopNext()
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orch.orchSelectedIDs, b.ID)
	return snapshotTurnBlock(b), true
}

// ClearUserOrchestration removes user-authored queued turns and barriers while
// preserving system-managed agent callbacks and work batch cards, ending any
// active checkout and restoring any stashed main draft into the editor.
func (s *State) ClearUserOrchestration() {
	defer s.queueChanged()
	if s == nil {
		return
	}
	checkedOut := s.HasActiveCheckout()
	stashed := s.orch.orchestration.ClearUserBlocks()
	s.finishClearOrchestration(checkedOut, stashed)
}

// ClearOrchestration removes all queued blocks and ends any active checkout,
// restoring any automatically stashed main draft into the editor.
func (s *State) ClearOrchestration() {
	defer s.queueChanged()
	if s == nil {
		return
	}
	checkedOut := s.HasActiveCheckout()
	stashed := s.orch.orchestration.Clear()
	s.finishClearOrchestration(checkedOut, stashed)
}

func (s *State) finishClearOrchestration(checkedOut bool, stashed *composercore.DraftSnapshot) {
	s.orch.orchMoreOpen = false
	s.orch.orchSelectedIDs = nil
	s.orch.orchFocusID = ""
	s.orch.orchPreview = orchPreviewState{}
	s.orch.orchRemoval = orchRemovalMotion{}
	s.orch.orchScrollAnchor = orchScrollAnchor{}
	s.orch.orchDrag.resetActive()
	if checkedOut {
		s.tray.draftBox.editorEpoch++
		s.restoreDraftAfterCheckout(stashed)
	}
}
