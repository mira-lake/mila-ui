package composer

import (
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

// DraftEmpty reports whether the composer has no sendable content given
// hasAttachments. Whitespace-only text counts as empty unless attachments or
// collapsed pasted snippets exist. On a mounted composer this observes edits.
func (s *State) DraftEmpty(hasAttachments bool) bool {
	if s == nil {
		return !hasAttachments
	}
	if s.changes != nil {
		s.changes.Get()
	}
	return s.draftEmpty(s.Text, hasAttachments, s.att.internalFiles)
}

func (s *State) draftEmpty(text string, hasAttachments bool, files *dropzone.State) bool {
	if hasAttachments || files.Len() > 0 || len(s.att.pastedSnippets) > 0 || strings.TrimSpace(text) != "" {
		return false
	}
	for _, attachment := range s.att.draftAttachments {
		if !s.att.draftExcludedIDs[attachment.ID] {
			return false
		}
	}
	return true
}

// ClearDraft clears Text, drops tracked references and collapsed pasted cards,
// consumes included lightweight cards, clears internally owned attachment files, resets completion state for the
// active draft slot, and moves the caret to the start on the next build.
func (s *State) ClearDraft() {
	if s == nil || s.closed {
		return
	}
	defer s.Refresh()
	s.clearDraft(nil)
}

func (s *State) clearDraft(files *dropzone.State) {
	s.replaceDraft("", nil)
	s.tray.lastEscapeStopAt = time.Time{}
	s.consumeIncludedDraftAttachmentsNoRefresh()
	s.tray.dockScopeOpen = false
	s.clearAttachmentsNoRefresh(files)
}

// ReplaceDraft directly overwrites Text with text without empty checks,
// backups or concatenation, clears stale tracked references, resets completion
// state, and moves the caret to the end of the replacement on the next build.
func (s *State) ReplaceDraft(text string) {
	if s == nil || s.closed {
		return
	}
	defer s.Refresh()
	s.replaceDraft(text, nil)
}

// ReplaceDraftWithReferences atomically overwrites Text with text and restores
// refs as structured references validated against text. Each reference's
// RuneStart/RuneEnd span is clamped to text bounds and checked for an exact
// Token match at valid token boundaries; mismatched, invalid, or overlapping
// references are filtered out. Any active completion popup is reset, and the
// caret moves to the end of text on the next build.
func (s *State) ReplaceDraftWithReferences(text string, refs []Reference) {
	if s == nil || s.closed {
		return
	}
	defer s.Refresh()
	s.replaceDraft(text, restoreTrackedReferences(text, refs))
}

// replaceDraft starts a new editing session on an owned set of references.
func (s *State) replaceDraft(text string, refs []composercore.TrackedRef) {
	s.att.pendingTextAnchors = nil
	s.att.pendingFileAnchors = nil
	s.tray.dockScopeOpen = false
	s.setEditorDraft(text, refs)
	reconcileAttachmentAnchorsFromRefs(s)
	s.ed.selectedCommand = nil
	s.resetCompletionPopup()
}

func (s *State) setEditorDraft(text string, refs []composercore.TrackedRef) {
	s.setEditorDraftKnown(text, refs, utf8.RuneCountInString(text), hasCanonicalFullTokens(refs))
}

func (s *State) setEditorDraftKnown(text string, refs []composercore.TrackedRef, runeLen int, hasFullTokens bool) {
	s.retirePreparation()
	s.ed.draftRevision++
	s.Text = text
	s.ed.lastText = text
	s.ed.refs = refs
	s.retireMaterialHistory()
	s.invalidateDisplaySync()
	s.ed.keyTextPending = true
	s.ed.shortRefSyncNeeded = hasFullTokens
	s.ed.cachedMetaValid = true
	s.ed.cachedMetaRefLen = len(refs)
	s.ed.cachedRuneLen = runeLen
	s.ed.cachedFullTokens = hasFullTokens
	s.setPendingCaret(runeLen)
}

// References returns a clean copy of the currently reconciled structured
// references still intact in Text.
func (s *State) References() []Reference {
	if s == nil {
		return nil
	}
	return toPublicReferences(s.reconciledRefs(-1))
}

func (s *State) reconciledRefs(caretRune int) []composercore.TrackedRef {
	if len(s.ed.refs) == 0 {
		return nil
	}
	if s.Text == s.ed.lastText {
		return composercore.ValidateRefs(s.Text, s.ed.refs)
	}
	return composercore.ReconcileRefsAfterEdit(s.ed.lastText, s.Text, caretRune, s.ed.refs)
}

func (s *State) reconcileRefsWithCaret(caretRune int) {
	if s != nil {
		// A host rewrite invalidates both the live range and a range
		// waiting to be applied by a replacement editor.
		if caretRune < 0 && s.Text != s.ed.lastText {
			s.ed.hasPendingSel = false
			s.ed.lastSelStart = utf8.RuneCountInString(s.Text)
			s.ed.lastSelEnd = s.ed.lastSelStart
		}
		s.ed.refs = s.reconciledRefs(caretRune)
		s.ed.lastText = s.Text
		s.ed.cachedMetaValid = false
	}
}

// A known edit range identifies replaced references even when their text
// is identical to the inserted text. Validate the remaining token boundaries.
func (s *State) refsAfterReplacement(next string, start, end int, added []composercore.TrackedRef) []composercore.TrackedRef {
	refs := shiftRefsForCompletion(s.ed.refs, start, end, len(next)-len(s.Text))
	if len(refs) == 0 {
		refs = added
	} else {
		refs = append(refs, added...)
	}
	return composercore.ValidateRefs(next, refs)
}

func clampRuneSelection(total, start, end int) (int, int) {
	if start > end {
		start, end = end, start
	}
	return min(max(0, start), total), min(max(0, end), total)
}

func runeByteOffset(s string, runeIdx int) int {
	if runeIdx <= 0 {
		return 0
	}
	count := 0
	for i := range s {
		if count == runeIdx {
			return i
		}
		count++
	}
	return len(s)
}

// DraftAttachments returns a copy of the lightweight draft attachments managed
// in the compact toolbar dock.
func (s *State) DraftAttachments() []QueuedAttachment {
	if s == nil || len(s.att.draftAttachments) == 0 {
		return nil
	}
	return slices.Clone(s.att.draftAttachments)
}

// AddDraftAttachment appends a lightweight attachment card to the composer's
// draft dock, generating a unique ID if att.ID is empty.
func (s *State) AddDraftAttachment(att QueuedAttachment) QueuedAttachment {
	if s == nil || s.closed {
		return QueuedAttachment{}
	}
	if att.ID != "" {
		if i := s.draftCardIndex(att.ID); i >= 0 {
			return s.att.draftAttachments[i]
		}
		s.observeAttachmentID(att.ID)
	} else {
		att.ID = s.nextAttachmentID("da-", &s.att.nextDraftAttachSeq)
	}
	if att.Kind == "" {
		att.Kind = "file"
	}
	// An explicit ID can be reused even within the same input event.
	s.tray.draftBox.cardRevision++
	s.att.draftAttachments = append(s.att.draftAttachments, att)
	s.Refresh()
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
	if _, ok := s.att.attachmentAnchors[id]; ok {
		return true
	}
	for _, pending := range s.att.pendingTextAnchors {
		if pending.id == id {
			return true
		}
	}
	if s.draftCardIndex(id) >= 0 {
		return true
	}
	for _, paste := range s.att.pastedSnippets {
		if paste.ID == id {
			return true
		}
	}
	return s.draftFiles().HasItem(id)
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
		s.att.nextDraftAttachSeq = max(s.att.nextDraftAttachSeq, n)
	} else {
		s.att.nextSnippetID = max(s.att.nextSnippetID, n)
	}
}

