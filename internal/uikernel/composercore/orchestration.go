package composercore

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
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
	p.Items = kernelbase.StringsClone(p.Items)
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
	} else if d.References != nil {
		d.References = []TrackedRef{}
	}
	d.Attachments = cloneQueuedAttachments(d.Attachments)
	d.ExcludedAttachmentIDs = kernelbase.StringsClone(d.ExcludedAttachmentIDs)
	return d
}

func cloneQueuedAttachments(src []QueuedAttachment) []QueuedAttachment {
	if src == nil {
		return nil
	}
	out := make([]QueuedAttachment, len(src))
	copy(out, src)
	return out
}

func cloneQueuedMessages(src []QueuedMessage) []QueuedMessage {
	if src == nil {
		return nil
	}
	out := make([]QueuedMessage, len(src))
	for i, msg := range src {
		out[i] = msg.clone()
	}
	return out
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
	b.Messages = cloneQueuedMessages(b.Messages)
	if b.Batch != nil {
		cp := b.Batch.Clone()
		b.Batch = &cp
	}
	return b
}

func cloneTurnBlocks(blocks []TurnBlock) []TurnBlock {
	if blocks == nil {
		return nil
	}
	cloned := make([]TurnBlock, len(blocks))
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
	for i := range q.Blocks {
		if q.Blocks[i].ID == blockID {
			return i
		}
	}
	return -1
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
