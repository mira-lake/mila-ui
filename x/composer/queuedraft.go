package composer

import (
	"bytes"
	"slices"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

// FileSummary returns a queued file's metadata without copying its bytes.
// The summary has no thumbnail. Use File to read the file data.
func (a QueuedAttachment) FileSummary() (dropzone.ItemSummary, bool) {
	file, ok := a.content.(*dropzone.Item)
	if !ok {
		return dropzone.ItemSummary{}, false
	}
	return dropzone.ItemSummary{
		ID: file.ID, Name: file.Name, Path: file.Path, Size: file.Size, MIMEType: file.MIMEType,
		Category: dropzone.ClassifyFile(file.Name, file.MIMEType), Source: file.Source,
		Status: file.Status, Progress: file.Progress, Error: file.Error, Retryable: file.Retryable,
		HasData: len(file.Data) > 0,
	}, true
}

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

// EnqueueSubmission clones the submitted lightweight attachment slice and
// stores it with the submitted text, references, files and pastes.
// Call it inside OnSubmit before clearing the draft or replacing its file state.
func (s *State) EnqueueSubmission(ev SubmitEvent) TurnBlock {
	return s.EnqueueSubmissionWithPolicy(ev, TurnSourceUser, QueuePriorityFIFO, false)
}

// EnqueueSubmissionWithPolicy queues the submitted references, files, and pastes
// using the given insertion and callback merge policy. Call it inside OnSubmit
// before clearing the draft or replacing its file state.
func (s *State) EnqueueSubmissionWithPolicy(ev SubmitEvent, source TurnBlockSource, priority QueuePriority, autoMergeCallbacks bool) TurnBlock {
	if s == nil || s.closed {
		return TurnBlock{}
	}
	return s.EnqueueBlockWithPolicy(ev.Text, ev.References, submissionAttachments(ev), source, priority, autoMergeCallbacks)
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

type draftFileStash struct {
	files   *dropzone.State
	stashID uint64
}

func (st *draftFileStash) discard() {
	if st == nil || st.stashID == 0 {
		return
	}
	if st.files != nil {
		st.files.DiscardSelection(st.stashID)
	}
	*st = draftFileStash{}
}

func (st draftFileStash) count() int {
	if st.files == nil || st.stashID == 0 {
		return 0
	}
	return st.files.StashedLen(st.stashID)
}

func (s *State) discardAllFileStashes() {
	if s == nil {
		return
	}
	s.orch.checkoutFileStash.discard()
	s.tray.draftBox.discardStashes()
}

func (s *State) draftFiles() *dropzone.State {
	if s.orch.activeFiles != nil {
		return s.orch.activeFiles
	}
	if s.orch.mountedFiles != nil {
		return s.orch.mountedFiles
	}
	return s.att.internalFiles
}

func (s *State) abortStashedSelection(
	files *dropzone.State,
	stash draftFileStash,
	expectedSlot int,
	expectedAttReset uint64,
	expectedCheckout bool,
) {
	if stash.stashID == 0 {
		return
	}
	canRollback := files != nil &&
		stash.files == files &&
		s.tray.draftBox.active == expectedSlot &&
		s.HasActiveCheckout() == expectedCheckout &&
		s.att.attachmentResetEpoch == expectedAttReset &&
		s.draftFiles() == files &&
		files.Len() == 0 && !files.PendingAsync()
	if !canRollback || !files.RestoreSelection(stash.stashID) {
		stash.discard()
	}
}

func (s *State) stashActiveFiles(files *dropzone.State, expectedCheckout bool) (draftFileStash, bool) {
	if files == nil {
		return draftFileStash{}, true
	}
	curSlot := s.tray.draftBox.active
	rev := s.ed.draftRevision
	attReset := s.att.attachmentResetEpoch
	var stash draftFileStash
	if id := files.StashSelection(); id != 0 {
		stash = draftFileStash{files: files, stashID: id}
	}
	if s.tray.draftBox.active != curSlot || s.ed.draftRevision != rev ||
		s.att.attachmentResetEpoch != attReset || s.HasActiveCheckout() != expectedCheckout {
		s.abortStashedSelection(files, stash, curSlot, attReset, expectedCheckout)
		return draftFileStash{}, false
	}
	return stash, true
}

func (s *State) restoreStashedFiles(files *dropzone.State, fileStash draftFileStash, fallback []dropzone.Item) {
	if files != nil {
		if fileStash.stashID != 0 && fileStash.files == files && files.RestoreSelection(fileStash.stashID) {
			return
		}
		fileStash.discard()
		if len(fallback) != 0 || files.Len() != 0 || files.PendingAsync() {
			files.Replace(fallback)
		}
		return
	}
	fileStash.discard()
}

func (s *State) captureDraftSnapshot(stash bool) (composercore.DraftSnapshot, draftFileStash, bool) {
	if !s.syncActionDraft(s.Text, s.draftFiles()) {
		return composercore.DraftSnapshot{}, draftFileStash{}, false
	}
	var attachments []QueuedAttachment
	var excluded []string
	if stash {
		attachments = slices.Clone(s.att.draftAttachments)
		for _, a := range attachments {
			if s.att.draftExcludedIDs[a.ID] {
				excluded = append(excluded, a.ID)
			}
		}
	} else {
		attachments = s.IncludedDraftAttachments()
	}
	var fileStash draftFileStash
	if files := s.draftFiles(); files != nil {
		if stash {
			stashed, ok := s.stashActiveFiles(files, s.HasActiveCheckout())
			if !ok {
				return composercore.DraftSnapshot{}, draftFileStash{}, false
			}
			fileStash = stashed
		} else {
			for _, file := range files.Items() {
				attachments = append(attachments, queuedFile(file))
			}
		}
	}
	for _, paste := range s.att.pastedSnippets {
		attachments = append(attachments, queuedPaste(paste))
	}
	return composercore.DraftSnapshot{
		Text: s.Text, References: composercore.CloneTrackedRefs(s.ed.refs),
		Attachments: toCoreAttachments(attachments), ExcludedAttachmentIDs: excluded,
	}, fileStash, true
}

func (s *State) applyDraftSnapshot(snap composercore.DraftSnapshot) {
	s.applyDraftSnapshotWithStash(snap, draftFileStash{})
}

func (s *State) applyDraftSnapshotWithStash(snap composercore.DraftSnapshot, fileStash draftFileStash) {
	s.invalidateAttachmentViewer()
	refs := composercore.ValidateRefs(snap.Text, snap.References)
	s.replaceDraft(snap.Text, refs)
	for id := range s.att.attachmentAnchors {
		s.observeAttachmentID(id)
	}
	s.att.knownFileIDs = nil
	s.att.knownFilesSynced = false
	s.att.draftAttachments = nil
	s.att.pastedSnippets = nil
	s.att.expandedSnippetID = ""
	activeFiles := s.draftFiles()
	var files []dropzone.Item
	for _, a := range fromCoreAttachments(snap.Attachments) {
		s.observeAttachmentID(a.ID)
		switch item := a.content.(type) {
		case *dropzone.Item:
			if activeFiles != nil {
				files = append(files, *item)
			} else {
				s.att.draftAttachments = append(s.att.draftAttachments, a)
			}
		case PastedSnippet:
			s.att.pastedSnippets = append(s.att.pastedSnippets, item)
		default:
			s.att.draftAttachments = append(s.att.draftAttachments, a)
		}
	}
	s.att.draftExcludedIDs = nil
	if len(snap.ExcludedAttachmentIDs) != 0 {
		s.att.draftExcludedIDs = make(map[string]bool, len(snap.ExcludedAttachmentIDs))
		for _, id := range snap.ExcludedAttachmentIDs {
			s.att.draftExcludedIDs[id] = true
		}
	}
	s.tray.dockScopeOpen = false
	s.restoreStashedFiles(activeFiles, fileStash, files)
}

func (s *State) restoreDraftAfterCheckout(stashed *composercore.DraftSnapshot) {
	fileStash := s.orch.checkoutFileStash
	s.orch.checkoutFileStash = draftFileStash{}
	pendingText := s.orch.checkoutPendingText
	pendingFile := s.orch.checkoutPendingFile
	s.orch.checkoutPendingText = nil
	s.orch.checkoutPendingFile = nil
	// A file-only draft holds its selection outside the queue snapshot.
	if stashed == nil && fileStash.stashID != 0 {
		stashed = &composercore.DraftSnapshot{}
	}
	if stashed != nil {
		s.applyDraftSnapshotWithStash(*stashed, fileStash)
		s.att.pendingTextAnchors = pendingText
		s.att.pendingFileAnchors = pendingFile
		return
	}
	s.att.pendingTextAnchors = nil
	s.att.pendingFileAnchors = nil
	s.clearDraftAttachmentsNoRefresh()
	s.clearDraft(s.draftFiles())
}
