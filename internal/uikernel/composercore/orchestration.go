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
)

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

// TurnBlock is a dispatchable turn or barrier.
type TurnBlock struct {
	ID       string
	Kind     TurnBlockKind
	Label    string
	Messages []QueuedMessage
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

// EnqueueMessage appends a message turn and returns an independent copy.
// An empty message ID is generated by the queue.
func (q *OrchestrationQueue) EnqueueMessage(msg QueuedMessage) TurnBlock {
	id := q.nextID("tb-", msg.ID)
	if msg.ID == "" {
		msg.ID = q.nextID("qm-", id)
	}
	block := TurnBlock{ID: id, Kind: TurnBlockMessage, Messages: []QueuedMessage{msg.clone()}}
	q.Blocks = append(q.Blocks, block)
	return CloneTurnBlock(block)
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
			if q.IsCheckedOut(block.ID) {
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
	if block.Kind != TurnBlockMessage || len(block.Messages) < 2 {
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
// checkout prevents that block from being steered.
func (q *OrchestrationQueue) SteerNow(blockID string) (TurnBlock, bool) {
	if q.IsCheckedOut(blockID) {
		return TurnBlock{}, false
	}
	return q.Remove(blockID)
}

// BeginCheckout opens a message turn for editing in its queue position. During
// a switch, currentDraft belongs to the previous checkout and any stashed main
// draft stays with the session across the switch.
func (q *OrchestrationQueue) BeginCheckout(blockID string, currentDraft DraftSnapshot) (TurnBlock, bool) {
	idx := q.IndexOf(blockID)
	if idx < 0 || q.Blocks[idx].Kind == TurnBlockBarrier {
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

// NextDispatchable returns an independent copy of the head block when it is
// ready to dispatch. A checked-out head pauses dispatch for the whole queue.
func (q *OrchestrationQueue) NextDispatchable() (TurnBlock, bool) {
	if len(q.Blocks) == 0 || q.IsCheckedOut(q.Blocks[0].ID) {
		return TurnBlock{}, false
	}
	return CloneTurnBlock(q.Blocks[0]), true
}

// PopNext removes and returns the dispatchable head block. A checked-out head
// stays in place and pauses dispatch.
func (q *OrchestrationQueue) PopNext() (TurnBlock, bool) {
	block, ok := q.NextDispatchable()
	if ok {
		q.Blocks = slices.Delete(q.Blocks, 0, 1)
	}
	return block, ok
}