// RemoveDraftAttachment removes the draft attachment matching id and reports
// whether one was removed.
func (s *State) RemoveDraftAttachment(id string) bool {
	if s == nil || s.closed || id == "" {
		return false
	}
	if !s.removeDraftAttachment(id) {
		return false
	}
	s.Refresh()
	return true
}

func (s *State) removeDraftAttachment(id string) bool {
	n := 0
	for _, a := range s.att.draftAttachments {
		if a.ID != id {
			s.att.draftAttachments[n] = a
			n++
		}
	}
	removed := n != len(s.att.draftAttachments)
	if removed {
		clear(s.att.draftAttachments[n:])
		s.att.draftAttachments = s.att.draftAttachments[:n]
	}
	if s.att.viewerDraftID == id {
		s.invalidateAttachmentViewer()
	}
	delete(s.att.draftExcludedIDs, id)
	return removed
}

func (s *State) draftCardIndex(id string) int {
	if s != nil && id != "" {
		for i := range s.att.draftAttachments {
			if s.att.draftAttachments[i].ID == id {
				return i
			}
		}
	}
	return -1
}

// IsDraftAttachmentIncluded reports whether draft attachment id is currently
// selected for inclusion in the next submission.
func (s *State) IsDraftAttachmentIncluded(id string) bool {
	return s.draftCardIndex(id) >= 0 && !s.att.draftExcludedIDs[id]
}

