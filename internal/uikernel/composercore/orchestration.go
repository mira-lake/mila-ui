package composercore

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TurnBlockKind identifies the kind of turn in the queue.
type TurnBlockKind uint8

const (
	// TurnBlockMessage contains one or more queued messages.
	TurnBlockMessage TurnBlockKind = iota
	// TurnBlockBarrier separates messages that may be merged.
	TurnBlockBarrier
	// TurnBlockBatch tracks a parallel background work batch in the queue.
	TurnBlockBatch
)

// TurnBlockSource classifies who originated a queued message block.
type TurnBlockSource uint8

const (
	// TurnSourceUser marks a message submitted by the user.
	TurnSourceUser TurnBlockSource = iota
	// TurnSourceAgentCallback marks an asynchronous completion or callback from an agent task.
	TurnSourceAgentCallback
)

// QueuePriority chooses where newly enqueued message turns are placed relative
// to pending user turns and agent callbacks after the last barrier.
type QueuePriority uint8

const (
	// QueuePriorityAgentFirst places agent callbacks ahead of pending user turns
	// while preserving arrival order within each group.
	QueuePriorityAgentFirst QueuePriority = iota
	// QueuePriorityFIFO appends every newly enqueued turn at the tail.
	QueuePriorityFIFO
	// QueuePriorityUserFirst places user turns ahead of pending agent callbacks
	// while preserving arrival order within each group.
	QueuePriorityUserFirst
)

// BatchStatus classifies the readiness of a TurnBlockBatch block.
type BatchStatus uint8

const (
	// BatchSilent indicates an in-flight batch collecting progress quietly
	// without dispatching yet.
	BatchSilent BatchStatus = iota
	// BatchReady indicates the batch finished and is ready to dispatch.
	BatchReady
	// BatchAttention indicates one or more batch items failed or need input.
	BatchAttention
)

// BatchProgress describes the aggregate progress of a TurnBlockBatch block.
type BatchProgress struct {
	Completed  int
	Total      int
	Failed     int
	PendingAsk int
	Status     BatchStatus
	Summary    string
	Items      []string
}

// Clone returns an independent copy of p.
func (p BatchProgress) Clone() BatchProgress {
	p.Items = slices.Clone(p.Items)
	return p
}

const defaultBarrierLabel = "/compact"

// QueuedAttachment identifies an attachment carried by a queued message or draft.
type QueuedAttachment struct {
	ID       string
	Kind     string
	Name     string
	Subtitle string
	// Content is opaque, immutable attachment data owned by the caller.
	Content any
}

// QueuedMessage holds the content of one queued message.
type QueuedMessage struct {
	ID          string
	Text        string
	References  []TrackedRef
	Attachments []QueuedAttachment
}

// TurnBlock is a dispatchable turn, hard barrier, or work batch card.
type TurnBlock struct {
	ID       string
	Kind     TurnBlockKind
	Source   TurnBlockSource
	Label    string
	Messages []QueuedMessage
	Batch    *BatchProgress
}

// DraftSnapshot holds the text, references, and attachments in the editor.
type DraftSnapshot struct {
	Text                  string
	References            []TrackedRef
	Attachments           []QueuedAttachment
	ExcludedAttachmentIDs []string
}

// HasContent reports whether the draft contains non-whitespace text, references,
// or attachments.
func (d DraftSnapshot) HasContent() bool {
	return strings.TrimSpace(d.Text) != "" || len(d.References) > 0 || len(d.Attachments) > 0
}

// Clone returns an independent copy of the draft.
func (d DraftSnapshot) Clone() DraftSnapshot {
	// Preserve an explicitly empty slice when cloning a snapshot.
	if len(d.References) > 0 {
		d.References = CloneTrackedRefs(d.References)
	} else {
		d.References = slices.Clone(d.References)
	}
	d.Attachments = slices.Clone(d.Attachments)
	d.ExcludedAttachmentIDs = slices.Clone(d.ExcludedAttachmentIDs)
	return d
}

func (m QueuedMessage) clone() QueuedMessage {
	draft := DraftSnapshot{References: m.References, Attachments: m.Attachments}.Clone()
	m.References = draft.References
	m.Attachments = draft.Attachments
	return m
}

