package composer

import (
	"bytes"
	"slices"
	"strconv"
	"weak"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	files     *dropzone.State
	stashID   uint64
	cardCount int // Leading lightweight cards in the checkout snapshot, including excluded ones.
}

func (st *draftFileStash) discard() {
	if st == nil {
		return
	}
	files, id := st.files, st.stashID
	*st = draftFileStash{}
	if files != nil && id != 0 {
		files.DiscardSelection(id)
	}
}

func (st draftFileStash) count() int {
	if st.files == nil || st.stashID == 0 {
		return 0
	}
	return st.files.StashedLen(st.stashID)
}

func (s *State) ownsSelection(files *dropzone.State) bool {
	return files != nil && dropzonecore.DraftOwnsSelection(files, weak.Make(s))
}

// File IDs are meaningful only in the selection that supplied the labels.
func (s *State) currentFileSelection(files *dropzone.State) bool {
	box := &s.tray.draftBox
	return files != nil && box.fileSource.Value() == files && box.fileEpoch == files.Epoch()
}

func (s *State) draftFiles() *dropzone.State {
	if s.mountedOptions == nil || s.mountedOptions.Attachments.Files == nil {
		return s.att.internalFiles
	}
	files := s.mountedOptions.Attachments.Files
	if s.ownsSelection(files) || !s.HasActiveCheckout() && files == s.orch.activeFiles && readers.PeekBool(s.mountedOptions.Attachments.Enabled) {
		return files
	}
	return nil
}

func (s *State) transferringSelection(files *dropzone.State) bool {
	return files != nil && s.att.transferring == files && dropzonecore.SelectionInputRevision(files) == s.att.transferInput
}

// Observe the transfer before host callbacks can change the selection or
// publish validation feedback. Detached sources have no change callback.
func (s *State) transferFileSelection(files *dropzone.State, transfer func()) {
	input := dropzonecore.SelectionInputRevision(files)
	s.att.transferring = files
	s.att.transferInput = input + 1
	transfer()
	if s.att.transferring == files {
		s.att.transferring = nil
		if dropzonecore.SelectionInputRevision(files) == input+1 && s.tray.draftBox.fileSource.Value() == files {
			s.adoptTransferredSelection(files)
		}
	}
}

// A second replacement can arrive before the first frame of a restored draft.
func (s *State) adoptTransferredSelection(files *dropzone.State) {
	s.tray.draftBox.fileEpoch = files.Epoch()
	if files.Len() > 0 && len(s.att.pendingFileAnchors) == 0 {
		s.att.knownFileIDs = fileIDs(files)
		s.att.knownFilesSynced = true
	}
}

