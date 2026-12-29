package composer

import "github.com/mira-lake/mila-ui/internal/uikernel/composercore"

// EnqueueBlock appends a single-message turn block to the orchestration queue
// and returns a copy of the created block.
func (s *State) EnqueueBlock(text string, refs []Reference, atts []QueuedAttachment) TurnBlock {
	if s == nil || s.closed {
		return TurnBlock{}
	}
	return finishEnqueue(s, s.orch.orchestration.EnqueueMessage(composercore.QueuedMessage{
		Text:        text,
		References:  restoreTrackedReferences(text, refs),
		Attachments: toCoreAttachments(atts),
	}))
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
	if s == nil || s.closed {
		return TurnBlock{}
	}
	tracked := restoreTrackedReferences(text, refs)
	return finishEnqueue(s, s.orch.orchestration.EnqueueMessageWithPolicy(
		composercore.QueuedMessage{
			Text:        text,
			References:  tracked,
			Attachments: toCoreAttachments(atts),
		},
		toCoreSource(source),
		toCorePriority(priority),
		autoMergeCallbacks,
	))
}

// EnqueueBarrier appends a hard barrier block (defaulting blank labels to
// "/compact") to the orchestration queue and returns it.
func (s *State) EnqueueBarrier(label string) TurnBlock {
	if s == nil || s.closed {
		return TurnBlock{}
	}
	return finishEnqueue(s, s.orch.orchestration.EnqueueBarrier(label))
}

// EnqueueBatch appends a work batch progress card to the orchestration queue
// and returns a copy of the created block.
func (s *State) EnqueueBatch(label string, progress BatchProgress) TurnBlock {
	if s == nil || s.closed {
		return TurnBlock{}
	}
	return finishEnqueue(s, s.orch.orchestration.EnqueueBatch(label, toCoreBatch(progress)))
}

func finishEnqueue(s *State, created composercore.TurnBlock) TurnBlock {
	if s.orch.orchUserEnqueue && created.ID != "" {
		s.orch.orchUserEnqueue = false
		s.orch.orchRevealID = created.ID
	}
	s.queueChanged()
	return snapshotTurnBlock(created)
}

func sameCoreBatchProgress(a, b *composercore.BatchProgress) bool {
	if a == nil || b == nil {
		return a == b
	}
	if a.Completed != b.Completed || a.Total != b.Total || a.Failed != b.Failed ||
		a.PendingAsk != b.PendingAsk || a.Status != b.Status || a.Summary != b.Summary ||
		len(a.Items) != len(b.Items) {
		return false
	}
	for i := range a.Items {
		if a.Items[i] != b.Items[i] {
			return false
		}
	}
	return true
}