// CheckoutSession records the block being edited and the draft to restore when
// editing ends. The checked-out block stays in the queue until explicitly moved
// or removed.
type CheckoutSession struct {
	BlockID      string
	Original     TurnBlock
	StashedDraft *DraftSnapshot
}

// OrchestrationQueue holds pending turns and the active checkout. Its zero
// value is an empty queue.
type OrchestrationQueue struct {
	Blocks   []TurnBlock
	Checkout *CheckoutSession
	nextSeq  uint64
}

// CloneTurnBlock returns an independent copy of a block and its messages.
func CloneTurnBlock(b TurnBlock) TurnBlock {
	b.Messages = slices.Clone(b.Messages)
	for i, msg := range b.Messages {
		b.Messages[i] = msg.clone()
	}
	if b.Batch != nil {
		cp := b.Batch.Clone()
		b.Batch = &cp
	}
	return b
}

func cloneTurnBlocks(blocks []TurnBlock) []TurnBlock {
	cloned := slices.Clone(blocks)
	for i, block := range blocks {
		cloned[i] = CloneTurnBlock(block)
	}
	return cloned
}

// Clone returns an independent copy of the queue and its active checkout.
func (q *OrchestrationQueue) Clone() OrchestrationQueue {
	cloned := *q
	cloned.Blocks = cloneTurnBlocks(q.Blocks)
	if q.Checkout != nil {
		session := *q.Checkout
		session.Original = CloneTurnBlock(session.Original)
		if session.StashedDraft != nil {
			draft := session.StashedDraft.Clone()
			session.StashedDraft = &draft
		}
		cloned.Checkout = &session
	}
	return cloned
}

// Len returns the number of blocks, including barriers.
func (q *OrchestrationQueue) Len() int {
	return len(q.Blocks)
}

// TurnCount returns the number of message turns.
func (q *OrchestrationQueue) TurnCount() int {
	count := 0
	for _, block := range q.Blocks {
		if block.Kind == TurnBlockMessage {
			count++
		}
	}
	return count
}

// MessageCount returns the number of messages in all message turns.
func (q *OrchestrationQueue) MessageCount() int {
	count := 0
	for _, block := range q.Blocks {
		if block.Kind == TurnBlockMessage {
			count += len(block.Messages)
		}
	}
	return count
}

// BatchCount returns the number of work batch cards in the queue.
func (q *OrchestrationQueue) BatchCount() int {
	count := 0
	for _, block := range q.Blocks {
		if block.Kind == TurnBlockBatch {
			count++
		}
	}
	return count
}

// IndexOf returns a block's position, or -1 if it is missing.
func (q *OrchestrationQueue) IndexOf(blockID string) int {
	return slices.IndexFunc(q.Blocks, func(b TurnBlock) bool { return b.ID == blockID })
}

// Block returns an independent copy of the identified block.
func (q *OrchestrationQueue) Block(blockID string) (TurnBlock, bool) {
	idx := q.IndexOf(blockID)
	if idx < 0 {
		return TurnBlock{}, false
	}
	return CloneTurnBlock(q.Blocks[idx]), true
}

// IsCheckedOut reports whether the identified block is being edited.
func (q *OrchestrationQueue) IsCheckedOut(blockID string) bool {
	return q.Checkout != nil && q.Checkout.BlockID == blockID
}

// ShortLabel returns a barrier's label or the first non-empty line of a
// message turn, with leading whitespace removed. A positive maxRunes limits
// the message label length, including the ellipsis.
func (q *OrchestrationQueue) ShortLabel(blockID string, maxRunes int) string {
	idx := q.IndexOf(blockID)
	if idx < 0 {
		return ""
	}
	return q.Blocks[idx].ShortLabel(maxRunes)
}

// ShortLabel returns this block's display label, limiting message titles to maxRunes.
func (block TurnBlock) ShortLabel(maxRunes int) string {
	if block.Kind == TurnBlockBarrier {
		return barrierLabel(block.Label)
	}
	if block.Kind == TurnBlockBatch {
		return truncateMessageLabel(strings.TrimSpace(block.Label), maxRunes)
	}
	for _, msg := range block.Messages {
		for line := range strings.SplitSeq(msg.Text, "\n") {
			line = strings.TrimLeftFunc(strings.TrimSuffix(line, "\r"), unicode.IsSpace)
			if line != "" {
				return truncateMessageLabel(line, maxRunes)
			}
		}
	}
	return ""
}

