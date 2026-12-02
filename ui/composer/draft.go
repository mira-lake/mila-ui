package composer

import (
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mira-lake/mila-ui/internal/uikernel/composercore"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

// DraftEmpty reports whether the composer has no sendable content given
// hasAttachments. Whitespace-only text counts as empty unless attachments or
// collapsed pasted snippets exist.
func (s *State) DraftEmpty(hasAttachments bool) bool {
	if s == nil {
		return !hasAttachments
	}
	return s.draftEmpty(s.Text, hasAttachments, s.internalFiles)
}

func (s *State) draftEmpty(text string, hasAttachments bool, files *dropzone.State) bool {
	if hasAttachments || files.Len() > 0 || len(s.pastedSnippets) > 0 || strings.TrimSpace(text) != "" {
		return false
	}
	for _, attachment := range s.draftAttachments {
		if !s.draftExcludedIDs[attachment.ID] {
			return false
		}
	}
	return true
}

// ClearDraft clears Text, drops tracked references and collapsed pasted cards,
// consumes included lightweight cards, clears internally owned attachment files, resets completion state for the
// active draft slot, and moves the caret to the start on the next build.
func (s *State) ClearDraft() {
	if s != nil {
		s.clearDraft(nil)
	}
}

func (s *State) clearDraft(files *dropzone.State) {
	s.replaceDraft("", nil)
	s.lastEscapeStopAt = time.Time{}
	s.ConsumeIncludedDraftAttachments()
	s.dockScopeOpen = false
	s.ClearAttachments(files)
}

// ReplaceDraft directly overwrites Text with text without empty checks,
// backups or concatenation, clears stale tracked references, resets completion
// state, and moves the caret to the end of the replacement on the next build.
func (s *State) ReplaceDraft(text string) {
	if s == nil {
		return
	}
	s.replaceDraft(text, nil)
}

// ReplaceDraftWithReferences atomically overwrites Text with text and restores
// refs as structured references validated against text. Each reference's
// RuneStart/RuneEnd span is clamped to text bounds and checked for an exact
// Token match at valid token boundaries; mismatched, invalid, or overlapping
// references are filtered out. Any active completion popup is reset, and the
// caret moves to the end of text on the next build.
func (s *State) ReplaceDraftWithReferences(text string, refs []Reference) {
	if s == nil {
		return
	}
	s.replaceDraft(text, restoreTrackedReferences(text, refs))
}

// replaceDraft starts a new editing session on an owned set of references.
func (s *State) replaceDraft(text string, refs []composercore.TrackedRef) {
	s.setEditorDraft(text, refs)
	reconcileAttachmentAnchorsFromRefs(s)
	s.selectedCommand = nil
	s.resetCompletionPopup()
}

func (s *State) setEditorDraft(text string, refs []composercore.TrackedRef) {
	s.draftRevision++
	s.Text = text
	s.lastText = text
	s.refs = refs
	s.refArchive = nil
	s.invalidateDisplaySync()
	s.shortRefSyncNeeded = hasCanonicalFullTokens(refs)
	s.setPendingCaret(utf8.RuneCountInString(text))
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
	if len(s.refs) == 0 {
		return nil
	}
	if s.Text == s.lastText {
		return composercore.ValidateRefs(s.Text, s.refs)
	}
	return composercore.ReconcileRefsAfterEdit(s.lastText, s.Text, caretRune, s.refs)
}

func (s *State) reconcileRefsWithCaret(caretRune int) {
	if s != nil {
		s.refs = s.reconciledRefs(caretRune)
		s.lastText = s.Text
	}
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