func (s *State) restoreFileSelection(stash draftFileStash) bool {
	var restored bool
	s.transferFileSelection(stash.files, func() { restored = dropzonecore.RestoreDraftStash(stash.files, weak.Make(s), stash.stashID) })
	return restored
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
		files.Len() == 0 && !s.pendingFiles(files)
	if !canRollback || !s.restoreFileSelection(stash) {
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
	stash := draftFileStash{files: files}
	// StashSelection can publish the empty selection synchronously. Its
	// files moved with the draft, so no anchor has been deleted.
	if files.Len() > 0 {
		s.att.knownFileIDs = nil
		s.att.knownFilesSynced = false
	}
	s.transferFileSelection(files, func() { stash.stashID = dropzonecore.StashDraftFiles(files, weak.Make(s)) })
	// The private selection stays ours even when the last visible source was external.
	if stash.stashID != 0 && files != s.att.internalFiles && !s.ownsSelection(files) {
		stash.discard()
		return draftFileStash{}, false
	}
	if s.closed || s.draftFiles() != files || files.Len() != 0 || s.pendingFiles(files) ||
		s.tray.draftBox.active != curSlot || s.ed.draftRevision != rev ||
		s.att.attachmentResetEpoch != attReset || s.HasActiveCheckout() != expectedCheckout {
		s.abortStashedSelection(files, stash, curSlot, attReset, expectedCheckout)
		return draftFileStash{}, false
	}
	return stash, true
}

func (s *State) restoreStashedFiles(files *dropzone.State, fileStash draftFileStash, fallback []dropzone.Item) {
	if files != nil {
		if fileStash.stashID != 0 && fileStash.files == files && s.restoreFileSelection(fileStash) {
			return
		}
		fileStash.discard()
		if len(fallback) != 0 || files.Len() != 0 || s.pendingFiles(files) {
			s.transferFileSelection(files, func() { dropzonecore.RestoreDraftFiles(files, fallback, weak.Make(s), true) })
		}
		return
	}
	fileStash.discard()
}

func (s *State) captureDraftSnapshot(stash bool) (composercore.DraftSnapshot, draftFileStash, bool) {
	files, checkout := s.draftFiles(), s.orch.orchestration.Checkout
	epoch := s.tray.draftBox.editorEpoch
	// The first checkout stashes pending anchors with the main draft.
	// Saving or switching a queued message needs its references in the snapshot.
	pending := s.attachmentsPreparing
	if stash {
		pending = s.pendingFiles
	}
	// Removing an anchor can start file preparation or switch the active message.
	if files.Closed() || pending(files) || !s.syncActionDraft(s.Text, files) || files != s.draftFiles() || files.Closed() ||
		pending(files) || checkout != s.orch.orchestration.Checkout || epoch != s.tray.draftBox.editorEpoch {
		return composercore.DraftSnapshot{}, draftFileStash{}, false
	}
	var fileStash draftFileStash
	if stash {
		// Stashing can synchronously change the draft through OnChange.
		var ok bool
		fileStash, ok = s.stashActiveFiles(files, false)
		if !ok {
			return composercore.DraftSnapshot{}, draftFileStash{}, false
		}
		fileStash.cardCount = len(s.att.draftAttachments)
	}
	// Keep excluded cards editable while paging within a turn. Only the
	// final save filters them out of the queued message.
	attachments := slices.Clone(s.att.draftAttachments)
	var excluded []string
	for _, a := range attachments {
		if s.att.draftExcludedIDs[a.ID] {
			excluded = append(excluded, a.ID)
		}
	}
	if !stash && files != nil {
		// Reuse immutable payloads while the mounted selection is unchanged.
		// Loading the editor normalizes metadata and copies in-memory bytes.
		if len(s.orch.checkoutFiles) > 0 && files == s.orch.checkoutFileStash.files && files.Version() == s.orch.checkoutFileVersion {
			attachments = append(attachments, s.orch.checkoutFiles...)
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
		Selection: s.draftSelection(),
		Text:      s.Text, References: composercore.CloneTrackedRefs(s.ed.refs),
		Attachments: toCoreAttachments(attachments), ExcludedAttachmentIDs: excluded,
	}, fileStash, true
}

// Each message owns its attachment IDs. Only unnamed or duplicate cards
// within this draft need normalization.
func normalizeCheckoutCards(cards []composercore.QueuedAttachment) []composercore.QueuedAttachment {
	reserved := make(map[string]bool, len(cards))
	for _, a := range cards {
		reserved[a.ID] = true
	}
	seq := 0
	out := cards[:0]
	for _, a := range cards {
		if a.ID != "" {
			if !reserved[a.ID] {
				continue
			}
			reserved[a.ID] = false
		} else {
			for {
				seq++
				a.ID = "da-" + strconv.Itoa(seq)
				if _, exists := reserved[a.ID]; !exists {
					break
				}
			}
			switch item := a.Content.(type) {
			case *dropzone.Item:
				file := *item
				file.ID = a.ID
				a.Content = &file
			case PastedSnippet:
				item.ID = a.ID
				a.Content = item
			}
		}
		out = append(out, a)
	}
	return out
}

func (s *State) checkoutFilesAvailable() bool {
	files := s.orch.checkoutFileStash.files
	if files == nil {
		if o := s.mountedOptions; o != nil && readers.PeekBool(o.Attachments.Enabled) {
			return o.Attachments.Files.Len() == 0 || s.ownsSelection(o.Attachments.Files)
		}
		return true
	}
	return files == s.draftFiles() && !files.Closed()
}

// Cancel must leave another owner's live selection and pending input untouched.
func (s *State) checkoutFilesLost(files *dropzone.State) bool {
	return files != nil && (files.Closed() || !s.ownsSelection(files) || dropzonecore.DraftPending(files, nil))
}

func (s *State) canDiscardCheckoutEdits() bool {
	return s.orch.checkoutFileStash.files.Closed() || s.checkoutFilesAvailable()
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
	lost := s.checkoutFilesLost(fileStash.files)
	if lost {
		activeFiles = nil
	}
	s.orch.checkoutFiles = nil
	var files []dropzone.Item
	for i, a := range fromCoreAttachments(snap.Attachments) {
		s.observeAttachmentID(a.ID)
		if i < fileStash.cardCount {
			s.att.draftAttachments = append(s.att.draftAttachments, a)
			continue
		}
		switch item := a.content.(type) {
		case *dropzone.Item:
			if activeFiles != nil {
				files = append(files, *item)
				if activeFiles == s.orch.checkoutFileStash.files {
					s.orch.checkoutFiles = append(s.orch.checkoutFiles, a)
				}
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
	s.att.pendingTextAnchors = nil
	s.att.pendingFileAnchors = nil
	if !s.HasActiveCheckout() {
		s.att.pendingTextAnchors = s.orch.checkoutPendingText
		s.att.pendingFileAnchors = s.orch.checkoutPendingFile
		s.orch.checkoutPendingText = nil
		s.orch.checkoutPendingFile = nil
		if lost {
			// The stash can no longer be restored. Only cards and pastes still
			// belong to this draft, even if another source reuses a file ID.
			s.att.pendingFileAnchors = nil
			if rewriteAnchors(s, func(id string) bool {
				return s.draftCardIndex(id) < 0 && !s.hasBackingAnchorTarget(nil, id, "paste")
			}, "", &snap.Selection) {
				reconcileAttachmentAnchorsFromRefs(s)
			}
		}
	}
	s.restoreSelection(snap.Selection)
	if len(s.orch.checkoutFiles) > 0 {
		// Replace publishes once before callbacks, which can replace the
		// selection again even with the same file IDs.
		s.orch.checkoutFileVersion = activeFiles.Version() + 1
	}
	s.restoreStashedFiles(activeFiles, fileStash, files)
}

func (s *State) restoreDraftAfterCheckout(stashed *composercore.DraftSnapshot) {
	fileStash := s.orch.checkoutFileStash
	s.orch.checkoutFileStash = draftFileStash{}
	if stashed == nil {
		stashed = &composercore.DraftSnapshot{}
	}
	s.applyDraftSnapshotWithStash(*stashed, fileStash)
}