func truncateMessageLabel(line string, maxRunes int) string {
	if maxRunes <= 0 || len(line) <= maxRunes {
		return line
	}
	cut, _ := runeToByteOffset(line, maxRunes-1)
	_, width := utf8.DecodeRuneInString(line[cut:])
	if cut+width == len(line) {
		return line
	}
	prefix := line[:cut]
	// Truncated labels display one replacement rune per malformed byte.
	if !utf8.ValidString(prefix) {
		prefix = string([]rune(prefix))
	}
	return prefix + "…"
}

func barrierLabel(label string) string {
	if strings.TrimSpace(label) == "" {
		return defaultBarrierLabel
	}
	return label
}

func (q *OrchestrationQueue) nextID(prefix, reserved string) string {
	for {
		q.nextSeq++
		id := prefix + strconv.FormatUint(q.nextSeq, 10)
		if id != reserved && !q.hasID(id) {
			return id
		}
	}
}

func (q *OrchestrationQueue) hasID(id string) bool {
	for _, block := range q.Blocks {
		if block.ID == id {
			return true
		}
		for _, msg := range block.Messages {
			if msg.ID == id {
				return true
			}
		}
	}
	return false
}

// IsSystemManaged reports whether the block originates from background runtime
// orchestration (agent callbacks or work batch cards) and should be protected
// from accidental user deletion, text checkout, or merging with user turns.
func (block TurnBlock) IsSystemManaged() bool {
	return block.Kind == TurnBlockBatch || (block.Kind == TurnBlockMessage && block.Source == TurnSourceAgentCallback)
}

// EnqueueMessage appends a user message turn and returns an independent copy.
// An empty message ID is generated by the queue.
func (q *OrchestrationQueue) EnqueueMessage(msg QueuedMessage) TurnBlock {
	return q.EnqueueMessageWithPolicy(msg, TurnSourceUser, QueuePriorityFIFO, false)
}

// EnqueueMessageWithPolicy inserts a message turn according to source, priority,
// and optional adjacent agent-callback auto-merging. Under
// QueuePriorityAgentFirst, incoming agent callbacks jump to the front ahead of
// pending user turns and future barriers (stopping only after a checked-out
// head or earlier agent callbacks). Under QueuePriorityUserFirst, user turns
// stay behind the last barrier while jumping ahead of trailing callbacks.
// User turns never auto-merge.
func (q *OrchestrationQueue) EnqueueMessageWithPolicy(
	msg QueuedMessage,
	source TurnBlockSource,
	priority QueuePriority,
	autoMergeCallbacks bool,
) TurnBlock {
	msgCopy := msg.clone()

	barrierFloor := 0
	for i, blk := range q.Blocks {
		if blk.Kind == TurnBlockBarrier || q.IsCheckedOut(blk.ID) {
			barrierFloor = i + 1
		}
	}

	insertIdx := len(q.Blocks)
	mergeFloor := barrierFloor
	switch priority {
	case QueuePriorityAgentFirst:
		if source == TurnSourceAgentCallback {
			// Callbacks from running background work jump to the front ahead of
			// pending user turns and user-queued barriers, keeping only an
			// actively checked-out head or earlier front callbacks ahead.
			front := 0
			for front < len(q.Blocks) && (q.IsCheckedOut(q.Blocks[front].ID) ||
				(q.Blocks[front].Kind == TurnBlockMessage && q.Blocks[front].Source == TurnSourceAgentCallback)) {
				front++
			}
			insertIdx = front
			mergeFloor = 0
		}
	case QueuePriorityUserFirst:
		if source == TurnSourceUser {
			for i := barrierFloor; i < len(q.Blocks); i++ {
				if q.Blocks[i].Kind == TurnBlockMessage && q.Blocks[i].Source == TurnSourceAgentCallback {
					insertIdx = i
					break
				}
			}
		}
	}

	if autoMergeCallbacks && source == TurnSourceAgentCallback && insertIdx > mergeFloor {
		prev := &q.Blocks[insertIdx-1]
		if prev.Kind == TurnBlockMessage && prev.Source == TurnSourceAgentCallback && !q.IsCheckedOut(prev.ID) {
			if msgCopy.ID == "" {
				msgCopy.ID = q.nextID("qm-", prev.ID)
			}
			prev.Messages = append(prev.Messages, msgCopy)
			return CloneTurnBlock(*prev)
		}
	}

	id := q.nextID("tb-", msgCopy.ID)
	if msgCopy.ID == "" {
		msgCopy.ID = q.nextID("qm-", id)
	}
	block := TurnBlock{
		ID:       id,
		Kind:     TurnBlockMessage,
		Source:   source,
		Messages: []QueuedMessage{msgCopy},
	}
	q.Blocks = slices.Insert(q.Blocks, insertIdx, block)
	return CloneTurnBlock(block)
}

