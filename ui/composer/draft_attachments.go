package composer

import (
	"slices"
	"strconv"
	"strings"

	"github.com/mira-lake/mila-ui/ui/dropzone"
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
		att.ID = s.nextAttachmentID("da-", &s.nextDraftAttachSeq)
	}
	if att.Kind == "" {
		att.Kind = "file"
	}
	s.draftAttachments = append(s.draftAttachments, att)
	return att
}

// Files, cards, snippets and queued or live inline anchors share dock identities.
func (s *State) nextAttachmentID(prefix string, seq *uint64) string {
	for {
		*seq++
		if *seq == 0 {
			continue
		}
		id := prefix + strconv.FormatUint(*seq, 10)
		if !s.attachmentIDInUse(id) {
			return id
		}
	}
}

func (s *State) attachmentIDInUse(id string) bool {
	if _, ok := s.attachmentAnchors[id]; ok {
		return true
	}
	for _, pending := range s.pendingTextAnchors {
		if pending.id == id {
			return true
		}
	}
	for _, card := range s.draftAttachments {
		if card.ID == id {
			return true
		}
	}
	for _, paste := range s.pastedSnippets {
		if paste.ID == id {
			return true
		}
	}
	var found bool
	s.draftFiles().ForEach(func(file dropzone.ItemSummary) bool {
		found = file.ID == id
		return !found
	})
	return found
}

func (s *State) observeAttachmentID(id string) {
	prefix, digits, ok := strings.Cut(id, "-")
	if !ok || (prefix != "da" && prefix != "paste") {
		return
	}
	n, err := strconv.ParseUint(digits, 10, 64)
	if err != nil {
		return
	}
	if prefix == "da" {
		s.nextDraftAttachSeq = max(s.nextDraftAttachSeq, n)
	} else {
		s.nextSnippetID = max(s.nextSnippetID, n)
	}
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