// ToggleDraftAttachmentIncluded toggles whether draft attachment id is included
// in the next submission and returns the resulting inclusion state.
func (s *State) ToggleDraftAttachmentIncluded(id string) bool {
	if s.draftCardIndex(id) < 0 || s.closed {
		return false
	}
	defer s.Refresh()
	return s.toggleDraftCard(id)
}

func (s *State) toggleDraftCard(id string) bool {
	s.tray.draftBox.cardRevision++
	if s.att.draftExcludedIDs == nil {
		s.att.draftExcludedIDs = make(map[string]bool)
	}
	if s.att.draftExcludedIDs[id] {
		delete(s.att.draftExcludedIDs, id)
		return true
	}
	s.att.draftExcludedIDs[id] = true
	return false
}

// IncludedDraftAttachments returns a copy of draft attachments currently marked
// for inclusion in the next submission.
func (s *State) IncludedDraftAttachments() []QueuedAttachment {
	if s == nil || len(s.att.draftAttachments) == 0 {
		return nil
	}
	var out []QueuedAttachment
	for _, a := range s.att.draftAttachments {
		if !s.att.draftExcludedIDs[a.ID] {
			out = append(out, a)
		}
	}
	return out
}

// ConsumeIncludedDraftAttachments removes all included draft attachments (for
// example after enqueueing or sending them) while keeping unchecked attachments
// intact in the draft dock.
func (s *State) ConsumeIncludedDraftAttachments() []QueuedAttachment {
	if s == nil || s.closed {
		return nil
	}
	consumed := s.consumeIncludedDraftAttachmentsNoRefresh()
	if len(consumed) > 0 {
		s.Refresh()
	}
	return consumed
}

func (s *State) consumeIncludedDraftAttachmentsNoRefresh() []QueuedAttachment {
	if s == nil || len(s.att.draftAttachments) == 0 {
		return nil
	}
	var consumed, remaining []QueuedAttachment
	for _, a := range s.att.draftAttachments {
		if !s.att.draftExcludedIDs[a.ID] {
			consumed = append(consumed, a)
		} else {
			remaining = append(remaining, a)
		}
	}
	s.att.draftAttachments = remaining
	return consumed
}

// ClearDraftAttachments removes all lightweight draft attachments from the
// compact toolbar dock, including ones currently unchecked in the scope picker.
func (s *State) ClearDraftAttachments() {
	if s == nil || s.closed {
		return
	}
	s.clearCardHistory()
	if s.clearDraftAttachmentsNoRefresh() {
		s.Refresh()
	}
}

func (s *State) clearDraftAttachmentsNoRefresh() bool {
	if s == nil {
		return false
	}
	if len(s.att.draftAttachments) == 0 && len(s.att.draftExcludedIDs) == 0 && !s.tray.dockScopeOpen && s.att.viewerDraftID == "" {
		return false
	}
	if s.att.viewerDraftID != "" {
		s.invalidateAttachmentViewer()
	}
	s.att.draftAttachments = nil
	s.att.draftExcludedIDs = nil
	s.tray.dockScopeOpen = false
	return true
}