func normalizeBatchProgress(p BatchProgress) BatchProgress {
	cp := p.Clone()
	if cp.Total < 0 {
		cp.Total = 0
	}
	if cp.Completed < 0 {
		cp.Completed = 0
	}
	if cp.Failed < 0 {
		cp.Failed = 0
	}
	if cp.PendingAsk < 0 {
		cp.PendingAsk = 0
	}
	if cp.Total > 0 && cp.Completed > cp.Total {
		cp.Completed = cp.Total
	}
	return cp
}

// EnqueueBatch appends a work batch progress card to the queue and returns an
// independent copy.
func (q *OrchestrationQueue) EnqueueBatch(label string, progress BatchProgress) TurnBlock {
	bp := normalizeBatchProgress(progress)
	block := TurnBlock{
		ID:    q.nextID("tb-", ""),
		Kind:  TurnBlockBatch,
		Label: strings.TrimSpace(label),
		Batch: &bp,
	}
	q.Blocks = append(q.Blocks, block)
	return CloneTurnBlock(block)
}

// UpdateBatch updates an existing TurnBlockBatch block's progress in place.
func (q *OrchestrationQueue) UpdateBatch(blockID string, progress BatchProgress) (TurnBlock, bool) {
	idx := q.IndexOf(blockID)
	if idx < 0 || q.Blocks[idx].Kind != TurnBlockBatch {
		return TurnBlock{}, false
	}
	bp := normalizeBatchProgress(progress)
	q.Blocks[idx].Batch = &bp
	return CloneTurnBlock(q.Blocks[idx]), true
}

// EnqueueBarrier appends a barrier and returns it. A blank label defaults to
// "/compact".
func (q *OrchestrationQueue) EnqueueBarrier(label string) TurnBlock {
	block := TurnBlock{ID: q.nextID("tb-", ""), Kind: TurnBlockBarrier, Label: barrierLabel(label)}
	q.Blocks = append(q.Blocks, block)
	return block
}

// CanMerge reports whether the source can be merged into the destination and
// returns a reason code upon rejection.
func (q *OrchestrationQueue) CanMerge(srcID, dstID string) (bool, string) {
	if srcID == dstID {
		return false, "same"
	}
	src, dst := q.IndexOf(srcID), q.IndexOf(dstID)
	if src < 0 || dst < 0 {
		return false, "not_found"
	}
	if q.Blocks[src].Kind == TurnBlockBarrier || q.Blocks[dst].Kind == TurnBlockBarrier {
		return false, "barrier"
	}
	if q.Blocks[src].Kind == TurnBlockBatch || q.Blocks[dst].Kind == TurnBlockBatch {
		return false, "batch"
	}
	if q.Blocks[src].Source == TurnSourceAgentCallback || q.Blocks[dst].Source == TurnSourceAgentCallback {
		return false, "system"
	}
	if q.IsCheckedOut(srcID) || q.IsCheckedOut(dstID) {
		return false, "checked_out"
	}
	for _, block := range q.Blocks[min(src, dst)+1 : max(src, dst)] {
		if block.Kind == TurnBlockBarrier {
			return false, "crosses_barrier"
		}
	}
	return true, ""
}

