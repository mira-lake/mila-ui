package composercore

import (
	"slices"
	"strings"
)

// BeginCheckout opens a user message turn for editing in its queue position.
// Barriers, work batches, and system agent callbacks cannot be checked out.
// During a switch, currentDraft belongs to the previous checkout and any
// stashed main draft stays with the session across the switch.
func (q *OrchestrationQueue) BeginCheckout(blockID string, currentDraft DraftSnapshot) (TurnBlock, bool) {
	idx := q.IndexOf(blockID)
	if idx < 0 || q.Blocks[idx].Kind != TurnBlockMessage || q.Blocks[idx].Source == TurnSourceAgentCallback || len(q.Blocks[idx].Messages) == 0 {
		return TurnBlock{}, false
	}
	if q.IsCheckedOut(blockID) {
		return CloneTurnBlock(q.Checkout.Original), true
	}
	var stashed *DraftSnapshot
	if q.Checkout != nil {
		stashed = q.Checkout.StashedDraft
		if previous := q.IndexOf(q.Checkout.BlockID); previous >= 0 {
			q.saveMessages(previous, currentDraft, false)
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

// MessagePreview returns the text or first attachment name of an inactive
// message, including any changes made before leaving that message.
func (c *CheckoutSession) MessagePreview(index int) string {
	if c == nil || index < 0 || index >= len(c.Original.Messages) || index == c.MessageIndex {
		return ""
	}
	draft, ok := c.drafts[index]
	if !ok {
		draft = c.Original.Messages[index].draft()
	}
	if strings.TrimSpace(draft.Text) == "" && len(draft.Attachments) > 0 {
		return draft.Attachments[0].Name
	}
	return draft.Text
}

// SelectMessage parks the active edit and returns the selected draft. The
// queued turn remains unchanged until commit or checkout of another turn.
func (c *CheckoutSession) SelectMessage(index int, current DraftSnapshot) (DraftSnapshot, bool) {
	if c == nil || index < 0 || index >= len(c.Original.Messages) || index == c.MessageIndex {
		return DraftSnapshot{}, false
	}
	if c.drafts == nil {
		c.drafts = make(map[int]DraftSnapshot)
	}
	c.drafts[c.MessageIndex] = current.Clone()
	c.MessageIndex = index
	if draft, ok := c.drafts[index]; ok {
		delete(c.drafts, index)
		return draft, true
	}
	return c.Original.Messages[index].draft().Clone(), true
}

// CommitCheckout saves the edited messages, removing each cleared message.
// An empty turn leaves the queue. Any stashed draft returns to the editor.
func (q *OrchestrationQueue) CommitCheckout(edited DraftSnapshot) (restoredDraft *DraftSnapshot, ok bool) {
	if q.Checkout == nil {
		return nil, false
	}
	stashed := q.Checkout.StashedDraft
	if idx := q.IndexOf(q.Checkout.BlockID); idx >= 0 {
		q.saveMessages(idx, edited, true)
		if len(q.Blocks[idx].Messages) == 0 {
			q.Blocks = slices.Delete(q.Blocks, idx, idx+1)
		}
	}
	q.Checkout = nil
	return stashed, true
}

// dropExcludedAttachments consumes a checkout draft only when editing ends.
func (d *DraftSnapshot) dropExcludedAttachments() {
	if len(d.ExcludedAttachmentIDs) == 0 {
		return
	}
	excluded := make(map[string]bool, len(d.ExcludedAttachmentIDs))
	for _, id := range d.ExcludedAttachmentIDs {
		excluded[id] = true
	}
	kept := d.Attachments[:0]
	for _, a := range d.Attachments {
		if !excluded[a.ID] {
			kept = append(kept, a)
		}
	}
	clear(d.Attachments[len(kept):])
	d.Attachments = kept
}

func (q *OrchestrationQueue) saveMessages(idx int, current DraftSnapshot, removeEmpty bool) {
	c := q.Checkout
	block := &q.Blocks[idx]
	messages := make([]QueuedMessage, 0, len(block.Messages))
	for i, original := range block.Messages {
		edit, visited := c.drafts[i]
		delete(c.drafts, i)
		if i == c.MessageIndex {
			edit, visited = current.Clone(), true
		}
		if visited {
			edit.dropExcludedAttachments()
			if edit.HasContent() {
				original.Text, original.References, original.Attachments = edit.Text, edit.References, edit.Attachments
			} else if removeEmpty && (len(block.Messages) == 1 || original.draft().HasContent()) {
				// Visiting an already empty member must not remove it.
				continue
			}
		}
		messages = append(messages, original)
	}
	block.Messages = messages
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
