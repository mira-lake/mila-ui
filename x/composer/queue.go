package composer

import (
	"slices"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
)

// TurnBlockKind distinguishes an ordinary queued user turn, a hard barrier
// gate (such as /compact), and a background work batch progress card inside
// the orchestration rail.
type TurnBlockKind uint8

const (
	// TurnBlockMessage holds one or more queued messages dispatched in a single turn.
	TurnBlockMessage TurnBlockKind = iota
	// TurnBlockBarrier is a hard barrier (such as /compact) that separates
	// adjacent turns and rejects merges across it.
	TurnBlockBarrier
	// TurnBlockBatch tracks a parallel work batch in the orchestration rail.
	TurnBlockBatch
)

// TurnBlockSource classifies who originated a queued message turn.
type TurnBlockSource uint8

const (
	// TurnSourceUser marks a message submitted by the user.
	TurnSourceUser TurnBlockSource = iota
	// TurnSourceAgentCallback marks an asynchronous completion or callback from an agent task.
	TurnSourceAgentCallback
)

// QueuePriority controls where newly enqueued message turns are placed relative
// to pending user turns, agent callbacks, and queued barriers.
type QueuePriority uint8

const (
	// QueuePriorityAgentFirst places agent callbacks at the front of the queue
	// (ahead of pending user turns and queued barriers, stopping only behind a
	// checked-out head or earlier front callbacks).
	QueuePriorityAgentFirst QueuePriority = iota
	// QueuePriorityFIFO appends every newly enqueued turn at the tail.
	QueuePriorityFIFO
	// QueuePriorityUserFirst places user turns ahead of pending agent callbacks
	// after the last barrier while preserving arrival order within each group.
	QueuePriorityUserFirst
)

// BatchStatus classifies the readiness of a TurnBlockBatch block.
type BatchStatus uint8

const (
	// BatchSilent indicates an in-flight batch quietly accumulating progress
	// without dispatching yet.
	BatchSilent BatchStatus = iota
	// BatchReady indicates all batch work finished and is ready to dispatch.
	BatchReady
	// BatchAttention indicates one or more batch items failed or await user input.
	BatchAttention
)

// BatchProgress describes the aggregate state of a TurnBlockBatch block.
type BatchProgress struct {
	// Completed reports how many work items in the batch have finished.
	Completed int
	// Total reports the total number of work items in the batch.
	Total int
	// Failed reports how many work items failed.
	Failed int
	// PendingAsk reports how many work items are waiting for user confirmation or input.
	PendingAsk int
	// Status selects the visual severity tier of the batch pill (silent, ready, or attention).
	Status BatchStatus
	// Summary provides optional explanatory text rendered in the batch hover preview.
	Summary string
	// Items lists optional concise descriptions of individual batch entries shown in the preview.
	Items []string
}

// QueuedAttachment describes an attachment carried by a draft or queued turn.
// FileSummary reads queued file metadata. File and PastedSnippet expose
// native payloads adopted by EnqueueSubmission.
type QueuedAttachment struct {
	// ID uniquely identifies the attachment within its draft or queued message.
	ID string
	// Kind classifies the attachment payload ("image", "file", "paste", or "ref").
	Kind string
	// Name is the display filename or snippet label.
	Name string
	// Subtitle supplies optional secondary metadata such as file size or line count.
	Subtitle string
	content  any
}

// QueuedMessage describes one message stored inside a queued TurnBlock.
type QueuedMessage struct {
	// ID uniquely identifies the queued message inside its TurnBlock.
	ID string
	// Text is the message text body.
	Text string
	// References lists structured references captured alongside Text.
	References []Reference
	// Attachments lists attachments carried by this queued message.
	Attachments []QueuedAttachment
}

// TurnBlock represents one dispatchable turn, hard barrier, or work batch card
// in the orchestration queue.
type TurnBlock struct {
	// ID uniquely identifies this block for checkout, reordering, and removal.
	ID string
	// Kind selects whether this block is a user turn, hard barrier, or work batch card.
	Kind TurnBlockKind
	// Source identifies whether the block originated from the user or an external callback.
	Source TurnBlockSource
	// Label is an optional short title displayed on barrier, batch, or callback pills.
	Label string
	// Messages holds one or more queued messages belonging to this block.
	Messages []QueuedMessage
	// Batch supplies aggregate progress details when Kind is TurnBlockBatch.
	Batch *BatchProgress
}

func toCoreAttachments(atts []QueuedAttachment) []composercore.QueuedAttachment {
	if len(atts) == 0 {
		return nil
	}
	out := make([]composercore.QueuedAttachment, len(atts))
	for i, a := range atts {
		out[i] = composercore.QueuedAttachment{
			ID:       a.ID,
			Kind:     a.Kind,
			Name:     a.Name,
			Subtitle: a.Subtitle,
			Content:  a.content,
		}
	}
	return out
}