// Merge appends the source's messages to the destination and removes the source.
func (q *OrchestrationQueue) Merge(srcID, dstID string) bool {
	if ok, _ := q.CanMerge(srcID, dstID); !ok {
		return false
	}
	src, dst := q.IndexOf(srcID), q.IndexOf(dstID)
	q.Blocks[dst].Messages = append(q.Blocks[dst].Messages, q.Blocks[src].Messages...)
	q.Blocks = slices.Delete(q.Blocks, src, src+1)
	return true
}

// MergeRange merges the selected blocks in queue order into the earliest one.
// Duplicate and missing IDs are ignored. Two or more existing blocks must be
// selected, with no selected checkout or barrier in their span.
func (q *OrchestrationQueue) MergeRange(ids []string) bool {
	selected := make(map[string]bool, len(ids))
	for _, id := range ids {
		selected[id] = true
	}
	var indices []int
	for i, block := range q.Blocks {
		if selected[block.ID] {
			if block.Kind != TurnBlockMessage || block.IsSystemManaged() || q.IsCheckedOut(block.ID) {
				return false
			}
			indices = append(indices, i)
		}
	}
	if len(indices) < 2 {
		return false
	}
	first := &q.Blocks[indices[0]]
	last := q.Blocks[indices[len(indices)-1]]
	if ok, _ := q.CanMerge(first.ID, last.ID); !ok {
		return false
	}
	for _, idx := range indices[1:] {
		first.Messages = append(first.Messages, q.Blocks[idx].Messages...)
	}
	delete(selected, first.ID)
	q.Blocks = slices.DeleteFunc(q.Blocks, func(block TurnBlock) bool { return selected[block.ID] })
	return true
}

// Split replaces a merged turn with consecutive single-message turns. The
// first retains the original block ID. The returned blocks are independent copies.
func (q *OrchestrationQueue) Split(blockID string) ([]TurnBlock, bool) {
	idx := q.splittableIndex(blockID)
	if idx < 0 {
		return nil, false
	}
	block := q.Blocks[idx]
	split := make([]TurnBlock, len(block.Messages))
	split[0] = block
	split[0].Messages = []QueuedMessage{block.Messages[0]}
	for i, msg := range block.Messages[1:] {
		split[i+1] = q.singleMessageTurn(msg)
	}
	q.Blocks = slices.Replace(q.Blocks, idx, idx+1, split...)
	return cloneTurnBlocks(split), true
}

// SplitMessage moves one message from a merged block into a single-message
// turn immediately after it and returns an independent copy of the new turn.
func (q *OrchestrationQueue) SplitMessage(blockID, msgID string) (TurnBlock, bool) {
	idx := q.splittableIndex(blockID)
	if idx < 0 {
		return TurnBlock{}, false
	}
	messages := q.Blocks[idx].Messages
	msgIdx := slices.IndexFunc(messages, func(msg QueuedMessage) bool { return msg.ID == msgID })
	if msgIdx < 0 {
		return TurnBlock{}, false
	}
	split := q.singleMessageTurn(messages[msgIdx])
	q.Blocks[idx].Messages = slices.Delete(messages, msgIdx, msgIdx+1)
	q.Blocks = slices.Insert(q.Blocks, idx+1, split)
	return CloneTurnBlock(split), true
}

func (q *OrchestrationQueue) splittableIndex(blockID string) int {
	idx := q.IndexOf(blockID)
	if idx < 0 || q.IsCheckedOut(blockID) {
		return -1
	}
	block := q.Blocks[idx]
	if block.Kind != TurnBlockMessage || block.IsSystemManaged() || len(block.Messages) < 2 {
		return -1
	}
	return idx
}

func (q *OrchestrationQueue) singleMessageTurn(msg QueuedMessage) TurnBlock {
	return TurnBlock{
		ID:       q.nextID("tb-", ""),
		Kind:     TurnBlockMessage,
		Messages: []QueuedMessage{msg},
	}
}