// UpdateBatch updates an existing TurnBlockBatch card's progress in place and
// returns the updated block snapshot.
func (s *State) UpdateBatch(blockID string, progress BatchProgress) (TurnBlock, bool) {
	if s == nil || s.closed {
		return TurnBlock{}, false
	}
	q := &s.orch.orchestration
	idx := q.IndexOf(blockID)
	if idx < 0 || q.Blocks[idx].Kind != composercore.TurnBlockBatch {
		return TurnBlock{}, false
	}
	prev := q.Blocks[idx].Batch
	next := toCoreBatch(progress)
	if sameCoreBatchProgress(prev, &next) {
		return snapshotTurnBlock(q.Blocks[idx]), true
	}
	updated, ok := q.UpdateBatch(blockID, next)
	if !ok {
		return TurnBlock{}, false
	}
	if !sameCoreBatchProgress(prev, updated.Batch) {
		if s.mountedOptions != nil && s.mountedOptions.Orchestration.HideBatchCards {
			s.Refresh()
		} else {
			s.queueChanged()
		}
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
	if s == nil || s.closed {
		return false
	}
	ok := s.orch.orchestration.Merge(srcID, dstID)
	if ok {
		delete(s.orch.orchSelectedIDs, srcID)
		s.queueChanged()
	}
	return ok
}

// MergeBlockRange merges two or more selected same-side message turns into the
// earliest selected block in queue order.
func (s *State) MergeBlockRange(ids []string) bool {
	if s == nil || s.closed {
		return false
	}
	ok := s.orch.orchestration.MergeRange(ids)
	if ok {
		s.orch.orchSelectedIDs = nil
		s.queueChanged()
	}
	return ok
}

// SplitBlock unmerges a multi-message turn block into consecutive single-message
// turn blocks in place.
func (s *State) SplitBlock(blockID string) bool {
	if s == nil || s.closed {
		return false
	}
	_, ok := s.orch.orchestration.Split(blockID)
	if ok {
		s.queueChanged()
	}
	return ok
}

// ReorderBlock moves blockID to insertIdx in the pre-move queue.
func (s *State) ReorderBlock(blockID string, insertIdx int) bool {
	if s == nil || s.closed {
		return false
	}
	ok := s.orch.orchestration.Reorder(blockID, insertIdx)
	if ok {
		s.queueChanged()
	}
	return ok
}

// RemoveBlock removes blockID from the orchestration queue. If blockID was
// checked out, any stashed main draft is automatically restored first so unsent
// work is never lost.
func (s *State) RemoveBlock(blockID string) (TurnBlock, bool) {
	if s == nil || s.closed {
		return TurnBlock{}, false
	}
	var stashed *composercore.DraftSnapshot
	checkedOut := s.orch.orchestration.IsCheckedOut(blockID)
	if checkedOut {
		if !s.canDiscardCheckoutEdits() {
			return TurnBlock{}, false
		}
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
	s.queueChanged()
	return snapshotTurnBlock(removed), true
}

// SteerBlock pops blockID for immediate host execution. Checked-out blocks
// cannot be steered while actively edited.
func (s *State) SteerBlock(blockID string) (TurnBlock, bool) {
	if s == nil || s.closed {
		return TurnBlock{}, false
	}
	popped, ok := s.orch.orchestration.SteerNow(blockID)
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orch.orchSelectedIDs, blockID)
	s.queueChanged()
	return snapshotTurnBlock(popped), true
}

// CheckoutBlock withdraws blockID into the main composer editor while pinning
// its original queue slot. If the editor already holds unsent text, references,
// or attachments, they are automatically stashed and restored when CommitCheckout
// or CancelCheckout finishes. A merged turn opens on the first message.
// Text, references and attachments belong to the current message only.
// Checking out the same ID is a no-op. Switching to another turn saves
// nonempty edits and retains the originals of any cleared messages.
// Pending file preparation blocks checkout. Rebind the original file source
// before switching or ending a checkout.
func (s *State) CheckoutBlock(blockID string) bool {
	if s == nil || s.closed {
		return false
	}
	if s.orch.orchestration.IsCheckedOut(blockID) {
		return true
	}
	if s.pendingFiles(s.draftFiles()) {
		return false
	}
	firstCheckout := !s.HasActiveCheckout()
	if firstCheckout && s.tray.draftBox.detachedFiles {
		return false
	}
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
	if !firstCheckout && !s.checkoutFilesAvailable() {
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
	}
	delete(s.orch.orchSelectedIDs, blockID)
	// A fading preview below a top-aligned rail can cover the new editor.
	s.orch.orchPreview = orchPreviewState{}
	msg := block.Messages[0]
	s.openCheckoutMessage(composercore.DraftSnapshot{
		Text: msg.Text, References: msg.References, Attachments: msg.Attachments,
	})
	s.queueChanged()
	return true
}

func (s *State) openCheckoutMessage(draft composercore.DraftSnapshot) {
	s.tray.draftBox.editorEpoch++
	draft.Attachments = normalizeCheckoutCards(draft.Attachments)
	s.applyDraftSnapshotWithStash(draft, draftFileStash{})
	s.ed.pendingFocusEditor = true
}

func (s *State) selectCheckoutMessage(index int) {
	checkout := s.orch.orchestration.Checkout
	if s.closed || checkout == nil || !s.checkoutFilesAvailable() || s.pendingFiles(s.draftFiles()) {
		return
	}
	current, _, ok := s.captureDraftSnapshot(false)
	if !ok {
		return
	}
	if draft, ok := checkout.SelectMessage(index, current); ok {
		s.openCheckoutMessage(draft)
		s.Refresh()
	}
}

// CommitCheckout saves all edits in the checked-out turn and restores the
// stashed main draft. Clearing a message removes just that message. Clearing
// the last message removes the turn. Pending file preparation blocks commit.
// Commit returns false if another owner has taken over the file selection.
func (s *State) CommitCheckout() bool {
	if s == nil || s.closed || s.orch.orchestration.Checkout == nil || !s.checkoutFilesAvailable() ||
		s.pendingFiles(s.draftFiles()) {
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
	return s.finishCheckout(restored)
}

// CancelCheckout discards edits to the checked-out block, restores the original
// block verbatim in its queue slot, and restores any automatically stashed main
// draft into the editor. Edits saved by switching to this block are unaffected.
// After a file takeover, cancellation leaves the new files intact and discards the stashed files.
func (s *State) CancelCheckout() bool {
	if s == nil || s.closed || s.orch.orchestration.Checkout == nil ||
		!s.checkoutFilesLost(s.orch.checkoutFileStash.files) && !s.checkoutFilesAvailable() {
		return false
	}
	restored, ok := s.orch.orchestration.CancelCheckout()
	if !ok {
		return false
	}
	s.tray.draftBox.editorEpoch++
	return s.finishCheckout(restored)
}

func (s *State) finishCheckout(restored *composercore.DraftSnapshot) bool {
	s.restoreDraftAfterCheckout(restored)
	if s.closed {
		return false
	}
	s.ed.pendingFocusEditor = true
	s.queueChanged()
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
	if s == nil || s.closed {
		return TurnBlock{}, false
	}
	b, ok := s.orch.orchestration.PopNext()
	if !ok {
		return TurnBlock{}, false
	}
	delete(s.orch.orchSelectedIDs, b.ID)
	s.queueChanged()
	return snapshotTurnBlock(b), true
}

// ClearUserOrchestration removes user-authored queued turns and barriers while
// preserving system-managed agent callbacks and work batch cards, ending any
// active checkout and restoring any stashed main draft into the editor.
func (s *State) ClearUserOrchestration() {
	if s == nil || s.closed || s.HasActiveCheckout() && !s.canDiscardCheckoutEdits() {
		return
	}
	checkedOut := s.HasActiveCheckout()
	before := len(s.orch.orchestration.Blocks)
	hadUI := checkedOut || s.orch.orchMoreOpen || len(s.orch.orchSelectedIDs) > 0 || s.orch.orchFocusID != ""
	stashed := s.orch.orchestration.ClearUserBlocks()
	s.finishClearOrchestration(checkedOut, stashed)
	if hadUI || len(s.orch.orchestration.Blocks) != before {
		s.queueChanged()
	}
}

// ClearOrchestration removes all queued blocks and ends any active checkout,
// restoring any automatically stashed main draft into the editor.
func (s *State) ClearOrchestration() {
	if s == nil || s.closed || s.HasActiveCheckout() && !s.canDiscardCheckoutEdits() {
		return
	}
	checkedOut := s.HasActiveCheckout()
	hadState := checkedOut || len(s.orch.orchestration.Blocks) > 0 || s.orch.orchMoreOpen || len(s.orch.orchSelectedIDs) > 0 || s.orch.orchFocusID != ""
	stashed := s.orch.orchestration.Clear()
	if scroll := s.orch.orchScroll; scroll != nil {
		scroll.ScrollTo(0, 0)
	}
	s.finishClearOrchestration(checkedOut, stashed)
	if hadState {
		s.queueChanged()
	}
}

func (s *State) finishClearOrchestration(checkedOut bool, stashed *composercore.DraftSnapshot) {
	s.orch.orchMoreOpen = false
	s.orch.orchSelectedIDs = nil
	s.orch.orchFocusID = ""
	s.orch.orchPreview = orchPreviewState{}
	s.orch.orchRemoval = orchRemovalMotion{}
	s.orch.orchScrollAnchor = orchScrollAnchor{}
	s.orch.orchRevealID = ""
	s.orch.orchDrag.resetActive()
	if checkedOut {
		s.tray.draftBox.editorEpoch++
		s.restoreDraftAfterCheckout(stashed)
	}
}