func fromCoreAttachments(atts []composercore.QueuedAttachment) []QueuedAttachment {
	if len(atts) == 0 {
		return nil
	}
	out := make([]QueuedAttachment, len(atts))
	for i, a := range atts {
		out[i] = QueuedAttachment{
			ID:       a.ID,
			Kind:     a.Kind,
			Name:     a.Name,
			Subtitle: a.Subtitle,
			content:  a.Content,
		}
	}
	return out
}

func toCoreSource(src TurnBlockSource) composercore.TurnBlockSource {
	if src == TurnSourceAgentCallback {
		return composercore.TurnSourceAgentCallback
	}
	return composercore.TurnSourceUser
}

func fromCoreSource(src composercore.TurnBlockSource) TurnBlockSource {
	if src == composercore.TurnSourceAgentCallback {
		return TurnSourceAgentCallback
	}
	return TurnSourceUser
}

func toCorePriority(p QueuePriority) composercore.QueuePriority {
	switch p {
	case QueuePriorityFIFO:
		return composercore.QueuePriorityFIFO
	case QueuePriorityUserFirst:
		return composercore.QueuePriorityUserFirst
	default:
		return composercore.QueuePriorityAgentFirst
	}
}

// The queue copies Items during normalization. Borrow the input until then.
func toCoreBatch(p BatchProgress) composercore.BatchProgress {
	status := composercore.BatchSilent
	switch p.Status {
	case BatchReady:
		status = composercore.BatchReady
	case BatchAttention:
		status = composercore.BatchAttention
	}
	return composercore.BatchProgress{
		Completed:  p.Completed,
		Total:      p.Total,
		Failed:     p.Failed,
		PendingAsk: p.PendingAsk,
		Status:     status,
		Summary:    p.Summary,
		Items:      p.Items,
	}
}

func fromCoreBatch(p *composercore.BatchProgress) *BatchProgress {
	if p == nil {
		return nil
	}
	status := BatchSilent
	switch p.Status {
	case composercore.BatchReady:
		status = BatchReady
	case composercore.BatchAttention:
		status = BatchAttention
	}
	return &BatchProgress{
		Completed:  p.Completed,
		Total:      p.Total,
		Failed:     p.Failed,
		PendingAsk: p.PendingAsk,
		Status:     status,
		Summary:    p.Summary,
		Items:      slices.Clone(p.Items),
	}
}

// snapshotTurnBlock copies message, reference, batch, and attachment data into
// host-owned slices and maps. Attachment payloads retain their opaque content handles.
func snapshotTurnBlock(b composercore.TurnBlock) TurnBlock {
	kind := TurnBlockMessage
	switch b.Kind {
	case composercore.TurnBlockBarrier:
		kind = TurnBlockBarrier
	case composercore.TurnBlockBatch:
		kind = TurnBlockBatch
	}
	msgs := make([]QueuedMessage, len(b.Messages))
	for i, m := range b.Messages {
		msgs[i] = QueuedMessage{
			ID:          m.ID,
			Text:        m.Text,
			References:  toPublicReferences(m.References),
			Attachments: fromCoreAttachments(m.Attachments),
		}
	}
	return TurnBlock{
		ID:       b.ID,
		Kind:     kind,
		Source:   fromCoreSource(b.Source),
		Label:    b.Label,
		Messages: msgs,
		Batch:    fromCoreBatch(b.Batch),
	}
}

// OrchestrationBlocks returns an independent snapshot of every block currently
// in the orchestration rail.
func (s *State) OrchestrationBlocks() []TurnBlock {
	if s == nil || s.orch.orchestration.Len() == 0 {
		return nil
	}
	out := make([]TurnBlock, len(s.orch.orchestration.Blocks))
	for i, b := range s.orch.orchestration.Blocks {
		out[i] = snapshotTurnBlock(b)
	}
	return out
}

// OrchestrationTurnCount returns the number of message turns in the queue.
func (s *State) OrchestrationTurnCount() int {
	if s == nil {
		return 0
	}
	return s.orch.orchestration.TurnCount()
}

// OrchestrationMessageCount returns the total number of individual messages
// across all queued message turns.
func (s *State) OrchestrationMessageCount() int {
	if s == nil {
		return 0
	}
	return s.orch.orchestration.MessageCount()
}

// OrchestrationBatchCount returns the number of work batch cards in the queue.
func (s *State) OrchestrationBatchCount() int {
	if s == nil {
		return 0
	}
	return s.orch.orchestration.BatchCount()
}