// Reorder moves a block to an insertion boundary in the pre-move queue.
// Insertion boundaries are clamped to the queue's start and end.
func (q *OrchestrationQueue) Reorder(blockID string, insertIdx int) bool {
	from := q.IndexOf(blockID)
	if from < 0 {
		return false
	}
	insertIdx = min(max(insertIdx, 0), len(q.Blocks))
	if from < insertIdx {
		insertIdx--
	}
	if from == insertIdx {
		return false
	}
	block := q.Blocks[from]
	q.Blocks = slices.Delete(q.Blocks, from, from+1)
	q.Blocks = slices.Insert(q.Blocks, insertIdx, block)
	return true
}

// Remove removes and returns an independent copy of the block. If the block
// is checked out, Remove clears the checkout. To recover its stashed draft,
// cancel the checkout or read Checkout.StashedDraft before removing the block.
func (q *OrchestrationQueue) Remove(blockID string) (TurnBlock, bool) {
	idx := q.IndexOf(blockID)
	if idx < 0 {
		return TurnBlock{}, false
	}
	block := CloneTurnBlock(q.Blocks[idx])
	q.Blocks = slices.Delete(q.Blocks, idx, idx+1)
	if q.IsCheckedOut(blockID) {
		q.Checkout = nil
	}
	return block, true
}

// ClearUserBlocks removes all user-authored message turns and barriers while
// preserving system-managed agent callbacks and work batch cards so active
// runtime pipelines remain intact. It ends any active checkout and returns
// any stashed draft.
func (q *OrchestrationQueue) ClearUserBlocks() *DraftSnapshot {
	var stashed *DraftSnapshot
	if q.Checkout != nil {
		stashed = q.Checkout.StashedDraft
	}
	q.Blocks = slices.DeleteFunc(q.Blocks, func(blk TurnBlock) bool {
		return !blk.IsSystemManaged()
	})
	if len(q.Blocks) == 0 {
		q.Blocks = nil
	}
	q.Checkout = nil
	return stashed
}

// Clear empties the queue, ends the checkout, and returns any stashed draft.
func (q *OrchestrationQueue) Clear() *DraftSnapshot {
	var stashed *DraftSnapshot
	if q.Checkout != nil {
		stashed = q.Checkout.StashedDraft
	}
	q.Blocks = nil
	q.Checkout = nil
	return stashed
}

// SteerNow removes the identified block for immediate dispatch. An active
// checkout or a silent in-flight work batch cannot be steered.
func (q *OrchestrationQueue) SteerNow(blockID string) (TurnBlock, bool) {
	idx := q.IndexOf(blockID)
	if idx < 0 || q.IsCheckedOut(blockID) {
		return TurnBlock{}, false
	}
	if blk := q.Blocks[idx]; blk.Kind == TurnBlockBatch && (blk.Batch == nil || blk.Batch.Status == BatchSilent) {
		return TurnBlock{}, false
	}
	return q.Remove(blockID)
}

// BeginCheckout opens a user message turn for editing in its queue position.
// Barriers, work batches, and system agent callbacks cannot be checked out.
// During a switch, currentDraft belongs to the previous checkout and any
// stashed main draft stays with the session across the switch.
func (q *OrchestrationQueue) BeginCheckout(blockID string, currentDraft DraftSnapshot) (TurnBlock, bool) {
	idx := q.IndexOf(blockID)
	if idx < 0 || q.Blocks[idx].Kind != TurnBlockMessage || q.Blocks[idx].Source == TurnSourceAgentCallback {
		return TurnBlock{}, false
	}
	if q.IsCheckedOut(blockID) {
		return CloneTurnBlock(q.Checkout.Original), true
	}
	var stashed *DraftSnapshot
	if q.Checkout != nil {
		stashed = q.Checkout.StashedDraft
		if previous := q.IndexOf(q.Checkout.BlockID); previous >= 0 {
			if currentDraft.HasContent() {
				q.replaceMessages(previous, currentDraft)
			} else {
				q.Blocks[previous] = CloneTurnBlock(q.Checkout.Original)
			}
		}
	} else if currentDraft.HasContent() {
		draft := currentDraft.Clone()
		stashed = &draft
	}
	q.Checkout = &CheckoutSession{
		BlockID:      blockID,
		Original:     CloneTurnBlock(q.Blocks[idx]),
		StashedDraft: stashed,
	}
	return CloneTurnBlock(q.Checkout.Original), true
}

