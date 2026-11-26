package composer

import (
	"bytes"
	"slices"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

// File returns an independent copy of a queued file, including in-memory
// bytes or the original path. Preview bitmaps belong to the active editor.
func (a QueuedAttachment) File() (dropzone.Item, bool) {
	file, ok := a.content.(*dropzone.Item)
	if ok {
		copy := *file
		copy.Data = bytes.Clone(copy.Data)
		return copy, true
	}
	return dropzone.Item{}, false
}

// PastedSnippet returns the original collapsed text carried by a queued attachment.
func (a QueuedAttachment) PastedSnippet() (PastedSnippet, bool) {
	paste, ok := a.content.(PastedSnippet)
	return paste, ok
}

// EnqueueSubmission stores the submitted draft and adopts its files and pastes.
// Call it inside OnSubmit before clearing the draft or replacing its file state.
func (s *State) EnqueueSubmission(ev SubmitEvent) TurnBlock {
	if s == nil {
		return TurnBlock{}
	}
	return s.EnqueueBlock(ev.Text, ev.References, submissionAttachments(ev))
}

func submissionAttachments(ev SubmitEvent) []QueuedAttachment {
	attachments := slices.Clone(ev.DraftAttachments)
	for _, item := range ev.Attachments {
		data, _ := ev.AttachmentData(item.ID)
		file := dropzone.Item{
			ID: item.ID, Name: item.Name, Size: item.Size, MIMEType: item.MIMEType,
			Source: item.Source, Path: item.Path, Data: data, Status: item.Status,
			Progress: item.Progress, Error: item.Error, Retryable: item.Retryable,
		}
		attachments = append(attachments, queuedFile(file))
	}
	for _, paste := range ev.PastedSnippets {
		attachments = append(attachments, queuedPaste(paste))
	}
	return attachments
}

func queuedFile(item dropzone.Item) QueuedAttachment {
	kind := "file"
	if dropzone.ClassifyFile(item.Name, item.MIMEType) == dropzone.CategoryImage {
		kind = "image"
	}
	item.Thumbnail = nil
	return QueuedAttachment{ID: item.ID, Kind: kind, Name: item.Name, content: &item}
}

func queuedPaste(paste PastedSnippet) QueuedAttachment {
	return QueuedAttachment{ID: paste.ID, Kind: "paste", Name: paste.Preview, content: paste}
}

func (s *State) draftFiles() *dropzone.State {
	if s.activeFiles != nil {
		return s.activeFiles
	}
	return s.internalFiles
}

func (s *State) captureDraftSnapshot(stash bool) composercore.DraftSnapshot {
	s.reconcileRefsWithCaret(-1)
	attachments := s.IncludedDraftAttachments()
	var excluded []string
	if stash {
		attachments = slices.Clone(s.draftAttachments)
		for _, a := range attachments {
			if s.draftExcludedIDs[a.ID] {
				excluded = append(excluded, a.ID)
			}
		}
	}
	if files := s.draftFiles(); files != nil {
		for _, file := range files.Items() {
			attachments = append(attachments, queuedFile(file))
		}
	}
	for _, paste := range s.pastedSnippets {
		attachments = append(attachments, queuedPaste(paste))
	}
	return composercore.DraftSnapshot{
		Text: s.Text, References: composercore.CloneTrackedRefs(s.refs),
		Attachments: toCoreAttachments(attachments), ExcludedAttachmentIDs: excluded,
	}
}

func (s *State) applyDraftSnapshot(snap composercore.DraftSnapshot) {
	refs := composercore.ValidateRefs(snap.Text, snap.References)
	s.replaceDraft(snap.Text, refs)
	s.knownFileIDs = nil
	s.knownFilesSynced = false
	s.draftAttachments = nil
	s.pastedSnippets = nil
	s.expandedSnippetID = ""
	activeFiles := s.draftFiles()
	var files []dropzone.Item
	for _, a := range fromCoreAttachments(snap.Attachments) {
		switch item := a.content.(type) {
		case *dropzone.Item:
			if activeFiles != nil {
				files = append(files, *item)
			} else {
				s.draftAttachments = append(s.draftAttachments, a)
			}
		case PastedSnippet:
			s.pastedSnippets = append(s.pastedSnippets, item)
		default:
			s.draftAttachments = append(s.draftAttachments, a)
		}
	}
	s.draftExcludedIDs = nil
	if len(snap.ExcludedAttachmentIDs) != 0 {
		s.draftExcludedIDs = make(map[string]bool, len(snap.ExcludedAttachmentIDs))
		for _, id := range snap.ExcludedAttachmentIDs {
			s.draftExcludedIDs[id] = true
		}
	}
	s.dockScopeOpen = false
	if activeFiles != nil && (len(files) != 0 || activeFiles.Len() != 0 || activeFiles.PendingAsync()) {
		activeFiles.Replace(files)
	}
}

func (s *State) restoreDraftAfterCheckout(stashed *composercore.DraftSnapshot) {
	if stashed != nil {
		s.applyDraftSnapshot(*stashed)
		return
	}
	s.ClearDraftAttachments()
	s.clearDraft(s.draftFiles())
}
