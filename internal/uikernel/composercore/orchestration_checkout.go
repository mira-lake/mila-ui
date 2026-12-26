package composercore

import (
	"slices"
	"strings"
	"unicode/utf8"
)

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