// BlockToDraft joins a block's message texts with newlines and combines their
// attachments and references. Reference offsets are rebased into the joined text.
func BlockToDraft(b TurnBlock) DraftSnapshot {
	var draft DraftSnapshot
	var text strings.Builder
	runeOffset := 0
	for i, msg := range b.Messages {
		if i > 0 {
			text.WriteByte('\n')
			runeOffset++
		}
		byteOffset := text.Len()
		refs := CloneTrackedRefs(msg.References)
		for j := range refs {
			refs[j].ByteStart += byteOffset
			refs[j].ByteEnd += byteOffset
			refs[j].RuneStart += runeOffset
			refs[j].RuneEnd += runeOffset
		}
		draft.References = append(draft.References, refs...)
		draft.Attachments = append(draft.Attachments, msg.Attachments...)
		text.WriteString(msg.Text)
		runeOffset += utf8.RuneCountInString(msg.Text)
	}
	draft.Text = text.String()
	return draft
}

// CommitCheckout replaces the edited turn with a single message, or removes
// it if the draft is empty. It ends the checkout and returns any stashed draft.
func (q *OrchestrationQueue) CommitCheckout(edited DraftSnapshot) (restoredDraft *DraftSnapshot, ok bool) {
	if q.Checkout == nil {
		return nil, false
	}
	stashed := q.Checkout.StashedDraft
	if idx := q.IndexOf(q.Checkout.BlockID); idx >= 0 {
		if edited.HasContent() {
			q.replaceMessages(idx, edited)
		} else {
			q.Blocks = slices.Delete(q.Blocks, idx, idx+1)
		}
	}
	q.Checkout = nil
	return stashed, true
}

func (q *OrchestrationQueue) replaceMessages(idx int, draft DraftSnapshot) {
	block := &q.Blocks[idx]
	var id string
	if len(block.Messages) > 0 {
		id = block.Messages[0].ID
	}
	if id == "" {
		id = q.nextID("qm-", "")
	}
	draft = draft.Clone()
	block.Messages = []QueuedMessage{{
		ID:          id,
		Text:        draft.Text,
		References:  draft.References,
		Attachments: draft.Attachments,
	}}
}

// CancelCheckout restores the original turn at its current queue position,
// ends the checkout, and returns any stashed draft.
func (q *OrchestrationQueue) CancelCheckout() (restoredDraft *DraftSnapshot, ok bool) {
	if q.Checkout == nil {
		return nil, false
	}
	stashed := q.Checkout.StashedDraft
	if idx := q.IndexOf(q.Checkout.BlockID); idx >= 0 {
		q.Blocks[idx] = CloneTurnBlock(q.Checkout.Original)
	}
	q.Checkout = nil
	return stashed, true
}

func (q *OrchestrationQueue) nextDispatchableIndex() int {
	for i, blk := range q.Blocks {
		if blk.Kind == TurnBlockBatch && (blk.Batch == nil || blk.Batch.Status == BatchSilent) {
			continue
		}
		if q.IsCheckedOut(blk.ID) {
			return -1
		}
		return i
	}
	return -1
}

// NextDispatchable returns an independent copy of the earliest ready block.
// Inactive silent work batches are skipped so ready turns or callbacks can
// dispatch normally; a checked-out head ready block pauses automatic dispatch.
func (q *OrchestrationQueue) NextDispatchable() (TurnBlock, bool) {
	idx := q.nextDispatchableIndex()
	if idx < 0 {
		return TurnBlock{}, false
	}
	return CloneTurnBlock(q.Blocks[idx]), true
}

// PopNext removes and returns the earliest ready block. Silent work batches
// remain in place until ready; a checked-out head pauses dispatch.
func (q *OrchestrationQueue) PopNext() (TurnBlock, bool) {
	idx := q.nextDispatchableIndex()
	if idx < 0 {
		return TurnBlock{}, false
	}
	block := CloneTurnBlock(q.Blocks[idx])
	q.Blocks = slices.Delete(q.Blocks, idx, idx+1)
	return block, true
}
