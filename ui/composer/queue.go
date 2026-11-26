package composer

import "github.com/mira-lake/mila-ui/internal/uikernel/composercore"

// TurnBlockKind distinguishes an ordinary queued user turn from a hard barrier
// gate (such as /compact) inside the orchestration rail.
type TurnBlockKind uint8

const (
	// TurnBlockMessage holds one or more queued user messages dispatched in a
	// single turn.
	TurnBlockMessage TurnBlockKind = iota
	// TurnBlockBarrier is a hard barrier (such as /compact) that separates
	// adjacent turns and rejects merges across it.
	TurnBlockBarrier
)

// QueuedAttachment describes an attachment carried by a draft or queued turn.
// File and PastedSnippet expose native payloads adopted by EnqueueSubmission.
type QueuedAttachment struct {
	ID       string
	Kind     string // "image", "file", "paste", or "ref"
	Name     string
	Subtitle string
	content  any
}

// QueuedMessage describes one message stored inside a queued TurnBlock.
type QueuedMessage struct {
	ID          string
	Text        string
	References  []Reference
	Attachments []QueuedAttachment
}

// TurnBlock represents one dispatchable turn or hard barrier in the
// orchestration queue.
type TurnBlock struct {
	ID       string
	Kind     TurnBlockKind
	Label    string
	Messages []QueuedMessage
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

// snapshotTurnBlock copies message, reference and attachment data into host-owned
// slices and maps. Attachment payloads retain their opaque content handles.
func snapshotTurnBlock(b composercore.TurnBlock) TurnBlock {
	kind := TurnBlockMessage
	if b.Kind == composercore.TurnBlockBarrier {
		kind = TurnBlockBarrier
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
		Label:    b.Label,
		Messages: msgs,
	}
}

// OrchestrationBlocks returns an independent snapshot of every block currently
// in the orchestration rail.
func (s *State) OrchestrationBlocks() []TurnBlock {
	if s == nil || s.orchestration.Len() == 0 {
		return nil
	}
	out := make([]TurnBlock, len(s.orchestration.Blocks))
	for i, b := range s.orchestration.Blocks {
		out[i] = snapshotTurnBlock(b)
	}
	return out
}

// OrchestrationTurnCount returns the number of message turns in the queue.
func (s *State) OrchestrationTurnCount() int {
	if s == nil {
		return 0
	}
	return s.orchestration.TurnCount()
}

// OrchestrationMessageCount returns the total number of individual messages
// across all queued message turns.
func (s *State) OrchestrationMessageCount() int {
	if s == nil {
		return 0
	}
	return s.orchestration.MessageCount()
}
