package composer

import (
	"fmt"
	"slices"
)

// DraftAttachments returns a copy of the lightweight draft attachments managed
// in the compact toolbar dock.
func (s *State) DraftAttachments() []QueuedAttachment {
	if s == nil || len(s.draftAttachments) == 0 {
		return nil
	}
	return slices.Clone(s.draftAttachments)
}

// AddDraftAttachment appends a lightweight attachment card to the composer's
// draft dock, generating a unique ID if att.ID is empty.
func (s *State) AddDraftAttachment(att QueuedAttachment) QueuedAttachment {
	if s == nil {
		return QueuedAttachment{}
	}
	if att.ID == "" {
		s.nextDraftAttachSeq++
		att.ID = fmt.Sprintf("da-%d", s.nextDraftAttachSeq)
	}
	if att.Kind == "" {
		att.Kind = "file"
	}
	s.draftAttachments = append(s.draftAttachments, att)
	return att
}

// RemoveDraftAttachment removes the draft attachment matching id and reports
// whether one was removed.
func (s *State) RemoveDraftAttachment(id string) bool {
	if s == nil || id == "" {
		return false
	}
	before := len(s.draftAttachments)
	s.draftAttachments = slices.DeleteFunc(s.draftAttachments, func(a QueuedAttachment) bool {
		return a.ID == id
	})
	delete(s.draftExcludedIDs, id)
	return len(s.draftAttachments) != before
}

// IsDraftAttachmentIncluded reports whether draft attachment id is currently
// selected for inclusion in the next submission.
func (s *State) IsDraftAttachmentIncluded(id string) bool {
	if s == nil || id == "" {
		return false
	}
	return !s.draftExcludedIDs[id]
}

// ToggleDraftAttachmentIncluded toggles whether draft attachment id is included
// in the next submission and returns the resulting inclusion state.
func (s *State) ToggleDraftAttachmentIncluded(id string) bool {
	if s == nil || id == "" {
		return false
	}
	if s.draftExcludedIDs == nil {
		s.draftExcludedIDs = make(map[string]bool)
	}
	if s.draftExcludedIDs[id] {
		delete(s.draftExcludedIDs, id)
		return true
	}
	s.draftExcludedIDs[id] = true
	return false
}

// IncludedDraftAttachments returns a copy of draft attachments currently marked
// for inclusion in the next submission.
func (s *State) IncludedDraftAttachments() []QueuedAttachment {
	if s == nil || len(s.draftAttachments) == 0 {
		return nil
	}
	var out []QueuedAttachment
	for _, a := range s.draftAttachments {
		if !s.draftExcludedIDs[a.ID] {
			out = append(out, a)
		}
	}
	return out
}

// ConsumeIncludedDraftAttachments removes all included draft attachments (for
// example after enqueueing or sending them) while keeping unchecked attachments
// intact in the draft dock.
func (s *State) ConsumeIncludedDraftAttachments() []QueuedAttachment {
	if s == nil || len(s.draftAttachments) == 0 {
		return nil
	}
	var consumed, remaining []QueuedAttachment
	for _, a := range s.draftAttachments {
		if !s.draftExcludedIDs[a.ID] {
			consumed = append(consumed, a)
		} else {
			remaining = append(remaining, a)
		}
	}
	s.draftAttachments = remaining
	return consumed
}

// ClearDraftAttachments removes all lightweight draft attachments from the
// compact toolbar dock, including ones currently unchecked in the scope picker.
func (s *State) ClearDraftAttachments() {
	if s == nil {
		return
	}
	s.draftAttachments = nil
	s.draftExcludedIDs = nil
	s.dockScopeOpen = false
}
